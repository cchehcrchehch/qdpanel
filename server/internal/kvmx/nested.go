package kvmx

import (
	"errors"
	"fmt"
	"os"
	"strings"
)

type NestedState struct {
	Supported bool   `json:"supported"`
	Enabled   bool   `json:"enabled"`
	Path      string `json:"path"`
	Reason    string `json:"reason"`
}

var nestedCandidates = []string{
	"/sys/module/kvm_intel/parameters/nested",
	"/sys/module/kvm_amd/parameters/nested",
}

func nestedValue() (path, current string, ok bool) {
	for _, p := range nestedCandidates {
		raw, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		return p, strings.TrimSpace(string(raw)), true
	}
	return "", "", false
}

func NestedStatus() NestedState {
	path, cur, ok := nestedValue()
	if !ok {
		if _, err := os.Stat("/dev/kvm"); err != nil {
			return NestedState{Supported: false, Reason: "当前平台未提供 /dev/kvm，不支持硬件虚拟化"}
		}
		return NestedState{Supported: false, Reason: "未找到 kvm_intel / kvm_amd 模块参数，无法读取或调整嵌套虚拟化"}
	}
	enabled := cur == "Y" || cur == "y" || cur == "1"
	return NestedState{Supported: true, Enabled: enabled, Path: path}
}

func SetNested(enabled bool) error {
	path, _, ok := nestedValue()
	if !ok {
		return errors.New("当前环境未加载 kvm_intel / kvm_amd 模块，无法调整嵌套虚拟化")
	}
	value := "N"
	if strings.Contains(path, "kvm_intel") {
		value = "Y"
		if !enabled {
			value = "N"
		}
	} else {
		value = "1"
		if !enabled {
			value = "0"
		}
	}
	if err := os.WriteFile(path, []byte(value), 0o644); err != nil {
		return fmt.Errorf("写入 %s 失败（需要 root 且模块已加载）: %v", path, err)
	}
	return nil
}
