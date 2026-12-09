package ai

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type ToolCall struct {
	ID       string `json:"id"`
	Type     string `json:"type"`
	Function struct {
		Name      string `json:"name"`
		Arguments string `json:"arguments"`
	} `json:"function"`
}

type Message struct {
	Role       string     `json:"role"`
	Content    string     `json:"content"`
	ToolCalls  []ToolCall `json:"tool_calls,omitempty"`
	ToolCallID string     `json:"tool_call_id,omitempty"`
}

type ChatRequest struct {
	Model       string    `json:"model"`
	Messages    []Message `json:"messages"`
	Tools       []ToolDef `json:"tools,omitempty"`
	Temperature float64   `json:"temperature"`
	Stream      bool      `json:"stream"`
}

type ToolDef struct {
	Type     string `json:"type"`
	Function struct {
		Name        string         `json:"name"`
		Description string         `json:"description"`
		Parameters  map[string]any `json:"parameters"`
	} `json:"function"`
}

type ChatResponse struct {
	Choices []struct {
		Message      Message `json:"message"`
		FinishReason string  `json:"finish_reason"`
	} `json:"choices"`
	Error *struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	} `json:"error"`
}

var errNotConfigured = errors.New("AI Agent 未配置：请先在「设置 → AI Agent」填写接口地址、模型与密钥")

func (a *Agent) configured() (baseURL, model, key string, err error) {
	enabled, base, m, k := a.aiConfig()
	if !enabled {
		return "", "", "", errors.New("AI Agent 未启用：请在「设置 → AI Agent」开启")
	}
	if base == "" || m == "" || k == "" {
		return "", "", "", errNotConfigured
	}
	return strings.TrimRight(base, "/"), m, k, nil
}

func (a *Agent) call(baseURL, key, model string, messages []Message, tools []ToolDef, stream bool) (*http.Response, error) {
	reqBody := ChatRequest{
		Model:       model,
		Messages:    messages,
		Temperature: 0.2,
		Stream:      stream,
	}
	if len(tools) > 0 {
		reqBody.Tools = tools
	}
	raw, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, baseURL+"/chat/completions", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+key)

	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求模型服务失败: %v", err)
	}
	if resp.StatusCode >= 400 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		resp.Body.Close()
		var e struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if json.Unmarshal(body, &e) == nil && e.Error.Message != "" {
			return nil, fmt.Errorf("模型服务返回 %d: %s", resp.StatusCode, e.Error.Message)
		}
		return nil, fmt.Errorf("模型服务返回 %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return resp, nil
}

func (a *Agent) chatOnce(baseURL, key, model string, messages []Message, tools []ToolDef) (Message, error) {
	resp, err := a.call(baseURL, key, model, messages, tools, false)
	if err != nil {
		return Message{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return Message{}, err
	}
	var cr ChatResponse
	if err := json.Unmarshal(body, &cr); err != nil {
		return Message{}, errors.New("模型返回格式无法解析")
	}
	if cr.Error != nil && cr.Error.Message != "" {
		return Message{}, errors.New(cr.Error.Message)
	}
	if len(cr.Choices) == 0 {
		return Message{}, errors.New("模型未返回内容")
	}
	return cr.Choices[0].Message, nil
}

// streamFinal 发送最终回答（服务端已拿到完整文本，这里逐块下发以便前端流式渲染）
func streamFinal(w io.Writer, flush func(), text string) {
	const chunk = 24
	runes := []rune(text)
	for i := 0; i < len(runes); i += chunk {
		end := i + chunk
		if end > len(runes) {
			end = len(runes)
		}
		writeEvent(w, "delta", map[string]any{"content": string(runes[i:end])})
		if flush != nil {
			flush()
		}
		time.Sleep(18 * time.Millisecond)
	}
}

func writeEvent(w io.Writer, event string, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, raw)
}
