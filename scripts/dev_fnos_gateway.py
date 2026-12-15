#!/usr/bin/env python3
"""本地测试用伪飞牛网关（仅开发调试，不进入生产镜像）。

- 提供 /login 登录页：自动/手动提交后设置 NAS 会话 Cookie 并跳转应用入口
- /app/alchemist-arsenal/* 校验 Cookie，注入 X-Trim-* 身份头后代理到 Go 后端
- Go 后端需以 APP_MODE=fnos 启动，例如：
    APP_MODE=fnos DEV_FNOS_HTTP_ADDR=127.0.0.1:8091 APP_SOCKET=/tmp/arsenal-fnos.sock \
      DATA_DIR=/tmp/arsenal-fnos ./bin/arsenal
"""

import argparse
import html
import http.server
import socketserver
import sys
import urllib.error
import urllib.parse
import urllib.request

COOKIE_NAME = "fnos_session"
COOKIE_VALUE = "demo-session"
GATEWAY_PREFIX = "/app/alchemist-arsenal"


class GatewayHandler(http.server.BaseHTTPRequestHandler):
    backend = "http://127.0.0.1:8091"
    protocol_version = "HTTP/1.1"

    def log_message(self, fmt, *args):
        sys.stderr.write("[gateway] %s - %s\n" % (self.address_string(), fmt % args))

    def _cookies(self):
        raw = self.headers.get("Cookie", "")
        cookies = {}
        for part in raw.split(";"):
            if "=" in part:
                key, value = part.split("=", 1)
                cookies[key.strip()] = value.strip()
        return cookies

    def _authenticated(self):
        return self._cookies().get(COOKIE_NAME) == COOKIE_VALUE

    def _send(self, status, body=b"", headers=None):
        headers = headers or {}
        self.send_response(status)
        for key, value in headers.items():
            self.send_header(key, value)
        if "Content-Length" not in headers:
            self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        if self.command != "HEAD" and body:
            self.wfile.write(body)

    def _redirect(self, location, extra_headers=None):
        headers = {"Location": location, "Cache-Control": "no-store"}
        if extra_headers:
            headers.update(extra_headers)
        self._send(302, b"", headers)

    def _login_page(self, redirect_uri):
        redirect_uri = redirect_uri or f"{GATEWAY_PREFIX}/"
        safe_redirect = html.escape(redirect_uri)
        page = f"""<!doctype html>
<html lang="zh-CN"><head><meta charset="utf-8"><title>飞牛登录（测试网关）</title>
<meta name="viewport" content="width=device-width,initial-scale=1"></head>
<body style="font-family:sans-serif;padding:24px">
<h2>飞牛账号登录（测试）</h2>
<p>登录成功后跳转：<code>{safe_redirect}</code></p>
<form id="login-form" method="post" action="/login">
  <input type="hidden" name="redirect_uri" value="{safe_redirect}">
  <button type="submit" style="padding:10px 18px">登录飞牛</button>
</form>
<script>setTimeout(function(){{ document.getElementById('login-form').submit(); }}, 600);</script>
</body></html>"""
        self._send(200, page.encode("utf-8"), {"Content-Type": "text/html; charset=utf-8", "Cache-Control": "no-store"})

    def _handle_login(self):
        parsed = urllib.parse.urlparse(self.path)
        query = urllib.parse.parse_qs(parsed.query)
        if self.command == "GET":
            self._login_page(query.get("redirect_uri", [""])[0])
            return
        length = int(self.headers.get("Content-Length", "0") or 0)
        body = self.rfile.read(length).decode("utf-8") if length else ""
        form = urllib.parse.parse_qs(body)
        redirect_uri = form.get("redirect_uri", [f"{GATEWAY_PREFIX}/"])[0]
        if not redirect_uri.startswith("/"):
            redirect_uri = f"{GATEWAY_PREFIX}/"
        cookie = f"{COOKIE_NAME}={COOKIE_VALUE}; Path=/; Max-Age=86400; HttpOnly; SameSite=Lax"
        self._redirect(redirect_uri, {"Set-Cookie": cookie})

    def _proxy(self):
        if not self._authenticated():
            parsed = urllib.parse.urlparse(self.path)
            if parsed.path.startswith(GATEWAY_PREFIX):
                target = parsed.path + (("?" + parsed.query) if parsed.query else "")
                self._redirect("/login?redirect_uri=" + urllib.parse.quote(target, safe=""))
                return
            self._send(404, b'{"error":{"code":"NOT_FOUND"}}', {"Content-Type": "application/json"})
            return

        length = int(self.headers.get("Content-Length", "0") or 0)
        body = self.rfile.read(length) if length else None

        url = self.backend + self.path
        headers = {}
        for key, value in self.headers.items():
            lower = key.lower()
            if lower in ("host", "content-length", "connection", "accept-encoding"):
                continue
            headers[key] = value
        headers["X-Trim-Userid"] = "1000"
        headers["X-Trim-Username"] = "admin"
        headers["X-Trim-Isadmin"] = "true"
        if body is not None:
            headers["Content-Length"] = str(len(body))

        request = urllib.request.Request(url, data=body, headers=headers, method=self.command)
        opener = urllib.request.build_opener(NoRedirectHandler())
        try:
            response = opener.open(request, timeout=30)
            status = response.status
            response_headers = response.headers
            response_body = response.read()
        except urllib.error.HTTPError as error:
            status = error.code
            response_headers = error.headers
            response_body = error.read()
        except Exception as error:  # noqa: BLE001
            self._send(502, str(error).encode("utf-8"), {"Content-Type": "text/plain; charset=utf-8"})
            return

        out_headers = {}
        for key, value in response_headers.items():
            lower = key.lower()
            if lower in ("transfer-encoding", "connection", "content-length"):
                continue
            out_headers[key] = value
        out_headers["Content-Length"] = str(len(response_body))
        self._send(status, response_body, out_headers)

    def _dispatch(self):
        parsed = urllib.parse.urlparse(self.path)
        if parsed.path == "/login":
            self._handle_login()
            return
        if parsed.path == "/healthz":
            self._send(200, b"ok", {"Content-Type": "text/plain"})
            return
        self._proxy()

    def do_GET(self):
        self._dispatch()

    def do_HEAD(self):
        self._dispatch()

    def do_POST(self):
        self._dispatch()

    def do_PUT(self):
        self._dispatch()

    def do_PATCH(self):
        self._dispatch()

    def do_DELETE(self):
        self._dispatch()

    def do_OPTIONS(self):
        self._dispatch()


class NoRedirectHandler(urllib.request.HTTPRedirectHandler):
    def redirect_request(self, req, fp, code, msg, headers, newurl):
        return None


class ThreadingServer(socketserver.ThreadingMixIn, http.server.HTTPServer):
    daemon_threads = True
    allow_reuse_address = True


def main():
    parser = argparse.ArgumentParser(description="本地测试用伪飞牛网关")
    parser.add_argument("--host", default="0.0.0.0")
    parser.add_argument("--port", type=int, default=8090)
    parser.add_argument("--backend", default="http://127.0.0.1:8091")
    args = parser.parse_args()
    GatewayHandler.backend = args.backend.rstrip("/")
    with ThreadingServer((args.host, args.port), GatewayHandler) as server:
        print(f"伪飞牛网关: http://{args.host}:{args.port} -> {GatewayHandler.backend}", flush=True)
        server.serve_forever()


if __name__ == "__main__":
    main()
