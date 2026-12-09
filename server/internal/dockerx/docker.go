package dockerx

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"qdpanel/internal/procutil"
)

var ErrUnavailable = errors.New("docker 未安装或守护进程不可用")

type Container struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Image       string  `json:"image"`
	State       string  `json:"state"`
	Status      string  `json:"status"`
	Ports       string  `json:"ports"`
	CreatedAt   string  `json:"created_at"`
	RunningFor  string  `json:"running_for"`
	CPU         float64 `json:"cpu"`
	MemUsage    uint64  `json:"mem_usage"`
	MemLimit    uint64  `json:"mem_limit"`
	MemPercent  float64 `json:"mem_percent"`
	NetIO       string  `json:"net_io"`
	BlockIO     string  `json:"block_io"`
	PIDs        int     `json:"pids"`
	AutoRestart bool    `json:"auto_restart"`
}

type Image struct {
	ID       string `json:"id"`
	Repo     string `json:"repo"`
	Tag      string `json:"tag"`
	Size     string `json:"size"`
	Created  string `json:"created"`
	Digest   string `json:"digest"`
}

type Summary struct {
	Available   bool   `json:"available"`
	Version     string `json:"version"`
	Containers  int    `json:"containers"`
	Running     int    `json:"running"`
	Paused      int    `json:"paused"`
	Stopped     int    `json:"stopped"`
	Images      int    `json:"images"`
	Driver      string `json:"driver"`
	RootDir     string `json:"root_dir"`
	MemTotal    uint64 `json:"mem_total"`
	CPUTotal    int    `json:"cpu_total"`
}

func Available() bool {
	if !procutil.Exists("docker") {
		return false
	}
	_, err := procutil.Run(3*time.Second, "docker", "version", "--format", "{{.Server.Version}}")
	return err == nil
}

func List() ([]Container, error) {
	out, err := procutil.Run(8*time.Second, "docker", "ps", "-a", "--format", "{{json .}}")
	if err != nil {
		return nil, ErrUnavailable
	}
	containers := make([]Container, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw struct {
			ID         string `json:"ID"`
			Names      string `json:"Names"`
			Image      string `json:"Image"`
			State      string `json:"State"`
			Status     string `json:"Status"`
			Ports      string `json:"Ports"`
			CreatedAt  string `json:"CreatedAt"`
			RunningFor string `json:"RunningFor"`
		}
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}
		containers = append(containers, Container{
			ID: raw.ID, Name: raw.Names, Image: raw.Image, State: raw.State,
			Status: raw.Status, Ports: raw.Ports, CreatedAt: raw.CreatedAt, RunningFor: raw.RunningFor,
		})
	}
	return containers, nil
}

func Stats() map[string]Container {
	out, err := procutil.Run(8*time.Second, "docker", "stats", "--no-stream", "--format", "{{json .}}")
	if err != nil {
		return nil
	}
	result := map[string]Container{}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw struct {
			Container string `json:"Container"`
			Name      string `json:"Name"`
			CPUPerc   string `json:"CPUPerc"`
			MemUsage  string `json:"MemUsage"`
			MemPerc   string `json:"MemPerc"`
			NetIO     string `json:"NetIO"`
			BlockIO   string `json:"BlockIO"`
			PIDs      string `json:"PIDs"`
		}
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}
		used, limit := parseMemUsage(raw.MemUsage)
		result[raw.Container] = Container{
			Name: raw.Name, CPU: parsePercent(raw.CPUPerc), MemUsage: used, MemLimit: limit,
			MemPercent: parsePercent(raw.MemPerc), NetIO: raw.NetIO, BlockIO: raw.BlockIO,
			PIDs: atoi(raw.PIDs),
		}
	}
	return result
}

func Action(id, action string) error {
	allowed := map[string]bool{"start": true, "stop": true, "restart": true, "pause": true, "unpause": true, "kill": true}
	args := []string{}
	switch action {
	case "remove":
		args = []string{"rm", "-f", id}
	default:
		if !allowed[action] {
			return fmt.Errorf("不支持的容器操作: %s", action)
		}
		args = []string{action, id}
	}
	out, err := procutil.Run(30*time.Second, "docker", args...)
	if err != nil {
		return fmt.Errorf("%s", firstLine(out, err))
	}
	return nil
}

func Images() ([]Image, error) {
	out, err := procutil.Run(8*time.Second, "docker", "images", "--format", "{{json .}}")
	if err != nil {
		return nil, ErrUnavailable
	}
	images := make([]Image, 0)
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var raw struct {
			ID       string `json:"ID"`
			Repo     string `json:"Repository"`
			Tag      string `json:"Tag"`
			Size     string `json:"Size"`
			Created  string `json:"CreatedSince"`
			Digest   string `json:"Digest"`
		}
		if err := json.Unmarshal([]byte(line), &raw); err != nil {
			continue
		}
		images = append(images, Image{ID: raw.ID, Repo: raw.Repo, Tag: raw.Tag, Size: raw.Size, Created: raw.Created, Digest: raw.Digest})
	}
	return images, nil
}

func Logs(id string, tail int) (string, error) {
	out, err := procutil.Run(10*time.Second, "docker", "logs", "--tail", strconv.Itoa(tail), id)
	if err != nil && out == "" {
		return "", errors.New("读取容器日志失败")
	}
	return out, nil
}

func SummaryOf() Summary {
	s := Summary{}
	if !Available() {
		return s
	}
	s.Available = true
	out, err := procutil.Run(5*time.Second, "docker", "info", "--format", "{{json .}}")
	if err != nil {
		return s
	}
	var raw struct {
		Containers        int    `json:"Containers"`
		ContainersRunning int    `json:"ContainersRunning"`
		ContainersPaused  int    `json:"ContainersPaused"`
		ContainersStopped int    `json:"ContainersStopped"`
		Images            int    `json:"Images"`
		Driver            string `json:"Driver"`
		DockerRootDir     string `json:"DockerRootDir"`
		MemTotal          uint64 `json:"MemTotal"`
		NCPU              int    `json:"NCPU"`
		ServerVersion     string `json:"ServerVersion"`
	}
	if err := json.Unmarshal([]byte(out), &raw); err == nil {
		s.Version = raw.ServerVersion
		s.Containers, s.Running, s.Paused, s.Stopped = raw.Containers, raw.ContainersRunning, raw.ContainersPaused, raw.ContainersStopped
		s.Images, s.Driver, s.RootDir = raw.Images, raw.Driver, raw.DockerRootDir
		s.MemTotal, s.CPUTotal = raw.MemTotal, raw.NCPU
	}
	return s
}

func Pull(image string) (string, error) {
	if image == "" {
		return "", errors.New("镜像名不能为空")
	}
	out, err := procutil.Run(180*time.Second, "docker", "pull", image)
	return out, err
}

func parsePercent(s string) float64 {
	s = strings.TrimSpace(strings.TrimSuffix(s, "%"))
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func parseMemUsage(s string) (uint64, uint64) {
	parts := strings.Split(s, "/")
	if len(parts) != 2 {
		return 0, 0
	}
	return parseSize(strings.TrimSpace(parts[0])), parseSize(strings.TrimSpace(parts[1]))
}

func parseSize(s string) uint64 {
	s = strings.TrimSpace(s)
	mult := float64(1)
	switch {
	case strings.HasSuffix(s, "GiB"):
		mult, s = 1<<30, strings.TrimSuffix(s, "GiB")
	case strings.HasSuffix(s, "MiB"):
		mult, s = 1<<20, strings.TrimSuffix(s, "MiB")
	case strings.HasSuffix(s, "KiB"):
		mult, s = 1<<10, strings.TrimSuffix(s, "KiB")
	case strings.HasSuffix(s, "GB"):
		mult, s = 1e9, strings.TrimSuffix(s, "GB")
	case strings.HasSuffix(s, "MB"):
		mult, s = 1e6, strings.TrimSuffix(s, "MB")
	case strings.HasSuffix(s, "kB"):
		mult, s = 1e3, strings.TrimSuffix(s, "kB")
	case strings.HasSuffix(s, "B"):
		s = strings.TrimSuffix(s, "B")
	}
	v, _ := strconv.ParseFloat(strings.TrimSpace(s), 64)
	return uint64(v * mult)
}

func atoi(s string) int {
	v, _ := strconv.Atoi(strings.TrimSpace(s))
	return v
}

func firstLine(out string, err error) string {
	if out != "" {
		return strings.TrimSpace(strings.Split(out, "\n")[len(strings.Split(out, "\n"))-1])
	}
	if err != nil {
		return err.Error()
	}
	return "操作失败"
}
