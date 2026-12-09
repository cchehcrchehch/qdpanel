package api

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"time"

	"qdpanel/internal/kvstore"
	"qdpanel/internal/netx"
)

func (a *App) handleInterfaces(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{"items": netx.Interfaces()})
}

func (a *App) handleFirewall(w http.ResponseWriter, r *http.Request) {
	ok(w, netx.Firewall())
}

var protoPattern = regexp.MustCompile(`^(tcp|udp)$`)

func (a *App) handleAddFirewallRule(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Proto   string `json:"proto"`
		Port    string `json:"port"`
		Source  string `json:"source"`
		Action  string `json:"action"`
		Comment string `json:"comment"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if !protoPattern.MatchString(req.Proto) {
		fail(w, http.StatusBadRequest, "协议仅支持 tcp 或 udp")
		return
	}
	if !portPattern.MatchString(req.Port) {
		fail(w, http.StatusBadRequest, "端口格式不正确")
		return
	}
	if req.Action == "" {
		req.Action = "ACCEPT"
	}
	if req.Action != "ACCEPT" && req.Action != "DROP" {
		fail(w, http.StatusBadRequest, "动作仅支持 ACCEPT 或 DROP")
		return
	}
	if err := netx.AddRule(req.Proto, req.Port, req.Source, req.Action, req.Comment); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, netx.Firewall())
}

var portPattern = regexp.MustCompile(`^[0-9]{1,5}(:[0-9]{1,5})?$`)

func (a *App) handleDeleteFirewallRule(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Raw string `json:"raw"`
	}
	if err := decode(r, &req); err != nil || req.Raw == "" {
		fail(w, http.StatusBadRequest, "参数错误")
		return
	}
	if err := netx.DeleteRule(req.Raw); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, netx.Firewall())
}

func (a *App) handleForwards(w http.ResponseWriter, r *http.Request) {
	var list []kvstore.Forward
	a.store.View(func(s *kvstore.State) { list = append(list, s.Forwards...) })
	ok(w, map[string]any{"items": list})
}

func (a *App) handleAddForward(w http.ResponseWriter, r *http.Request) {
	var req kvstore.Forward
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if req.Proto == "" {
		req.Proto = "tcp"
	}
	if !protoPattern.MatchString(req.Proto) {
		fail(w, http.StatusBadRequest, "协议仅支持 tcp 或 udp")
		return
	}
	if req.Source < 1 || req.Source > 65535 || req.TargetPort < 1 || req.TargetPort > 65535 {
		fail(w, http.StatusBadRequest, "端口范围 1-65535")
		return
	}
	if req.TargetAddr == "" {
		fail(w, http.StatusBadRequest, "目标地址不能为空")
		return
	}
	req.ID = "fwd-" + shortID()
	req.Enabled = true
	if err := netx.ApplyForward(req.Proto, req.Source, req.TargetAddr, req.TargetPort); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	a.store.Update(func(s *kvstore.State) error {
		s.Forwards = append(s.Forwards, req)
		return nil
	})
	ok(w, req)
}

func (a *App) handleDeleteForward(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var target *kvstore.Forward
	a.store.View(func(s *kvstore.State) {
		for i := range s.Forwards {
			if s.Forwards[i].ID == id {
				cp := s.Forwards[i]
				target = &cp
			}
		}
	})
	if target == nil {
		fail(w, http.StatusNotFound, "转发规则不存在")
		return
	}
	netx.RemoveForward(target.Proto, target.Source, target.TargetAddr, target.TargetPort)
	a.store.Update(func(s *kvstore.State) error {
		out := s.Forwards[:0]
		for _, f := range s.Forwards {
			if f.ID != id {
				out = append(out, f)
			}
		}
		s.Forwards = out
		return nil
	})
	ok(w, nil)
}

func (a *App) handleMeshProviders(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{"items": netx.MeshProviders()})
}

func (a *App) handleMeshAction(w http.ResponseWriter, r *http.Request) {
	key := r.PathValue("key")
	action := r.PathValue("action")
	if action != "start" && action != "stop" {
		fail(w, http.StatusBadRequest, "仅支持 start / stop")
		return
	}
	if err := netx.MeshAction(key, action); err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	ok(w, map[string]any{"items": netx.MeshProviders()})
}

func (a *App) handleFRP(w http.ResponseWriter, r *http.Request) {
	ok(w, netx.FRP())
}

func (a *App) handleNodeJoinKey(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	name := strings.TrimSpace(req.Name)
	if name == "" {
		name = "节点接入"
	}
	item := a.createNodeKey(name)
	ok(w, map[string]any{"key": item.Key, "id": item.ID, "created_at": item.CreatedAt})
}

func (a *App) handleCreateNode(w http.ResponseWriter, r *http.Request) {
	var req kvstore.Node
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Addr) == "" {
		fail(w, http.StatusBadRequest, "名称与地址不能为空")
		return
	}
	if strings.TrimSpace(req.JoinKey) == "" {
		fail(w, http.StatusBadRequest, "请先生成动态密钥")
		return
	}
	valid := false
	a.store.View(func(s *kvstore.State) {
		for _, k := range s.PairKeys {
			if k.Key == req.JoinKey && k.Type == "node" {
				valid = true
				return
			}
		}
	})
	if !valid {
		fail(w, http.StatusBadRequest, "动态密钥无效或已使用")
		return
	}
	req.ID = "node-" + shortID()
	req.CreatedAt = time.Now().Unix()
	if req.Group == "" {
		req.Group = "默认分组"
	}
	a.store.Update(func(s *kvstore.State) error {
		s.Nodes = append(s.Nodes, req)
		return nil
	})
	ok(w, req)
}

func (a *App) handleNodes(w http.ResponseWriter, r *http.Request) {
	var nodes []kvstore.Node
	a.store.View(func(s *kvstore.State) { nodes = append(nodes, s.Nodes...) })

	// 按子账户的资源池过滤：pools 为空表示不限制
	username := r.Header.Get("X-Qd-User")
	var allowed map[string]bool
	a.store.View(func(s *kvstore.State) {
		if u, ok := s.Users[username]; ok && len(u.Pools) > 0 {
			allowed = make(map[string]bool, len(u.Pools))
			for _, p := range u.Pools {
				allowed[p] = true
			}
		}
	})
	type view struct {
		kvstore.Node
		Online bool  `json:"online"`
		RTT    int64 `json:"rtt_ms"`
	}
	items := make([]view, 0, len(nodes))
	for _, n := range nodes {
		if allowed != nil && !allowed[n.Group] {
			continue
		}
		st := netx.ProbeNode(n.Addr)
		items = append(items, view{Node: n, Online: st.Online, RTT: st.RTT})
	}
	ok(w, map[string]any{"items": items})
}

// handleResourcePools 返回可分配的资源池（数据中心分组）
func (a *App) handleResourcePools(w http.ResponseWriter, r *http.Request) {
	set := map[string]bool{}
	a.store.View(func(s *kvstore.State) {
		for _, n := range s.Nodes {
			if strings.TrimSpace(n.Group) != "" {
				set[n.Group] = true
			}
		}
	})
	list := make([]string, 0, len(set))
	for k := range set {
		list = append(list, k)
	}
	sort.Strings(list)
	ok(w, map[string]any{"items": list})
}

func (a *App) handleDeleteNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a.store.Update(func(s *kvstore.State) error {
		out := s.Nodes[:0]
		for _, n := range s.Nodes {
			if n.ID != id {
				out = append(out, n)
			}
		}
		s.Nodes = out
		return nil
	})
	ok(w, nil)
}

func (a *App) handleProbeNode(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var addr string
	a.store.View(func(s *kvstore.State) {
		for _, n := range s.Nodes {
			if n.ID == id {
				addr = n.Addr
			}
		}
	})
	if addr == "" {
		fail(w, http.StatusNotFound, "节点不存在")
		return
	}
	ok(w, netx.ProbeNode(addr))
}

func shortID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)[:8]
}
