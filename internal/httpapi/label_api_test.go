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
	"net/http/httptest"
	"net/textproto"
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
)

type labelTypeItem struct {
	ID          int64  `json:"id"`
	WorkspaceID int64  `json:"workspace_id"`
	Name        string `json:"name"`
	LabelCount  int64  `json:"label_count"`
}

type labelIconRef struct {
	Kind string `json:"kind"`
	Key  string `json:"key"`
	ID   *int64 `json:"id"`
}

type labelNode struct {
	ID       int64        `json:"id"`
	ParentID int64        `json:"parent_id"`
	Name     string       `json:"name"`
	Icon     labelIconRef `json:"icon"`
	Children []labelNode  `json:"children"`
}

type labelIconItem struct {
	ID        int64  `json:"id"`
	Mime      string `json:"mime"`
	SizeBytes int64  `json:"size_bytes"`
}

type apiError struct {
	Error struct {
		Code string `json:"code"`
	} `json:"error"`
}

func setupLabelServer(t *testing.T) (*httptest.Server, *http.Client, int64) {
	t.Helper()
	srv := newTestServer(t, config.ModeStandalone)
	admin := newClient(t)
	status, raw := do(t, admin, "POST", srv.URL+"/api/v1/setup/admin", map[string]any{
		"password": "admin12345", "display_name": "管理员",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("setup admin status=%d body=%s", status, raw)
	}
	do(t, admin, "GET", srv.URL+"/api/v1/me", nil, nil)
	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/workspaces", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list workspaces status=%d body=%s", status, raw)
	}
	list := decode[[]workspaceItem](t, raw)
	if len(list) == 0 {
		t.Fatalf("缺少默认军火库: %s", raw)
	}
	return srv, admin, list[0].ID
}

func pngBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func uploadIcon(t *testing.T, client *http.Client, serverURL string, wsID int64, filename string, contentType string, data []byte) (int, []byte) {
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
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/workspaces/%d/label-icons", serverURL, wsID), &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-CSRF-Token", csrfFor(t, client, serverURL))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("upload icon: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func TestLabelFlow(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)

	status, raw := doing(t, admin, srv.URL, "POST", base+"/label-types", map[string]any{
		"name": "工具", "description": "工具类标签",
	})
	if status != http.StatusCreated {
		t.Fatalf("create type status=%d body=%s", status, raw)
	}
	typ := decode[labelTypeItem](t, raw)

	status, raw = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/label-types/%d/labels", typ.ID), map[string]any{
		"name": "电动工具", "description": "带电池的工具",
	})
	if status != http.StatusCreated {
		t.Fatalf("create root label status=%d body=%s", status, raw)
	}
	root := decode[labelNode](t, raw)
	if root.Icon.Kind != "builtin" || root.Icon.Key != "CollectionTag" {
		t.Fatalf("默认图标异常: %+v", root.Icon)
	}

	status, raw = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/label-types/%d/labels", typ.ID), map[string]any{
		"name": "电钻", "parent_id": root.ID,
	})
	if status != http.StatusCreated {
		t.Fatalf("create child status=%d body=%s", status, raw)
	}
	child := decode[labelNode](t, raw)

	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/label-types/%d/labels", typ.ID), nil, nil)
	if status != http.StatusOK {
		t.Fatalf("tree status=%d body=%s", status, raw)
	}
	tree := decode[[]labelNode](t, raw)
	if len(tree) != 1 || len(tree[0].Children) != 1 || tree[0].Children[0].ID != child.ID {
		t.Fatalf("树结构异常: %s", raw)
	}

	// 同级重名
	status, raw = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/label-types/%d/labels", typ.ID), map[string]any{
		"name": "电钻", "parent_id": root.ID,
	})
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "LABEL_NAME_EXISTS" {
		t.Fatalf("重名标签期望 409, got %d %s", status, raw)
	}

	// 类型重名
	status, raw = doing(t, admin, srv.URL, "POST", base+"/label-types", map[string]any{"name": "工具"})
	if status != http.StatusConflict {
		t.Fatalf("重名类型期望 409, got %d %s", status, raw)
	}

	// 成环移动
	status, raw = doing(t, admin, srv.URL, "PATCH",
		base+fmt.Sprintf("/label-types/%d/labels/%d", typ.ID, root.ID),
		map[string]any{"parent_id": child.ID})
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "LABEL_CYCLE" {
		t.Fatalf("成环移动期望 400, got %d %s", status, raw)
	}

	// 跨工作空间隔离
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/workspaces", map[string]any{"name": "另一个库"})
	if status != http.StatusCreated {
		t.Fatalf("create second workspace status=%d body=%s", status, raw)
	}
	other := decode[workspaceItem](t, raw)
	status, raw = do(t, admin, "GET", srv.URL+fmt.Sprintf("/api/v1/workspaces/%d/label-types/%d/labels", other.ID, typ.ID), nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("跨工作空间访问期望 404, got %d %s", status, raw)
	}

	// 级联删除类型
	status, raw = doing(t, admin, srv.URL, "DELETE", base+"/label-types/"+itoa(typ.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete type status=%d body=%s", status, raw)
	}
	status, _ = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/label-types/%d/labels", typ.ID), nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("删除后查询期望 404, got %d", status)
	}
}

func TestLabelPermissions(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)

	status, raw := doing(t, admin, srv.URL, "POST", base+"/label-types", map[string]any{"name": "工具"})
	if status != http.StatusCreated {
		t.Fatalf("create type status=%d body=%s", status, raw)
	}
	typ := decode[labelTypeItem](t, raw)
	status, raw = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/label-types/%d/labels", typ.ID), map[string]any{"name": "电钻"})
	if status != http.StatusCreated {
		t.Fatalf("create label status=%d body=%s", status, raw)
	}
	label := decode[labelNode](t, raw)

	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/admin/users", map[string]any{
		"username": "alice", "display_name": "爱丽丝", "password": "alice12345",
	})
	if status != http.StatusCreated {
		t.Fatalf("create alice status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "POST", base+"/members", map[string]any{
		"username": "alice", "role": "member",
	})
	if status != http.StatusNoContent {
		t.Fatalf("invite alice status=%d body=%s", status, raw)
	}
	alice := newClient(t)
	status, raw = do(t, alice, "POST", srv.URL+"/api/v1/auth/login", map[string]any{
		"username": "alice", "password": "alice12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("alice login status=%d body=%s", status, raw)
	}
	do(t, alice, "GET", srv.URL+"/api/v1/me", nil, nil)

	status, _ = do(t, alice, "GET", srv.URL+base+"/label-types", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("成员读取类型期望 200, got %d", status)
	}
	status, _ = do(t, alice, "GET", srv.URL+base+fmt.Sprintf("/label-types/%d/labels", typ.ID), nil, nil)
	if status != http.StatusOK {
		t.Fatalf("成员读取标签树期望 200, got %d", status)
	}
	status, _ = doing(t, alice, srv.URL, "POST", base+"/label-types", map[string]any{"name": "越权"})
	if status != http.StatusForbidden {
		t.Fatalf("成员创建类型期望 403, got %d", status)
	}
	status, _ = doing(t, alice, srv.URL, "PATCH",
		base+fmt.Sprintf("/label-types/%d/labels/%d", typ.ID, label.ID), map[string]any{"name": "改名"})
	if status != http.StatusForbidden {
		t.Fatalf("成员修改标签期望 403, got %d", status)
	}
	status, _ = doing(t, alice, srv.URL, "DELETE",
		base+fmt.Sprintf("/label-types/%d/labels/%d", typ.ID, label.ID), nil)
	if status != http.StatusForbidden {
		t.Fatalf("成员删除标签期望 403, got %d", status)
	}
	status, _ = uploadIcon(t, alice, srv.URL, wsID, "a.png", "image/png", pngBytes(t))
	if status != http.StatusForbidden {
		t.Fatalf("成员上传图标期望 403, got %d", status)
	}
}

func TestLabelIcons(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)

	status, raw := doing(t, admin, srv.URL, "POST", base+"/label-types", map[string]any{"name": "工具"})
	if status != http.StatusCreated {
		t.Fatalf("create type status=%d body=%s", status, raw)
	}
	typ := decode[labelTypeItem](t, raw)

	// 内置图标目录
	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/system/label-icons", nil, nil)
	if status != http.StatusOK || !bytes.Contains(raw, []byte(`"CollectionTag"`)) {
		t.Fatalf("内置图标目录异常: %d %s", status, raw)
	}

	// 上传合法 PNG
	img := pngBytes(t)
	status, raw = uploadIcon(t, admin, srv.URL, wsID, "icon.png", "image/png", img)
	if status != http.StatusCreated {
		t.Fatalf("upload png status=%d body=%s", status, raw)
	}
	icon := decode[labelIconItem](t, raw)
	if icon.Mime != "image/png" || icon.SizeBytes != int64(len(img)) {
		t.Fatalf("图标元数据异常: %+v", icon)
	}

	// 用上传图标创建标签
	status, raw = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/label-types/%d/labels", typ.ID), map[string]any{
		"name": "带图标", "icon": map[string]any{"kind": "upload", "id": icon.ID},
	})
	if status != http.StatusCreated {
		t.Fatalf("create label with icon status=%d body=%s", status, raw)
	}
	label := decode[labelNode](t, raw)
	if label.Icon.Kind != "upload" || label.Icon.ID == nil || *label.Icon.ID != icon.ID {
		t.Fatalf("标签图标异常: %+v", label.Icon)
	}

	// 下载图标
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/label-icons/%d", icon.ID), nil, nil)
	if status != http.StatusOK || !bytes.Equal(raw, img) {
		t.Fatalf("下载图标异常: status=%d size=%d", status, len(raw))
	}

	// 被引用时不可删除
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/label-icons/%d", icon.ID), nil)
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "LABEL_ICON_IN_USE" {
		t.Fatalf("删除被引用图标期望 409, got %d %s", status, raw)
	}

	// 未引用图标可删除
	status, raw = uploadIcon(t, admin, srv.URL, wsID, "orphan.png", "image/png", img)
	if status != http.StatusCreated {
		t.Fatalf("upload orphan status=%d body=%s", status, raw)
	}
	orphan := decode[labelIconItem](t, raw)
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/label-icons/%d", orphan.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("删除未引用图标 status=%d body=%s", status, raw)
	}
	status, _ = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/label-icons/%d", orphan.ID), nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("已删除图标期望 404, got %d", status)
	}

	// SVG 拒绝
	status, raw = uploadIcon(t, admin, srv.URL, wsID, "x.svg", "image/svg+xml",
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`))
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "LABEL_ICON_TYPE_UNSUPPORTED" {
		t.Fatalf("SVG 期望 400, got %d %s", status, raw)
	}

	// 超大文件拒绝
	status, raw = uploadIcon(t, admin, srv.URL, wsID, "big.png", "image/png", bytes.Repeat([]byte{0x89}, 512*1024+1))
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "LABEL_ICON_TOO_LARGE" {
		t.Fatalf("超大图标期望 400, got %d %s", status, raw)
	}

	// 删除标签后，其图标应被清理
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/label-types/%d/labels/%d", typ.ID, label.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete label status=%d body=%s", status, raw)
	}
	status, _ = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/label-icons/%d", icon.ID), nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("标签删除后图标应被清理, got %d", status)
	}
}
