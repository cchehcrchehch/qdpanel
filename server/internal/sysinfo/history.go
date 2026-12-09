package sysinfo

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Point struct {
	T   int64   `json:"t"`
	CPU float64 `json:"cpu"`
	Mem float64 `json:"mem"`
	Rx  uint64  `json:"rx"`
	Tx  uint64  `json:"tx"`
}

type History struct {
	mu     sync.RWMutex
	path   string
	points []Point
	max    int
	mon    *Collector
	count  int
}

// NewHistory 加载历史采样文件（最多保留 7 天，按分钟采样）
func NewHistory(dir string, mon *Collector) *History {
	h := &History{
		path: filepath.Join(dir, "monitor-history.json"),
		max:  7 * 24 * 60,
		mon:  mon,
	}
	if raw, err := os.ReadFile(h.path); err == nil {
		var points []Point
		if json.Unmarshal(raw, &points) == nil {
			if len(points) > h.max {
				points = points[len(points)-h.max:]
			}
			h.points = points
		}
	}
	return h
}

// Start 每隔 interval 采样一次，并定期落盘
func (h *History) Start(interval time.Duration) {
	if interval <= 0 {
		interval = time.Minute
	}
	go func() {
		h.sample()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for range ticker.C {
			h.sample()
		}
	}()
}

func (h *History) sample() {
	ov := h.mon.Collect()
	p := Point{
		T:   time.Now().Unix(),
		CPU: ov.CPU.Usage,
		Mem: ov.Mem.Usage,
		Rx:  ov.Net.RxBytes,
		Tx:  ov.Net.TxBytes,
	}
	h.mu.Lock()
	h.points = append(h.points, p)
	if len(h.points) > h.max {
		h.points = h.points[len(h.points)-h.max:]
	}
	h.count++
	needSave := h.count%10 == 0
	h.mu.Unlock()
	if needSave {
		h.Save()
	}
}

func (h *History) Save() {
	h.mu.RLock()
	raw, err := json.Marshal(h.points)
	h.mu.RUnlock()
	if err != nil {
		return
	}
	tmp := h.path + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) == nil {
		os.Rename(tmp, h.path)
	}
}

// Query 返回 since 之后的采样点
func (h *History) Query(since int64) []Point {
	h.mu.RLock()
	defer h.mu.RUnlock()
	out := make([]Point, 0, len(h.points))
	for _, p := range h.points {
		if p.T >= since {
			out = append(out, p)
		}
	}
	return out
}
