package httpapi_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image/jpeg"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"
)

type llmSettingsResp struct {
	Enabled          bool   `json:"enabled"`
	BaseURL          string `json:"base_url"`
	Model            string `json:"model"`
	VisionEnabled    bool   `json:"vision_enabled"`
	TimeoutSeconds   int    `json:"timeout_seconds"`
	MaxContextTokens int    `json:"max_context_tokens"`
	MaxOutputTokens  int    `json:"max_output_tokens"`
	ConfigTemplate   string `json:"config_template"`
	HasAPIKey        bool   `json:"has_api_key"`
	APIKeyHint       string `json:"api_key_hint"`
}

type smartParseResp struct {
	Class struct {
		Name           string  `json:"name"`
		Description    string  `json:"description"`
		DetailMD       string  `json:"detail_md"`
		UnitPriceCents int64   `json:"unit_price_cents"`
		Status         string  `json:"status"`
		TagIDs         []int64 `json:"tag_ids"`
	} `json:"class"`
	Preview struct {
		Available  bool   `json:"available"`
		Mime       string `json:"mime"`
		DataBase64 string `json:"data_base64"`
	} `json:"preview"`
	Warnings []string `json:"warnings"`
}

type mockLLMRequest struct {
	Path    string
	Auth    string
	Body    map[string]any
	RawBody string
}

func newMockLLM(t *testing.T, content string, status int) (*httptest.Server, *[]mockLLMRequest, *sync.Mutex) {
	t.Helper()
	var mu sync.Mutex
	requests := make([]mockLLMRequest, 0)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		var parsed map[string]any
		_ = json.Unmarshal(body, &parsed)
		mu.Lock()
		requests = append(requests, mockLLMRequest{
			Path:    r.URL.Path,
			Auth:    r.Header.Get("Authorization"),
			Body:    parsed,
			RawBody: string(body),
		})
		mu.Unlock()
		if status >= 400 {
			w.WriteHeader(status)
			_, _ = w.Write([]byte(`{"error":{"message":"mock upstream error"}}`))
			return
		}
		payload := map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": content}},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	t.Cleanup(srv.Close)
	return srv, &requests, &mu
}

func setupLLMAdmin(t *testing.T) (*httptest.Server, *http.Client, int64) {
	t.Helper()
	srv, admin, wsID := setupLabelServer(t)
	return srv, admin, wsID
}

func TestLLMSettingsPermissionsAndCRUD(t *testing.T) {
	srv, admin, wsID := setupLLMAdmin(t)
	base := "/api/v1"

	status, raw := do(t, admin, "GET", srv.URL+base+"/admin/llm-settings", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("get settings status=%d body=%s", status, raw)
	}
	initial := decode[llmSettingsResp](t, raw)
	if initial.Enabled || initial.HasAPIKey || initial.TimeoutSeconds != 60 {
		t.Fatalf("初始配置异常: %+v", initial)
	}

	secretKey := "sk-test-secret-1234"
	status, raw = doing(t, admin, srv.URL, "PUT", base+"/admin/llm-settings", map[string]any{
		"enabled":         false,
		"base_url":        "https://example.com/v1/",
		"model":           "test-model",
		"vision_enabled":  true,
		"timeout_seconds": 30,
		"api_key":         secretKey,
	})
	if status != http.StatusOK {
		t.Fatalf("save settings status=%d body=%s", status, raw)
	}
	if strings.Contains(string(raw), secretKey) {
		t.Fatal("配置返回不应包含明文 API Key")
	}
	saved := decode[llmSettingsResp](t, raw)
	if !saved.HasAPIKey || saved.APIKeyHint != "••••1234" || saved.BaseURL != "https://example.com/v1" || saved.TimeoutSeconds != 30 {
		t.Fatalf("保存结果异常: %+v", saved)
	}

	// 启用时留空密钥应保留原密钥
	status, raw = doing(t, admin, srv.URL, "PUT", base+"/admin/llm-settings", map[string]any{
		"enabled":         true,
		"base_url":        "https://example.com/v1",
		"model":           "test-model",
		"vision_enabled":  true,
		"timeout_seconds": 30,
		"api_key":         "",
	})
	if status != http.StatusOK {
		t.Fatalf("enable settings status=%d body=%s", status, raw)
	}
	enabled := decode[llmSettingsResp](t, raw)
	if !enabled.Enabled || !enabled.HasAPIKey || enabled.APIKeyHint != "••••1234" {
		t.Fatalf("启用后配置异常: %+v", enabled)
	}

	status, raw = do(t, admin, "GET", srv.URL+base+"/system/public-info", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("public-info status=%d", status)
	}
	info := decode[map[string]any](t, raw)
	if info["smart_add_enabled"] != true {
		t.Fatalf("启用后 smart_add_enabled 应为 true: %v", info["smart_add_enabled"])
	}

	// 非法地址与清空密钥后仍启用
	status, raw = doing(t, admin, srv.URL, "PUT", base+"/admin/llm-settings", map[string]any{
		"enabled": true, "base_url": "ftp://example.com", "model": "m", "api_key": "",
	})
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "LLM_SETTINGS_INVALID" {
		t.Fatalf("非法地址期望 400, got %d %s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "PUT", base+"/admin/llm-settings", map[string]any{
		"enabled": true, "base_url": "https://example.com/v1", "model": "m", "clear_api_key": true,
	})
	if status != http.StatusBadRequest {
		t.Fatalf("清空密钥后启用期望 400, got %d %s", status, raw)
	}

	// 测试连接使用 mock 服务
	mockSrv, requests, mu := newMockLLM(t, "OK", http.StatusOK)
	status, raw = doing(t, admin, srv.URL, "PUT", base+"/admin/llm-settings", map[string]any{
		"enabled": true, "base_url": mockSrv.URL + "/v1", "model": "mock-model",
		"vision_enabled": true, "timeout_seconds": 10, "api_key": "mock-key-abcdef",
	})
	if status != http.StatusOK {
		t.Fatalf("save mock settings status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "POST", base+"/admin/llm-settings/test", map[string]any{
		"base_url": mockSrv.URL + "/v1", "model": "mock-model", "timeout_seconds": 10,
	})
	if status != http.StatusOK {
		t.Fatalf("test settings status=%d body=%s", status, raw)
	}
	var testResult struct {
		OK    bool   `json:"ok"`
		Model string `json:"model"`
	}
	testResult = decode[struct {
		OK    bool   `json:"ok"`
		Model string `json:"model"`
	}](t, raw)
	if !testResult.OK || testResult.Model != "mock-model" {
		t.Fatalf("测试连接结果异常: %+v", testResult)
	}
	mu.Lock()
	if len(*requests) != 1 || (*requests)[0].Path != "/v1/chat/completions" || (*requests)[0].Auth != "Bearer mock-key-abcdef" {
		mu.Unlock()
		t.Fatalf("测试请求异常: %+v", *requests)
	}
	mu.Unlock()

	// 普通成员无权限
	status, raw = doing(t, admin, srv.URL, "POST", base+"/admin/users", map[string]any{
		"username": "llmuser", "display_name": "LLM", "password": "llmuser12345",
	})
	if status != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "POST", fmt.Sprintf("/api/v1/workspaces/%d/members", wsID), map[string]any{
		"username": "llmuser", "role": "member",
	})
	if status != http.StatusNoContent && status != http.StatusCreated {
		t.Fatalf("add member status=%d body=%s", status, raw)
	}
	member := newClient(t)
	status, raw = do(t, member, "POST", srv.URL+base+"/auth/login", map[string]any{
		"username": "llmuser", "password": "llmuser12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("member login status=%d body=%s", status, raw)
	}
	status, _ = do(t, member, "GET", srv.URL+base+"/admin/llm-settings", nil, nil)
	if status != http.StatusForbidden {
		t.Fatalf("成员读取配置期望 403, got %d", status)
	}
	status, _ = doing(t, member, srv.URL, "PUT", base+"/admin/llm-settings", map[string]any{
		"enabled": false, "base_url": "https://example.com", "model": "m",
	})
	if status != http.StatusForbidden {
		t.Fatalf("成员保存配置期望 403, got %d", status)
	}
}

func postSmartParse(
	t *testing.T,
	client *http.Client,
	serverURL string,
	wsID int64,
	text string,
	images []struct {
		Name string
		Data []byte
	},
	headers map[string]string,
) (int, []byte) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if text != "" || len(images) == 0 {
		if err := writer.WriteField("text", text); err != nil {
			t.Fatalf("write text field: %v", err)
		}
	}
	for _, image := range images {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="images"; filename="%s"`, image.Name))
		header.Set("Content-Type", "application/octet-stream")
		part, err := writer.CreatePart(header)
		if err != nil {
			t.Fatalf("create file part: %v", err)
		}
		if _, err := part.Write(image.Data); err != nil {
			t.Fatalf("write file part: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	url := fmt.Sprintf("%s/api/v1/workspaces/%d/smart-item-classes/parse", serverURL, wsID)
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("smart parse request: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func emojiPng(t *testing.T, width, height int) []byte {
	t.Helper()
	return labelPngBytes(t, width, height)
}

func TestSmartItemClassParse(t *testing.T) {
	srv, admin, wsID := setupLLMAdmin(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)

	// 创建标签用于匹配校验
	status, raw := doing(t, admin, srv.URL, "POST", base+"/label-types", map[string]any{
		"name": "工具", "description": "工具类标签",
	})
	if status != http.StatusCreated {
		t.Fatalf("create label type status=%d body=%s", status, raw)
	}
	typ := decode[labelTypeItem](t, raw)
	status, raw = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/label-types/%d/labels", typ.ID), map[string]any{
		"name": "电子测量",
	})
	if status != http.StatusCreated {
		t.Fatalf("create label status=%d body=%s", status, raw)
	}
	label := decode[labelNode](t, raw)

	content := "```json\n" + fmt.Sprintf(`{"name":"数字万用表","description":"便携式数字万用表","detail_md":"## 规格\n- 直流电压","unit_price":129.5,"status":"normal","tag_ids":[%d,99999,%d],"preview_source_index":0,"preview_box":[0.1,0.2,0.6,0.5],"warnings":["识别提示"]}`, label.ID, label.ID) + "\n```"
	mockSrv, requests, mu := newMockLLM(t, content, http.StatusOK)
	status, raw = doing(t, admin, srv.URL, "PUT", "/api/v1/admin/llm-settings", map[string]any{
		"enabled":         true,
		"base_url":        mockSrv.URL + "/v1",
		"model":           "vision-model",
		"vision_enabled":  true,
		"timeout_seconds": 10,
		"api_key":         "parse-key-1234",
	})
	if status != http.StatusOK {
		t.Fatalf("save parse settings status=%d body=%s", status, raw)
	}

	headers := map[string]string{
		"X-CSRF-Token": csrfFor(t, admin, srv.URL),
	}
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "这是一台数字万用表", []struct {
		Name string
		Data []byte
	}{{Name: "meter.png", Data: emojiPng(t, 100, 80)}}, headers)
	if status != http.StatusOK {
		t.Fatalf("smart parse status=%d body=%s", status, raw)
	}
	result := decode[smartParseResp](t, raw)
	if result.Class.Name != "数字万用表" || result.Class.Description != "便携式数字万用表" ||
		result.Class.UnitPriceCents != 12950 || result.Class.Status != "normal" ||
		len(result.Class.TagIDs) != 1 || result.Class.TagIDs[0] != label.ID {
		t.Fatalf("解析字段异常: %s", raw)
	}
	if !strings.Contains(result.Class.DetailMD, "直流电压") {
		t.Fatalf("详情未填充: %+v", result.Class)
	}
	if !result.Preview.Available || result.Preview.Mime != "image/jpeg" || result.Preview.DataBase64 == "" {
		t.Fatalf("预览图异常: %+v", result.Preview)
	}
	previewData, err := base64.StdEncoding.DecodeString(result.Preview.DataBase64)
	if err != nil {
		t.Fatalf("decode preview base64: %v", err)
	}
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(previewData))
	if err != nil {
		t.Fatalf("预览图不是有效 JPEG: %v", err)
	}
	if cfg.Width != 64 || cfg.Height != 44 {
		t.Fatalf("裁切尺寸异常: %dx%d", cfg.Width, cfg.Height)
	}
	hasInvalidTagWarning := false
	for _, warning := range result.Warnings {
		if strings.Contains(warning, "标签") {
			hasInvalidTagWarning = true
		}
	}
	if !hasInvalidTagWarning {
		t.Fatalf("缺少无效标签过滤提示: %v", result.Warnings)
	}

	mu.Lock()
	if len(*requests) != 1 {
		mu.Unlock()
		t.Fatalf("模型请求次数异常: %d", len(*requests))
	}
	req := (*requests)[0]
	mu.Unlock()
	if req.Path != "/v1/chat/completions" || req.Auth != "Bearer parse-key-1234" {
		t.Fatalf("模型请求路径或认证异常: %s %s", req.Path, req.Auth)
	}
	if !strings.Contains(req.RawBody, "data:image/png;base64,") || !strings.Contains(req.RawBody, fmt.Sprintf("id=%d", label.ID)) {
		t.Fatalf("模型请求缺少图片或标签上下文")
	}

	// 文本单独解析（无图片）也支持
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "仅文本描述", nil, headers)
	if status != http.StatusOK {
		t.Fatalf("text-only parse status=%d body=%s", status, raw)
	}

	// 关闭图片识别后上传图片应失败
	status, raw = doing(t, admin, srv.URL, "PUT", "/api/v1/admin/llm-settings", map[string]any{
		"enabled": true, "base_url": mockSrv.URL + "/v1", "model": "vision-model",
		"vision_enabled": false, "timeout_seconds": 10, "api_key": "",
	})
	if status != http.StatusOK {
		t.Fatalf("disable vision status=%d body=%s", status, raw)
	}
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "", []struct {
		Name string
		Data []byte
	}{{Name: "meter.png", Data: emojiPng(t, 20, 20)}}, headers)
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "LLM_VISION_NOT_SUPPORTED" {
		t.Fatalf("关闭图片识别期望 400, got %d %s", status, raw)
	}

	// 输入校验
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "", nil, headers)
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "SMART_ITEM_CLASS_INPUT_INVALID" {
		t.Fatalf("空输入期望 400, got %d %s", status, raw)
	}
	status, raw = postSmartParse(t, admin, srv.URL, wsID, strings.Repeat("长", 10001), nil, headers)
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "SMART_ITEM_CLASS_TEXT_TOO_LONG" {
		t.Fatalf("超长文本期望 400, got %d %s", status, raw)
	}
	tooMany := make([]struct {
		Name string
		Data []byte
	}, 5)
	for i := range tooMany {
		tooMany[i] = struct {
			Name string
			Data []byte
		}{Name: fmt.Sprintf("%d.png", i), Data: emojiPng(t, 10, 10)}
	}
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "", tooMany, headers)
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "SMART_ITEM_CLASS_IMAGE_TOO_MANY" {
		t.Fatalf("图片过多期望 400, got %d %s", status, raw)
	}
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "", []struct {
		Name string
		Data []byte
	}{{Name: "bad.png", Data: []byte("not an image")}}, headers)
	if status != http.StatusBadRequest {
		t.Fatalf("非法图片期望 400, got %d %s", status, raw)
	}
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "", []struct {
		Name string
		Data []byte
	}{{Name: "huge.png", Data: labelPngBytes(t, 12001, 1)}}, headers)
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "SMART_ITEM_CLASS_IMAGE_DIMENSIONS" {
		t.Fatalf("超大尺寸图片期望 400, got %d %s", status, raw)
	}

	// 上游错误与无效响应
	mockErr, _, _ := newMockLLM(t, "", http.StatusInternalServerError)
	status, raw = doing(t, admin, srv.URL, "PUT", "/api/v1/admin/llm-settings", map[string]any{
		"enabled": true, "base_url": mockErr.URL + "/v1", "model": "m", "vision_enabled": true,
		"timeout_seconds": 10, "api_key": "key",
	})
	if status != http.StatusOK {
		t.Fatalf("save error mock settings status=%d body=%s", status, raw)
	}
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "测试上游错误", nil, headers)
	if status != http.StatusBadGateway || decode[apiError](t, raw).Error.Code != "LLM_REQUEST_FAILED" {
		t.Fatalf("上游错误期望 502, got %d %s", status, raw)
	}

	mockBadJSON, _, _ := newMockLLM(t, "not json", http.StatusOK)
	status, raw = doing(t, admin, srv.URL, "PUT", "/api/v1/admin/llm-settings", map[string]any{
		"enabled": true, "base_url": mockBadJSON.URL + "/v1", "model": "m", "vision_enabled": true,
		"timeout_seconds": 10, "api_key": "key",
	})
	if status != http.StatusOK {
		t.Fatalf("save bad json settings status=%d body=%s", status, raw)
	}
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "测试无效响应", nil, headers)
	if status != http.StatusBadGateway || decode[apiError](t, raw).Error.Code != "LLM_RESPONSE_INVALID" {
		t.Fatalf("无效响应期望 502, got %d %s", status, raw)
	}

	// 未配置环境
	fresh, freshAdmin, freshWS := setupLLMAdmin(t)
	status, raw = postSmartParse(t, freshAdmin, fresh.URL, freshWS, "测试未配置", nil, map[string]string{
		"X-CSRF-Token": csrfFor(t, freshAdmin, fresh.URL),
	})
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "LLM_NOT_CONFIGURED" {
		t.Fatalf("未配置期望 400, got %d %s", status, raw)
	}

	// 普通成员无权解析
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/admin/users", map[string]any{
		"username": "smartmember", "display_name": "M", "password": "smartmember12345",
	})
	if status != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "POST", base+"/members", map[string]any{
		"username": "smartmember", "role": "member",
	})
	if status != http.StatusNoContent && status != http.StatusCreated {
		t.Fatalf("add member status=%d body=%s", status, raw)
	}
	member := newClient(t)
	status, raw = do(t, member, "POST", srv.URL+"/api/v1/auth/login", map[string]any{
		"username": "smartmember", "password": "smartmember12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("member login status=%d body=%s", status, raw)
	}
	status, raw = postSmartParse(t, member, srv.URL, wsID, "测试权限", nil, map[string]string{
		"X-CSRF-Token": csrfFor(t, member, srv.URL),
	})
	if status != http.StatusForbidden {
		t.Fatalf("成员解析期望 403, got %d %s", status, raw)
	}
}
