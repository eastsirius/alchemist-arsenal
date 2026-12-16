package httpapi

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/service"
)

const (
	maxItemPreviewUploadBody    = 4 * 1024 * 1024
	maxItemPreviewFileSize      = 2 * 1024 * 1024
	maxItemAttachmentUploadBody = 12 * 1024 * 1024
	maxItemAttachmentFileSize   = 10 * 1024 * 1024
)

func queryInt(c *gin.Context, key string) int64 {
	raw := c.Query(key)
	if raw == "" {
		return 0
	}
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return 0
	}
	return value
}

func queryBool(c *gin.Context, key string) bool {
	value, _ := strconv.ParseBool(c.Query(key))
	return value
}

func pageParams(c *gin.Context) (int, int) {
	page := int(queryInt(c, "page"))
	size := int(queryInt(c, "page_size"))
	return page, size
}

func bindOptionalJSON(c *gin.Context, dst any) error {
	if c.Request.ContentLength <= 0 {
		return nil
	}
	return c.ShouldBindJSON(dst)
}

// ---------- 物品类 ----------

func (h *Handler) listItemClasses(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	page, size := pageParams(c)
	result, err := h.svc.ListItemClasses(c.Request.Context(), currentUser(c), wsID, service.ItemClassListFilter{
		Query:          c.Query("q"),
		ShowDeprecated: queryBool(c, "show_deprecated"),
		Page:           page,
		PageSize:       size,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) createItemClass(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ItemClassInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.CreateItemClass(c.Request.Context(), currentUser(c), wsID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) getItemClass(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.ItemClass(c.Request.Context(), currentUser(c), wsID, classID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) updateItemClass(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var patch service.ItemClassPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.UpdateItemClass(c.Request.Context(), currentUser(c), wsID, classID, patch)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) deprecateItemClass(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ItemDeprecateInput
	if err := bindOptionalJSON(c, &in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.DeprecateItemClass(c.Request.Context(), currentUser(c), wsID, classID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) restoreItemClass(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.RestoreItemClass(c.Request.Context(), currentUser(c), wsID, classID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) uploadItemClassPreview(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	data, err := readMultipartFile(c, "file", maxItemPreviewUploadBody, maxItemPreviewFileSize)
	if err != nil {
		h.abort(c, err)
		return
	}
	if err := h.svc.UploadItemClassPreview(c.Request.Context(), currentUser(c), wsID, classID, data); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) getItemClassPreview(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	content, err := h.svc.GetItemClassPreview(c.Request.Context(), currentUser(c), wsID, classID)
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
		h.log.Warn("输出物品预览图失败", "class_id", classID, "error", err)
	}
}

func (h *Handler) deleteItemClassPreview(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if err := h.svc.DeleteItemClassPreview(c.Request.Context(), currentUser(c), wsID, classID); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---------- 附件 ----------

func (h *Handler) listItemClassAttachments(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	views, err := h.svc.ListItemClassAttachments(c.Request.Context(), currentUser(c), wsID, classID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, views)
}

func (h *Handler) uploadItemClassAttachment(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxItemAttachmentUploadBody)
	file, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			h.abort(c, apperr.ItemAttachmentTooLarge)
			return
		}
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if file.Size > maxItemAttachmentFileSize {
		h.abort(c, apperr.ItemAttachmentTooLarge)
		return
	}
	f, err := file.Open()
	if err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxItemAttachmentFileSize+1))
	if err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if len(data) > maxItemAttachmentFileSize {
		h.abort(c, apperr.ItemAttachmentTooLarge)
		return
	}
	name := c.PostForm("name")
	view, err := h.svc.UploadItemClassAttachment(c.Request.Context(), currentUser(c), wsID, classID, name, file.Filename, data)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) addItemClassReferenceAttachment(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ReferenceAttachmentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.AddReferenceAttachment(c.Request.Context(), currentUser(c), wsID, classID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, view)
}

func (h *Handler) getItemClassAttachmentContent(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	attachmentID, ok := parseID(c, "attachmentId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	content, err := h.svc.GetItemClassAttachmentContent(c.Request.Context(), currentUser(c), wsID, classID, attachmentID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	defer content.Reader.Close()

	disposition := "attachment"
	if content.Previewable && c.Query("download") != "1" {
		disposition = "inline"
	}
	header := "attachment"
	if encoded := mime.FormatMediaType(disposition, map[string]string{"filename": content.Name}); encoded != "" {
		header = encoded
	}
	if match := c.GetHeader("If-None-Match"); match != "" && match == content.ETag {
		c.Header("ETag", content.ETag)
		c.Status(http.StatusNotModified)
		return
	}
	c.Header("Content-Type", content.Mime)
	c.Header("Content-Length", strconv.FormatInt(content.Size, 10))
	c.Header("Content-Disposition", header)
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Cache-Control", "private, max-age=3600")
	c.Header("ETag", content.ETag)
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, content.Reader); err != nil {
		h.log.Warn("输出物品附件失败", "attachment_id", attachmentID, "error", err)
	}
}

func (h *Handler) deleteItemClassAttachment(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	attachmentID, ok := parseID(c, "attachmentId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	if err := h.svc.DeleteItemClassAttachment(c.Request.Context(), currentUser(c), wsID, classID, attachmentID); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---------- 物品 ----------

func (h *Handler) listItems(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	page, size := pageParams(c)
	result, err := h.svc.ListItems(c.Request.Context(), currentUser(c), wsID, service.ItemListFilter{
		Query:          c.Query("q"),
		ShowDeprecated: queryBool(c, "show_deprecated"),
		ClassID:        queryInt(c, "class_id"),
		ContainerID:    queryInt(c, "container_id"),
		OutboundStatus: c.Query("outbound_status"),
		Page:           page,
		PageSize:       size,
	})
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) createItems(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ItemCreateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	views, err := h.svc.CreateItems(c.Request.Context(), currentUser(c), wsID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, views)
}

func (h *Handler) createItemsWithClass(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ItemWithClassInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	result, err := h.svc.CreateItemsWithClass(c.Request.Context(), currentUser(c), wsID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, result)
}

func (h *Handler) getItem(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.Item(c.Request.Context(), currentUser(c), wsID, itemID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) updateItem(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var patch service.ItemRemarkPatch
	if err := c.ShouldBindJSON(&patch); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.UpdateItemRemark(c.Request.Context(), currentUser(c), wsID, itemID, patch)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) stockInItem(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.StockInInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.StockIn(c.Request.Context(), currentUser(c), wsID, itemID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) stockOutItem(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.StockOutInput
	if err := bindOptionalJSON(c, &in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.StockOut(c.Request.Context(), currentUser(c), wsID, itemID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) attachItem(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ItemAttachInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.AttachItem(c.Request.Context(), currentUser(c), wsID, itemID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) detachItem(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ItemDetachInput
	if err := c.ShouldBindJSON(&in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.DetachItem(c.Request.Context(), currentUser(c), wsID, itemID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) deprecateItem(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	var in service.ItemDeprecateInput
	if err := bindOptionalJSON(c, &in); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.DeprecateItem(c.Request.Context(), currentUser(c), wsID, itemID, in)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) restoreItem(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	view, err := h.svc.RestoreItem(c.Request.Context(), currentUser(c), wsID, itemID)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, view)
}

func (h *Handler) itemLogs(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	itemID, ok := parseID(c, "itemId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	page, size := pageParams(c)
	result, err := h.svc.ItemLogs(c.Request.Context(), currentUser(c), wsID, itemID, page, size)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

func (h *Handler) itemClassLogs(c *gin.Context) {
	wsID, ok := parseID(c, "id")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	classID, ok := parseID(c, "classId")
	if !ok {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	page, size := pageParams(c)
	result, err := h.svc.ItemClassLogs(c.Request.Context(), currentUser(c), wsID, classID, page, size)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, result)
}

// readMultipartFile 读取 multipart 文件并对请求体与文件大小做上限校验。
func readMultipartFile(c *gin.Context, field string, maxBody, maxFile int64) ([]byte, error) {
	return readMultipartFileWithErrors(c, field, maxBody, maxFile, apperr.ItemPreviewTooLarge, apperr.InvalidRequest)
}

func readMultipartFileWithErrors(
	c *gin.Context,
	field string,
	maxBody, maxFile int64,
	tooLarge *apperr.Error,
	invalid *apperr.Error,
) ([]byte, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBody)
	file, err := c.FormFile(field)
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			return nil, tooLarge
		}
		return nil, invalid
	}
	if file.Size > maxFile {
		return nil, tooLarge
	}
	f, err := file.Open()
	if err != nil {
		return nil, invalid
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxFile+1))
	if err != nil {
		return nil, invalid
	}
	if int64(len(data)) > maxFile {
		return nil, tooLarge
	}
	return data, nil
}
