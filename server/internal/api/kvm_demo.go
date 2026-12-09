package api

import (
	"net/http"
	"os"

	"qdpanel/internal/kvmx"
)

// 预览模式（QDP_DEMO_KVM=1）下返回的示例数据，仅用于检查界面
func demoKVMEnabled() bool { return os.Getenv("QDP_DEMO_KVM") == "1" }

func demoVMs() []map[string]any {
	return []map[string]any{
		{"id": "12", "name": "web-prod", "state": "running", "cpus": 4, "memory": 4294967296, "os": "hvm", "autostart": true},
		{"id": "15", "name": "db-master", "state": "running", "cpus": 8, "memory": 8589934592, "os": "hvm", "autostart": true},
		{"id": "", "name": "win-lab", "state": "shut off", "cpus": 2, "memory": 2147483648, "os": "hvm", "autostart": false},
		{"id": "", "name": "k8s-node-01", "state": "shut off", "cpus": 4, "memory": 4294967296, "os": "hvm", "autostart": false},
	}
}

func demoISOs() []map[string]any {
	return []map[string]any{
		{"name": "ubuntu-24.04.1-live-server-amd64.iso", "path": "/var/lib/libvirt/images/ubuntu-24.04.1-live-server-amd64.iso", "size": 2715807744},
		{"name": "debian-12.7.0-amd64-netinst.iso", "path": "/var/lib/libvirt/images/debian-12.7.0-amd64-netinst.iso", "size": 658505728},
		{"name": "alpine-virt-3.20.3-x86_64.iso", "path": "/var/lib/libvirt/images/alpine-virt-3.20.3-x86_64.iso", "size": 59768832},
	}
}

func demoPools() []map[string]any {
	return []map[string]any{
		{"name": "default", "state": "running", "path": "/var/lib/libvirt/images", "volumes": []map[string]any{
			{"name": "web-prod.qcow2", "path": "/var/lib/libvirt/images/web-prod.qcow2"},
			{"name": "db-master.qcow2", "path": "/var/lib/libvirt/images/db-master.qcow2"},
		}},
		{"name": "iso-pool", "state": "running", "path": "/opt/qdpanel/iso", "volumes": []map[string]any{}},
	}
}

func (a *App) handleKVMListDemo(w http.ResponseWriter) bool {
	if !demoKVMEnabled() {
		return false
	}
	ok(w, map[string]any{
		"compatible": true,
		"installed":  true,
		"demo":       true,
		"items":      demoVMs(),
		"nested":     map[string]any{"compatible": true, "installed": true, "reason": ""},
	})
	return true
}

func (a *App) demoToolState(w http.ResponseWriter) bool {
	if !demoKVMEnabled() {
		return false
	}
	ok(w, map[string]any{"available": true, "demo": true, "items": demoPools()})
	return true
}

func (a *App) demoISOState(w http.ResponseWriter) bool {
	if !demoKVMEnabled() {
		return false
	}
	ok(w, map[string]any{"items": demoISOs(), "demo": true})
	return true
}

func demoVMDetail(name string) map[string]any {
	return map[string]any{
		"name":      name,
		"state":     "running",
		"vcpu":      4,
		"memory":    uint64(4294967296),
		"autostart": true,
		"uuid":      "3f1c2a9e-6b7d-4c8e-9a1f-2d3e4f5a6b7c",
		"disks": []map[string]any{
			{"target": "vda", "source": "/var/lib/libvirt/images/" + name + ".qcow2", "device": "disk"},
		},
		"interfaces": []map[string]any{
			{"mac": "52:54:00:8a:3c:11", "source": "default", "model": "virtio"},
		},
	}
}

func (a *App) demoVMDetail(w http.ResponseWriter, name string) bool {
	if !demoKVMEnabled() {
		return false
	}
	ok(w, demoVMDetail(name))
	return true
}

func (a *App) demoSnapshots(w http.ResponseWriter) bool {
	if !demoKVMEnabled() {
		return false
	}
	ok(w, map[string]any{"items": []map[string]any{
		{"name": "before-upgrade", "created_at": "2026-12-08 21:10"},
		{"name": "daily-1207", "created_at": "2026-12-07 03:00"},
	}, "demo": true})
	return true
}

var _ = kvmx.ErrUnavailable
