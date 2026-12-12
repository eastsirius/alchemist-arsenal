package store

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

// ErrNameConflict 表示同一作用域内名称冲突。
var ErrNameConflict = errors.New("name conflict")

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		return pgErr.Code == "23505"
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "unique constraint failed") ||
		strings.Contains(msg, "duplicate key value")
}

// ---------- 标签类型 ----------

func (s *Store) LabelTypesByWorkspace(ctx context.Context, workspaceID int64) ([]model.LabelType, error) {
	var types []model.LabelType
	err := s.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("sort_order ASC, id ASC").
		Find(&types).Error
	return types, err
}

// LabelTypeCountsByWorkspace 返回每个标签类型下的标签数量。
func (s *Store) LabelTypeCountsByWorkspace(ctx context.Context, workspaceID int64) (map[int64]int64, error) {
	var rows []struct {
		LabelTypeID int64 `gorm:"column:label_type_id"`
		Cnt         int64 `gorm:"column:cnt"`
	}
	err := s.db.WithContext(ctx).
		Model(&model.Label{}).
		Select("label_type_id, COUNT(*) AS cnt").
		Where("workspace_id = ?", workspaceID).
		Group("label_type_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		counts[row.LabelTypeID] = row.Cnt
	}
	return counts, nil
}

func (s *Store) LabelTypeByID(ctx context.Context, workspaceID, id int64) (*model.LabelType, error) {
	var t model.LabelType
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		First(&t).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &t, nil
}

func (s *Store) CreateLabelType(ctx context.Context, t *model.LabelType) error {
	if err := s.db.WithContext(ctx).Create(t).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

func (s *Store) SaveLabelType(ctx context.Context, t *model.LabelType) error {
	if err := s.db.WithContext(ctx).Save(t).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

func (s *Store) DeleteLabelType(ctx context.Context, workspaceID, id int64) error {
	return s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		Delete(&model.LabelType{}).Error
}

// ---------- 标签 ----------

func (s *Store) LabelsByType(ctx context.Context, workspaceID, typeID int64) ([]model.Label, error) {
	var labels []model.Label
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND label_type_id = ?", workspaceID, typeID).
		Order("sort_order ASC, id ASC").
		Find(&labels).Error
	return labels, err
}

func (s *Store) LabelByID(ctx context.Context, workspaceID, typeID, id int64) (*model.Label, error) {
	var l model.Label
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND label_type_id = ? AND id = ?", workspaceID, typeID, id).
		First(&l).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &l, nil
}

// LabelSiblingExists 判断同一父节点下是否已存在同名标签。
func (s *Store) LabelSiblingExists(ctx context.Context, workspaceID, typeID, parentID int64, name string, excludeID int64) (bool, error) {
	q := s.db.WithContext(ctx).Model(&model.Label{}).
		Where("workspace_id = ? AND label_type_id = ? AND parent_id = ? AND name = ?",
			workspaceID, typeID, parentID, name)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *Store) CreateLabel(ctx context.Context, l *model.Label) error {
	if err := s.db.WithContext(ctx).Create(l).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

func (s *Store) SaveLabel(ctx context.Context, l *model.Label) error {
	if err := s.db.WithContext(ctx).Save(l).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

// LabelsByIDs 返回工作空间内指定 ID 的标签。
func (s *Store) LabelsByIDs(ctx context.Context, workspaceID int64, ids []int64) ([]model.Label, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var labels []model.Label
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id IN ?", workspaceID, ids).
		Find(&labels).Error
	return labels, err
}

// DeleteLabels 删除标签并清理物品类与标签的关联。
func (s *Store) DeleteLabels(ctx context.Context, workspaceID int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("label_id IN ?", ids).Delete(&model.ItemClassTag{}).Error; err != nil {
			return err
		}
		return tx.Where("workspace_id = ? AND id IN ?", workspaceID, ids).
			Delete(&model.Label{}).Error
	})
}

// DeleteLabelsAndType 在同一事务内删除标签集合与标签类型，并清理物品类标签关联。
func (s *Store) DeleteLabelsAndType(ctx context.Context, workspaceID, typeID int64, labelIDs []int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if len(labelIDs) > 0 {
			if err := tx.Where("label_id IN ?", labelIDs).Delete(&model.ItemClassTag{}).Error; err != nil {
				return err
			}
			if err := tx.Where("workspace_id = ? AND id IN ?", workspaceID, labelIDs).
				Delete(&model.Label{}).Error; err != nil {
				return err
			}
		}
		return tx.Where("workspace_id = ? AND id = ?", workspaceID, typeID).
			Delete(&model.LabelType{}).Error
	})
}

// ---------- 标签图标 ----------

func (s *Store) LabelIconsByWorkspace(ctx context.Context, workspaceID int64) ([]model.LabelIcon, error) {
	var icons []model.LabelIcon
	err := s.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("created_at DESC, id DESC").
		Find(&icons).Error
	return icons, err
}

func (s *Store) LabelIconByID(ctx context.Context, workspaceID, id int64) (*model.LabelIcon, error) {
	var icon model.LabelIcon
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		First(&icon).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &icon, nil
}

func (s *Store) CreateLabelIcon(ctx context.Context, icon *model.LabelIcon) error {
	return s.db.WithContext(ctx).Create(icon).Error
}

func (s *Store) DeleteLabelIcon(ctx context.Context, workspaceID, id int64) error {
	return s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		Delete(&model.LabelIcon{}).Error
}

func (s *Store) CountLabelsByIcon(ctx context.Context, workspaceID, iconID int64) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&model.Label{}).
		Where("workspace_id = ? AND icon_id = ?", workspaceID, iconID).
		Count(&n).Error
	return n, err
}

// DeleteIconIfUnreferenced 在事务内检查引用并删除无引用的图标记录。
// 返回被删除的图标（未删除时为 nil），由调用方负责删除对象存储内容。
func (s *Store) DeleteIconIfUnreferenced(ctx context.Context, workspaceID, iconID int64) (*model.LabelIcon, error) {
	var orphan *model.LabelIcon
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Model(&model.Label{}).
			Where("workspace_id = ? AND icon_id = ?", workspaceID, iconID).
			Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		var icon model.LabelIcon
		if err := tx.Where("workspace_id = ? AND id = ?", workspaceID, iconID).
			First(&icon).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil
			}
			return err
		}
		if err := tx.Delete(&icon).Error; err != nil {
			return err
		}
		orphan = &icon
		return nil
	})
	return orphan, err
}
