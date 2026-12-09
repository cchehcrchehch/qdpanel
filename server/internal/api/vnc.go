package api

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"qdpanel/internal/kvmx"
	"qdpanel/internal/ws"
)

// handleKVMVNC 把浏览器 WebSocket 与虚拟机 VNC TCP 端口互通，供 noVNC 使用
func (a *App) handleKVMVNC(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if demoKVMEnabled() {
		fail(w, http.StatusBadRequest, "预览模式不支持 VNC 控制台")
		return
	}
	if okay, reason := a.kvmReady(); !okay {
		fail(w, http.StatusBadRequest, reason)
		return
	}
	host, port, err := kvmx.VNCEndpoint(name)
	if err != nil {
		fail(w, http.StatusBadRequest, err.Error())
		return
	}
	conn, err := ws.Upgrade(w, r)
	if err != nil {
		return
	}
	defer conn.Close()

	tcp, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", host, port), 5*time.Second)
	if err != nil {
		conn.WriteMessage(ws.OpText, []byte("无法连接 VNC: "+err.Error()))
		return
	}
	defer tcp.Close()

	go func() {
		for {
			op, data, err := conn.ReadMessage()
			if err != nil {
				tcp.Close()
				return
			}
			switch op {
			case ws.OpBinary, ws.OpText:
				if _, werr := tcp.Write(data); werr != nil {
					return
				}
			case ws.OpClose:
				tcp.Close()
				return
			}
		}
	}()

	buf := make([]byte, 16384)
	for {
		n, err := tcp.Read(buf)
		if n > 0 {
			if werr := conn.WriteMessage(ws.OpBinary, buf[:n]); werr != nil {
				return
			}
		}
		if err != nil {
			return
		}
	}
}
