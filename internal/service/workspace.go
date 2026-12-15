package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/containericon"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/permission"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

const (
	maxWorkspaceNameLength = 128
	maxDescriptionLength   = 1024
)

// WorkspaceView 是军火库列表/详情返回结构。
type WorkspaceView struct {
	ID            int64     `json:"id"`
	Name          string    `json:"name"`
	Description   string    `json:"description"`
	OwnerID       int64     `json:"owner_id"`
	OwnerName     string    `json:"owner_name"`
	GlobalRole    string    `json:"global_role"`
	MyRole        string    `json:"my_role"`
	CanManage     bool      `json:"can_manage"`
	CanManageData bool      `json:"can_manage_data"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

// OwnerView 是成员页中的所有者信息。
type OwnerView struct {
	ID          int64  `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
}

// MembersResponse 是成员列表返回结构。
type MembersResponse struct {
	Owner   OwnerView          `json:"owner"`
	Members []store.MemberView `json:"members"`
	Invites []store.InviteView `json:"invites,omitempty"`
}

// WorkspacePatch 描述可修改的军火库属性。
type WorkspacePatch struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
	GlobalRole  *string `json:"global_role"`
}

func validateWorkspaceName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return "", apperr.NameRequired
	}
	if utf8.RuneCountInString(name) > maxWorkspaceNameLength {
		return "", apperr.NameTooLong
	}
	return name, nil
}

func validateDescription(desc string) error {
	if utf8.RuneCountInString(desc) > maxDescriptionLength {
		return apperr.DescriptionTooLong
	}
	return nil
}

func (s *Service) buildView(user *model.User, ws *model.Workspace, role, ownerName string) WorkspaceView {
	return WorkspaceView{
		ID:            ws.ID,
		Name:          ws.Name,
		Description:   ws.Description,
		OwnerID:       ws.OwnerID,
		OwnerName:     ownerName,
		GlobalRole:    ws.GlobalRole,
		MyRole:        role,
		CanManage:     permission.CanManageWorkspace(role),
		CanManageData: permission.CanManageData(role),
		CreatedAt:     ws.CreatedAt,
		UpdatedAt:     ws.UpdatedAt,
	}
}

// ListWorkspaces 返回当前用户可见的军火库。
func (s *Service) ListWorkspaces(ctx context.Context, user *model.User) ([]WorkspaceView, error) {
	all, err := s.store.ListAllWorkspaces(ctx)
	if err != nil {
		return nil, err
	}
	memberships, err := s.store.MembershipsByUser(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	memberRoles := make(map[int64]string, len(memberships))
	for _, m := range memberships {
		memberRoles[m.WorkspaceID] = m.Role
	}

	ownerIDSet := make(map[int64]struct{})
	for _, ws := range all {
		ownerIDSet[ws.OwnerID] = struct{}{}
	}
	ids := make([]int64, 0, len(ownerIDSet))
	for id := range ownerIDSet {
		ids = append(ids, id)
	}
	owners, err := s.store.UsersByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	ownerNames := make(map[int64]string, len(owners))
	for _, o := range owners {
		ownerNames[o.ID] = o.DisplayName
	}

	super := s.IsSuper(user)
	views := make([]WorkspaceView, 0, len(all))
	for _, ws := range all {
		role := permission.Effective(user.ID, ws.OwnerID, ws.GlobalRole, memberRoles[ws.ID], super)
		if !permission.CanView(role) {
			continue
		}
		views = append(views, s.buildView(user, &ws, role, ownerNames[ws.OwnerID]))
	}
	return views, nil
}

// Workspace 返回军火库详情（不可见时返回 404）。
func (s *Service) Workspace(ctx context.Context, user *model.User, id int64) (*WorkspaceView, error) {
	ws, err := s.store.WorkspaceByID(ctx, id)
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
	ownerName := ""
	if owner, err := s.store.UserByID(ctx, ws.OwnerID); err == nil {
		ownerName = owner.DisplayName
	}
	view := s.buildView(user, ws, role, ownerName)
	return &view, nil
}

// CreateWorkspace 创建军火库。
func (s *Service) CreateWorkspace(ctx context.Context, user *model.User, name, description string) (*WorkspaceView, error) {
	name, err := validateWorkspaceName(name)
	if err != nil {
		return nil, err
	}
	if err := validateDescription(description); err != nil {
		return nil, err
	}
	ws := &model.Workspace{
		Name:        name,
		Description: description,
		OwnerID:     user.ID,
		GlobalRole:  permission.Invisible,
	}
	if err := s.createWorkspaceWithDefaults(ctx, ws); err != nil {
		return nil, err
	}
	view := s.buildView(user, ws, permission.Owner, user.DisplayName)
	return &view, nil
}

// createWorkspaceWithDefaults 创建工作空间并写入内置货柜类型、默认标签模版。
func (s *Service) createWorkspaceWithDefaults(ctx context.Context, ws *model.Workspace) error {
	defaults := containericon.DefaultTypes()
	types := make([]model.ContainerType, 0, len(defaults))
	for _, def := range defaults {
		types = append(types, model.ContainerType{
			Name:        def.Name,
			Description: def.Description,
			IconKind:    "builtin",
			IconBuiltin: def.IconKey,
			SortOrder:   def.SortOrder,
		})
	}
	return s.store.CreateWorkspaceWithDefaults(ctx, ws, types, DefaultLabelTemplates())
}

// UpdateWorkspace 修改军火库属性（仅所有者及以上）。
func (s *Service) UpdateWorkspace(ctx context.Context, user *model.User, id int64, patch WorkspacePatch) (*WorkspaceView, error) {
	ws, err := s.store.WorkspaceByID(ctx, id)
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
	if !permission.CanManageWorkspace(role) {
		return nil, apperr.OwnerRequired
	}

	if patch.Name != nil {
		name, err := validateWorkspaceName(*patch.Name)
		if err != nil {
			return nil, err
		}
		ws.Name = name
	}
	if patch.Description != nil {
		if err := validateDescription(*patch.Description); err != nil {
			return nil, err
		}
		ws.Description = *patch.Description
	}
	if patch.GlobalRole != nil {
		if !permission.IsAssignable(*patch.GlobalRole) {
			return nil, apperr.InvalidRole
		}
		ws.GlobalRole = *patch.GlobalRole
	}
	if err := s.store.UpdateWorkspace(ctx, ws); err != nil {
		return nil, err
	}

	ownerName := ""
	if owner, err := s.store.UserByID(ctx, ws.OwnerID); err == nil {
		ownerName = owner.DisplayName
	}
	view := s.buildView(user, ws, role, ownerName)
	return &view, nil
}

// WorkspaceStats 返回军火库概览统计。
func (s *Service) WorkspaceStats(ctx context.Context, user *model.User, id int64) (*store.WorkspaceStats, error) {
	ws, err := s.store.WorkspaceByID(ctx, id)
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
	return s.store.WorkspaceStats(ctx, id)
}

// DeleteWorkspace 删除军火库及其全部业务数据（仅所有者）。
func (s *Service) DeleteWorkspace(ctx context.Context, user *model.User, id int64) error {
	ws, err := s.store.WorkspaceByID(ctx, id)
	if errors.Is(err, store.ErrNotFound) {
		return apperr.NotFound
	}
	if err != nil {
		return err
	}
	role, err := s.effectiveRole(ctx, user, ws)
	if err != nil {
		return err
	}
	if !permission.CanView(role) {
		return apperr.NotFound
	}
	if !permission.CanManageWorkspace(role) {
		return apperr.OwnerRequired
	}

	keys, err := s.store.WorkspaceObjectKeys(ctx, id)
	if err != nil {
		return err
	}
	if err := s.store.DeleteWorkspaceData(ctx, id); err != nil {
		return err
	}
	for _, key := range keys {
		_ = s.storage.Delete(ctx, key)
	}
	return nil
}

// TransferWorkspace 转让军火库所有权。
func (s *Service) TransferWorkspace(ctx context.Context, user *model.User, wsID int64, username string) (*WorkspaceView, error) {
	ws, err := s.store.WorkspaceByID(ctx, wsID)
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
	if !permission.CanManageWorkspace(role) {
		return nil, apperr.OwnerRequired
	}

	username = strings.TrimSpace(username)
	if username == "" {
		return nil, apperr.UsernameRequired
	}
	target, err := s.store.UserByUsername(ctx, user.AuthSource, username)
	if errors.Is(err, store.ErrNotFound) {
		return nil, apperr.UserNotFound
	}
	if err != nil {
		return nil, err
	}
	if target.ID == ws.OwnerID {
		return nil, apperr.CannotTransferToSelf
	}

	targetMemberRole := ""
	if m, err := s.store.Membership(ctx, ws.ID, target.ID); err == nil {
		targetMemberRole = m.Role
	} else if err != store.ErrNotFound {
		return nil, err
	}
	targetRole := permission.Effective(target.ID, ws.OwnerID, ws.GlobalRole, targetMemberRole, s.IsSuper(target))
	if !permission.CanView(targetRole) {
		return nil, apperr.TargetNotMember
	}

	if err := s.store.TransferWorkspace(ctx, ws.ID, ws.OwnerID, target.ID); err != nil {
		return nil, err
	}

	ws, err = s.store.WorkspaceByID(ctx, wsID)
	if err != nil {
		return nil, err
	}
	newRole, err := s.effectiveRole(ctx, user, ws)
	if err != nil {
		return nil, err
	}
	view := s.buildView(user, ws, newRole, target.DisplayName)
	return &view, nil
}

// Members 返回成员列表；邀请列表仅所有者及以上可见。
func (s *Service) Members(ctx context.Context, user *model.User, wsID int64) (*MembersResponse, error) {
	ws, err := s.store.WorkspaceByID(ctx, wsID)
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

	owner, err := s.store.UserByID(ctx, ws.OwnerID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, apperr.UserNotFound
	}
	if err != nil {
		return nil, err
	}
	members, err := s.store.MemberViews(ctx, wsID)
	if err != nil {
		return nil, err
	}
	resp := &MembersResponse{
		Owner:   OwnerView{ID: owner.ID, Username: owner.Username, DisplayName: owner.DisplayName},
		Members: members,
	}
	if permission.CanManageWorkspace(role) {
		invites, err := s.store.InvitesByWorkspace(ctx, wsID)
		if err != nil {
			return nil, err
		}
		resp.Invites = invites
	}
	return resp, nil
}

// AddMember 邀请/添加成员。
func (s *Service) AddMember(ctx context.Context, user *model.User, wsID int64, username, role string) error {
	ws, _, err := s.manageableWorkspace(ctx, user, wsID)
	if err != nil {
		return err
	}
	if !permission.IsAssignable(role) {
		return apperr.InvalidRole
	}
	username = strings.TrimSpace(username)
	if username == "" {
		return apperr.UsernameRequired
	}

	target, err := s.store.UserByUsername(ctx, user.AuthSource, username)
	switch {
	case err == nil:
		if target.ID == ws.OwnerID {
			return apperr.OwnerCannotChangeRole
		}
		if _, err := s.store.Membership(ctx, wsID, target.ID); err == nil {
			return apperr.MemberExists
		}
		return s.store.UpsertMember(ctx, wsID, target.ID, role)
	case errors.Is(err, store.ErrNotFound):
		if s.cfg.AppMode == "standalone" {
			return apperr.UserNotFound
		}
		return s.store.UpsertInvite(ctx, &model.WorkspaceInvite{
			WorkspaceID:   wsID,
			Username:      username,
			Role:          role,
			InvitedByUser: user.ID,
		})
	default:
		return err
	}
}

// UpdateMemberRole 修改成员角色。
func (s *Service) UpdateMemberRole(ctx context.Context, user *model.User, wsID, targetID int64, role string) error {
	if _, _, err := s.manageableWorkspace(ctx, user, wsID); err != nil {
		return err
	}
	if !permission.IsAssignable(role) {
		return apperr.InvalidRole
	}
	ws, err := s.store.WorkspaceByID(ctx, wsID)
	if err != nil {
		return err
	}
	target, err := s.store.UserByID(ctx, targetID)
	if errors.Is(err, store.ErrNotFound) {
		return apperr.UserNotFound
	}
	if err != nil {
		return err
	}
	if target.AuthSource != user.AuthSource {
		return apperr.UserNotFound
	}
	if target.ID == ws.OwnerID {
		return apperr.OwnerCannotChangeRole
	}
	return s.store.UpsertMember(ctx, wsID, targetID, role)
}

// RemoveMember 移除成员。
func (s *Service) RemoveMember(ctx context.Context, user *model.User, wsID, targetID int64) error {
	ws, _, err := s.manageableWorkspace(ctx, user, wsID)
	if err != nil {
		return err
	}
	if targetID == ws.OwnerID {
		return apperr.OwnerCannotBeRemoved
	}
	if _, err := s.store.Membership(ctx, wsID, targetID); errors.Is(err, store.ErrNotFound) {
		return apperr.NotFound
	} else if err != nil {
		return err
	}
	return s.store.DeleteMember(ctx, wsID, targetID)
}

// manageableWorkspace 加载军火库并校验管理权限。
func (s *Service) manageableWorkspace(ctx context.Context, user *model.User, wsID int64) (*model.Workspace, string, error) {
	ws, err := s.store.WorkspaceByID(ctx, wsID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, "", apperr.NotFound
	}
	if err != nil {
		return nil, "", err
	}
	role, err := s.effectiveRole(ctx, user, ws)
	if err != nil {
		return nil, "", err
	}
	if !permission.CanView(role) {
		return nil, "", apperr.NotFound
	}
	if !permission.CanManageWorkspace(role) {
		return nil, "", apperr.OwnerRequired
	}
	return ws, role, nil
}

// EnsurePersonalWorkspace 确保用户至少拥有一个军火库（方案 B）。
func (s *Service) EnsurePersonalWorkspace(ctx context.Context, user *model.User, lang string) (*model.Workspace, bool, error) {
	mu := s.lockFor(user.ID)
	mu.Lock()
	defer mu.Unlock()

	n, err := s.store.CountOwnedWorkspaces(ctx, user.ID)
	if err != nil {
		return nil, false, err
	}
	if n > 0 {
		return nil, false, nil
	}
	name := s.i18n.T(lang, "workspace.personal_name")
	ws := &model.Workspace{
		Name:        name,
		Description: "",
		OwnerID:     user.ID,
		GlobalRole:  permission.Invisible,
	}
	if err := s.createWorkspaceWithDefaults(ctx, ws); err != nil {
		return nil, false, err
	}
	return ws, true, nil
}
