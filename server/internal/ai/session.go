package ai

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"
)

type Session struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Messages  []Message `json:"messages"`
	CreatedAt int64     `json:"created_at"`
	UpdatedAt int64     `json:"updated_at"`
}

type SessionStore struct {
	mu    sync.Mutex
	path  string
	items map[string]*Session
	max   int
}

type sessionFile struct {
	Sessions []*Session `json:"sessions"`
}

func NewSessionStore(dir string) *SessionStore {
	s := &SessionStore{
		path:  filepath.Join(dir, "ai-sessions.json"),
		items: map[string]*Session{},
		max:   30,
	}
	if raw, err := os.ReadFile(s.path); err == nil {
		var f sessionFile
		if json.Unmarshal(raw, &f) == nil {
			for _, item := range f.Sessions {
				if item != nil && item.ID != "" {
					s.items[item.ID] = item
				}
			}
		}
	}
	return s
}

func (s *SessionStore) List() []*Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := make([]*Session, 0, len(s.items))
	for _, item := range s.items {
		cp := *item
		cp.Messages = nil
		list = append(list, &cp)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].UpdatedAt > list[j].UpdatedAt })
	return list
}

func (s *SessionStore) Get(id string) (*Session, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[id]
	return item, ok
}

func (s *SessionStore) Create(title string) *Session {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().Unix()
	item := &Session{ID: newID(), Title: title, CreatedAt: now, UpdatedAt: now, Messages: []Message{}}
	s.items[item.ID] = item
	s.pruneLocked()
	s.saveLocked()
	return item
}

func (s *SessionStore) Append(id string, msgs ...Message) {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[id]
	if !ok {
		return
	}
	item.Messages = append(item.Messages, msgs...)
	item.UpdatedAt = time.Now().Unix()
	if item.Title == "" && len(msgs) > 0 && msgs[0].Role == "user" {
		item.Title = truncate(msgs[0].Content, 28)
	}
	s.saveLocked()
}

func (s *SessionStore) Clear(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	item, ok := s.items[id]
	if !ok {
		return false
	}
	item.Messages = []Message{}
	item.UpdatedAt = time.Now().Unix()
	s.saveLocked()
	return true
}

func (s *SessionStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.items[id]; !ok {
		return false
	}
	delete(s.items, id)
	s.saveLocked()
	return true
}

func (s *SessionStore) pruneLocked() {
	if len(s.items) <= s.max {
		return
	}
	type pair struct {
		id string
		at int64
	}
	all := make([]pair, 0, len(s.items))
	for id, item := range s.items {
		all = append(all, pair{id: id, at: item.UpdatedAt})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].at < all[j].at })
	for i := 0; i < len(all)-s.max; i++ {
		delete(s.items, all[i].id)
	}
}

func (s *SessionStore) saveLocked() {
	list := make([]*Session, 0, len(s.items))
	for _, item := range s.items {
		list = append(list, item)
	}
	raw, err := json.MarshalIndent(sessionFile{Sessions: list}, "", "  ")
	if err != nil {
		return
	}
	tmp := s.path + ".tmp"
	if os.WriteFile(tmp, raw, 0o600) == nil {
		os.Rename(tmp, s.path)
	}
}

func newID() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)
	return "ai-" + hex.EncodeToString(buf)
}

func truncate(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	return string(runes[:n]) + "…"
}
