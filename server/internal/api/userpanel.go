package api

import (
	"net/http"
	"regexp"
	"strings"

	"qdpanel/internal/auth"
	"qdpanel/internal/kvstore"
)

var (
	osWhitelist    = map[string]bool{"ubuntu": true, "debian": true, "centos": true, "rocky": true, "alpine": true, "windows": true, "openwrt": true, "other": true}
	usernameFormat = regexp.MustCompile(`^[A-Za-z0-9_.-]{3,32}$`)
)

type userConfigView struct {
	Username string              `json:"username"`
	Role     string              `json:"role"`
	VMConfig kvstore.VMConfig    `json:"vm_config"`
	Forwards []kvstore.UserForward `json:"forwards"`
	Quota    kvstore.Quota       `json:"quota"`
}

func (a *App) loadCurrentUser(r *http.Request) (kvstore.User, bool) {
	username := r.Header.Get("X-Qd-User")
	var user kvstore.User
	found := false
	a.store.View(func(s *kvstore.State) {
		if u, ok := s.Users[username]; ok {
			user = *u
			found = true
		}
	})
	return user, found
}

func (a *App) handleUserConfig(w http.ResponseWriter, r *http.Request) {
	user, found := a.loadCurrentUser(r)
	if !found {
		fail(w, http.StatusNotFound, "账户不存在")
		return
	}
	if user.Forwards == nil {
		user.Forwards = []kvstore.UserForward{}
	}
	ok(w, userConfigView{
		Username: user.Username,
		Role:     normalizeRole(user.Role),
		VMConfig: user.VMConfig,
		Forwards: user.Forwards,
		Quota:    user.Quota,
	})
}

func (a *App) handleUpdateUserConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		VMConfig kvstore.VMConfig `json:"vm_config"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	cfg := req.VMConfig
	if cfg.OS != "" && !osWhitelist[cfg.OS] {
		fail(w, http.StatusBadRequest, "不支持的操作系统")
		return
	}
	if cfg.CPUs < 0 || cfg.CPUs > 64 {
		fail(w, http.StatusBadRequest, "CPU 核数需在 1-64")
		return
	}
	if cfg.MemGB < 0 || cfg.MemGB > 65536 {
		fail(w, http.StatusBadRequest, "内存需在 1-65536 GB")
		return
	}
	if cfg.DiskGB < 0 || cfg.DiskGB > 10240 {
		fail(w, http.StatusBadRequest, "磁盘需在 5-10240 GB")
		return
	}
	username := r.Header.Get("X-Qd-User")
	a.store.Update(func(s *kvstore.State) error {
		if u, exists := s.Users[username]; exists {
			u.VMConfig = cfg
		}
		return nil
	})
	a.handleUserConfig(w, r)
}

// handleMyPairKeys 当前账户可查看自己的认证密钥
func (a *App) handleMyPairKeys(w http.ResponseWriter, r *http.Request) {
	user, found := a.loadCurrentUser(r)
	if !found {
		fail(w, http.StatusNotFound, "账户不存在")
		return
	}
	type view struct {
		ID        string `json:"id"`
		Name      string `json:"name"`
		Key       string `json:"key"`
		CreatedAt int64  `json:"created_at"`
		LastUsed  int64  `json:"last_used"`
	}
	list := make([]view, 0)
	a.store.View(func(s *kvstore.State) {
		for _, k := range s.PairKeys {
			if k.Username == user.Username {
				list = append(list, view{ID: k.ID, Name: k.Name, Key: k.Key, CreatedAt: k.CreatedAt, LastUsed: k.LastUsed})
			}
		}
	})
	// 无密钥时自动生成一个并绑定当前账户
	if len(list) == 0 {
		item := a.createPairKey("账户:"+user.Username, user.Username)
		list = append(list, view{ID: item.ID, Name: item.Name, Key: item.Key, CreatedAt: item.CreatedAt})
	}
	ok(w, map[string]any{"items": list})
}

func (a *App) handleUserForwardCreate(w http.ResponseWriter, r *http.Request) {
	var req kvstore.UserForward
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.Proto == "" {
		req.Proto = "tcp"
	}
	if req.Proto != "tcp" && req.Proto != "udp" {
		fail(w, http.StatusBadRequest, "协议仅支持 tcp / udp")
		return
	}
	if req.SourcePort < 1 || req.SourcePort > 65535 || req.TargetPort < 1 || req.TargetPort > 65535 {
		fail(w, http.StatusBadRequest, "端口范围 1-65535")
		return
	}
	if strings.TrimSpace(req.TargetAddr) == "" {
		fail(w, http.StatusBadRequest, "目标地址不能为空")
		return
	}
	req.ID = "uf-" + shortID()
	if strings.TrimSpace(req.Name) == "" {
		req.Name = "转发 " + req.TargetAddr
	}
	username := r.Header.Get("X-Qd-User")
	a.store.Update(func(s *kvstore.State) error {
		if u, exists := s.Users[username]; exists {
			u.Forwards = append(u.Forwards, req)
		}
		return nil
	})
	a.handleUserConfig(w, r)
}

func (a *App) handleUserForwardDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	username := r.Header.Get("X-Qd-User")
	a.store.Update(func(s *kvstore.State) error {
		if u, exists := s.Users[username]; exists {
			out := u.Forwards[:0]
			for _, f := range u.Forwards {
				if f.ID != id {
					out = append(out, f)
				}
			}
			u.Forwards = out
		}
		return nil
	})
	a.handleUserConfig(w, r)
}

// handleChangeUsername 修改用户名：需验证当前密码，成功后需重新登录
func (a *App) handleChangeUsername(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	newName := strings.TrimSpace(req.Username)
	if !usernameFormat.MatchString(newName) {
		fail(w, http.StatusBadRequest, "用户名需 3-32 位字母、数字、下划线、中划线或点")
		return
	}
	current := r.Header.Get("X-Qd-User")
	if newName == current {
		fail(w, http.StatusBadRequest, "新用户名与当前相同")
		return
	}
	var okPassword, exists bool
	a.store.View(func(s *kvstore.State) {
		if u, found := s.Users[current]; found {
			okPassword = auth.VerifyPassword(req.Password, u.Password)
		}
		if _, taken := s.Users[newName]; taken {
			exists = true
		}
	})
	if !okPassword {
		fail(w, http.StatusBadRequest, "当前密码错误")
		return
	}
	if exists {
		fail(w, http.StatusConflict, "用户名已被占用")
		return
	}
	a.store.Update(func(s *kvstore.State) error {
		u, found := s.Users[current]
		if !found {
			return nil
		}
		delete(s.Users, current)
		u.Username = newName
		s.Users[newName] = u
		return nil
	})
	ok(w, map[string]any{"relogin": true, "username": newName})
}
