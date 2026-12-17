package app

import (
	"log/slog"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
	"gitee.com/eastsirius/alchemist-arsenal/internal/database"
	"gitee.com/eastsirius/alchemist-arsenal/internal/httpapi"
	bizI18n "gitee.com/eastsirius/alchemist-arsenal/internal/i18n"
	"gitee.com/eastsirius/alchemist-arsenal/internal/migrations"
	"gitee.com/eastsirius/alchemist-arsenal/internal/objectstore"
	"gitee.com/eastsirius/alchemist-arsenal/internal/service"
	"gitee.com/eastsirius/alchemist-arsenal/internal/store"
)

// App 聚合应用运行时依赖。
type App struct {
	Config  config.Config
	DB      *gorm.DB
	Router  *gin.Engine
	Service *service.Service
	Storage objectstore.Store
}

// New 构建应用（数据库、迁移、对象存储、路由）。
func New(cfg config.Config, log *slog.Logger) (*App, error) {
	db, err := database.Open(cfg)
	if err != nil {
		return nil, err
	}
	if err := migrations.Run(cfg); err != nil {
		_ = database.Close(db)
		return nil, err
	}
	i18nSvc, err := bizI18n.New(cfg.I18nDefault)
	if err != nil {
		_ = database.Close(db)
		return nil, err
	}
	storage, err := objectstore.New(cfg)
	if err != nil {
		_ = database.Close(db)
		return nil, err
	}
	svc := service.New(store.New(db), cfg, i18nSvc, storage, log)
	router := httpapi.New(cfg, svc, i18nSvc, log)
	return &App{Config: cfg, DB: db, Router: router, Service: svc, Storage: storage}, nil
}

// Close 释放资源。
func (a *App) Close() error {
	if a.DB == nil {
		return nil
	}
	return database.Close(a.DB)
}
