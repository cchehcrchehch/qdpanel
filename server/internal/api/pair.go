package api

import (
	"crypto/rand"
	"encoding/base32"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"qdpanel/internal/kvstore"
)

func newPairKey() string {
	buf := make([]byte, 15)
	_, _ = rand.Read(buf)
	raw := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf)
	parts := make([]string, 0, 3)
	for i := 0; i < len(raw) && len(parts) < 3; i += 8 {
		end := i + 8
		if end > len(raw) {
			end = len(raw)
		}
		parts = append(parts, raw[i:end])
	}
	return strings.Join(parts, "-")
}

type pairKeyView struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Key       string `json:"key"`
	Preview   string `json:"preview"`
	Username  string `json:"username"`
	CreatedAt int64  `json:"created_at"`
	LastUsed  int64  `json:"last_used"`
}

func (a *App) handlePairKeys(w http.ResponseWriter, r *http.Request) {
	list := make([]pairKeyView, 0)
	a.store.View(func(s *kvstore.State) {
		for _, k := range s.PairKeys {
			preview := k.Key
			if len(preview) > 8 {
				preview = preview[:8] + "****"
			}
			list = append(list, pairKeyView{
				ID: k.ID, Name: k.Name, Preview: preview, Username: k.Username,
				CreatedAt: k.CreatedAt, LastUsed: k.LastUsed,
			})
		}
	})
	ok(w, map[string]any{"items": list})
}

func (a *App) createPairKey(name, username string) kvstore.PairKey {
	now := time.Now().Unix()
	item := kvstore.PairKey{
		ID:        "pk-" + shortID(),
		Name:      name,
		Key:       newPairKey(),
		Type:      "account",
		Username:  username,
		CreatedAt: now,
	}
	a.store.Update(func(s *kvstore.State) error {
		s.PairKeys = append(s.PairKeys, item)
		return nil
	})
	return item
}

// createNodeKey 生成集群节点接入用的动态密钥
func (a *App) createNodeKey(name string) kvstore.PairKey {
	now := time.Now().Unix()
	item := kvstore.PairKey{
		ID:        "nk-" + shortID(),
		Name:      name,
		Key:       newPairKey(),
		Type:      "node",
		CreatedAt: now,
	}
	a.store.Update(func(s *kvstore.State) error {
		s.PairKeys = append(s.PairKeys, item)
		return nil
	})
	return item
}

func (a *App) handlePairKeyCreate(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Username string `json:"username"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		req.Name = "子面板密钥"
	}
	item := a.createPairKey(strings.TrimSpace(req.Name), strings.TrimSpace(req.Username))
	ok(w, pairKeyView{
		ID: item.ID, Name: item.Name, Key: item.Key,
		CreatedAt: item.CreatedAt,
	})
}

func (a *App) handlePairKeyDelete(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var found bool
	a.store.Update(func(s *kvstore.State) error {
		out := s.PairKeys[:0]
		for _, k := range s.PairKeys {
			if k.ID == id {
				found = true
				continue
			}
			out = append(out, k)
		}
		s.PairKeys = out
		return nil
	})
	if !found {
		fail(w, http.StatusNotFound, "密钥不存在")
		return
	}
	ok(w, nil)
}

// handlePairVerify 公开接口：子面板登录时校验认证密钥
func (a *App) handlePairVerify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Key string `json:"key"`
	}
	if err := decode(r, &req); err != nil || strings.TrimSpace(req.Key) == "" {
		fail(w, http.StatusBadRequest, "缺少认证密钥")
		return
	}
	key := strings.TrimSpace(req.Key)
	now := time.Now().Unix()
	var matched bool
	a.store.Update(func(s *kvstore.State) error {
		for i := range s.PairKeys {
			if s.PairKeys[i].Key != key {
				continue
			}
			if s.PairKeys[i].ExpiresAt > 0 && s.PairKeys[i].ExpiresAt < now {
				return nil
			}
			s.PairKeys[i].LastUsed = now
			if s.PairKeys[i].Type == "node" {
				for j := range s.Nodes {
					if s.Nodes[j].JoinKey == key {
						s.Nodes[j].Joined = true
					}
				}
			}
			matched = true
			return nil
		}
		return nil
	})
	if !matched {
		fail(w, http.StatusUnauthorized, "认证密钥无效或已过期")
		return
	}
	ok(w, map[string]any{"valid": true})
}

// verifyWithMaster 子面板调用主面板校验密钥
func (a *App) verifyWithMaster(key string) error {
	if a.cfg.MasterURL == "" {
		return errors.New("子面板未关联主面板，请在安装或启动时指定 -master")
	}
	payload, _ := json.Marshal(map[string]string{"key": key})
	url := strings.TrimRight(a.cfg.MasterURL, "/") + "/api/pair/verify"
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Post(url, "application/json", strings.NewReader(string(payload)))
	if err != nil {
		return fmt.Errorf("无法连接主面板: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return errors.New("认证密钥无效或已过期")
	}
	return nil
}
