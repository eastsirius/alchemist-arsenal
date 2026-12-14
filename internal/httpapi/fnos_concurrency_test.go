package httpapi_test

import (
	"fmt"
	"net/http"
	"sync"
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
)

// 物品页会并发请求容器、标签、物品类与物品接口。
// 飞牛身份同步曾对每个请求写 users，导致 SQLite 返回 SQLITE_BUSY 与 500。
func TestFnOSConcurrentReadRequests(t *testing.T) {
	srv := newTestServer(t, config.ModeFnOS)
	client := newClient(t)
	headers := map[string]string{
		"X-Trim-Userid":   "1000",
		"X-Trim-Username": "admin",
		"X-Trim-Isadmin":  "true",
	}

	if status, raw := do(t, client, "GET", srv.URL+"/api/v1/me", nil, headers); status != http.StatusOK {
		t.Fatalf("初始化飞牛用户失败: status=%d body=%s", status, raw)
	}

	paths := []string{
		"/api/v1/workspaces",
		"/api/v1/workspaces/1",
		"/api/v1/workspaces/1/items",
		"/api/v1/workspaces/1/item-classes",
		"/api/v1/workspaces/1/label-types",
		"/api/v1/workspaces/1/containers",
	}

	var wg sync.WaitGroup
	failures := make(chan string, 120)
	for round := 0; round < 10; round++ {
		for _, path := range paths {
			wg.Add(1)
			go func(path string) {
				defer wg.Done()
				status, raw := do(t, client, "GET", srv.URL+path, nil, headers)
				if status != http.StatusOK {
					failures <- fmt.Sprintf("%s -> %d %s", path, status, raw)
				}
			}(path)
		}
	}
	wg.Wait()
	close(failures)

	for failure := range failures {
		t.Error(failure)
	}
}
