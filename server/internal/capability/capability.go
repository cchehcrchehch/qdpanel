package capability

import (
	"os"
	"strings"
	"sync"
	"time"

	"qdpanel/internal/procutil"
)

type Feature struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	Group      string `json:"group"`
	Optional   bool   `json:"optional"`
	Compatible bool   `json:"compatible"`
	Installed  bool   `json:"installed"`
	Version    string `json:"version"`
	Reason     string `json:"reason"`
	InstallCmd string `json:"install_cmd"`
	Icon       string `json:"icon"`
}

type Detector struct {
	mu       sync.Mutex
	cached   []Feature
	cachedAt time.Time
}

func New() *Detector { return &Detector{} }

func (d *Detector) Invalidate() {
	d.mu.Lock()
	d.cachedAt = time.Time{}
	d.mu.Unlock()
}

func (d *Detector) All() []Feature {
	d.mu.Lock()
	defer d.mu.Unlock()
	if !d.cachedAt.IsZero() && time.Since(d.cachedAt) < 10*time.Second {
		return d.cached
	}
	d.cached = detectAll()
	d.cachedAt = time.Now()
	return d.cached
}

func (d *Detector) Get(key string) (Feature, bool) {
	for _, f := range d.All() {
		if f.Key == key {
			return f, true
		}
	}
	return Feature{}, false
}

func (d *Detector) Virtualized() bool { return virtualized() }

func detectAll() []Feature {
	virt := virtualized()
	kvmCompatible, kvmReason := kvmSupport()
	return []Feature{
		dockerFeature(),
		{
			Key:        "kvm",
			Name:       "KVM 虚拟机",
			Group:      "container",
			Optional:   true,
			Compatible: kvmCompatible,
			Installed:  procutil.Exists("virsh") || procutil.Exists("qemu-system-x86_64") || procutil.Exists("qemu-system-aarch64"),
			Version:    firstVersion("virsh", "--version"),
			Reason:     kvmReason,
			InstallCmd: "apk add libvirt-daemon qemu-img qemu-system-x86_64 libvirt-client || apt-get install -y qemu-kvm libvirt-daemon-system virtinst",
			Icon:       "cpu",
		},
		{
			Key:        "nested",
			Name:       "嵌套虚拟化",
			Group:      "container",
			Optional:   true,
			Compatible: kvmCompatible && virt,
			Installed:  kvmCompatible && virt && nestedEnabled(),
			Reason:     nestedReason(kvmCompatible, virt),
			InstallCmd: "echo 1 > /sys/module/kvm_intel/parameters/nested",
			Icon:       "layers",
		},
		{
			Key:        "lxc",
			Name:       "LXC 容器",
			Group:      "container",
			Optional:   true,
			Compatible: lxcSupport(),
			Installed:  procutil.Exists("lxc-ls") || procutil.Exists("lxc-start"),
			Version:    firstVersion("lxc-ls", "--version"),
			Reason:     lxcReason(),
			InstallCmd: "apk add lxc lxc-templates || apt-get install -y lxc",
			Icon:       "box",
		},
		{
			Key:        "meshlink",
			Name:       "异地组网 MeshLink",
			Group:      "network",
			Optional:   true,
			Compatible: true,
			Installed:  procutil.Exists("meshlink"),
			Version:    firstVersion("meshlink", "-version"),
			InstallCmd: "qdpanel-cli net install meshlink",
			Icon:       "share",
		},
		{
			Key:        "easytier",
			Name:       "异地组网 EasyTier",
			Group:      "network",
			Optional:   true,
			Compatible: true,
			Installed:  procutil.Exists("easytier-core"),
			Version:    firstVersion("easytier-cli", "-V"),
			InstallCmd: "qdpanel-cli net install easytier",
			Icon:       "share",
		},
		{
			Key:        "frp",
			Name:       "FRP 中转节点",
			Group:      "network",
			Optional:   true,
			Compatible: true,
			Installed:  procutil.Exists("frpc") || procutil.Exists("frps"),
			Version:    firstVersion("frpc", "-v"),
			InstallCmd: "qdpanel-cli net install frp",
			Icon:       "route",
		},
		{
			Key:        "nginx",
			Name:       "Nginx Web 服务",
			Group:      "web",
			Optional:   true,
			Compatible: true,
			Installed:  procutil.Exists("nginx"),
			Version:    nginxVersion(),
			InstallCmd: "apk add nginx || apt-get install -y nginx",
			Icon:       "globe",
		},
		{
			Key:        "smb",
			Name:       "SMB 文件共享",
			Group:      "storage",
			Optional:   true,
			Compatible: true,
			Installed:  procutil.Exists("smbd"),
			Version:    firstVersion("smbd", "--version"),
			InstallCmd: "apk add samba || apt-get install -y samba",
			Icon:       "folder",
		},
		{
			Key:        "ssh",
			Name:       "SSH 服务",
			Group:      "remote",
			Optional:   false,
			Compatible: true,
			Installed:  procutil.Exists("sshd") || fileExists("/etc/ssh/sshd_config"),
			Version:    firstVersion("sshd", "-V"),
			InstallCmd: "apk add openssh",
			Icon:       "terminal",
		},
		{
			Key:        "ai",
			Name:       "AI Agent",
			Group:      "ai",
			Optional:   true,
			Compatible: true,
			Installed:  true,
			Reason:     "内置能力，可接入外部模型",
			Icon:       "spark",
		},
	}
}

func dockerFeature() Feature {
	f := Feature{
		Key:        "docker",
		Name:       "Docker",
		Group:      "container",
		Optional:   true,
		Compatible: true,
		InstallCmd: "curl -fsSL https://get.docker.com | sh",
		Icon:       "box",
	}
	if os.Getenv("QDP_DEMO_DOCKER") == "1" {
		f.Installed = true
		f.Version = "27.3.1 (demo)"
		return f
	}
	if !procutil.Exists("docker") {
		f.Reason = "未安装 Docker，可在应用市场安装"
		return f
	}
	out, err := procutil.Run(3*time.Second, "docker", "version", "--format", "{{.Server.Version}}")
	if err != nil || out == "" {
		f.Reason = "Docker 客户端存在，但守护进程不可用"
		return f
	}
	f.Installed = true
	f.Version = out
	return f
}

func firstVersion(bin string, args ...string) string {
	if !procutil.Exists(bin) {
		return ""
	}
	out, err := procutil.Run(3*time.Second, bin, args...)
	if err != nil && out == "" {
		return ""
	}
	lines := strings.Split(out, "\n")
	return strings.TrimSpace(lines[0])
}

func nginxVersion() string {
	out, err := procutil.Run(3*time.Second, "nginx", "-v")
	if err != nil && out == "" {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(out, "nginx version:"))
}

func kvmSupport() (bool, string) {
	// 预览模式：无硬件虚拟化时也渲染虚拟机界面，仅用于查看 UI，不能实际创建
	if os.Getenv("QDP_DEMO_KVM") == "1" {
		return true, ""
	}
	// 模拟纯 Docker 环境（无虚拟化）
	if os.Getenv("QDP_NO_VIRT") == "1" {
		return false, "当前环境未检测到硬件虚拟化（仅 Docker 环境）"
	}
	if _, err := os.OpenFile("/dev/kvm", os.O_RDWR, 0); err != nil {
		return false, "当前平台未提供 /dev/kvm，不支持硬件虚拟化"
	}
	flags := cpuFlags()
	x86 := strings.Contains(flags, "vmx") || strings.Contains(flags, "svm")
	arm := strings.Contains(flags, "kvm") || strings.Contains(flags, "hyp")
	if !x86 && !arm {
		return false, "CPU 未开启虚拟化扩展（VT-x/AMD-V），请在 BIOS 或宿主机开启"
	}
	return true, ""
}

func nestedEnabled() bool {
	raw, err := os.ReadFile("/sys/module/kvm_intel/parameters/nested")
	if err == nil {
		return strings.TrimSpace(string(raw)) == "Y" || strings.TrimSpace(string(raw)) == "1"
	}
	raw, err = os.ReadFile("/sys/module/kvm_amd/parameters/nested")
	if err == nil {
		v := strings.TrimSpace(string(raw))
		return v == "1" || v == "Y" || v == "1\n"
	}
	return false
}

func nestedReason(kvmCompatible, virt bool) string {
	if !kvmCompatible {
		return "当前平台不支持 KVM，嵌套虚拟化不可用"
	}
	if !virt {
		return "宿主为物理机，未运行在虚拟化环境中"
	}
	if !nestedEnabled() {
		return "检测到虚拟化环境，但宿主机未开启嵌套虚拟化"
	}
	return ""
}

func lxcSupport() bool {
	if os.Getenv("QDP_NO_VIRT") == "1" {
		return false
	}
	return !inContainer()
}

func lxcReason() string {
	if os.Getenv("QDP_NO_VIRT") == "1" {
		return "当前环境未启用虚拟化，LXC 不可用"
	}
	if inContainer() {
		return "面板运行在容器内，无法创建 LXC 容器"
	}
	return ""
}

func virtualized() bool {
	if os.Getenv("QDP_NO_VIRT") == "1" {
		return false
	}
	if _, err := os.Stat("/sys/hypervisor"); err == nil {
		return true
	}
	if raw, err := os.ReadFile("/proc/cpuinfo"); err == nil && strings.Contains(string(raw), " hypervisor") {
		return true
	}
	for _, p := range []string{"/sys/class/dmi/id/product_name", "/sys/class/dmi/id/sys_vendor"} {
		if raw, err := os.ReadFile(p); err == nil {
			v := strings.ToLower(string(raw))
			for _, kw := range []string{"kvm", "vmware", "virtualbox", "qemu", "bochs", "hyper-v", "xen", "parallels"} {
				if strings.Contains(v, kw) {
					return true
				}
			}
		}
	}
	return false
}

func inContainer() bool {
	if fileExists("/.dockerenv") || fileExists("/run/.containerenv") {
		return true
	}
	if raw, err := os.ReadFile("/proc/1/cgroup"); err == nil {
		s := string(raw)
		for _, kw := range []string{"docker", "lxc", "kubepods", "containerd"} {
			if strings.Contains(s, kw) {
				return true
			}
		}
	}
	return false
}

func cpuFlags() string {
	raw, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return ""
	}
	return string(raw)
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
