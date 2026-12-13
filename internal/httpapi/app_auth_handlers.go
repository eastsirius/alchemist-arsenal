package httpapi

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"gitee.com/eastsirius/alchemist-arsenal/internal/apperr"
)

// appLogin 使用本地账号换取 APP 令牌。
func (h *Handler) appLogin(c *gin.Context) {
	key := c.ClientIP()
	if h.limiter.blocked(key) {
		h.abort(c, apperr.RateLimited)
		return
	}
	var req struct {
		Username   string `json:"username"`
		Password   string `json:"password"`
		DeviceName string `json:"device_name"`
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

	token, expiresAt, err := h.svc.NewAppSession(
		c.Request.Context(),
		user,
		c.ClientIP(),
		c.Request.UserAgent(),
		req.DeviceName,
	)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"expires_at": expiresAt,
		"me":         h.meView(user),
	})
}

// appRefresh 轮换当前 APP 令牌。
func (h *Handler) appRefresh(c *gin.Context) {
	p := currentPrincipal(c)
	if p == nil || p.Session == nil || p.AuthMode != AuthModeBearer {
		h.abort(c, apperr.Unauthorized)
		return
	}
	token, expiresAt, err := h.svc.RotateAppSession(
		c.Request.Context(),
		p.User,
		p.Session,
		c.ClientIP(),
		c.Request.UserAgent(),
	)
	if err != nil {
		h.respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"token":      token,
		"expires_at": expiresAt,
	})
}

// appLogout 注销当前 APP 令牌。
func (h *Handler) appLogout(c *gin.Context) {
	p := currentPrincipal(c)
	if p == nil {
		h.abort(c, apperr.Unauthorized)
		return
	}
	if err := h.svc.Logout(c.Request.Context(), p.TokenHash); err != nil {
		h.respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}
