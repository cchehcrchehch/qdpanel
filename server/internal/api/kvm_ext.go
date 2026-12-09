package api

import (
	"net/http"
	"strings"

	"qdpanel/internal/kvmx"
)

func (a *App) kvmReady() (okay bool, reason string) {
	feat, _ := a.caps.Get("kvm")
	if !feat.Compatible {
		return false, feat.Reason
	}
	if !kvmx.Available() {
		return false, "KVM/libvirt 未安装"
	}
	return true, ""
}

func (a *App) handleKVMCreate(w http.ResponseWriter, r *http.Request) {
	if okay, reason := a.kvmReady(); !okay {
		fail(w, http.StatusBadRequest, reason)
		return
	}
	var spec kvmx.VMSpec
	if err := decode(r, &spec); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	msg, err := kvmx.CreateVM(spec)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, map[string]any{"message": msg})
}

func (a *App) handleKVMDetail(w http.ResponseWriter, r *http.Request) {
	if a.demoVMDetail(w, r.PathValue("name")) {
		return
	}
	if okay, reason := a.kvmReady(); !okay {
		fail(w, http.StatusBadRequest, reason)
		return
	}
	detail, err := kvmx.Detail(r.PathValue("name"))
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, detail)
}

func (a *App) handleKVMSnapshotAction(w http.ResponseWriter, r *http.Request) {
	if okay, reason := a.kvmReady(); !okay {
		fail(w, http.StatusBadRequest, reason)
		return
	}
	name := r.PathValue("name")
	snap := r.PathValue("snap")
	var err error
	switch r.PathValue("action") {
	case "revert":
		err = kvmx.RevertSnapshot(name, snap)
	case "delete":
		err = kvmx.DeleteSnapshot(name, snap)
	default:
		fail(w, http.StatusBadRequest, "仅支持 revert / delete")
		return
	}
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, nil)
}

func (a *App) handleKVMClone(w http.ResponseWriter, r *http.Request) {
	if okay, reason := a.kvmReady(); !okay {
		fail(w, http.StatusBadRequest, reason)
		return
	}
	var req struct {
		Name string `json:"name"`
	}
	if err := decode(r, &req); err != nil || strings.TrimSpace(req.Name) == "" {
		fail(w, http.StatusBadRequest, "请填写新虚拟机名称")
		return
	}
	if err := kvmx.CloneVM(r.PathValue("name"), strings.TrimSpace(req.Name)); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, nil)
}

func (a *App) handleKVMResize(w http.ResponseWriter, r *http.Request) {
	if okay, reason := a.kvmReady(); !okay {
		fail(w, http.StatusBadRequest, reason)
		return
	}
	var req struct {
		Disk   string `json:"disk"`
		SizeGB int    `json:"size_gb"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := kvmx.ResizeDisk(r.PathValue("name"), req.Disk, req.SizeGB); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, nil)
}

func (a *App) handleKVMNested(w http.ResponseWriter, r *http.Request) {
	if demoKVMEnabled() {
		ok(w, kvmx.NestedState{Supported: true, Enabled: true, Path: "(预览模式)"})
		return
	}
	ok(w, kvmx.NestedStatus())
}

func (a *App) handleKVMSetNested(w http.ResponseWriter, r *http.Request) {
	if demoKVMEnabled() {
		ok(w, map[string]any{"enabled": true, "demo": true})
		return
	}
	var req struct {
		Enabled bool `json:"enabled"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := kvmx.SetNested(req.Enabled); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, kvmx.NestedStatus())
}

func (a *App) handleKVMStorage(w http.ResponseWriter, r *http.Request) {
	if a.demoToolState(w) {
		return
	}
	if okay, reason := a.kvmReady(); !okay {
		ok(w, map[string]any{"available": false, "reason": reason, "items": []any{}})
		return
	}
	pools, err := kvmx.Storage()
	if err != nil {
		ok(w, map[string]any{"available": true, "reason": err.Error(), "items": []any{}})
		return
	}
	ok(w, map[string]any{"available": true, "items": pools})
}
