package kvstore

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync"
)

type Quota struct {
	VCPU    int `json:"vcpu"`
	MemGB   int `json:"mem_gb"`
	DiskGB  int `json:"disk_gb"`
	VMCount int `json:"vm_count"`
}

type VMConfig struct {
	OS      string `json:"os"`
	Version string `json:"version"`
	CPUs    int    `json:"cpus"`
	MemGB   int    `json:"mem_gb"`
	DiskGB  int    `json:"disk_gb"`
}

type UserForward struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Proto      string `json:"proto"`
	SourcePort int    `json:"source_port"`
	TargetAddr string `json:"target_addr"`
	TargetPort int    `json:"target_port"`
}

type UserVM struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	OS        string `json:"os"`
	Version   string `json:"version"`
	CPUs      int    `json:"cpus"`
	MemGB     int    `json:"mem_gb"`
	DiskGB    int    `json:"disk_gb"`
	Pool      string `json:"pool"`
	State     string `json:"state"`
	CreatedAt int64  `json:"created_at"`
}

type User struct {
	Username  string        `json:"username"`
	Password  string        `json:"password"`
	Role      string        `json:"role"`
	Note      string        `json:"note"`
	Disabled  bool          `json:"disabled"`
	Pools     []string      `json:"pools"`
	Quota     Quota         `json:"quota"`
	VMConfig  VMConfig      `json:"vm_config"`
	Forwards  []UserForward `json:"forwards"`
	VMs       []UserVM      `json:"vms"`
	CreatedAt int64         `json:"created_at"`
	LastLogin int64         `json:"last_login"`
}

// DefaultDockerMirrors 为国内常用的镜像加速地址，首次启用时自动写入 daemon.json
var DefaultDockerMirrors = []string{
	"https://docker.1ms.run",
	"https://docker.xuanyuan.me",
	"https://docker.m.daocloud.io",
	"https://hub.rat.dev",
}

type Setting struct {
	SecurityEntry string `json:"security_entry"`
	PanelTitle    string `json:"panel_title"`
	Theme         string `json:"theme"`
	Language      string `json:"language"`
	ListenAddr    string `json:"listen_addr"`
	AutoStart     bool   `json:"auto_start"`
	MonitorDays   int    `json:"monitor_days"`
	Developer     bool   `json:"developer_mode"`
	ProMode       bool   `json:"pro_mode"`
	PortalEnabled bool   `json:"portal_enabled"`
	AIEnabled     bool   `json:"ai_enabled"`
	AIBaseURL     string `json:"ai_base_url"`
	AIModel       string `json:"ai_model"`
	AIAPIKey      string `json:"ai_api_key"`
	AISystemPrompt string `json:"ai_system_prompt"`
	DockerMirrors  []string `json:"docker_mirrors"`
	SSHPort       int    `json:"ssh_port"`
	TimeZone      string `json:"timezone"`
}

type Site struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	Domains   []string `json:"domains"`
	Type      string   `json:"type"` // static | proxy
	Root      string   `json:"root"`
	Upstream  string   `json:"upstream"`
	SSL       bool     `json:"ssl"`
	Enabled   bool     `json:"enabled"`
	CreatedAt int64    `json:"created_at"`
}

type Forward struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Proto      string `json:"proto"`
	Source     int    `json:"source_port"`
	TargetAddr string `json:"target_addr"`
	TargetPort int    `json:"target_port"`
	Enabled    bool   `json:"enabled"`
}

type Node struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Addr      string `json:"addr"`
	Group     string `json:"group"`
	Note      string `json:"note"`
	JoinKey   string `json:"join_key"`
	Joined    bool   `json:"joined"`
	CreatedAt int64  `json:"created_at"`
}

type AppState struct {
	Installed   bool   `json:"installed"`
	Version     string `json:"version"`
	InstalledAt int64  `json:"installed_at"`
}

type DDNSRecord struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Provider   string `json:"provider"`
	Domain     string `json:"domain"`
	RecordType string `json:"record_type"`
	ZoneID     string `json:"zone_id"`
	RecordID   string `json:"record_id"`
	Token      string `json:"token"`
	Webhook    string `json:"webhook"`
	Enabled    bool   `json:"enabled"`
	LastIP     string `json:"last_ip"`
	LastUpdate int64  `json:"last_update"`
	Status     string `json:"status"`
}

type PairKey struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Key       string `json:"key"`
	Type      string `json:"type"`
	Username  string `json:"username"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
	LastUsed  int64  `json:"last_used"`
}

type AccessToken struct {
	Token     string `json:"token"`
	CreatedAt int64  `json:"created_at"`
	ExpiresAt int64  `json:"expires_at"`
	Used      bool   `json:"used"`
}

type Grant struct {
	ID         string `json:"id"`
	Controller string `json:"controller"`
	Address    string `json:"address"`
	CreatedAt  int64  `json:"created_at"`
}

type State struct {
	Users    map[string]*User   `json:"users"`
	Settings Setting            `json:"settings"`
	Sites    []Site             `json:"sites"`
	Forwards []Forward          `json:"forwards"`
	Nodes    []Node             `json:"nodes"`
	DDNS     []DDNSRecord       `json:"ddns"`
	PairKeys []PairKey          `json:"pair_keys"`
	AccessTokens []AccessToken  `json:"access_tokens"`
	Grants   []Grant            `json:"grants"`
	Apps     map[string]AppState `json:"apps"`
	JWTSecret string            `json:"jwt_secret"`
	Guide    map[string]bool    `json:"guide"`
}

type Store struct {
	mu   sync.RWMutex
	path string
	data State
}

var ErrClosed = errors.New("store closed")

func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	s := &Store{path: filepath.Join(dir, "state.json")}
	raw, err := os.ReadFile(s.path)
	if err != nil {
		if !os.IsNotExist(err) {
			return nil, err
		}
		s.data = State{Users: map[string]*User{}, Apps: map[string]AppState{}, Guide: map[string]bool{}}
		return s, nil
	}
	if err := json.Unmarshal(raw, &s.data); err != nil {
		return nil, err
	}
	if s.data.Users == nil {
		s.data.Users = map[string]*User{}
	}
	if s.data.Apps == nil {
		s.data.Apps = map[string]AppState{}
	}
	if s.data.Guide == nil {
		s.data.Guide = map[string]bool{}
	}
	return s, nil
}

func (s *Store) View(fn func(*State)) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	fn(&s.data)
}

func (s *Store) Update(fn func(*State) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := fn(&s.data); err != nil {
		return err
	}
	return s.flush()
}

func (s *Store) flush() error {
	raw, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
