package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"qdpanel/internal/dockerx"
	"qdpanel/internal/kvstore"
	"qdpanel/internal/procutil"
)

const daemonConfigPath = "/etc/docker/daemon.json"

func readDaemonConfig() (map[string]any, error) {
	cfg := map[string]any{}
	raw, err := os.ReadFile(daemonConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return cfg, nil
	}
	if err := json.Unmarshal(raw, &cfg); err != nil {
		return nil, fmt.Errorf("现有 daemon.json 无法解析，请先手动修复: %v", err)
	}
	return cfg, nil
}

func daemonMirrors(cfg map[string]any) []string {
	out := make([]string, 0)
	list, ok := cfg["registry-mirrors"].([]any)
	if !ok {
		return out
	}
	for _, item := range list {
		if s, ok := item.(string); ok && s != "" {
			out = append(out, s)
		}
	}
	return out
}

type dockerMirrorView struct {
	Mirrors        []string `json:"mirrors"`
	FileMirrors    []string `json:"file_mirrors"`
	Defaults       []string `json:"defaults"`
	Installed      bool     `json:"installed"`
	ConfigPath     string   `json:"config_path"`
	RestartMessage string   `json:"restart_message,omitempty"`
}

func (a *App) dockerMirrorState() dockerMirrorView {
	var stored []string
	a.store.View(func(s *kvstore.State) { stored = append(stored, s.Settings.DockerMirrors...) })
	if len(stored) == 0 {
		stored = append(stored, kvstore.DefaultDockerMirrors...)
	}
	view := dockerMirrorView{
		Mirrors:     stored,
		Defaults:    kvstore.DefaultDockerMirrors,
		Installed:   dockerx.Available(),
		ConfigPath:  daemonConfigPath,
		FileMirrors: []string{},
	}
	if cfg, err := readDaemonConfig(); err == nil {
		view.FileMirrors = daemonMirrors(cfg)
	}
	return view
}

func (a *App) handleDockerMirrors(w http.ResponseWriter, r *http.Request) {
	ok(w, a.dockerMirrorState())
}

func (a *App) handleUpdateDockerMirrors(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Mirrors []string `json:"mirrors"`
		Apply   bool     `json:"apply"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	mirrors := make([]string, 0, len(req.Mirrors))
	for _, m := range req.Mirrors {
		m = strings.TrimSpace(m)
		if m == "" {
			continue
		}
		if !strings.HasPrefix(m, "http://") && !strings.HasPrefix(m, "https://") {
			fail(w, http.StatusBadRequest, "镜像地址需以 http:// 或 https:// 开头："+m)
			return
		}
		mirrors = append(mirrors, strings.TrimRight(m, "/"))
	}
	if len(mirrors) == 0 {
		mirrors = append(mirrors, kvstore.DefaultDockerMirrors...)
	}

	cfg, err := readDaemonConfig()
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	list := make([]any, 0, len(mirrors))
	for _, m := range mirrors {
		list = append(list, m)
	}
	cfg["registry-mirrors"] = list
	if err := writeDaemonConfig(cfg); err != nil {
		fail(w, http.StatusInternalServerError, "写入 daemon.json 失败: "+err.Error())
		return
	}
	a.store.Update(func(s *kvstore.State) error {
		s.Settings.DockerMirrors = mirrors
		return nil
	})

	view := a.dockerMirrorState()
	if req.Apply && dockerx.Available() {
		if msg, err := restartDocker(); err != nil {
			view.RestartMessage = msg + "（配置已写入，可稍后手动重启 Docker）"
		} else {
			view.RestartMessage = msg
		}
	}
	ok(w, view)
}

func writeDaemonConfig(cfg map[string]any) error {
	if err := os.MkdirAll(filepath.Dir(daemonConfigPath), 0o755); err != nil {
		return err
	}
	if raw, err := os.ReadFile(daemonConfigPath); err == nil && len(raw) > 0 {
		_ = os.WriteFile(daemonConfigPath+".bak", raw, 0o644)
	}
	raw, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	tmp := daemonConfigPath + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, daemonConfigPath)
}

func restartDocker() (string, error) {
	if !procutil.Exists("docker") {
		return "", errors.New("Docker 未安装")
	}
	if procutil.Exists("systemctl") {
		if out, err := procutil.Run(30*time.Second, "systemctl", "restart", "docker"); err == nil {
			return "Docker 已重启", nil
		} else if strings.TrimSpace(out) != "" {
			return "systemctl 重启失败: " + strings.TrimSpace(out), err
		}
	}
	if procutil.Exists("rc-service") {
		if _, err := procutil.Run(30*time.Second, "rc-service", "docker", "restart"); err == nil {
			return "Docker 已重启", nil
		}
	}
	if procutil.Exists("service") {
		if _, err := procutil.Run(30*time.Second, "service", "docker", "restart"); err == nil {
			return "Docker 已重启", nil
		}
	}
	return "", errors.New("未找到可用的服务管理器")
}
