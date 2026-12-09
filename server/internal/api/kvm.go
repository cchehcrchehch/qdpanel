package api

import (
	"net/http"
	"strings"
	"time"

	"qdpanel/internal/kvmx"
	"qdpanel/internal/procutil"
)

func (a *App) handleKVMList(w http.ResponseWriter, r *http.Request) {
	if a.handleKVMListDemo(w) {
		return
	}
	feat, _ := a.caps.Get("kvm")
	if !feat.Compatible {
		ok(w, map[string]any{"compatible": false, "installed": false, "items": []any{}, "reason": feat.Reason})
		return
	}
	if !kvmx.Available() {
		ok(w, map[string]any{"compatible": true, "installed": false, "items": []any{}, "reason": "KVM/libvirt 未安装，可在应用市场安装"})
		return
	}
	vms, err := kvmx.List()
	if err != nil {
		ok(w, map[string]any{"compatible": true, "installed": true, "items": []any{}, "reason": err.Error()})
		return
	}
	ok(w, map[string]any{"compatible": true, "installed": true, "items": vms, "nested": a.nestedFeature()})
}

func (a *App) nestedFeature() map[string]any {
	feat, _ := a.caps.Get("nested")
	return map[string]any{"compatible": feat.Compatible, "installed": feat.Installed, "reason": feat.Reason}
}

func (a *App) handleKVMAction(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	action := r.PathValue("action")
	var err error
	switch action {
	case "autostart":
		err = kvmx.Autostart(name, true)
	case "noautostart":
		err = kvmx.Autostart(name, false)
	case "delete":
		err = kvmx.Delete(name)
	default:
		err = kvmx.Action(name, action)
	}
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, nil)
}

func (a *App) handleKVMISO(w http.ResponseWriter, r *http.Request) {
	if a.demoISOState(w) {
		return
	}
	ok(w, map[string]any{"items": kvmx.ISOs()})
}

func (a *App) handleKVMSnapshots(w http.ResponseWriter, r *http.Request) {
	if a.demoSnapshots(w) {
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		fail(w, http.StatusBadRequest, "缺少虚拟机名称")
		return
	}
	snaps, err := kvmx.Snapshots(name)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, map[string]any{"items": snaps})
}

func (a *App) handleKVMCreateSnapshot(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name        string `json:"name"`
		Description string `json:"description"`
	}
	if err := decode(r, &req); err != nil || req.Name == "" {
		fail(w, http.StatusBadRequest, "参数错误")
		return
	}
	if err := kvmx.CreateSnapshot(req.Name, req.Description); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, nil)
}

type lxcContainer struct {
	Name  string `json:"name"`
	State string `json:"state"`
}

func (a *App) handleLXCList(w http.ResponseWriter, r *http.Request) {
	feat, _ := a.caps.Get("lxc")
	if !feat.Compatible {
		ok(w, map[string]any{"compatible": false, "installed": false, "items": []any{}, "reason": feat.Reason})
		return
	}
	if !procutil.Exists("lxc-ls") {
		ok(w, map[string]any{"compatible": true, "installed": false, "items": []any{}, "reason": "LXC 未安装，可在应用市场安装"})
		return
	}
	out, err := procutil.Run(8*time.Second, "lxc-ls", "-1")
	if err != nil {
		ok(w, map[string]any{"compatible": true, "installed": true, "items": []any{}, "reason": strings.TrimSpace(out)})
		return
	}
	items := make([]lxcContainer, 0)
	for _, line := range strings.Split(out, "\n") {
		name := strings.TrimSpace(line)
		if name == "" {
			continue
		}
		state := "stopped"
		if info, err := procutil.Run(5*time.Second, "lxc-info", "-n", name, "-s"); err == nil && strings.Contains(info, "RUNNING") {
			state = "running"
		}
		items = append(items, lxcContainer{Name: name, State: state})
	}
	ok(w, map[string]any{"compatible": true, "installed": true, "items": items})
}
