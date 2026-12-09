package api

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"qdpanel/internal/ai"
	"qdpanel/internal/appstore"
	"qdpanel/internal/capability"
	"qdpanel/internal/config"
	"qdpanel/internal/kvstore"
	"qdpanel/internal/sysinfo"
)

const Version = "1.3.3"

type App struct {
	store      *kvstore.Store
	cfg        *config.Config
	caps       *capability.Detector
	mon        *sysinfo.Collector
	history    *sysinfo.History
	appMgr     *appstore.Manager
	aiAgent    *ai.Agent
	aiSessions *ai.SessionStore
	mux        *http.ServeMux
	login      *loginLimiter
	mode       string
}

func New(store *kvstore.Store, cfg *config.Config, caps *capability.Detector, mon *sysinfo.Collector, appMgr *appstore.Manager) *App {
	a := &App{
		store:      store,
		cfg:        cfg,
		caps:       caps,
		mon:        mon,
		appMgr:     appMgr,
		aiSessions: ai.NewSessionStore(cfg.DataDir),
		mux:        http.NewServeMux(),
		login:      newLoginLimiter(),
		mode:       cfg.Mode,
	}
	a.aiAgent = ai.New(store, mon, caps)
	a.history = sysinfo.NewHistory(cfg.DataDir, mon)
	a.history.Start(time.Minute)
	a.routes()
	return a
}

func (a *App) routes() {
	a.mux.HandleFunc("POST /api/auth/login", a.handleLogin)
	a.mux.HandleFunc("POST /api/auth/register", a.handleRegister)
	a.mux.HandleFunc("POST /api/auth/logout", a.requireAuth(a.handleLogout))
	a.mux.HandleFunc("GET /api/auth/me", a.requireAuth(a.handleMe))
	a.mux.HandleFunc("POST /api/auth/password", a.requireAuth(a.handleChangePassword))

	a.mux.HandleFunc("GET /api/system/overview", a.requireAuth(a.handleOverview))
	a.mux.HandleFunc("GET /api/system/stream", a.handleStream)
	a.mux.HandleFunc("GET /api/system/capabilities", a.requireAuth(a.handleCapabilities))
	a.mux.HandleFunc("GET /api/system/info", a.requireAuth(a.handleSystemInfo))
	a.mux.HandleFunc("GET /api/system/update", a.requireAuth(a.handleCheckUpdate))
	a.mux.HandleFunc("GET /api/system/history", a.requireAuth(a.handleHistory))

	a.mux.HandleFunc("GET /api/docker/summary", a.requireAuth(a.handleDockerSummary))
	a.mux.HandleFunc("GET /api/docker/containers", a.requireAuth(a.handleDockerContainers))
	a.mux.HandleFunc("POST /api/docker/containers/{id}/{action}", a.requireOperator(a.handleDockerAction))
	a.mux.HandleFunc("GET /api/docker/containers/{id}/logs", a.requireAuth(a.handleDockerLogs))
	a.mux.HandleFunc("GET /api/docker/images", a.requireAuth(a.handleDockerImages))
	a.mux.HandleFunc("POST /api/docker/images/pull", a.requireOperator(a.handleDockerPull))
	a.mux.HandleFunc("GET /api/docker/mirrors", a.requireAuth(a.handleDockerMirrors))
	a.mux.HandleFunc("PUT /api/docker/mirrors", a.requireAdmin(a.handleUpdateDockerMirrors))

	a.mux.HandleFunc("GET /api/kvm/vms", a.requireAuth(a.handleKVMList))
	a.mux.HandleFunc("POST /api/kvm/vms", a.requireOperator(a.handleKVMCreate))
	a.mux.HandleFunc("GET /api/kvm/vms/{name}", a.requireAuth(a.handleKVMDetail))
	a.mux.HandleFunc("POST /api/kvm/vms/{name}/snapshots/{snap}/{action}", a.requireOperator(a.handleKVMSnapshotAction))
	a.mux.HandleFunc("POST /api/kvm/vms/{name}/clone", a.requireOperator(a.handleKVMClone))
	a.mux.HandleFunc("POST /api/kvm/vms/{name}/resize", a.requireOperator(a.handleKVMResize))
	a.mux.HandleFunc("GET /api/kvm/storage", a.requireAuth(a.handleKVMStorage))
	a.mux.HandleFunc("GET /api/kvm/nested", a.requireAuth(a.handleKVMNested))
	a.mux.HandleFunc("POST /api/kvm/nested", a.requireOperator(a.handleKVMSetNested))
	a.mux.HandleFunc("GET /api/kvm/vms/{name}/vnc", a.requireAuth(a.handleKVMVNC))
	a.mux.HandleFunc("POST /api/kvm/vms/{name}/{action}", a.requireOperator(a.handleKVMAction))
	a.mux.HandleFunc("GET /api/kvm/iso", a.requireAuth(a.handleKVMISO))
	a.mux.HandleFunc("GET /api/kvm/snapshots", a.requireAuth(a.handleKVMSnapshots))
	a.mux.HandleFunc("POST /api/kvm/snapshots", a.requireOperator(a.handleKVMCreateSnapshot))
	a.mux.HandleFunc("GET /api/lxc/containers", a.requireAuth(a.handleLXCList))

	a.mux.HandleFunc("GET /api/net/interfaces", a.requireAuth(a.handleInterfaces))
	a.mux.HandleFunc("GET /api/net/firewall", a.requireAuth(a.handleFirewall))
	a.mux.HandleFunc("POST /api/net/firewall/rules", a.requireOperator(a.handleAddFirewallRule))
	a.mux.HandleFunc("DELETE /api/net/firewall/rules", a.requireOperator(a.handleDeleteFirewallRule))
	a.mux.HandleFunc("GET /api/net/forwards", a.requireAuth(a.handleForwards))
	a.mux.HandleFunc("POST /api/net/forwards", a.requireOperator(a.handleAddForward))
	a.mux.HandleFunc("DELETE /api/net/forwards/{id}", a.requireOperator(a.handleDeleteForward))
	a.mux.HandleFunc("GET /api/net/mesh/providers", a.requireAuth(a.handleMeshProviders))
	a.mux.HandleFunc("POST /api/net/mesh/{key}/{action}", a.requireOperator(a.handleMeshAction))
	a.mux.HandleFunc("GET /api/net/frp", a.requireAuth(a.handleFRP))

	a.mux.HandleFunc("GET /api/ddns/records", a.requireAuth(a.handleDDNSRecords))
	a.mux.HandleFunc("POST /api/ddns/records", a.requireOperator(a.handleDDNSCreate))
	a.mux.HandleFunc("PUT /api/ddns/records/{id}", a.requireOperator(a.handleDDNSUpdate))
	a.mux.HandleFunc("DELETE /api/ddns/records/{id}", a.requireOperator(a.handleDDNSDelete))
	a.mux.HandleFunc("POST /api/ddns/records/{id}/sync", a.requireOperator(a.handleDDNSSyncOne))
	a.mux.HandleFunc("POST /api/ddns/sync", a.requireOperator(a.handleDDNSSyncAll))
	a.mux.HandleFunc("GET /api/ddns/status", a.requireAuth(a.handleDDNSStatus))

	a.mux.HandleFunc("GET /api/web/nginx", a.requireAuth(a.handleNginx))
	a.mux.HandleFunc("POST /api/web/nginx/reload", a.requireOperator(a.handleNginxReload))
	a.mux.HandleFunc("GET /api/web/sites", a.requireAuth(a.handleSites))
	a.mux.HandleFunc("POST /api/web/sites", a.requireOperator(a.handleCreateSite))
	a.mux.HandleFunc("DELETE /api/web/sites/{id}", a.requireOperator(a.handleDeleteSite))
	a.mux.HandleFunc("POST /api/web/sites/{id}/toggle", a.requireOperator(a.handleToggleSite))

	a.mux.HandleFunc("GET /api/apps", a.requireAuth(a.handleApps))
	a.mux.HandleFunc("POST /api/apps/install", a.requireAdmin(a.handleAppInstall))
	a.mux.HandleFunc("GET /api/apps/tasks/{id}", a.requireAuth(a.handleAppTask))

	a.mux.HandleFunc("GET /api/nodes", a.requireAuth(a.handleNodes))
	a.mux.HandleFunc("GET /api/resource-pools", a.requireAuth(a.handleResourcePools))
	a.mux.HandleFunc("POST /api/nodes", a.requireOperator(a.handleCreateNode))
	a.mux.HandleFunc("POST /api/nodes/join-key", a.requireOperator(a.handleNodeJoinKey))
	a.mux.HandleFunc("POST /api/cluster/access-token", a.requireOperator(a.handleClusterAccessToken))
	a.mux.HandleFunc("POST /api/cluster/verify", a.handleClusterVerify)
	a.mux.HandleFunc("GET /api/cluster/grants", a.requireOperator(a.handleClusterGrants))
	a.mux.HandleFunc("DELETE /api/cluster/grants/{id}", a.requireOperator(a.handleClusterRevoke))
	a.mux.HandleFunc("POST /api/nodes/join", a.requireOperator(a.handleJoinNode))
	a.mux.HandleFunc("DELETE /api/nodes/{id}", a.requireOperator(a.handleDeleteNode))
	a.mux.HandleFunc("POST /api/nodes/{id}/probe", a.requireOperator(a.handleProbeNode))

	a.mux.HandleFunc("GET /api/settings", a.requireAuth(a.handleGetSettings))
	a.mux.HandleFunc("PUT /api/settings", a.requireAdmin(a.handleUpdateSettings))
	a.mux.HandleFunc("GET /api/users", a.requireAdmin(a.handleUsers))
	a.mux.HandleFunc("POST /api/users", a.requireAdmin(a.handleCreateUser))
	a.mux.HandleFunc("PUT /api/users/{name}", a.requireAdmin(a.handleUpdateUser))
	a.mux.HandleFunc("DELETE /api/users/{name}", a.requireAdmin(a.handleDeleteUser))
	a.mux.HandleFunc("GET /api/users/{name}/vms", a.requireAdmin(a.handleUserVMList))
	a.mux.HandleFunc("POST /api/users/{name}/vms", a.requireAdmin(a.handleUserVMCreate))
	a.mux.HandleFunc("DELETE /api/users/{name}/vms/{id}", a.requireAdmin(a.handleUserVMDelete))
	a.mux.HandleFunc("POST /api/users/{name}/vms/{id}/{action}", a.requireAdmin(a.handleUserVMAction))

	a.mux.HandleFunc("GET /api/user/vms", a.requireAuth(a.handleMyVMs))

	a.mux.HandleFunc("GET /api/files/list", a.requireAuth(a.handleFilesList))
	a.mux.HandleFunc("GET /api/files/download", a.requireAuth(a.handleFilesDownload))
	a.mux.HandleFunc("POST /api/files/upload", a.requireOperator(a.handleFilesUpload))
	a.mux.HandleFunc("POST /api/files/mkdir", a.requireOperator(a.handleFilesMkdir))
	a.mux.HandleFunc("POST /api/files/touch", a.requireOperator(a.handleFilesTouch))
	a.mux.HandleFunc("POST /api/files/rename", a.requireOperator(a.handleFilesRename))
	a.mux.HandleFunc("DELETE /api/files", a.requireOperator(a.handleFilesDelete))
	a.mux.HandleFunc("POST /api/user/vms/{id}/{action}", a.requireAuth(a.handleMyVMAction))

	a.mux.HandleFunc("GET /api/portal/config", a.handlePortalConfig)
	a.mux.HandleFunc("POST /api/portal/register", a.handlePortalRegister)

	a.mux.HandleFunc("POST /api/pair/verify", a.handlePairVerify)
	a.mux.HandleFunc("GET /api/pair/keys", a.requireAdmin(a.handlePairKeys))
	a.mux.HandleFunc("POST /api/pair/keys", a.requireAdmin(a.handlePairKeyCreate))
	a.mux.HandleFunc("DELETE /api/pair/keys/{id}", a.requireAdmin(a.handlePairKeyDelete))

	a.mux.HandleFunc("GET /api/user/config", a.requireAuth(a.handleUserConfig))
	a.mux.HandleFunc("GET /api/user/pair-keys", a.requireAuth(a.handleMyPairKeys))
	a.mux.HandleFunc("PUT /api/user/config", a.requireAuth(a.handleUpdateUserConfig))
	a.mux.HandleFunc("POST /api/user/forwards", a.requireAuth(a.handleUserForwardCreate))
	a.mux.HandleFunc("DELETE /api/user/forwards/{id}", a.requireAuth(a.handleUserForwardDelete))
	a.mux.HandleFunc("PUT /api/user/username", a.requireAuth(a.handleChangeUsername))
	a.mux.HandleFunc("GET /api/guide", a.requireAuth(a.handleGuide))
	a.mux.HandleFunc("PUT /api/guide", a.requireAdmin(a.handleUpdateGuide))

	a.mux.HandleFunc("GET /api/terminal", a.requireOperator(a.handleTerminal))

	a.mux.HandleFunc("GET /api/ai/config", a.requireAuth(a.handleAIConfig))
	a.mux.HandleFunc("GET /api/ai/providers", a.requireAuth(a.handleAIProviders))
	a.mux.HandleFunc("PUT /api/ai/config", a.requireAdmin(a.handleAIUpdateConfig))
	a.mux.HandleFunc("GET /api/ai/sessions", a.requireAuth(a.handleAISessions))
	a.mux.HandleFunc("GET /api/ai/sessions/{id}", a.requireAuth(a.handleAISessionDetail))
	a.mux.HandleFunc("DELETE /api/ai/sessions/{id}", a.requireAuth(a.handleAIDeleteSession))
	a.mux.HandleFunc("POST /api/ai/sessions/{id}/clear", a.requireAuth(a.handleAIClearSession))
	a.mux.HandleFunc("POST /api/ai/chat", a.requireOperator(a.handleAIChat))

	a.mux.HandleFunc("GET /", a.serveStatic)
}

// userModeAllowed 子面板开放运维与只读接口，仅拦下账号、设置写入、组件安装等管理操作
func userModeAllowed(method, path string) bool {
	type rule struct {
		method string
		path   string
	}
	denied := []rule{
		{"", "/api/users"},
		{"", "/api/pair/keys"},
		{"PUT", "/api/settings"},
		{"PUT", "/api/ai/config"},
		{"PUT", "/api/docker/mirrors"},
		{"POST", "/api/apps/install"},
		{"POST", "/api/portal/register"},
		{"PUT", "/api/guide"},
	}
	for _, r := range denied {
		if r.method != "" && r.method != method {
			continue
		}
		if path == r.path || strings.HasPrefix(path, r.path+"/") {
			return false
		}
	}
	return true
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/healthz" {
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, `{"status":"ok"}`)
		return
	}
	if a.mode == "user" && strings.HasPrefix(r.URL.Path, "/api/") && !userModeAllowed(r.Method, r.URL.Path) {
		http.NotFound(w, r)
		return
	}
	var entry string
	a.store.View(func(s *kvstore.State) { entry = s.Settings.SecurityEntry })
	if entry != "" {
		prefix := "/" + entry
		if r.URL.Path == prefix {
			http.Redirect(w, r, prefix+"/", http.StatusFound)
			return
		}
		if !strings.HasPrefix(r.URL.Path, prefix+"/") {
			portalOn, _ := a.portalState()
			if portalOn {
				switch {
				case r.URL.Path == "/" || r.URL.Path == "/index.html":
					a.servePortalStatic(w, r, entry)
					return
				case strings.HasPrefix(r.URL.Path, "/assets/") || strings.HasPrefix(r.URL.Path, "/favicon"):
					a.servePortalStatic(w, r, entry)
					return
				case strings.HasPrefix(r.URL.Path, "/api/portal/") || r.URL.Path == "/api/auth/login":
					a.mux.ServeHTTP(w, r)
					return
				}
			}
			http.NotFound(w, r)
			return
		}
		r2 := r.Clone(r.Context())
		r2.URL.Path = strings.TrimPrefix(r.URL.Path, prefix)
		if r2.URL.Path == "" {
			r2.URL.Path = "/"
		}
		a.mux.ServeHTTP(w, r2)
		return
	}
	a.mux.ServeHTTP(w, r)
}

func (a *App) servePortalStatic(w http.ResponseWriter, r *http.Request, entry string) {
	if a.cfg.WebDir == "" {
		http.NotFound(w, r)
		return
	}
	clean := path.Clean(r.URL.Path)
	if clean == "/" {
		clean = "/index.html"
	}
	fp := filepath.Join(a.cfg.WebDir, filepath.FromSlash(clean))
	if clean == "/index.html" || clean == "/" {
		raw, err := os.ReadFile(filepath.Join(a.cfg.WebDir, "index.html"))
		if err != nil {
			http.NotFound(w, r)
			return
		}
		inject := "<script>window.__QD_PORTAL__=true;window.__QD_ENTRY__=" + strconv.Quote(entry) + ";</script>"
		html := strings.Replace(string(raw), "<head>", "<head>\n    "+inject, 1)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Write([]byte(html))
		return
	}
	if info, err := os.Stat(fp); err == nil && !info.IsDir() {
		if strings.HasPrefix(clean, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeFile(w, r, fp)
		return
	}
	http.NotFound(w, r)
}

func (a *App) serveStatic(w http.ResponseWriter, r *http.Request) {
	if a.cfg.WebDir == "" {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write([]byte(`{"code":404,"msg":"前端未部署：请将 web/dist 放到后端目录下的 webdist，或使用 -web 指定"}`))
		return
	}
	clean := path.Clean(r.URL.Path)
	if clean == "/" {
		clean = "/index.html"
	}
	if clean == "/index.html" {
		a.serveIndex(w, r, "")
		return
	}
	fp := filepath.Join(a.cfg.WebDir, filepath.FromSlash(clean))
	if info, err := os.Stat(fp); err == nil && !info.IsDir() {
		if strings.HasPrefix(clean, "/assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		http.ServeFile(w, r, fp)
		return
	}
	a.serveIndex(w, r, "")
}

// serveIndex 返回 SPA 入口，必要时注入运行模式标记（子面板 / 门户）
func (a *App) serveIndex(w http.ResponseWriter, r *http.Request, portalEntry string) {
	index := filepath.Join(a.cfg.WebDir, "index.html")
	raw, err := os.ReadFile(index)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	var inject string
	if a.mode == "user" {
		inject = "<script>window.__QD_USER_PANEL__=true;</script>"
	} else if portalEntry != "" {
		inject = "<script>window.__QD_PORTAL__=true;window.__QD_ENTRY__=" + strconv.Quote(portalEntry) + ";</script>"
	}
	html := string(raw)
	if inject != "" {
		html = strings.Replace(html, "<head>", "<head>\n    "+inject, 1)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Write([]byte(html))
}

type apiError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func ok(w http.ResponseWriter, data any) {
	writeJSON(w, http.StatusOK, map[string]any{"code": 0, "data": data})
}

func fail(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, apiError{Code: status, Msg: msg})
}

func decode(r *http.Request, v any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	return dec.Decode(v)
}

type loginLimiter struct {
	mu    sync.Mutex
	items map[string]*attempt
}

type attempt struct {
	count int
	until time.Time
}

func newLoginLimiter() *loginLimiter {
	return &loginLimiter{items: map[string]*attempt{}}
}

func (l *loginLimiter) blocked(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.items[key]
	if !ok {
		return false
	}
	if time.Now().After(a.until) && a.until.IsZero() == false {
		delete(l.items, key)
		return false
	}
	return a.count >= 5 && time.Now().Before(a.until)
}

func (l *loginLimiter) failure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.items[key]
	if !ok {
		a = &attempt{}
		l.items[key] = a
	}
	a.count++
	if a.count >= 5 {
		a.until = time.Now().Add(5 * time.Minute)
		a.count = 0
	}
}

func (l *loginLimiter) reset(key string) {
	l.mu.Lock()
	delete(l.items, key)
	l.mu.Unlock()
}
