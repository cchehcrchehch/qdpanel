package api

import (
	"net/http"
	"strconv"
)

// handleAudit 返回最近的操作审计记录（管理员）
func (a *App) handleAudit(w http.ResponseWriter, r *http.Request) {
	limit := 200
	if v := r.URL.Query().Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 1000 {
			limit = n
		}
	}
	ok(w, map[string]any{"items": a.audit.List(limit)})
}
