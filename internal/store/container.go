package store

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

// ---------- 货柜类型 ----------

func (s *Store) ContainerTypesByWorkspace(ctx context.Context, workspaceID int64) ([]model.ContainerType, error) {
	var types []model.ContainerType
	err := s.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("sort_order ASC, id ASC").
		Find(&types).Error
	return types, err
}

// ContainerTypeCountsByWorkspace 返回每个货柜类型下的容器数量。
func (s *Store) ContainerTypeCountsByWorkspace(ctx context.Context, workspaceID int64) (map[int64]int64, error) {
	var rows []struct {
		ContainerTypeID int64 `gorm:"column:container_type_id"`
		Cnt             int64 `gorm:"column:cnt"`
	}
	err := s.db.WithContext(ctx).
		Model(&model.Container{}).
		Select("container_type_id, COUNT(*) AS cnt").
		Where("workspace_id = ?", workspaceID).
		Group("container_type_id").
		Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	counts := make(map[int64]int64, len(rows))
	for _, row := range rows {
		counts[row.ContainerTypeID] = row.Cnt
	}
	return counts, nil
}

func (s *Store) ContainerTypeByID(ctx context.Context, workspaceID, id int64) (*model.ContainerType, error) {
	var t model.ContainerType
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		First(&t).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &t, nil
}

func (s *Store) CountContainersByType(ctx context.Context, workspaceID, typeID int64) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&model.Container{}).
		Where("workspace_id = ? AND container_type_id = ?", workspaceID, typeID).
		Count(&n).Error
	return n, err
}

func (s *Store) CreateContainerType(ctx context.Context, t *model.ContainerType) error {
	if err := s.db.WithContext(ctx).Create(t).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

func (s *Store) SaveContainerType(ctx context.Context, t *model.ContainerType) error {
	if err := s.db.WithContext(ctx).Save(t).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

func (s *Store) DeleteContainerType(ctx context.Context, workspaceID, id int64) error {
	return s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		Delete(&model.ContainerType{}).Error
}

// ---------- 容器 ----------

func (s *Store) ContainersByWorkspace(ctx context.Context, workspaceID int64) ([]model.Container, error) {
	var items []model.Container
	err := s.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("sort_order ASC, id ASC").
		Find(&items).Error
	return items, err
}

func (s *Store) ContainerByID(ctx context.Context, workspaceID, id int64) (*model.Container, error) {
	var item model.Container
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		First(&item).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &item, nil
}

// ContainerSiblingExists 判断同一父容器下是否已存在同名容器。
func (s *Store) ContainerSiblingExists(ctx context.Context, workspaceID, parentID int64, name string, excludeID int64) (bool, error) {
	q := s.db.WithContext(ctx).Model(&model.Container{}).
		Where("workspace_id = ? AND parent_id = ? AND name = ?", workspaceID, parentID, name)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var n int64
	if err := q.Count(&n).Error; err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *Store) CreateContainer(ctx context.Context, item *model.Container) error {
	if err := s.db.WithContext(ctx).Create(item).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

func (s *Store) SaveContainer(ctx context.Context, item *model.Container) error {
	if err := s.db.WithContext(ctx).Save(item).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

func (s *Store) DeleteContainers(ctx context.Context, workspaceID int64, ids []int64) error {
	if len(ids) == 0 {
		return nil
	}
	return s.db.WithContext(ctx).
		Where("workspace_id = ? AND id IN ?", workspaceID, ids).
		Delete(&model.Container{}).Error
}

// ---------- 货柜类型图标 ----------

func (s *Store) ContainerIconsByWorkspace(ctx context.Context, workspaceID int64) ([]model.ContainerIcon, error) {
	var icons []model.ContainerIcon
	err := s.db.WithContext(ctx).
		Where("workspace_id = ?", workspaceID).
		Order("created_at DESC, id DESC").
		Find(&icons).Error
	return icons, err
}

func (s *Store) ContainerIconByID(ctx context.Context, workspaceID, id int64) (*model.ContainerIcon, error) {
	var icon model.ContainerIcon
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		First(&icon).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &icon, nil
}

func (s *Store) CreateContainerIcon(ctx context.Context, icon *model.ContainerIcon) error {
	return s.db.WithContext(ctx).Create(icon).Error
}

func (s *Store) DeleteContainerIcon(ctx context.Context, workspaceID, id int64) error {
	return s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		Delete(&model.ContainerIcon{}).Error
}

func (s *Store) CountContainerTypesByIcon(ctx context.Context, workspaceID, iconID int64) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&model.ContainerType{}).
		Where("workspace_id = ? AND icon_id = ?", workspaceID, iconID).
		Count(&n).Error
	return n, err
}

// DeleteContainerIconIfUnreferenced 在事务内检查引用并删除无引用的图标记录。
func (s *Store) DeleteContainerIconIfUnreferenced(ctx context.Context, workspaceID, iconID int64) (*model.ContainerIcon, error) {
	var orphan *model.ContainerIcon
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var n int64
		if err := tx.Model(&model.ContainerType{}).
			Where("workspace_id = ? AND icon_id = ?", workspaceID, iconID).
			Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return nil
		}
		var icon model.ContainerIcon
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

// ---------- 工作空间初始化 ----------

// CreateWorkspaceWithDefaults 在同一事务内创建工作空间、内置货柜类型和默认标签模版。
func (s *Store) CreateWorkspaceWithDefaults(
	ctx context.Context,
	ws *model.Workspace,
	types []model.ContainerType,
	templates []model.LabelTemplate,
) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(ws).Error; err != nil {
			return err
		}
		for i := range types {
			types[i].WorkspaceID = ws.ID
			if err := tx.Create(&types[i]).Error; err != nil {
				return err
			}
		}
		for i := range templates {
			templates[i].WorkspaceID = ws.ID
			if err := tx.Create(&templates[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
