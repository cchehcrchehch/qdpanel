package kvmx

import (
	"errors"
	"net"
	"strconv"
	"strings"
	"time"

	"qdpanel/internal/procutil"
)

// VNCEndpoint 返回虚拟机的 VNC 监听地址与端口
func VNCEndpoint(name string) (string, int, error) {
	if !Available() {
		return "", 0, ErrUnavailable
	}
	out, err := procutil.Run(5*time.Second, "virsh", "domdisplay", name)
	if err != nil {
		return "", 0, errors.New(strings.TrimSpace(out))
	}
	display := strings.TrimSpace(out)
	if display == "" {
		return "", 0, errors.New("虚拟机没有 VNC 显示（可能是 headless 或未运行）")
	}
	if !strings.HasPrefix(display, "vnc://") {
		return "", 0, errors.New("当前显示类型不是 VNC：" + display)
	}
	host, portStr, err := net.SplitHostPort(strings.TrimPrefix(display, "vnc://"))
	if err != nil {
		return "", 0, errors.New("无法解析 VNC 地址：" + display)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil || port <= 0 {
		return "", 0, errors.New("VNC 端口无效")
	}
	if host == "0.0.0.0" || host == "::" || host == "" {
		host = "127.0.0.1"
	}
	return host, port, nil
}
