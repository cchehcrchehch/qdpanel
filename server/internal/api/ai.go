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

type AIProvider struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	BaseURL     string `json:"base_url"`
	Model       string `json:"model"`
	Hint        string `json:"hint"`
	KeyRequired bool   `json:"key_required"`
}

var aiProviders = []AIProvider{
	{Key: "deepseek", Name: "DeepSeek", BaseURL: "https://api.deepseek.com/v1", Model: "deepseek-chat", Hint: "性价比高，支持工具调用", KeyRequired: true},
	{Key: "openai", Name: "OpenAI", BaseURL: "https://api.openai.com/v1", Model: "gpt-4o-mini", Hint: "需要可访问的海外网络", KeyRequired: true},
	{Key: "moonshot", Name: "Moonshot / Kimi", BaseURL: "https://api.moonshot.cn/v1", Model: "moonshot-v1-8k", Hint: "国产模型，长上下文", KeyRequired: true},
	{Key: "dashscope", Name: "通义千问", BaseURL: "https://dashscope.aliyuncs.com/compatible-mode/v1", Model: "qwen-plus", Hint: "阿里云百炼兼容接口", KeyRequired: true},
	{Key: "zhipu", Name: "智谱 GLM", BaseURL: "https://open.bigmodel.cn/api/paas/v4", Model: "glm-4-flash", Hint: "免费额度大，适合轻量诊断", KeyRequired: true},
	{Key: "siliconflow", Name: "硅基流动", BaseURL: "https://api.siliconflow.cn/v1", Model: "Qwen/Qwen2.5-7B-Instruct", Hint: "国内聚合网关，可按需换模型", KeyRequired: true},
	{Key: "ollama", Name: "Ollama（本地）", BaseURL: "http://127.0.0.1:11434/v1", Model: "qwen2.5:7b", Hint: "本机部署，不依赖外网；密钥可随意填", KeyRequired: false},
	{Key: "custom", Name: "自定义", BaseURL: "", Model: "", Hint: "自行填写 OpenAI 兼容地址与模型", KeyRequired: true},
}

func (a *App) handleAIProviders(w http.ResponseWriter, r *http.Request) {
	ok(w, map[string]any{"items": aiProviders})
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
