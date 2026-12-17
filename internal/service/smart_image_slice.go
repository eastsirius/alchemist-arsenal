package service

import (
	"bytes"
	"image"
	"image/jpeg"
	"math"
	"time"

	"golang.org/x/image/draw"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
)

const (
	maxSmartItemClassTextLength       = 10000
	maxSmartItemClassImages           = 4
	maxSmartItemClassImageBytes       = 64 * 1024 * 1024
	maxSmartItemClassUploadBody       = 128 * 1024 * 1024
	maxSmartInputImageDimension       = 12000
	maxSmartLongImageHeight           = 100000
	maxSmartInputImagePixels    int64 = 160000000

	maxSmartFrames             = 128
	smartSliceHeight           = 1600
	smartSliceOverlap          = 160
	smartSliceStep             = smartSliceHeight - smartSliceOverlap
	maxSmartSliceBytes         = 5 * 1024 * 1024
	smartSliceJPEGQuality      = 90
	maxSmartBatchFrames        = 4
	maxSmartBatchConcurrency   = 3
	maxSmartParseTaskTTL       = 30 * time.Minute
	maxSmartParseTasksPerUser  = 2
	maxSmartParseRunningTasks  = 2
	maxSmartPreviewWarnings    = 20
	smartPreviewBoxMinSide     = 0.03
	smartPreviewPaddingRatio   = 0.03
	maxSmartPreviewBytes       = 2 * 1024 * 1024
	maxSmartPreviewDimension   = 2048
	smartLongScreenshotMinHigh = 2048
)

// isLongSmartScreenshot 判断图片是否为需要分段识别的长截图。
func isLongSmartScreenshot(width, height int) bool {
	if width <= 0 || height <= smartLongScreenshotMinHigh {
		return false
	}
	// 高宽比 >= 2.4
	return int64(height)*10 >= int64(width)*24
}

func validateSmartImageDimensions(width, height int, allowLong bool) (bool, error) {
	if width <= 0 || height <= 0 {
		return false, apperr.SmartItemClassImageTypeInvalid
	}
	if width > maxSmartInputImageDimension || height > maxSmartLongImageHeight {
		return false, apperr.SmartItemClassImageDimensions
	}
	if int64(width)*int64(height) > maxSmartInputImagePixels {
		return false, apperr.SmartItemClassImageDimensions
	}
	if isLongSmartScreenshot(width, height) {
		if !allowLong {
			return true, apperr.SmartItemClassLongImageRequiresTask
		}
		return true, nil
	}
	if width > maxSmartInputImageDimension || height > maxSmartInputImageDimension {
		return false, apperr.SmartItemClassImageDimensions
	}
	return false, nil
}

type smartSliceRange struct {
	Top    int
	Bottom int
}

type smartSliceFrame struct {
	Index       int
	SourceIndex int
	Top         int
	Bottom      int
	Width       int
	Height      int
	Data        []byte
	Mime        string
	Blank       bool
}

// computeSmartSliceRanges 根据图片高度计算切片范围，相邻切片保持固定的重叠高度。
func computeSmartSliceRanges(height int, chooseCut func(start, minCut, maxCut int) int) []smartSliceRange {
	if height <= 0 {
		return nil
	}
	ranges := make([]smartSliceRange, 0, height/smartSliceStep+2)
	start := 0
	for start < height {
		if height-start <= smartSliceHeight {
			ranges = append(ranges, smartSliceRange{Top: start, Bottom: height})
			break
		}
		minCut := start + smartSliceStep
		maxCut := start + smartSliceHeight
		cut := maxCut
		if chooseCut != nil {
			candidate := chooseCut(start, minCut, maxCut)
			if candidate >= minCut && candidate <= maxCut {
				cut = candidate
			}
		}
		ranges = append(ranges, smartSliceRange{Top: start, Bottom: cut})
		start = cut - smartSliceOverlap
	}
	return ranges
}

func smartRowScore(img image.Image, y int) float64 {
	bounds := img.Bounds()
	width := bounds.Dx()
	if width <= 1 {
		return 0
	}
	step := max(1, width/64)
	prev := -1.0
	total := 0.0
	count := 0
	for x := 0; x < width; x += step {
		r, g, b, _ := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
		luma := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 257.0
		if prev >= 0 {
			total += math.Abs(luma - prev)
			count++
		}
		prev = luma
	}
	if count == 0 {
		return 0
	}
	return total / float64(count)
}

func chooseSmartCutRow(img image.Image, _, minCut, maxCut int) int {
	bestRow := maxCut
	bestScore := math.Inf(1)
	bounds := img.Bounds()
	height := bounds.Dy()
	for y := minCut; y <= maxCut; y++ {
		if y < 0 || y >= height {
			continue
		}
		score := smartRowScore(img, y)
		if score < bestScore {
			bestScore = score
			bestRow = y
		}
	}
	return bestRow
}

func isBlankSmartSlice(img *image.RGBA) bool {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return true
	}
	bg := img.RGBAAt(bounds.Min.X, bounds.Min.Y)
	stepX := max(1, width/64)
	stepY := max(1, height/48)
	nonBackground := 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y += stepY {
		for x := bounds.Min.X; x < bounds.Max.X; x += stepX {
			c := img.RGBAAt(x, y)
			diff := absInt(int(c.R)-int(bg.R)) + absInt(int(c.G)-int(bg.G)) + absInt(int(c.B)-int(bg.B))
			if diff > 30 {
				nonBackground++
				if nonBackground > 2 {
					return false
				}
			}
		}
	}
	return true
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func encodeSmartSliceJPEG(img image.Image) ([]byte, error) {
	for _, quality := range []int{smartSliceJPEGQuality, 80, 70, 60, 50} {
		var buf bytes.Buffer
		if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
			return nil, err
		}
		if buf.Len() <= maxSmartSliceBytes {
			return buf.Bytes(), nil
		}
	}
	return nil, apperr.SmartItemClassImageTooLarge
}

// sliceSmartImage 将长截图按原始宽度切片，返回包含空白标记的帧列表。
func sliceSmartImage(img image.Image, sourceIndex int) ([]smartSliceFrame, error) {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()
	if width <= 0 || height <= 0 {
		return nil, apperr.SmartItemClassImageTypeInvalid
	}
	ranges := computeSmartSliceRanges(height, func(start, minCut, maxCut int) int {
		return chooseSmartCutRow(img, start, minCut, maxCut)
	})
	frames := make([]smartSliceFrame, 0, len(ranges))
	for index, r := range ranges {
		sliceHeight := r.Bottom - r.Top
		if sliceHeight <= 0 {
			continue
		}
		canvas := image.NewRGBA(image.Rect(0, 0, width, sliceHeight))
		for i := 0; i < len(canvas.Pix); i += 4 {
			canvas.Pix[i] = 255
			canvas.Pix[i+1] = 255
			canvas.Pix[i+2] = 255
			canvas.Pix[i+3] = 255
		}
		draw.Draw(canvas, canvas.Bounds(), img, image.Pt(bounds.Min.X, bounds.Min.Y+r.Top), draw.Over)
		data, err := encodeSmartSliceJPEG(canvas)
		if err != nil {
			return nil, err
		}
		frames = append(frames, smartSliceFrame{
			Index:       index,
			SourceIndex: sourceIndex,
			Top:         r.Top,
			Bottom:      r.Bottom,
			Width:       width,
			Height:      sliceHeight,
			Data:        data,
			Mime:        "image/jpeg",
			Blank:       isBlankSmartSlice(canvas),
		})
	}
	return frames, nil
}
