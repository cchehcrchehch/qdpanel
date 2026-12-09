package kvmx

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"qdpanel/internal/procutil"
)

var vmNamePattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,40}$`)

type VMSpec struct {
	Name      string `json:"name"`
	ISO       string `json:"iso"`
	CPUs      int    `json:"cpus"`
	MemoryMB  int    `json:"memory_mb"`
	DiskGB    int    `json:"disk_gb"`
	Network   string `json:"network"`
	OSVariant string `json:"os_variant"`
	DiskDir   string `json:"disk_dir"`
}

type SnapshotInfo struct {
	Name        string `json:"name"`
	CreatedAt   string `json:"created_at"`
	State       string `json:"state"`
	Description string `json:"description"`
}

type DiskInfo struct {
	Target string `json:"target"`
	Source string `json:"source"`
	Device string `json:"device"`
}

type IfaceInfo struct {
	MAC    string `json:"mac"`
	Source string `json:"source"`
	Model  string `json:"model"`
}

func Detail(name string) (map[string]any, error) {
	if !Available() {
		return nil, ErrUnavailable
	}
	info := map[string]any{"name": name}
	if out, err := procutil.Run(8*time.Second, "virsh", "dominfo", name); err == nil {
		for _, line := range strings.Split(out, "\n") {
			line = strings.TrimSpace(line)
			switch {
			case strings.HasPrefix(line, "UUID:"):
				info["uuid"] = strings.TrimSpace(strings.TrimPrefix(line, "UUID:"))
			case strings.HasPrefix(line, "State:"):
				info["state"] = strings.TrimSpace(strings.TrimPrefix(line, "State:"))
			case strings.HasPrefix(line, "CPU(s):"):
				v, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "CPU(s):")))
				info["vcpu"] = v
			case strings.HasPrefix(line, "Max memory:"):
				fields := strings.Fields(strings.TrimPrefix(line, "Max memory:"))
				if len(fields) > 0 {
					kb, _ := strconv.ParseUint(fields[0], 10, 64)
					info["memory"] = kb * 1024
				}
			case strings.HasPrefix(line, "Autostart:"):
				info["autostart"] = strings.Contains(line, "enable")
			}
		}
	}
	disks := make([]DiskInfo, 0)
	if out, err := procutil.Run(8*time.Second, "virsh", "domblklist", name, "--details"); err == nil {
		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			if len(fields) < 4 || fields[0] == "Type" {
				continue
			}
			disks = append(disks, DiskInfo{Device: fields[0], Target: fields[2], Source: fields[3]})
		}
	}
	info["disks"] = disks

	ifaces := make([]IfaceInfo, 0)
	if out, err := procutil.Run(8*time.Second, "virsh", "domiflist", name); err == nil {
		for _, line := range strings.Split(out, "\n") {
			fields := strings.Fields(line)
			if len(fields) < 4 || fields[0] == "Interface" {
				continue
			}
			ifaces = append(ifaces, IfaceInfo{MAC: fields[0], Source: fields[1], Model: fields[3]})
		}
	}
	info["interfaces"] = ifaces
	return info, nil
}

func SnapshotDetail(name string) ([]SnapshotInfo, error) {
	if !Available() {
		return nil, ErrUnavailable
	}
	out, err := procutil.Run(8*time.Second, "virsh", "snapshot-list", name, "--metadata")
	if err != nil {
		return nil, errors.New(strings.TrimSpace(out))
	}
	list := make([]SnapshotInfo, 0)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] == "Name" || strings.HasPrefix(fields[0], "-") {
			continue
		}
		item := SnapshotInfo{Name: fields[0]}
		if len(fields) >= 3 {
			item.CreatedAt = fields[1] + " " + fields[2]
		}
		if len(fields) >= 4 {
			item.State = fields[3]
		}
		list = append(list, item)
	}
	return list, nil
}

func RevertSnapshot(vm, snap string) error {
	out, err := procutil.Run(120*time.Second, "virsh", "snapshot-revert", vm, snap)
	if err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

func DeleteSnapshot(vm, snap string) error {
	out, err := procutil.Run(60*time.Second, "virsh", "snapshot-delete", vm, snap)
	if err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

func CloneVM(src, dst string) error {
	if !vmNamePattern.MatchString(dst) {
		return errors.New("目标名称仅支持字母、数字、点、下划线和中划线")
	}
	if !procutil.Exists("virt-clone") {
		return errors.New("缺少 virt-clone，请安装 virtinst 或 libvirt-client")
	}
	out, err := procutil.Run(300*time.Second, "virt-clone", "--original", src, "--name", dst, "--auto-clone")
	if err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

func ResizeDisk(vm, target string, sizeGB int) error {
	if sizeGB < 1 || sizeGB > 10240 {
		return errors.New("磁盘大小需在 1-10240 GB")
	}
	detail, err := Detail(vm)
	if err != nil {
		return err
	}
	disks, _ := detail["disks"].([]DiskInfo)
	var source string
	for _, d := range disks {
		if d.Target == target {
			source = d.Source
			break
		}
	}
	if source == "" {
		return errors.New("未找到磁盘 " + target)
	}
	if !strings.HasPrefix(source, "/") {
		return errors.New("不支持调整该类型磁盘")
	}
	if !procutil.Exists("qemu-img") {
		return errors.New("缺少 qemu-img")
	}
	out, err := procutil.Run(120*time.Second, "qemu-img", "resize", source, fmt.Sprintf("%dG", sizeGB))
	if err != nil {
		return errors.New(strings.TrimSpace(out))
	}
	return nil
}

// CreateVM 调用 virt-install 创建虚拟机
func CreateVM(spec VMSpec) (string, error) {
	if !Available() {
		return "", ErrUnavailable
	}
	if !vmNamePattern.MatchString(spec.Name) {
		return "", errors.New("名称仅支持字母、数字、点、下划线和中划线，长度 1-40")
	}
	if spec.CPUs <= 0 || spec.CPUs > 128 {
		return "", errors.New("CPU 核数需在 1-128")
	}
	if spec.MemoryMB < 256 || spec.MemoryMB > 262144 {
		return "", errors.New("内存需在 256MB - 256GB")
	}
	if spec.DiskGB < 5 || spec.DiskGB > 10240 {
		return "", errors.New("磁盘需在 5-10240 GB")
	}
	if !procutil.Exists("virt-install") {
		return "", errors.New("缺少 virt-install，请安装 virtinst / libvirt-client")
	}

	diskDir := spec.DiskDir
	if diskDir == "" {
		diskDir = "/var/lib/libvirt/images"
	}
	if !filepath.IsAbs(diskDir) {
		return "", errors.New("磁盘目录必须是绝对路径")
	}
	diskPath := filepath.Join(diskDir, spec.Name+".qcow2")

	args := []string{
		"--name", spec.Name,
		"--memory", strconv.Itoa(spec.MemoryMB),
		"--vcpus", strconv.Itoa(spec.CPUs),
		"--disk", fmt.Sprintf("path=%s,size=%d,format=qcow2,bus=virtio", diskPath, spec.DiskGB),
		"--graphics", "vnc,listen=0.0.0.0",
		"--video", "qxl",
		"--noautoconsole",
		"--wait", "0",
	}
	network := spec.Network
	if network == "" {
		network = "default"
	}
	args = append(args, "--network", "network="+network+",model=virtio")

	if spec.ISO != "" {
		abs, err := filepath.Abs(spec.ISO)
		if err != nil {
			return "", errors.New("ISO 路径无效")
		}
		allowed := false
		for _, dir := range isoDirs {
			if strings.HasPrefix(abs, dir+string(os.PathSeparator)) || abs == dir {
				allowed = true
				break
			}
		}
		if !allowed {
			return "", errors.New("ISO 必须位于：" + strings.Join(isoDirs, "、"))
		}
		if _, err := os.Stat(abs); err != nil {
			return "", errors.New("ISO 文件不存在")
		}
		args = append(args, "--cdrom", abs)
	}

	variant := spec.OSVariant
	if variant == "" {
		variant = "generic"
	}
	args = append(args, "--os-variant", variant)

	out, err := procutil.Run(300*time.Second, "virt-install", args...)
	if err != nil {
		return out, errors.New(strings.TrimSpace(out))
	}
	return fmt.Sprintf("虚拟机 %s 已创建", spec.Name), nil
}

type PoolVolume struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

type Pool struct {
	Name   string       `json:"name"`
	State  string       `json:"state"`
	Path   string       `json:"path"`
	Volumes []PoolVolume `json:"volumes"`
}

func Storage() ([]Pool, error) {
	if !Available() {
		return nil, ErrUnavailable
	}
	out, err := procutil.Run(8*time.Second, "virsh", "pool-list", "--all")
	if err != nil {
		return nil, errors.New(strings.TrimSpace(out))
	}
	pools := make([]Pool, 0)
	for _, line := range strings.Split(out, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] == "Name" || strings.HasPrefix(fields[0], "-") {
			continue
		}
		pool := Pool{Name: fields[0], State: fields[1], Volumes: []PoolVolume{}}
		if info, err := procutil.Run(5*time.Second, "virsh", "pool-dumpxml", pool.Name); err == nil {
			for _, l := range strings.Split(info, "\n") {
				if strings.Contains(l, "<path>") {
					path := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(l), "<path>")), "</path>"))
					pool.Path = path
					break
				}
			}
		}
		if vols, err := procutil.Run(5*time.Second, "virsh", "vol-list", pool.Name); err == nil {
			for _, l := range strings.Split(vols, "\n") {
				f := strings.Fields(l)
				if len(f) < 2 || f[0] == "Name" || strings.HasPrefix(f[0], "-") {
					continue
				}
				pool.Volumes = append(pool.Volumes, PoolVolume{Name: f[0], Path: f[1]})
			}
		}
		pools = append(pools, pool)
	}
	return pools, nil
}
