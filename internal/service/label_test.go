package service

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

func TestBuildLabelTree(t *testing.T) {
	labels := []model.Label{
		{ID: 1, ParentID: 0, Name: "根一"},
		{ID: 2, ParentID: 1, Name: "子一"},
		{ID: 3, ParentID: 0, Name: "根二"},
		{ID: 4, ParentID: 99, Name: "孤儿"},
	}
	tree := buildLabelTree(labels)
	if len(tree) != 3 {
		t.Fatalf("根节点数量应为 3, got %d", len(tree))
	}
	var root1 *LabelView
	for i := range tree {
		if tree[i].ID == 1 {
			root1 = &tree[i]
		}
	}
	if root1 == nil {
		t.Fatal("未找到根节点 1")
	}
	if len(root1.Children) != 1 || root1.Children[0].ID != 2 {
		t.Fatalf("子节点挂载异常: %+v", root1)
	}
}

func TestWouldCreateCycle(t *testing.T) {
	labels := []model.Label{
		{ID: 1, ParentID: 0},
		{ID: 2, ParentID: 1},
		{ID: 3, ParentID: 2},
	}
	if !wouldCreateCycle(labels, 1, 3) {
		t.Fatal("移动到后代应检测为成环")
	}
	if wouldCreateCycle(labels, 3, 1) {
		t.Fatal("上移不应成环")
	}
	if wouldCreateCycle(labels, 2, 0) {
		t.Fatal("移动到根不应成环")
	}
}

func TestCollectSubtree(t *testing.T) {
	labels := []model.Label{
		{ID: 1, ParentID: 0},
		{ID: 2, ParentID: 1},
		{ID: 3, ParentID: 2},
		{ID: 4, ParentID: 0},
	}
	ids := collectSubtree(labels, 1)
	if len(ids) != 3 {
		t.Fatalf("子树应包含 3 个节点, got %v", ids)
	}
	seen := map[int64]bool{}
	for _, id := range ids {
		seen[id] = true
	}
	if !seen[1] || !seen[2] || !seen[3] || seen[4] {
		t.Fatalf("子树集合异常: %v", ids)
	}
}

func TestValidateLabelNameValue(t *testing.T) {
	if _, err := validateLabelNameValue("  "); err == nil {
		t.Fatal("空名称应报错")
	}
	if _, err := validateLabelNameValue(strings.Repeat("a", 64)); err != nil {
		t.Fatalf("64 字符应合法: %v", err)
	}
	if _, err := validateLabelNameValue(strings.Repeat("a", 65)); err == nil {
		t.Fatal("超长名称应报错")
	}
}

func TestDetectIconImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	mimeType, ext, ok := detectIconImage(buf.Bytes())
	if !ok || mimeType != "image/png" || ext != ".png" {
		t.Fatalf("PNG 识别异常: %q %q %v", mimeType, ext, ok)
	}
	if _, _, ok := detectIconImage([]byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)); ok {
		t.Fatal("SVG 不应被识别为支持的图标")
	}
}
