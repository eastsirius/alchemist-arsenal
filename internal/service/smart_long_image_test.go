package service

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
)

func TestIsLongSmartScreenshot(t *testing.T) {
	cases := []struct {
		width  int
		height int
		want   bool
	}{
		{1080, 2048, false},
		{1080, 2400, false},
		{1080, 2592, true},
		{1080, 100000, true},
		{1440, 100000, true},
		{1000, 2400, true},
		{12000, 12000, false},
	}
	for _, tc := range cases {
		if got := isLongSmartScreenshot(tc.width, tc.height); got != tc.want {
			t.Fatalf("isLongSmartScreenshot(%d,%d)=%v want %v", tc.width, tc.height, got, tc.want)
		}
	}
}

func TestValidateSmartImageDimensions(t *testing.T) {
	long, err := validateSmartImageDimensions(1080, 100000, true)
	if err != nil || !long {
		t.Fatalf("1080x100000 long should pass: long=%v err=%v", long, err)
	}
	long, err = validateSmartImageDimensions(1080, 100000, false)
	if err != apperr.SmartItemClassLongImageRequiresTask || !long {
		t.Fatalf("sync long image expected task required: long=%v err=%v", long, err)
	}
	long, err = validateSmartImageDimensions(1440, 100000, true)
	if err != nil || !long {
		t.Fatalf("1440x100000 should pass: %v %v", long, err)
	}
	if _, err := validateSmartImageDimensions(1080, 100001, true); err != apperr.SmartItemClassImageDimensions {
		t.Fatalf("height over limit expected dimensions error, got %v", err)
	}
	if _, err := validateSmartImageDimensions(2000, 100000, true); err != apperr.SmartItemClassImageDimensions {
		t.Fatalf("pixels over limit expected dimensions error, got %v", err)
	}
	if _, err := validateSmartImageDimensions(12001, 1, true); err != apperr.SmartItemClassImageDimensions {
		t.Fatalf("width over limit expected dimensions error, got %v", err)
	}
	long, err = validateSmartImageDimensions(1080, 2400, true)
	if err != nil || long {
		t.Fatalf("normal portrait should pass and not long: long=%v err=%v", long, err)
	}
}

func TestComputeSmartSliceRanges100000(t *testing.T) {
	ranges := computeSmartSliceRanges(100000, nil)
	if len(ranges) == 0 || ranges[0].Top != 0 || ranges[len(ranges)-1].Bottom != 100000 {
		t.Fatalf("bad ranges coverage: %+v", ranges)
	}
	if ranges[0].Top != 0 || ranges[0].Bottom != 1600 {
		t.Fatalf("first range unexpected: %+v", ranges[0])
	}
	if ranges[1].Top != 1440 || ranges[1].Bottom != 3040 {
		t.Fatalf("second range overlap unexpected: %+v", ranges[1])
	}
	if len(ranges) > maxSmartFrames {
		t.Fatalf("100000 height produced too many ranges: %d", len(ranges))
	}
	for i, r := range ranges {
		if r.Bottom-r.Top > smartSliceHeight || r.Bottom <= r.Top {
			t.Fatalf("range %d invalid height: %+v", i, r)
		}
		if i > 0 {
			prev := ranges[i-1]
			if r.Top >= prev.Bottom {
				t.Fatalf("gap between range %d and %d", i-1, i)
			}
			if prev.Bottom-r.Top < smartSliceOverlap {
				t.Fatalf("overlap too small between range %d and %d: %+v %+v", i-1, i, prev, r)
			}
		}
	}

	minRanges := computeSmartSliceRanges(100000, func(start, minCut, maxCut int) int {
		return minCut
	})
	if len(minRanges) > maxSmartFrames {
		t.Fatalf("min cut ranges exceed frame cap: %d", len(minRanges))
	}
	if minRanges[len(minRanges)-1].Bottom != 100000 {
		t.Fatalf("min cut ranges not covering height: %+v", minRanges[len(minRanges)-1])
	}
}

func stripeImage(width, height int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
		img.Pix[i+1] = 255
		img.Pix[i+2] = 255
		img.Pix[i+3] = 255
	}
	for y := 20; y < height-20; y += 80 {
		for x := 10; x < width-10; x++ {
			for dy := 0; dy < 18 && y+dy < height; dy++ {
				img.SetRGBA(x, y+dy, color.RGBA{R: 20, G: 20, B: 20, A: 255})
			}
		}
	}
	return img
}

func TestSliceSmartImage(t *testing.T) {
	img := stripeImage(200, 5000)
	frames, err := sliceSmartImage(img, 0)
	if err != nil {
		t.Fatalf("sliceSmartImage: %v", err)
	}
	if len(frames) < 4 {
		t.Fatalf("expected >=4 frames, got %d", len(frames))
	}
	hasNonBlank := false
	for i, frame := range frames {
		if frame.Index != i || frame.Width != 200 || frame.Height <= 0 || frame.Mime != "image/jpeg" || len(frame.Data) == 0 {
			t.Fatalf("frame %d invalid: %+v", i, frame)
		}
		if len(frame.Data) > maxSmartSliceBytes {
			t.Fatalf("frame %d too large", i)
		}
		cfg, err := jpeg.DecodeConfig(bytes.NewReader(frame.Data))
		if err != nil || cfg.Width != 200 || cfg.Height != frame.Height {
			t.Fatalf("frame %d jpeg invalid: cfg=%+v err=%v", i, cfg, err)
		}
		if !frame.Blank {
			hasNonBlank = true
		}
	}
	if !hasNonBlank {
		t.Fatal("stripe image should produce non-blank frames")
	}

	blank := image.NewRGBA(image.Rect(0, 0, 100, 100))
	for i := 0; i < len(blank.Pix); i += 4 {
		blank.Pix[i], blank.Pix[i+1], blank.Pix[i+2], blank.Pix[i+3] = 255, 255, 255, 255
	}
	if !isBlankSmartSlice(blank) {
		t.Fatal("uniform white slice should be blank")
	}
}

func TestParseSmartPartialAndSelectCandidate(t *testing.T) {
	content := `{"name":"商品","description":"简介","detail_md":"- 规格","unit_price":"12.5","status":"out_of_stock","tag_ids":[1,"2"],"preview_candidates":[{"frame_index":1,"box":[0.1,0.2,0.5,0.4],"reason":"主图","score":0.9},{"frame_index":2,"box":[0,0,0,0],"reason":"无效"},{"frame_index":"3","box":[0.1,0.1,0.2,0.2],"score":2}],"warnings":["w1"]}`
	partial, err := parseSmartPartial(content)
	if err != nil {
		t.Fatalf("parseSmartPartial: %v", err)
	}
	if partial.Name != "商品" || partial.Description != "简介" || partial.DetailMD != "- 规格" ||
		!partial.UnitPriceSet || partial.UnitPrice != 12.5 || partial.Status != "out_of_stock" ||
		len(partial.TagIDs) != 2 || len(partial.Warnings) != 1 {
		t.Fatalf("partial fields unexpected: %+v", partial)
	}
	if len(partial.PreviewCandidates) != 2 {
		t.Fatalf("expected 2 valid candidates, got %+v", partial.PreviewCandidates)
	}
	if partial.PreviewCandidates[0].FrameIndex != 1 || partial.PreviewCandidates[1].FrameIndex != 3 || partial.PreviewCandidates[1].Score != 1 {
		t.Fatalf("candidates unexpected: %+v", partial.PreviewCandidates)
	}

	candidates := []smartMergeCandidate{
		{ID: "C0", FrameIndex: 0, Box: []float64{0.1, 0.1, 0.2, 0.2}, Score: 0.5},
		{ID: "C1", FrameIndex: 2, Box: []float64{0.2, 0.2, 0.3, 0.3}, Score: 0.9},
	}
	rawID, _ := json.Marshal("C0")
	selected, warnings := selectSmartPreviewCandidate(rawID, candidates)
	if selected == nil || selected.ID != "C0" || len(warnings) != 0 {
		t.Fatalf("expected C0 selected: %+v %v", selected, warnings)
	}
	rawID, _ = json.Marshal("missing")
	selected, warnings = selectSmartPreviewCandidate(rawID, candidates)
	if selected == nil || selected.ID != "C1" || len(warnings) != 1 {
		t.Fatalf("expected fallback best candidate with warning: %+v %v", selected, warnings)
	}
	selected, warnings = selectSmartPreviewCandidate(nil, candidates)
	if selected == nil || selected.ID != "C1" || len(warnings) != 0 {
		t.Fatalf("expected default best candidate: %+v %v", selected, warnings)
	}
}
