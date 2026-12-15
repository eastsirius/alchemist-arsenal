package service

import (
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

func TestLabelTemplateCanvasSize(t *testing.T) {
	if w, h, ok := LabelTemplateCanvasSize(model.LabelPaperDeliQ1A, model.LabelOrientationPortrait); !ok || w != 96 || h != 240 {
		t.Fatalf("纵向尺寸异常: %d×%d ok=%v", w, h, ok)
	}
	if w, h, ok := LabelTemplateCanvasSize(model.LabelPaperDeliQ1A, model.LabelOrientationLandscape); !ok || w != 240 || h != 96 {
		t.Fatalf("横向尺寸异常: %d×%d ok=%v", w, h, ok)
	}
	if _, _, ok := LabelTemplateCanvasSize("unknown", model.LabelOrientationPortrait); ok {
		t.Fatal("未知纸张规格应校验失败")
	}
}

func TestValidateLabelTemplateElements(t *testing.T) {
	valid := []LabelTemplateElement{
		{ID: "qr", Type: "qrcode", X: 10, Y: 10, Size: 60},
		{ID: "name", Type: "text", Variable: "item.class_name", X: 4, Y: 80, Width: 88, Height: 30, Align: "center", FontSize: 12, Bold: true},
	}
	if _, err := validateLabelTemplateElements(model.LabelTemplateKindItem, model.LabelPaperDeliQ1A, model.LabelOrientationPortrait, valid); err != nil {
		t.Fatalf("合法模版校验失败: %v", err)
	}

	cases := []struct {
		name     string
		kind     string
		paper    string
		orient   string
		elements []LabelTemplateElement
	}{
		{"空元素", model.LabelTemplateKindItem, model.LabelPaperDeliQ1A, model.LabelOrientationPortrait, nil},
		{"未知变量", model.LabelTemplateKindItem, model.LabelPaperDeliQ1A, model.LabelOrientationPortrait, []LabelTemplateElement{
			{ID: "t", Type: "text", Variable: "container.name", X: 0, Y: 0, Width: 20, Height: 20, Align: "left", FontSize: 10},
		}},
		{"文本越界", model.LabelTemplateKindItem, model.LabelPaperDeliQ1A, model.LabelOrientationPortrait, []LabelTemplateElement{
			{ID: "t", Type: "text", Variable: "item.uid", X: 90, Y: 0, Width: 20, Height: 20, Align: "left", FontSize: 10},
		}},
		{"字号非法", model.LabelTemplateKindItem, model.LabelPaperDeliQ1A, model.LabelOrientationPortrait, []LabelTemplateElement{
			{ID: "t", Type: "text", Variable: "item.uid", X: 0, Y: 0, Width: 20, Height: 20, Align: "left", FontSize: 40},
		}},
		{"多个二维码", model.LabelTemplateKindItem, model.LabelPaperDeliQ1A, model.LabelOrientationPortrait, []LabelTemplateElement{
			{ID: "q1", Type: "qrcode", X: 0, Y: 0, Size: 40},
			{ID: "q2", Type: "qrcode", X: 0, Y: 40, Size: 40},
		}},
		{"元素ID重复", model.LabelTemplateKindItem, model.LabelPaperDeliQ1A, model.LabelOrientationPortrait, []LabelTemplateElement{
			{ID: "same", Type: "qrcode", X: 0, Y: 0, Size: 40},
			{ID: "same", Type: "text", Variable: "item.uid", X: 0, Y: 40, Width: 20, Height: 20, Align: "left", FontSize: 10},
		}},
		{"横向文本越界", model.LabelTemplateKindContainer, model.LabelPaperDeliQ1A, model.LabelOrientationLandscape, []LabelTemplateElement{
			{ID: "t", Type: "text", Variable: "container.name", X: 200, Y: 0, Width: 60, Height: 20, Align: "left", FontSize: 10},
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := validateLabelTemplateElements(tc.kind, tc.paper, tc.orient, tc.elements); err == nil {
				t.Fatal("应校验失败")
			}
		})
	}
}

func TestDefaultLabelTemplatesValid(t *testing.T) {
	defaults := DefaultLabelTemplates()
	if len(defaults) != 2 {
		t.Fatalf("默认模版数量=%d", len(defaults))
	}
	for _, tpl := range defaults {
		elements, err := parseLabelTemplateElements(tpl.Elements)
		if err != nil {
			t.Fatalf("解析默认模版失败: %v", err)
		}
		if _, err := validateLabelTemplateElements(tpl.Kind, tpl.PaperSize, tpl.Orientation, elements); err != nil {
			t.Fatalf("默认模版无效 %s: %v", tpl.Kind, err)
		}
	}
}
