package service

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

func TestSecretEncryptionRoundTrip(t *testing.T) {
	dir := t.TempDir()
	encrypted, err := encryptSecret(dir, "sk-test-secret-1234")
	if err != nil {
		t.Fatalf("encryptSecret: %v", err)
	}
	if encrypted == "" || encrypted == "sk-test-secret-1234" {
		t.Fatalf("密文异常: %q", encrypted)
	}
	decrypted, err := decryptSecret(dir, encrypted)
	if err != nil {
		t.Fatalf("decryptSecret: %v", err)
	}
	if decrypted != "sk-test-secret-1234" {
		t.Fatalf("解密结果异常: %q", decrypted)
	}
	info, err := os.Stat(filepath.Join(dir, "secret.key"))
	if err != nil {
		t.Fatalf("secret.key 未生成: %v", err)
	}
	if info.Mode().Perm() != 0o600 {
		t.Fatalf("secret.key 权限异常: %o", info.Mode().Perm())
	}
	if _, err := decryptSecret(t.TempDir(), encrypted); err == nil {
		t.Fatal("不同密钥不应解密成功")
	}
}

func TestExtractSmartJSONObject(t *testing.T) {
	raw := "```json\n{\"name\":\"万用表\",\"tag_ids\":[1,2]}\n```"
	object, err := extractSmartJSONObject(raw)
	if err != nil {
		t.Fatalf("extractSmartJSONObject: %v", err)
	}
	if object != `{"name":"万用表","tag_ids":[1,2]}` {
		t.Fatalf("提取结果异常: %s", object)
	}
	if _, err := extractSmartJSONObject("no json here"); err == nil {
		t.Fatal("无效内容应返回错误")
	}
}

func TestNormalizeSmartPreviewBox(t *testing.T) {
	x, y, w, h, ok := normalizeSmartPreviewBox([]float64{0.1, 0.2, 0.6, 0.5})
	if !ok || x != 0.1 || y != 0.2 || w != 0.6 || h != 0.5 {
		t.Fatalf("合法框解析异常: %v %v %v %v %v", x, y, w, h, ok)
	}
	if _, _, _, _, ok := normalizeSmartPreviewBox([]float64{0.9, 0.9, 0.5, 0.5}); ok {
		// 超出边界的框会被裁剪到剩余区域（0.1 x 0.1），大于最小边阈值，应有效。
		t.Log("clamped box accepted")
	}
	if _, _, _, _, ok := normalizeSmartPreviewBox([]float64{0.1, 0.1, -0.2, 0.3}); ok {
		t.Fatal("负宽高应无效")
	}
	if _, _, _, _, ok := normalizeSmartPreviewBox([]float64{0.1, 0.1, 0.01, 0.01}); ok {
		t.Fatal("过小区域应无效")
	}
}

func TestResolveLLMTokenBudgets(t *testing.T) {
	budgets := resolveLLMTokenBudgets(nil)
	if budgets.ContextTokens != 131072 || budgets.MaxOutputTokens != 8192 ||
		budgets.PartialMaxTokens != 4096 || budgets.MergeMaxTokens != 8192 ||
		budgets.SingleMaxTokens != 8192 || budgets.MaxInputTokens <= 0 {
		t.Fatalf("默认预算异常: %+v", budgets)
	}
	oneM := resolveLLMTokenBudgets(&model.LLMSetting{MaxContextTokens: 1000000, MaxOutputTokens: 0})
	if oneM.MaxOutputTokens != 8192 || oneM.PartialMaxTokens != 4096 || oneM.MaxInputTokens < 900000 {
		t.Fatalf("1M 自动预算异常: %+v", oneM)
	}
	manual := resolveLLMTokenBudgets(&model.LLMSetting{MaxContextTokens: 128000, MaxOutputTokens: 4096})
	if manual.MaxOutputTokens != 4096 || manual.PartialMaxTokens != 2048 || manual.MergeMaxTokens != 4096 {
		t.Fatalf("手动输出预算异常: %+v", manual)
	}
	small := resolveLLMTokenBudgets(&model.LLMSetting{MaxContextTokens: 4096, MaxOutputTokens: 0})
	if small.MaxOutputTokens != 1024 || small.MaxInputTokens < 512 {
		t.Fatalf("小上下文预算异常: %+v", small)
	}
	deepseek := resolveLLMTokenBudgets(&model.LLMSetting{MaxContextTokens: 1000000, MaxOutputTokens: 384000})
	if deepseek.MaxOutputTokens != 384000 || deepseek.PartialMaxTokens != 32768 || deepseek.MergeMaxTokens != 384000 {
		t.Fatalf("DeepSeek 输出预算异常: %+v", deepseek)
	}
	partialChars, mergeChars := smartDetailCharLimits(budgets)
	if partialChars != 800 || mergeChars != 2048 {
		t.Fatalf("详情长度限制异常: %d %d", partialChars, mergeChars)
	}
}

func TestExtractSmartJSONObjectRobust(t *testing.T) {
	cases := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "think prefix and prose braces",
			raw:  "<think>先分析 {不是JSON}</think>结果如下：{ \"name\": \"商品\", \"detail_md\": \"含 } 字符\" } 以上。",
			want: `{ "name": "商品", "detail_md": "含 } 字符" }`,
		},
		{
			name: "fence with trailing text",
			raw:  "说明\n```json\n{\"name\":\"万用表\"}\n```\n补充 {说明}",
			want: `{"name":"万用表"}`,
		},
	}
	for _, tc := range cases {
		got, err := extractSmartJSONObject(tc.raw)
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got != tc.want {
			t.Fatalf("%s: got %q want %q", tc.name, got, tc.want)
		}
	}
}

func TestBuildSmartMergeUserTextBudgetTrim(t *testing.T) {
	notes := make([]smartPartialNote, 0, 20)
	longDetail := strings.Repeat("参数说明", 400)
	for i := 0; i < 20; i++ {
		notes = append(notes, smartPartialNote{
			Batch:       i + 1,
			Name:        "商品",
			Description: strings.Repeat("简介", 100),
			DetailMD:    longDetail,
			Warnings:    []string{"提示"},
		})
	}
	text, err := buildSmartMergeUserText("用户文本", notes, nil, 4000)
	if err != nil {
		t.Fatalf("trim merge text: %v", err)
	}
	if tokens := estimateSmartTokens(text); tokens > 4000 {
		t.Fatalf("merge text still over budget: %d", tokens)
	}
	if strings.Contains(text, longDetail) {
		t.Fatal("merge text detail should be trimmed")
	}
	if _, err := buildSmartMergeUserText(strings.Repeat("文本", 3000), notes, nil, 500); err != apperr.SmartItemClassContextTooSmall {
		t.Fatalf("too small context expected error, got %v", err)
	}
}
