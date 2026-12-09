package api

import (
	"net/http"
	"strings"
	"time"

	"qdpanel/internal/kvstore"
	"qdpanel/internal/webx"
)

func (a *App) handleNginx(w http.ResponseWriter, r *http.Request) {
	ok(w, webx.Nginx())
}

func (a *App) handleNginxReload(w http.ResponseWriter, r *http.Request) {
	if err := webx.Reload(); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, webx.Nginx())
}

func (a *App) handleSites(w http.ResponseWriter, r *http.Request) {
	var sites []kvstore.Site
	a.store.View(func(s *kvstore.State) { sites = append(sites, s.Sites...) })
	ok(w, map[string]any{"items": webx.ListSites(sites), "nginx": webx.Nginx()})
}

func (a *App) handleCreateSite(w http.ResponseWriter, r *http.Request) {
	var req kvstore.Site
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		fail(w, http.StatusBadRequest, "站点名称不能为空")
		return
	}
	if req.Type != "static" && req.Type != "proxy" {
		fail(w, http.StatusBadRequest, "站点类型仅支持 static 或 proxy")
		return
	}
	if req.Type == "proxy" && !strings.HasPrefix(req.Upstream, "http://") && !strings.HasPrefix(req.Upstream, "https://") {
		fail(w, http.StatusBadRequest, "反向代理地址需以 http:// 或 https:// 开头")
		return
	}
	req.ID = "site-" + shortID()
	req.CreatedAt = time.Now().Unix()
	req.Enabled = true
	if err := webx.ApplySite(req); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	a.store.Update(func(s *kvstore.State) error {
		s.Sites = append(s.Sites, req)
		return nil
	})
	ok(w, req)
}

func (a *App) handleDeleteSite(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var target *kvstore.Site
	a.store.View(func(s *kvstore.State) {
		for i := range s.Sites {
			if s.Sites[i].ID == id {
				cp := s.Sites[i]
				target = &cp
			}
		}
	})
	if target == nil {
		fail(w, http.StatusNotFound, "站点不存在")
		return
	}
	if err := webx.RemoveSite(*target); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	a.store.Update(func(s *kvstore.State) error {
		out := s.Sites[:0]
		for _, site := range s.Sites {
			if site.ID != id {
				out = append(out, site)
			}
		}
		s.Sites = out
		return nil
	})
	ok(w, nil)
}

func (a *App) handleToggleSite(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var updated kvstore.Site
	var found bool
	a.store.View(func(s *kvstore.State) {
		for _, site := range s.Sites {
			if site.ID == id {
				updated = site
				found = true
			}
		}
	})
	if !found {
		fail(w, http.StatusNotFound, "站点不存在")
		return
	}
	updated.Enabled = !updated.Enabled
	if updated.Enabled {
		if err := webx.ApplySite(updated); err != nil {
			fail(w, http.StatusBadRequest, err.Error())
			return
		}
	} else if err := webx.RemoveSite(updated); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	a.store.Update(func(s *kvstore.State) error {
		for i := range s.Sites {
			if s.Sites[i].ID == id {
				s.Sites[i].Enabled = updated.Enabled
			}
		}
		return nil
	})
	ok(w, updated)
}
