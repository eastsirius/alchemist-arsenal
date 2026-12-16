package store

import (
	"context"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

// LLMSetting 返回全局大模型配置（单行，id=1）。
func (s *Store) LLMSetting(ctx context.Context) (*model.LLMSetting, error) {
	var setting model.LLMSetting
	if err := s.db.WithContext(ctx).First(&setting, "id = ?", 1).Error; err != nil {
		return nil, wrap(err)
	}
	return &setting, nil
}

// SaveLLMSetting 保存全局大模型配置。
func (s *Store) SaveLLMSetting(ctx context.Context, setting *model.LLMSetting) error {
	setting.ID = 1
	return s.db.WithContext(ctx).Save(setting).Error
}
