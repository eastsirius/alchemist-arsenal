package service

import (
	"context"
	"errors"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/permission"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

// requireWorkspaceAccess 校验用户对工作空间的可见性与数据管理权限。
func (s *Service) requireWorkspaceAccess(ctx context.Context, user *model.User, workspaceID int64, manage bool) (*model.Workspace, error) {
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
