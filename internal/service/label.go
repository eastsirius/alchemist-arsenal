package service

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	_ "golang.org/x/image/webp"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/labelicon"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/permission"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

const (
	maxLabelNameLength       = 64
	maxLabelIconBytes        = 512 * 1024
	maxLabelIconDimension    = 1024
	maxLabelIconOriginalName = 255
)

// LabelTypeView 是标签类型列表/详情返回结构。
type LabelTypeView struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	SortOrder   int       `json:"sort_order"`
	LabelCount  int64     `json:"label_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LabelIconRef 是标签图标的引用。
type LabelIconRef struct {
	Kind string `json:"kind"`
	Key  string `json:"key,omitempty"`
	ID   *int64 `json:"id,omitempty"`
}

// LabelView 是标签树节点。
type LabelView struct {
	ID          int64        `json:"id"`
	WorkspaceID int64        `json:"workspace_id"`
	LabelTypeID int64        `json:"label_type_id"`
	ParentID    int64        `json:"parent_id"`
	Name        string       `json:"name"`
	Description string       `json:"description"`
	Icon        LabelIconRef `json:"icon"`
	SortOrder   int          `json:"sort_order"`
	Children    []LabelView  `json:"children"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}

// LabelTypeInput 是新建标签类型的请求体。
type LabelTypeInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// LabelTypePatch 描述可修改的标签类型属性。
type LabelTypePatch struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// LabelInput 是新建标签的请求体。
type LabelInput struct {
	Name        string        `json:"name"`
	Description string        `json:"description"`
	ParentID    int64         `json:"parent_id"`
	Icon        *LabelIconRef `json:"icon"`
}

// LabelPatch 描述可修改的标签属性。
type LabelPatch struct {
	Name        *string       `json:"name"`
	Description *string       `json:"description"`
	ParentID    *int64        `json:"parent_id"`
	Icon        *LabelIconRef `json:"icon"`
}

// LabelIconView 是上传图标列表返回结构。
type LabelIconView struct {
	ID           int64     `json:"id"`
	Mime         string    `json:"mime"`
	SizeBytes    int64     `json:"size_bytes"`
	OriginalName string    `json:"original_name"`
	CreatedAt    time.Time `json:"created_at"`
}

// LabelIconContent 是图标文件的读取结果。
type LabelIconContent struct {
	Reader io.ReadCloser
	Mime   string
	Size   int64
	ETag   string
}

func validateLabelNameValue(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.NameRequired
	}
	if utf8.RuneCountInString(name) > maxLabelNameLength {
		return "", apperr.LabelNameTooLong
	}
	return name, nil
}

func (s *Service) requireLabelWorkspace(ctx context.Context, user *model.User, workspaceID int64, manage bool) (*model.Workspace, error) {
	ws, err := s.store.WorkspaceByID(ctx, workspaceID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, apperr.NotFound
	}
	if err != nil {
		return nil, err
	}
	role, err := s.effectiveRole(ctx, user, ws)
	if err != nil {
		return nil, err
	}
	if !permission.CanView(role) {
		return nil, apperr.NotFound
	}
	if manage && !permission.CanManageData(role) {
		return nil, apperr.Forbidden
	}
	return ws, nil
}

func (s *Service) labelType(ctx context.Context, workspaceID, typeID int64) (*model.LabelType, error) {
	t, err := s.store.LabelTypeByID(ctx, workspaceID, typeID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, apperr.LabelTypeNotFound
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

// ---------- 标签类型 ----------

// ListLabelTypes 返回工作空间下的标签类型。
func (s *Service) ListLabelTypes(ctx context.Context, user *model.User, workspaceID int64) ([]LabelTypeView, error) {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	types, err := s.store.LabelTypesByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	counts, err := s.store.LabelTypeCountsByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	views := make([]LabelTypeView, 0, len(types))
	for _, t := range types {
		views = append(views, LabelTypeView{
			ID:          t.ID,
			WorkspaceID: t.WorkspaceID,
			Name:        t.Name,
			Description: t.Description,
			SortOrder:   t.SortOrder,
			LabelCount:  counts[t.ID],
			CreatedAt:   t.CreatedAt,
			UpdatedAt:   t.UpdatedAt,
		})
	}
	return views, nil
}

// CreateLabelType 新建标签类型。
func (s *Service) CreateLabelType(ctx context.Context, user *model.User, workspaceID int64, in LabelTypeInput) (*LabelTypeView, error) {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	name, err := validateLabelNameValue(in.Name)
	if err != nil {
		return nil, err
	}
	if err := validateDescription(in.Description); err != nil {
		return nil, err
	}
	t := &model.LabelType{
		WorkspaceID: workspaceID,
		Name:        name,
		Description: in.Description,
	}
	if err := s.store.CreateLabelType(ctx, t); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.LabelTypeNameExists
		}
		return nil, err
	}
	return &LabelTypeView{
		ID:          t.ID,
		WorkspaceID: t.WorkspaceID,
		Name:        t.Name,
		Description: t.Description,
		SortOrder:   t.SortOrder,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}, nil
}

// UpdateLabelType 修改标签类型。
func (s *Service) UpdateLabelType(ctx context.Context, user *model.User, workspaceID, typeID int64, patch LabelTypePatch) (*LabelTypeView, error) {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	t, err := s.labelType(ctx, workspaceID, typeID)
	if err != nil {
		return nil, err
	}
	if patch.Name != nil {
		name, err := validateLabelNameValue(*patch.Name)
		if err != nil {
			return nil, err
		}
		t.Name = name
	}
	if patch.Description != nil {
		if err := validateDescription(*patch.Description); err != nil {
			return nil, err
		}
		t.Description = *patch.Description
	}
	if err := s.store.SaveLabelType(ctx, t); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.LabelTypeNameExists
		}
		return nil, err
	}
	counts, err := s.store.LabelTypeCountsByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	return &LabelTypeView{
		ID:          t.ID,
		WorkspaceID: t.WorkspaceID,
		Name:        t.Name,
		Description: t.Description,
		SortOrder:   t.SortOrder,
		LabelCount:  counts[t.ID],
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}, nil
}

// DeleteLabelType 级联删除标签类型及其全部标签。
func (s *Service) DeleteLabelType(ctx context.Context, user *model.User, workspaceID, typeID int64) error {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, true); err != nil {
		return err
	}
	if _, err := s.labelType(ctx, workspaceID, typeID); err != nil {
		return err
	}
	labels, err := s.store.LabelsByType(ctx, workspaceID, typeID)
	if err != nil {
		return err
	}
	ids := make([]int64, 0, len(labels))
	for _, l := range labels {
		ids = append(ids, l.ID)
	}
	if err := s.store.DeleteLabelsAndType(ctx, workspaceID, typeID, ids); err != nil {
		return err
	}
	s.cleanupIcons(ctx, workspaceID, collectIconIDs(labels))
	return nil
}

// ---------- 标签 ----------

// LabelTree 返回指定类型下的完整标签树。
func (s *Service) LabelTree(ctx context.Context, user *model.User, workspaceID, typeID int64) ([]LabelView, error) {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	if _, err := s.labelType(ctx, workspaceID, typeID); err != nil {
		return nil, err
	}
	labels, err := s.store.LabelsByType(ctx, workspaceID, typeID)
	if err != nil {
		return nil, err
	}
	return buildLabelTree(labels), nil
}

// CreateLabel 新建标签。
func (s *Service) CreateLabel(ctx context.Context, user *model.User, workspaceID, typeID int64, in LabelInput) (*LabelView, error) {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	if _, err := s.labelType(ctx, workspaceID, typeID); err != nil {
		return nil, err
	}
	name, err := validateLabelNameValue(in.Name)
	if err != nil {
		return nil, err
	}
	if err := validateDescription(in.Description); err != nil {
		return nil, err
	}
	if in.ParentID != 0 {
		if _, err := s.store.LabelByID(ctx, workspaceID, typeID, in.ParentID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, apperr.LabelParentInvalid
			}
			return nil, err
		}
	}
	exists, err := s.store.LabelSiblingExists(ctx, workspaceID, typeID, in.ParentID, name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.LabelNameExists
	}
	kind, builtin, iconID, err := s.resolveIcon(ctx, workspaceID, in.Icon)
	if err != nil {
		return nil, err
	}
	l := &model.Label{
		WorkspaceID: workspaceID,
		LabelTypeID: typeID,
		ParentID:    in.ParentID,
		Name:        name,
		Description: in.Description,
		IconKind:    kind,
		IconBuiltin: builtin,
		IconID:      iconID,
	}
	if err := s.store.CreateLabel(ctx, l); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.LabelNameExists
		}
		return nil, err
	}
	view := labelToView(*l)
	return &view, nil
}

// UpdateLabel 修改标签。
func (s *Service) UpdateLabel(ctx context.Context, user *model.User, workspaceID, typeID, labelID int64, patch LabelPatch) (*LabelView, error) {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	l, err := s.store.LabelByID(ctx, workspaceID, typeID, labelID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.LabelNotFound
		}
		return nil, err
	}
	oldIconID := l.IconID

	if patch.Name != nil {
		name, err := validateLabelNameValue(*patch.Name)
		if err != nil {
			return nil, err
		}
		l.Name = name
	}
	if patch.Description != nil {
		if err := validateDescription(*patch.Description); err != nil {
			return nil, err
		}
		l.Description = *patch.Description
	}
	if patch.ParentID != nil && *patch.ParentID != l.ParentID {
		newParent := *patch.ParentID
		if newParent != 0 {
			if _, err := s.store.LabelByID(ctx, workspaceID, typeID, newParent); err != nil {
				if errors.Is(err, store.ErrNotFound) {
					return nil, apperr.LabelParentInvalid
				}
				return nil, err
			}
		}
		labels, err := s.store.LabelsByType(ctx, workspaceID, typeID)
		if err != nil {
			return nil, err
		}
		if wouldCreateCycle(labels, l.ID, newParent) {
			return nil, apperr.LabelCycle
		}
		l.ParentID = newParent
	}
	exists, err := s.store.LabelSiblingExists(ctx, workspaceID, typeID, l.ParentID, l.Name, l.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.LabelNameExists
	}
	if patch.Icon != nil {
		kind, builtin, iconID, err := s.resolveIcon(ctx, workspaceID, patch.Icon)
		if err != nil {
			return nil, err
		}
		l.IconKind = kind
		l.IconBuiltin = builtin
		l.IconID = iconID
	}
	if err := s.store.SaveLabel(ctx, l); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.LabelNameExists
		}
		return nil, err
	}
	if oldIconID != nil && (l.IconID == nil || *l.IconID != *oldIconID) {
		s.cleanupIcons(ctx, workspaceID, []int64{*oldIconID})
	}
	view := labelToView(*l)
	return &view, nil
}

// DeleteLabel 级联删除标签及其子树。
func (s *Service) DeleteLabel(ctx context.Context, user *model.User, workspaceID, typeID, labelID int64) error {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, true); err != nil {
		return err
	}
	if _, err := s.store.LabelByID(ctx, workspaceID, typeID, labelID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return apperr.LabelNotFound
		}
		return err
	}
	labels, err := s.store.LabelsByType(ctx, workspaceID, typeID)
	if err != nil {
		return err
	}
	ids := collectSubtree(labels, labelID)
	affected := make([]model.Label, 0, len(ids))
	idSet := make(map[int64]struct{}, len(ids))
	for _, id := range ids {
		idSet[id] = struct{}{}
	}
	for _, l := range labels {
		if _, ok := idSet[l.ID]; ok {
			affected = append(affected, l)
		}
	}
	if err := s.store.DeleteLabels(ctx, workspaceID, ids); err != nil {
		return err
	}
	s.cleanupIcons(ctx, workspaceID, collectIconIDs(affected))
	return nil
}

// ---------- 图标 ----------

// ListLabelIcons 返回工作空间下已上传的图标。
func (s *Service) ListLabelIcons(ctx context.Context, user *model.User, workspaceID int64) ([]LabelIconView, error) {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	icons, err := s.store.LabelIconsByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	views := make([]LabelIconView, 0, len(icons))
	for _, icon := range icons {
		views = append(views, LabelIconView{
			ID:           icon.ID,
			Mime:         icon.Mime,
			SizeBytes:    icon.SizeBytes,
			OriginalName: icon.OriginalName,
			CreatedAt:    icon.CreatedAt,
		})
	}
	return views, nil
}

// UploadLabelIcon 校验并保存上传的图标。
func (s *Service) UploadLabelIcon(ctx context.Context, user *model.User, workspaceID int64, data []byte, filename string) (*LabelIconView, error) {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, apperr.LabelIconInvalid
	}
	if len(data) > maxLabelIconBytes {
		return nil, apperr.LabelIconTooLarge
	}
	mimeType, ext, ok := detectIconImage(data)
	if !ok {
		return nil, apperr.LabelIconTypeUnsupported
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, apperr.LabelIconInvalid
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > maxLabelIconDimension || cfg.Height > maxLabelIconDimension {
		return nil, apperr.LabelIconInvalid
	}
	key, err := randomIconKey(workspaceID, ext)
	if err != nil {
		return nil, err
	}
	if err := s.storage.Put(ctx, key, bytes.NewReader(data), int64(len(data)), mimeType); err != nil {
		return nil, err
	}
	icon := &model.LabelIcon{
		WorkspaceID:  workspaceID,
		ObjectKey:    key,
		Mime:         mimeType,
		SizeBytes:    int64(len(data)),
		OriginalName: sanitizeFilename(filename),
		CreatedBy:    user.ID,
	}
	if err := s.store.CreateLabelIcon(ctx, icon); err != nil {
		_ = s.storage.Delete(context.WithoutCancel(ctx), key)
		return nil, err
	}
	return &LabelIconView{
		ID:           icon.ID,
		Mime:         icon.Mime,
		SizeBytes:    icon.SizeBytes,
		OriginalName: icon.OriginalName,
		CreatedAt:    icon.CreatedAt,
	}, nil
}

// GetLabelIcon 读取图标文件。
func (s *Service) GetLabelIcon(ctx context.Context, user *model.User, workspaceID, iconID int64) (*LabelIconContent, error) {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	icon, err := s.store.LabelIconByID(ctx, workspaceID, iconID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.LabelIconNotFound
		}
		return nil, err
	}
	reader, err := s.storage.Get(ctx, icon.ObjectKey)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, apperr.LabelIconNotFound
		}
		return nil, err
	}
	return &LabelIconContent{
		Reader: reader,
		Mime:   icon.Mime,
		Size:   icon.SizeBytes,
		ETag:   fmt.Sprintf("\"%d-%d\"", icon.ID, icon.SizeBytes),
	}, nil
}

// DeleteLabelIcon 删除未被引用的图标。
func (s *Service) DeleteLabelIcon(ctx context.Context, user *model.User, workspaceID, iconID int64) error {
	if _, err := s.requireLabelWorkspace(ctx, user, workspaceID, true); err != nil {
		return err
	}
	icon, err := s.store.LabelIconByID(ctx, workspaceID, iconID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return apperr.LabelIconNotFound
		}
		return err
	}
	n, err := s.store.CountLabelsByIcon(ctx, workspaceID, iconID)
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.LabelIconInUse
	}
	if err := s.store.DeleteLabelIcon(ctx, workspaceID, iconID); err != nil {
		return err
	}
	if err := s.storage.Delete(ctx, icon.ObjectKey); err != nil {
		slog.Warn("删除图标对象失败", "icon_id", iconID, "error", err)
	}
	return nil
}

// BuiltinLabelIcons 返回内置图标目录。
func (s *Service) BuiltinLabelIcons() []labelicon.Def {
	return labelicon.All()
}

// ---------- 内部辅助 ----------

func (s *Service) resolveIcon(ctx context.Context, workspaceID int64, ref *LabelIconRef) (string, string, *int64, error) {
	if ref == nil {
		return "builtin", labelicon.DefaultKey, nil, nil
	}
	switch ref.Kind {
	case "builtin":
		key := strings.TrimSpace(ref.Key)
		if key == "" {
			key = labelicon.DefaultKey
		}
		if !labelicon.Valid(key) {
			return "", "", nil, apperr.LabelIconInvalid
		}
		return "builtin", key, nil, nil
	case "upload":
		if ref.ID == nil || *ref.ID <= 0 {
			return "", "", nil, apperr.LabelIconInvalid
		}
		icon, err := s.store.LabelIconByID(ctx, workspaceID, *ref.ID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return "", "", nil, apperr.LabelIconNotFound
			}
			return "", "", nil, err
		}
		id := icon.ID
		return "upload", "", &id, nil
	default:
		return "", "", nil, apperr.LabelIconInvalid
	}
}

func (s *Service) cleanupIcons(ctx context.Context, workspaceID int64, iconIDs []int64) {
	if s.storage == nil {
		return
	}
	seen := make(map[int64]struct{}, len(iconIDs))
	for _, id := range iconIDs {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		icon, err := s.store.DeleteIconIfUnreferenced(ctx, workspaceID, id)
		if err != nil {
			slog.Warn("清理标签图标失败", "icon_id", id, "error", err)
			continue
		}
		if icon == nil {
			continue
		}
		if err := s.storage.Delete(ctx, icon.ObjectKey); err != nil {
			slog.Warn("删除图标对象失败", "icon_id", id, "error", err)
		}
	}
}

func collectIconIDs(labels []model.Label) []int64 {
	ids := make([]int64, 0, len(labels))
	for _, l := range labels {
		if l.IconID != nil {
			ids = append(ids, *l.IconID)
		}
	}
	return ids
}

func collectSubtree(labels []model.Label, rootID int64) []int64 {
	children := make(map[int64][]int64, len(labels))
	for _, l := range labels {
		children[l.ParentID] = append(children[l.ParentID], l.ID)
	}
	seen := make(map[int64]struct{})
	out := make([]int64, 0)
	stack := []int64{rootID}
	for len(stack) > 0 {
		id := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
		stack = append(stack, children[id]...)
	}
	return out
}

func wouldCreateCycle(labels []model.Label, labelID, newParentID int64) bool {
	if newParentID == 0 {
		return false
	}
	parents := make(map[int64]int64, len(labels))
	for _, l := range labels {
		parents[l.ID] = l.ParentID
	}
	current := newParentID
	for current != 0 {
		if current == labelID {
			return true
		}
		next, ok := parents[current]
		if !ok {
			return false
		}
		current = next
	}
	return false
}

func buildLabelTree(labels []model.Label) []LabelView {
	ids := make(map[int64]struct{}, len(labels))
	for _, l := range labels {
		ids[l.ID] = struct{}{}
	}
	byParent := make(map[int64][]model.Label, len(labels))
	for _, l := range labels {
		parent := l.ParentID
		if parent != 0 {
			if _, ok := ids[parent]; !ok {
				parent = 0
			}
		}
		byParent[parent] = append(byParent[parent], l)
	}
	seen := make(map[int64]struct{}, len(labels))
	var build func(parentID int64) []LabelView
	build = func(parentID int64) []LabelView {
		items := byParent[parentID]
		out := make([]LabelView, 0, len(items))
		for _, l := range items {
			if _, ok := seen[l.ID]; ok {
				continue
			}
			seen[l.ID] = struct{}{}
			view := labelToView(l)
			view.Children = build(l.ID)
			out = append(out, view)
		}
		return out
	}
	return build(0)
}

func labelToView(l model.Label) LabelView {
	icon := LabelIconRef{Kind: "builtin", Key: labelicon.DefaultKey}
	if l.IconKind == "upload" && l.IconID != nil {
		id := *l.IconID
		icon = LabelIconRef{Kind: "upload", ID: &id}
	} else if l.IconBuiltin != "" {
		icon = LabelIconRef{Kind: "builtin", Key: l.IconBuiltin}
	}
	return LabelView{
		ID:          l.ID,
		WorkspaceID: l.WorkspaceID,
		LabelTypeID: l.LabelTypeID,
		ParentID:    l.ParentID,
		Name:        l.Name,
		Description: l.Description,
		Icon:        icon,
		SortOrder:   l.SortOrder,
		Children:    []LabelView{},
		CreatedAt:   l.CreatedAt,
		UpdatedAt:   l.UpdatedAt,
	}
}

func detectIconImage(data []byte) (string, string, bool) {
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

func randomIconKey(workspaceID int64, ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return fmt.Sprintf("label-icons/%d/%s%s", workspaceID, hex.EncodeToString(buf), ext), nil
}

func sanitizeFilename(name string) string {
	name = filepath.Base(strings.TrimSpace(name))
	if utf8.RuneCountInString(name) > maxLabelIconOriginalName {
		name = string([]rune(name)[:maxLabelIconOriginalName])
	}
	return name
}
