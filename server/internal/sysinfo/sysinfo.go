package sysinfo

import (
	"bufio"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

type CPUInfo struct {
	Usage     float64   `json:"usage"`
	Available bool      `json:"available"`
	Cores     int       `json:"cores"`
	Model     string    `json:"model"`
	Load      []float64 `json:"load"`
	Temp      float64   `json:"temp"`
	Arch      string    `json:"arch"`
}

type MemInfo struct {
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`
	Free      uint64  `json:"free"`
	Available uint64  `json:"available"`
	Cached    uint64  `json:"cached"`
	Usage     float64 `json:"usage"`
	SwapTotal uint64  `json:"swap_total"`
	SwapUsed  uint64  `json:"swap_used"`
}

type DiskInfo struct {
	Mount string  `json:"mount"`
	FSType string `json:"fs_type"`
	Total uint64  `json:"total"`
	Used  uint64  `json:"used"`
	Free  uint64  `json:"free"`
	Usage float64 `json:"usage"`
}

type NetInfo struct {
	RxBytes   uint64  `json:"rx_bytes"`
	TxBytes   uint64  `json:"tx_bytes"`
	RxSpeed   float64 `json:"rx_speed"`
	TxSpeed   float64 `json:"tx_speed"`
	LinkUp    bool    `json:"link_up"`
	Available bool    `json:"available"`
}

type GPUInfo struct {
	Name      string  `json:"name"`
	Vendor    string  `json:"vendor"`
	Driver    string  `json:"driver"`
	MemTotal  uint64  `json:"mem_total"`
	MemUsed   uint64  `json:"mem_used"`
	Usage     float64 `json:"usage"`
	Temp      float64 `json:"temp"`
}

type Overview struct {
	CPU      CPUInfo   `json:"cpu"`
	Mem      MemInfo   `json:"mem"`
	Disks    []DiskInfo `json:"disks"`
	Net      NetInfo   `json:"net"`
	GPUs     []GPUInfo `json:"gpus"`
	Hostname string    `json:"hostname"`
	OS       string    `json:"os"`
	Kernel   string    `json:"kernel"`
	Uptime   uint64    `json:"uptime"`
	Time     int64     `json:"time"`
}

type cpuTimes struct {
	idle, total uint64
}

type netTimes struct {
	rx, tx uint64
}

type Collector struct {
	mu       sync.Mutex
	lastCPU  cpuTimes
	lastNet  netTimes
	lastAt   time.Time
	netAt    time.Time
	cpuModel string
	cores    int
}

func New() *Collector {
	c := &Collector{cores: runtime.NumCPU()}
	if f, err := os.Open("/proc/cpuinfo"); err == nil {
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			line := sc.Text()
			if strings.HasPrefix(line, "model name") || strings.HasPrefix(line, "Model") || strings.HasPrefix(line, "Hardware") {
				if i := strings.Index(line, ":"); i > 0 {
					c.cpuModel = strings.TrimSpace(line[i+1:])
					break
				}
			}
		}
		f.Close()
	}
	if c.cpuModel == "" {
		c.cpuModel = runtime.GOARCH
	}
	return c
}

func (c *Collector) Collect() Overview {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	ov := Overview{Time: now.Unix(), CPU: CPUInfo{Cores: c.cores, Model: c.cpuModel, Arch: runtime.GOARCH}}

	ct, cpErr := readCPUTimes()
	ov.CPU.Available = cpErr == nil
	if c.lastAt.IsZero() {
		ov.CPU.Usage = 0
	} else {
		ov.CPU.Usage = sampleCPU(ct, c.lastCPU)
	}
	c.lastCPU = ct

	ov.CPU.Load = readLoad()
	ov.CPU.Temp = readTemp()
	ov.Mem = readMem()

	nt, netErr := readNetTimes()
	ov.Net.Available = netErr == nil
	if !c.netAt.IsZero() {
		elapsed := now.Sub(c.netAt).Seconds()
		if elapsed > 0 {
			if nt.rx >= c.lastNet.rx {
				ov.Net.RxSpeed = float64(nt.rx-c.lastNet.rx) / elapsed
			}
			if nt.tx >= c.lastNet.tx {
				ov.Net.TxSpeed = float64(nt.tx-c.lastNet.tx) / elapsed
			}
		}
	}
	ov.Net.RxBytes = nt.rx
	ov.Net.TxBytes = nt.tx
	ov.Net.LinkUp = nt.rx > 0
	c.lastNet = nt
	c.netAt = now
	c.lastAt = now

	ov.Disks = readDisks()
	ov.GPUs = readGPUs()
	ov.Hostname, _ = os.Hostname()
	ov.OS = readOS()
	ov.Kernel = readKernel()
	ov.Uptime = readUptime()
	return ov
}

func sampleCPU(cur, prev cpuTimes) float64 {
	if cur.total <= prev.total {
		return 0
	}
	idleDelta := float64(cur.idle - prev.idle)
	totalDelta := float64(cur.total - prev.total)
	if totalDelta <= 0 {
		return 0
	}
	usage := (1 - idleDelta/totalDelta) * 100
	if usage < 0 {
		return 0
	}
	if usage > 100 {
		return 100
	}
	return round2(usage)
}

func readCPUTimes() (cpuTimes, error) {
	f, err := os.Open("/proc/stat")
	if err != nil {
		return cpuTimes{}, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, "cpu ") {
			continue
		}
		fields := strings.Fields(line)[1:]
		var vals []uint64
		for _, f := range fields {
			v, _ := strconv.ParseUint(f, 10, 64)
			vals = append(vals, v)
		}
		var total, idle uint64
		for i, v := range vals {
			total += v
			if i == 3 || i == 4 {
				idle += v
			}
		}
		return cpuTimes{idle: idle, total: total}, nil
	}
	return cpuTimes{}, nil
}

func readLoad() []float64 {
	raw, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return []float64{0, 0, 0}
	}
	fields := strings.Fields(string(raw))
	out := make([]float64, 0, 3)
	for i := 0; i < 3 && i < len(fields); i++ {
		v, _ := strconv.ParseFloat(fields[i], 64)
		out = append(out, round2(v))
	}
	for len(out) < 3 {
		out = append(out, 0)
	}
	return out
}

func readTemp() float64 {
	entries, err := os.ReadDir("/sys/class/thermal")
	if err != nil {
		return 0
	}
	var max float64
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "thermal_zone") {
			continue
		}
		raw, err := os.ReadFile("/sys/class/thermal/" + e.Name() + "/temp")
		if err != nil {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(string(raw)), 64)
		if err != nil {
			continue
		}
		if v > 200 {
			v /= 1000
		}
		if v > max {
			max = v
		}
	}
	return round2(max)
}

func readMem() MemInfo {
	f, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemInfo{}
	}
	defer f.Close()
	vals := map[string]uint64{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 2 {
			continue
		}
		key := strings.TrimSuffix(fields[0], ":")
		v, _ := strconv.ParseUint(fields[1], 10, 64)
		vals[key] = v * 1024
	}
	m := MemInfo{
		Total:     vals["MemTotal"],
		Free:      vals["MemFree"],
		Available: vals["MemAvailable"],
		Cached:    vals["Cached"],
		SwapTotal: vals["SwapTotal"],
	}
	m.SwapUsed = m.SwapTotal - vals["SwapFree"]
	if m.Total > 0 {
		m.Used = m.Total - m.Available
		if m.Used > m.Total {
			m.Used = m.Total
		}
		m.Usage = round2(float64(m.Used) / float64(m.Total) * 100)
	}
	return m
}

func readNetTimes() (netTimes, error) {
	f, err := os.Open("/proc/net/dev")
	if err != nil {
		return netTimes{}, err
	}
	defer f.Close()
	var out netTimes
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		i := strings.Index(line, ":")
		if i < 0 {
			continue
		}
		iface := strings.TrimSpace(line[:i])
		if iface == "lo" {
			continue
		}
		fields := strings.Fields(line[i+1:])
		if len(fields) < 9 {
			continue
		}
		rx, _ := strconv.ParseUint(fields[0], 10, 64)
		tx, _ := strconv.ParseUint(fields[8], 10, 64)
		out.rx += rx
		out.tx += tx
	}
	return out, nil
}

func readDisks() []DiskInfo {
	raw, err := os.ReadFile("/proc/mounts")
	disks := make([]DiskInfo, 0)
	if err != nil {
		return disks
	}
	seen := map[string]bool{}
	sc := bufio.NewScanner(strings.NewReader(string(raw)))
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		dev, mount, fs := fields[0], fields[1], fields[2]
		if seen[dev] || !strings.HasPrefix(dev, "/dev/") {
			continue
		}
		if fs == "tmpfs" || fs == "devtmpfs" || fs == "squashfs" || fs == "overlay" {
			continue
		}
		seen[dev] = true
		var st syscall.Statfs_t
		if err := syscall.Statfs(mount, &st); err != nil {
			continue
		}
		total := st.Blocks * uint64(st.Bsize)
		free := st.Bavail * uint64(st.Bsize)
		used := total - free
		var usage float64
		if total > 0 {
			usage = round2(float64(used) / float64(total) * 100)
		}
		disks = append(disks, DiskInfo{Mount: mount, FSType: fs, Total: total, Used: used, Free: free, Usage: usage})
	}
	return disks
}

func readGPUs() []GPUInfo {
	out := make([]GPUInfo, 0)
	entries, err := os.ReadDir("/sys/class/drm")
	if err != nil {
		return out
	}
	if err != nil {
		return out
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "card") || strings.Contains(e.Name(), "-") {
			continue
		}
		base := "/sys/class/drm/" + e.Name() + "/device"
		vendor := readFileTrim(base + "/vendor")
		driver := ""
		if link, err := os.Readlink(base + "/driver"); err == nil {
			driver = strings.TrimPrefix(link, "/sys/bus/")
		}
		if vendor == "" && driver == "" {
			continue
		}
		vendorName := map[string]string{"0x10de": "NVIDIA", "0x1002": "AMD", "0x8086": "Intel", "0x1af4": "Virtio"}[vendor]
		if vendorName == "" {
			vendorName = "Unknown"
		}
		out = append(out, GPUInfo{Name: driver, Vendor: vendorName, Driver: driver})
	}
	return out
}

func readOS() string {
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return runtime.GOOS
	}
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.HasPrefix(line, "PRETTY_NAME=") {
			return strings.Trim(strings.TrimPrefix(line, "PRETTY_NAME="), "\"")
		}
	}
	return runtime.GOOS
}

func readKernel() string {
	raw, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func readUptime() uint64 {
	raw, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return 0
	}
	fields := strings.Fields(string(raw))
	if len(fields) == 0 {
		return 0
	}
	v, _ := strconv.ParseFloat(fields[0], 64)
	return uint64(v)
}

func readFileTrim(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(raw))
}

func round2(v float64) float64 {
	return float64(int(v*100+0.5)) / 100
}
