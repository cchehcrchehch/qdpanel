package appstore

import (
	"crypto/rand"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"qdpanel/internal/procutil"
)

// App 应用条目：package 按发行版包管理器安装，script 执行自定义脚本，note 仅提示
type App struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Version     string   `json:"version"`
	Size        string   `json:"size"`
	Icon        string   `json:"icon"`
	Requires    []string `json:"requires"`
	Homepage    string   `json:"homepage"`
	Tags        []string `json:"tags"`

	Kind    string `json:"kind"`
	Cmd     string `json:"-"`
	Apk     string `json:"-"`
	Apt     string `json:"-"`
	Dnf     string `json:"-"`
	Service string `json:"-"`
	Script  string `json:"-"`
	Note    string `json:"note,omitempty"`
}

var Catalog = []App{
	{Key: "nginx", Name: "Nginx", Category: "web", Description: "高性能 Web 服务器与反向代理", Version: "1.27", Size: "2.1 MB", Icon: "globe", Homepage: "https://nginx.org", Tags: []string{"网站", "反向代理"},
		Kind: "package", Apk: "nginx", Apt: "nginx", Dnf: "nginx", Service: "nginx", Cmd: "nginx"},
	{Key: "mysql", Name: "MySQL / MariaDB", Category: "database", Description: "主流关系型数据库", Version: "8.4", Size: "82 MB", Icon: "database", Homepage: "https://mysql.com", Tags: []string{"数据库"},
		Kind: "package", Apk: "mariadb mariadb-client", Apt: "mariadb-server", Dnf: "mariadb-server", Service: "mariadb", Cmd: "mysqld"},
	{Key: "redis", Name: "Redis", Category: "database", Description: "内存键值数据库，适合缓存与队列", Version: "7.4", Size: "14 MB", Icon: "database", Homepage: "https://redis.io", Tags: []string{"缓存"},
		Kind: "package", Apk: "redis", Apt: "redis-server", Dnf: "redis", Service: "redis", Cmd: "redis-server"},
	{Key: "docker", Name: "Docker", Category: "container", Description: "容器运行时，Qd 面板容器管理的前置组件", Version: "27", Size: "280 MB", Icon: "box", Homepage: "https://docker.com", Tags: []string{"容器", "选装"},
		Kind: "script", Script: `curl -fsSL https://get.docker.com | sh`, Cmd: "docker",
		Note: "安装后自动尝试启动 Docker 服务"},
	{Key: "kvm", Name: "KVM / Libvirt", Category: "container", Description: "硬件虚拟化管理组件，仅兼容平台可见", Version: "10", Size: "420 MB", Icon: "cpu", Homepage: "https://libvirt.org", Tags: []string{"虚拟机", "选装"},
		Kind: "package", Apk: "libvirt-daemon qemu-img qemu-system-x86_64 libvirt-client", Apt: "qemu-kvm libvirt-daemon-system virtinst", Dnf: "@virtualization", Service: "libvirtd", Cmd: "virsh"},
	{Key: "lxc", Name: "LXC", Category: "container", Description: "系统级容器，轻量虚拟化方案", Version: "6.0", Size: "36 MB", Icon: "layers", Homepage: "https://linuxcontainers.org", Tags: []string{"容器", "选装"},
		Kind: "package", Apk: "lxc lxc-templates", Apt: "lxc", Dnf: "lxc", Service: "lxc", Cmd: "lxc-ls"},
	{Key: "samba", Name: "Samba", Category: "storage", Description: "SMB 文件共享服务", Version: "4.21", Size: "28 MB", Icon: "folder", Homepage: "https://samba.org", Tags: []string{"文件共享"},
		Kind: "package", Apk: "samba", Apt: "samba", Dnf: "samba", Service: "smbd", Cmd: "smbd"},
	{Key: "openssh", Name: "OpenSSH", Category: "remote", Description: "SSH 远程登录服务", Version: "9.9", Size: "6 MB", Icon: "terminal", Homepage: "https://openssh.com", Tags: []string{"终端"},
		Kind: "package", Apk: "openssh", Apt: "openssh-server", Dnf: "openssh-server", Service: "sshd", Cmd: "sshd"},
	{Key: "btop", Name: "btop", Category: "tool", Description: "资源监视与终端性能面板", Version: "1.4", Size: "3 MB", Icon: "activity", Homepage: "https://github.com/aristocratos/btop", Tags: []string{"工具"},
		Kind: "package", Apk: "btop", Apt: "btop", Dnf: "btop", Cmd: "btop"},
	{Key: "certbot", Name: "Certbot", Category: "web", Description: "Let's Encrypt 证书申请与续期", Version: "3.0", Size: "8 MB", Icon: "globe", Homepage: "https://certbot.eff.org", Tags: []string{"证书", "HTTPS"},
		Kind: "package", Apk: "certbot", Apt: "certbot", Dnf: "certbot", Cmd: "certbot"},
	{Key: "meshlink", Name: "MeshLink 组网", Category: "network", Description: "异地组网组件，支持 TUN 直连与中继", Version: "0.1", Size: "18 MB", Icon: "share", Homepage: "https://github.com", Tags: []string{"异地组网"},
		Kind: "note", Note: "MeshLink 需要在内核 TUN 可用的宿主机上手动部署，请在「用脚本管理服务器 → 虚拟化管理」或项目文档中按步骤安装"},
	{Key: "frp", Name: "FRP", Category: "network", Description: "内网穿透与中转节点", Version: "0.60", Size: "10 MB", Icon: "route", Homepage: "https://github.com/fatedier/frp", Tags: []string{"中转", "内网穿透"},
		Kind: "note", Note: "FRP 需要指定服务端地址与认证信息，请下载对应平台二进制后手动部署"},
}

type Task struct {
	ID         string `json:"id"`
	AppKey     string `json:"app_key"`
	AppName    string `json:"app_name"`
	Status     string `json:"status"`
	Log        string `json:"log"`
	StartedAt  int64  `json:"started_at"`
	FinishedAt int64  `json:"finished_at"`
}

type Manager struct {
	mu    sync.Mutex
	tasks map[string]*Task
}

func NewManager() *Manager {
	return &Manager{tasks: map[string]*Task{}}
}

func Find(key string) (App, bool) {
	for _, a := range Catalog {
		if a.Key == key {
			return a, true
		}
	}
	return App{}, false
}

// buildScript 生成安装脚本：按包管理器分支安装，成功后尝试启用服务
func buildScript(app App) string {
	if app.Note != "" {
		return "echo " + shellQuote(app.Note) + "; exit 1"
	}
	var b strings.Builder
	b.WriteString("set -e\n")
	switch app.Kind {
	case "script":
		b.WriteString(app.Script + "\n")
	default:
		b.WriteString(`if command -v apk >/dev/null 2>&1; then
  apk add --no-cache ` + app.Apk + `
elif command -v apt-get >/dev/null 2>&1; then
  apt-get update -qq || true
  DEBIAN_FRONTEND=noninteractive apt-get install -y ` + app.Apt + `
elif command -v dnf >/dev/null 2>&1; then
  dnf install -y ` + app.Dnf + `
elif command -v yum >/dev/null 2>&1; then
  yum install -y ` + app.Dnf + `
else
  echo "未识别的包管理器，无法自动安装"
  exit 1
fi
`)
	}
	if app.Service != "" {
		b.WriteString(`if [ -d /run/systemd/system ] && command -v systemctl >/dev/null 2>&1; then
  systemctl enable --now ` + app.Service + ` >/dev/null 2>&1 || true
elif command -v rc-update >/dev/null 2>&1; then
  rc-update add ` + app.Service + ` default >/dev/null 2>&1 || true
  rc-service ` + app.Service + ` start >/dev/null 2>&1 || true
fi
`)
	}
	if app.Key == "docker" {
		b.WriteString(`if [ -d /run/systemd/system ]; then systemctl enable --now docker >/dev/null 2>&1 || true; fi
`)
	}
	return b.String()
}

func shellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

func (m *Manager) Install(app App) *Task {
	task := &Task{ID: authToken(), AppKey: app.Key, AppName: app.Name, Status: "running", StartedAt: time.Now().Unix()}
	m.mu.Lock()
	m.tasks[task.ID] = task
	m.mu.Unlock()

	go func() {
		if os.Geteuid() != 0 {
			m.finish(task.ID, "failed", "面板需要以 root 运行才能安装组件")
			return
		}
		if app.Kind == "note" {
			m.finish(task.ID, "failed", app.Note)
			return
		}
		out, err := procutil.RunShell(900*time.Second, buildScript(app))
		if err != nil {
			m.finish(task.ID, "failed", out+"\n"+err.Error())
			return
		}
		m.finish(task.ID, "success", out+"\n安装完成"+(serviceHint(app)))
	}()
	return task
}

func serviceHint(app App) string {
	if app.Service == "" {
		return ""
	}
	return "，已尝试启动服务 " + app.Service
}

func (m *Manager) finish(id, status, log string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.tasks[id]; ok {
		t.Status = status
		t.Log = log
		t.FinishedAt = time.Now().Unix()
	}
}

func (m *Manager) Get(id string) (Task, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.tasks[id]; ok {
		return *t, true
	}
	return Task{}, false
}

func authToken() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return fmt.Sprintf("task-%x", b)
}
