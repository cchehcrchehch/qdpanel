package api

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"qdpanel/internal/ddns"
	"qdpanel/internal/kvstore"
)

type ddnsView struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Provider   string `json:"provider"`
	Domain     string `json:"domain"`
	RecordType string `json:"record_type"`
	ZoneID     string `json:"zone_id"`
	RecordID   string `json:"record_id"`
	Webhook    string `json:"webhook"`
	HasToken   bool   `json:"has_token"`
	Enabled    bool   `json:"enabled"`
	LastIP     string `json:"last_ip"`
	LastUpdate int64  `json:"last_update"`
	Status     string `json:"status"`
}

func toDDNSView(r kvstore.DDNSRecord) ddnsView {
	return ddnsView{
		ID: r.ID, Name: r.Name, Provider: r.Provider, Domain: r.Domain,
		RecordType: r.RecordType, ZoneID: r.ZoneID, RecordID: r.RecordID,
		Webhook: r.Webhook, HasToken: r.Token != "", Enabled: r.Enabled,
		LastIP: r.LastIP, LastUpdate: r.LastUpdate, Status: r.Status,
	}
}

func (a *App) handleDDNSRecords(w http.ResponseWriter, r *http.Request) {
	list := make([]ddnsView, 0)
	a.store.View(func(s *kvstore.State) {
		for _, item := range s.DDNS {
			list = append(list, toDDNSView(item))
		}
	})
	ok(w, map[string]any{"items": list})
}

type ddnsRequest struct {
	Name       string `json:"name"`
	Provider   string `json:"provider"`
	Domain     string `json:"domain"`
	RecordType string `json:"record_type"`
	ZoneID     string `json:"zone_id"`
	RecordID   string `json:"record_id"`
	Token      string `json:"token"`
	Webhook    string `json:"webhook"`
	Enabled    bool   `json:"enabled"`
}

func (req ddnsRequest) validate() error {
	if strings.TrimSpace(req.Name) == "" {
		return errors.New("请填写记录名称")
	}
	if req.Provider != "cloudflare" && req.Provider != "dnspod" && req.Provider != "namesilo" && req.Provider != "aliyun" && req.Provider != "huaweicloud" && req.Provider != "webhook" {
		return errors.New("服务商仅支持 cloudflare / dnspod / namesilo / aliyun / huaweicloud / webhook")
	}
	if req.Provider != "webhook" {
		if strings.TrimSpace(req.Domain) == "" {
			return errors.New("请填写域名")
		}
	}
	if req.Provider == "webhook" {
		if req.Webhook == "" {
			return errors.New("请填写 Webhook 地址")
		}
		if !strings.HasPrefix(req.Webhook, "http://") && !strings.HasPrefix(req.Webhook, "https://") {
			return errors.New("Webhook 需以 http:// 或 https:// 开头")
		}
		if _, err := url.Parse(req.Webhook); err != nil {
			return errors.New("Webhook 地址不合法")
		}
	}
	return nil
}

func (a *App) handleDDNSCreate(w http.ResponseWriter, r *http.Request) {
	var req ddnsRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := req.validate(); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	rec := kvstore.DDNSRecord{
		ID: "ddns-" + shortID(), Name: strings.TrimSpace(req.Name), Provider: req.Provider,
		Domain: strings.TrimSpace(req.Domain), RecordType: strings.TrimSpace(req.RecordType),
		ZoneID: strings.TrimSpace(req.ZoneID), RecordID: strings.TrimSpace(req.RecordID),
		Token: req.Token, Webhook: strings.TrimSpace(req.Webhook), Enabled: req.Enabled,
	}
	if rec.RecordType == "" {
		rec.RecordType = "A"
	}
	a.store.Update(func(s *kvstore.State) error {
		s.DDNS = append(s.DDNS, rec)
		return nil
	})
	ok(w, toDDNSView(rec))
}

func (a *App) handleDDNSUpdate(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req ddnsRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if err := req.validate(); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	var missing bool
	a.store.Update(func(s *kvstore.State) error {
		for i := range s.DDNS {
			if s.DDNS[i].ID != id {
				continue
			}
			s.DDNS[i].Name = strings.TrimSpace(req.Name)
			s.DDNS[i].Provider = req.Provider
			s.DDNS[i].Domain = strings.TrimSpace(req.Domain)
			s.DDNS[i].RecordType = req.RecordType
			if s.DDNS[i].RecordType == "" {
				s.DDNS[i].RecordType = "A"
			}
			s.DDNS[i].ZoneID = strings.TrimSpace(req.ZoneID)
			s.DDNS[i].RecordID = strings.TrimSpace(req.RecordID)
			s.DDNS[i].Webhook = strings.TrimSpace(req.Webhook)
			s.DDNS[i].Enabled = req.Enabled
			if req.Token != "" {
				s.DDNS[i].Token = req.Token
			}
			return nil
		}
		missing = true
		return nil
	})
	if missing {
		fail(w, http.StatusNotFound, "记录不存在")
		return
	}
	ok(w, nil)
}

func (a *App) handleDDNSDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var missing = true
	a.store.Update(func(s *kvstore.State) error {
		out := s.DDNS[:0]
		for _, item := range s.DDNS {
			if item.ID == id {
				missing = false
				continue
			}
			out = append(out, item)
		}
		s.DDNS = out
		return nil
	})
	if missing {
		fail(w, http.StatusNotFound, "记录不存在")
		return
	}
	ok(w, nil)
}

func (a *App) syncDDNS(id string) (kvstore.DDNSRecord, error) {
	var rec kvstore.DDNSRecord
	a.store.View(func(s *kvstore.State) {
		for _, item := range s.DDNS {
			if item.ID == id {
				rec = item
			}
		}
	})
	if rec.ID == "" {
		return rec, errors.New("记录不存在")
	}
	ip, err := ddns.Sync(rec, "")
	now := time.Now().Unix()
	status := "success"
	if err != nil {
		status = "failed"
	}
	a.store.Update(func(s *kvstore.State) error {
		for i := range s.DDNS {
			if s.DDNS[i].ID == id {
				if ip != "" {
					s.DDNS[i].LastIP = ip
				}
				s.DDNS[i].LastUpdate = now
				s.DDNS[i].Status = status
			}
		}
		return nil
	})
	if err != nil {
		return rec, err
	}
	return rec, nil
}

func (a *App) handleDDNSSyncOne(w http.ResponseWriter, r *http.Request) {
	rec, err := a.syncDDNS(r.PathValue("id"))
	if err != nil {
		fail(w, http.StatusBadGateway, "同步失败: "+err.Error())
		return
	}
	ok(w, toDDNSView(rec))
}

func (a *App) handleDDNSSyncAll(w http.ResponseWriter, r *http.Request) {
	var ids []string
	a.store.View(func(s *kvstore.State) {
		for _, item := range s.DDNS {
			if item.Enabled {
				ids = append(ids, item.ID)
			}
		}
	})
	if len(ids) == 0 {
		ok(w, map[string]any{"synced": 0, "message": "没有启用的记录"})
		return
	}
	failed := 0
	for _, id := range ids {
		if _, err := a.syncDDNS(id); err != nil {
			failed++
		}
	}
	ok(w, map[string]any{"synced": len(ids) - failed, "failed": failed})
}

func (a *App) handleDDNSStatus(w http.ResponseWriter, r *http.Request) {
	ip, err := ddns.PublicIP()
	if err != nil {
		ok(w, map[string]any{"ip": "", "error": err.Error()})
		return
	}
	ok(w, map[string]any{"ip": ip})
}

// StartDDNSScheduler 定时同步启用的记录
func (a *App) StartDDNSScheduler(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			var ids []string
			a.store.View(func(s *kvstore.State) {
				for _, item := range s.DDNS {
					if item.Enabled {
						ids = append(ids, item.ID)
					}
				}
			})
			for _, id := range ids {
				_, _ = a.syncDDNS(id)
			}
		}
	}()
}
