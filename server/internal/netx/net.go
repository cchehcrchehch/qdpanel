package netx

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"qdpanel/internal/procutil"
)

type Interface struct {
	Name    string   `json:"name"`
	Addrs   []string `json:"addrs"`
	MAC     string   `json:"mac"`
	State   string   `json:"state"`
	RxBytes uint64   `json:"rx_bytes"`
	TxBytes uint64   `json:"tx_bytes"`
	Virtual bool     `json:"virtual"`
}

type FirewallRule struct {
	ID      string `json:"id"`
	Chain   string `json:"chain"`
	Proto   string `json:"proto"`
	Port    string `json:"port"`
	Source  string `json:"source"`
	Target  string `json:"target"`
	Comment string `json:"comment"`
	Raw     string `json:"raw"`
}

type FirewallState struct {
	Installed bool           `json:"installed"`
	Backend   string         `json:"backend"`
	Enabled   bool           `json:"enabled"`
	Rules     []FirewallRule `json:"rules"`
}

type MeshProvider struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Binary      string `json:"binary"`
	Installed   bool   `json:"installed"`
	Running     bool   `json:"running"`
	Version     string `json:"version"`
	InstallCmd  string `json:"install_cmd"`
	Docs        string `json:"docs"`
}

func Interfaces() []Interface {
	entries, err := os.ReadDir("/sys/class/net")
	if err != nil {
		return nil
	}
	stats := netDevStats()
	out := make([]Interface, 0, len(entries))
	for _, e := range entries {
		name := e.Name()
		itf := Interface{Name: name, Virtual: name != "lo" && (strings.HasPrefix(name, "veth") || strings.HasPrefix(name, "docker") || strings.HasPrefix(name, "br-") || strings.HasPrefix(name, "tun") || strings.HasPrefix(name, "tap") || strings.HasPrefix(name, "mesh") || strings.HasPrefix(name, "wt"))}
		if raw, err := os.ReadFile("/sys/class/net/" + name + "/address"); err == nil {
			itf.MAC = strings.TrimSpace(string(raw))
		}
		if raw, err := os.ReadFile("/sys/class/net/" + name + "/operstate"); err == nil {
			itf.State = strings.TrimSpace(string(raw))
		}
		if s, ok := stats[name]; ok {
			itf.RxBytes, itf.TxBytes = s[0], s[1]
		}
		itf.Addrs = interfaceAddrs(name)
		out = append(out, itf)
	}
	return out
}

func netDevStats() map[string][2]uint64 {
	raw, err := os.ReadFile("/proc/net/dev")
	if err != nil {
		return nil
	}
	out := map[string][2]uint64{}
	for _, line := range strings.Split(string(raw), "\n") {
		i := strings.Index(line, ":")
		if i < 0 {
			continue
		}
		name := strings.TrimSpace(line[:i])
		fields := strings.Fields(line[i+1:])
		if len(fields) < 9 {
			continue
		}
		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)
		out[name] = [2]uint64{rx, tx}
	}
	return out
}

func interfaceAddrs(name string) []string {
	out, err := procutil.Run(3*time.Second, "ip", "-o", "-4", "addr", "show", "dev", name)
	if err != nil || out == "" {
		return nil
	}
	var addrs []string
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		for i, f := range fields {
			if f == "inet" && i+1 < len(fields) {
				addrs = append(addrs, fields[i+1])
			}
		}
	}
	return addrs
}

func Firewall() FirewallState {
	state := FirewallState{Rules: []FirewallRule{}}
	var out string
	var err error
	if procutil.Exists("nft") {
		state.Backend = "nftables"
		out, err = procutil.Run(5*time.Second, "nft", "list", "ruleset")
	} else if procutil.Exists("iptables") {
		state.Backend = "iptables"
		out, err = procutil.Run(5*time.Second, "iptables", "-S")
	}
	if err != nil || out == "" {
		state.Installed = procutil.Exists("iptables") || procutil.Exists("nft")
		return state
	}
	state.Installed = true
	state.Enabled = true
	idx := 0
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "table") || strings.HasPrefix(line, "}") {
			continue
		}
		if !strings.Contains(line, "dport") && !strings.Contains(line, "accept") && !strings.Contains(line, "drop") && !strings.Contains(line, "ACCEPT") && !strings.Contains(line, "DROP") {
			continue
		}
		rule := FirewallRule{Raw: line, Target: "ACCEPT"}
		if strings.Contains(line, "DROP") || strings.Contains(line, "drop") {
			rule.Target = "DROP"
		}
		if p := extractKV(line, "tcp"); p != "" {
			rule.Proto = "tcp"
		}
		if strings.Contains(line, "udp") {
			rule.Proto = "udp"
		}
		rule.Port = extractDport(line)
		rule.Source = extractKV(line, "saddr")
		rule.Chain = extractChain(line)
		idx++
		rule.ID = fmt.Sprintf("rule-%d", idx)
		state.Rules = append(state.Rules, rule)
	}
	return state
}

func extractKV(line, key string) string {
	fields := strings.Fields(line)
	for i, f := range fields {
		if f == key || strings.HasSuffix(f, "."+key) && strings.HasPrefix(f, "meta") {
			if i+1 < len(fields) {
				return strings.Trim(fields[i+1], "{};")
			}
		}
	}
	return ""
}

func extractDport(line string) string {
	fields := strings.Fields(line)
	for i, f := range fields {
		if f == "dport" || strings.HasSuffix(f, "dport") {
			if i+1 < len(fields) {
				return strings.Trim(fields[i+1], "{};")
			}
		}
		if strings.HasPrefix(f, "dport") && strings.Contains(f, "=") {
			return strings.Trim(strings.SplitN(f, "=", 2)[1], "{};")
		}
	}
	return ""
}

func extractChain(line string) string {
	fields := strings.Fields(line)
	for i, f := range fields {
		if f == "chain" && i+1 < len(fields) {
			return fields[i+1]
		}
	}
	if strings.HasPrefix(line, "-A ") && len(fields) > 1 {
		return fields[1]
	}
	return "INPUT"
}

func AddRule(proto, port, source, action, comment string) error {
	if procutil.Exists("nft") && !procutil.Exists("iptables") {
		return errors.New("当前系统使用 nftables，请在「专业设置」中启用 iptables 兼容层")
	}
	if !procutil.Exists("iptables") {
		return errors.New("系统未安装 iptables")
	}
	if port == "" {
		return errors.New("端口不能为空")
	}
	args := []string{"-A", "INPUT", "-p", proto, "--dport", port}
	if source != "" && source != "0.0.0.0/0" {
		args = append(args, "-s", source)
	}
	args = append(args, "-j", action)
	if comment != "" {
		args = append(args, "-m", "comment", "--comment", comment)
	}
	if out, err := procutil.Run(5*time.Second, "iptables", args...); err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

func DeleteRule(raw string) error {
	fields := strings.Fields(raw)
	if len(fields) < 2 || fields[0] != "-A" {
		return errors.New("无效的规则")
	}
	args := append([]string{"-D"}, fields[1:]...)
	if out, err := procutil.Run(5*time.Second, "iptables", args...); err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

func ApplyForward(proto string, sourcePort int, targetAddr string, targetPort int) error {
	if !procutil.Exists("iptables") {
		return errors.New("系统未安装 iptables，无法下发端口转发")
	}
	cmds := [][]string{
		{"-t", "nat", "-A", "PREROUTING", "-p", proto, "--dport", strconv.Itoa(sourcePort), "-j", "DNAT", "--to-destination", fmt.Sprintf("%s:%d", targetAddr, targetPort)},
		{"-t", "nat", "-A", "POSTROUTING", "-d", targetAddr, "-p", proto, "--dport", strconv.Itoa(targetPort), "-j", "MASQUERADE"},
	}
	for _, c := range cmds {
		if out, err := procutil.Run(5*time.Second, "iptables", c...); err != nil {
			return errors.New(strings.TrimSpace(out))
		}
	}
	return nil
}

func RemoveForward(proto string, sourcePort int, targetAddr string, targetPort int) error {
	if !procutil.Exists("iptables") {
		return errors.New("系统未安装 iptables")
	}
	cmds := [][]string{
		{"-t", "nat", "-D", "PREROUTING", "-p", proto, "--dport", strconv.Itoa(sourcePort), "-j", "DNAT", "--to-destination", fmt.Sprintf("%s:%d", targetAddr, targetPort)},
		{"-t", "nat", "-D", "POSTROUTING", "-d", targetAddr, "-p", proto, "--dport", strconv.Itoa(targetPort), "-j", "MASQUERADE"},
	}
	for _, c := range cmds {
		procutil.Run(5*time.Second, "iptables", c...)
	}
	return nil
}

var meshDefs = []MeshProvider{
	{
		Key:         "builtin",
		Name:        "Qd 内置中继",
		Description: "面板自带的轻量中继方案，适合小规模节点互联，无需额外组件",
		Binary:      "",
		InstallCmd:  "",
		Docs:        "https://qdpanel.local/docs/mesh-builtin",
	},
	{
		Key:         "meshlink",
		Name:        "MeshLink",
		Description: "独立会话研发的组网组件，支持 TUN 直连与信令中转",
		Binary:      "meshlink",
		InstallCmd:  "qdpanel-cli net install meshlink",
		Docs:        "https://qdpanel.local/docs/meshlink",
	},
	{
		Key:         "easytier",
		Name:        "EasyTier",
		Description: "开源去中心化组网，支持 P2P、自建中继与多协议互通",
		Binary:      "easytier-core",
		InstallCmd:  "qdpanel-cli net install easytier",
		Docs:        "https://easytier.cn",
	},
	{
		Key:         "frp",
		Name:        "FRP 中转",
		Description: "成熟的反向代理方案，适合内网穿透与固定端口转发",
		Binary:      "frpc",
		InstallCmd:  "qdpanel-cli net install frp",
		Docs:        "https://github.com/fatedier/frp",
	},
}

func MeshProviders() []MeshProvider {
	out := make([]MeshProvider, 0, len(meshDefs))
	for _, def := range meshDefs {
		p := def
		switch p.Key {
		case "builtin":
			p.Installed = true
			p.Running = procutil.Exists("sh") && fileExists("/opt/qdpanel/data/mesh.flag")
		default:
			if p.Binary != "" && procutil.Exists(p.Binary) {
				p.Installed = true
				if v, err := procutil.Run(3*time.Second, p.Binary, "-version"); err == nil && v != "" {
					p.Version = strings.TrimSpace(strings.Split(v, "\n")[0])
				}
				p.Running = processRunning(p.Binary)
			}
		}
		out = append(out, p)
	}
	return out
}

func processRunning(bin string) bool {
	out, err := procutil.Run(3*time.Second, "pgrep", "-f", bin)
	if err != nil || out == "" {
		return false
	}
	pid := strings.TrimSpace(strings.Split(out, "\n")[0])
	if pid == "" {
		return false
	}
	if pid == strconv.Itoa(os.Getpid()) {
		return false
	}
	return true
}

func MeshAction(key, action string) error {
	for _, p := range meshDefs {
		if p.Key != key {
			continue
		}
		if key == "builtin" {
			flag := "/opt/qdpanel/data/mesh.flag"
			if action == "start" {
				return os.WriteFile(flag, []byte(time.Now().Format(time.RFC3339)), 0o600)
			}
			return os.RemoveAll(flag)
		}
		if !procutil.Exists(p.Binary) {
			return fmt.Errorf("%s 尚未安装，请先在应用市场安装", p.Name)
		}
		if action == "start" {
			return os.WriteFile("/opt/qdpanel/data/"+key+".start", []byte(p.Binary), 0o600)
		}
		return os.RemoveAll("/opt/qdpanel/data/" + key + ".start")
	}
	return errors.New("未知的组网方案")
}

type FRPStatus struct {
	Installed bool   `json:"installed"`
	Running   bool   `json:"running"`
	Mode      string `json:"mode"`
	Version   string `json:"version"`
}

func FRP() FRPStatus {
	s := FRPStatus{}
	if procutil.Exists("frpc") || procutil.Exists("frps") {
		s.Installed = true
		s.Mode = "client"
		if procutil.Exists("frps") {
			s.Mode = "server"
		}
		if v, err := procutil.Run(3*time.Second, "frpc", "-v"); err == nil {
			s.Version = strings.TrimSpace(v)
		}
		s.Running = processRunning("frp")
	}
	return s
}

type NodeStatus struct {
	Addr   string `json:"addr"`
	Online bool   `json:"online"`
	RTT    int64  `json:"rtt_ms"`
}

func ProbeNode(addr string) NodeStatus {
	status := NodeStatus{Addr: addr}
	target := addr
	if !strings.Contains(addr, ":") {
		target = addr + ":22"
	}
	start := time.Now()
	if procutil.Exists("nc") {
		if out, err := procutil.Run(3*time.Second, "nc", "-z", "-w", "2", addressHost(target), addressPort(target)); err == nil && out == "" {
			status.Online = true
			status.RTT = time.Since(start).Milliseconds()
			return status
		}
	}
	if _, err := procutil.Run(3*time.Second, "sh", "-c", fmt.Sprintf("timeout 2 sh -c 'echo > /dev/tcp/%s/%s'", addressHost(target), addressPort(target))); err == nil {
		status.Online = true
		status.RTT = time.Since(start).Milliseconds()
	}
	return status
}

func addressHost(addr string) string {
	if i := strings.LastIndex(addr, ":"); i > 0 {
		return addr[:i]
	}
	return addr
}

func addressPort(addr string) string {
	if i := strings.LastIndex(addr, ":"); i > 0 && i < len(addr)-1 {
		return addr[i+1:]
	}
	return "22"
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
