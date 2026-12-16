package httpapi

import (
	"errors"
	"io"
	"net/http"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/service"
)

const (
	maxSmartParseUploadBody = 24 * 1024 * 1024
	maxSmartParseImageBytes = 5 * 1024 * 1024
	maxSmartParseImages     = 4
)

func (h *Handler) parseSmartItemClass(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxSmartParseUploadBody)
	if err := c.Request.ParseMultipartForm(8 << 20); err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			h.abort(c, apperr.SmartItemClassImageTooLarge)
			return
		}
		h.abort(c, apperr.InvalidRequest)
		return
	}
	defer func() {
		if c.Request.MultipartForm != nil {
			_ = c.Request.MultipartForm.RemoveAll()
		}
	}()
	text := c.Request.FormValue("text")
	files := c.Request.MultipartForm.File["images"]
	if len(files) > maxSmartParseImages {
		h.abort(c, apperr.SmartItemClassImageTooMany)
		return
	}
	images := make([]service.SmartItemClassImage, 0, len(files))
	for _, header := range files {
		if header.Size > maxSmartParseImageBytes {
			h.abort(c, apperr.SmartItemClassImageTooLarge)
			return
		}
		file, err := header.Open()
		if err != nil {
			h.abort(c, apperr.InvalidRequest)
			return
		}
		data, readErr := io.ReadAll(io.LimitReader(file, maxSmartParseImageBytes+1))
		_ = file.Close()
		if readErr != nil {
			h.abort(c, apperr.InvalidRequest)
			return
		}
		if len(data) > maxSmartParseImageBytes {
			h.abort(c, apperr.SmartItemClassImageTooLarge)
			return
		}
		images = append(images, service.SmartItemClassImage{
			Filename: header.Filename,
			Data:     data,
		})
	}

	if len(images) == 0 && utf8.RuneCountInString(text) == 0 {
		h.log.Warn("智能解析输入为空",
			"content_type", c.GetHeader("Content-Type"),
			"content_length", c.Request.ContentLength,
			"text_runes", utf8.RuneCountInString(text),
			"image_count", len(images),
		)
	}
	result, err := h.svc.ParseSmartItemClass(c.Request.Context(), currentUser(c), wsID, service.SmartItemClassParseInput{
		Text:   text,
		Images: images,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}
