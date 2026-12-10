package api

import (
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// addressState 缓存本机内网/公网地址，启动时识别，公网地址定期刷新
type addressState struct {
	mu       sync.RWMutex
	localIP  string
	publicIP string
	port     string
}

func detectLocalIP() string {
	conn, err := net.DialTimeout("udp", "8.8.8.8:80", 3*time.Second)
	if err != nil {
		return ""
	}
	defer conn.Close()
	if addr, ok := conn.LocalAddr().(*net.UDPAddr); ok {
		return addr.IP.String()
	}
	return ""
}

func detectPublicIP() string {
	client := &http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get("https://api.ipify.org")
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return ""
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 64))
	if err != nil {
		return ""
	}
	ip := strings.TrimSpace(string(raw))
	if net.ParseIP(ip) == nil {
		return ""
	}
	return ip
}

func (a *App) initAddresses() {
	a.addrState = &addressState{}
	a.addrState.localIP = detectLocalIP()
	a.addrState.port = portOf(a.cfg.Addr)
	go func() {
		a.addrState.mu.Lock()
		a.addrState.publicIP = detectPublicIP()
		a.addrState.mu.Unlock()
		ticker := time.NewTicker(30 * time.Minute)
		defer ticker.Stop()
		for range ticker.C {
			ip := detectPublicIP()
			a.addrState.mu.Lock()
			if ip != "" {
				a.addrState.publicIP = ip
			}
			a.addrState.mu.Unlock()
		}
	}()
}

func portOf(addr string) string {
	if i := strings.LastIndexByte(addr, ':'); i >= 0 && i < len(addr)-1 {
		return addr[i+1:]
	}
	return "8090"
}

// addresses 返回当前识别的内网、公网地址与监听端口
func (a *App) addresses() (local, public, port string) {
	if a.addrState == nil {
		return "", "", ""
	}
	a.addrState.mu.RLock()
	defer a.addrState.mu.RUnlock()
	return a.addrState.localIP, a.addrState.publicIP, a.addrState.port
}

// preferredBaseURL 生成对外可用的基础地址：优先公网，其次内网，最后回退 host
func (a *App) preferredBaseURL(host string, tls bool) string {
	scheme := "http"
	if tls {
		scheme = "https"
	}
	local, public, port := a.addresses()
	hostname := host
	if i := strings.LastIndexByte(host, ':'); i > 0 {
		hostname = host[:i]
	}
	internal := hostname == "" || hostname == "127.0.0.1" || hostname == "localhost" || hostname == "0.0.0.0" || hostname == "::1"
	if internal {
		ip := public
		if ip == "" {
			ip = local
		}
		if ip != "" {
			p := port
			if p == "" {
				p = "8090"
			}
			return scheme + "://" + net.JoinHostPort(ip, p)
		}
	}
	return scheme + "://" + host
}

var _ = strconv.Itoa
