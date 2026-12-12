package service

import (
	"encoding/hex"
	"strings"
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

func TestNewItemUID(t *testing.T) {
	uid, err := newItemUID()
	if err != nil {
		t.Fatalf("newItemUID: %v", err)
	}
	if len(uid) != 32 {
		t.Fatalf("UID 长度应为 32, got %d (%s)", len(uid), uid)
	}
	if _, err := hex.DecodeString(uid); err != nil {
		t.Fatalf("UID 应为十六进制: %v", err)
	}
	if strings.ToLower(uid) != uid {
		t.Fatal("UID 应为小写")
	}
	other, _ := newItemUID()
	if uid == other {
		t.Fatal("两次生成的 UID 不应相同")
	}
}

func TestTruncateText(t *testing.T) {
	long := strings.Repeat("a", 201)
	got, truncated := truncateText(long)
	if !truncated || len([]rune(got)) != 200 {
		t.Fatalf("截断异常: len=%d truncated=%v", len([]rune(got)), truncated)
	}
	got, truncated = truncateText("short")
	if truncated || got != "short" {
		t.Fatalf("短文本不应截断: %q %v", got, truncated)
	}
}

func TestContainerPaths(t *testing.T) {
	containers := []model.Container{
		{ID: 1, ParentID: 0, Name: "工具柜"},
		{ID: 2, ParentID: 1, Name: "螺丝盒"},
		{ID: 3, ParentID: 2, Name: "小格"},
	}
	paths := containerPaths(containers)
	if paths[3] != "工具柜/螺丝盒/小格" {
		t.Fatalf("路径异常: %q", paths[3])
	}
}

func TestSameInt64Set(t *testing.T) {
	if !sameInt64Set([]int64{1, 2}, []int64{2, 1}) {
		t.Fatal("集合应相等")
	}
	if sameInt64Set([]int64{1, 2}, []int64{1}) {
		t.Fatal("长度不同应不相等")
	}
	if sameInt64Set([]int64{1, 2}, []int64{1, 3}) {
		t.Fatal("元素不同应不相等")
	}
}

func TestValidateItemClassName(t *testing.T) {
	if _, err := validateItemClassName("  "); err == nil {
		t.Fatal("空名称应报错")
	}
	if _, err := validateItemClassName(strings.Repeat("a", 128)); err != nil {
		t.Fatalf("128 字符应合法: %v", err)
	}
	if _, err := validateItemClassName(strings.Repeat("a", 129)); err == nil {
		t.Fatal("超长名称应报错")
	}
}

func TestAttachmentPreviewable(t *testing.T) {
	if !attachmentPreviewable("image/png", "a.png") {
		t.Fatal("PNG 应可预览")
	}
	if !attachmentPreviewable("application/pdf", "manual.pdf") {
		t.Fatal("PDF 应可预览")
	}
	if !attachmentPreviewable("text/plain", "readme.md") {
		t.Fatal("Markdown 文本应可预览")
	}
	if attachmentPreviewable("image/svg+xml", "x.svg") {
		t.Fatal("SVG 不应内联预览")
	}
	if attachmentPreviewable("text/html", "x.html") {
		t.Fatal("HTML 不应内联预览")
	}
}
