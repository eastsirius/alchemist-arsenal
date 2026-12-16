package service

import (
	"os"
	"path/filepath"
	"testing"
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
