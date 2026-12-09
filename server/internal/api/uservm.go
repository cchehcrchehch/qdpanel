package api

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"qdpanel/internal/kvstore"
)

func vmSummary(vms []kvstore.UserVM) (cpu, mem, disk int) {
	for _, v := range vms {
		cpu += v.CPUs
		mem += v.MemGB
		disk += v.DiskGB
	}
	return
}

// validateVMAgainstQuota 校验新建虚拟机是否超出配额与资源池
func validateVMAgainstQuota(u *kvstore.User, spec kvstore.UserVM) error {
	if len(u.Pools) > 0 {
		if spec.Pool == "" {
			return errors.New("请选择资源池")
		}
		allowed := false
		for _, p := range u.Pools {
			if p == spec.Pool {
				allowed = true
				break
			}
		}
		if !allowed {
			return errors.New("资源池未授权给该账户")
		}
	}
	if spec.CPUs < 1 || spec.CPUs > 64 {
		return errors.New("CPU 需在 1-64")
	}
	if spec.MemGB < 1 || spec.MemGB > 65536 {
		return errors.New("内存需在 1-65536 GB")
	}
	if spec.DiskGB < 5 || spec.DiskGB > 10240 {
		return errors.New("磁盘需在 5-10240 GB")
	}
	q := u.Quota
	if q.VMCount > 0 && len(u.VMs)+1 > q.VMCount {
		return errors.New("实例数已超出配额")
	}
	cpu, mem, disk := vmSummary(u.VMs)
	if q.VCPU > 0 && cpu+spec.CPUs > q.VCPU {
		return errors.New("vCPU 超出配额")
	}
	if q.MemGB > 0 && mem+spec.MemGB > q.MemGB {
		return errors.New("内存超出配额")
	}
	if q.DiskGB > 0 && disk+spec.DiskGB > q.DiskGB {
		return errors.New("磁盘超出配额")
	}
	return nil
}

type userVMRequest struct {
	Name    string `json:"name"`
	OS      string `json:"os"`
	Version string `json:"version"`
	CPUs    int    `json:"cpus"`
	MemGB   int    `json:"mem_gb"`
	DiskGB  int    `json:"disk_gb"`
	Pool    string `json:"pool"`
}

func (a *App) handleUserVMCreate(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("name")
	var req userVMRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		fail(w, http.StatusBadRequest, "请填写虚拟机名称")
		return
	}
	if req.OS == "" {
		req.OS = "ubuntu"
	}
	spec := kvstore.UserVM{
		ID: "uvm-" + shortID(), Name: strings.TrimSpace(req.Name),
		OS: req.OS, Version: req.Version,
		CPUs: req.CPUs, MemGB: req.MemGB, DiskGB: req.DiskGB,
		Pool: req.Pool, State: "stopped", CreatedAt: time.Now().Unix(),
	}
	var validationErr error
	missing := false
	a.store.Update(func(s *kvstore.State) error {
		u, found := s.Users[username]
		if !found {
			missing = true
			return nil
		}
		if err := validateVMAgainstQuota(u, spec); err != nil {
			validationErr = err
			return nil
		}
		u.VMs = append(u.VMs, spec)
		return nil
	})
	if missing {
		fail(w, http.StatusNotFound, "账户不存在")
		return
	}
	if validationErr != nil {
		fail(w, http.StatusBadRequest, validationErr.Error())
		return
	}
	ok(w, spec)
}

func (a *App) handleUserVMList(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("name")
	var list []kvstore.UserVM
	var quota kvstore.Quota
	found := false
	a.store.View(func(s *kvstore.State) {
		if u, exists := s.Users[username]; exists {
			found = true
			list = append(list, u.VMs...)
			quota = u.Quota
		}
	})
	if !found {
		fail(w, http.StatusNotFound, "账户不存在")
		return
	}
	cpu, mem, disk := vmSummary(list)
	ok(w, map[string]any{
		"items": list,
		"quota": quota,
		"used":  map[string]any{"vcpu": cpu, "mem_gb": mem, "disk_gb": disk, "count": len(list)},
	})
}

func (a *App) handleUserVMDelete(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("name")
	id := r.PathValue("id")
	a.store.Update(func(s *kvstore.State) error {
		if u, exists := s.Users[username]; exists {
			out := u.VMs[:0]
			for _, v := range u.VMs {
				if v.ID != id {
					out = append(out, v)
				}
			}
			u.VMs = out
		}
		return nil
	})
	ok(w, nil)
}

func (a *App) handleUserVMAction(w http.ResponseWriter, r *http.Request) {
	username := r.PathValue("name")
	id := r.PathValue("id")
	action := r.PathValue("action")
	if action != "start" && action != "stop" {
		fail(w, http.StatusBadRequest, "仅支持 start / stop")
		return
	}
	next := "running"
	if action == "stop" {
		next = "stopped"
	}
	var missing bool
	a.store.Update(func(s *kvstore.State) error {
		u, exists := s.Users[username]
		if !exists {
			missing = true
			return nil
		}
		for i := range u.VMs {
			if u.VMs[i].ID == id {
				u.VMs[i].State = next
				return nil
			}
		}
		missing = true
		return nil
	})
	if missing {
		fail(w, http.StatusNotFound, "虚拟机不存在")
		return
	}
	ok(w, map[string]any{"state": next})
}

// handleMyVMs 用户面板查看自己的虚拟机
func (a *App) handleMyVMs(w http.ResponseWriter, r *http.Request) {
	user, found := a.loadCurrentUser(r)
	if !found {
		fail(w, http.StatusNotFound, "账户不存在")
		return
	}
	list := user.VMs
	if list == nil {
		list = []kvstore.UserVM{}
	}
	cpu, mem, disk := vmSummary(list)
	ok(w, map[string]any{
		"items": list,
		"quota": user.Quota,
		"used":  map[string]any{"vcpu": cpu, "mem_gb": mem, "disk_gb": disk, "count": len(list)},
	})
}

func (a *App) handleMyVMAction(w http.ResponseWriter, r *http.Request) {
	user, found := a.loadCurrentUser(r)
	if !found {
		fail(w, http.StatusNotFound, "账户不存在")
		return
	}
	id := r.PathValue("id")
	action := r.PathValue("action")
	if action != "start" && action != "stop" {
		fail(w, http.StatusBadRequest, "仅支持 start / stop")
		return
	}
	next := "running"
	if action == "stop" {
		next = "stopped"
	}
	a.store.Update(func(s *kvstore.State) error {
		if u, exists := s.Users[user.Username]; exists {
			for i := range u.VMs {
				if u.VMs[i].ID == id {
					u.VMs[i].State = next
				}
			}
		}
		return nil
	})
	ok(w, map[string]any{"state": next})
}
