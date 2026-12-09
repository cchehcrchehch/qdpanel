#!/bin/sh
# QdPanel 安装与管理脚本
# 用法: sh qdcop.sh [install|update|start|stop|restart|status|reset-password|uninstall]
set -eu

QDP_VERSION="1.0.0"
INSTALL_DIR="${QDP_INSTALL_DIR:-/opt/qdpanel}"
DATA_DIR="$INSTALL_DIR/data"
BIN="$INSTALL_DIR/qdpanel-server"
WEB_DIR="$INSTALL_DIR/webdist"
PORT="${QDP_PORT:-8090}"
SCRIPT_DIR=$(cd "$(dirname "$0")" && pwd)
SERVICE_PATH="/etc/systemd/system/qdpanel.service"

log() { printf '\033[36m[QdPanel]\033[0m %s\n' "$*"; }
warn() { printf '\033[33m[QdPanel]\033[0m %s\n' "$*"; }
die() { printf '\033[31m[QdPanel]\033[0m %s\n' "$*" >&2; exit 1; }

require_root() {
    if [ "$(id -u)" -ne 0 ]; then
        die "需要 root 权限，请先执行 sudo -i 或 su - 切换到 root"
    fi
}

need_cmd() {
    command -v "$1" >/dev/null 2>&1
}

update_packages() {
    log "更新软件包索引"
    if need_cmd apk; then
        apk update >/dev/null 2>&1 || warn "apk update 失败，继续"
    elif need_cmd apt-get; then
        apt-get update >/dev/null 2>&1 || warn "apt-get update 失败，继续"
    elif need_cmd dnf; then
        dnf makecache >/dev/null 2>&1 || warn "dnf 缓存失败，继续"
    fi
}

install_base_tools() {
    log "安装基础工具"
    if need_cmd apk; then
        apk add --no-cache curl tar libstdc++ >/dev/null 2>&1 || true
    elif need_cmd apt-get; then
        DEBIAN_FRONTEND=noninteractive apt-get install -y curl tar >/dev/null 2>&1 || true
    fi
}

find_payload() {
    for f in "$SCRIPT_DIR/qdpanel-server" "$SCRIPT_DIR/../server/qdpanel-server" "$SCRIPT_DIR/qdpanel-full.tar.gz"; do
        [ -e "$f" ] && echo "$f" && return 0
    done
    return 1
}

install_binaries() {
    log "安装后端与前端资源到 $INSTALL_DIR"
    mkdir -p "$INSTALL_DIR" "$DATA_DIR"

    payload=$(find_payload) || die "未找到安装包：请将 qdpanel-server 与 webdist 放在 $SCRIPT_DIR 下"
    if [ -f "$payload" ]; then
        case "$payload" in
            *.tar.gz)
                tar -xzf "$payload" -C "$INSTALL_DIR"
                ;;
            *)
                cp "$payload" "$BIN"
                ;;
        esac
    fi

    if [ ! -f "$BIN" ]; then
        die "安装包缺少后端可执行文件"
    fi
    chmod +x "$BIN"

    if [ -d "$SCRIPT_DIR/webdist" ]; then
        rm -rf "$WEB_DIR"
        cp -R "$SCRIPT_DIR/webdist" "$WEB_DIR"
    fi
    if [ ! -d "$WEB_DIR" ]; then
        warn "未找到 webdist，面板将只提供 API（请将前端构建产物放到 $WEB_DIR）"
    fi
}

write_service() {
    if [ -d /run/systemd/system ]; then
        log "写入 systemd 服务"
        cat > "$SERVICE_PATH" <<EOF
[Unit]
Description=QdPanel Server
After=network.target

[Service]
Type=simple
ExecStart=$BIN -addr 0.0.0.0:$PORT -data $DATA_DIR -web $WEB_DIR
Restart=on-failure
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF
        systemctl daemon-reload
        systemctl enable qdpanel >/dev/null 2>&1 || true
    else
        warn "未检测到 systemd，使用 nohup 方式托管进程"
    fi
}

start_service() {
    if [ -d /run/systemd/system ]; then
        systemctl restart qdpanel
        sleep 1
        systemctl --no-pager --lines=5 status qdpanel || true
        return
    fi
    if [ -f "$INSTALL_DIR/qdpanel.pid" ]; then
        pid=$(cat "$INSTALL_DIR/qdpanel.pid" 2>/dev/null || true)
        if [ -n "$pid" ] && kill -0 "$pid" 2>/dev/null; then
            log "服务已在运行 (pid $pid)"
            return
        fi
    fi
    nohup "$BIN" -addr "0.0.0.0:$PORT" -data "$DATA_DIR" -web "$WEB_DIR" \
        > "$INSTALL_DIR/qdpanel.log" 2>&1 &
    echo $! > "$INSTALL_DIR/qdpanel.pid"
    sleep 1
    log "服务已启动 (pid $(cat "$INSTALL_DIR/qdpanel.pid"))，日志: $INSTALL_DIR/qdpanel.log"
}

stop_service() {
    if [ -d /run/systemd/system ] && systemctl list-unit-files 2>/dev/null | grep -q '^qdpanel.service'; then
        systemctl stop qdpanel || true
        return
    fi
    if [ -f "$INSTALL_DIR/qdpanel.pid" ]; then
        pid=$(cat "$INSTALL_DIR/qdpanel.pid")
        kill "$pid" 2>/dev/null || true
        rm -f "$INSTALL_DIR/qdpanel.pid"
        log "服务已停止"
    fi
}

show_status() {
    if [ -d /run/systemd/system ]; then
        systemctl --no-pager status qdpanel || true
    elif [ -f "$INSTALL_DIR/qdpanel.pid" ] && kill -0 "$(cat "$INSTALL_DIR/qdpanel.pid")" 2>/dev/null; then
        log "运行中 (pid $(cat "$INSTALL_DIR/qdpanel.pid"))"
    else
        warn "服务未运行"
    fi
    log "访问地址: http://$(detect_ip):$PORT/"
}

detect_ip() {
    ip_addr=$(hostname -I 2>/dev/null | awk '{print $1}')
    if [ -z "${ip_addr:-}" ] && need_cmd ip; then
        ip_addr=$(ip -o -4 addr show 2>/dev/null | awk '$2 != "lo" { sub(/\/.*/, "", $4); print $4; exit }')
    fi
    [ -z "${ip_addr:-}" ] && ip_addr="<服务器IP>"
    echo "$ip_addr"
}

print_summary() {
    ip_addr=$(detect_ip)
    entry=""
    if [ -f "$DATA_DIR/state.json" ]; then
        entry=$(sed -n 's/.*"security_entry": *"\([^"]*\)".*/\1/p' "$DATA_DIR/state.json" | head -1)
    fi
    echo
    log "===== 安装完成 ====="
    log "面板地址: http://$ip_addr:$PORT/${entry:+$entry/}"
    log "数据目录: $DATA_DIR"
    log "初始管理员: admin，密码见 $INSTALL_DIR/qdpanel.log 首行启动日志"
    log "常用命令: sh qdcop.sh [status|restart|update|reset-password]"
}

case "${1:-install}" in
    install)
        require_root
        update_packages
        install_base_tools
        install_binaries
        write_service
        start_service
        print_summary
        ;;
    update)
        require_root
        stop_service
        install_binaries
        start_service
        print_summary
        ;;
    start)
        require_root
        start_service
        ;;
    stop)
        require_root
        stop_service
        ;;
    restart)
        require_root
        stop_service
        start_service
        ;;
    status)
        show_status
        ;;
    reset-password)
        require_root
        shift || true
        newpass="${1:-}"
        [ -z "$newpass" ] && die "用法: sh qdcop.sh reset-password <新密码>"
        "$BIN" -data "$DATA_DIR" -reset-password "$newpass"
        log "密码已重置为: $newpass"
        ;;
    uninstall)
        require_root
        stop_service
        if [ -d /run/systemd/system ]; then
            systemctl disable qdpanel >/dev/null 2>&1 || true
            rm -f "$SERVICE_PATH"
            systemctl daemon-reload || true
        fi
        rm -rf "$INSTALL_DIR"
        log "已卸载 QdPanel（数据目录已删除）"
        ;;
    *)
        echo "用法: sh qdcop.sh [install|update|start|stop|restart|status|reset-password <pwd>|uninstall]"
        exit 1
        ;;
esac
