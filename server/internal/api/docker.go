package api

import (
	"net/http"
	"strconv"

	"qdpanel/internal/dockerx"
)

func (a *App) handleDockerSummary(w http.ResponseWriter, r *http.Request) {
	ok(w, dockerx.SummaryOf())
}

func (a *App) handleDockerContainers(w http.ResponseWriter, r *http.Request) {
	if !dockerx.Available() {
		ok(w, map[string]any{"available": false, "items": []any{}})
		return
	}
	list, err := dockerx.List()
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	stats := dockerx.Stats()
	for i := range list {
		if s, found := stats[list[i].Name]; found {
			list[i].CPU = s.CPU
			list[i].MemUsage = s.MemUsage
			list[i].MemLimit = s.MemLimit
			list[i].MemPercent = s.MemPercent
			list[i].NetIO = s.NetIO
			list[i].BlockIO = s.BlockIO
			list[i].PIDs = s.PIDs
		}
	}
	ok(w, map[string]any{"available": true, "items": list})
}

func (a *App) handleDockerAction(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	action := r.PathValue("action")
	if err := dockerx.Action(id, action); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, nil)
}

func (a *App) handleDockerLogs(w http.ResponseWriter, r *http.Request) {
	tail := 200
	if v := r.URL.Query().Get("tail"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 5000 {
			tail = n
		}
	}
	logs, err := dockerx.Logs(r.PathValue("id"), tail)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, map[string]any{"logs": logs})
}

func (a *App) handleDockerImages(w http.ResponseWriter, r *http.Request) {
	if !dockerx.Available() {
		ok(w, map[string]any{"available": false, "items": []any{}})
		return
	}
	images, err := dockerx.Images()
	if err != nil {
		fail(w, http.StatusInternalServerError, err.Error())
		return
	}
	ok(w, map[string]any{"available": true, "items": images})
}

func (a *App) handleDockerPull(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Image string `json:"image"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	out, err := dockerx.Pull(req.Image)
	if err != nil {
		fail(w, http.StatusBadRequest, out+"\n"+err.Error())
		return
	}
	ok(w, map[string]any{"log": out})
}
