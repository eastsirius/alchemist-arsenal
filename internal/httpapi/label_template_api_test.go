package httpapi_test

import (
	"fmt"
	"net/http"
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

type labelTemplateResp struct {
	ID          int64                      `json:"id"`
	WorkspaceID int64                      `json:"workspace_id"`
	Kind        string                     `json:"kind"`
	Name        string                     `json:"name"`
	PaperSize   string                     `json:"paper_size"`
	Orientation string                     `json:"orientation"`
	Elements    []labelTemplateElementResp `json:"elements"`
}

func TestLabelTemplateDefaultsAndCRUD(t *testing.T) {
	srv, admin, wsID := setupLabelServer(t)
	base := fmt.Sprintf("/api/v1/workspaces/%d", wsID)

	status, raw := do(t, admin, "GET", srv.URL+base+"/label-templates", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list defaults status=%d body=%s", status, raw)
	}
	defaults := decode[[]labelTemplateResp](t, raw)
	if len(defaults) != 2 {
		t.Fatalf("默认模版数量=%d body=%s", len(defaults), raw)
	}
	kinds := map[string]bool{}
	for _, tpl := range defaults {
		kinds[tpl.Kind] = true
		if tpl.PaperSize != "deli_q1a" || tpl.Orientation != "portrait" || len(tpl.Elements) == 0 {
			t.Fatalf("默认模版异常: %+v", tpl)
		}
	}
	if !kinds["item"] || !kinds["container"] {
		t.Fatalf("缺少默认模版类型: %+v", kinds)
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
	if len(filtered) != 1 || filtered[0].Kind != "container" {
		t.Fatalf("类型筛选异常: %+v", filtered)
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
	if got := decode[[]labelTemplateResp](t, raw); len(got) != 2 {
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
