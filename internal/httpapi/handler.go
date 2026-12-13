package httpapi

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
	"gitee.com/eastsirius/alchemist-arsenal/internal/model"
)

func (h *Handler) publicInfo(c *gin.Context) {
	required, err := h.svc.SetupRequired(c.Request.Context())
	if err != nil {
		h.respondError(c, err)
		return
	}
	authSource := model.AuthSourceLocal
	if h.cfg.AppMode == config.ModeFnOS {
		authSource = model.AuthSourceFnOS
	}
	downloadURL := ""
	if h.cfg.AppAPKPath != "" {
		if _, err := os.Stat(h.cfg.AppAPKPath); err == nil {
			downloadURL = "downloads/alchemist-arsenal.apk"
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"app":              "alchemist-arsenal",
		"server_name":      h.cfg.ServerName,
		"app_download_url": downloadURL,
		"version":          h.cfg.Version,
		"mode":             h.cfg.AppMode,
		"auth_source":      authSource,
		"app_auth":         h.cfg.AppMode == config.ModeStandalone,
		"setup_required":   required,
		"locales":          h.i18n.Supported(),
		"default_locale":   h.i18n.Default(),
		"storage": gin.H{
			"database":     h.cfg.DBDriver,
			"object_store": h.cfg.ObjectStore,
		},
	})
}

func (h *Handler) setupAdmin(c *gin.Context) {
	var req struct {
		Password    string `json:"password"`
		DisplayName string `json:"display_name"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	user, err := h.svc.SetupAdmin(c.Request.Context(), req.Password, req.DisplayName)
	if err != nil {
		h.respondError(c, err)
		return
	}
	if err := h.startSession(c, user); err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.meView(user))
}

func (h *Handler) login(c *gin.Context) {
	key := c.ClientIP()
	if h.limiter.blocked(key) {
		h.abort(c, apperr.RateLimited)
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	user, err := h.svc.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		h.limiter.fail(key)
		h.respondError(c, err)
		return
	}
	h.limiter.reset(key)
	if err := h.startSession(c, user); err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.meView(user))
}

func (h *Handler) logout(c *gin.Context) {
	p := currentPrincipal(c)
	if p != nil {
		_ = h.svc.Logout(c.Request.Context(), p.TokenHash)
	}
	h.clearSessionCookies(c)
	c.Status(http.StatusNoContent)
}

func (h *Handler) changePassword(c *gin.Context) {
	var req struct {
		OldPassword string `json:"old_password"`
		NewPassword string `json:"new_password"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	p := currentPrincipal(c)
	if p == nil {
		h.abort(c, apperr.Unauthorized)
		return
	}
	if err := h.svc.ChangePassword(c.Request.Context(), p.User.ID, req.OldPassword, req.NewPassword, p.TokenHash); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	user := currentUser(c)
	if user == nil {
		h.abort(c, apperr.Unauthorized)
		return
	}
	if _, _, err := h.svc.EnsurePersonalWorkspace(c.Request.Context(), user, locale(c)); err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, h.meView(user))
}

func (h *Handler) setSuperAdminMode(c *gin.Context) {
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		h.abort(c, apperr.InvalidRequest)
		return
	}
	user := currentUser(c)
	if user == nil {
		h.abort(c, apperr.Unauthorized)
		return
	}
	if err := h.svc.SetSuperAdminMode(user, req.Enabled); err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"enabled": h.svc.SuperAdminEnabled()})
}

func (h *Handler) downloadApp(c *gin.Context) {
	if h.cfg.AppAPKPath == "" {
		h.abort(c, apperr.NotFound)
		return
	}
	if _, err := os.Stat(h.cfg.AppAPKPath); err != nil {
		h.abort(c, apperr.NotFound)
		return
	}
	c.Header("Content-Disposition", `attachment; filename="alchemist-arsenal.apk"`)
	c.Header("Content-Type", "application/vnd.android.package-archive")
	c.File(h.cfg.AppAPKPath)
}

func (h *Handler) health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok", "version": h.cfg.Version})
}

func (h *Handler) meView(user *model.User) gin.H {
	return gin.H{
		"user":                   user,
		"super_admin_mode":       h.svc.SuperAdminEnabled(),
		"can_toggle_super_admin": h.svc.CanToggleSuperAdmin(user),
	}
}

func (h *Handler) startSession(c *gin.Context, user *model.User) error {
	token, csrf, err := h.svc.NewSession(c.Request.Context(), user, c.ClientIP(), c.Request.UserAgent())
	if err != nil {
		return err
	}
	h.setSessionCookies(c, token, csrf)
	return nil
}
