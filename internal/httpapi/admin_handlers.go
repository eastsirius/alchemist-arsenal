package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/service"
)

func (h *Handler) listLocalUsers(c *gin.Context) {
	users, err := h.svc.ListLocalUsers(c.Request.Context(), currentUser(c))
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *Handler) createLocalUser(c *gin.Context) {
	var in service.CreateLocalUserInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	user, err := h.svc.CreateLocalUser(c.Request.Context(), currentUser(c), in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, user)
}

func (h *Handler) updateLocalUser(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.UpdateLocalUserInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	user, err := h.svc.UpdateLocalUser(c.Request.Context(), currentUser(c), id, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, user)
}
