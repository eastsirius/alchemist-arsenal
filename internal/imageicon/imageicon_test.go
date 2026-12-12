package imageicon

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestDetectPNG(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1, 1))
	img.Set(0, 0, color.RGBA{A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	mimeType, ext, ok := Detect(buf.Bytes())
	if !ok || mimeType != "image/png" || ext != ".png" {
		t.Fatalf("PNG 识别异常: %q %q %v", mimeType, ext, ok)
	}
	cfg, err := DecodeConfig(buf.Bytes())
	if err != nil || cfg.Width != 1 || cfg.Height != 1 {
		t.Fatalf("尺寸解析异常: %+v %v", cfg, err)
	}
}

func TestDetectRejectsSVG(t *testing.T) {
	if _, _, ok := Detect([]byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`)); ok {
		t.Fatal("SVG 不应被识别为支持的图标")
	}
}

func TestRandomKey(t *testing.T) {
	key, err := RandomKey("container-icons", 7, ".png")
	if err != nil {
		t.Fatalf("RandomKey: %v", err)
	}
	if len(key) < len("container-icons/7/") || key[:18] != "container-icons/7/" {
		t.Fatalf("key 前缀异常: %q", key)
	}
}

func TestSanitizeFilename(t *testing.T) {
	if got := SanitizeFilename("../../x.png"); got != "x.png" {
		t.Fatalf("文件名清洗异常: %q", got)
	}
}
