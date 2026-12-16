package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

var (
	// ErrNotFound 表示记录不存在。
	ErrNotFound = errors.New("not found")
	// ErrUsernameConflict 表示用户名已被占用。
	ErrUsernameConflict = errors.New("username conflict")
)

// Store 封装结构化存储访问。
type Store struct {
	db *gorm.DB
}

// New 创建 Store。
func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

// DB 返回底层连接（测试用）。
func (s *Store) DB() *gorm.DB {
	return s.db
}

func wrap(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrNotFound
	}
	return err
}

// ---------- 用户 ----------

func (s *Store) UserByID(ctx context.Context, id int64) (*model.User, error) {
	var u model.User
	if err := s.db.WithContext(ctx).First(&u, "id = ?", id).Error; err != nil {
		return nil, wrap(err)
	}
	return &u, nil
}

func (s *Store) UserByUsername(ctx context.Context, source, username string) (*model.User, error) {
	var u model.User
	if err := s.db.WithContext(ctx).
		Where("auth_source = ? AND username = ?", source, username).
		First(&u).Error; err != nil {
		return nil, wrap(err)
	}
	return &u, nil
}

func (s *Store) UserByExternalUID(ctx context.Context, source, uid string) (*model.User, error) {
	var u model.User
	if err := s.db.WithContext(ctx).
		Where("auth_source = ? AND external_uid = ?", source, uid).
		First(&u).Error; err != nil {
		return nil, wrap(err)
	}
	return &u, nil
}

func (s *Store) CreateUser(ctx context.Context, u *model.User) error {
	return s.db.WithContext(ctx).Create(u).Error
}

func (s *Store) SaveUser(ctx context.Context, u *model.User) error {
	return s.db.WithContext(ctx).Save(u).Error
}

func (s *Store) UsersByIDs(ctx context.Context, ids []int64) ([]model.User, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	var users []model.User
	err := s.db.WithContext(ctx).Where("id IN ?", ids).Find(&users).Error
	return users, err
}

func (s *Store) CountLocalUsers(ctx context.Context) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&model.User{}).
		Where("auth_source = ?", model.AuthSourceLocal).Count(&n).Error
	return n, err
}

func (s *Store) ListLocalUsers(ctx context.Context) ([]model.User, error) {
	var users []model.User
	err := s.db.WithContext(ctx).
		Where("auth_source = ?", model.AuthSourceLocal).
		Order("id ASC").Find(&users).Error
	return users, err
}

const fnosLoginTouchInterval = 5 * time.Minute

// UpsertFnOSUser 根据网关身份创建飞牛用户，并在身份变化或登录时间过期时更新。
// 为避免每个请求都写数据库造成 SQLite 锁竞争，常规请求不再更新用户。
func (s *Store) UpsertFnOSUser(ctx context.Context, uid, username string, isAdmin bool) (*model.User, error) {
	now := time.Now().UTC()
	var user model.User
	bindInvites := false

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		err := tx.Where("auth_source = ? AND external_uid = ?", model.AuthSourceFnOS, uid).First(&user).Error
		switch {
		case err == nil:
			updates := make(map[string]any, 4)
			if user.Username != username {
				var n int64
				if err := tx.Model(&model.User{}).
					Where("auth_source = ? AND username = ? AND id <> ?", model.AuthSourceFnOS, username, user.ID).
					Count(&n).Error; err != nil {
					return err
				}
				if n > 0 {
					return ErrUsernameConflict
				}
				updates["username"] = username
				updates["display_name"] = username
				user.Username = username
				user.DisplayName = username
				bindInvites = true
			} else if user.DisplayName != username {
				updates["display_name"] = username
				user.DisplayName = username
			}
			if user.IsPlatformAdmin != isAdmin {
				updates["is_platform_admin"] = isAdmin
				user.IsPlatformAdmin = isAdmin
			}
			if user.LastLoginAt == nil || now.Sub(*user.LastLoginAt) >= fnosLoginTouchInterval {
				updates["last_login_at"] = now
				user.LastLoginAt = &now
			}
			if len(updates) == 0 {
				return nil
			}
			return tx.Model(&user).Updates(updates).Error
		case !errors.Is(err, gorm.ErrRecordNotFound):
			return err
		}

		var n int64
		if err := tx.Model(&model.User{}).
			Where("auth_source = ? AND username = ?", model.AuthSourceFnOS, username).
			Count(&n).Error; err != nil {
			return err
		}
		if n > 0 {
			return ErrUsernameConflict
		}

		user = model.User{
			AuthSource:      model.AuthSourceFnOS,
			ExternalUID:     &uid,
			Username:        username,
			DisplayName:     username,
			IsPlatformAdmin: isAdmin,
			LastLoginAt:     &now,
		}
		if err := tx.Create(&user).Error; err != nil {
			return err
		}
		bindInvites = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	if bindInvites {
		if err := s.BindInvites(ctx, user.Username, user.ID); err != nil {
			return nil, err
		}
	}
	return &user, nil
}

// ---------- 会话 ----------

func (s *Store) CreateSession(ctx context.Context, sess *model.Session) error {
	return s.db.WithContext(ctx).Create(sess).Error
}

func (s *Store) ValidSession(ctx context.Context, tokenHash string) (*model.Session, error) {
	var sess model.Session
	if err := s.db.WithContext(ctx).
		Where("token_hash = ? AND expires_at > ?", tokenHash, time.Now().UTC()).
		First(&sess).Error; err != nil {
		return nil, wrap(err)
	}
	return &sess, nil
}

func (s *Store) DeleteSessionByHash(ctx context.Context, tokenHash string) error {
	return s.db.WithContext(ctx).Where("token_hash = ?", tokenHash).Delete(&model.Session{}).Error
}

func (s *Store) DeleteSessionsByUserExcept(ctx context.Context, userID int64, keepHash string) error {
	q := s.db.WithContext(ctx).Where("user_id = ?", userID)
	if keepHash != "" {
		q = q.Where("token_hash <> ?", keepHash)
	}
	return q.Delete(&model.Session{}).Error
}

func (s *Store) TouchSession(ctx context.Context, id int64, at time.Time) error {
	return s.db.WithContext(ctx).Model(&model.Session{}).
		Where("id = ?", id).Update("last_seen_at", at).Error
}

// ---------- 军火库 ----------

func (s *Store) CreateWorkspace(ctx context.Context, ws *model.Workspace) error {
	return s.db.WithContext(ctx).Create(ws).Error
}

func (s *Store) WorkspaceByID(ctx context.Context, id int64) (*model.Workspace, error) {
	var ws model.Workspace
	if err := s.db.WithContext(ctx).First(&ws, "id = ?", id).Error; err != nil {
		return nil, wrap(err)
	}
	return &ws, nil
}

func (s *Store) ListAllWorkspaces(ctx context.Context) ([]model.Workspace, error) {
	var list []model.Workspace
	err := s.db.WithContext(ctx).Order("id ASC").Find(&list).Error
	return list, err
}

func (s *Store) CountOwnedWorkspaces(ctx context.Context, userID int64) (int64, error) {
	var n int64
	err := s.db.WithContext(ctx).Model(&model.Workspace{}).
		Where("owner_id = ?", userID).Count(&n).Error
	return n, err
}

func (s *Store) UpdateWorkspace(ctx context.Context, ws *model.Workspace) error {
	return s.db.WithContext(ctx).Save(ws).Error
}

// TransferWorkspace 将所有者转给 newOwnerID，原所有者降为管理员。
func (s *Store) TransferWorkspace(ctx context.Context, wsID, oldOwnerID, newOwnerID int64) error {
	now := time.Now().UTC()
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{
			Columns: []clause.Column{{Name: "workspace_id"}, {Name: "user_id"}},
			DoUpdates: clause.Assignments(map[string]any{
				"role":       "admin",
				"updated_at": now,
			}),
		}).Create(&model.WorkspaceMember{
			WorkspaceID: wsID,
			UserID:      oldOwnerID,
			Role:        "admin",
			CreatedAt:   now,
			UpdatedAt:   now,
		}).Error; err != nil {
			return err
		}
		return tx.Model(&model.Workspace{}).Where("id = ?", wsID).
			Updates(map[string]any{"owner_id": newOwnerID, "updated_at": now}).Error
	})
}

// WorkspaceStats 是概览页统计。
type WorkspaceStats struct {
	ItemTotal      int64 `json:"item_total"`
	ItemInUse      int64 `json:"item_in_use"`
	ItemOutStock   int64 `json:"item_out_stock"`
	ItemDeprecated int64 `json:"item_deprecated"`
	ItemClasses    int64 `json:"item_classes"`
	Containers     int64 `json:"containers"`
	Labels         int64 `json:"labels"`
	Members        int64 `json:"members"`
}

// WorkspaceStats 统计军火库概览数据。
func (s *Store) WorkspaceStats(ctx context.Context, workspaceID int64) (*WorkspaceStats, error) {
	stats := &WorkspaceStats{}
	count := func(model any, where string, args ...any) (int64, error) {
		var n int64
		query := s.db.WithContext(ctx).Model(model).Where("workspace_id = ?", workspaceID)
		if where != "" {
			query = query.Where(where, args...)
		}
		return n, query.Count(&n).Error
	}
	var err error
	if stats.ItemTotal, err = count(&model.Item{}, ""); err != nil {
		return nil, err
	}
	if stats.ItemInUse, err = count(&model.Item{}, "status = ? AND outbound_status = ?",
		model.ItemStatusNormal, model.OutboundStatusInStock); err != nil {
		return nil, err
	}
	if stats.ItemOutStock, err = count(&model.Item{}, "status = ? AND outbound_status = ?",
		model.ItemStatusNormal, model.OutboundStatusOutStock); err != nil {
		return nil, err
	}
	if stats.ItemDeprecated, err = count(&model.Item{}, "status = ?", model.ItemStatusDeprecated); err != nil {
		return nil, err
	}
	if stats.ItemClasses, err = count(&model.ItemClass{}, ""); err != nil {
		return nil, err
	}
	if stats.Containers, err = count(&model.Container{}, ""); err != nil {
		return nil, err
	}
	if stats.Labels, err = count(&model.Label{}, ""); err != nil {
		return nil, err
	}
	var memberCount int64
	if err = s.db.WithContext(ctx).Model(&model.WorkspaceMember{}).
		Where("workspace_id = ?", workspaceID).Count(&memberCount).Error; err != nil {
		return nil, err
	}
	stats.Members = memberCount + 1
	return stats, nil
}

// WorkspaceObjectKeys 返回军火库内所有对象存储 key。
func (s *Store) WorkspaceObjectKeys(ctx context.Context, workspaceID int64) ([]string, error) {
	keys := make([]string, 0)
	queries := []struct {
		model  any
		column string
	}{
		{&model.LabelIcon{}, "object_key"},
		{&model.ContainerIcon{}, "object_key"},
		{&model.ItemClass{}, "preview_key"},
		{&model.ItemClassAttachment{}, "object_key"},
		{&model.LabelTemplate{}, "background_key"},
	}
	for _, query := range queries {
		var values []string
		if err := s.db.WithContext(ctx).Model(query.model).
			Where("workspace_id = ? AND "+query.column+" <> ''", workspaceID).
			Pluck(query.column, &values).Error; err != nil {
			return nil, err
		}
		keys = append(keys, values...)
	}
	return keys, nil
}

// DeleteWorkspaceData 事务内删除军火库及其全部业务数据。
func (s *Store) DeleteWorkspaceData(ctx context.Context, workspaceID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		deletes := []struct {
			model any
		}{
			{&model.ItemLog{}},
			{&model.Item{}},
			{&model.ItemClassAttachment{}},
			{&model.ItemClassTag{}},
			{&model.ItemClass{}},
			{&model.ContainerIcon{}},
			{&model.Container{}},
			{&model.ContainerType{}},
			{&model.LabelIcon{}},
			{&model.Label{}},
			{&model.LabelType{}},
			{&model.LabelTemplate{}},
			{&model.WorkspaceInvite{}},
			{&model.WorkspaceMember{}},
		}
		for _, item := range deletes {
			if err := tx.Where("workspace_id = ?", workspaceID).Delete(item.model).Error; err != nil {
				return err
			}
		}
		return tx.Where("id = ?", workspaceID).Delete(&model.Workspace{}).Error
	})
}

// ---------- 成员 ----------

// MemberView 是成员列表项。
type MemberView struct {
	UserID      int64     `json:"user_id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	Role        string    `json:"role"`
	JoinedAt    time.Time `json:"joined_at"`
}

func (s *Store) Membership(ctx context.Context, wsID, userID int64) (*model.WorkspaceMember, error) {
	var m model.WorkspaceMember
	if err := s.db.WithContext(ctx).
		Where("workspace_id = ? AND user_id = ?", wsID, userID).
		First(&m).Error; err != nil {
		return nil, wrap(err)
	}
	return &m, nil
}

func (s *Store) MembershipsByUser(ctx context.Context, userID int64) ([]model.WorkspaceMember, error) {
	var list []model.WorkspaceMember
	err := s.db.WithContext(ctx).Where("user_id = ?", userID).Find(&list).Error
	return list, err
}

func (s *Store) MemberViews(ctx context.Context, wsID int64) ([]MemberView, error) {
	var rows []MemberView
	err := s.db.WithContext(ctx).
		Table("workspace_members AS wm").
		Select("wm.user_id, u.username, u.display_name, wm.role, wm.created_at AS joined_at").
		Joins("JOIN users AS u ON u.id = wm.user_id").
		Where("wm.workspace_id = ?", wsID).
		Order("wm.created_at ASC").
		Scan(&rows).Error
	return rows, err
}

func (s *Store) UpsertMember(ctx context.Context, wsID, userID int64, role string) error {
	now := time.Now().UTC()
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "workspace_id"}, {Name: "user_id"}},
		DoUpdates: clause.Assignments(map[string]any{
			"role":       role,
			"updated_at": now,
		}),
	}).Create(&model.WorkspaceMember{
		WorkspaceID: wsID,
		UserID:      userID,
		Role:        role,
		CreatedAt:   now,
		UpdatedAt:   now,
	}).Error
}

func (s *Store) DeleteMember(ctx context.Context, wsID, userID int64) error {
	return s.db.WithContext(ctx).
		Where("workspace_id = ? AND user_id = ?", wsID, userID).
		Delete(&model.WorkspaceMember{}).Error
}

// ---------- 邀请 ----------

// InviteView 是待加入邀请列表项。
type InviteView struct {
	Username  string    `json:"username"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
}

func (s *Store) InvitesByWorkspace(ctx context.Context, wsID int64) ([]InviteView, error) {
	var rows []InviteView
	err := s.db.WithContext(ctx).Model(&model.WorkspaceInvite{}).
		Select("username, role, created_at").
		Where("workspace_id = ?", wsID).
		Order("created_at ASC").Scan(&rows).Error
	return rows, err
}

func (s *Store) UpsertInvite(ctx context.Context, inv *model.WorkspaceInvite) error {
	now := time.Now().UTC()
	inv.CreatedAt = now
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "workspace_id"}, {Name: "username"}},
		DoUpdates: clause.Assignments(map[string]any{
			"role":            inv.Role,
			"invited_by_user": inv.InvitedByUser,
			"created_at":      now,
		}),
	}).Create(inv).Error
}

func (s *Store) BindInvites(ctx context.Context, username string, userID int64) error {
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var invites []model.WorkspaceInvite
		if err := tx.Where("username = ?", username).Find(&invites).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		for _, inv := range invites {
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "workspace_id"}, {Name: "user_id"}},
				DoUpdates: clause.Assignments(map[string]any{
					"role":       inv.Role,
					"updated_at": now,
				}),
			}).Create(&model.WorkspaceMember{
				WorkspaceID: inv.WorkspaceID,
				UserID:      userID,
				Role:        inv.Role,
				CreatedAt:   now,
				UpdatedAt:   now,
			}).Error; err != nil {
				return err
			}
			if err := tx.Where("id = ?", inv.ID).Delete(&model.WorkspaceInvite{}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
