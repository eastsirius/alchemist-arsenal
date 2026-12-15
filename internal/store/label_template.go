package store

import (
	"context"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

func (s *Store) LabelTemplatesByWorkspace(ctx context.Context, workspaceID int64, kind string) ([]model.LabelTemplate, error) {
	query := s.db.WithContext(ctx).Where("workspace_id = ?", workspaceID)
	if kind != "" {
		query = query.Where("kind = ?", kind)
	}
	var templates []model.LabelTemplate
	err := query.Order("CASE kind WHEN 'item' THEN 0 ELSE 1 END, id ASC").Find(&templates).Error
	return templates, err
}

func (s *Store) LabelTemplateByID(ctx context.Context, workspaceID, id int64) (*model.LabelTemplate, error) {
	var t model.LabelTemplate
	err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		First(&t).Error
	if err != nil {
		return nil, wrap(err)
	}
	return &t, nil
}

func (s *Store) CreateLabelTemplate(ctx context.Context, t *model.LabelTemplate) error {
	if err := s.db.WithContext(ctx).Create(t).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

func (s *Store) SaveLabelTemplate(ctx context.Context, t *model.LabelTemplate) error {
	if err := s.db.WithContext(ctx).Save(t).Error; err != nil {
		if isUniqueViolation(err) {
			return ErrNameConflict
		}
		return err
	}
	return nil
}

func (s *Store) DeleteLabelTemplate(ctx context.Context, workspaceID, id int64) error {
	return s.db.WithContext(ctx).
		Where("workspace_id = ? AND id = ?", workspaceID, id).
		Delete(&model.LabelTemplate{}).Error
}
