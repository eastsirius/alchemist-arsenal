package service

import (
	"context"
	"errors"
	"strings"
	"time"
	"unicode/utf8"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/auth"
	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

// CreateLocalUserInput 是创建本地账号的输入。
type CreateLocalUserInput struct {
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

// UpdateLocalUserInput 是修改本地账号的输入。
type UpdateLocalUserInput struct {
	DisplayName *string `json:"display_name"`
	Password    *string `json:"password"`
	IsDisabled  *bool   `json:"is_disabled"`
}

func (s *Service) requireLocalAdmin(user *model.User) error {
	if s.cfg.AppMode != config.ModeStandalone {
		return apperr.StandaloneOnly
	}
	if user == nil || !user.IsPlatformAdmin {
		return apperr.NotAdmin
	}
	return nil
}

// ListLocalUsers 返回本地账号列表（仅 B/S 管理员）。
func (s *Service) ListLocalUsers(ctx context.Context, user *model.User) ([]model.User, error) {
	if err := s.requireLocalAdmin(user); err != nil {
		return nil, err
	}
	return s.store.ListLocalUsers(ctx)
}

// CreateLocalUser 创建本地账号（仅 B/S 管理员）。
func (s *Service) CreateLocalUser(ctx context.Context, user *model.User, in CreateLocalUserInput) (*model.User, error) {
	if err := s.requireLocalAdmin(user); err != nil {
		return nil, err
	}
	in.Username = strings.TrimSpace(in.Username)
	if err := validateUsername(in.Username); err != nil {
		return nil, err
	}
	if err := validatePassword(in.Password); err != nil {
		return nil, err
	}
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if in.DisplayName == "" {
		in.DisplayName = in.Username
	}
	if utf8.RuneCountInString(in.DisplayName) > maxDisplayNameLength {
		return nil, apperr.NameTooLong
	}
	if existing, err := s.store.UserByUsername(ctx, model.AuthSourceLocal, in.Username); err == nil && existing != nil {
		return nil, apperr.UsernameExists
	} else if err != nil && !errors.Is(err, store.ErrNotFound) {
		return nil, err
	}
	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, err
	}
	u := &model.User{
		AuthSource:   model.AuthSourceLocal,
		Username:     in.Username,
		DisplayName:  in.DisplayName,
		PasswordHash: hash,
	}
	if err := s.store.CreateUser(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// UpdateLocalUser 修改本地账号（仅 B/S 管理员）。
func (s *Service) UpdateLocalUser(ctx context.Context, user *model.User, targetID int64, in UpdateLocalUserInput) (*model.User, error) {
	if err := s.requireLocalAdmin(user); err != nil {
		return nil, err
	}
	target, err := s.store.UserByID(ctx, targetID)
	if errors.Is(err, store.ErrNotFound) || (err == nil && target.AuthSource != model.AuthSourceLocal) {
		return nil, apperr.UserNotFound
	}
	if err != nil {
		return nil, err
	}

	if in.DisplayName != nil {
		name := strings.TrimSpace(*in.DisplayName)
		if name == "" {
			name = target.Username
		}
		if utf8.RuneCountInString(name) > maxDisplayNameLength {
			return nil, apperr.NameTooLong
		}
		target.DisplayName = name
	}
	if in.Password != nil && *in.Password != "" {
		if err := validatePassword(*in.Password); err != nil {
			return nil, err
		}
		hash, err := auth.HashPassword(*in.Password)
		if err != nil {
			return nil, err
		}
		target.PasswordHash = hash
	}
	if in.IsDisabled != nil {
		if target.Username == "admin" && *in.IsDisabled {
			return nil, apperr.AdminCannotDisable
		}
		target.IsDisabled = *in.IsDisabled
	}
	if err := s.store.SaveUser(ctx, target); err != nil {
		return nil, err
	}
	return target, nil
}

// TouchLogin 更新登录时间。
func (s *Service) TouchLogin(ctx context.Context, user *model.User) {
	now := time.Now().UTC()
	user.LastLoginAt = &now
	_ = s.store.SaveUser(ctx, user)
}
