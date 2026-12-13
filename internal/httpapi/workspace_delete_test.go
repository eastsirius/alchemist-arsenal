package httpapi_test

import (
	"fmt"
	"net/http"
	"testing"
)

func TestDeleteWorkspace(t *testing.T) {
	srv, admin, personalID := setupLabelServer(t)

	status, raw := doing(t, admin, srv.URL, "POST", "/api/v1/workspaces", map[string]any{
		"name": "待删除军火库", "description": "级联删除测试",
	})
	if status != http.StatusCreated {
		t.Fatalf("create workspace status=%d body=%s", status, raw)
	}
	target := decode[workspaceItem](t, raw)
	base := fmt.Sprintf("/api/v1/workspaces/%d", target.ID)

	// 标签类型、标签与上传图标
	status, raw = doing(t, admin, srv.URL, "POST", base+"/label-types", map[string]any{"name": "工具"})
	if status != http.StatusCreated {
		t.Fatalf("create label type status=%d body=%s", status, raw)
	}
	labelType := decode[labelTypeItem](t, raw)
	status, raw = doing(t, admin, srv.URL, "POST",
		base+fmt.Sprintf("/label-types/%d/labels", labelType.ID), map[string]any{"name": "电钻"})
	if status != http.StatusCreated {
		t.Fatalf("create label status=%d body=%s", status, raw)
	}
	status, raw = uploadIcon(t, admin, srv.URL, target.ID, "icon.png", "image/png", pngBytes(t))
	if status != http.StatusCreated {
		t.Fatalf("upload icon status=%d body=%s", status, raw)
	}

	// 容器、物品类与物品
	containerID := createItemTestContainer(t, admin, srv.URL, target.ID, "测试柜")
	class := createItemTestClass(t, admin, srv.URL, target.ID, map[string]any{
		"name": "测试物品类", "description": "删除测试", "unit_price_cents": 100,
	})
	createItemTestItems(t, admin, srv.URL, target.ID, class.ID, containerID, 2, "删除测试")

	// 概览统计
	status, raw = do(t, admin, "GET", srv.URL+base+"/stats", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("stats status=%d body=%s", status, raw)
	}
	stats := decode[struct {
		ItemTotal      int64 `json:"item_total"`
		ItemInUse      int64 `json:"item_in_use"`
		ItemOutStock   int64 `json:"item_out_stock"`
		ItemDeprecated int64 `json:"item_deprecated"`
		ItemClasses    int64 `json:"item_classes"`
		Containers     int64 `json:"containers"`
		Labels         int64 `json:"labels"`
		Members        int64 `json:"members"`
	}](t, raw)
	if stats.ItemTotal != 2 || stats.ItemInUse != 2 || stats.ItemOutStock != 0 ||
		stats.ItemDeprecated != 0 || stats.ItemClasses != 1 || stats.Containers != 1 ||
		stats.Labels != 1 || stats.Members != 1 {
		t.Fatalf("统计结果异常: %+v", stats)
	}

	// 非所有者不能删除
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/admin/users", map[string]any{
		"username": "deleter", "display_name": "测试成员", "password": "deleter12345",
	})
	if status != http.StatusCreated {
		t.Fatalf("create user status=%d body=%s", status, raw)
	}
	status, raw = doing(t, admin, srv.URL, "POST",
		fmt.Sprintf("/api/v1/workspaces/%d/members", target.ID),
		map[string]any{"username": "deleter", "role": "member"})
	if status != http.StatusNoContent {
		t.Fatalf("add member status=%d body=%s", status, raw)
	}
	member := newClient(t)
	status, raw = do(t, member, "POST", srv.URL+"/api/v1/auth/login", map[string]any{
		"username": "deleter", "password": "deleter12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("member login status=%d body=%s", status, raw)
	}
	status, raw = doing(t, member, srv.URL, "DELETE", "/api/v1/workspaces/"+itoa(target.ID), nil)
	if status != http.StatusForbidden {
		t.Fatalf("非所有者删除期望 403, got %d body=%s", status, raw)
	}

	// 所有者删除
	status, raw = doing(t, admin, srv.URL, "DELETE", "/api/v1/workspaces/"+itoa(target.ID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete workspace status=%d body=%s", status, raw)
	}
	for _, path := range []string{base, base + "/label-types", base + "/containers", base + "/items"} {
		status, _ = do(t, admin, "GET", srv.URL+path, nil, nil)
		if status != http.StatusNotFound {
			t.Fatalf("%s 删除后期望 404, got %d", path, status)
		}
	}

	// 其他军火库不受影响
	status, raw = do(t, admin, "GET", fmt.Sprintf("%s/api/v1/workspaces/%d", srv.URL, personalID), nil, nil)
	if status != http.StatusOK {
		t.Fatalf("个人军火库不应受影响: %d %s", status, raw)
	}

	// 删除最后一个军火库后，/me 自动重建个人军火库
	status, raw = doing(t, admin, srv.URL, "DELETE", fmt.Sprintf("/api/v1/workspaces/%d", personalID), nil)
	if status != http.StatusNoContent {
		t.Fatalf("delete personal workspace status=%d body=%s", status, raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/me", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me after delete status=%d body=%s", status, raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/workspaces", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("list after recreate status=%d body=%s", status, raw)
	}
	list := decode[[]workspaceItem](t, raw)
	if len(list) != 1 || list[0].Name != "我的军火库" {
		t.Fatalf("自动重建个人军火库异常: %s", raw)
	}
}
