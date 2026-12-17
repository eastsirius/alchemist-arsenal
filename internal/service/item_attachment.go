package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/imageicon"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

const (
	maxItemAttachmentBytes      = 64 * 1024 * 1024
	maxItemAttachmentOtherBytes = 10 * 1024 * 1024
	maxItemPreviewBytes         = 2 * 1024 * 1024
	maxItemPreviewDimension     = 2048
	maxAttachmentNameLength     = 255
	maxReferencePathLength      = 1024
)

// AttachmentContent 是附件文件读取结果。
type AttachmentContent struct {
	Reader      io.ReadCloser
	Mime        string
	Size        int64
	Name        string
	Previewable bool
	ETag        string
}

// ItemPreviewContent 是物品类预览图读取结果。
type ItemPreviewContent struct {
	Reader io.ReadCloser
	Mime   string
	Size   int64
	ETag   string
}

// ReferenceAttachmentInput 是添加引用附件请求。
type ReferenceAttachmentInput struct {
	Name    string `json:"name"`
	RefPath string `json:"ref_path"`
}

func attachmentPreviewable(mimeType, name string) bool {
	baseMime := mimeType
	if parsed, _, err := mime.ParseMediaType(mimeType); err == nil {
		baseMime = parsed
	}
	switch baseMime {
	case "image/png", "image/jpeg", "image/webp", "image/gif",
		"application/pdf", "text/plain", "text/markdown", "text/csv",
		"application/json", "application/xml", "text/xml":
		return true
	}
	switch strings.ToLower(filepath.Ext(name)) {
	case ".md", ".markdown", ".txt", ".csv", ".json", ".xml", ".log":
		return true
	default:
		return false
	}
}

func safeExtension(name string) string {
	ext := strings.ToLower(filepath.Ext(name))
	if len(ext) < 2 || len(ext) > 12 {
		return ".bin"
	}
	for _, r := range ext[1:] {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			continue
		}
		return ".bin"
	}
	return ext
}

func validateAttachmentName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.ItemAttachmentInvalid
	}
	if utf8.RuneCountInString(name) > maxAttachmentNameLength {
		return "", apperr.ItemAttachmentInvalid
	}
	return name, nil
}

func (s *Service) classForAttachment(ctx context.Context, workspaceID, classID int64, manage bool) (*model.ItemClass, error) {
	class, err := s.itemClassExists(ctx, workspaceID, classID)
	if err != nil {
		return nil, err
	}
	if manage && class.Status == model.ItemClassStatusDeprecated {
		return nil, apperr.ItemClassDeprecated
	}
	return class, nil
}

// ListItemClassAttachments 返回物品类附件列表。
func (s *Service) ListItemClassAttachments(ctx context.Context, user *model.User, workspaceID, classID int64) ([]AttachmentView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	if _, err := s.classForAttachment(ctx, workspaceID, classID, false); err != nil {
		return nil, err
	}
	items, err := s.store.ItemClassAttachments(ctx, workspaceID, classID)
	if err != nil {
		return nil, err
	}
	views := make([]AttachmentView, 0, len(items))
	for _, item := range items {
		views = append(views, attachmentView(item))
	}
	return views, nil
}

// UploadItemClassAttachment 上传内建附件，图片附件最大 64MB，其他附件最大 10MB。
func (s *Service) UploadItemClassAttachment(ctx context.Context, user *model.User, workspaceID, classID int64, name, filename string, data io.Reader, size int64) (*AttachmentView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	if _, err := s.classForAttachment(ctx, workspaceID, classID, true); err != nil {
		return nil, err
	}
	if data == nil || size <= 0 {
		return nil, apperr.ItemAttachmentInvalid
	}
	if size > maxItemAttachmentBytes {
		return nil, apperr.ItemAttachmentTooLarge
	}
	displayName := strings.TrimSpace(name)
	if displayName == "" {
		displayName = filename
	}
	displayName, err := validateAttachmentName(displayName)
	if err != nil {
		return nil, err
	}
	header := make([]byte, 512)
	n, readErr := io.ReadFull(data, header)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
		return nil, apperr.ItemAttachmentInvalid
	}
	if n == 0 {
		return nil, apperr.ItemAttachmentInvalid
	}
	mimeType := http.DetectContentType(header[:n])
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	limit := int64(maxItemAttachmentOtherBytes)
	if strings.HasPrefix(mimeType, "image/") {
		limit = maxItemAttachmentBytes
	}
	if size > limit {
		return nil, apperr.ItemAttachmentTooLarge
	}
	key, err := imageicon.RandomKey("item-attachments", workspaceID, safeExtension(filename))
	if err != nil {
		return nil, err
	}
	reader := io.MultiReader(bytes.NewReader(header[:n]), data)
	if err := s.storage.Put(ctx, key, reader, size, mimeType); err != nil {
		return nil, err
	}
	item := &model.ItemClassAttachment{
		WorkspaceID: workspaceID,
		ItemClassID: classID,
		Kind:        "builtin",
		Name:        displayName,
		ObjectKey:   key,
		Mime:        mimeType,
		SizeBytes:   size,
		CreatedBy:   user.ID,
	}
	log := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionAttachmentAdd, "",
		[]FieldChange{{Field: "name", New: displayName}, {Field: "kind", New: "builtin"}})
	if err := s.store.CreateItemClassAttachmentWithLog(ctx, item, log); err != nil {
		_ = s.storage.Delete(context.WithoutCancel(ctx), key)
		return nil, err
	}
	view := attachmentView(*item)
	return &view, nil
}

// AddReferenceAttachment 添加引用附件。
func (s *Service) AddReferenceAttachment(ctx context.Context, user *model.User, workspaceID, classID int64, in ReferenceAttachmentInput) (*AttachmentView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	if _, err := s.classForAttachment(ctx, workspaceID, classID, true); err != nil {
		return nil, err
	}
	name, err := validateAttachmentName(in.Name)
	if err != nil {
		return nil, err
	}
	refPath := strings.TrimSpace(in.RefPath)
	if refPath == "" || utf8.RuneCountInString(refPath) > maxReferencePathLength {
		return nil, apperr.ItemAttachmentInvalid
	}
	item := &model.ItemClassAttachment{
		WorkspaceID: workspaceID,
		ItemClassID: classID,
		Kind:        "reference",
		Name:        name,
		RefPath:     refPath,
		CreatedBy:   user.ID,
	}
	log := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionAttachmentAdd, "",
		[]FieldChange{{Field: "name", New: name}, {Field: "kind", New: "reference"}})
	if err := s.store.CreateItemClassAttachmentWithLog(ctx, item, log); err != nil {
		return nil, err
	}
	view := attachmentView(*item)
	return &view, nil
}

// GetItemClassAttachmentContent 读取内建附件内容。
func (s *Service) GetItemClassAttachmentContent(ctx context.Context, user *model.User, workspaceID, classID, attachmentID int64) (*AttachmentContent, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	if _, err := s.classForAttachment(ctx, workspaceID, classID, false); err != nil {
		return nil, err
	}
	item, err := s.store.ItemClassAttachmentByID(ctx, workspaceID, classID, attachmentID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.ItemAttachmentNotFound
		}
		return nil, err
	}
	if item.Kind != "builtin" {
		return nil, apperr.ItemAttachmentInvalid
	}
	reader, err := s.storage.Get(ctx, item.ObjectKey)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, apperr.ItemAttachmentNotFound
		}
		return nil, err
	}
	return &AttachmentContent{
		Reader:      reader,
		Mime:        item.Mime,
		Size:        item.SizeBytes,
		Name:        item.Name,
		Previewable: attachmentPreviewable(item.Mime, item.Name),
		ETag:        fmt.Sprintf("\"%d-%d\"", item.ID, item.SizeBytes),
	}, nil
}

// DeleteItemClassAttachment 删除附件。
func (s *Service) DeleteItemClassAttachment(ctx context.Context, user *model.User, workspaceID, classID, attachmentID int64) error {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return err
	}
	if _, err := s.classForAttachment(ctx, workspaceID, classID, true); err != nil {
		return err
	}
	item, err := s.store.ItemClassAttachmentByID(ctx, workspaceID, classID, attachmentID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return apperr.ItemAttachmentNotFound
		}
		return err
	}
	log := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionAttachmentDelete, "",
		[]FieldChange{{Field: "name", Old: item.Name}, {Field: "kind", Old: item.Kind}})
	if err := s.store.DeleteItemClassAttachmentWithLog(ctx, workspaceID, classID, attachmentID, log); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return apperr.ItemAttachmentNotFound
		}
		return err
	}
	if item.Kind == "builtin" {
		if err := s.storage.Delete(ctx, item.ObjectKey); err != nil {
			slog.Warn("删除物品附件对象失败", "attachment_id", attachmentID, "error", err)
		}
	}
	return nil
}

// UploadItemClassPreview 上传/替换物品类预览图。
func (s *Service) UploadItemClassPreview(ctx context.Context, user *model.User, workspaceID, classID int64, data []byte) error {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return err
	}
	class, err := s.classForAttachment(ctx, workspaceID, classID, true)
	if err != nil {
		return err
	}
	if len(data) == 0 {
		return apperr.ItemPreviewInvalid
	}
	if len(data) > maxItemPreviewBytes {
		return apperr.ItemPreviewTooLarge
	}
	mimeType, ext, ok := imageicon.Detect(data)
	if !ok {
		return apperr.ItemPreviewInvalid
	}
	cfg, err := imageicon.DecodeConfig(data)
	if err != nil {
		return apperr.ItemPreviewInvalid
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxItemPreviewDimension || cfg.Height > maxItemPreviewDimension {
		return apperr.ItemPreviewInvalid
	}
	key, err := imageicon.RandomKey("item-previews", workspaceID, ext)
	if err != nil {
		return err
	}
	if err := s.storage.Put(ctx, key, bytes.NewReader(data), int64(len(data)), mimeType); err != nil {
		return err
	}
	oldKey := class.PreviewKey
	class.PreviewKey = key
	class.PreviewMime = mimeType
	class.PreviewSize = int64(len(data))
	log := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionPreviewUpdate, "", []FieldChange{
		{Field: "preview", Changed: true},
	})
	if err := s.store.SaveItemClassWithLog(ctx, class, log); err != nil {
		_ = s.storage.Delete(context.WithoutCancel(ctx), key)
		return err
	}
	if oldKey != "" && oldKey != key {
		if err := s.storage.Delete(ctx, oldKey); err != nil {
			slog.Warn("删除旧物品预览图失败", "key", oldKey, "error", err)
		}
	}
	return nil
}

// GetItemClassPreview 读取物品类预览图。
func (s *Service) GetItemClassPreview(ctx context.Context, user *model.User, workspaceID, classID int64) (*ItemPreviewContent, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	class, err := s.classForAttachment(ctx, workspaceID, classID, false)
	if err != nil {
		return nil, err
	}
	if class.PreviewKey == "" {
		return nil, apperr.ItemPreviewNotFound
	}
	reader, err := s.storage.Get(ctx, class.PreviewKey)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, apperr.ItemPreviewNotFound
		}
		return nil, err
	}
	return &ItemPreviewContent{
		Reader: reader,
		Mime:   class.PreviewMime,
		Size:   class.PreviewSize,
		ETag:   fmt.Sprintf("\"%d-%d\"", class.ID, class.PreviewSize),
	}, nil
}

// DeleteItemClassPreview 删除物品类预览图。
func (s *Service) DeleteItemClassPreview(ctx context.Context, user *model.User, workspaceID, classID int64) error {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return err
	}
	class, err := s.classForAttachment(ctx, workspaceID, classID, true)
	if err != nil {
		return err
	}
	if class.PreviewKey == "" {
		return nil
	}
	oldKey := class.PreviewKey
	class.PreviewKey = ""
	class.PreviewMime = ""
	class.PreviewSize = 0
	log := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionPreviewDelete, "", []FieldChange{
		{Field: "preview", Changed: true},
	})
	if err := s.store.SaveItemClassWithLog(ctx, class, log); err != nil {
		return err
	}
	if err := s.storage.Delete(ctx, oldKey); err != nil {
		slog.Warn("删除物品预览图失败", "key", oldKey, "error", err)
	}
	return nil
}
