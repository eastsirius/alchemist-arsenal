package httpapi

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/service"
)

const (
	maxLabelIconUploadBody = 1024 * 1024
	maxLabelIconFileSize   = 512 * 1024
)

func (h *Handler) listLabelTypes(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	user := currentUser(c)
	if user == nil {
		h.abort(c, apperr.Unauthorized)
		return
	}
	views, err := h.svc.ListLabelTypes(c.Request.Context(), user, wsID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, views)
}

func (h *Handler) createLabelType(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.LabelTypeInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.CreateLabelType(c.Request.Context(), currentUser(c), wsID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) updateLabelType(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	typeID, ok := parseID(c, "typeId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var patch service.LabelTypePatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.UpdateLabelType(c.Request.Context(), currentUser(c), wsID, typeID, patch)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) deleteLabelType(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	typeID, ok := parseID(c, "typeId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if err := h.svc.DeleteLabelType(c.Request.Context(), currentUser(c), wsID, typeID); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) labelTree(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	typeID, ok := parseID(c, "typeId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	views, err := h.svc.LabelTree(c.Request.Context(), currentUser(c), wsID, typeID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, views)
}

func (h *Handler) createLabel(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	typeID, ok := parseID(c, "typeId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.LabelInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.CreateLabel(c.Request.Context(), currentUser(c), wsID, typeID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) updateLabel(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	typeID, ok := parseID(c, "typeId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	labelID, ok := parseID(c, "labelId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var patch service.LabelPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.UpdateLabel(c.Request.Context(), currentUser(c), wsID, typeID, labelID, patch)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) deleteLabel(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	typeID, ok := parseID(c, "typeId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	labelID, ok := parseID(c, "labelId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if err := h.svc.DeleteLabel(c.Request.Context(), currentUser(c), wsID, typeID, labelID); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listLabelIcons(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	views, err := h.svc.ListLabelIcons(c.Request.Context(), currentUser(c), wsID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, views)
}

func (h *Handler) uploadLabelIcon(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxLabelIconUploadBody)
	file, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			h.abort(c, apperr.LabelIconTooLarge)
			return
		}
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if file.Size > maxLabelIconFileSize {
		h.abort(c, apperr.LabelIconTooLarge)
		return
	}
	f, err := file.Open()
	if err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxLabelIconFileSize+1))
	if err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if len(data) > maxLabelIconFileSize {
		h.abort(c, apperr.LabelIconTooLarge)
		return
	}
	view, err := h.svc.UploadLabelIcon(c.Request.Context(), currentUser(c), wsID, data, file.Filename)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) getLabelIcon(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	iconID, ok := parseID(c, "iconId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	content, err := h.svc.GetLabelIcon(c.Request.Context(), currentUser(c), wsID, iconID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	defer content.Reader.Close()

	if match := c.GetHeader("If-None-Match"); match != "" && match == content.ETag {
		c.Header("ETag", content.ETag)
		c.Status(http.StatusNotModified)
		return
	}
	c.Header("Content-Type", content.Mime)
	c.Header("Content-Length", strconv.FormatInt(content.Size, 10))
	c.Header("Cache-Control", "private, max-age=86400")
	c.Header("ETag", content.ETag)
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, content.Reader); err != nil {
		h.log.Warn("输出图标失败", "icon_id", iconID, "error", err)
	}
}

func (h *Handler) deleteLabelIcon(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	iconID, ok := parseID(c, "iconId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if err := h.svc.DeleteLabelIcon(c.Request.Context(), currentUser(c), wsID, iconID); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) builtinLabelIcons(c *gin.Context) {
	c.JSON(http.StatusOK, h.svc.BuiltinLabelIcons())
}
