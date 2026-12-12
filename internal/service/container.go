package service

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/containericon"
	"gitee.com/eastsirius/alchemist-arsenal/internal/imageicon"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

const maxContainerNameLength = 64

// ContainerIconRef 与标签图标引用同构。
type ContainerIconRef = LabelIconRef

// ContainerTypeSummary 是容器节点中展示的类型摘要。
type ContainerTypeSummary struct {
	ID   int64            `json:"id"`
	Name string           `json:"name"`
	Icon ContainerIconRef `json:"icon"`
}

// ContainerTypeView 是货柜类型列表/详情返回结构。
type ContainerTypeView struct {
	ID             int64            `json:"id"`
	WorkspaceID    int64            `json:"workspace_id"`
	Name           string           `json:"name"`
	Description    string           `json:"description"`
	Icon           ContainerIconRef `json:"icon"`
	SortOrder      int              `json:"sort_order"`
	ContainerCount int64            `json:"container_count"`
	CreatedAt      time.Time        `json:"created_at"`
	UpdatedAt      time.Time        `json:"updated_at"`
}

// ContainerView 是容器树节点。
type ContainerView struct {
	ID              int64                `json:"id"`
	WorkspaceID     int64                `json:"workspace_id"`
	ContainerTypeID int64                `json:"container_type_id"`
	ParentID        int64                `json:"parent_id"`
	Name            string               `json:"name"`
	Description     string               `json:"description"`
	Type            ContainerTypeSummary `json:"type"`
	SortOrder       int                  `json:"sort_order"`
	Children        []ContainerView      `json:"children"`
	CreatedAt       time.Time            `json:"created_at"`
	UpdatedAt       time.Time            `json:"updated_at"`
}

// ContainerTypeInput 是新建货柜类型的请求体。
type ContainerTypeInput struct {
	Name        string            `json:"name"`
	Description string            `json:"description"`
	Icon        *ContainerIconRef `json:"icon"`
}

// ContainerTypePatch 描述可修改的货柜类型属性。
type ContainerTypePatch struct {
	Name        *string           `json:"name"`
	Description *string           `json:"description"`
	Icon        *ContainerIconRef `json:"icon"`
}

// ContainerInput 是新建容器的请求体。
type ContainerInput struct {
	Name            string `json:"name"`
	Description     string `json:"description"`
	ContainerTypeID int64  `json:"container_type_id"`
	ParentID        int64  `json:"parent_id"`
}

// ContainerPatch 描述可修改的容器属性。
type ContainerPatch struct {
	Name            *string `json:"name"`
	Description     *string `json:"description"`
	ContainerTypeID *int64  `json:"container_type_id"`
}

// ContainerMoveInput 描述移动目标。
type ContainerMoveInput struct {
	ParentID int64 `json:"parent_id"`
}

// ContainerIconView 是上传图标列表返回结构。
type ContainerIconView struct {
	ID           int64     `json:"id"`
	Mime         string    `json:"mime"`
	SizeBytes    int64     `json:"size_bytes"`
	OriginalName string    `json:"original_name"`
	CreatedAt    time.Time `json:"created_at"`
}

// ContainerIconContent 是图标文件的读取结果。
type ContainerIconContent struct {
	Reader io.ReadCloser
	Mime   string
	Size   int64
	ETag   string
}

func validateContainerNameValue(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.NameRequired
	}
	if utf8.RuneCountInString(name) > maxContainerNameLength {
		return "", apperr.ContainerNameTooLong
	}
	return name, nil
}

func (s *Service) containerType(ctx context.Context, workspaceID, typeID int64) (*model.ContainerType, error) {
	t, err := s.store.ContainerTypeByID(ctx, workspaceID, typeID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, apperr.ContainerTypeNotFound
	}
	if err != nil {
		return nil, err
	}
	return t, nil
}

func containerTypeIcon(t model.ContainerType) ContainerIconRef {
	if t.IconKind == "upload" && t.IconID != nil {
		id := *t.IconID
		return ContainerIconRef{Kind: "upload", ID: &id}
	}
	key := t.IconBuiltin
	if key == "" {
		key = containericon.DefaultKey
	}
	return ContainerIconRef{Kind: "builtin", Key: key}
}

func containerTypeSummary(t model.ContainerType) ContainerTypeSummary {
	return ContainerTypeSummary{ID: t.ID, Name: t.Name, Icon: containerTypeIcon(t)}
}

func containerToView(item model.Container, t model.ContainerType) ContainerView {
	return ContainerView{
		ID:              item.ID,
		WorkspaceID:     item.WorkspaceID,
		ContainerTypeID: item.ContainerTypeID,
		ParentID:        item.ParentID,
		Name:            item.Name,
		Description:     item.Description,
		Type:            containerTypeSummary(t),
		SortOrder:       item.SortOrder,
		Children:        []ContainerView{},
		CreatedAt:       item.CreatedAt,
		UpdatedAt:       item.UpdatedAt,
	}
}

// ---------- 货柜类型 ----------

// ListContainerTypes 返回工作空间下的货柜类型。
func (s *Service) ListContainerTypes(ctx context.Context, user *model.User, workspaceID int64) ([]ContainerTypeView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	types, err := s.store.ContainerTypesByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	counts, err := s.store.ContainerTypeCountsByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	views := make([]ContainerTypeView, 0, len(types))
	for _, t := range types {
		views = append(views, ContainerTypeView{
			ID:             t.ID,
			WorkspaceID:    t.WorkspaceID,
			Name:           t.Name,
			Description:    t.Description,
			Icon:           containerTypeIcon(t),
			SortOrder:      t.SortOrder,
			ContainerCount: counts[t.ID],
			CreatedAt:      t.CreatedAt,
			UpdatedAt:      t.UpdatedAt,
		})
	}
	return views, nil
}

// CreateContainerType 新建货柜类型。
func (s *Service) CreateContainerType(ctx context.Context, user *model.User, workspaceID int64, in ContainerTypeInput) (*ContainerTypeView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	name, err := validateContainerNameValue(in.Name)
	if err != nil {
		return nil, err
	}
	if err := validateDescription(in.Description); err != nil {
		return nil, err
	}
	kind, builtin, iconID, err := s.resolveContainerIcon(ctx, workspaceID, in.Icon)
	if err != nil {
		return nil, err
	}
	t := &model.ContainerType{
		WorkspaceID: workspaceID,
		Name:        name,
		Description: in.Description,
		IconKind:    kind,
		IconBuiltin: builtin,
		IconID:      iconID,
	}
	if err := s.store.CreateContainerType(ctx, t); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.ContainerTypeNameExists
		}
		return nil, err
	}
	return &ContainerTypeView{
		ID:          t.ID,
		WorkspaceID: t.WorkspaceID,
		Name:        t.Name,
		Description: t.Description,
		Icon:        containerTypeIcon(*t),
		SortOrder:   t.SortOrder,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}, nil
}

// UpdateContainerType 修改货柜类型。
func (s *Service) UpdateContainerType(ctx context.Context, user *model.User, workspaceID, typeID int64, patch ContainerTypePatch) (*ContainerTypeView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	t, err := s.containerType(ctx, workspaceID, typeID)
	if err != nil {
		return nil, err
	}
	oldIconID := t.IconID
	if patch.Name != nil {
		name, err := validateContainerNameValue(*patch.Name)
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
	if patch.Icon != nil {
		kind, builtin, iconID, err := s.resolveContainerIcon(ctx, workspaceID, patch.Icon)
		if err != nil {
			return nil, err
		}
		t.IconKind = kind
		t.IconBuiltin = builtin
		t.IconID = iconID
	}
	if err := s.store.SaveContainerType(ctx, t); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.ContainerTypeNameExists
		}
		return nil, err
	}
	if oldIconID != nil && (t.IconID == nil || *t.IconID != *oldIconID) {
		s.cleanupContainerIcons(ctx, workspaceID, []int64{*oldIconID})
	}
	counts, err := s.store.ContainerTypeCountsByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	return &ContainerTypeView{
		ID:             t.ID,
		WorkspaceID:    t.WorkspaceID,
		Name:           t.Name,
		Description:    t.Description,
		Icon:           containerTypeIcon(*t),
		SortOrder:      t.SortOrder,
		ContainerCount: counts[t.ID],
		CreatedAt:      t.CreatedAt,
		UpdatedAt:      t.UpdatedAt,
	}, nil
}

// DeleteContainerType 删除空货柜类型；仍有容器时拒绝。
func (s *Service) DeleteContainerType(ctx context.Context, user *model.User, workspaceID, typeID int64) error {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return err
	}
	t, err := s.containerType(ctx, workspaceID, typeID)
	if err != nil {
		return err
	}
	n, err := s.store.CountContainersByType(ctx, workspaceID, typeID)
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.ContainerTypeInUse
	}
	if err := s.store.DeleteContainerType(ctx, workspaceID, typeID); err != nil {
		return err
	}
	if t.IconID != nil {
		s.cleanupContainerIcons(ctx, workspaceID, []int64{*t.IconID})
	}
	return nil
}

// ---------- 容器 ----------

// ContainerTree 返回工作空间下的完整容器树。
func (s *Service) ContainerTree(ctx context.Context, user *model.User, workspaceID int64) ([]ContainerView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	items, err := s.store.ContainersByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	types, err := s.store.ContainerTypesByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	typeMap := make(map[int64]model.ContainerType, len(types))
	for _, t := range types {
		typeMap[t.ID] = t
	}
	return buildContainerTree(items, typeMap), nil
}

// CreateContainer 新建容器。
func (s *Service) CreateContainer(ctx context.Context, user *model.User, workspaceID int64, in ContainerInput) (*ContainerView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	name, err := validateContainerNameValue(in.Name)
	if err != nil {
		return nil, err
	}
	if err := validateDescription(in.Description); err != nil {
		return nil, err
	}
	t, err := s.containerType(ctx, workspaceID, in.ContainerTypeID)
	if err != nil {
		return nil, err
	}
	if in.ParentID != 0 {
		if _, err := s.store.ContainerByID(ctx, workspaceID, in.ParentID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, apperr.ContainerParentInvalid
			}
			return nil, err
		}
	}
	exists, err := s.store.ContainerSiblingExists(ctx, workspaceID, in.ParentID, name, 0)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.ContainerNameExists
	}
	all, err := s.store.ContainersByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	item := &model.Container{
		WorkspaceID:     workspaceID,
		ContainerTypeID: in.ContainerTypeID,
		ParentID:        in.ParentID,
		Name:            name,
		Description:     in.Description,
		SortOrder:       nextContainerSortOrder(all, in.ParentID, 0),
	}
	if err := s.store.CreateContainer(ctx, item); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.ContainerNameExists
		}
		return nil, err
	}
	view := containerToView(*item, *t)
	return &view, nil
}

// UpdateContainer 修改容器的名称、描述或类型。
func (s *Service) UpdateContainer(ctx context.Context, user *model.User, workspaceID, containerID int64, patch ContainerPatch) (*ContainerView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	item, err := s.store.ContainerByID(ctx, workspaceID, containerID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.ContainerNotFound
		}
		return nil, err
	}
	if patch.Name != nil {
		name, err := validateContainerNameValue(*patch.Name)
		if err != nil {
			return nil, err
		}
		item.Name = name
	}
	if patch.Description != nil {
		if err := validateDescription(*patch.Description); err != nil {
			return nil, err
		}
		item.Description = *patch.Description
	}
	if patch.ContainerTypeID != nil {
		item.ContainerTypeID = *patch.ContainerTypeID
	}
	t, err := s.containerType(ctx, workspaceID, item.ContainerTypeID)
	if err != nil {
		return nil, err
	}
	exists, err := s.store.ContainerSiblingExists(ctx, workspaceID, item.ParentID, item.Name, item.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.ContainerNameExists
	}
	if err := s.store.SaveContainer(ctx, item); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.ContainerNameExists
		}
		return nil, err
	}
	view := containerToView(*item, *t)
	return &view, nil
}

// MoveContainer 将容器及其子树移动到新的父容器下。
func (s *Service) MoveContainer(ctx context.Context, user *model.User, workspaceID, containerID int64, in ContainerMoveInput) (*ContainerView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	item, err := s.store.ContainerByID(ctx, workspaceID, containerID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.ContainerNotFound
		}
		return nil, err
	}
	if in.ParentID != 0 {
		if _, err := s.store.ContainerByID(ctx, workspaceID, in.ParentID); err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return nil, apperr.ContainerParentInvalid
			}
			return nil, err
		}
	}
	all, err := s.store.ContainersByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	if wouldCreateContainerCycle(all, item.ID, in.ParentID) {
		return nil, apperr.ContainerCycle
	}
	exists, err := s.store.ContainerSiblingExists(ctx, workspaceID, in.ParentID, item.Name, item.ID)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apperr.ContainerNameExists
	}
	item.ParentID = in.ParentID
	item.SortOrder = nextContainerSortOrder(all, in.ParentID, item.ID)
	if err := s.store.SaveContainer(ctx, item); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.ContainerNameExists
		}
		return nil, err
	}
	t, err := s.containerType(ctx, workspaceID, item.ContainerTypeID)
	if err != nil {
		return nil, err
	}
	view := containerToView(*item, *t)
	return &view, nil
}

// DeleteContainer 级联删除容器及其子树。
func (s *Service) DeleteContainer(ctx context.Context, user *model.User, workspaceID, containerID int64) error {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return err
	}
	if _, err := s.store.ContainerByID(ctx, workspaceID, containerID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return apperr.ContainerNotFound
		}
		return err
	}
	all, err := s.store.ContainersByWorkspace(ctx, workspaceID)
	if err != nil {
		return err
	}
	ids := collectContainerSubtree(all, containerID)
	itemCount, err := s.store.CountItemsByContainers(ctx, workspaceID, ids)
	if err != nil {
		return err
	}
	if itemCount > 0 {
		return apperr.ContainerInUse
	}
	return s.store.DeleteContainers(ctx, workspaceID, ids)
}

// ---------- 图标 ----------

// ListContainerIcons 返回工作空间下已上传的货柜类型图标。
func (s *Service) ListContainerIcons(ctx context.Context, user *model.User, workspaceID int64) ([]ContainerIconView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	icons, err := s.store.ContainerIconsByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	views := make([]ContainerIconView, 0, len(icons))
	for _, icon := range icons {
		views = append(views, ContainerIconView{
			ID:           icon.ID,
			Mime:         icon.Mime,
			SizeBytes:    icon.SizeBytes,
			OriginalName: icon.OriginalName,
			CreatedAt:    icon.CreatedAt,
		})
	}
	return views, nil
}

// UploadContainerIcon 校验并保存上传的货柜类型图标。
func (s *Service) UploadContainerIcon(ctx context.Context, user *model.User, workspaceID int64, data []byte, filename string) (*ContainerIconView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, apperr.ContainerIconInvalid
	}
	if len(data) > imageicon.MaxBytes {
		return nil, apperr.ContainerIconTooLarge
	}
	mimeType, ext, ok := imageicon.Detect(data)
	if !ok {
		return nil, apperr.ContainerIconTypeUnsupported
	}
	cfg, err := imageicon.DecodeConfig(data)
	if err != nil {
		return nil, apperr.ContainerIconInvalid
	}
	if cfg.Width <= 0 || cfg.Height <= 0 ||
		cfg.Width > imageicon.MaxDimension || cfg.Height > imageicon.MaxDimension {
		return nil, apperr.ContainerIconInvalid
	}
	key, err := imageicon.RandomKey("container-icons", workspaceID, ext)
	if err != nil {
		return nil, err
	}
	if err := s.storage.Put(ctx, key, bytes.NewReader(data), int64(len(data)), mimeType); err != nil {
		return nil, err
	}
	icon := &model.ContainerIcon{
		WorkspaceID:  workspaceID,
		ObjectKey:    key,
		Mime:         mimeType,
		SizeBytes:    int64(len(data)),
		OriginalName: imageicon.SanitizeFilename(filename),
		CreatedBy:    user.ID,
	}
	if err := s.store.CreateContainerIcon(ctx, icon); err != nil {
		_ = s.storage.Delete(context.WithoutCancel(ctx), key)
		return nil, err
	}
	return &ContainerIconView{
		ID:           icon.ID,
		Mime:         icon.Mime,
		SizeBytes:    icon.SizeBytes,
		OriginalName: icon.OriginalName,
		CreatedAt:    icon.CreatedAt,
	}, nil
}

// GetContainerIcon 读取货柜类型图标文件。
func (s *Service) GetContainerIcon(ctx context.Context, user *model.User, workspaceID, iconID int64) (*ContainerIconContent, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	icon, err := s.store.ContainerIconByID(ctx, workspaceID, iconID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.ContainerIconNotFound
		}
		return nil, err
	}
	reader, err := s.storage.Get(ctx, icon.ObjectKey)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, apperr.ContainerIconNotFound
		}
		return nil, err
	}
	return &ContainerIconContent{
		Reader: reader,
		Mime:   icon.Mime,
		Size:   icon.SizeBytes,
		ETag:   fmt.Sprintf("\"%d-%d\"", icon.ID, icon.SizeBytes),
	}, nil
}

// DeleteContainerIcon 删除未被引用的货柜类型图标。
func (s *Service) DeleteContainerIcon(ctx context.Context, user *model.User, workspaceID, iconID int64) error {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return err
	}
	icon, err := s.store.ContainerIconByID(ctx, workspaceID, iconID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return apperr.ContainerIconNotFound
		}
		return err
	}
	n, err := s.store.CountContainerTypesByIcon(ctx, workspaceID, iconID)
	if err != nil {
		return err
	}
	if n > 0 {
		return apperr.ContainerIconInUse
	}
	if err := s.store.DeleteContainerIcon(ctx, workspaceID, iconID); err != nil {
		return err
	}
	if err := s.storage.Delete(ctx, icon.ObjectKey); err != nil {
		slog.Warn("删除货柜图标对象失败", "icon_id", iconID, "error", err)
	}
	return nil
}

// BuiltinContainerIcons 返回货柜类型的内置图标目录。
func (s *Service) BuiltinContainerIcons() []containericon.Def {
	return containericon.All()
}

// ---------- 内部辅助 ----------

func (s *Service) resolveContainerIcon(ctx context.Context, workspaceID int64, ref *ContainerIconRef) (string, string, *int64, error) {
	if ref == nil {
		return "builtin", containericon.DefaultKey, nil, nil
	}
	switch ref.Kind {
	case "builtin":
		key := strings.TrimSpace(ref.Key)
		if key == "" {
			key = containericon.DefaultKey
		}
		if !containericon.Valid(key) {
			return "", "", nil, apperr.ContainerIconInvalid
		}
		return "builtin", key, nil, nil
	case "upload":
		if ref.ID == nil || *ref.ID <= 0 {
			return "", "", nil, apperr.ContainerIconInvalid
		}
		icon, err := s.store.ContainerIconByID(ctx, workspaceID, *ref.ID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return "", "", nil, apperr.ContainerIconNotFound
			}
			return "", "", nil, err
		}
		id := icon.ID
		return "upload", "", &id, nil
	default:
		return "", "", nil, apperr.ContainerIconInvalid
	}
}

func (s *Service) cleanupContainerIcons(ctx context.Context, workspaceID int64, iconIDs []int64) {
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
		icon, err := s.store.DeleteContainerIconIfUnreferenced(ctx, workspaceID, id)
		if err != nil {
			slog.Warn("清理货柜图标失败", "icon_id", id, "error", err)
			continue
		}
		if icon == nil {
			continue
		}
		if err := s.storage.Delete(ctx, icon.ObjectKey); err != nil {
			slog.Warn("删除货柜图标对象失败", "icon_id", id, "error", err)
		}
	}
}

func buildContainerTree(items []model.Container, types map[int64]model.ContainerType) []ContainerView {
	ids := make(map[int64]struct{}, len(items))
	for _, item := range items {
		ids[item.ID] = struct{}{}
	}
	byParent := make(map[int64][]model.Container, len(items))
	for _, item := range items {
		parent := item.ParentID
		if parent != 0 {
			if _, ok := ids[parent]; !ok {
				parent = 0
			}
		}
		byParent[parent] = append(byParent[parent], item)
	}
	seen := make(map[int64]struct{}, len(items))
	var build func(parentID int64) []ContainerView
	build = func(parentID int64) []ContainerView {
		list := byParent[parentID]
		out := make([]ContainerView, 0, len(list))
		for _, item := range list {
			if _, ok := seen[item.ID]; ok {
				continue
			}
			seen[item.ID] = struct{}{}
			view := containerToView(item, types[item.ContainerTypeID])
			view.Children = build(item.ID)
			out = append(out, view)
		}
		return out
	}
	return build(0)
}

func collectContainerSubtree(items []model.Container, rootID int64) []int64 {
	children := make(map[int64][]int64, len(items))
	for _, item := range items {
		children[item.ParentID] = append(children[item.ParentID], item.ID)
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

func wouldCreateContainerCycle(items []model.Container, containerID, newParentID int64) bool {
	if newParentID == 0 {
		return false
	}
	parents := make(map[int64]int64, len(items))
	for _, item := range items {
		parents[item.ID] = item.ParentID
	}
	current := newParentID
	for current != 0 {
		if current == containerID {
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

func nextContainerSortOrder(items []model.Container, parentID, excludeID int64) int {
	next := 0
	for _, item := range items {
		if item.ParentID != parentID || item.ID == excludeID {
			continue
		}
		if item.SortOrder >= next {
			next = item.SortOrder + 1
		}
	}
	return next
}
