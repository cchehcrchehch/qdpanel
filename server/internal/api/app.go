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
	"qdpanel/internal/audit"
	"qdpanel/internal/capability"
	"qdpanel/internal/config"
	"qdpanel/internal/kvstore"
	"qdpanel/internal/sysinfo"
)

const Version = "1.4.9"

type App struct {
	store      *kvstore.Store
	cfg        *config.Config
	caps       *capability.Detector
	mon        *sysinfo.Collector
	history    *sysinfo.History
	audit      *audit.Log
	addrState  *addressState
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
	a.audit = audit.New(cfg.DataDir, 500)
	a.initAddresses()
	a.routes()
	return a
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
	if !a.shouldAudit(r) {
		a.serve(w, r)
		return
	}
	sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
	a.serve(sw, r)
	a.audit.Add(audit.Entry{
		User:   r.Header.Get("X-Qd-User"),
		Method: r.Method,
		Path:   r.URL.Path,
		Status: sw.status,
		IP:     clientIP(r),
	})
}

// shouldAudit 仅记录写操作接口
func (a *App) shouldAudit(r *http.Request) bool {
	if !strings.HasPrefix(r.URL.Path, "/api/") {
		return false
	}
	switch r.Method {
	case http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch:
		return true
	}
	return false
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (s *statusWriter) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Flush() {
	if f, ok := s.ResponseWriter.(http.Flusher); ok {
		f.Flush()
	}
}

func (a *App) serve(w http.ResponseWriter, r *http.Request) {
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
