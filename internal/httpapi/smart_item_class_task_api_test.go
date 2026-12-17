package httpapi_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"strings"
	"sync"
	"testing"
	"time"
)

type smartTaskProgressResp struct {
	TotalFrames      int `json:"total_frames"`
	ProcessedFrames  int `json:"processed_frames"`
	TotalBatches     int `json:"total_batches"`
	ProcessedBatches int `json:"processed_batches"`
}

type smartTaskResp struct {
	TaskID   string                `json:"task_id"`
	Status   string                `json:"status"`
	Stage    string                `json:"stage"`
	Progress smartTaskProgressResp `json:"progress"`
	Result   *smartParseResp       `json:"result"`
	Error    *struct {
		Code       string `json:"code"`
		Message    string `json:"message"`
		MessageKey string `json:"message_key"`
	} `json:"error"`
}

type smartTaskMockStats struct {
	mu          sync.Mutex
	batchCalls  int
	mergeCalls  int
	imageFrames int
}

func newSmartTaskMock(t *testing.T, labelID int64) (*httptest.Server, *smartTaskMockStats) {
	t.Helper()
	stats := &smartTaskMockStats{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body struct {
			Messages []struct {
				Role    string          `json:"role"`
				Content json.RawMessage `json:"content"`
			} `json:"messages"`
		}
		_ = json.Unmarshal(raw, &body)
		system := ""
		hasImage := false
		imageCount := 0
		if len(body.Messages) > 0 {
			var text string
			if err := json.Unmarshal(body.Messages[0].Content, &text); err == nil {
				system = text
			}
		}
		if len(body.Messages) > 1 {
			var parts []struct {
				Type     string `json:"type"`
				ImageURL any    `json:"image_url"`
			}
			if err := json.Unmarshal(body.Messages[1].Content, &parts); err == nil {
				for _, part := range parts {
					if part.Type == "image_url" {
						hasImage = true
						imageCount++
					}
				}
			}
		}
		_ = hasImage
		var content string
		switch {
		case strings.Contains(system, "分段提取助手"):
			stats.mu.Lock()
			stats.batchCalls++
			stats.imageFrames += imageCount
			stats.mu.Unlock()
			content = fmt.Sprintf(`{"name":"分段商品","description":"分段简介","detail_md":"- 分段参数","unit_price":99.5,"status":"normal","tag_ids":[%d,99999],"preview_candidates":[{"frame_index":0,"box":[0.1,0.2,0.5,0.4],"reason":"主图","score":0.8}],"warnings":["批次提示"]}`, labelID)
		case strings.Contains(system, "汇总助手"):
			stats.mu.Lock()
			stats.mergeCalls++
			stats.mu.Unlock()
			content = fmt.Sprintf(`{"name":"长截图商品","description":"汇总简介","detail_md":"## 汇总\n- 参数","unit_price":188.8,"status":"out_of_stock","tag_ids":[%d,99999],"preview_candidate_id":"C0","warnings":["汇总提示"]}`, labelID)
		default:
			content = `{"name":"普通商品","description":"普通简介","detail_md":"","unit_price":1,"status":"normal","tag_ids":[],"preview_source_index":0,"preview_box":[0.1,0.1,0.5,0.5],"warnings":[]}`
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
	return srv, stats
}

func newBlockingSmartMock(t *testing.T) (*httptest.Server, chan struct{}, chan struct{}) {
	t.Helper()
	started := make(chan struct{})
	release := make(chan struct{})
	var once sync.Once
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		var body struct {
			Messages []struct {
				Content json.RawMessage `json:"content"`
			} `json:"messages"`
		}
		_ = json.Unmarshal(raw, &body)
		system := ""
		if len(body.Messages) > 0 {
			var text string
			if err := json.Unmarshal(body.Messages[0].Content, &text); err == nil {
				system = text
			}
		}
		if strings.Contains(system, "分段提取助手") {
			once.Do(func() { close(started) })
			select {
			case <-r.Context().Done():
				return
			case <-release:
			}
		}
		content := `{"name":"商品","description":"","detail_md":"","unit_price":0,"status":"normal","tag_ids":[],"preview_candidates":[],"warnings":[]}`
		payload := map[string]any{
			"choices": []map[string]any{
				{"message": map[string]any{"role": "assistant", "content": content}},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	t.Cleanup(func() {
		select {
		case <-release:
		default:
			close(release)
		}
		srv.Close()
	})
	return srv, started, release
}

func tallStripePng(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
		img.Pix[i+1] = 255
		img.Pix[i+2] = 255
		img.Pix[i+3] = 255
	}
	for y := 20; y < height-20; y += 80 {
		for x := 10; x < width-10; x++ {
			for dy := 0; dy < 18 && y+dy < height; dy++ {
				img.SetRGBA(x, y+dy, color.RGBA{R: 20, G: 20, B: 20, A: 255})
			}
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func postSmartTask(
	t *testing.T,
	client *http.Client,
	serverURL string,
	wsID int64,
	text string,
	filename string,
	imageData []byte,
) (int, []byte) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	if err := writer.WriteField("text", text); err != nil {
		t.Fatalf("write text: %v", err)
	}
	if imageData != nil {
		header := make(textproto.MIMEHeader)
		header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="images"; filename="%s"`, filename))
		header.Set("Content-Type", "application/octet-stream")
		part, err := writer.CreatePart(header)
		if err != nil {
			t.Fatalf("create part: %v", err)
		}
		if _, err := part.Write(imageData); err != nil {
			t.Fatalf("write image: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	url := fmt.Sprintf("%s/api/v1/workspaces/%d/smart-item-classes/parse-tasks", serverURL, wsID)
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-CSRF-Token", csrfFor(t, client, serverURL))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("submit task: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func pollSmartTask(t *testing.T, client *http.Client, serverURL string, wsID int64, taskID string) smartTaskResp {
	t.Helper()
	url := fmt.Sprintf("%s/api/v1/workspaces/%d/smart-item-classes/parse-tasks/%s", serverURL, wsID, taskID)
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		status, raw := do(t, client, "GET", url, nil, nil)
		if status != http.StatusOK {
			t.Fatalf("get task status=%d body=%s", status, raw)
		}
		view := decode[smartTaskResp](t, raw)
		if view.Status == "succeeded" || view.Status == "failed" || view.Status == "cancelled" {
			return view
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("task %s did not finish in time", taskID)
	return smartTaskResp{}
}

func TestSmartItemClassTaskLongScreenshot(t *testing.T) {
	srv, admin, wsID := setupLLMAdmin(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)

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

	mockSrv, stats := newSmartTaskMock(t, label.ID)
	status, raw = doing(t, admin, srv.URL, "PUT", "/api/v1/admin/llm-settings", map[string]any{
		"enabled": true, "base_url": mockSrv.URL + "/v1", "model": "vision-model",
		"vision_enabled": true, "timeout_seconds": 10, "api_key": "task-key-1234",
	})
	if status != http.StatusOK {
		t.Fatalf("save settings status=%d body=%s", status, raw)
	}

	tallPng := tallStripePng(t, 200, 9000)

	// 同步接口收到长截图应返回需要异步任务
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "", []struct {
		Name string
		Data []byte
	}{{Name: "long.png", Data: tallPng}}, map[string]string{
		"X-CSRF-Token": csrfFor(t, admin, srv.URL),
	})
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "SMART_ITEM_CLASS_LONG_IMAGE_REQUIRES_TASK" {
		t.Fatalf("sync long image expected task required, got %d %s", status, raw)
	}

	status, raw = postSmartTask(t, admin, srv.URL, wsID, "长截图商品文本", "long.png", tallPng)
	if status != http.StatusAccepted {
		t.Fatalf("submit task status=%d body=%s", status, raw)
	}
	submitted := decode[smartTaskResp](t, raw)
	if submitted.TaskID == "" {
		t.Fatalf("submit task missing id: %s", raw)
	}
	view := pollSmartTask(t, admin, srv.URL, wsID, submitted.TaskID)
	if view.Status != "succeeded" || view.Result == nil {
		t.Fatalf("task did not succeed: %+v", view)
	}
	if view.Progress.TotalFrames < 5 || view.Progress.TotalFrames > 12 ||
		view.Progress.ProcessedFrames != view.Progress.TotalFrames ||
		view.Progress.TotalBatches < 2 || view.Progress.ProcessedBatches != view.Progress.TotalBatches {
		t.Fatalf("task progress unexpected: %+v", view.Progress)
	}
	result := *view.Result
	if result.Class.Name != "长截图商品" || result.Class.Description != "汇总简介" ||
		result.Class.UnitPriceCents != 18880 || result.Class.Status != "out_of_stock" ||
		len(result.Class.TagIDs) != 1 || result.Class.TagIDs[0] != label.ID {
		t.Fatalf("task fields unexpected: %+v", result.Class)
	}
	if !strings.Contains(result.Class.DetailMD, "汇总") {
		t.Fatalf("task detail unexpected: %q", result.Class.DetailMD)
	}
	if !result.Preview.Available || result.Preview.Mime != "image/jpeg" || result.Preview.DataBase64 == "" {
		t.Fatalf("task preview unexpected: %+v", result.Preview)
	}
	previewData, err := base64.StdEncoding.DecodeString(result.Preview.DataBase64)
	if err != nil {
		t.Fatalf("decode preview: %v", err)
	}
	if _, err := jpeg.DecodeConfig(bytes.NewReader(previewData)); err != nil {
		t.Fatalf("preview is not valid jpeg: %v", err)
	}
	hasMergeWarning := false
	for _, warning := range result.Warnings {
		if strings.Contains(warning, "汇总提示") {
			hasMergeWarning = true
		}
	}
	if !hasMergeWarning {
		t.Fatalf("merge warnings missing: %+v", result.Warnings)
	}
	hasTagWarning := false
	for _, warning := range result.Warnings {
		if strings.Contains(warning, "标签") {
			hasTagWarning = true
		}
	}
	if !hasTagWarning {
		t.Fatalf("invalid tag warning missing: %+v", result.Warnings)
	}

	stats.mu.Lock()
	batchCalls, mergeCalls, imageFrames := stats.batchCalls, stats.mergeCalls, stats.imageFrames
	stats.mu.Unlock()
	if mergeCalls != 1 || batchCalls < 2 || imageFrames != view.Progress.TotalFrames {
		t.Fatalf("mock calls unexpected: batches=%d merge=%d frames=%d progress=%+v", batchCalls, mergeCalls, imageFrames, view.Progress)
	}

	// 查询不存在的任务
	status, raw = do(t, admin, "GET", fmt.Sprintf("%s/api/v1/workspaces/%d/smart-item-classes/parse-tasks/not-exist", srv.URL, wsID), nil, nil)
	if status != http.StatusNotFound || decode[apiError](t, raw).Error.Code != "SMART_ITEM_CLASS_TASK_NOT_FOUND" {
		t.Fatalf("not found task expected 404, got %d %s", status, raw)
	}
}

func TestSmartItemClassTaskCancel(t *testing.T) {
	srv, admin, wsID := setupLLMAdmin(t)
	mockSrv, started, release := newBlockingSmartMock(t)
	status, raw := doing(t, admin, srv.URL, "PUT", "/api/v1/admin/llm-settings", map[string]any{
		"enabled": true, "base_url": mockSrv.URL + "/v1", "model": "vision-model",
		"vision_enabled": true, "timeout_seconds": 30, "api_key": "task-key-1234",
	})
	if status != http.StatusOK {
		t.Fatalf("save settings status=%d body=%s", status, raw)
	}
	tallPng := tallStripePng(t, 200, 9000)
	status, raw = postSmartTask(t, admin, srv.URL, wsID, "", "long.png", tallPng)
	if status != http.StatusAccepted {
		t.Fatalf("submit task status=%d body=%s", status, raw)
	}
	submitted := decode[smartTaskResp](t, raw)
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("mock batch call did not start")
	}
	url := fmt.Sprintf("%s/api/v1/workspaces/%d/smart-item-classes/parse-tasks/%s", srv.URL, wsID, submitted.TaskID)
	status, raw = doing(t, admin, srv.URL, "DELETE", fmt.Sprintf("/api/v1/workspaces/%d/smart-item-classes/parse-tasks/%s", wsID, submitted.TaskID), nil)
	if status != http.StatusOK {
		t.Fatalf("cancel task status=%d body=%s", status, raw)
	}
	canceled := decode[smartTaskResp](t, raw)
	if canceled.Status != "cancelled" {
		t.Fatalf("expected cancelled status: %+v", canceled)
	}
	close(release)
	view := pollSmartTask(t, admin, srv.URL, wsID, submitted.TaskID)
	if view.Status != "cancelled" {
		t.Fatalf("expected cancelled after poll: %+v", view)
	}
	status, raw = do(t, admin, "GET", url, nil, nil)
	if status != http.StatusOK || decode[smartTaskResp](t, raw).Status != "cancelled" {
		t.Fatalf("task status after cancel: %d %s", status, raw)
	}
}
