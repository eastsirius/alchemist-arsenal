package imageicon

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf8"

	_ "golang.org/x/image/webp"
)

const (
	// MaxBytes 是单个图标文件的最大字节数。
	MaxBytes = 512 * 1024
	// MaxDimension 是图标的最大宽高。
	MaxDimension = 1024
	// MaxOriginalName 是原始文件名的最大字符数。
	MaxOriginalName = 255
)

// Detect 根据文件头识别支持的图标类型，仅允许 PNG/JPEG/WebP。
func Detect(data []byte) (mime string, ext string, ok bool) {
	if len(data) >= 12 && string(data[0:4]) == "RIFF" && string(data[8:12]) == "WEBP" {
		return "image/webp", ".webp", true
	}
	switch http.DetectContentType(data) {
	case "image/png":
		return "image/png", ".png", true
	case "image/jpeg":
		return "image/jpeg", ".jpg", true
	default:
		return "", "", false
	}
}

// DecodeConfig 校验图片内容并返回尺寸。
func DecodeConfig(data []byte) (image.Config, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	return cfg, err
}

// RandomKey 生成对象存储 key，形如 prefix/workspaceID/<随机>.<ext>。
func RandomKey(prefix string, workspaceID int64, ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s/%d/%s%s", strings.Trim(prefix, "/"), workspaceID, hex.EncodeToString(buf), ext), nil
}

// SanitizeFilename 去掉路径并截断文件名，仅用于展示。
func SanitizeFilename(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if utf8.RuneCountInString(name) > MaxOriginalName {
		name = string([]rune(name)[:MaxOriginalName])
	}
	return name
}
