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

		authed.GET("/system/label-icons", h.builtinLabelIcons)

		authed.GET("/workspaces/:id/label-types", h.listLabelTypes)
		authed.POST("/workspaces/:id/label-types", h.createLabelType)
		authed.PATCH("/workspaces/:id/label-types/:typeId", h.updateLabelType)
		authed.DELETE("/workspaces/:id/label-types/:typeId", h.deleteLabelType)
		authed.GET("/workspaces/:id/label-types/:typeId/labels", h.labelTree)
		authed.POST("/workspaces/:id/label-types/:typeId/labels", h.createLabel)
		authed.PATCH("/workspaces/:id/label-types/:typeId/labels/:labelId", h.updateLabel)
		authed.DELETE("/workspaces/:id/label-types/:typeId/labels/:labelId", h.deleteLabel)

		authed.GET("/workspaces/:id/label-icons", h.listLabelIcons)
		authed.POST("/workspaces/:id/label-icons", h.uploadLabelIcon)
		authed.GET("/workspaces/:id/label-icons/:iconId", h.getLabelIcon)
		authed.DELETE("/workspaces/:id/label-icons/:iconId", h.deleteLabelIcon)

		authed.GET("/system/container-icons", h.builtinContainerIcons)

		authed.GET("/workspaces/:id/container-types", h.listContainerTypes)
		authed.POST("/workspaces/:id/container-types", h.createContainerType)
		authed.PATCH("/workspaces/:id/container-types/:typeId", h.updateContainerType)
		authed.DELETE("/workspaces/:id/container-types/:typeId", h.deleteContainerType)

		authed.GET("/workspaces/:id/containers", h.containerTree)
		authed.POST("/workspaces/:id/containers", h.createContainer)
		authed.PATCH("/workspaces/:id/containers/:containerId", h.updateContainer)
		authed.POST("/workspaces/:id/containers/:containerId/move", h.moveContainer)
		authed.DELETE("/workspaces/:id/containers/:containerId", h.deleteContainer)

		authed.GET("/workspaces/:id/container-icons", h.listContainerIcons)
		authed.POST("/workspaces/:id/container-icons", h.uploadContainerIcon)
		authed.GET("/workspaces/:id/container-icons/:iconId", h.getContainerIcon)
		authed.DELETE("/workspaces/:id/container-icons/:iconId", h.deleteContainerIcon)

		r.GET(prefix+"/healthz", h.health)
	}

	r.NoRoute(h.serveStatic)
	return r
}
