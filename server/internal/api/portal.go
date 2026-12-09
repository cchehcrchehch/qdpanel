package api

import (
	"net/http"
	"strings"
	"time"

	"qdpanel/internal/auth"
	"qdpanel/internal/kvstore"
)

func (a *App) portalState() (enabled bool, entry string) {
	a.store.View(func(s *kvstore.State) {
		enabled = s.Settings.PortalEnabled
		entry = s.Settings.SecurityEntry
	})
	return
}

// handlePortalConfig 公开接口：门户是否为子账户入口
func (a *App) handlePortalConfig(w http.ResponseWriter, r *http.Request) {
	enabled, entry := a.portalState()
	ok(w, map[string]any{
		"enabled":       enabled,
		"has_entry":     entry != "",
		"login_enabled": enabled,
	})
}

type portalRegisterRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Note     string `json:"note"`
}

// handlePortalRegister 子账户自助注册（默认只读角色，需管理端开启门户）
func (a *App) handlePortalRegister(w http.ResponseWriter, r *http.Request) {
	enabled, entry := a.portalState()
	if !enabled || entry == "" {
		fail(w, http.StatusForbidden, "子账户门户未开启")
		return
	}
	var req portalRegisterRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	username := strings.TrimSpace(req.Username)
	if len(username) < 3 || len(username) > 32 {
		fail(w, http.StatusBadRequest, "用户名需 3-32 位")
		return
	}
	for _, ch := range username {
		if !(ch == '_' || ch == '-' || ch == '.' || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')) {
			fail(w, http.StatusBadRequest, "用户名仅支持字母、数字、下划线、中划线和点")
			return
		}
	}
	if len(req.Password) < 6 {
		fail(w, http.StatusBadRequest, "密码至少 6 位")
		return
	}
	var exists bool
	a.store.Update(func(s *kvstore.State) error {
		if _, found := s.Users[username]; found {
			exists = true
			return nil
		}
		s.Users[username] = &kvstore.User{
			Username:  username,
			Password:  auth.HashPassword(req.Password),
			Role:      "user",
			Note:      strings.TrimSpace(req.Note),
			CreatedAt: time.Now().Unix(),
		}
		return nil
	})
	if exists {
		fail(w, http.StatusConflict, "用户名已存在")
		return
	}
	item := a.createPairKey("注册:"+username, username)
	ok(w, map[string]any{"username": username, "role": "user", "pair_key": item.Key})
}
