package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type Entry struct {
	Time   int64  `json:"time"`
	User   string `json:"user"`
	Method string `json:"method"`
	Path   string `json:"path"`
	Status int    `json:"status"`
	IP     string `json:"ip"`
}

type Log struct {
	mu    sync.Mutex
	path  string
	items []Entry
	max   int
	count int
}

// New 加载审计日志（最多保留 max 条）
func New(dir string, max int) *Log {
	if max <= 0 {
		max = 500
	}
	l := &Log{path: filepath.Join(dir, "audit.json"), max: max}
	if raw, err := os.ReadFile(l.path); err == nil {
		var items []Entry
		if json.Unmarshal(raw, &items) == nil {
			if len(items) > max {
				items = items[len(items)-max:]
			}
			l.items = items
		}
	}
	return l
}

// Add 记录一条操作，每 10 条落盘一次
func (l *Log) Add(e Entry) {
	if e.Time == 0 {
		e.Time = time.Now().Unix()
	}
	l.mu.Lock()
	l.items = append(l.items, e)
	if len(l.items) > l.max {
		l.items = l.items[len(l.items)-l.max:]
	}
	l.count++
	needSave := l.count%10 == 0
	l.mu.Unlock()
	if needSave {
		l.Save()
	}
}

func (l *Log) Save() {
	l.mu.Lock()
	raw, err := json.Marshal(l.items)
	l.mu.Unlock()
	if err != nil {
		return
	}
	tmp := l.path + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) == nil {
		os.Rename(tmp, l.path)
	}
}

// List 返回最近 limit 条（倒序）
func (l *Log) List(limit int) []Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	if limit <= 0 || limit > len(l.items) {
		limit = len(l.items)
	}
	out := make([]Entry, 0, limit)
	for i := len(l.items) - 1; i >= 0 && len(out) < limit; i-- {
		out = append(out, l.items[i])
	}
	return out
}
