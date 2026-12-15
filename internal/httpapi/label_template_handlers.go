package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/service"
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
