package httpapi_test

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"testing"
)

type labelTemplateElementResp struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Variable string `json:"variable"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
	Size     int    `json:"size"`
	Align    string `json:"align"`
	FontSize int    `json:"font_size"`
	Bold     bool   `json:"bold"`
}

type labelTemplateBackgroundResp struct {
	Kind    string `json:"kind"`
	Builtin string `json:"builtin"`
}

type labelTemplateResp struct {
	ID          int64                       `json:"id"`
	WorkspaceID int64                       `json:"workspace_id"`
	Kind        string                      `json:"kind"`
	Name        string                      `json:"name"`
	PaperSize   string                      `json:"paper_size"`
	Orientation string                      `json:"orientation"`
	Elements    []labelTemplateElementResp  `json:"elements"`
	Background  labelTemplateBackgroundResp `json:"background"`
}

func labelPngBytes(t *testing.T, width, height int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	img.Set(0, 0, color.RGBA{R: 120, G: 90, B: 50, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func uploadLabelTemplateBackground(
	t *testing.T,
	client *http.Client,
	serverURL string,
	wsID, templateID int64,
	filename, contentType string,
	data []byte,
) (int, []byte) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatalf("create part: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	url := fmt.Sprintf("%s/api/v1/workspaces/%d/label-templates/%d/background", serverURL, wsID, templateID)
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-CSRF-Token", csrfFor(t, client, serverURL))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("upload background: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body
}

func uploadLabelTemplateBackgroundAs(
	t *testing.T,
	client *http.Client,
	serverURL string,
	wsID, templateID int64,
	filename, contentType string,
	data []byte,
	headers map[string]string,
) (int, []byte) {
	t.Helper()
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	header.Set("Content-Type", contentType)
	part, err := writer.CreatePart(header)
	if err != nil {
		t.Fatalf("create part: %v", err)
	}
	if _, err := part.Write(data); err != nil {
		t.Fatalf("write part: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close writer: %v", err)
	}
	url := fmt.Sprintf("%s/api/v1/workspaces/%d/label-templates/%d/background", serverURL, wsID, templateID)
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("upload background: %v", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, body
}

func TestLabelTemplateDefaultsAndCRUD(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)

	status, raw := do(t, admin, "GET", srv.URL+base+"/label-templates", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list defaults status=%d body=%s", status, raw)
	}
	defaults := decode[[]labelTemplateResp](t, raw)
	if len(defaults) != 8 {
		t.Fatalf("默认模版数量=%d body=%s", len(defaults), raw)
	}
	perKind := map[string]int{}
	landscapeByKind := map[string]int{}
	for _, tpl := range defaults {
		perKind[tpl.Kind]++
		if tpl.PaperSize != "deli_q1a" || len(tpl.Elements) != 3 {
			t.Fatalf("默认模版异常: %+v", tpl)
		}
		if tpl.Orientation == "landscape" {
			landscapeByKind[tpl.Kind]++
			if tpl.Background.Kind != "builtin" || tpl.Background.Builtin == "" {
				t.Fatalf("横版默认模版背景异常: %+v", tpl)
			}
		} else if tpl.Background.Kind != "none" {
			t.Fatalf("竖版默认模版应无背景: %+v", tpl)
		}
	}
	if perKind["item"] != 4 || perKind["container"] != 4 ||
		landscapeByKind["item"] != 3 || landscapeByKind["container"] != 3 {
		t.Fatalf("默认模版分布异常: perKind=%+v landscape=%+v", perKind, landscapeByKind)
	}

	status, raw = doing(t, admin, srv.URL, "POST", base+"/label-templates", map[string]any{
		"kind":        "item",
		"name":        "横向测试",
		"paper_size":  "deli_q1a",
		"orientation": "landscape",
		"elements": []map[string]any{
			{"id": "q1", "type": "qrcode", "x": 8, "y": 8, "size": 60},
			{"id": "t1", "type": "text", "variable": "item.class_name", "x": 76, "y": 10, "width": 156, "height": 30, "align": "left", "font_size": 12, "bold": true},
		},
	})
	if status != http.StatusCreated {
		t.Fatalf("create status=%d body=%s", status, raw)
	}
	created := decode[labelTemplateResp](t, raw)
	if created.Kind != "item" || created.Orientation != "landscape" || len(created.Elements) != 2 {
		t.Fatalf("创建返回异常: %+v", created)
	}

	status, raw = doing(t, admin, srv.URL, "POST", base+"/label-templates", map[string]any{
		"kind": "item", "name": "横向测试", "paper_size": "deli_q1a", "orientation": "portrait",
		"elements": []map[string]any{{"id": "q1", "type": "qrcode", "x": 0, "y": 0, "size": 40}},
	})
	if status != http.StatusConflict {
		t.Fatalf("重名期望 409, got %d body=%s", status, raw)
	}

	status, raw = doing(t, admin, srv.URL, "PATCH", base+fmt.Sprintf("/label-templates/%d", created.ID), map[string]any{
		"name":        "已修改",
		"orientation": "portrait",
		"elements": []map[string]any{
			{"id": "q1", "type": "qrcode", "x": 18, "y": 10, "size": 60},
			{"id": "t1", "type": "text", "variable": "item.remark", "x": 4, "y": 90, "width": 88, "height": 24, "align": "center", "font_size": 10},
		},
	})
	if status != http.StatusOK {
		t.Fatalf("update status=%d body=%s", status, raw)
	}
	updated := decode[labelTemplateResp](t, raw)
	if updated.Name != "已修改" || updated.Orientation != "portrait" {
		t.Fatalf("更新返回异常: %+v", updated)
	}

	// 横向尺寸元素切换到纵向后越界，应校验失败。
	status, raw = doing(t, admin, srv.URL, "PATCH", base+fmt.Sprintf("/label-templates/%d", created.ID), map[string]any{
		"orientation": "portrait",
		"elements": []map[string]any{
			{"id": "t1", "type": "text", "variable": "item.class_name", "x": 76, "y": 10, "width": 156, "height": 30, "align": "left", "font_size": 12},
		},
	})
	if status != http.StatusBadRequest {
		t.Fatalf("越界期望 400, got %d body=%s", status, raw)
	}

	status, raw = do(t, admin, "GET", srv.URL+base+"/label-templates?kind=container", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("按类型查询 status=%d body=%s", status, raw)
	}
	filtered := decode[[]labelTemplateResp](t, raw)
	if len(filtered) != 4 {
		t.Fatalf("类型筛选异常: %+v", filtered)
	}
	for _, tpl := range filtered {
		if tpl.Kind != "container" {
			t.Fatalf("类型筛选异常: %+v", filtered)
		}
	}

	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/label-templates/%d", created.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete status=%d body=%s", status, raw)
	}
	status, _ = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/label-templates/%d", created.ID), nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("删除后期望 404, got %d", status)
	}

	// 新建军火库自动生成默认模版。
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/workspaces", map[string]any{"name": "新军火库"})
	if status != http.StatusCreated {
		t.Fatalf("create workspace status=%d body=%s", status, raw)
	}
	ws := decode[workspaceItem](t, raw)
	status, raw = do(t, admin, "GET", fmt.Sprintf("%s/api/v1/workspaces/%d/label-templates", srv.URL, ws.ID), nil, nil)
	if status != http.StatusOK {
		t.Fatalf("new workspace templates status=%d body=%s", status, raw)
	}
	if got := decode[[]labelTemplateResp](t, raw); len(got) != 8 {
		t.Fatalf("新军火库默认模版数量=%d", len(got))
	}
}

func TestLabelTemplatePermissionsAndValidation(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)

	status, raw := doing(t, admin, srv.URL, "POST", base+"/label-templates", map[string]any{
		"kind": "item", "name": "非法", "paper_size": "deli_q1a", "orientation": "portrait",
		"elements": []map[string]any{
			{"id": "q1", "type": "qrcode", "x": 0, "y": 0, "size": 40},
			{"id": "q2", "type": "qrcode", "x": 0, "y": 40, "size": 40},
		},
	})
	if status != http.StatusBadRequest {
		t.Fatalf("多二维码期望 400, got %d body=%s", status, raw)
	}
	errResp := decode[apiError](t, raw)
	if errResp.Error.Code != "LABEL_TEMPLATE_INVALID" {
		t.Fatalf("错误码异常: %s", errResp.Error.Code)
	}

	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/admin/users", map[string]any{
		"username": "alice", "display_name": "Alice", "password": "alice12345",
	})
	if status != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "POST", base+"/members", map[string]any{
		"username": "alice", "role": "member",
	})
	if status != http.StatusNoContent && status != http.StatusCreated {
		t.Fatalf("add member status=%d body=%s", status, raw)
	}
	alice := newClient(t)
	status, raw = do(t, alice, "POST", srv.URL+"/api/v1/auth/login", map[string]any{
		"username": "alice", "password": "alice12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("alice login status=%d body=%s", status, raw)
	}

	status, raw = do(t, alice, "GET", srv.URL+base+"/label-templates", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("member list status=%d body=%s", status, raw)
	}
	status, _ = do(t, alice, "POST", srv.URL+base+"/label-templates", map[string]any{
		"kind": "item", "name": "member 模版", "paper_size": "deli_q1a", "orientation": "portrait",
		"elements": []map[string]any{{"id": "q1", "type": "qrcode", "x": 0, "y": 0, "size": 40}},
	}, map[string]string{"X-CSRF-Token": csrfFor(t, alice, srv.URL)})
	if status != http.StatusForbidden {
		t.Fatalf("member create 期望 403, got %d", status)
	}
}

func TestLabelTemplateBackground(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	landscapeElements := []map[string]any{
		{"id": "q1", "type": "qrcode", "x": 8, "y": 10, "size": 76},
		{"id": "t1", "type": "text", "variable": "item.class_name", "x": 92, "y": 8, "width": 124, "height": 36, "align": "left", "font_size": 22, "bold": true},
		{"id": "t2", "type": "text", "variable": "item.class_description", "x": 92, "y": 48, "width": 124, "height": 40, "align": "left", "font_size": 13},
	}
	portraitElements := []map[string]any{
		{"id": "q1", "type": "qrcode", "x": 12, "y": 8, "size": 72},
		{"id": "t1", "type": "text", "variable": "item.class_name", "x": 4, "y": 88, "width": 88, "height": 48, "align": "center", "font_size": 18, "bold": true},
		{"id": "t2", "type": "text", "variable": "item.class_description", "x": 4, "y": 142, "width": 88, "height": 60, "align": "center", "font_size": 12},
	}

	status, raw := doing(t, admin, srv.URL, "POST", base+"/label-templates", map[string]any{
		"kind":        "item",
		"name":        "背景测试",
		"paper_size":  "deli_q1a",
		"orientation": "landscape",
		"elements":    landscapeElements,
		"background":  map[string]any{"kind": "builtin", "builtin": "parchment-scroll"},
	})
	if status != http.StatusCreated {
		t.Fatalf("create with background status=%d body=%s", status, raw)
	}
	created := decode[labelTemplateResp](t, raw)
	if created.Background.Kind != "builtin" || created.Background.Builtin != "parchment-scroll" {
		t.Fatalf("创建背景返回异常: %+v", created.Background)
	}

	status, raw = doing(t, admin, srv.URL, "POST", base+"/label-templates", map[string]any{
		"kind": "item", "name": "非法背景", "paper_size": "deli_q1a", "orientation": "landscape",
		"elements": landscapeElements, "background": map[string]any{"kind": "builtin", "builtin": "unknown"},
	})
	if status != http.StatusBadRequest {
		t.Fatalf("非法内置背景期望 400, got %d body=%s", status, raw)
	}
	if errResp := decode[apiError](t, raw); errResp.Error.Code != "LABEL_TEMPLATE_BACKGROUND_INVALID" {
		t.Fatalf("非法内置背景错误码异常: %s", errResp.Error.Code)
	}

	// 正确尺寸 240×96 上传
	status, raw = uploadLabelTemplateBackground(t, admin, srv.URL, wsID, created.ID, "bg.png", "image/png", labelPngBytes(t, 240, 96))
	if status != http.StatusOK {
		t.Fatalf("upload background status=%d body=%s", status, raw)
	}
	uploaded := decode[labelTemplateResp](t, raw)
	if uploaded.Background.Kind != "upload" {
		t.Fatalf("上传后背景类型异常: %+v", uploaded.Background)
	}

	// 读取背景图
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/label-templates/%d/background", created.ID), nil, nil)
	if status != http.StatusOK {
		t.Fatalf("get background status=%d body=%s", status, raw)
	}
	if len(raw) == 0 {
		t.Fatal("背景图片内容为空")
	}

	// 尺寸不符
	status, raw = uploadLabelTemplateBackground(t, admin, srv.URL, wsID, created.ID, "bad.png", "image/png", labelPngBytes(t, 96, 240))
	if status != http.StatusBadRequest {
		t.Fatalf("尺寸不符期望 400, got %d body=%s", status, raw)
	}
	if errResp := decode[apiError](t, raw); errResp.Error.Code != "LABEL_TEMPLATE_BACKGROUND_DIMENSIONS" {
		t.Fatalf("尺寸不符错误码异常: %s", errResp.Error.Code)
	}

	// 非图片格式与超大文件
	status, raw = uploadLabelTemplateBackground(t, admin, srv.URL, wsID, created.ID, "bad.svg", "image/svg+xml", []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`))
	if status != http.StatusBadRequest {
		t.Fatalf("非法格式期望 400, got %d body=%s", status, raw)
	}
	if errResp := decode[apiError](t, raw); errResp.Error.Code != "LABEL_TEMPLATE_BACKGROUND_INVALID" {
		t.Fatalf("非法格式错误码异常: %s", errResp.Error.Code)
	}
	status, raw = uploadLabelTemplateBackground(t, admin, srv.URL, wsID, created.ID, "big.png", "image/png", make([]byte, 2*1024*1024+1))
	if status != http.StatusBadRequest {
		t.Fatalf("超大文件期望 400, got %d body=%s", status, raw)
	}
	if errResp := decode[apiError](t, raw); errResp.Error.Code != "LABEL_TEMPLATE_BACKGROUND_TOO_LARGE" {
		t.Fatalf("超大文件错误码异常: %s", errResp.Error.Code)
	}

	// 切换方向但保留上传背景应失败
	status, raw = doing(t, admin, srv.URL, "PATCH", base+fmt.Sprintf("/label-templates/%d", created.ID), map[string]any{
		"orientation": "portrait",
		"elements":    portraitElements,
	})
	if status != http.StatusBadRequest {
		t.Fatalf("带上传背景切换方向期望 400, got %d body=%s", status, raw)
	}
	if errResp := decode[apiError](t, raw); errResp.Error.Code != "LABEL_TEMPLATE_BACKGROUND_DIMENSIONS" {
		t.Fatalf("切换方向错误码异常: %s", errResp.Error.Code)
	}

	// 同时清除背景并切换方向应成功，背景读取 404
	status, raw = doing(t, admin, srv.URL, "PATCH", base+fmt.Sprintf("/label-templates/%d", created.ID), map[string]any{
		"orientation": "portrait",
		"elements":    portraitElements,
		"background":  map[string]any{"kind": "none"},
	})
	if status != http.StatusOK {
		t.Fatalf("清除背景切换方向 status=%d body=%s", status, raw)
	}
	cleared := decode[labelTemplateResp](t, raw)
	if cleared.Background.Kind != "none" {
		t.Fatalf("清除后背景异常: %+v", cleared.Background)
	}
	status, _ = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/label-templates/%d/background", created.ID), nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("清除后读取背景期望 404, got %d", status)
	}

	// 成员只读可读背景图但不可上传
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/admin/users", map[string]any{
		"username": "bguser", "display_name": "BG", "password": "bguser12345",
	})
	if status != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "POST", base+"/members", map[string]any{
		"username": "bguser", "role": "member",
	})
	if status != http.StatusNoContent && status != http.StatusCreated {
		t.Fatalf("add member status=%d body=%s", status, raw)
	}
	member := newClient(t)
	status, raw = do(t, member, "POST", srv.URL+"/api/v1/auth/login", map[string]any{
		"username": "bguser", "password": "bguser12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("member login status=%d body=%s", status, raw)
	}
	status, raw = uploadLabelTemplateBackgroundAs(t, member, srv.URL, wsID, created.ID, "bg.png", "image/png", labelPngBytes(t, 96, 240), map[string]string{"X-CSRF-Token": csrfFor(t, member, srv.URL)})
	if status != http.StatusForbidden {
		t.Fatalf("member 上传背景期望 403, got %d body=%s", status, raw)
	}
}
