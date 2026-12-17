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
	r.Use(gin.Recovery(), requestLogger(log), h.localeMiddleware(), h.corsMiddleware())

	for _, prefix := range []string{"", GatewayPrefix} {
		api := r.Group(prefix + "/api/v1")
		api.GET("/system/public-info", h.publicInfo)
		api.POST("/setup/admin", h.setupAdmin)
		api.POST("/auth/login", h.login)
		if cfg.AppMode == config.ModeStandalone {
			api.POST("/auth/app/login", h.appLogin)
		}

		authed := api.Group("")
		authed.Use(h.authMiddleware())
		if cfg.AppMode == config.ModeStandalone {
			authed.Use(h.csrfMiddleware())
			authed.POST("/auth/app/refresh", h.appRefresh)
			authed.POST("/auth/app/logout", h.appLogout)
		}
		authed.GET("/me", h.me)
		authed.POST("/auth/logout", h.logout)
		authed.POST("/auth/password", h.changePassword)
		authed.POST("/system/super-admin-mode", h.setSuperAdminMode)

		authed.GET("/workspaces", h.listWorkspaces)
		authed.POST("/workspaces", h.createWorkspace)
		authed.GET("/workspaces/:id", h.getWorkspace)
		authed.GET("/workspaces/:id/stats", h.workspaceStats)
		authed.PATCH("/workspaces/:id", h.updateWorkspace)
		authed.POST("/workspaces/:id/transfer", h.transferWorkspace)
		authed.DELETE("/workspaces/:id", h.deleteWorkspace)
		authed.GET("/workspaces/:id/members", h.listMembers)
		authed.POST("/workspaces/:id/members", h.addMember)
		authed.PATCH("/workspaces/:id/members/:userId", h.updateMemberRole)
		authed.DELETE("/workspaces/:id/members/:userId", h.removeMember)

		authed.GET("/admin/users", h.listLocalUsers)
		authed.POST("/admin/users", h.createLocalUser)
		authed.PATCH("/admin/users/:id", h.updateLocalUser)

		authed.GET("/admin/llm-settings", h.getLLMSettings)
		authed.PUT("/admin/llm-settings", h.updateLLMSettings)
		authed.POST("/admin/llm-settings/test", h.testLLMSettings)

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

		authed.GET("/workspaces/:id/label-templates", h.listLabelTemplates)
		authed.POST("/workspaces/:id/label-templates", h.createLabelTemplate)
		authed.GET("/workspaces/:id/label-templates/:templateId", h.getLabelTemplate)
		authed.PATCH("/workspaces/:id/label-templates/:templateId", h.updateLabelTemplate)
		authed.DELETE("/workspaces/:id/label-templates/:templateId", h.deleteLabelTemplate)
		authed.POST("/workspaces/:id/label-templates/:templateId/background", h.uploadLabelTemplateBackground)
		authed.GET("/workspaces/:id/label-templates/:templateId/background", h.getLabelTemplateBackground)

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

		authed.GET("/workspaces/:id/item-classes", h.listItemClasses)
		authed.POST("/workspaces/:id/item-classes", h.createItemClass)
		authed.GET("/workspaces/:id/item-classes/:classId", h.getItemClass)
		authed.PATCH("/workspaces/:id/item-classes/:classId", h.updateItemClass)
		authed.POST("/workspaces/:id/item-classes/:classId/deprecate", h.deprecateItemClass)
		authed.POST("/workspaces/:id/item-classes/:classId/restore", h.restoreItemClass)
		authed.POST("/workspaces/:id/item-classes/:classId/preview", h.uploadItemClassPreview)
		authed.GET("/workspaces/:id/item-classes/:classId/preview", h.getItemClassPreview)
		authed.DELETE("/workspaces/:id/item-classes/:classId/preview", h.deleteItemClassPreview)
		authed.GET("/workspaces/:id/item-classes/:classId/attachments", h.listItemClassAttachments)
		authed.POST("/workspaces/:id/item-classes/:classId/attachments", h.uploadItemClassAttachment)
		authed.POST("/workspaces/:id/item-classes/:classId/attachments/reference", h.addItemClassReferenceAttachment)
		authed.GET("/workspaces/:id/item-classes/:classId/attachments/:attachmentId/content", h.getItemClassAttachmentContent)
		authed.DELETE("/workspaces/:id/item-classes/:classId/attachments/:attachmentId", h.deleteItemClassAttachment)
		authed.GET("/workspaces/:id/item-classes/:classId/logs", h.itemClassLogs)

		authed.GET("/workspaces/:id/items", h.listItems)
		authed.POST("/workspaces/:id/items", h.createItems)
		authed.POST("/workspaces/:id/items/with-class", h.createItemsWithClass)
		authed.POST("/workspaces/:id/smart-item-classes/parse", h.parseSmartItemClass)
		authed.POST("/workspaces/:id/smart-item-classes/parse-tasks", h.createSmartItemClassTask)
		authed.GET("/workspaces/:id/smart-item-classes/parse-tasks/:taskId", h.getSmartItemClassTask)
		authed.DELETE("/workspaces/:id/smart-item-classes/parse-tasks/:taskId", h.cancelSmartItemClassTask)
		authed.GET("/workspaces/:id/items/:itemId", h.getItem)
		authed.PATCH("/workspaces/:id/items/:itemId", h.updateItem)
		authed.POST("/workspaces/:id/items/:itemId/stock-in", h.stockInItem)
		authed.POST("/workspaces/:id/items/:itemId/stock-out", h.stockOutItem)
		authed.POST("/workspaces/:id/items/:itemId/attach", h.attachItem)
		authed.POST("/workspaces/:id/items/:itemId/detach", h.detachItem)
		authed.POST("/workspaces/:id/items/:itemId/deprecate", h.deprecateItem)
		authed.POST("/workspaces/:id/items/:itemId/restore", h.restoreItem)
		authed.GET("/workspaces/:id/items/:itemId/logs", h.itemLogs)

		r.GET(prefix+"/healthz", h.health)
	}

	r.NoRoute(h.serveStatic)
	return r
}
