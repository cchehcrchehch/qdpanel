package ai

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"qdpanel/internal/capability"
	"qdpanel/internal/dockerx"
	"qdpanel/internal/kvmx"
	"qdpanel/internal/kvstore"
	"qdpanel/internal/netx"
	"qdpanel/internal/sysinfo"
)

type Agent struct {
	store *kvstore.Store
	mon   *sysinfo.Collector
	caps  *capability.Detector
}

func New(store *kvstore.Store, mon *sysinfo.Collector, caps *capability.Detector) *Agent {
	return &Agent{store: store, mon: mon, caps: caps}
}

func (a *Agent) aiConfig() (bool, string, string, string) {
	var enabled bool
	var base, model, key string
	a.store.View(func(s *kvstore.State) {
		enabled = s.Settings.AIEnabled
		base = s.Settings.AIBaseURL
		model = s.Settings.AIModel
		key = s.Settings.AIAPIKey
	})
	return enabled, base, model, key
}

func (a *Agent) systemPrompt() string {
	var custom string
	a.store.View(func(s *kvstore.State) { custom = s.Settings.AISystemPrompt })
	if strings.TrimSpace(custom) != "" {
		return custom
	}
	return "你是 QdPanel 的服务器运维助手。回答使用简体中文，先给结论再给依据；" +
		"涉及数据时优先调用工具获取实况，不要凭空猜测；只做只读诊断，不编造未执行的操作结果；" +
		"需要改变系统状态时，给出建议和对应面板页面位置，由用户自行操作。"
}

func noParams() map[string]any {
	return map[string]any{"type": "object", "properties": map[string]any{}}
}

func (a *Agent) Tools() []ToolDef {
	defs := []struct {
		name   string
		desc   string
		params map[string]any
	}{
		{"system_overview", "获取主机概览：CPU 使用率与核数、内存与 swap、负载、运行时长、系统版本", noParams()},
		{"disk_usage", "获取磁盘挂载点与使用率", noParams()},
		{"capabilities", "获取已安装/可用的组件能力（Docker、KVM、LXC、Nginx、组网等）与兼容性", noParams()},
		{"list_containers", "列出 Docker 容器及状态、镜像、端口（Docker 未安装时返回提示）", noParams()},
		{"list_vms", "列出 KVM 虚拟机及状态、配置（KVM 不可用时返回原因）", noParams()},
		{"list_sites", "列出面板中配置的网站与反向代理站点", noParams()},
		{"list_nodes", "列出数据中心已登记的服务器节点与分组", noParams()},
		{"firewall_rules", "获取当前防火墙规则摘要", noParams()},
	}
	out := make([]ToolDef, 0, len(defs))
	for _, d := range defs {
		var t ToolDef
		t.Type = "function"
		t.Function.Name = d.name
		t.Function.Description = d.desc
		t.Function.Parameters = d.params
		out = append(out, t)
	}
	return out
}

const maxToolResult = 4000

func (a *Agent) RunTool(name, args string) string {
	out, err := a.runTool(name)
	if err != nil {
		return fmt.Sprintf(`{"error":%q}`, err.Error())
	}
	if len(out) > maxToolResult {
		out = out[:maxToolResult] + `...(已截断)`
	}
	return out
}

func (a *Agent) runTool(name string) (string, error) {
	switch name {
	case "system_overview":
		ov := a.mon.Collect()
		return toJSON(map[string]any{
			"hostname": ov.Hostname,
			"os":       ov.OS,
			"kernel":   ov.Kernel,
			"arch":     ov.CPU.Arch,
			"uptime_s": ov.Uptime,
			"cpu": map[string]any{
				"usage_percent": ov.CPU.Usage,
				"cores":         ov.CPU.Cores,
				"model":         ov.CPU.Model,
				"load":          ov.CPU.Load,
				"temp_c":        ov.CPU.Temp,
			},
			"memory": map[string]any{
				"total":      ov.Mem.Total,
				"used":       ov.Mem.Used,
				"available":  ov.Mem.Available,
				"usage_pct":  ov.Mem.Usage,
				"swap_total": ov.Mem.SwapTotal,
				"swap_used":  ov.Mem.SwapUsed,
			},
			"network": ov.Net,
		})
	case "disk_usage":
		ov := a.mon.Collect()
		return toJSON(ov.Disks)
	case "capabilities":
		list := make([]map[string]any, 0)
		for _, f := range a.caps.All() {
			list = append(list, map[string]any{
				"key": f.Key, "name": f.Name, "compatible": f.Compatible,
				"installed": f.Installed, "version": f.Version, "reason": f.Reason,
			})
		}
		return toJSON(list)
	case "list_containers":
		if !dockerx.Available() {
			return `{"available":false,"reason":"Docker 未安装或守护进程不可用"}`, nil
		}
		list, err := dockerx.List()
		if err != nil {
			return "", err
		}
		items := make([]map[string]any, 0, len(list))
		for _, c := range list {
			items = append(items, map[string]any{
				"name": c.Name, "image": c.Image, "state": c.State, "status": c.Status, "ports": c.Ports,
			})
		}
		return toJSON(map[string]any{"available": true, "containers": items})
	case "list_vms":
		feat, _ := a.caps.Get("kvm")
		if !feat.Compatible {
			return toJSON(map[string]any{"compatible": false, "reason": feat.Reason})
		}
		if !kvmx.Available() {
			return `{"compatible":true,"installed":false,"reason":"KVM/libvirt 未安装"}`, nil
		}
		vms, err := kvmx.List()
		if err != nil {
			return "", err
		}
		return toJSON(vms)
	case "list_sites":
		var sites []kvstore.Site
		a.store.View(func(s *kvstore.State) { sites = append(sites, s.Sites...) })
		items := make([]map[string]any, 0, len(sites))
		for _, s := range sites {
			items = append(items, map[string]any{
				"name": s.Name, "type": s.Type, "domains": s.Domains,
				"root": s.Root, "upstream": s.Upstream, "enabled": s.Enabled,
			})
		}
		return toJSON(items)
	case "list_nodes":
		var nodes []kvstore.Node
		a.store.View(func(s *kvstore.State) { nodes = append(nodes, s.Nodes...) })
		return toJSON(nodes)
	case "firewall_rules":
		fw := netx.Firewall()
		items := make([]map[string]any, 0, len(fw.Rules))
		for _, r := range fw.Rules {
			items = append(items, map[string]any{
				"chain": r.Chain, "proto": r.Proto, "port": r.Port, "source": r.Source, "target": r.Target,
			})
		}
		return toJSON(map[string]any{"backend": fw.Backend, "installed": fw.Installed, "rules": items})
	}
	return "", fmt.Errorf("未知工具: %s", name)
}

func toJSON(v any) (string, error) {
	raw, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	return string(raw), nil
}

// Chat 执行一次对话（含工具循环），最终回答通过 emit("delta") 分块下发
func (a *Agent) Chat(history []Message, userMsg string, emit func(string, any)) (string, error) {
	base, model, key, err := a.configured()
	if err != nil {
		return "", err
	}
	messages := make([]Message, 0, len(history)+2)
	messages = append(messages, Message{Role: "system", Content: a.systemPrompt()})
	messages = append(messages, history...)
	messages = append(messages, Message{Role: "user", Content: userMsg})

	tools := a.Tools()
	for round := 0; round < 6; round++ {
		msg, err := a.chatOnce(base, key, model, messages, tools)
		if err != nil {
			return "", err
		}
		if len(msg.ToolCalls) == 0 {
			text := strings.TrimSpace(msg.Content)
			if text == "" {
				text = "（模型未返回内容）"
			}
			streamText(text, emit)
			return text, nil
		}
		messages = append(messages, msg)
		for _, tc := range msg.ToolCalls {
			emit("tool", map[string]any{"name": tc.Function.Name, "arguments": tc.Function.Arguments})
			result := a.RunTool(tc.Function.Name, tc.Function.Arguments)
			messages = append(messages, Message{
				Role: "tool", ToolCallID: tc.ID, Content: result,
			})
		}
	}
	text := "工具调用轮次过多，已停止。请把问题拆成更小的步骤。"
	streamText(text, emit)
	return text, nil
}

func streamText(text string, emit func(string, any)) {
	runes := []rune(text)
	const chunk = 20
	for i := 0; i < len(runes); i += chunk {
		end := i + chunk
		if end > len(runes) {
			end = len(runes)
		}
		emit("delta", map[string]any{"content": string(runes[i:end])})
		time.Sleep(15 * time.Millisecond)
	}
}
