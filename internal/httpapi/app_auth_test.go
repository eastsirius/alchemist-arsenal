package httpapi_test

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
)

type appLoginResponse struct {
	Token     string     `json:"token"`
	ExpiresAt string     `json:"expires_at"`
	Me        meResponse `json:"me"`
}

type appRefreshResponse struct {
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

func setupAdmin(t *testing.T, srvURL string, client *http.Client) {
	t.Helper()
	status, raw := do(t, client, "POST", srvURL+"/api/v1/setup/admin", map[string]any{
		"password": "admin12345", "display_name": "管理员",
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("setup status=%d body=%s", status, raw)
	}
}

func appLogin(t *testing.T, srvURL, device string) appLoginResponse {
	t.Helper()
	status, raw := do(t, &http.Client{}, "POST", srvURL+"/api/v1/auth/app/login", map[string]any{
		"username": "admin", "password": "admin12345", "device_name": device,
	}, nil)
	if status != http.StatusOK {
		t.Fatalf("app login status=%d body=%s", status, raw)
	}
	return decode[appLoginResponse](t, raw)
}

func bearer(token string) map[string]string {
	return map[string]string{"Authorization": "Bearer " + token}
}

func TestAppTokenAuth(t *testing.T) {
	srv := newTestServer(t, config.ModeStandalone)
	web := newClient(t)
	setupAdmin(t, srv.URL, web)

	login := appLogin(t, srv.URL, "Pixel")
	if login.Token == "" || login.ExpiresAt == "" || login.Me.User.Username != "admin" {
		t.Fatalf("APP 登录响应异常: %+v", login)
	}

	status, raw := do(t, &http.Client{}, "GET", srv.URL+"/api/v1/me", nil, bearer(login.Token))
	if status != http.StatusOK {
		t.Fatalf("Bearer /me status=%d body=%s", status, raw)
	}

	// Bearer 请求不要求 CSRF。
	status, raw = do(t, &http.Client{}, "POST", srv.URL+"/api/v1/workspaces", map[string]any{"name": "APP 军火库"}, bearer(login.Token))
	if status != http.StatusCreated {
		t.Fatalf("Bearer 写操作 status=%d body=%s", status, raw)
	}

	// Cookie 会话令牌不能作为 Bearer 使用。
	u, _ := url.Parse(srv.URL)
	webToken := ""
	for _, cookie := range web.Jar.Cookies(u) {
		if cookie.Name == "arsenal_session" {
			webToken = cookie.Value
		}
	}
	if webToken == "" {
		t.Fatal("未找到 Web 会话 Cookie")
	}
	status, _ = do(t, &http.Client{}, "GET", srv.URL+"/api/v1/me", nil, bearer(webToken))
	if status != http.StatusUnauthorized {
		t.Fatalf("Web 令牌作为 Bearer 期望 401, got %d", status)
	}

	// APP 令牌不能作为 Cookie 使用。
	status, _ = do(t, &http.Client{}, "GET", srv.URL+"/api/v1/me", nil, map[string]string{
		"Cookie": "arsenal_session=" + login.Token,
	})
	if status != http.StatusUnauthorized {
		t.Fatalf("APP 令牌作为 Cookie 期望 401, got %d", status)
	}

	// 刷新后旧令牌失效。
	status, raw = do(t, &http.Client{}, "POST", srv.URL+"/api/v1/auth/app/refresh", nil, bearer(login.Token))
	if status != http.StatusOK {
		t.Fatalf("refresh status=%d body=%s", status, raw)
	}
	refreshed := decode[appRefreshResponse](t, raw)
	if refreshed.Token == "" || refreshed.Token == login.Token {
		t.Fatalf("refresh 未返回新令牌: %+v", refreshed)
	}
	status, _ = do(t, &http.Client{}, "GET", srv.URL+"/api/v1/me", nil, bearer(login.Token))
	if status != http.StatusUnauthorized {
		t.Fatalf("旧令牌期望 401, got %d", status)
	}
	status, _ = do(t, &http.Client{}, "GET", srv.URL+"/api/v1/me", nil, bearer(refreshed.Token))
	if status != http.StatusOK {
		t.Fatalf("新令牌期望 200, got %d", status)
	}

	// 登出后令牌失效。
	status, _ = do(t, &http.Client{}, "POST", srv.URL+"/api/v1/auth/app/logout", nil, bearer(refreshed.Token))
	if status != http.StatusNoContent {
		t.Fatalf("app logout status=%d", status)
	}
	status, _ = do(t, &http.Client{}, "GET", srv.URL+"/api/v1/me", nil, bearer(refreshed.Token))
	if status != http.StatusUnauthorized {
		t.Fatalf("登出后期望 401, got %d", status)
	}
}

func TestAppTokenRevokedByPasswordChange(t *testing.T) {
	srv := newTestServer(t, config.ModeStandalone)
	web := newClient(t)
	setupAdmin(t, srv.URL, web)

	login := appLogin(t, srv.URL, "Pixel")
	if status, raw := do(t, &http.Client{}, "GET", srv.URL+"/api/v1/me", nil, bearer(login.Token)); status != http.StatusOK {
		t.Fatalf("APP /me status=%d body=%s", status, raw)
	}

	status, raw := doing(t, web, srv.URL, "POST", "/api/v1/auth/password", map[string]any{
		"old_password": "admin12345", "new_password": "admin67890",
	})
	if status != http.StatusNoContent {
		t.Fatalf("修改密码 status=%d body=%s", status, raw)
	}

	status, _ = do(t, &http.Client{}, "GET", srv.URL+"/api/v1/me", nil, bearer(login.Token))
	if status != http.StatusUnauthorized {
		t.Fatalf("修改密码后 APP 令牌期望 401, got %d", status)
	}
	// 当前 Web 会话保留。
	status, _ = do(t, web, "GET", srv.URL+"/api/v1/me", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("修改密码后当前 Web 会话期望 200, got %d", status)
	}
}

func TestPublicInfoAppFields(t *testing.T) {
	srv := newTestServer(t, config.ModeStandalone)
	_, raw := do(t, &http.Client{}, "GET", srv.URL+"/api/v1/system/public-info", nil, nil)
	info := decode[map[string]any](t, raw)
	if info["app"] != "alchemist-arsenal" {
		t.Fatalf("app 字段异常: %v", info["app"])
	}
	if info["server_name"] != config.Defaults().ServerName {
		t.Fatalf("server_name 字段异常: %v", info["server_name"])
	}
	if info["app_auth"] != true {
		t.Fatalf("standalone app_auth 期望 true: %v", info["app_auth"])
	}

	fnos := newTestServer(t, config.ModeFnOS)
	_, raw = do(t, &http.Client{}, "GET", fnos.URL+"/api/v1/system/public-info", nil, nil)
	info = decode[map[string]any](t, raw)
	if info["app_auth"] != false {
		t.Fatalf("fnos app_auth 期望 false: %v", info["app_auth"])
	}
	status, _ := do(t, &http.Client{}, "POST", fnos.URL+"/api/v1/auth/app/login", map[string]any{
		"username": "admin", "password": "admin12345",
	}, nil)
	if status != http.StatusNotFound {
		t.Fatalf("fnos 模式 APP 登录期望 404, got %d", status)
	}
}

func rawRequest(t *testing.T, method, rawURL string, headers map[string]string) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(method, rawURL, bytes.NewReader(nil))
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, rawURL, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return resp, body
}

func TestCORSPreflight(t *testing.T) {
	srv := newTestServer(t, config.ModeStandalone)

	resp, _ := rawRequest(t, "OPTIONS", srv.URL+"/api/v1/auth/app/login", map[string]string{
		"Origin":                        "https://localhost",
		"Access-Control-Request-Method": "POST",
	})
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("预检状态期望 204, got %d", resp.StatusCode)
	}
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://localhost" {
		t.Fatalf("ACAO 期望 https://localhost, got %q", got)
	}
	if got := resp.Header.Get("Access-Control-Allow-Headers"); got == "" {
		t.Fatal("预检缺少 Allow-Headers")
	}

	// 未授权来源不回显 CORS 头。
	resp, _ = rawRequest(t, "GET", srv.URL+"/api/v1/system/public-info", map[string]string{
		"Origin": "https://evil.example",
	})
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("未授权来源不应返回 ACAO, got %q", got)
	}

	// 允许来源的普通请求回显 CORS 头。
	resp, _ = rawRequest(t, "GET", srv.URL+"/api/v1/system/public-info", map[string]string{
		"Origin": "https://localhost",
	})
	if got := resp.Header.Get("Access-Control-Allow-Origin"); got != "https://localhost" {
		t.Fatalf("普通请求 ACAO 期望 https://localhost, got %q", got)
	}
	if got := resp.Header.Get("Vary"); got == "" {
		t.Fatal("CORS 响应缺少 Vary")
	}
}
