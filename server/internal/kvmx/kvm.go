package kvmx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"qdpanel/internal/procutil"
)

var ErrUnavailable = errors.New("KVM/libvirt 未安装")

type VM struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	State   string `json:"state"`
	CPUs    int    `json:"cpus"`
	Memory  uint64 `json:"memory"`
	VCPU    int    `json:"vcpu"`
	OS      string `json:"os"`
	Auto    bool   `json:"autostart"`
}

type Snapshot struct {
	Name      string `json:"name"`
	CreatedAt string `json:"created_at"`
	State     string `json:"state"`
	Description string `json:"description"`
}

type ISOFile struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Size uint64 `json:"size"`
}

var isoDirs = []string{"/var/lib/libvirt/images", "/opt/qdpanel/iso", "/var/lib/vz/template/iso"}

func Available() bool {
	return procutil.Exists("virsh")
}

func List() ([]VM, error) {
	if !Available() {
		return nil, ErrUnavailable
	}
	out, err := procutil.Run(8*time.Second, "virsh", "list", "--all")
	if err != nil {
		return nil, fmt.Errorf("读取虚拟机列表失败: %s", strings.TrimSpace(out))
	}
	vms := make([]VM, 0)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] == "Id" || strings.HasPrefix(fields[0], "-") {
			continue
		}
		id := fields[0]
		if id == "-" {
			id = ""
		}
		vms = append(vms, VM{ID: id, Name: fields[1], State: strings.Join(fields[2:], " ")})
	}
	for i := range vms {
		enrich(&vms[i])
	}
	return vms, nil
}

func enrich(vm *VM) {
	out, err := procutil.Run(5*time.Second, "virsh", "dominfo", vm.Name)
	if err == nil {
		for _, line := range strings.Split(out, "\n") {
			line = strings.TrimSpace(line)
			switch {
			case strings.HasPrefix(line, "CPU(s):"):
				fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(line, "CPU(s):")), "%d", &vm.CPUs)
			case strings.HasPrefix(line, "Max memory:"):
				var kb uint64
				fmt.Sscanf(strings.TrimSpace(strings.TrimPrefix(line, "Max memory:")), "%d", &kb)
				vm.Memory = kb * 1024
			}
		}
	}
	if raw, err := os.ReadFile("/etc/libvirt/qemu/" + vm.Name + ".xml"); err == nil {
		if m := reOSType.FindStringSubmatch(string(raw)); len(m) > 1 {
			vm.OS = strings.TrimSpace(m[1])
		}
	}
	out, err = procutil.Run(5*time.Second, "virsh", "dominfo", vm.Name)
	if err == nil && strings.Contains(out, "Autostart:      enable") {
		vm.Auto = true
	}
}

var reOSType = regexp.MustCompile(`(?s)<type[^>]*>\s*([^<]+?)\s*</type>`)

func Action(name, action string) error {
	if !Available() {
		return ErrUnavailable
	}
	allowed := map[string]bool{"start": true, "shutdown": true, "destroy": true, "reboot": true, "suspend": true, "resume": true}
	if !allowed[action] {
		return fmt.Errorf("不支持的虚拟机操作: %s", action)
	}
	out, err := procutil.Run(60*time.Second, "virsh", action, name)
	if err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

func Delete(name string) error {
	out, err := procutil.Run(30*time.Second, "virsh", "undefine", name, "--remove-all-storage")
	if err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

func Autostart(name string, enabled bool) error {
	flag := "--disable"
	if enabled {
		flag = "--enable"
	}
	out, err := procutil.Run(10*time.Second, "virsh", "autostart", name, flag)
	if err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

func Snapshots(name string) ([]Snapshot, error) {
	if !Available() {
		return nil, ErrUnavailable
	}
	out, err := procutil.Run(8*time.Second, "virsh", "snapshot-list", name, "--name")
	if err != nil {
		return nil, errors.New(strings.TrimSpace(out))
	}
	snaps := make([]Snapshot, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || line == "Name" {
			continue
		}
		snaps = append(snaps, Snapshot{Name: line})
	}
	return snaps, nil
}

func CreateSnapshot(name, desc string) error {
	args := []string{"snapshot-create-as", name}
	if desc != "" {
		args = append(args, "--description", desc)
	}
	out, err := procutil.Run(120*time.Second, "virsh", args...)
	if err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

func ISOs() []ISOFile {
	files := make([]ISOFile, 0)
	for _, dir := range isoDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext != ".iso" && ext != ".img" && ext != ".qcow2" {
				continue
			}
			info, err := e.Info()
			if err != nil {
				continue
			}
			files = append(files, ISOFile{Name: e.Name(), Path: filepath.Join(dir, e.Name()), Size: uint64(info.Size())})
		}
	}
	return files
}

func DomainXML(name string) (string, error) {
	path := "/etc/libvirt/qemu/" + name + ".xml"
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", errors.New("未找到虚拟机定义")
	}
	return string(raw), nil
}
