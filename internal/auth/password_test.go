package auth

import "testing"

func TestHashAndVerifyPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	if !VerifyPassword(hash, "correct horse battery staple") {
		t.Fatal("正确密码校验失败")
	}
	if VerifyPassword(hash, "wrong password") {
		t.Fatal("错误密码不应通过校验")
	}
	if VerifyPassword("not-a-hash", "anything") {
		t.Fatal("非法哈希不应通过校验")
	}
}
