package httpapi_test

import (
	"bytes"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"testing"
)

type containerTypeItem struct {
	ID             int64        `json:"id"`
	WorkspaceID    int64        `json:"workspace_id"`
	Name           string       `json:"name"`
	Icon           labelIconRef `json:"icon"`
	ContainerCount int64        `json:"container_count"`
}

type containerNode struct {
	ID       int64  `json:"id"`
	ParentID int64  `json:"parent_id"`
	Name     string `json:"name"`
	Type     struct {
		ID   int64        `json:"id"`
		Name string       `json:"name"`
		Icon labelIconRef `json:"icon"`
	} `json:"type"`
	Children []containerNode `json:"children"`
}

func listContainerTypes(t *testing.T, client *http.Client, serverURL string, wsID int64) []containerTypeItem {
	t.Helper()
	status, raw := do(t, client, "GET", fmt.Sprintf("%s/api/v1/workspaces/%d/container-types", serverURL, wsID), nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list container types status=%d body=%s", status, raw)
	}
	return decode[[]containerTypeItem](t, raw)
}

func findContainerType(t *testing.T, list []containerTypeItem, name string) containerTypeItem {
	t.Helper()
	for _, item := range list {
		if item.Name == name {
			return item
		}
	}
	t.Fatalf("未找到货柜类型 %q", name)
	return containerTypeItem{}
}

func uploadContainerIcon(t *testing.T, client *http.Client, serverURL string, wsID int64, filename string, contentType string, data []byte) (int, []byte) {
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
	req, err := http.NewRequest("POST", fmt.Sprintf("%s/api/v1/workspaces/%d/container-icons", serverURL, wsID), &buf)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("X-CSRF-Token", csrfFor(t, client, serverURL))
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("upload container icon: %v", err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func TestBuiltinContainerTypes(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)

	types := listContainerTypes(t, admin, srv.URL, wsID)
	if len(types) != 6 {
		t.Fatalf("内置类型数量应为 6, got %d: %+v", len(types), types)
	}
	expected := []string{"柜子", "箱子", "抽屉", "架子", "收纳盒", "其他"}
	for i, name := range expected {
		if types[i].Name != name {
			t.Fatalf("第 %d 个类型应为 %q, got %q", i, name, types[i].Name)
		}
		if types[i].Icon.Kind != "builtin" || types[i].Icon.Key == "" {
			t.Fatalf("内置类型图标异常: %+v", types[i])
		}
	}

	// 新建工作空间同样自动创建 6 个类型
	status, raw := doing(t, admin, srv.URL, "POST", "/api/v1/workspaces", map[string]any{"name": "第二个库"})
	if status != http.StatusCreated {
		t.Fatalf("create workspace status=%d body=%s", status, raw)
	}
	other := decode[workspaceItem](t, raw)
	otherTypes := listContainerTypes(t, admin, srv.URL, other.ID)
	if len(otherTypes) != 6 {
		t.Fatalf("新工作空间内置类型数量应为 6, got %d", len(otherTypes))
	}
}

func TestContainerFlow(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	types := listContainerTypes(t, admin, srv.URL, wsID)
	cabinet := findContainerType(t, types, "柜子")
	box := findContainerType(t, types, "箱子")

	status, raw := doing(t, admin, srv.URL, "POST", base+"/containers", map[string]any{
		"name": "工具柜", "container_type_id": cabinet.ID, "description": "东墙",
	})
	if status != http.StatusCreated {
		t.Fatalf("create root status=%d body=%s", status, raw)
	}
	root := decode[containerNode](t, raw)
	if root.Type.ID != cabinet.ID || root.Type.Icon.Key != "Box" {
		t.Fatalf("根容器类型信息异常: %+v", root.Type)
	}

	status, raw = doing(t, admin, srv.URL, "POST", base+"/containers", map[string]any{
		"name": "螺丝箱", "container_type_id": box.ID, "parent_id": root.ID,
	})
	if status != http.StatusCreated {
		t.Fatalf("create child status=%d body=%s", status, raw)
	}
	child := decode[containerNode](t, raw)

	status, raw = do(t, admin, "GET", srv.URL+base+"/containers", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("tree status=%d body=%s", status, raw)
	}
	tree := decode[[]containerNode](t, raw)
	if len(tree) != 1 || len(tree[0].Children) != 1 || tree[0].Children[0].ID != child.ID {
		t.Fatalf("容器树结构异常: %s", raw)
	}

	// 同级重名
	status, raw = doing(t, admin, srv.URL, "POST", base+"/containers", map[string]any{
		"name": "螺丝箱", "container_type_id": box.ID, "parent_id": root.ID,
	})
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "CONTAINER_NAME_EXISTS" {
		t.Fatalf("重名容器期望 409, got %d %s", status, raw)
	}

	// 移动到自身后代成环
	status, raw = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/containers/%d/move", root.ID),
		map[string]any{"parent_id": child.ID})
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "CONTAINER_CYCLE" {
		t.Fatalf("成环移动期望 400, got %d %s", status, raw)
	}

	// 移动子容器到根
	status, raw = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/containers/%d/move", child.ID),
		map[string]any{"parent_id": 0})
	if status != http.StatusOK {
		t.Fatalf("move to root status=%d body=%s", status, raw)
	}
	moved := decode[containerNode](t, raw)
	if moved.ParentID != 0 {
		t.Fatalf("移动后父节点应为 0, got %d", moved.ParentID)
	}

	// 修改类型
	status, raw = doing(t, admin, srv.URL, "PATCH", base+fmt.Sprintf("/containers/%d", child.ID),
		map[string]any{"container_type_id": cabinet.ID, "name": "螺丝柜"})
	if status != http.StatusOK {
		t.Fatalf("update container status=%d body=%s", status, raw)
	}
	updated := decode[containerNode](t, raw)
	if updated.Type.ID != cabinet.ID || updated.Name != "螺丝柜" {
		t.Fatalf("修改结果异常: %+v", updated)
	}

	// 跨工作空间访问
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/workspaces", map[string]any{"name": "隔离库"})
	other := decode[workspaceItem](t, raw)
	status, raw = doing(t, admin, srv.URL, "PATCH",
		fmt.Sprintf("/api/v1/workspaces/%d/containers/%d", other.ID, child.ID),
		map[string]any{"name": "越权"})
	if status != http.StatusNotFound {
		t.Fatalf("跨工作空间修改期望 404, got %d %s", status, raw)
	}

	// 级联删除根容器（此时子树为空，先挂回子容器）
	status, _ = doing(t, admin, srv.URL, "POST", base+fmt.Sprintf("/containers/%d/move", child.ID),
		map[string]any{"parent_id": root.ID})
	if status != http.StatusOK {
		t.Fatalf("move child back status=%d", status)
	}
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/containers/%d", root.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete root status=%d body=%s", status, raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+base+"/containers", nil, nil)
	if status != http.StatusOK || len(decode[[]containerNode](t, raw)) != 0 {
		t.Fatalf("删除后容器树应为空: %d %s", status, raw)
	}
}

func TestContainerTypeDeletion(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	types := listContainerTypes(t, admin, srv.URL, wsID)
	cabinet := findContainerType(t, types, "柜子")

	// 空的自定义类型可删除
	status, raw := doing(t, admin, srv.URL, "POST", base+"/container-types", map[string]any{"name": "临时类型"})
	if status != http.StatusCreated {
		t.Fatalf("create type status=%d body=%s", status, raw)
	}
	temp := decode[containerTypeItem](t, raw)
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/container-types/%d", temp.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete empty type status=%d body=%s", status, raw)
	}

	// 使用中的类型不可删除
	status, raw = doing(t, admin, srv.URL, "POST", base+"/containers", map[string]any{
		"name": "工具柜", "container_type_id": cabinet.ID,
	})
	if status != http.StatusCreated {
		t.Fatalf("create container status=%d body=%s", status, raw)
	}
	container := decode[containerNode](t, raw)
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/container-types/%d", cabinet.ID), nil)
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "CONTAINER_TYPE_IN_USE" {
		t.Fatalf("删除使用中类型期望 409, got %d %s", status, raw)
	}

	// 删除容器后类型可删除
	status, _ = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/containers/%d", container.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete container status=%d", status)
	}
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/container-types/%d", cabinet.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("清空后删除类型 status=%d body=%s", status, raw)
	}
}

func TestContainerPermissions(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	types := listContainerTypes(t, admin, srv.URL, wsID)
	other := findContainerType(t, types, "其他")

	status, raw := doing(t, admin, srv.URL, "POST", "/api/v1/admin/users", map[string]any{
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

	status, _ = do(t, alice, "GET", srv.URL+base+"/containers", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("成员读取容器期望 200, got %d", status)
	}
	status, _ = doing(t, alice, srv.URL, "POST", base+"/containers", map[string]any{
		"name": "越权", "container_type_id": other.ID,
	})
	if status != http.StatusForbidden {
		t.Fatalf("成员创建容器期望 403, got %d", status)
	}
	status, _ = doing(t, alice, srv.URL, "POST", base+"/container-types", map[string]any{"name": "越权类型"})
	if status != http.StatusForbidden {
		t.Fatalf("成员创建类型期望 403, got %d", status)
	}
}

func TestContainerIcons(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)
	img := pngBytes(t)

	status, raw := uploadContainerIcon(t, admin, srv.URL, wsID, "box.png", "image/png", img)
	if status != http.StatusCreated {
		t.Fatalf("upload icon status=%d body=%s", status, raw)
	}
	icon := decode[labelIconItem](t, raw)

	status, raw = doing(t, admin, srv.URL, "POST", base+"/container-types", map[string]any{
		"name": "自定义类型", "icon": map[string]any{"kind": "upload", "id": icon.ID},
	})
	if status != http.StatusCreated {
		t.Fatalf("create type with icon status=%d body=%s", status, raw)
	}
	typ := decode[containerTypeItem](t, raw)
	if typ.Icon.Kind != "upload" || typ.Icon.ID == nil || *typ.Icon.ID != icon.ID {
		t.Fatalf("类型图标异常: %+v", typ.Icon)
	}

	// 下载图标
	status, raw = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/container-icons/%d", icon.ID), nil, nil)
	if status != http.StatusOK || !bytes.Equal(raw, img) {
		t.Fatalf("下载图标异常: status=%d size=%d", status, len(raw))
	}

	// 被引用不可删
	status, raw = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/container-icons/%d", icon.ID), nil)
	if status != http.StatusConflict || decode[apiError](t, raw).Error.Code != "CONTAINER_ICON_IN_USE" {
		t.Fatalf("删除被引用图标期望 409, got %d %s", status, raw)
	}

	// SVG 拒绝
	status, raw = uploadContainerIcon(t, admin, srv.URL, wsID, "x.svg", "image/svg+xml",
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`))
	if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "CONTAINER_ICON_TYPE_UNSUPPORTED" {
		t.Fatalf("SVG 期望 400, got %d %s", status, raw)
	}

	// 删除类型后无引用图标被清理
	status, _ = doing(t, admin, srv.URL, "DELETE", base+fmt.Sprintf("/container-types/%d", typ.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete empty type status=%d", status)
	}
	status, _ = do(t, admin, "GET", srv.URL+base+fmt.Sprintf("/container-icons/%d", icon.ID), nil, nil)
	if status != http.StatusNotFound {
		t.Fatalf("类型删除后图标应被清理, got %d", status)
	}
}
