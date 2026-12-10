package httpapi_test

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"gitee.com/eastsirius/alchemist-arsenal/internal/app"
	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
)

func newTestServer(t *testing.T, mode string) *httptest.Server {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Defaults()
	cfg.Version = "test"
	cfg.AppMode = mode
	cfg.DataDir = dir
	cfg.DBDriver = "sqlite"
	cfg.DBPath = filepath.Join(dir, "db", "test.db")
	cfg.ObjectStore = "local"
	cfg.ObjectLocal = filepath.Join(dir, "objects")
	cfg.SessionTTL = time.Hour
	cfg.I18nDefault = "zh-CN"

	logger := slog.New(slog.NewTextHandler(io.Discard, &slog.HandlerOptions{Level: slog.LevelError}))
	application, err := app.New(cfg, logger)
	if err != nil {
		t.Fatalf("app.New: %v", err)
	}
	srv := httptest.NewServer(application.Router)
	t.Cleanup(func() {
		srv.Close()
		_ = application.Close()
	})
	return srv
}

func newClient(t *testing.T) *http.Client {
	t.Helper()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatalf("cookiejar: %v", err)
	}
	return &http.Client{Jar: jar, Timeout: 10 * time.Second}
}

func do(t *testing.T, client *http.Client, method, rawURL string, body any, headers map[string]string) (int, []byte) {
	t.Helper()
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal body: %v", err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, rawURL, reader)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, rawURL, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, raw
}

func csrfFor(t *testing.T, client *http.Client, serverURL string) string {
	t.Helper()
	u, err := url.Parse(serverURL)
	if err != nil {
		t.Fatalf("parse url: %v", err)
	}
	for _, cookie := range client.Jar.Cookies(u) {
		if cookie.Name == "arsenal_csrf" {
			return cookie.Value
		}
	}
	return ""
}

func doing(t *testing.T, client *http.Client, serverURL, method, path string, body any) (int, []byte) {
	t.Helper()
	return do(t, client, method, serverURL+path, body, map[string]string{
		"X-CSRF-Token": csrfFor(t, client, serverURL),
	})
}

func decode[T any](t *testing.T, raw []byte) T {
	t.Helper()
	var out T
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshal %s: %v", raw, err)
	}
	return out
}

type meResponse struct {
	User struct {
		ID       int64  `json:"id"`
		Username string `json:"username"`
	} `json:"user"`
	SuperAdminMode       bool `json:"super_admin_mode"`
	CanToggleSuperAdmin  bool `json:"can_toggle_super_admin"`
}

type workspaceItem struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	OwnerID  int64  `json:"owner_id"`
	MyRole   string `json:"my_role"`
	CanManage bool  `json:"can_manage"`
}

func TestStandaloneFlow(t *testing.T) {
	srv := newTestServer(t, config.ModeStandalone)
	admin := newClient(t)

	// 初始化前状态
	status, raw := do(t, admin, "GET", srv.URL+"/api/v1/system/public-info", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("public-info status=%d body=%s", status, raw)
	}
	info := decode[map[string]any](t, raw)
	if info["setup_required"] != true {
		t.Fatalf("期望 setup_required=true, got %v", info["setup_required"])
	}

	// 未认证请求
	status, _ = do(t, admin, "GET", srv.URL+"/api/v1/me", nil, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("未登录 /me 期望 401, got %d", status)
	}

	// 初始化 admin
	status, raw = do(t, admin, "POST", srv.URL+"/api/v1/setup/admin", map[string]any{
		"password": "admin12345", "display_name": "管理员",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("setup status=%d body=%s", status, raw)
	}

	// /me 触发自动创建“我的军火库”
	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/me", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("me status=%d body=%s", status, raw)
	}
	me := decode[meResponse](t, raw)
	if me.User.Username != "admin" || !me.CanToggleSuperAdmin || me.SuperAdminMode {
		t.Fatalf("admin me 状态异常: %+v", me)
	}

	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/workspaces", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("workspaces status=%d", status)
	}
	list := decode[[]workspaceItem](t, raw)
	if len(list) != 1 || list[0].Name != "我的军火库" || list[0].MyRole != "owner" {
		t.Fatalf("自动军火库异常: %s", raw)
	}

	// CSRF 缺失应被拒绝
	status, _ = do(t, admin, "POST", srv.URL+"/api/v1/workspaces", map[string]any{"name": "无CSRF"}, nil)
	if status != http.StatusForbidden {
		t.Fatalf("缺少 CSRF 期望 403, got %d", status)
	}

	// 创建第二个军火库
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/workspaces", map[string]any{
		"name": "第二军火库", "description": "测试",
	})
	if status != http.StatusCreated {
		t.Fatalf("create workspace status=%d body=%s", status, raw)
	}

	// 创建 alice
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/admin/users", map[string]any{
		"username": "alice", "display_name": "爱丽丝", "password": "alice12345",
	})
	if status != http.StatusCreated {
		t.Fatalf("create alice status=%d body=%s", status, raw)
	}

	// 邀请 alice
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/workspaces/1/members", map[string]any{
		"username": "alice", "role": "member",
	})
	if status != http.StatusNoContent {
		t.Fatalf("invite status=%d body=%s", status, raw)
	}

	// alice 登录
	alice := newClient(t)
	status, raw = do(t, alice, "POST", srv.URL+"/api/v1/auth/login", map[string]any{
		"username": "alice", "password": "alice12345",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("alice login status=%d body=%s", status, raw)
	}
	do(t, alice, "GET", srv.URL+"/api/v1/me", nil, nil)
	status, raw = do(t, alice, "GET", srv.URL+"/api/v1/workspaces", nil, nil)
	aliceList := decode[[]workspaceItem](t, raw)
	if len(aliceList) != 2 {
		t.Fatalf("alice 应看到受邀的军火库和个人军火库, got %s", raw)
	}

	// 成员不能修改军火库
	status, raw = doing(t, alice, srv.URL, "PATCH", "/api/v1/workspaces/1", map[string]any{"name": "改名"})
	if status != http.StatusForbidden {
		t.Fatalf("member patch 期望 403, got %d body=%s", status, raw)
	}

	// 所有者转让
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/workspaces/1/transfer", map[string]any{
		"username": "alice",
	})
	if status != http.StatusOK {
		t.Fatalf("transfer status=%d body=%s", status, raw)
	}
	transferred := decode[workspaceItem](t, raw)
	if transferred.OwnerID == me.User.ID || transferred.MyRole != "admin" {
		t.Fatalf("转让结果异常: %s", raw)
	}

	// 超管模式
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/system/super-admin-mode", map[string]any{"enabled": true})
	if status != http.StatusOK || decode[map[string]any](t, raw)["enabled"] != true {
		t.Fatalf("开启超管失败: %d %s", status, raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/workspaces", nil, nil)
	superList := decode[[]workspaceItem](t, raw)
	for _, ws := range superList {
		if ws.MyRole != "super_admin" {
			t.Fatalf("超管模式下角色应为 super_admin: %s", raw)
		}
	}

	// 非 admin 不能开启超管
	status, _ = doing(t, alice, srv.URL, "POST", "/api/v1/system/super-admin-mode", map[string]any{"enabled": true})
	if status != http.StatusForbidden {
		t.Fatalf("alice 开启超管期望 403, got %d", status)
	}

	// 全局角色可见性：管理员创建新军火库并设为所有用户可见
	status, raw = doing(t, admin, srv.URL, "POST", "/api/v1/workspaces", map[string]any{"name": "全局可见库"})
	if status != http.StatusCreated {
		t.Fatalf("create global workspace status=%d body=%s", status, raw)
	}
	globalWS := decode[workspaceItem](t, raw)
	status, raw = doing(t, admin, srv.URL, "PATCH", "/api/v1/workspaces/"+itoa(globalWS.ID), map[string]any{"global_role": "member"})
	if status != http.StatusOK {
		t.Fatalf("set global role status=%d body=%s", status, raw)
	}
	status, raw = do(t, alice, "GET", srv.URL+"/api/v1/workspaces", nil, nil)
	aliceList = decode[[]workspaceItem](t, raw)
	foundGlobal := false
	for _, ws := range aliceList {
		if ws.ID == globalWS.ID && ws.MyRole == "member" {
			foundGlobal = true
		}
	}
	if !foundGlobal {
		t.Fatalf("全局角色未生效: %s", raw)
	}
}

func TestFnOSFlow(t *testing.T) {
	srv := newTestServer(t, config.ModeFnOS)
	admin := newClient(t)
	bob := newClient(t)

	adminHeaders := map[string]string{
		"X-Trim-Userid":   "1000",
		"X-Trim-Username": "admin",
		"X-Trim-Isadmin":  "true",
	}
	bobHeaders := map[string]string{
		"X-Trim-Userid":   "1001",
		"X-Trim-Username": "bob",
		"X-Trim-Isadmin":  "false",
	}

	// 缺少身份头
	status, _ := do(t, admin, "GET", srv.URL+"/api/v1/me", nil, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("缺少飞牛请求头期望 401, got %d", status)
	}

	status, raw := do(t, admin, "GET", srv.URL+"/api/v1/me", nil, adminHeaders)
	if status != http.StatusOK {
		t.Fatalf("admin me status=%d body=%s", status, raw)
	}
	adminMe := decode[meResponse](t, raw)
	if !adminMe.CanToggleSuperAdmin {
		t.Fatalf("admin 应可切换超管: %s", raw)
	}

	// admin 的个人军火库
	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/workspaces", nil, adminHeaders)
	if status != http.StatusOK {
		t.Fatalf("admin workspaces status=%d", status)
	}
	list := decode[[]workspaceItem](t, raw)
	if len(list) != 1 || list[0].Name != "我的军火库" {
		t.Fatalf("admin 自动军火库异常: %s", raw)
	}

	// 创建共享军火库
	status, raw = do(t, admin, "POST", srv.URL+"/api/v1/workspaces", map[string]any{"name": "共享库"}, adminHeaders)
	if status != http.StatusCreated {
		t.Fatalf("create shared workspace status=%d body=%s", status, raw)
	}
	shared := decode[workspaceItem](t, raw)

	// 邀请尚未登录的 bob（挂起邀请）
	status, raw = do(t, admin, "POST",
		srv.URL+"/api/v1/workspaces/"+itoa(shared.ID)+"/members",
		map[string]any{"username": "bob", "role": "member"}, adminHeaders)
	if status != http.StatusNoContent {
		t.Fatalf("invite pending status=%d body=%s", status, raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/workspaces/"+itoa(shared.ID)+"/members", nil, adminHeaders)
	if status != http.StatusOK || !bytes.Contains(raw, []byte(`"username":"bob"`)) {
		t.Fatalf("待加入邀请缺失: %d %s", status, raw)
	}

	// bob 首次访问：建档 + 绑定邀请 + 自动个人军火库
	status, raw = do(t, bob, "GET", srv.URL+"/api/v1/me", nil, bobHeaders)
	if status != http.StatusOK {
		t.Fatalf("bob me status=%d body=%s", status, raw)
	}
	status, raw = do(t, bob, "GET", srv.URL+"/api/v1/workspaces", nil, bobHeaders)
	bobList := decode[[]workspaceItem](t, raw)
	if len(bobList) != 2 {
		t.Fatalf("bob 应看到共享库和个人军火库: %s", raw)
	}
	foundShared := false
	for _, ws := range bobList {
		if ws.ID == shared.ID && ws.MyRole == "member" {
			foundShared = true
		}
	}
	if !foundShared {
		t.Fatalf("bob 未绑定邀请: %s", raw)
	}

	// bob 不能邀请/修改
	status, _ = do(t, bob, "POST", srv.URL+"/api/v1/workspaces/"+itoa(shared.ID)+"/members",
		map[string]any{"username": "carol", "role": "member"}, bobHeaders)
	if status != http.StatusForbidden {
		t.Fatalf("bob 邀请成员期望 403, got %d", status)
	}

	// bob 不能切换超管
	status, _ = do(t, bob, "POST", srv.URL+"/api/v1/system/super-admin-mode",
		map[string]any{"enabled": true}, bobHeaders)
	if status != http.StatusForbidden {
		t.Fatalf("bob 切换超管期望 403, got %d", status)
	}

	// admin 切换超管后可见全部
	status, raw = do(t, admin, "POST", srv.URL+"/api/v1/system/super-admin-mode",
		map[string]any{"enabled": true}, adminHeaders)
	if status != http.StatusOK {
		t.Fatalf("admin 开启超管失败: %d %s", status, raw)
	}
	status, raw = do(t, admin, "GET", srv.URL+"/api/v1/workspaces", nil, adminHeaders)
	list = decode[[]workspaceItem](t, raw)
	if len(list) != 3 {
		t.Fatalf("超管应看到 3 个军火库, got %s", raw)
	}
}

func itoa(v int64) string {
	return strconv.FormatInt(v, 10)
}
