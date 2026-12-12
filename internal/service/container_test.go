package service

import (
	"strings"
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

func TestBuildContainerTree(t *testing.T) {
	items := []model.Container{
		{ID: 1, ParentID: 0, Name: "根一", ContainerTypeID: 10},
		{ID: 2, ParentID: 1, Name: "子一", ContainerTypeID: 11},
		{ID: 3, ParentID: 0, Name: "根二", ContainerTypeID: 10},
		{ID: 4, ParentID: 99, Name: "孤儿", ContainerTypeID: 10},
	}
	types := map[int64]model.ContainerType{
		10: {ID: 10, Name: "柜子", IconKind: "builtin", IconBuiltin: "Box"},
		11: {ID: 11, Name: "收纳盒", IconKind: "builtin", IconBuiltin: "Collection"},
	}
	tree := buildContainerTree(items, types)
	if len(tree) != 3 {
		t.Fatalf("根节点数量应为 3, got %d", len(tree))
	}
	var root1 *ContainerView
	for i := range tree {
		if tree[i].ID == 1 {
			root1 = &tree[i]
		}
	}
	if root1 == nil || len(root1.Children) != 1 || root1.Children[0].ID != 2 {
		t.Fatalf("子节点挂载异常: %+v", root1)
	}
	if root1.Type.Name != "柜子" || root1.Type.Icon.Key != "Box" {
		t.Fatalf("类型摘要异常: %+v", root1.Type)
	}
}

func TestWouldCreateContainerCycle(t *testing.T) {
	items := []model.Container{
		{ID: 1, ParentID: 0},
		{ID: 2, ParentID: 1},
		{ID: 3, ParentID: 2},
	}
	if !wouldCreateContainerCycle(items, 1, 3) {
		t.Fatal("移动到后代应检测为成环")
	}
	if wouldCreateContainerCycle(items, 3, 1) {
		t.Fatal("上移不应成环")
	}
	if wouldCreateContainerCycle(items, 2, 0) {
		t.Fatal("移动到根不应成环")
	}
}

func TestCollectContainerSubtree(t *testing.T) {
	items := []model.Container{
		{ID: 1, ParentID: 0},
		{ID: 2, ParentID: 1},
		{ID: 3, ParentID: 2},
		{ID: 4, ParentID: 0},
	}
	ids := collectContainerSubtree(items, 1)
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

func TestNextContainerSortOrder(t *testing.T) {
	items := []model.Container{
		{ID: 1, ParentID: 0, SortOrder: 0},
		{ID: 2, ParentID: 0, SortOrder: 4},
		{ID: 3, ParentID: 1, SortOrder: 9},
	}
	if got := nextContainerSortOrder(items, 0, 0); got != 5 {
		t.Fatalf("根节点下一个排序应为 5, got %d", got)
	}
	if got := nextContainerSortOrder(items, 0, 2); got != 1 {
		t.Fatalf("排除节点 2 后下一个排序应为 1, got %d", got)
	}
}

func TestValidateContainerNameValue(t *testing.T) {
	if _, err := validateContainerNameValue("  "); err == nil {
		t.Fatal("空名称应报错")
	}
	if _, err := validateContainerNameValue(strings.Repeat("a", 64)); err != nil {
		t.Fatalf("64 字符应合法: %v", err)
	}
	if _, err := validateContainerNameValue(strings.Repeat("a", 65)); err == nil {
		t.Fatal("超长名称应报错")
	}
}
