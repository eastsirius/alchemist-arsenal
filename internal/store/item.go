package store

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

// ErrUIDConflict 表示物品 UID 冲突（概率极低）。
var ErrUIDConflict = errors.New("uid conflict")

// ItemClassFilters 是物品类列表过滤条件。
type ItemClassFilters struct {
	ShowDeprecated bool
	Query          string
	Page           int
	PageSize       int
}

// ItemFilters 是物品列表过滤条件。
type ItemFilters struct {
	ShowDeprecated bool
	Query          string
	ClassID        int64
	ContainerID    int64
	OutboundStatus string
	Page           int
	PageSize       int
}

// ItemClassTagRow 是物品类标签联表结果。
type ItemClassTagRow struct {
	ItemClassID   int64  `gorm:"column:item_class_id"`
	LabelID       int64  `gorm:"column:label_id"`
	LabelName     string `gorm:"column:label_name"`
	LabelTypeID   int64  `gorm:"column:label_type_id"`
	LabelTypeName string `gorm:"column:label_type_name"`
}

func (s *Store) itemClassQuery(ctx context.Context, workspaceID int64, f ItemClassFilters) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&model.ItemClass{}).Where("workspace_id = ?", workspaceID)
	if !f.ShowDeprecated {
		q = q.Where("status <> ?", model.ItemClassStatusDeprecated)
	}
	if text := strings.TrimSpace(f.Query); text != "" {
		q = q.Where("name LIKE ?", "%"+text+"%")
	}
	return q
}

// ItemClasses 返回分页的物品类列表与总数。
func (s *Store) ItemClasses(ctx context.Context, workspaceID int64, f ItemClassFilters) ([]model.ItemClass, int64, error) {
	var total int64
	if err := s.itemClassQuery(ctx, workspaceID, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.ItemClass
	err := s.itemClassQuery(ctx, workspaceID, f).
		Order("created_at DESC, id DESC").
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize).
		Find(&items).Error
	return items, total, err
}

func (s *Store) ItemClassByID(ctx context.Context, workspaceID, id int64) (*model.ItemClass, error) {
	var item model.ItemClass
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		First(&item).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &item, nil
}

func (s *Store) ItemClassesByIDs(ctx context.Context, workspaceID int64, ids []int64) ([]model.ItemClass, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var items []model.ItemClass
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id IN ?", workspaceID, ids).
		Find(&items).Error
	return items, err
}

// ItemClassCounts 返回每个物品类下未废弃物品数量。
func (s *Store) ItemClassCounts(ctx context.Context, workspaceID int64, ids []int64) (map[int64]int64, error) {
	if len(ids) == 0 {
		return map[int64]int64{}, nil
	}
	var rows []struct {
		ItemClassID int64 `gorm:"column:item_class_id"`
		Cnt         int64 `gorm:"column:cnt"`
	}
	err := s.db.WithContext(ctx).Model(&model.Item{}).
		Select("item_class_id, COUNT(*) AS cnt").
		Where("workspace_id = ? AND status = ? AND item_class_id IN ?",
			workspaceID, model.ItemStatusNormal, ids).
		Group("item_class_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		counts[row.ItemClassID] = row.Cnt
	}
	return counts, nil
}

func (s *Store) ItemClassTagIDs(ctx context.Context, workspaceID, classID int64) ([]int64, error) {
	var ids []int64
	err := s.db.WithContext(ctx).Model(&model.ItemClassTag{}).
		Where("workspace_id = ? AND item_class_id = ?", workspaceID, classID).
		Pluck("label_id", &ids).Error
	return ids, err
}

func (s *Store) ItemClassTagsByClassIDs(ctx context.Context, workspaceID int64, classIDs []int64) ([]ItemClassTagRow, error) {
	if len(classIDs) == 0 {
		return nil, nil
	}
	var rows []ItemClassTagRow
	err := s.db.WithContext(ctx).
		Table("item_class_tags AS ict").
		Select("ict.item_class_id, ict.label_id, l.name AS label_name, lt.id AS label_type_id, lt.name AS label_type_name").
		Joins("JOIN labels AS l ON l.id = ict.label_id").
		Joins("JOIN label_types AS lt ON lt.id = l.label_type_id").
		Where("ict.workspace_id = ? AND ict.item_class_id IN ?", workspaceID, classIDs).
		Order("lt.sort_order ASC, l.sort_order ASC, l.id ASC").
		Scan(&rows).Error
	return rows, err
}

func replaceItemClassTags(tx *gorm.DB, class *model.ItemClass, labelIDs []int64) error {
	if err := tx.Where("item_class_id = ?", class.ID).Delete(&model.ItemClassTag{}).Error; err != nil {
		return err
	}
	for _, labelID := range labelIDs {
		tag := &model.ItemClassTag{
			WorkspaceID: class.WorkspaceID,
			ItemClassID: class.ID,
			LabelID:     labelID,
		}
		if err := tx.Create(tag).Error; err != nil {
			return err
		}
	}
	return nil
}

// CreateItemClassWithTagsAndLog 在事务内创建物品类、写入标签与创建日志。
func (s *Store) CreateItemClassWithTagsAndLog(ctx context.Context, class *model.ItemClass, labelIDs []int64, log *model.ItemLog) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(class).Error; err != nil {
			if isUniqueViolation(err) {
				return ErrNameConflict
			}
			return err
		}
		if err := replaceItemClassTags(tx, class, labelIDs); err != nil {
			return err
		}
		log.EntityID = class.ID
		return tx.Create(log).Error
	})
}

// SaveItemClassWithTagsAndLog 在事务内保存物品类、替换标签并写入日志。
func (s *Store) SaveItemClassWithTagsAndLog(ctx context.Context, class *model.ItemClass, labelIDs []int64, log *model.ItemLog) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(class).Error; err != nil {
			if isUniqueViolation(err) {
				return ErrNameConflict
			}
			return err
		}
		if err := replaceItemClassTags(tx, class, labelIDs); err != nil {
			return err
		}
		log.EntityID = class.ID
		return tx.Create(log).Error
	})
}

// SaveItemClassWithLog 在事务内保存物品类并写入日志（不修改标签）。
func (s *Store) SaveItemClassWithLog(ctx context.Context, class *model.ItemClass, log *model.ItemLog) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(class).Error; err != nil {
			if isUniqueViolation(err) {
				return ErrNameConflict
			}
			return err
		}
		log.EntityID = class.ID
		return tx.Create(log).Error
	})
}

// CreateItemsWithLogs 在事务内批量创建物品，并为每个物品写入一条日志。
func (s *Store) CreateItemsWithLogs(ctx context.Context, items []model.Item, logs []model.ItemLog) error {
	if len(items) != len(logs) {
		return errors.New("items 与 logs 数量不一致")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range items {
			if err := tx.Create(&items[i]).Error; err != nil {
				if isUniqueViolation(err) {
					return ErrUIDConflict
				}
				return err
			}
			logs[i].WorkspaceID = items[i].WorkspaceID
			logs[i].EntityType = model.LogEntityItem
			logs[i].EntityID = items[i].ID
			if err := tx.Create(&logs[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// CreateItemClassWithItemsAndLogs 在事务内同时创建物品类、标签、物品及全部日志。
func (s *Store) CreateItemClassWithItemsAndLogs(
	ctx context.Context,
	class *model.ItemClass,
	labelIDs []int64,
	items []model.Item,
	classLog *model.ItemLog,
	itemLogs []model.ItemLog,
) error {
	if len(items) != len(itemLogs) {
		return errors.New("items 与 logs 数量不一致")
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(class).Error; err != nil {
			if isUniqueViolation(err) {
				return ErrNameConflict
			}
			return err
		}
		if err := replaceItemClassTags(tx, class, labelIDs); err != nil {
			return err
		}
		classLog.EntityID = class.ID
		if err := tx.Create(classLog).Error; err != nil {
			return err
		}
		for i := range items {
			items[i].ItemClassID = class.ID
			if err := tx.Create(&items[i]).Error; err != nil {
				if isUniqueViolation(err) {
					return ErrUIDConflict
				}
				return err
			}
			itemLogs[i].WorkspaceID = items[i].WorkspaceID
			itemLogs[i].EntityType = model.LogEntityItem
			itemLogs[i].EntityID = items[i].ID
			if err := tx.Create(&itemLogs[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// SaveItemWithLog 在事务内保存物品并写入日志。
func (s *Store) SaveItemWithLog(ctx context.Context, item *model.Item, log *model.ItemLog) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(item).Error; err != nil {
			return err
		}
		log.WorkspaceID = item.WorkspaceID
		log.EntityType = model.LogEntityItem
		log.EntityID = item.ID
		return tx.Create(log).Error
	})
}

func (s *Store) itemQuery(ctx context.Context, workspaceID int64, f ItemFilters) *gorm.DB {
	q := s.db.WithContext(ctx).Model(&model.Item{}).
		Joins("LEFT JOIN item_classes AS ic ON ic.id = items.item_class_id").
		Where("items.workspace_id = ?", workspaceID)
	if !f.ShowDeprecated {
		q = q.Where("items.status <> ?", model.ItemStatusDeprecated)
	}
	if f.ClassID > 0 {
		q = q.Where("items.item_class_id = ?", f.ClassID)
	}
	if f.ContainerID > 0 {
		q = q.Where("items.container_id = ?", f.ContainerID)
	}
	if f.OutboundStatus != "" {
		q = q.Where("items.outbound_status = ?", f.OutboundStatus)
	}
	if text := strings.TrimSpace(f.Query); text != "" {
		like := "%" + text + "%"
		q = q.Where("(items.uid LIKE ? OR items.remark LIKE ? OR ic.name LIKE ?)", like, like, like)
	}
	return q
}

// Items 返回分页物品列表与总数。
func (s *Store) Items(ctx context.Context, workspaceID int64, f ItemFilters) ([]model.Item, int64, error) {
	var total int64
	if err := s.itemQuery(ctx, workspaceID, f).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.Item
	err := s.itemQuery(ctx, workspaceID, f).
		Select("items.*").
		Order("items.created_at DESC, items.id DESC").
		Offset((f.Page - 1) * f.PageSize).
		Limit(f.PageSize).
		Find(&items).Error
	return items, total, err
}

func (s *Store) ItemByID(ctx context.Context, workspaceID, id int64) (*model.Item, error) {
	var item model.Item
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		First(&item).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &item, nil
}

func (s *Store) ItemsByIDs(ctx context.Context, workspaceID int64, ids []int64) ([]model.Item, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var items []model.Item
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id IN ?", workspaceID, ids).
		Find(&items).Error
	return items, err
}

// CountItemsByContainers 统计引用任一容器的物品数量（含所有状态）。
func (s *Store) CountItemsByContainers(ctx context.Context, workspaceID int64, containerIDs []int64) (int64, error) {
	if len(containerIDs) == 0 {
		return 0, nil
	}
	var n int64
	err := s.db.WithContext(ctx).Model(&model.Item{}).
		Where("workspace_id = ? AND container_id IN ?", workspaceID, containerIDs).
		Count(&n).Error
	return n, err
}

func (s *Store) CountAttachedChildren(ctx context.Context, workspaceID, itemID int64) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&model.Item{}).
		Where("workspace_id = ? AND attached_to_item_id = ?", workspaceID, itemID).
		Count(&n).Error
	return n, err
}

// AttachedChildrenCounts 批量统计物品的直属附属数量。
func (s *Store) AttachedChildrenCounts(ctx context.Context, workspaceID int64, itemIDs []int64) (map[int64]int64, error) {
	if len(itemIDs) == 0 {
		return map[int64]int64{}, nil
	}
	var rows []struct {
		AttachedToItemID int64 `gorm:"column:attached_to_item_id"`
		Cnt              int64 `gorm:"column:cnt"`
	}
	err := s.db.WithContext(ctx).Model(&model.Item{}).
		Select("attached_to_item_id, COUNT(*) AS cnt").
		Where("workspace_id = ? AND attached_to_item_id IN ?", workspaceID, itemIDs).
		Group("attached_to_item_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		counts[row.AttachedToItemID] = row.Cnt
	}
	return counts, nil
}

// ItemLogs 返回分页日志与总数。
func (s *Store) ItemLogs(ctx context.Context, workspaceID int64, entityType string, entityID int64, page, pageSize int) ([]model.ItemLog, int64, error) {
	q := s.db.WithContext(ctx).Model(&model.ItemLog{}).
		Where("workspace_id = ? AND entity_type = ? AND entity_id = ?", workspaceID, entityType, entityID)
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var logs []model.ItemLog
	err := q.Order("created_at DESC, id DESC").
		Offset((page - 1) * pageSize).
		Limit(pageSize).
		Find(&logs).Error
	return logs, total, err
}

// ---------- 物品类附件 ----------

func (s *Store) ItemClassAttachments(ctx context.Context, workspaceID, classID int64) ([]model.ItemClassAttachment, error) {
	var items []model.ItemClassAttachment
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND item_class_id = ?", workspaceID, classID).
		Order("created_at DESC, id DESC").
		Find(&items).Error
	return items, err
}

func (s *Store) ItemClassAttachmentByID(ctx context.Context, workspaceID, classID, id int64) (*model.ItemClassAttachment, error) {
	var item model.ItemClassAttachment
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND item_class_id = ? AND id = ?", workspaceID, classID, id).
		First(&item).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &item, nil
}

func (s *Store) ItemClassAttachmentCounts(ctx context.Context, workspaceID int64, classIDs []int64) (map[int64]int64, error) {
	if len(classIDs) == 0 {
		return map[int64]int64{}, nil
	}
	var rows []struct {
		ItemClassID int64 `gorm:"column:item_class_id"`
		Cnt         int64 `gorm:"column:cnt"`
	}
	err := s.db.WithContext(ctx).Model(&model.ItemClassAttachment{}).
		Select("item_class_id, COUNT(*) AS cnt").
		Where("workspace_id = ? AND item_class_id IN ?", workspaceID, classIDs).
		Group("item_class_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		counts[row.ItemClassID] = row.Cnt
	}
	return counts, nil
}

func (s *Store) CreateItemClassAttachmentWithLog(ctx context.Context, item *model.ItemClassAttachment, log *model.ItemLog) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(item).Error; err != nil {
			return err
		}
		log.WorkspaceID = item.WorkspaceID
		log.EntityType = model.LogEntityItemClass
		log.EntityID = item.ItemClassID
		return tx.Create(log).Error
	})
}

// DeleteItemClassAttachmentWithLog 在事务内删除附件并写入日志。
func (s *Store) DeleteItemClassAttachmentWithLog(ctx context.Context, workspaceID, classID, attachmentID int64, log *model.ItemLog) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Where("workspace_id = ? AND item_class_id = ? AND id = ?", workspaceID, classID, attachmentID).
			Delete(&model.ItemClassAttachment{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return ErrNotFound
		}
		log.WorkspaceID = workspaceID
		log.EntityType = model.LogEntityItemClass
		log.EntityID = classID
		return tx.Create(log).Error
	})
}
