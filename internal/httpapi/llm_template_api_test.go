package httpapi_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestLLMSettingsTemplateAndLimits(t *testing.T) {
	srv, admin, _ := setupLLMAdmin(t)
	base := "/api/v1"

	status, raw := do(t, admin, "GET", srv.URL+base+"/admin/llm-settings", nil, nil)
	if status != http.StatusOK {
		t.Fatalf("get settings status=%d body=%s", status, raw)
	}
	initial := decode[llmSettingsResp](t, raw)
	if initial.ConfigTemplate != "deepseek" || initial.BaseURL != "https://api.deepseek.com" ||
		initial.Model != "deepseek-flash" || !initial.VisionEnabled ||
		initial.MaxContextTokens != 1000000 || initial.MaxOutputTokens != 384000 {
		t.Fatalf("未配置时默认应返回 DeepSeek 模板: %+v", initial)
	}

	status, raw = doing(t, admin, srv.URL, "PUT", base+"/admin/llm-settings", map[string]any{
		"enabled":            true,
		"base_url":           "https://api.deepseek.com",
		"model":              "deepseek-flash",
		"vision_enabled":     true,
		"timeout_seconds":    60,
		"max_context_tokens": 1000000,
		"max_output_tokens":  384000,
		"config_template":    "deepseek",
		"api_key":            "sk-deepseek-template",
	})
	if status != http.StatusOK {
		t.Fatalf("save deepseek template status=%d body=%s", status, raw)
	}
	saved := decode[llmSettingsResp](t, raw)
	if saved.ConfigTemplate != "deepseek" || saved.MaxContextTokens != 1000000 || !saved.HasAPIKey {
		t.Fatalf("DeepSeek 模板保存异常: %+v", saved)
	}

	// 模板声明 deepseek 但参数被改过，服务端自动切换为 custom
	status, raw = doing(t, admin, srv.URL, "PUT", base+"/admin/llm-settings", map[string]any{
		"enabled":            true,
		"base_url":           "https://api.deepseek.com",
		"model":              "other-model",
		"vision_enabled":     true,
		"timeout_seconds":    60,
		"max_context_tokens": 1000000,
		"max_output_tokens":  384000,
		"config_template":    "deepseek",
	})
	if status != http.StatusOK {
		t.Fatalf("save modified template status=%d body=%s", status, raw)
	}
	modified := decode[llmSettingsResp](t, raw)
	if modified.ConfigTemplate != "custom" || modified.Model != "other-model" {
		t.Fatalf("修改参数后模板应为 custom: %+v", modified)
	}

	// 自定义模板与手动上下文/输出长度
	status, raw = doing(t, admin, srv.URL, "PUT", base+"/admin/llm-settings", map[string]any{
		"enabled":            false,
		"base_url":           "https://example.com/v1",
		"model":              "custom-model",
		"vision_enabled":     false,
		"timeout_seconds":    30,
		"max_context_tokens": 128000,
		"max_output_tokens":  4096,
		"config_template":    "custom",
	})
	if status != http.StatusOK {
		t.Fatalf("save custom template status=%d body=%s", status, raw)
	}
	custom := decode[llmSettingsResp](t, raw)
	if custom.ConfigTemplate != "custom" || custom.MaxContextTokens != 128000 || custom.MaxOutputTokens != 4096 {
		t.Fatalf("自定义模板保存异常: %+v", custom)
	}

	// 非法长度
	invalidCases := []map[string]any{
		{
			"enabled": false, "base_url": "https://example.com", "model": "m",
			"max_context_tokens": 1000, "config_template": "custom",
		},
		{
			"enabled": false, "base_url": "https://example.com", "model": "m",
			"max_context_tokens": 8192, "max_output_tokens": 100, "config_template": "custom",
		},
		{
			"enabled": false, "base_url": "https://example.com", "model": "m",
			"max_context_tokens": 4096, "max_output_tokens": 4096, "config_template": "custom",
		},
		{
			"enabled": false, "base_url": "https://example.com", "model": "m",
			"config_template": "unknown",
		},
	}
	for i, payload := range invalidCases {
		status, raw = doing(t, admin, srv.URL, "PUT", base+"/admin/llm-settings", payload)
		if status != http.StatusBadRequest || decode[apiError](t, raw).Error.Code != "LLM_SETTINGS_INVALID" {
			t.Fatalf("invalid case %d expected LLM_SETTINGS_INVALID, got %d %s", i, status, raw)
		}
	}
}

func TestSmartItemClassParseRetriesTruncatedResponse(t *testing.T) {
	srv, admin, wsID := setupLLMAdmin(t)
	var mu sync.Mutex
	calls := 0
	mockSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		calls++
		current := calls
		mu.Unlock()
		content := `{"name":"重试成功","description":"简介","detail_md":"详情","unit_price":12,"status":"normal","tag_ids":[],"preview_source_index":0,"preview_box":null,"warnings":[]}`
		finishReason := "stop"
		if current == 1 {
			content = `{"name":"被截断`
			finishReason = "length"
		}
		payload := map[string]any{
			"choices": []map[string]any{
				{
					"message":       map[string]any{"role": "assistant", "content": content},
					"finish_reason": finishReason,
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(payload)
	}))
	t.Cleanup(mockSrv.Close)

	status, raw := doing(t, admin, srv.URL, "PUT", "/api/v1/admin/llm-settings", map[string]any{
		"enabled": true, "base_url": mockSrv.URL + "/v1", "model": "mock-model",
		"vision_enabled": true, "timeout_seconds": 10, "api_key": "retry-key",
		"max_context_tokens": 131072, "max_output_tokens": 0, "config_template": "custom",
	})
	if status != http.StatusOK {
		t.Fatalf("save settings status=%d body=%s", status, raw)
	}
	headers := map[string]string{"X-CSRF-Token": csrfFor(t, admin, srv.URL)}
	status, raw = postSmartParse(t, admin, srv.URL, wsID, "重试测试", nil, headers)
	if status != http.StatusOK {
		t.Fatalf("parse retry status=%d body=%s", status, raw)
	}
	result := decode[smartParseResp](t, raw)
	if result.Class.Name != "重试成功" {
		t.Fatalf("retry result unexpected: %s", raw)
	}
	mu.Lock()
	defer mu.Unlock()
	if calls != 2 {
		t.Fatalf("expected 2 calls, got %d", calls)
	}
}
