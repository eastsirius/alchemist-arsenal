package service

import (
	"context"
	"log/slog"
	"path/filepath"
	"sync"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
	bizI18n "gitee.com/eastsirius/alchemist-arsenal/internal/i18n"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/objectstore"
	"gitee.com/eastsirius/alchemist-arsenal/internal/permission"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

// SuperAdminState 是仅存于内存的超级管理员模式开关。
type SuperAdminState struct {
	mu      sync.RWMutex
	enabled bool
}

func (s *SuperAdminState) Enabled() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.enabled
}

func (s *SuperAdminState) Set(v bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.enabled = v
}

// Service 聚合业务逻辑。
type Service struct {
	store      *store.Store
	cfg        config.Config
	i18n       *bizI18n.Service
	storage    objectstore.Store
	super      SuperAdminState
	locks      sync.Map // userID -> *sync.Mutex
	smartTasks *smartParseTaskManager
	log        *slog.Logger
}

// New 创建业务服务。
func New(st *store.Store, cfg config.Config, i18nSvc *bizI18n.Service, storage objectstore.Store, log *slog.Logger) *Service {
	if log == nil {
		log = slog.Default()
	}
	return &Service{
		store:      st,
		cfg:        cfg,
		i18n:       i18nSvc,
		storage:    storage,
		smartTasks: newSmartParseTaskManager(filepath.Join(cfg.DataDir, "tmp", "smart-parse")),
		log:        log,
	}
}

// Store 返回数据访问对象。
func (s *Service) Store() *store.Store { return s.store }

// Storage 返回对象存储。
func (s *Service) Storage() objectstore.Store { return s.storage }

// I18n 返回国际化服务。
func (s *Service) I18n() *bizI18n.Service { return s.i18n }

// Config 返回配置。
func (s *Service) Config() config.Config { return s.cfg }

// SuperAdminEnabled 返回超管模式状态。
func (s *Service) SuperAdminEnabled() bool { return s.super.Enabled() }

// CanToggleSuperAdmin 判断用户是否可操作超管开关（绑定用户名 admin）。
func (s *Service) CanToggleSuperAdmin(user *model.User) bool {
	return user != nil && user.Username == "admin" && user.IsPlatformAdmin
}

// IsSuper 判断用户当前是否拥有超级管理员权限。
func (s *Service) IsSuper(user *model.User) bool {
	return s.super.Enabled() && s.CanToggleSuperAdmin(user)
}

func (s *Service) effectiveRole(ctx context.Context, user *model.User, ws *model.Workspace) (string, error) {
	memberRole := ""
	m, err := s.store.Membership(ctx, ws.ID, user.ID)
	if err == nil {
		memberRole = m.Role
	} else if err != store.ErrNotFound {
		return "", err
	}
	return permission.Effective(user.ID, ws.OwnerID, ws.GlobalRole, memberRole, s.IsSuper(user)), nil
}

func (s *Service) lockFor(userID int64) *sync.Mutex {
	mu, _ := s.locks.LoadOrStore(userID, &sync.Mutex{})
	return mu.(*sync.Mutex)
}
