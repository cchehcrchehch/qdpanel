package api

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"qdpanel/internal/kvstore"
)

const clusterCredentialHeader = "QDPANEL_CLUSTER_ACCESS_V1"

// handleClusterAccessToken 被控端生成一次性接入凭据（5 分钟有效）
func (a *App) handleClusterAccessToken(w http.ResponseWriter, r *http.Request) {
	token := newPairKey()
	now := time.Now()
	item := kvstore.AccessToken{
		Token:     token,
		CreatedAt: now.Unix(),
		ExpiresAt: now.Add(5 * time.Minute).Unix(),
	}
	a.store.Update(func(s *kvstore.State) error {
		// 清理过期 token
		alive := s.AccessTokens[:0]
		for _, t := range s.AccessTokens {
			if t.ExpiresAt > now.Unix() {
				alive = append(alive, t)
			}
		}
		s.AccessTokens = append(alive, item)
		return nil
	})

	base := "http://" + r.Host
	if r.TLS != nil {
		base = "https://" + r.Host
	}
	entry := ""
	a.store.View(func(s *kvstore.State) { entry = strings.Trim(s.Settings.SecurityEntry, "/") })
	if entry != "" {
		base += "/" + entry
	}
	credential := strings.Join([]string{clusterCredentialHeader, base, "qdp." + token}, "\n")
	ok(w, map[string]any{
		"credential": credential,
		"expires_at": item.ExpiresAt,
		"url":        base,
	})
}

// handleClusterVerify 被控端校验凭据，并记录已授权控制端
func (a *App) handleClusterVerify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Token      string `json:"token"`
		Controller string `json:"controller"`
	}
	if err := decode(r, &req); err != nil || strings.TrimSpace(req.Token) == "" {
		fail(w, http.StatusBadRequest, "缺少授权码")
		return
	}
	token := strings.TrimPrefix(strings.TrimSpace(req.Token), "qdp.")
	now := time.Now().Unix()
	valid := false
	a.store.Update(func(s *kvstore.State) error {
		for i := range s.AccessTokens {
			t := &s.AccessTokens[i]
			if t.Token != token {
				continue
			}
			if t.Used || t.ExpiresAt < now {
				return nil
			}
			t.Used = true
			valid = true
			controller := strings.TrimSpace(req.Controller)
			if controller == "" {
				controller = "未命名控制端"
			}
			addr := r.RemoteAddr
			if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
				addr = host
			}
			s.Grants = append(s.Grants, kvstore.Grant{
				ID:         "grant-" + shortID(),
				Controller: controller,
				Address:    addr,
				CreatedAt:  now,
			})
			return nil
		}
		return nil
	})
	if !valid {
		fail(w, http.StatusUnauthorized, "授权码无效、已使用或已过期")
		return
	}
	ok(w, map[string]any{"valid": true})
}

func (a *App) handleClusterGrants(w http.ResponseWriter, r *http.Request) {
	var list []kvstore.Grant
	a.store.View(func(s *kvstore.State) { list = append(list, s.Grants...) })
	if list == nil {
		list = []kvstore.Grant{}
	}
	ok(w, map[string]any{"items": list})
}

func (a *App) handleClusterRevoke(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	found := false
	a.store.Update(func(s *kvstore.State) error {
		out := s.Grants[:0]
		for _, g := range s.Grants {
			if g.ID == id {
				found = true
				continue
			}
			out = append(out, g)
		}
		s.Grants = out
		return nil
	})
	if !found {
		fail(w, http.StatusNotFound, "授权记录不存在")
		return
	}
	ok(w, nil)
}

// parseCredential 解析接入凭据（3 行：标识 / URL / 一次性码）
func parseCredential(credential string) (base, token string, err error) {
	lines := strings.Split(strings.ReplaceAll(credential, "\r\n", "\n"), "\n")
	cleaned := make([]string, 0, len(lines))
	for _, l := range lines {
		if strings.TrimSpace(l) != "" {
			cleaned = append(cleaned, strings.TrimSpace(l))
		}
	}
	if len(cleaned) < 3 {
		return "", "", errors.New("接入凭据格式不正确，请完整粘贴")
	}
	if cleaned[0] != clusterCredentialHeader {
		return "", "", errors.New("接入凭据标识不匹配")
	}
	base = strings.TrimRight(cleaned[1], "/")
	if _, err := url.Parse(base); err != nil {
		return "", "", errors.New("接入凭据中的地址无效")
	}
	token = strings.TrimPrefix(cleaned[2], "qdp.")
	if token == "" {
		return "", "", errors.New("接入凭据缺少授权码")
	}
	return base, token, nil
}

// handleJoinNode 控制端：粘贴凭据接入主机
func (a *App) handleJoinNode(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name       string `json:"name"`
		Credential string `json:"credential"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	base, token, err := parseCredential(req.Credential)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}

	hostname, _ := os.Hostname()
	payload, _ := json.Marshal(map[string]string{"token": token, "controller": hostname})
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Post(base+"/api/cluster/verify", "application/json", strings.NewReader(string(payload)))
	if err != nil {
		fail(w, http.StatusBadGateway, "无法连接目标主机: "+err.Error())
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		fail(w, http.StatusUnauthorized, "目标主机拒绝了该凭据（无效、已使用或已过期）")
		return
	}

	parsed, _ := url.Parse(base)
	addr := parsed.Host
	if parsed.Port() == "" {
		if parsed.Scheme == "https" {
			addr = parsed.Hostname() + ":443"
		} else {
			addr = parsed.Hostname() + ":80"
		}
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = parsed.Hostname()
	}
	node := kvstore.Node{
		ID:        "node-" + shortID(),
		Name:      name,
		Addr:      addr,
		Group:     "默认分组",
		Joined:    true,
		CreatedAt: time.Now().Unix(),
	}
	a.store.Update(func(s *kvstore.State) error {
		s.Nodes = append(s.Nodes, node)
		return nil
	})
	ok(w, node)
}
