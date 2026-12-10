package httpapi

import (
	"log/slog"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
	bizI18n "gitee.com/eastsirius/alchemist-arsenal/internal/i18n"
	"gitee.com/eastsirius/alchemist-arsenal/internal/service"
)

// New 创建 HTTP 路由。
func New(cfg config.Config, svc *service.Service, i18nSvc *bizI18n.Service, log *slog.Logger) *gin.Engine {
	h := &Handler{
		cfg:     cfg,
		svc:     svc,
		i18n:    i18nSvc,
		log:     log,
		limiter: newLoginLimiter(),
	}

	r := gin.New()
	_ = r.SetTrustedProxies(nil)
	r.Use(gin.Recovery(), requestLogger(log), h.localeMiddleware())

	for _, prefix := range []string{"", GatewayPrefix} {
		api := r.Group(prefix + "/api/v1")
		api.GET("/system/public-info", h.publicInfo)
		api.POST("/setup/admin", h.setupAdmin)
		api.POST("/auth/login", h.login)

		authed := api.Group("")
		authed.Use(h.authMiddleware())
		if cfg.AppMode == config.ModeStandalone {
			authed.Use(h.csrfMiddleware())
		}
		authed.GET("/me", h.me)
		authed.POST("/auth/logout", h.logout)
		authed.POST("/auth/password", h.changePassword)
		authed.POST("/system/super-admin-mode", h.setSuperAdminMode)

		authed.GET("/workspaces", h.listWorkspaces)
		authed.POST("/workspaces", h.createWorkspace)
		authed.GET("/workspaces/:id", h.getWorkspace)
		authed.PATCH("/workspaces/:id", h.updateWorkspace)
		authed.POST("/workspaces/:id/transfer", h.transferWorkspace)
		authed.GET("/workspaces/:id/members", h.listMembers)
		authed.POST("/workspaces/:id/members", h.addMember)
		authed.PATCH("/workspaces/:id/members/:userId", h.updateMemberRole)
		authed.DELETE("/workspaces/:id/members/:userId", h.removeMember)

		authed.GET("/admin/users", h.listLocalUsers)
		authed.POST("/admin/users", h.createLocalUser)
		authed.PATCH("/admin/users/:id", h.updateLocalUser)

		r.GET(prefix+"/healthz", h.health)
	}

	r.NoRoute(h.serveStatic)
	return r
}
