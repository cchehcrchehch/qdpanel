package api

import (
	"net"
	"net/http"
	"regexp"
	"strings"
	"time"

	"qdpanel/internal/auth"
	"qdpanel/internal/kvstore"
)

var entryPattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{4,32}$`)

func (a *App) jwtSecret() []byte {
	var secret string
	a.store.View(func(s *kvstore.State) { secret = s.JWTSecret })
	return []byte(secret)
}

func bearerToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
	}
	return strings.TrimSpace(r.URL.Query().Get("token"))
}

func (a *App) requireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			fail(w, http.StatusUnauthorized, "未登录")
			return
		}
		claims, err := auth.VerifyJWT(a.jwtSecret(), token)
		if err != nil {
			fail(w, http.StatusUnauthorized, "登录已失效，请重新登录")
			return
		}
		r.Header.Set("X-Qd-User", claims.Sub)
		r.Header.Set("X-Qd-Role", claims.Role)
		next(w, r)
	}
}

// requireAdmin 仅管理员可用
func (a *App) requireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Qd-Role") != "admin" {
			fail(w, http.StatusForbidden, "需要管理员权限")
			return
		}
		next(w, r)
	})
}

// requireOperator 管理员与运维可用，只读账户被拒绝
func (a *App) requireOperator(next http.HandlerFunc) http.HandlerFunc {
	return a.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		role := normalizeRole(r.Header.Get("X-Qd-Role"))
		if role != "admin" && role != "user" {
			fail(w, http.StatusForbidden, "当前账户无权执行该操作")
			return
		}
		next(w, r)
	})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	PairKey  string `json:"pair_key"`
}

func normalizeRole(role string) string {
	switch role {
	case "admin":
		return "admin"
	case "operator", "viewer", "user", "":
		return "user"
	}
	return "user"
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	ip := clientIP(r)
	if a.login.blocked(ip) {
		fail(w, http.StatusTooManyRequests, "登录失败次数过多，请 5 分钟后再试")
		return
	}
	var user *kvstore.User
	a.store.View(func(s *kvstore.State) {
		if u, ok := s.Users[req.Username]; ok {
			cp := *u
			user = &cp
		}
	})
	if user == nil || !auth.VerifyPassword(req.Password, user.Password) {
		a.login.failure(ip)
		fail(w, http.StatusUnauthorized, "用户名或密码错误")
		return
	}
	if user.Disabled {
		fail(w, http.StatusForbidden, "该账户已被禁用，请联系管理员")
		return
	}
	a.login.reset(ip)
	now := time.Now().Unix()
	role := normalizeRole(user.Role)
	a.store.Update(func(s *kvstore.State) error {
		if u, ok := s.Users[req.Username]; ok {
			u.LastLogin = now
			u.Role = role
		}
		return nil
	})
	token := auth.SignJWT(a.jwtSecret(), auth.Claims{Sub: user.Username, Role: role})
	ok(w, map[string]any{
		"token": token,
		"user":  map[string]any{"username": user.Username, "role": role, "last_login": now},
	})
}

func (a *App) handleRegister(w http.ResponseWriter, r *http.Request) {
	if a.mode != "user" {
		fail(w, http.StatusBadRequest, "注册仅在子面板开放")
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		PairKey  string `json:"pair_key"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	username := strings.TrimSpace(req.Username)
	if !usernameFormat.MatchString(username) {
		fail(w, http.StatusBadRequest, "用户名需 3-32 位字母、数字、下划线、中划线或点")
		return
	}
	if len(req.Password) < 6 {
		fail(w, http.StatusBadRequest, "密码至少 6 位")
		return
	}
	if strings.TrimSpace(req.PairKey) == "" {
		fail(w, http.StatusBadRequest, "请填写认证密钥")
		return
	}
	if err := a.verifyWithMaster(req.PairKey); err != nil {
		fail(w, http.StatusUnauthorized, err.Error())
		return
	}
	var exists bool
	a.store.Update(func(s *kvstore.State) error {
		if _, found := s.Users[username]; found {
			exists = true
			return nil
		}
		s.Users[username] = &kvstore.User{
			Username: username, Password: auth.HashPassword(req.Password),
			Role: "user", CreatedAt: time.Now().Unix(),
		}
		return nil
	})
	if exists {
		fail(w, http.StatusConflict, "用户名已存在")
		return
	}
	ok(w, map[string]any{"username": username, "role": "user"})
}

func (a *App) handleLogout(w http.ResponseWriter, r *http.Request) {
	ok(w, nil)
}

func (a *App) handleMe(w http.ResponseWriter, r *http.Request) {
	username := r.Header.Get("X-Qd-User")
	var user kvstore.User
	a.store.View(func(s *kvstore.State) {
		if u, ok := s.Users[username]; ok {
			user = *u
		}
	})
	var entry string
	a.store.View(func(s *kvstore.State) { entry = s.Settings.SecurityEntry })
	role := normalizeRole(user.Role)
	ok(w, map[string]any{
		"username":       user.Username,
		"role":           role,
		"note":           user.Note,
		"pools":          user.Pools,
		"quota":          user.Quota,
		"last_login":     user.LastLogin,
		"security_entry": entry,
		"version":        Version,
	})
}

type passwordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

func (a *App) handleChangePassword(w http.ResponseWriter, r *http.Request) {
	var req passwordRequest
	if err := decode(r, &req); err != nil || req.NewPassword == "" {
		fail(w, http.StatusBadRequest, "参数不完整")
		return
	}
	if len(req.NewPassword) < 6 {
		fail(w, http.StatusBadRequest, "新密码至少 6 位")
		return
	}
	username := r.Header.Get("X-Qd-User")
	var okOld bool
	a.store.View(func(s *kvstore.State) {
		if u, exists := s.Users[username]; exists {
			okOld = auth.VerifyPassword(req.OldPassword, u.Password)
		}
	})
	if !okOld {
		fail(w, http.StatusBadRequest, "原密码错误")
		return
	}
	a.store.Update(func(s *kvstore.State) error {
		if u, exists := s.Users[username]; exists {
			u.Password = auth.HashPassword(req.NewPassword)
		}
		return nil
	})
	ok(w, nil)
}

type settingsView struct {
	kvstore.Setting
	HasAIKey bool `json:"has_ai_key"`
}

func (a *App) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	var s kvstore.Setting
	a.store.View(func(st *kvstore.State) { s = st.Settings })
	view := settingsView{Setting: s, HasAIKey: s.AIAPIKey != ""}
	view.Setting.AIAPIKey = ""
	ok(w, view)
}

type settingsRequest struct {
	kvstore.Setting
	NewEntry string `json:"new_entry"`
}

func (a *App) handleUpdateSettings(w http.ResponseWriter, r *http.Request) {
	var req settingsRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.NewEntry != "" && !entryPattern.MatchString(req.NewEntry) {
		fail(w, http.StatusBadRequest, "安全入口仅支持 4-32 位字母、数字、下划线和中划线")
		return
	}
	if req.PortalEnabled {
		var hasEntry bool
		a.store.View(func(st *kvstore.State) {
			hasEntry = st.Settings.SecurityEntry != "" || req.NewEntry != ""
		})
		if !hasEntry {
			fail(w, http.StatusBadRequest, "开启子账户门户前请先设置安全入口")
			return
		}
	}
	err := a.store.Update(func(st *kvstore.State) error {
		if req.NewEntry != "" {
			st.Settings.SecurityEntry = req.NewEntry
		}
		if req.PanelTitle != "" {
			st.Settings.PanelTitle = req.PanelTitle
		}
		if req.Theme != "" {
			st.Settings.Theme = req.Theme
		}
		if req.Language != "" {
			st.Settings.Language = req.Language
		}
		st.Settings.AutoStart = req.AutoStart
		st.Settings.Developer = req.Developer
		st.Settings.ProMode = req.ProMode
		st.Settings.PortalEnabled = req.PortalEnabled && st.Settings.SecurityEntry != ""
		if req.MonitorDays > 0 {
			st.Settings.MonitorDays = req.MonitorDays
		}
		if req.SSHPort > 0 {
			st.Settings.SSHPort = req.SSHPort
		}
		if req.TimeZone != "" {
			st.Settings.TimeZone = req.TimeZone
		}
		st.Settings.AIEnabled = req.AIEnabled
		if req.AIBaseURL != "" {
			st.Settings.AIBaseURL = strings.TrimRight(req.AIBaseURL, "/")
		}
		if req.AIModel != "" {
			st.Settings.AIModel = req.AIModel
		}
		st.Settings.AISystemPrompt = req.AISystemPrompt
		if req.AIAPIKey != "" {
			st.Settings.AIAPIKey = req.AIAPIKey
		}
		return nil
	})
	if err != nil {
		fail(w, http.StatusInternalServerError, "保存失败")
		return
	}
	a.handleGetSettings(w, r)
}

func (a *App) handleUsers(w http.ResponseWriter, r *http.Request) {
	type userView struct {
		Username  string        `json:"username"`
		Role      string        `json:"role"`
		Note      string        `json:"note"`
		Disabled  bool          `json:"disabled"`
		Pools     []string      `json:"pools"`
		Quota     kvstore.Quota `json:"quota"`
		CreatedAt int64         `json:"created_at"`
		LastLogin int64         `json:"last_login"`
	}
	var list []userView
	a.store.View(func(s *kvstore.State) {
		for _, u := range s.Users {
			list = append(list, userView{
				Username: u.Username, Role: normalizeRole(u.Role), Note: u.Note, Disabled: u.Disabled,
				Pools: u.Pools, Quota: u.Quota, CreatedAt: u.CreatedAt, LastLogin: u.LastLogin,
			})
		}
	})
	ok(w, list)
}

type createUserRequest struct {
	Username string        `json:"username"`
	Password string        `json:"password"`
	Role     string        `json:"role"`
	Note     string        `json:"note"`
	Pools    []string      `json:"pools"`
	Quota    kvstore.Quota `json:"quota"`
}

func (a *App) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if len(req.Username) < 3 || len(req.Password) < 6 {
		fail(w, http.StatusBadRequest, "用户名至少 3 位，密码至少 6 位")
		return
	}
	if req.Role == "" {
		req.Role = "user"
	}
	req.Role = normalizeRole(req.Role)
	var exists bool
	a.store.Update(func(s *kvstore.State) error {
		if _, found := s.Users[req.Username]; found {
			exists = true
			return nil
		}
		s.Users[req.Username] = &kvstore.User{
			Username: req.Username, Password: auth.HashPassword(req.Password),
			Role: req.Role, Note: req.Note, Pools: req.Pools, Quota: req.Quota, CreatedAt: time.Now().Unix(),
		}
		return nil
	})
	if exists {
		fail(w, http.StatusConflict, "用户已存在")
		return
	}
	ok(w, nil)
}

type updateUserRequest struct {
	Password string          `json:"password"`
	Role     string          `json:"role"`
	Note     *string         `json:"note"`
	Disabled *bool           `json:"disabled"`
	Pools    *[]string       `json:"pools"`
	Quota    *kvstore.Quota  `json:"quota"`
}

func (a *App) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	var req updateUserRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.Password != "" && len(req.Password) < 6 {
		fail(w, http.StatusBadRequest, "密码至少 6 位")
		return
	}
	if req.Role != "" && req.Role != "admin" && req.Role != "user" && req.Role != "operator" && req.Role != "viewer" {
		fail(w, http.StatusBadRequest, "角色仅支持 admin / user")
		return
	}
	current := r.Header.Get("X-Qd-User")
	if name == current && req.Disabled != nil && *req.Disabled {
		fail(w, http.StatusBadRequest, "不能禁用当前登录账户")
		return
	}
	if name == current && req.Role != "" && normalizeRole(req.Role) != "admin" {
		fail(w, http.StatusBadRequest, "不能降低当前登录账户的管理员角色")
		return
	}
	var missing bool
	a.store.Update(func(s *kvstore.State) error {
		u, exists := s.Users[name]
		if !exists {
			missing = true
			return nil
		}
		if req.Password != "" {
			u.Password = auth.HashPassword(req.Password)
		}
		if req.Role != "" {
			u.Role = normalizeRole(req.Role)
		}
		if req.Note != nil {
			u.Note = *req.Note
		}
		if req.Disabled != nil {
			u.Disabled = *req.Disabled
		}
		if req.Pools != nil {
			u.Pools = *req.Pools
		}
		if req.Quota != nil {
			u.Quota = *req.Quota
		}
		return nil
	})
	if missing {
		fail(w, http.StatusNotFound, "用户不存在")
		return
	}
	ok(w, nil)
}

func (a *App) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == r.Header.Get("X-Qd-User") {
		fail(w, http.StatusBadRequest, "不能删除当前登录账户")
		return
	}
	var missing bool
	a.store.Update(func(s *kvstore.State) error {
		if _, found := s.Users[name]; !found {
			missing = true
			return nil
		}
		delete(s.Users, name)
		return nil
	})
	if missing {
		fail(w, http.StatusNotFound, "用户不存在")
		return
	}
	ok(w, nil)
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
