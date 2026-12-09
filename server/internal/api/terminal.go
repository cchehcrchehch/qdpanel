package api

import (
	"encoding/json"
	"net/http"
	"os"

	"qdpanel/internal/termx"
	"qdpanel/internal/ws"
)

type terminalControl struct {
	Type string `json:"type"`
	Cols uint16 `json:"cols"`
	Rows uint16 `json:"rows"`
}

func resolveShell(requested string) string {
	if requested != "" {
		if _, err := os.Stat(requested); err == nil {
			return requested
		}
	}
	for _, candidate := range []string{"/bin/bash", "/bin/sh", "/bin/ash"} {
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	return "/bin/sh"
}

func (a *App) handleTerminal(w http.ResponseWriter, r *http.Request) {
	conn, err := ws.Upgrade(w, r)
	if err != nil {
		return
	}
	shell := resolveShell(r.URL.Query().Get("shell"))
	session, err := termx.Start(shell)
	if err != nil {
		conn.WriteMessage(ws.OpText, []byte("\r\n无法启动终端: "+err.Error()+"\r\n"))
		conn.Close()
		return
	}
	defer session.Close()
	defer conn.Close()

	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 8192)
		for {
			n, err := session.Read(buf)
			if n > 0 {
				if werr := conn.WriteMessage(ws.OpBinary, buf[:n]); werr != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	for {
		opcode, data, err := conn.ReadMessage()
		if err != nil {
			break
		}
		switch opcode {
		case ws.OpBinary:
			_, _ = session.Write(data)
		case ws.OpText:
			var ctl terminalControl
			if json.Unmarshal(data, &ctl) == nil && ctl.Type == "resize" && ctl.Cols > 0 && ctl.Rows > 0 {
				session.Resize(ctl.Cols, ctl.Rows)
			}
		case ws.OpClose:
			return
		}
	}
}
