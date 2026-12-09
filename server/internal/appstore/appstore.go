package appstore

import (
	"crypto/rand"
	"fmt"
	"os"
	"sync"
	"time"

	"qdpanel/internal/procutil"
)

type App struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Version     string   `json:"version"`
	Size        string   `json:"size"`
	Icon        string   `json:"icon"`
	Requires    []string `json:"requires"`
	InstallCmd  string   `json:"install_cmd"`
	Homepage    string   `json:"homepage"`
	Tags        []string `json:"tags"`
}

var Catalog = []App{
	{Key: "nginx", Name: "Nginx", Category: "web", Description: "高性能 Web 服务器与反向代理", Version: "1.27", Size: "2.1 MB", Icon: "globe", Requires: []string{}, InstallCmd: "apk add nginx || apt-get install -y nginx", Homepage: "https://nginx.org", Tags: []string{"网站", "反向代理"}},
	{Key: "mysql", Name: "MySQL", Category: "database", Description: "主流关系型数据库", Version: "8.4", Size: "82 MB", Icon: "database", InstallCmd: "apk add mysql mysql-client || apt-get install -y mysql-server", Homepage: "https://mysql.com", Tags: []string{"数据库"}},
	{Key: "redis", Name: "Redis", Category: "database", Description: "内存键值数据库，适合缓存与队列", Version: "7.4", Size: "14 MB", Icon: "database", InstallCmd: "apk add redis || apt-get install -y redis-server", Homepage: "https://redis.io", Tags: []string{"缓存"}},
	{Key: "docker", Name: "Docker", Category: "container", Description: "容器运行时，Qd 面板容器管理的前置组件", Version: "27", Size: "280 MB", Icon: "box", InstallCmd: "curl -fsSL https://get.docker.com | sh", Homepage: "https://docker.com", Tags: []string{"容器", "选装"}},
	{Key: "kvm", Name: "KVM / Libvirt", Category: "container", Description: "硬件虚拟化管理组件，仅兼容平台可见", Version: "10", Size: "420 MB", Icon: "cpu", Requires: []string{"kvm"}, InstallCmd: "apk add libvirt-daemon qemu-img qemu-system-x86_64 libvirt-client || apt-get install -y qemu-kvm libvirt-daemon-system virtinst", Homepage: "https://libvirt.org", Tags: []string{"虚拟机", "选装"}},
	{Key: "lxc", Name: "LXC", Category: "container", Description: "系统级容器，轻量虚拟化方案", Version: "6.0", Size: "36 MB", Icon: "layers", Requires: []string{"lxc"}, InstallCmd: "apk add lxc lxc-templates || apt-get install -y lxc", Homepage: "https://linuxcontainers.org", Tags: []string{"容器", "选装"}},
	{Key: "meshlink", Name: "MeshLink 组网", Category: "network", Description: "异地组网组件，支持 TUN 直连与中继", Version: "0.1", Size: "18 MB", Icon: "share", InstallCmd: "qdpanel-cli net install meshlink", Homepage: "https://qdpanel.local/docs/meshlink", Tags: []string{"异地组网"}},
	{Key: "easytier", Name: "EasyTier", Category: "network", Description: "开源去中心化组网，P2P 与自建中继", Version: "2.1", Size: "12 MB", Icon: "share", InstallCmd: "qdpanel-cli net install easytier", Homepage: "https://easytier.cn", Tags: []string{"异地组网"}},
	{Key: "frp", Name: "FRP", Category: "network", Description: "内网穿透与中转节点", Version: "0.60", Size: "10 MB", Icon: "route", InstallCmd: "qdpanel-cli net install frp", Homepage: "https://github.com/fatedier/frp", Tags: []string{"中转", "内网穿透"}},
	{Key: "samba", Name: "Samba", Category: "storage", Description: "SMB 文件共享服务", Version: "4.21", Size: "28 MB", Icon: "folder", InstallCmd: "apk add samba || apt-get install -y samba", Homepage: "https://samba.org", Tags: []string{"文件共享"}},
	{Key: "openssh", Name: "OpenSSH", Category: "remote", Description: "SSH 远程登录服务", Version: "9.9", Size: "6 MB", Icon: "terminal", InstallCmd: "apk add openssh || apt-get install -y openssh-server", Homepage: "https://openssh.com", Tags: []string{"终端"}},
	{Key: "btop", Name: "btop", Category: "tool", Description: "资源监视与终端性能面板", Version: "1.4", Size: "3 MB", Icon: "activity", InstallCmd: "apk add btop || apt-get install -y btop", Homepage: "https://github.com/aristocratos/btop", Tags: []string{"工具"}},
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
		out, err := procutil.RunShell(600*time.Second, app.InstallCmd)
		if err != nil {
			m.finish(task.ID, "failed", out+"\n"+err.Error())
			return
		}
		m.finish(task.ID, "success", out+"\n安装完成")
	}()
	return task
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
