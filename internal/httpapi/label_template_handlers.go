package httpapi

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/service"
)

const (
	maxLabelBackgroundUploadBody = 4 * 1024 * 1024
	maxLabelBackgroundFileSize   = 2 * 1024 * 1024
)

func (h *Handler) listLabelTemplates(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	views, err := h.svc.ListLabelTemplates(c.Request.Context(), currentUser(c), wsID, c.Query("kind"))
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, views)
}

func (h *Handler) createLabelTemplate(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.LabelTemplateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.CreateLabelTemplate(c.Request.Context(), currentUser(c), wsID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) getLabelTemplate(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	templateID, ok := parseID(c, "templateId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.LabelTemplate(c.Request.Context(), currentUser(c), wsID, templateID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) updateLabelTemplate(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	templateID, ok := parseID(c, "templateId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var patch service.LabelTemplatePatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.UpdateLabelTemplate(c.Request.Context(), currentUser(c), wsID, templateID, patch)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) deleteLabelTemplate(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	templateID, ok := parseID(c, "templateId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if err := h.svc.DeleteLabelTemplate(c.Request.Context(), currentUser(c), wsID, templateID); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) uploadLabelTemplateBackground(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	templateID, ok := parseID(c, "templateId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	data, err := readMultipartFileWithErrors(
		c,
		"file",
		maxLabelBackgroundUploadBody,
		maxLabelBackgroundFileSize,
		apperr.LabelTemplateBgTooLarge,
		apperr.InvalidRequest,
	)
	if err != nil {
		h.abort(c, err)
		return
	}
	view, err := h.svc.UploadLabelTemplateBackground(c.Request.Context(), currentUser(c), wsID, templateID, data)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) getLabelTemplateBackground(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	templateID, ok := parseID(c, "templateId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	content, err := h.svc.LabelTemplateBackground(c.Request.Context(), currentUser(c), wsID, templateID)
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
	c.Header("X-Content-Type-Options", "nosniff")
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, content.Reader); err != nil {
		h.log.Warn("输出标签背景失败", "template_id", templateID, "error", err)
	}
}
