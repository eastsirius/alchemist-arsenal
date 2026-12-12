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
	maxContainerIconUploadBody = 1024 * 1024
	maxContainerIconFileSize   = 512 * 1024
)

func (h *Handler) listContainerTypes(c *gin.Context) {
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
	views, err := h.svc.ListContainerTypes(c.Request.Context(), user, wsID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, views)
}

func (h *Handler) createContainerType(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ContainerTypeInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.CreateContainerType(c.Request.Context(), currentUser(c), wsID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) updateContainerType(c *gin.Context) {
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
	var patch service.ContainerTypePatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.UpdateContainerType(c.Request.Context(), currentUser(c), wsID, typeID, patch)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) deleteContainerType(c *gin.Context) {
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
	if err := h.svc.DeleteContainerType(c.Request.Context(), currentUser(c), wsID, typeID); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) containerTree(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	views, err := h.svc.ContainerTree(c.Request.Context(), currentUser(c), wsID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, views)
}

func (h *Handler) createContainer(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ContainerInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.CreateContainer(c.Request.Context(), currentUser(c), wsID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) updateContainer(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	containerID, ok := parseID(c, "containerId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var patch service.ContainerPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.UpdateContainer(c.Request.Context(), currentUser(c), wsID, containerID, patch)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) moveContainer(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	containerID, ok := parseID(c, "containerId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ContainerMoveInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.MoveContainer(c.Request.Context(), currentUser(c), wsID, containerID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) deleteContainer(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	containerID, ok := parseID(c, "containerId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if err := h.svc.DeleteContainer(c.Request.Context(), currentUser(c), wsID, containerID); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) listContainerIcons(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	views, err := h.svc.ListContainerIcons(c.Request.Context(), currentUser(c), wsID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, views)
}

func (h *Handler) uploadContainerIcon(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxContainerIconUploadBody)
	file, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			h.abort(c, apperr.ContainerIconTooLarge)
			return
		}
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if file.Size > maxContainerIconFileSize {
		h.abort(c, apperr.ContainerIconTooLarge)
		return
	}
	f, err := file.Open()
	if err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxContainerIconFileSize+1))
	if err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if len(data) > maxContainerIconFileSize {
		h.abort(c, apperr.ContainerIconTooLarge)
		return
	}
	view, err := h.svc.UploadContainerIcon(c.Request.Context(), currentUser(c), wsID, data, file.Filename)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) getContainerIcon(c *gin.Context) {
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
	content, err := h.svc.GetContainerIcon(c.Request.Context(), currentUser(c), wsID, iconID)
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
		h.log.Warn("输出货柜图标失败", "icon_id", iconID, "error", err)
	}
}

func (h *Handler) deleteContainerIcon(c *gin.Context) {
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
	if err := h.svc.DeleteContainerIcon(c.Request.Context(), currentUser(c), wsID, iconID); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) builtinContainerIcons(c *gin.Context) {
	c.JSON(http.StatusOK, h.svc.BuiltinContainerIcons())
}
