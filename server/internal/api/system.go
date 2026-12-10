package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"qdpanel/internal/auth"
	"qdpanel/internal/kvstore"
	"qdpanel/internal/procutil"
)

const panelServiceName = "qdpanel"

func systemdAvailable() bool {
	_, err := os.Stat("/run/systemd/system")
	return err == nil
}

// handleAutostartGet 返回开机自启状态
func (a *App) handleAutostartGet(w http.ResponseWriter, r *http.Request) {
	supported := systemdAvailable()
	enabled := false
	state := "unknown"
	if supported {
		out, err := procutil.Run(5*time.Second, "systemctl", "is-enabled", panelServiceName)
		state = strings.TrimSpace(out)
		enabled = err == nil && state == "enabled"
	}
	ok(w, map[string]any{"supported": supported, "enabled": enabled, "state": state})
}

// handleAutostartSet 开启/关闭开机自启
func (a *App) handleAutostartSet(w http.ResponseWriter, r *http.Request) {
	if !systemdAvailable() {
		fail(w, http.StatusBadRequest, "当前系统使用非 systemd 托管，请在服务器上执行脚本菜单 8")
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	cmd := "enable"
	if !req.Enabled {
		cmd = "disable"
	}
	out, err := procutil.Run(15*time.Second, "systemctl", cmd, panelServiceName)
	if err != nil {
		fail(w, http.StatusBadGateway, "设置失败："+strings.TrimSpace(out))
		return
	}
	ok(w, map[string]any{"enabled": req.Enabled})
}

func (a *App) handleOverview(w http.ResponseWriter, r *http.Request) {
	ok(w, a.mon.Collect())
}

func (a *App) handleCapabilities(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{
		"features":    a.caps.All(),
		"virtualized": a.caps.Virtualized(),
	})
}

// handleHistory 返回历史采样点
func (a *App) handleHistory(w http.ResponseWriter, r *http.Request) {
	rng := r.URL.Query().Get("range")
	window := 24 * time.Hour
	switch rng {
	case "1h":
		window = time.Hour
	case "6h":
		window = 6 * time.Hour
	case "24h":
		window = 24 * time.Hour
	case "7d":
		window = 7 * 24 * time.Hour
	default:
		rng = "24h"
	}
	since := time.Now().Add(-window).Unix()
	ok(w, map[string]any{
		"range":  rng,
		"points": a.history.Query(since),
	})
}

func (a *App) handleSystemInfo(w http.ResponseWriter, r *http.Request) {
	ov := a.mon.Collect()
	var setting kvstore.Setting
	a.store.View(func(s *kvstore.State) { setting = s.Settings })
	localIP, publicIP, port := a.addresses()
	ok(w, map[string]any{
		"hostname":   ov.Hostname,
		"os":         ov.OS,
		"kernel":     ov.Kernel,
		"arch":       ov.CPU.Arch,
		"version":    Version,
		"listen":     a.cfg.Addr,
		"data_dir":   a.cfg.DataDir,
		"local_ip":   localIP,
		"public_ip":  publicIP,
		"port":       port,
		"panel_title": setting.PanelTitle,
		"security_entry": setting.SecurityEntry,
	})
}

func (a *App) handleStream(w http.ResponseWriter, r *http.Request) {
	token := bearerToken(r)
	if token == "" {
		fail(w, http.StatusUnauthorized, "未登录")
		return
	}
	if _, err := auth.VerifyJWT(a.jwtSecret(), token); err != nil {
		fail(w, http.StatusUnauthorized, "登录已失效")
		return
	}
	flusher, canFlush := w.(http.Flusher)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	if canFlush {
		flusher.Flush()
	}

	send := func() bool {
		data, err := json.Marshal(a.mon.Collect())
		if err != nil {
			return true
		}
		if _, err := fmt.Fprintf(w, "data: %s\n\n", data); err != nil {
			return false
		}
		if canFlush {
			flusher.Flush()
		}
		return true
	}
	if !send() {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-ticker.C:
			if !send() {
				return
			}
		}
	}
}

type guideStep struct {
	Key      string `json:"key"`
	Title    string `json:"title"`
	Desc     string `json:"desc"`
	Requires string `json:"requires"`
	Done     bool   `json:"done"`
	Optional bool   `json:"optional"`
}

func (a *App) handleGuide(w http.ResponseWriter, r *http.Request) {
	var done map[string]bool
	var settings kvstore.Setting
	a.store.View(func(s *kvstore.State) {
		done = map[string]bool{}
		for k, v := range s.Guide {
			done[k] = v
		}
		settings = s.Settings
	})
	installed := map[string]bool{}
	for _, f := range a.caps.All() {
		installed[f.Key] = f.Installed && f.Compatible
	}
	steps := []guideStep{
		{Key: "security_entry", Title: "设置安全入口", Desc: "面板对外访问路径需自定义，避免被扫描", Done: settings.SecurityEntry != "", Optional: false},
		{Key: "web", Title: "Web 服务校验", Desc: "安装 Nginx 并创建站点，启用网站与反向代理", Requires: "nginx", Done: installed["nginx"] || done["web"], Optional: true},
		{Key: "docker", Title: "Docker 容器", Desc: "容器运行时为选装项，安装后自动启用容器管理", Requires: "docker", Done: installed["docker"] || done["docker"], Optional: true},
		{Key: "kvm", Title: "KVM 虚拟机", Desc: "仅兼容虚拟化平台可见，不兼容时自动隐藏", Requires: "kvm", Done: installed["kvm"] || done["kvm"], Optional: true},
		{Key: "mesh", Title: "异地组网", Desc: "可选内置中继、MeshLink、EasyTier 或 FRP", Requires: "meshlink", Done: installed["meshlink"] || installed["easytier"] || done["mesh"], Optional: true},
		{Key: "nodes", Title: "添加服务器到数据中心", Desc: "多节点统一管理，支持本地与异地集群", Done: done["nodes"], Optional: true},
	}
	completed := 0
	for _, s := range steps {
		if s.Done {
			completed++
		}
	}
	ok(w, map[string]any{"steps": steps, "completed": completed, "total": len(steps)})
}

type guideRequest struct {
	Key string `json:"key"`
}

func (a *App) handleUpdateGuide(w http.ResponseWriter, r *http.Request) {
	var req guideRequest
	if err := decode(r, &req); err != nil || req.Key == "" {
		fail(w, http.StatusBadRequest, "参数错误")
		return
	}
	a.store.Update(func(s *kvstore.State) error {
		s.Guide[req.Key] = true
		return nil
	})
	ok(w, nil)
}
