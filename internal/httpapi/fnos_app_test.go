package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
)

func fnosHeaders() map[string]string {
	return map[string]string{
		"X-Trim-Userid":   "1000",
		"X-Trim-Username": "admin",
		"X-Trim-Isadmin":  "true",
	}
}

// 飞牛 APP 主 WebView 通过网关前缀访问 API，依赖网关注入的 X-Trim-* 身份。
func TestFnOSGatewayAPIPrefix(t *testing.T) {
	srv := newTestServer(t, config.ModeFnOS)
	client := newClient(t)
	prefix := "/app/alchemist-arsenal"

	status, raw := do(t, client, "GET", srv.URL+prefix+"/api/v1/system/public-info", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("public-info status=%d body=%s", status, raw)
	}
	info := decode[struct {
		Mode    string `json:"mode"`
		AppAuth bool   `json:"app_auth"`
	}](t, raw)
	if info.Mode != config.ModeFnOS || info.AppAuth {
		t.Fatalf("飞牛 public-info 异常: %+v", info)
	}

	if status, raw := do(t, client, "GET", srv.URL+prefix+"/api/v1/me", nil, nil); status != http.StatusUnauthorized {
		t.Fatalf("缺少飞牛身份期望 401, got %d body=%s", status, raw)
	}
	status, raw = do(t, client, "GET", srv.URL+prefix+"/api/v1/me", nil, fnosHeaders())
	if status != http.StatusOK {
		t.Fatalf("飞牛 /me status=%d body=%s", status, raw)
	}
	me := decode[meResponse](t, raw)
	if me.User.Username != "admin" {
		t.Fatalf("飞牛用户异常: %+v", me)
	}

	// 飞牛模式不启用本地 CSRF，写操作只依赖网关身份。
	status, raw = do(t, client, "POST", srv.URL+prefix+"/api/v1/workspaces", map[string]any{"name": "飞牛军火库"}, fnosHeaders())
	if status != http.StatusCreated {
		t.Fatalf("飞牛创建军火库 status=%d body=%s", status, raw)
	}

	// 飞牛模式不注册 APP 令牌登录接口。
	status, _ = do(t, client, "POST", srv.URL+prefix+"/api/v1/auth/app/login", map[string]any{
		"username": "admin", "password": "admin12345",
	}, fnosHeaders())
	if status != http.StatusNotFound {
		t.Fatalf("飞牛模式 APP 登录接口期望 404, got %d", status)
	}
}

func TestFnOSGatewayCORS(t *testing.T) {
	srv := newTestServer(t, config.ModeFnOS)
	req, err := http.NewRequest(
		http.MethodOptions,
		srv.URL+"/app/alchemist-arsenal/api/v1/me",
		nil,
	)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	req.Header.Set("Origin", "https://localhost")
	req.Header.Set("Access-Control-Request-Method", "GET")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("preflight: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status=%d", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://localhost" {
		t.Fatalf("CORS origin=%q", got)
	}
	if !strings.Contains(resp.Header.Get("Access-Control-Allow-Headers"), "Authorization") {
		t.Fatalf("CORS 允许头缺失: %q", resp.Header.Get("Access-Control-Allow-Headers"))
	}
}
