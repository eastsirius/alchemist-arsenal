package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

const (
	maxItemClassNameLength = 128
	maxItemRemarkLength    = 1024
	maxItemDetailLength    = 100000
	maxItemQuantity        = 100
	maxItemLogRemarkLength = 500
	maxAttachChainDepth    = 1000
)

// PageResult 是分页列表统一返回结构。
type PageResult[T any] struct {
	Items    []T   `json:"items"`
	Total    int64 `json:"total"`
	Page     int   `json:"page"`
	PageSize int   `json:"page_size"`
}

// TagView 是物品类标签展示结构。
type TagView struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	TypeID   int64  `json:"type_id"`
	TypeName string `json:"type_name"`
}

// AttachmentView 是物品类附件展示结构。
type AttachmentView struct {
	ID          int64     `json:"id"`
	Kind        string    `json:"kind"`
	Name        string    `json:"name"`
	Mime        string    `json:"mime"`
	SizeBytes   int64     `json:"size_bytes"`
	RefPath     string    `json:"ref_path"`
	Previewable bool      `json:"previewable"`
	CreatedAt   time.Time `json:"created_at"`
}

// ItemClassView 是物品类列表/详情返回结构。
type ItemClassView struct {
	ID               int64     `json:"id"`
	WorkspaceID      int64     `json:"workspace_id"`
	Name             string    `json:"name"`
	Description      string    `json:"description"`
	DetailMD         string    `json:"detail_md,omitempty"`
	UnitPriceCents   int64     `json:"unit_price_cents"`
	Status           string    `json:"status"`
	ItemCount        int64     `json:"item_count"`
	HasPreview       bool      `json:"has_preview"`
	PreviewUpdatedAt time.Time `json:"preview_updated_at"`
	Tags             []TagView `json:"tags"`
	AttachmentCount  int64     `json:"attachment_count"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// ItemClassDetailView 在物品类信息基础上附带附件。
type ItemClassDetailView struct {
	ItemClassView
	Attachments []AttachmentView `json:"attachments"`
}

// ItemClassRef 是物品中的物品类摘要。
type ItemClassRef struct {
	ID             int64  `json:"id"`
	Name           string `json:"name"`
	Description    string `json:"description"`
	Status         string `json:"status"`
	UnitPriceCents int64  `json:"unit_price_cents"`
	HasPreview     bool   `json:"has_preview"`
}

// ContainerRef 是物品中的容器摘要。
type ContainerRef struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}

// ItemRef 是附属目标摘要。
type ItemRef struct {
	ID     int64  `json:"id"`
	UID    string `json:"uid"`
	Remark string `json:"remark"`
}

// ItemView 是物品展示结构。
type ItemView struct {
	ID             int64         `json:"id"`
	WorkspaceID    int64         `json:"workspace_id"`
	UID            string        `json:"uid"`
	ItemClass      ItemClassRef  `json:"item_class"`
	Remark         string        `json:"remark"`
	Status         string        `json:"status"`
	DisplayStatus  string        `json:"display_status"`
	RootStatus     string        `json:"root_status"`
	Container      *ContainerRef `json:"container"`
	OutboundStatus string        `json:"outbound_status"`
	AttachedTo     *ItemRef      `json:"attached_to"`
	ChildrenCount  int64         `json:"children_count"`
	CreatedAt      time.Time     `json:"created_at"`
	UpdatedAt      time.Time     `json:"updated_at"`
}

// ItemLogActor 是日志操作者。
type ItemLogActor struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

// FieldChange 是日志中的字段变更。
type FieldChange struct {
	Field     string `json:"field"`
	Old       any    `json:"old,omitempty"`
	New       any    `json:"new,omitempty"`
	Changed   bool   `json:"changed,omitempty"`
	Truncated bool   `json:"truncated,omitempty"`
}

// ItemLogView 是操作日志展示结构。
type ItemLogView struct {
	ID        int64         `json:"id"`
	Action    string        `json:"action"`
	Actor     ItemLogActor  `json:"actor"`
	Remark    string        `json:"remark"`
	Changes   []FieldChange `json:"changes"`
	CreatedAt time.Time     `json:"created_at"`
}

// ItemClassListFilter 是物品类列表过滤条件。
type ItemClassListFilter struct {
	Query          string
	ShowDeprecated bool
	Page           int
	PageSize       int
}

// ItemListFilter 是物品列表过滤条件。
type ItemListFilter struct {
	Query          string
	ShowDeprecated bool
	ClassID        int64
	ContainerID    int64
	OutboundStatus string
	Page           int
	PageSize       int
}

// ItemClassInput 是新建物品类请求。
type ItemClassInput struct {
	Name           string  `json:"name"`
	Description    string  `json:"description"`
	DetailMD       string  `json:"detail_md"`
	UnitPriceCents int64   `json:"unit_price_cents"`
	Status         string  `json:"status"`
	TagIDs         []int64 `json:"tag_ids"`
}

// ItemClassPatch 描述可修改的物品类属性。
type ItemClassPatch struct {
	Name           *string  `json:"name"`
	Description    *string  `json:"description"`
	DetailMD       *string  `json:"detail_md"`
	UnitPriceCents *int64   `json:"unit_price_cents"`
	Status         *string  `json:"status"`
	TagIDs         *[]int64 `json:"tag_ids"`
}

// ItemCreateInput 是从已有物品类新增物品。
type ItemCreateInput struct {
	ItemClassID int64  `json:"item_class_id"`
	ContainerID int64  `json:"container_id"`
	Quantity    int    `json:"quantity"`
	Remark      string `json:"remark"`
}

// ItemWithClassInput 是同时新建物品类与物品。
type ItemWithClassInput struct {
	Class       ItemClassInput `json:"class"`
	ContainerID int64          `json:"container_id"`
	Quantity    int            `json:"quantity"`
	Remark      string         `json:"remark"`
}

// ItemWithClassResult 是同时创建的结果。
type ItemWithClassResult struct {
	Class ItemClassView `json:"class"`
	Items []ItemView    `json:"items"`
}

// ItemRemarkPatch 修改物品备注。
type ItemRemarkPatch struct {
	Remark *string `json:"remark"`
}

// StockInInput 是入库/变更容器请求。
type StockInInput struct {
	ContainerID int64 `json:"container_id"`
}

// StockOutInput 是出库请求。
type StockOutInput struct {
	Remark string `json:"remark"`
}

// ItemDeprecateInput 是废弃请求。
type ItemDeprecateInput struct {
	Remark string `json:"remark"`
}

// ItemAttachInput 是附属请求。
type ItemAttachInput struct {
	TargetItemID int64 `json:"target_item_id"`
}

// ItemDetachInput 是取消附属请求。
type ItemDetachInput struct {
	Status         string `json:"status"`
	ContainerID    int64  `json:"container_id"`
	OutboundStatus string `json:"outbound_status"`
}

func normalizePage(page, pageSize int) (int, int) {
	if page < 1 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}

func newItemUID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	buf[6] = (buf[6] & 0x0f) | 0x40
	buf[8] = (buf[8] & 0x3f) | 0x80
	return hex.EncodeToString(buf), nil
}

func validateItemClassName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.NameRequired
	}
	if utf8.RuneCountInString(name) > maxItemClassNameLength {
		return "", apperr.NameTooLong
	}
	return name, nil
}

func validateItemRemark(remark string) error {
	if utf8.RuneCountInString(remark) > maxItemRemarkLength {
		return apperr.ItemRemarkTooLong
	}
	return nil
}

func validateItemDetail(detail string) error {
	if utf8.RuneCountInString(detail) > maxItemDetailLength {
		return apperr.ItemDetailTooLong
	}
	return nil
}

func validateLogRemark(remark string) (string, error) {
	remark = strings.TrimSpace(remark)
	if utf8.RuneCountInString(remark) > maxItemLogRemarkLength {
		return "", apperr.InvalidRequest
	}
	return remark, nil
}

func validItemClassStatus(status string, allowDeprecated bool) bool {
	switch status {
	case model.ItemClassStatusNormal, model.ItemClassStatusOutOfStock:
		return true
	case model.ItemClassStatusDeprecated:
		return allowDeprecated
	default:
		return false
	}
}

func validItemStatus(status string) bool {
	return status == model.ItemStatusNormal || status == model.ItemStatusDeprecated
}

func validOutboundStatus(status string) bool {
	return status == model.OutboundStatusInStock || status == model.OutboundStatusOutStock
}

func truncateText(value string) (string, bool) {
	runes := []rune(value)
	if len(runes) <= 200 {
		return value, false
	}
	return string(runes[:200]), true
}

func textChange(field, oldValue, newValue string) *FieldChange {
	oldText, oldTruncated := truncateText(oldValue)
	newText, newTruncated := truncateText(newValue)
	return &FieldChange{Field: field, Old: oldText, New: newText, Truncated: oldTruncated || newTruncated}
}

func changesJSON(changes []FieldChange) string {
	raw, err := json.Marshal(changes)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func newItemLog(user *model.User, workspaceID int64, entityType, action, remark string, changes []FieldChange) *model.ItemLog {
	return &model.ItemLog{
		WorkspaceID:      workspaceID,
		EntityType:       entityType,
		Action:           action,
		ActorUserID:      user.ID,
		ActorUsername:    user.Username,
		ActorDisplayName: user.DisplayName,
		Remark:           remark,
		ChangesJSON:      changesJSON(changes),
	}
}

func (s *Service) itemClassExists(ctx context.Context, workspaceID, classID int64) (*model.ItemClass, error) {
	class, err := s.store.ItemClassByID(ctx, workspaceID, classID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, apperr.ItemClassNotFound
	}
	if err != nil {
		return nil, err
	}
	return class, nil
}

func (s *Service) validateTagIDs(ctx context.Context, workspaceID int64, ids []int64) ([]int64, error) {
	seen := make(map[int64]struct{}, len(ids))
	unique := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			return nil, apperr.ItemTagInvalid
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	if len(unique) == 0 {
		return unique, nil
	}
	labels, err := s.store.LabelsByIDs(ctx, workspaceID, unique)
	if err != nil {
		return nil, err
	}
	if len(labels) != len(unique) {
		return nil, apperr.ItemTagInvalid
	}
	return unique, nil
}

func (s *Service) tagViews(ctx context.Context, workspaceID int64, classIDs []int64) (map[int64][]TagView, error) {
	rows, err := s.store.ItemClassTagsByClassIDs(ctx, workspaceID, classIDs)
	if err != nil {
		return nil, err
	}
	out := make(map[int64][]TagView)
	for _, row := range rows {
		out[row.ItemClassID] = append(out[row.ItemClassID], TagView{
			ID:       row.LabelID,
			Name:     row.LabelName,
			TypeID:   row.LabelTypeID,
			TypeName: row.LabelTypeName,
		})
	}
	return out, nil
}

func attachmentView(item model.ItemClassAttachment) AttachmentView {
	return AttachmentView{
		ID:          item.ID,
		Kind:        item.Kind,
		Name:        item.Name,
		Mime:        item.Mime,
		SizeBytes:   item.SizeBytes,
		RefPath:     item.RefPath,
		Previewable: item.Kind == "builtin" && attachmentPreviewable(item.Mime, item.Name),
		CreatedAt:   item.CreatedAt,
	}
}

func (s *Service) itemClassView(ctx context.Context, class *model.ItemClass, count, attachmentCount int64, tags []TagView, withDetail bool) ItemClassView {
	view := ItemClassView{
		ID:               class.ID,
		WorkspaceID:      class.WorkspaceID,
		Name:             class.Name,
		Description:      class.Description,
		UnitPriceCents:   class.UnitPriceCents,
		Status:           class.Status,
		ItemCount:        count,
		HasPreview:       class.PreviewKey != "",
		PreviewUpdatedAt: class.UpdatedAt,
		Tags:             tags,
		AttachmentCount:  attachmentCount,
		CreatedAt:        class.CreatedAt,
		UpdatedAt:        class.UpdatedAt,
	}
	if view.Tags == nil {
		view.Tags = []TagView{}
	}
	if withDetail {
		view.DetailMD = class.DetailMD
	}
	return view
}

// ListItemClasses 返回分页物品类列表。
func (s *Service) ListItemClasses(ctx context.Context, user *model.User, workspaceID int64, f ItemClassListFilter) (PageResult[ItemClassView], error) {
	var zero PageResult[ItemClassView]
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return zero, err
	}
	page, size := normalizePage(f.Page, f.PageSize)
	items, total, err := s.store.ItemClasses(ctx, workspaceID, store.ItemClassFilters{
		ShowDeprecated: f.ShowDeprecated,
		Query:          f.Query,
		Page:           page,
		PageSize:       size,
	})
	if err != nil {
		return zero, err
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	counts, err := s.store.ItemClassCounts(ctx, workspaceID, ids)
	if err != nil {
		return zero, err
	}
	attachmentCounts, err := s.store.ItemClassAttachmentCounts(ctx, workspaceID, ids)
	if err != nil {
		return zero, err
	}
	tags, err := s.tagViews(ctx, workspaceID, ids)
	if err != nil {
		return zero, err
	}
	views := make([]ItemClassView, 0, len(items))
	for i := range items {
		views = append(views, s.itemClassView(ctx, &items[i], counts[items[i].ID], attachmentCounts[items[i].ID], tags[items[i].ID], false))
	}
	return PageResult[ItemClassView]{Items: views, Total: total, Page: page, PageSize: size}, nil
}

// ItemClass 返回物品类详情。
func (s *Service) ItemClass(ctx context.Context, user *model.User, workspaceID, classID int64) (*ItemClassDetailView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	class, err := s.itemClassExists(ctx, workspaceID, classID)
	if err != nil {
		return nil, err
	}
	counts, err := s.store.ItemClassCounts(ctx, workspaceID, []int64{classID})
	if err != nil {
		return nil, err
	}
	attachments, err := s.store.ItemClassAttachments(ctx, workspaceID, classID)
	if err != nil {
		return nil, err
	}
	tags, err := s.tagViews(ctx, workspaceID, []int64{classID})
	if err != nil {
		return nil, err
	}
	view := s.itemClassView(ctx, class, counts[classID], int64(len(attachments)), tags[classID], true)
	attachmentViews := make([]AttachmentView, 0, len(attachments))
	for _, item := range attachments {
		attachmentViews = append(attachmentViews, attachmentView(item))
	}
	return &ItemClassDetailView{ItemClassView: view, Attachments: attachmentViews}, nil
}

// CreateItemClass 新建物品类。
func (s *Service) CreateItemClass(ctx context.Context, user *model.User, workspaceID int64, in ItemClassInput) (*ItemClassDetailView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	name, err := validateItemClassName(in.Name)
	if err != nil {
		return nil, err
	}
	if err := validateDescription(in.Description); err != nil {
		return nil, err
	}
	if err := validateItemDetail(in.DetailMD); err != nil {
		return nil, err
	}
	if in.UnitPriceCents < 0 {
		return nil, apperr.InvalidRequest
	}
	if in.Status == "" {
		in.Status = model.ItemClassStatusNormal
	}
	if !validItemClassStatus(in.Status, false) {
		return nil, apperr.ItemStatusInvalid
	}
	tagIDs, err := s.validateTagIDs(ctx, workspaceID, in.TagIDs)
	if err != nil {
		return nil, err
	}
	class := &model.ItemClass{
		WorkspaceID:    workspaceID,
		Name:           name,
		Description:    in.Description,
		DetailMD:       in.DetailMD,
		UnitPriceCents: in.UnitPriceCents,
		Status:         in.Status,
	}
	log := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionCreate, "", []FieldChange{{Field: "name", New: name}})
	if err := s.store.CreateItemClassWithTagsAndLog(ctx, class, tagIDs, log); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.ItemClassNameExists
		}
		return nil, err
	}
	return s.ItemClass(ctx, user, workspaceID, class.ID)
}

// UpdateItemClass 修改物品类。
func (s *Service) UpdateItemClass(ctx context.Context, user *model.User, workspaceID, classID int64, patch ItemClassPatch) (*ItemClassDetailView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	class, err := s.itemClassExists(ctx, workspaceID, classID)
	if err != nil {
		return nil, err
	}
	if class.Status == model.ItemClassStatusDeprecated {
		return nil, apperr.ItemClassDeprecated
	}
	changes := make([]FieldChange, 0)

	if patch.Name != nil {
		name, err := validateItemClassName(*patch.Name)
		if err != nil {
			return nil, err
		}
		if name != class.Name {
			changes = append(changes, *textChange("name", class.Name, name))
			class.Name = name
		}
	}
	if patch.Description != nil {
		if err := validateDescription(*patch.Description); err != nil {
			return nil, err
		}
		if *patch.Description != class.Description {
			changes = append(changes, *textChange("description", class.Description, *patch.Description))
			class.Description = *patch.Description
		}
	}
	if patch.DetailMD != nil {
		if err := validateItemDetail(*patch.DetailMD); err != nil {
			return nil, err
		}
		if *patch.DetailMD != class.DetailMD {
			changes = append(changes, FieldChange{Field: "detail_md", Changed: true})
			class.DetailMD = *patch.DetailMD
		}
	}
	if patch.UnitPriceCents != nil {
		if *patch.UnitPriceCents < 0 {
			return nil, apperr.InvalidRequest
		}
		if *patch.UnitPriceCents != class.UnitPriceCents {
			changes = append(changes, FieldChange{Field: "unit_price_cents", Old: class.UnitPriceCents, New: *patch.UnitPriceCents})
			class.UnitPriceCents = *patch.UnitPriceCents
		}
	}
	if patch.Status != nil {
		if !validItemClassStatus(*patch.Status, false) {
			return nil, apperr.ItemStatusInvalid
		}
		if *patch.Status != class.Status {
			changes = append(changes, FieldChange{Field: "status", Old: class.Status, New: *patch.Status})
			class.Status = *patch.Status
		}
	}

	currentTagIDs, err := s.store.ItemClassTagIDs(ctx, workspaceID, classID)
	if err != nil {
		return nil, err
	}
	tagIDs := currentTagIDs
	if patch.TagIDs != nil {
		tagIDs, err = s.validateTagIDs(ctx, workspaceID, *patch.TagIDs)
		if err != nil {
			return nil, err
		}
	}
	if !sameInt64Set(currentTagIDs, tagIDs) {
		oldNames, err := s.tagNames(ctx, workspaceID, currentTagIDs)
		if err != nil {
			return nil, err
		}
		newNames, err := s.tagNames(ctx, workspaceID, tagIDs)
		if err != nil {
			return nil, err
		}
		changes = append(changes, FieldChange{Field: "tags", Old: oldNames, New: newNames})
	}

	if len(changes) == 0 {
		return s.ItemClass(ctx, user, workspaceID, classID)
	}
	log := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionUpdate, "", changes)
	if err := s.store.SaveItemClassWithTagsAndLog(ctx, class, tagIDs, log); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.ItemClassNameExists
		}
		return nil, err
	}
	return s.ItemClass(ctx, user, workspaceID, classID)
}

func sameInt64Set(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	set := make(map[int64]struct{}, len(a))
	for _, id := range a {
		set[id] = struct{}{}
	}
	for _, id := range b {
		if _, ok := set[id]; !ok {
			return false
		}
	}
	return true
}

func (s *Service) tagNames(ctx context.Context, workspaceID int64, labelIDs []int64) ([]string, error) {
	if len(labelIDs) == 0 {
		return []string{}, nil
	}
	labels, err := s.store.LabelsByIDs(ctx, workspaceID, labelIDs)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(labels))
	for _, label := range labels {
		names = append(names, label.Name)
	}
	return names, nil
}

// DeprecateItemClass 废弃物品类（可选备注）。
func (s *Service) DeprecateItemClass(ctx context.Context, user *model.User, workspaceID, classID int64, in ItemDeprecateInput) (*ItemClassDetailView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	class, err := s.itemClassExists(ctx, workspaceID, classID)
	if err != nil {
		return nil, err
	}
	if class.Status == model.ItemClassStatusDeprecated {
		return s.ItemClass(ctx, user, workspaceID, classID)
	}
	remark, err := validateLogRemark(in.Remark)
	if err != nil {
		return nil, err
	}
	class.Status = model.ItemClassStatusDeprecated
	log := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionDeprecate, remark,
		[]FieldChange{{Field: "status", Old: model.ItemClassStatusNormal, New: model.ItemClassStatusDeprecated}})
	if err := s.store.SaveItemClassWithLog(ctx, class, log); err != nil {
		return nil, err
	}
	return s.ItemClass(ctx, user, workspaceID, classID)
}

// RestoreItemClass 恢复物品类。
func (s *Service) RestoreItemClass(ctx context.Context, user *model.User, workspaceID, classID int64) (*ItemClassDetailView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	class, err := s.itemClassExists(ctx, workspaceID, classID)
	if err != nil {
		return nil, err
	}
	if class.Status != model.ItemClassStatusDeprecated {
		return s.ItemClass(ctx, user, workspaceID, classID)
	}
	class.Status = model.ItemClassStatusNormal
	log := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionRestore, "",
		[]FieldChange{{Field: "status", Old: model.ItemClassStatusDeprecated, New: model.ItemClassStatusNormal}})
	if err := s.store.SaveItemClassWithLog(ctx, class, log); err != nil {
		return nil, err
	}
	return s.ItemClass(ctx, user, workspaceID, classID)
}

// ListItems 返回分页物品列表。
func (s *Service) ListItems(ctx context.Context, user *model.User, workspaceID int64, f ItemListFilter) (PageResult[ItemView], error) {
	var zero PageResult[ItemView]
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return zero, err
	}
	page, size := normalizePage(f.Page, f.PageSize)
	items, total, err := s.store.Items(ctx, workspaceID, store.ItemFilters{
		ShowDeprecated: f.ShowDeprecated,
		Query:          f.Query,
		ClassID:        f.ClassID,
		ContainerID:    f.ContainerID,
		OutboundStatus: f.OutboundStatus,
		Page:           page,
		PageSize:       size,
	})
	if err != nil {
		return zero, err
	}
	views, err := s.buildItemViews(ctx, workspaceID, items)
	if err != nil {
		return zero, err
	}
	return PageResult[ItemView]{Items: views, Total: total, Page: page, PageSize: size}, nil
}

// Item 返回物品详情。
func (s *Service) Item(ctx context.Context, user *model.User, workspaceID, itemID int64) (*ItemView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return nil, err
	}
	item, err := s.itemExists(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	views, err := s.buildItemViews(ctx, workspaceID, []model.Item{*item})
	if err != nil {
		return nil, err
	}
	return &views[0], nil
}

func (s *Service) itemExists(ctx context.Context, workspaceID, itemID int64) (*model.Item, error) {
	item, err := s.store.ItemByID(ctx, workspaceID, itemID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, apperr.ItemNotFound
	}
	if err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Service) buildItemViews(ctx context.Context, workspaceID int64, items []model.Item) ([]ItemView, error) {
	if len(items) == 0 {
		return []ItemView{}, nil
	}
	classIDs := make([]int64, 0, len(items))
	itemIDs := make([]int64, 0, len(items))
	for _, item := range items {
		classIDs = append(classIDs, item.ItemClassID)
		itemIDs = append(itemIDs, item.ID)
	}
	classes, err := s.store.ItemClassesByIDs(ctx, workspaceID, uniqueIDs(classIDs))
	if err != nil {
		return nil, err
	}
	classMap := make(map[int64]model.ItemClass, len(classes))
	for _, class := range classes {
		classMap[class.ID] = class
	}
	containers, err := s.store.ContainersByWorkspace(ctx, workspaceID)
	if err != nil {
		return nil, err
	}
	paths := containerPaths(containers)
	containerMap := make(map[int64]model.Container, len(containers))
	for _, container := range containers {
		containerMap[container.ID] = container
	}
	childrenCounts, err := s.store.AttachedChildrenCounts(ctx, workspaceID, itemIDs)
	if err != nil {
		return nil, err
	}
	attachedIDs := make([]int64, 0, len(items))
	for _, item := range items {
		if item.AttachedToItemID != nil {
			attachedIDs = append(attachedIDs, *item.AttachedToItemID)
		}
	}
	attachedItems, err := s.store.ItemsByIDs(ctx, workspaceID, uniqueIDs(attachedIDs))
	if err != nil {
		return nil, err
	}
	attachedMap := make(map[int64]model.Item, len(attachedItems))
	for _, item := range attachedItems {
		attachedMap[item.ID] = item
	}

	cache := make(map[int64]*model.Item, len(items))
	for i := range items {
		cache[items[i].ID] = &items[i]
	}

	views := make([]ItemView, 0, len(items))
	for i := range items {
		item := &items[i]
		root, err := s.resolveRootItem(ctx, workspaceID, item, cache)
		if err != nil {
			return nil, err
		}
		class := classMap[item.ItemClassID]
		view := ItemView{
			ID:          item.ID,
			WorkspaceID: item.WorkspaceID,
			UID:         item.UID,
			ItemClass: ItemClassRef{
				ID:             class.ID,
				Name:           class.Name,
				Description:    class.Description,
				Status:         class.Status,
				UnitPriceCents: class.UnitPriceCents,
				HasPreview:     class.PreviewKey != "",
			},
			Remark:         item.Remark,
			Status:         item.Status,
			DisplayStatus:  item.Status,
			RootStatus:     root.Status,
			OutboundStatus: root.OutboundStatus,
			ChildrenCount:  childrenCounts[item.ID],
			CreatedAt:      item.CreatedAt,
			UpdatedAt:      item.UpdatedAt,
		}
		if item.AttachedToItemID != nil {
			view.DisplayStatus = "attached"
			if target, ok := attachedMap[*item.AttachedToItemID]; ok {
				view.AttachedTo = &ItemRef{ID: target.ID, UID: target.UID, Remark: target.Remark}
			}
		}
		if container, ok := containerMap[root.ContainerID]; ok {
			view.Container = &ContainerRef{ID: container.ID, Name: container.Name, Path: paths[container.ID]}
		}
		views = append(views, view)
	}
	return views, nil
}

func (s *Service) resolveRootItem(ctx context.Context, workspaceID int64, item *model.Item, cache map[int64]*model.Item) (*model.Item, error) {
	current := item
	for depth := 0; current.AttachedToItemID != nil; depth++ {
		if depth > maxAttachChainDepth {
			return nil, apperr.ItemCycle
		}
		nextID := *current.AttachedToItemID
		if cached, ok := cache[nextID]; ok && cached != nil {
			current = cached
			continue
		}
		parent, err := s.store.ItemByID(ctx, workspaceID, nextID)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				return current, nil
			}
			return nil, err
		}
		cache[nextID] = parent
		current = parent
	}
	return current, nil
}

func containerPaths(containers []model.Container) map[int64]string {
	byID := make(map[int64]model.Container, len(containers))
	for _, container := range containers {
		byID[container.ID] = container
	}
	paths := make(map[int64]string, len(containers))
	var build func(id int64, seen map[int64]bool) string
	build = func(id int64, seen map[int64]bool) string {
		if path, ok := paths[id]; ok {
			return path
		}
		container, ok := byID[id]
		if !ok {
			return ""
		}
		if seen[id] {
			return container.Name
		}
		seen[id] = true
		path := container.Name
		if container.ParentID != 0 {
			parentPath := build(container.ParentID, seen)
			if parentPath != "" {
				path = parentPath + "/" + path
			}
		}
		paths[id] = path
		return path
	}
	for _, container := range containers {
		build(container.ID, map[int64]bool{})
	}
	return paths
}

func uniqueIDs(ids []int64) []int64 {
	seen := make(map[int64]struct{}, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		out = append(out, id)
	}
	return out
}

// CreateItems 从已有物品类批量新增物品。
func (s *Service) CreateItems(ctx context.Context, user *model.User, workspaceID int64, in ItemCreateInput) ([]ItemView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	if in.Quantity < 1 || in.Quantity > maxItemQuantity {
		return nil, apperr.ItemQuantityInvalid
	}
	if in.ContainerID <= 0 {
		return nil, apperr.ItemContainerRequired
	}
	if _, err := s.store.ContainerByID(ctx, workspaceID, in.ContainerID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.ItemContainerRequired
		}
		return nil, err
	}
	if err := validateItemRemark(in.Remark); err != nil {
		return nil, err
	}
	class, err := s.itemClassExists(ctx, workspaceID, in.ItemClassID)
	if err != nil {
		return nil, err
	}
	if class.Status == model.ItemClassStatusDeprecated {
		return nil, apperr.ItemClassDeprecated
	}
	items, logs, err := s.buildNewItems(user, workspaceID, class, in.ContainerID, in.Quantity, in.Remark)
	if err != nil {
		return nil, err
	}
	if err := s.store.CreateItemsWithLogs(ctx, items, logs); err != nil {
		if errors.Is(err, store.ErrUIDConflict) {
			return nil, apperr.Internal
		}
		return nil, err
	}
	return s.buildItemViews(ctx, workspaceID, items)
}

func (s *Service) buildNewItems(user *model.User, workspaceID int64, class *model.ItemClass, containerID int64, quantity int, remark string) ([]model.Item, []model.ItemLog, error) {
	items := make([]model.Item, 0, quantity)
	logs := make([]model.ItemLog, 0, quantity)
	for i := 0; i < quantity; i++ {
		uid, err := newItemUID()
		if err != nil {
			return nil, nil, err
		}
		item := model.Item{
			WorkspaceID:    workspaceID,
			UID:            uid,
			ItemClassID:    class.ID,
			Remark:         remark,
			Status:         model.ItemStatusNormal,
			ContainerID:    containerID,
			OutboundStatus: model.OutboundStatusInStock,
		}
		items = append(items, item)
		logs = append(logs, *newItemLog(user, workspaceID, model.LogEntityItem, model.LogActionCreate, "", []FieldChange{
			{Field: "uid", New: uid},
			{Field: "item_class", New: class.Name},
			{Field: "container_id", New: containerID},
		}))
	}
	return items, logs, nil
}

// CreateItemsWithClass 同时新建物品类与物品。
func (s *Service) CreateItemsWithClass(ctx context.Context, user *model.User, workspaceID int64, in ItemWithClassInput) (*ItemWithClassResult, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	if in.Quantity < 1 || in.Quantity > maxItemQuantity {
		return nil, apperr.ItemQuantityInvalid
	}
	if in.ContainerID <= 0 {
		return nil, apperr.ItemContainerRequired
	}
	if _, err := s.store.ContainerByID(ctx, workspaceID, in.ContainerID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.ItemContainerRequired
		}
		return nil, err
	}
	if err := validateItemRemark(in.Remark); err != nil {
		return nil, err
	}
	name, err := validateItemClassName(in.Class.Name)
	if err != nil {
		return nil, err
	}
	if err := validateDescription(in.Class.Description); err != nil {
		return nil, err
	}
	if err := validateItemDetail(in.Class.DetailMD); err != nil {
		return nil, err
	}
	if in.Class.UnitPriceCents < 0 {
		return nil, apperr.InvalidRequest
	}
	status := in.Class.Status
	if status == "" {
		status = model.ItemClassStatusNormal
	}
	if !validItemClassStatus(status, false) {
		return nil, apperr.ItemStatusInvalid
	}
	tagIDs, err := s.validateTagIDs(ctx, workspaceID, in.Class.TagIDs)
	if err != nil {
		return nil, err
	}
	class := &model.ItemClass{
		WorkspaceID:    workspaceID,
		Name:           name,
		Description:    in.Class.Description,
		DetailMD:       in.Class.DetailMD,
		UnitPriceCents: in.Class.UnitPriceCents,
		Status:         status,
	}
	items := make([]model.Item, 0, in.Quantity)
	itemLogs := make([]model.ItemLog, 0, in.Quantity)
	for i := 0; i < in.Quantity; i++ {
		uid, err := newItemUID()
		if err != nil {
			return nil, err
		}
		items = append(items, model.Item{
			WorkspaceID:    workspaceID,
			UID:            uid,
			Remark:         in.Remark,
			Status:         model.ItemStatusNormal,
			ContainerID:    in.ContainerID,
			OutboundStatus: model.OutboundStatusInStock,
		})
		itemLogs = append(itemLogs, *newItemLog(user, workspaceID, model.LogEntityItem, model.LogActionCreate, "", []FieldChange{
			{Field: "uid", New: uid},
			{Field: "item_class", New: name},
			{Field: "container_id", New: in.ContainerID},
		}))
	}
	classLog := newItemLog(user, workspaceID, model.LogEntityItemClass, model.LogActionCreate, "", []FieldChange{{Field: "name", New: name}})
	if err := s.store.CreateItemClassWithItemsAndLogs(ctx, class, tagIDs, items, classLog, itemLogs); err != nil {
		if errors.Is(err, store.ErrNameConflict) {
			return nil, apperr.ItemClassNameExists
		}
		if errors.Is(err, store.ErrUIDConflict) {
			return nil, apperr.Internal
		}
		return nil, err
	}
	classView, err := s.ItemClass(ctx, user, workspaceID, class.ID)
	if err != nil {
		return nil, err
	}
	itemViews, err := s.buildItemViews(ctx, workspaceID, items)
	if err != nil {
		return nil, err
	}
	return &ItemWithClassResult{Class: classView.ItemClassView, Items: itemViews}, nil
}

// UpdateItemRemark 修改物品备注。
func (s *Service) UpdateItemRemark(ctx context.Context, user *model.User, workspaceID, itemID int64, patch ItemRemarkPatch) (*ItemView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	item, err := s.itemExists(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	if item.Status == model.ItemStatusDeprecated {
		return nil, apperr.ItemDeprecated
	}
	if patch.Remark == nil {
		return s.Item(ctx, user, workspaceID, itemID)
	}
	if err := validateItemRemark(*patch.Remark); err != nil {
		return nil, err
	}
	if *patch.Remark == item.Remark {
		return s.Item(ctx, user, workspaceID, itemID)
	}
	change := textChange("remark", item.Remark, *patch.Remark)
	item.Remark = *patch.Remark
	log := newItemLog(user, workspaceID, model.LogEntityItem, model.LogActionUpdate, "", []FieldChange{*change})
	if err := s.store.SaveItemWithLog(ctx, item, log); err != nil {
		return nil, err
	}
	return s.Item(ctx, user, workspaceID, itemID)
}

// StockIn 入库/变更容器。
func (s *Service) StockIn(ctx context.Context, user *model.User, workspaceID, itemID int64, in StockInInput) (*ItemView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	item, err := s.independentItem(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	if in.ContainerID <= 0 {
		return nil, apperr.ItemContainerRequired
	}
	if _, err := s.store.ContainerByID(ctx, workspaceID, in.ContainerID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.ItemContainerRequired
		}
		return nil, err
	}
	changes := make([]FieldChange, 0, 2)
	if item.ContainerID != in.ContainerID {
		changes = append(changes, FieldChange{Field: "container_id", Old: item.ContainerID, New: in.ContainerID})
		item.ContainerID = in.ContainerID
	}
	if item.OutboundStatus != model.OutboundStatusInStock {
		changes = append(changes, FieldChange{Field: "outbound_status", Old: item.OutboundStatus, New: model.OutboundStatusInStock})
		item.OutboundStatus = model.OutboundStatusInStock
	}
	if len(changes) == 0 {
		return s.Item(ctx, user, workspaceID, itemID)
	}
	log := newItemLog(user, workspaceID, model.LogEntityItem, model.LogActionStockIn, "", changes)
	if err := s.store.SaveItemWithLog(ctx, item, log); err != nil {
		return nil, err
	}
	return s.Item(ctx, user, workspaceID, itemID)
}

// StockOut 出库。
func (s *Service) StockOut(ctx context.Context, user *model.User, workspaceID, itemID int64, in StockOutInput) (*ItemView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	item, err := s.independentItem(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	if item.OutboundStatus != model.OutboundStatusInStock {
		return nil, apperr.ItemOutboundInvalid
	}
	remark, err := validateLogRemark(in.Remark)
	if err != nil {
		return nil, err
	}
	item.OutboundStatus = model.OutboundStatusOutStock
	log := newItemLog(user, workspaceID, model.LogEntityItem, model.LogActionStockOut, remark,
		[]FieldChange{{Field: "outbound_status", Old: model.OutboundStatusInStock, New: model.OutboundStatusOutStock}})
	if err := s.store.SaveItemWithLog(ctx, item, log); err != nil {
		return nil, err
	}
	return s.Item(ctx, user, workspaceID, itemID)
}

func (s *Service) independentItem(ctx context.Context, workspaceID, itemID int64) (*model.Item, error) {
	item, err := s.itemExists(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	if item.Status == model.ItemStatusDeprecated {
		return nil, apperr.ItemDeprecated
	}
	if item.AttachedToItemID != nil {
		return nil, apperr.ItemAttached
	}
	return item, nil
}

// AttachItem 将物品附属到目标物品。
func (s *Service) AttachItem(ctx context.Context, user *model.User, workspaceID, itemID int64, in ItemAttachInput) (*ItemView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	item, err := s.independentItem(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	if in.TargetItemID <= 0 || in.TargetItemID == itemID {
		return nil, apperr.ItemParentInvalid
	}
	target, err := s.store.ItemByID(ctx, workspaceID, in.TargetItemID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.ItemParentInvalid
		}
		return nil, err
	}
	if target.Status == model.ItemStatusDeprecated {
		return nil, apperr.ItemParentInvalid
	}
	if s.attachCreatesCycle(ctx, workspaceID, itemID, target) {
		return nil, apperr.ItemCycle
	}
	item.AttachedToItemID = &target.ID
	log := newItemLog(user, workspaceID, model.LogEntityItem, model.LogActionAttach, "",
		[]FieldChange{{Field: "attached_to", Old: nil, New: target.UID}})
	if err := s.store.SaveItemWithLog(ctx, item, log); err != nil {
		return nil, err
	}
	return s.Item(ctx, user, workspaceID, itemID)
}

func (s *Service) attachCreatesCycle(ctx context.Context, workspaceID, sourceID int64, target *model.Item) bool {
	current := target
	for depth := 0; current.AttachedToItemID != nil; depth++ {
		if depth > maxAttachChainDepth {
			return true
		}
		nextID := *current.AttachedToItemID
		if nextID == sourceID {
			return true
		}
		parent, err := s.store.ItemByID(ctx, workspaceID, nextID)
		if err != nil {
			return false
		}
		current = parent
	}
	return current.ID == sourceID
}

// DetachItem 取消附属并重新指定属性。
func (s *Service) DetachItem(ctx context.Context, user *model.User, workspaceID, itemID int64, in ItemDetachInput) (*ItemView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	item, err := s.itemExists(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	if item.AttachedToItemID == nil {
		return nil, apperr.ItemNotAttached
	}
	if !validItemStatus(in.Status) {
		return nil, apperr.ItemStatusInvalid
	}
	if in.ContainerID <= 0 {
		return nil, apperr.ItemContainerRequired
	}
	if _, err := s.store.ContainerByID(ctx, workspaceID, in.ContainerID); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			return nil, apperr.ItemContainerRequired
		}
		return nil, err
	}
	if !validOutboundStatus(in.OutboundStatus) {
		return nil, apperr.ItemOutboundInvalid
	}
	oldTarget := *item.AttachedToItemID
	changes := []FieldChange{
		{Field: "attached_to", Old: oldTarget, New: nil},
		{Field: "status", Old: item.Status, New: in.Status},
		{Field: "container_id", Old: item.ContainerID, New: in.ContainerID},
		{Field: "outbound_status", Old: item.OutboundStatus, New: in.OutboundStatus},
	}
	item.AttachedToItemID = nil
	item.Status = in.Status
	item.ContainerID = in.ContainerID
	item.OutboundStatus = in.OutboundStatus
	log := newItemLog(user, workspaceID, model.LogEntityItem, model.LogActionDetach, "", changes)
	if err := s.store.SaveItemWithLog(ctx, item, log); err != nil {
		return nil, err
	}
	return s.Item(ctx, user, workspaceID, itemID)
}

// DeprecateItem 废弃物品（可选备注）。
func (s *Service) DeprecateItem(ctx context.Context, user *model.User, workspaceID, itemID int64, in ItemDeprecateInput) (*ItemView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	item, err := s.itemExists(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	if item.AttachedToItemID != nil {
		return nil, apperr.ItemAttached
	}
	if item.Status == model.ItemStatusDeprecated {
		return s.Item(ctx, user, workspaceID, itemID)
	}
	children, err := s.store.CountAttachedChildren(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	if children > 0 {
		return nil, apperr.ItemHasChildren
	}
	remark, err := validateLogRemark(in.Remark)
	if err != nil {
		return nil, err
	}
	item.Status = model.ItemStatusDeprecated
	log := newItemLog(user, workspaceID, model.LogEntityItem, model.LogActionDeprecate, remark,
		[]FieldChange{{Field: "status", Old: model.ItemStatusNormal, New: model.ItemStatusDeprecated}})
	if err := s.store.SaveItemWithLog(ctx, item, log); err != nil {
		return nil, err
	}
	return s.Item(ctx, user, workspaceID, itemID)
}

// RestoreItem 恢复物品。
func (s *Service) RestoreItem(ctx context.Context, user *model.User, workspaceID, itemID int64) (*ItemView, error) {
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, true); err != nil {
		return nil, err
	}
	item, err := s.itemExists(ctx, workspaceID, itemID)
	if err != nil {
		return nil, err
	}
	if item.Status != model.ItemStatusDeprecated {
		return s.Item(ctx, user, workspaceID, itemID)
	}
	item.Status = model.ItemStatusNormal
	log := newItemLog(user, workspaceID, model.LogEntityItem, model.LogActionRestore, "",
		[]FieldChange{{Field: "status", Old: model.ItemStatusDeprecated, New: model.ItemStatusNormal}})
	if err := s.store.SaveItemWithLog(ctx, item, log); err != nil {
		return nil, err
	}
	return s.Item(ctx, user, workspaceID, itemID)
}

// ItemLogs 返回物品操作日志。
func (s *Service) ItemLogs(ctx context.Context, user *model.User, workspaceID, itemID int64, page, pageSize int) (PageResult[ItemLogView], error) {
	var zero PageResult[ItemLogView]
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return zero, err
	}
	if _, err := s.itemExists(ctx, workspaceID, itemID); err != nil {
		return zero, err
	}
	return s.itemLogs(ctx, workspaceID, model.LogEntityItem, itemID, page, pageSize)
}

// ItemClassLogs 返回物品类操作日志。
func (s *Service) ItemClassLogs(ctx context.Context, user *model.User, workspaceID, classID int64, page, pageSize int) (PageResult[ItemLogView], error) {
	var zero PageResult[ItemLogView]
	if _, err := s.requireWorkspaceAccess(ctx, user, workspaceID, false); err != nil {
		return zero, err
	}
	if _, err := s.itemClassExists(ctx, workspaceID, classID); err != nil {
		return zero, err
	}
	return s.itemLogs(ctx, workspaceID, model.LogEntityItemClass, classID, page, pageSize)
}

func (s *Service) itemLogs(ctx context.Context, workspaceID int64, entityType string, entityID int64, page, pageSize int) (PageResult[ItemLogView], error) {
	var zero PageResult[ItemLogView]
	page, size := normalizePage(page, pageSize)
	logs, total, err := s.store.ItemLogs(ctx, workspaceID, entityType, entityID, page, size)
	if err != nil {
		return zero, err
	}
	views := make([]ItemLogView, 0, len(logs))
	for _, item := range logs {
		var changes []FieldChange
		if item.ChangesJSON != "" {
			_ = json.Unmarshal([]byte(item.ChangesJSON), &changes)
		}
		if changes == nil {
			changes = []FieldChange{}
		}
		views = append(views, ItemLogView{
			ID:     item.ID,
			Action: item.Action,
			Actor: ItemLogActor{
				ID:          item.ActorUserID,
				Username:    item.ActorUsername,
				DisplayName: item.ActorDisplayName,
			},
			Remark:    item.Remark,
			Changes:   changes,
			CreatedAt: item.CreatedAt,
		})
	}
	return PageResult[ItemLogView]{Items: views, Total: total, Page: page, PageSize: size}, nil
}
