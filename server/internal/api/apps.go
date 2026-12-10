package api

import (
	"net/http"
	"time"

	"qdpanel/internal/appstore"
	"qdpanel/internal/procutil"
)

type appView struct {
	appstore.App
	Installed   bool   `json:"installed"`
	Compatible  bool   `json:"compatible"`
	StateReason string `json:"state_reason"`
}

func (a *App) handleApps(w http.ResponseWriter, r *http.Request) {
	feats := map[string]bool{}
	installedMap := map[string]bool{}
	for _, f := range a.caps.All() {
		feats[f.Key] = f.Compatible
		installedMap[f.Key] = f.Installed && f.Compatible
	}
	items := make([]appView, 0, len(appstore.Catalog))
	for _, app := range appstore.Catalog {
		compatible := true
		reason := ""
		for _, requirement := range app.Requires {
			if !feats[requirement] {
				compatible = false
				reason = "当前平台不支持该组件"
			}
		}
		if !compatible {
			continue
		}
		installed := installedMap[app.Key]
		if !installed && app.Cmd != "" {
			installed = procutil.Exists(app.Cmd)
		}
		if installed && reason == "" {
			reason = "已安装"
		}
		items = append(items, appView{App: app, Installed: installed, Compatible: compatible, StateReason: reason})
	}
	ok(w, map[string]any{"items": items})
}

func (a *App) handleAppInstall(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key string `json:"key"`
	}
	if err := decode(r, &req); err != nil || req.Key == "" {
		fail(w, http.StatusBadRequest, "参数错误")
		return
	}
	app, found := appstore.Find(req.Key)
	if !found {
		fail(w, http.StatusNotFound, "应用不存在")
		return
	}
	for _, requirement := range app.Requires {
		if feat, exists := a.caps.Get(requirement); !exists || !feat.Compatible {
			fail(w, http.StatusBadRequest, "当前平台不兼容 "+app.Name)
			return
		}
	}
	task := a.appMgr.Install(app)
	go func() {
		for i := 0; i < 60; i++ {
			time.Sleep(2 * time.Second)
			if t, ok := a.appMgr.Get(task.ID); ok && t.Status != "running" {
				a.caps.Invalidate()
				return
			}
		}
	}()
	ok(w, task)
}

func (a *App) handleAppTask(w http.ResponseWriter, r *http.Request) {
	task, found := a.appMgr.Get(r.PathValue("id"))
	if !found {
		fail(w, http.StatusNotFound, "任务不存在")
		return
	}
	ok(w, task)
}
