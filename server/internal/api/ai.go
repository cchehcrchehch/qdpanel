package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"qdpanel/internal/ai"
	"qdpanel/internal/kvstore"
)

type aiConfigView struct {
	Enabled      bool   `json:"enabled"`
	BaseURL      string `json:"base_url"`
	Model        string `json:"model"`
	HasKey       bool   `json:"has_key"`
	SystemPrompt string `json:"system_prompt"`
}

func (a *App) aiConfigView() aiConfigView {
	var s kvstore.Setting
	a.store.View(func(st *kvstore.State) { s = st.Settings })
	return aiConfigView{
		Enabled:      s.AIEnabled,
		BaseURL:      s.AIBaseURL,
		Model:        s.AIModel,
		HasKey:       s.AIAPIKey != "",
		SystemPrompt: s.AISystemPrompt,
	}
}

func (a *App) handleAIConfig(w http.ResponseWriter, r *http.Request) {
	ok(w, a.aiConfigView())
}

func (a *App) handleAIUpdateConfig(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Enabled      bool   `json:"enabled"`
		BaseURL      string `json:"base_url"`
		Model        string `json:"model"`
		APIKey       string `json:"api_key"`
		SystemPrompt string `json:"system_prompt"`
		ClearKey     bool   `json:"clear_key"`
	}
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	req.BaseURL = strings.TrimSpace(req.BaseURL)
	if req.BaseURL != "" && !strings.HasPrefix(req.BaseURL, "http://") && !strings.HasPrefix(req.BaseURL, "https://") {
		fail(w, http.StatusBadRequest, "接口地址需以 http:// 或 https:// 开头")
		return
	}
	a.store.Update(func(s *kvstore.State) error {
		s.Settings.AIEnabled = req.Enabled
		if req.BaseURL != "" {
			s.Settings.AIBaseURL = strings.TrimRight(req.BaseURL, "/")
		}
		if req.Model != "" {
			s.Settings.AIModel = req.Model
		}
		s.Settings.AISystemPrompt = req.SystemPrompt
		if req.ClearKey {
			s.Settings.AIAPIKey = ""
		} else if req.APIKey != "" {
			s.Settings.AIAPIKey = req.APIKey
		}
		return nil
	})
	ok(w, a.aiConfigView())
}

func (a *App) handleAISessions(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{"items": a.aiSessions.List()})
}

func (a *App) handleAISessionDetail(w http.ResponseWriter, r *http.Request) {
	session, found := a.aiSessions.Get(r.PathValue("id"))
	if !found {
		fail(w, http.StatusNotFound, "会话不存在")
		return
	}
	ok(w, session)
}

func (a *App) handleAIClearSession(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" || id == "new" {
		ok(w, nil)
		return
	}
	if !a.aiSessions.Clear(id) {
		fail(w, http.StatusNotFound, "会话不存在")
		return
	}
	ok(w, nil)
}

func (a *App) handleAIDeleteSession(w http.ResponseWriter, r *http.Request) {
	if !a.aiSessions.Delete(r.PathValue("id")) {
		fail(w, http.StatusNotFound, "会话不存在")
		return
	}
	ok(w, nil)
}

type aiChatRequest struct {
	SessionID string `json:"session_id"`
	Message   string `json:"message"`
}

func (a *App) handleAIChat(w http.ResponseWriter, r *http.Request) {
	var req aiChatRequest
	if err := decode(r, &req); err != nil {
		fail(w, http.StatusBadRequest, "请求格式错误")
		return
	}
	req.Message = strings.TrimSpace(req.Message)
	if req.Message == "" {
		fail(w, http.StatusBadRequest, "消息不能为空")
		return
	}
	if len([]rune(req.Message)) > 4000 {
		fail(w, http.StatusBadRequest, "单条消息过长")
		return
	}

	flusher, canFlush := w.(http.Flusher)
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	emit := func(event string, payload any) {
		raw := mustJSON(payload)
		fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, raw)
		if canFlush {
			flusher.Flush()
		}
	}

	session, found := a.aiSessions.Get(req.SessionID)
	if !found {
		session = a.aiSessions.Create("")
	}
	emit("meta", map[string]any{"session_id": session.ID, "title": session.Title})

	history := append([]ai.Message{}, session.Messages...)
	reply, err := a.aiAgent.Chat(history, req.Message, emit)
	if err != nil {
		emit("error", map[string]any{"message": err.Error()})
		return
	}
	a.aiSessions.Append(session.ID, ai.Message{Role: "user", Content: req.Message})
	a.aiSessions.Append(session.ID, ai.Message{Role: "assistant", Content: reply})
	emit("done", map[string]any{"session_id": session.ID, "content": reply})
}

func mustJSON(v any) string {
	raw, err := json.Marshal(v)
	if err != nil {
		return "{}"
	}
	return string(raw)
}
