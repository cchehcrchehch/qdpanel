#!/bin/sh
# QdPanel 安装与管理脚本
#
#   Gitee（国内推荐）：curl -fsSL https://gitee.com/Sddccce/qdpanel/raw/main/scripts/qdcop.sh | sh
#   CDN 备用：       curl -fsSL https://cdn.jsdelivr.net/gh/cchehcrchehch/qdpanel@v1.2.0/scripts/qdcop.sh | sh
#   GitHub：         curl -fsSL https://raw.githubusercontent.com/cchehcrchehch/qdpanel/main/scripts/qdcop.sh | sh
#
# 用法：sh qdcop.sh [命令]
#   不带参数：显示管理菜单（安装、更新、组件、数据中心、服务控制等）
#   脚本为选择型：安装时先选择面板本体与要安装的组件，不会静默全装
#   自动化可用：QDP_ASSUME_YES=1 QDP_COMPONENTS="0 4" sh qdcop.sh install
#
# 命令：
#   install           交互式安装向导（默认）
#   info              查看面板信息
#   tools             安装常用 Linux 工具
#   node              将本机加入数据中心群组
#   update            更新面板程序与脚本
#   self-update       仅更新脚本自身
#   copy              输出复制到其他服务器的命令
#   start | stop | restart | status
#   components        选择安装可选组件
#   reset-password <新密码>
#   uninstall
#
# 环境变量：
#   QDP_PORT=8090          面板端口
#   QDP_INSTALL_DIR=/opt/qdpanel
#   QDP_ASSUME_YES=1       非交互，全部使用默认值

set -eu

QDP_VERSION="1.4.9"
REPO_SLUG="cchehcrchehch/qdpanel"
GITEE_SLUG="Sddccce/qdpanel"
RAW_URL="https://raw.githubusercontent.com/$REPO_SLUG/main/scripts/qdcop.sh"
GITEE_RAW_URL="https://gitee.com/$GITEE_SLUG/raw/main/scripts/qdcop.sh"
JSDELIVR_RAW_URL="https://cdn.jsdelivr.net/gh/$REPO_SLUG@v$QDP_VERSION/scripts/qdcop.sh"
GCORE_RAW_URL="https://gcore.jsdelivr.net/gh/$REPO_SLUG@v$QDP_VERSION/scripts/qdcop.sh"
RELEASE_URL="https://github.com/$REPO_SLUG/releases/download/v$QDP_VERSION/qdpanel-full.tar.gz"
GITEE_RELEASE_URL="https://gitee.com/$GITEE_SLUG/releases/download/v$QDP_VERSION/qdpanel-full.tar.gz"
GCORE_RELEASE_URL="https://gcore.jsdelivr.net/gh/$REPO_SLUG@v$QDP_VERSION/dist/qdpanel-full.tar.gz"
JSDELIVR_RELEASE_URL="https://cdn.jsdelivr.net/gh/$REPO_SLUG@v$QDP_VERSION/dist/qdpanel-full.tar.gz"

INSTALL_DIR="${QDP_INSTALL_DIR:-/opt/qdpanel}"
DATA_DIR="$INSTALL_DIR/data"
BIN="$INSTALL_DIR/qdpanel-server"
WEB_DIR="$INSTALL_DIR/webdist"
LOG_FILE="$INSTALL_DIR/qdpanel.log"
PID_FILE="$INSTALL_DIR/qdpanel.pid"
SERVICE_NAME="qdpanel"
PORT="${QDP_PORT:-8090}"
ASSUME_YES="${QDP_ASSUME_YES:-0}"
SCRIPT_DIR=$(cd "$(dirname "$0")" 2>/dev/null && pwd || echo ".")

# ---------- 输出 ----------
c_info=$(printf '\033[36m')
c_ok=$(printf '\033[32m')
c_warn=$(printf '\033[33m')
c_err=$(printf '\033[31m')
c_off=$(printf '\033[0m')

log()  { printf '%s[QdPanel]%s %s\n' "$c_info" "$c_off" "$*" >&2; }
ok()   { printf '%s[QdPanel]%s %s\n' "$c_ok" "$c_off" "$*" >&2; }
warn() { printf '%s[QdPanel]%s %s\n' "$c_warn" "$c_off" "$*" >&2; }
die()  { printf '%s[QdPanel]%s %s\n' "$c_err" "$c_off" "$*" >&2; exit 1; }
step() { printf '\n%s==> %s%s\n' "$c_info" "$*" "$c_off" >&2; }

tty_ok() { [ -c /dev/tty ] && [ -t 0 ] || [ -c /dev/tty ]; }

ask_yn() {
    prompt="$1"; def="${2:-n}"
    if [ "$ASSUME_YES" = "1" ]; then
        [ "$def" = "y" ] && return 0 || return 1
    fi
    ans=""
    if [ -c /dev/tty ] && { printf '%s [%s]: ' "$prompt" "$def" > /dev/tty; } 2>/dev/null && read -r ans < /dev/tty 2>/dev/null; then
        :
    elif [ -t 0 ]; then
        printf '%s [%s]: ' "$prompt" "$def"
        read -r ans || ans=""
    else
        [ "$def" = "y" ] && return 0 || return 1
    fi
    case "$ans" in
        [Yy]*) return 0 ;;
        [Nn]*) return 1 ;;
    esac
    [ "$def" = "y" ]
}

ask_value() {
    prompt="$1"; def="$2"
    if [ "$ASSUME_YES" = "1" ]; then
        printf '%s' "$def"
        return 0
    fi
    v=""
    if [ -c /dev/tty ] && { printf '%s [%s]: ' "$prompt" "$def" > /dev/tty; } 2>/dev/null && read -r v < /dev/tty 2>/dev/null; then
        [ -z "$v" ] && v="$def"
        printf '%s' "$v"
        return 0
    fi
    if [ -t 0 ]; then
        printf '%s [%s]: ' "$prompt" "$def"
        read -r v || v=""
        [ -z "$v" ] && v="$def"
        printf '%s' "$v"
        return 0
    fi
    printf '\n%s当前终端不支持交互输入（无法读取 /dev/tty）。%s\n' "$c_err" "$c_off" >&2
    printf '  请在可交互终端中运行，或用非交互方式：QDP_ASSUME_YES=1 QDP_COMPONENTS="0" sh qdcop.sh install\n' >&2
    exit 1
}

ask_secret() {
    prompt="$1"
    if [ "$ASSUME_YES" = "1" ]; then
        printf '%s' ""
        return 0
    fi
    v=""
    if [ -c /dev/tty ] && { printf '%s: ' "$prompt" > /dev/tty; } 2>/dev/null; then
        stty -echo < /dev/tty 2>/dev/null || true
        if read -r v < /dev/tty 2>/dev/null; then
            stty echo < /dev/tty 2>/dev/null || true
            printf '\n' > /dev/tty
            printf '%s' "$v"
            return 0
        fi
        stty echo < /dev/tty 2>/dev/null || true
    fi
    if [ -t 0 ]; then
        printf '%s: ' "$prompt"
        stty -echo 2>/dev/null || true
        read -r v || v=""
        stty echo 2>/dev/null || true
        printf '\n'
        printf '%s' "$v"
        return 0
    fi
    printf '\n%s当前终端不支持交互输入，无法读取密码。%s\n' "$c_err" "$c_off" >&2
    exit 1
}

# ---------- 环境 ----------
require_root() {
    if [ "$(id -u)" -ne 0 ]; then
        die "需要 root 权限：请先执行 sudo -i 或 su - 切换到 root"
    fi
}

need_cmd() { command -v "$1" >/dev/null 2>&1; }

detect_pm() {
    if need_cmd apk; then echo apk
    elif need_cmd apt-get; then echo apt
    elif need_cmd dnf; then echo dnf
    elif need_cmd yum; then echo yum
    elif need_cmd pacman; then echo pacman
    else echo none
    fi
}

pkg_install() {
    pm=$(detect_pm)
    [ "$#" -eq 0 ] && return 0
    case "$pm" in
        apk)     apk add --no-cache "$@" ;;
        apt)     DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends "$@" ;;
        dnf)     dnf install -y "$@" ;;
        yum)     yum install -y "$@" ;;
        pacman)  pacman -Sy --noconfirm "$@" ;;
        *)       warn "未识别包管理器，请手动安装：$*"; return 1 ;;
    esac
}

update_index() {
    step "1/7 更新软件包索引"
    case "$(detect_pm)" in
        apk)    apk update >/dev/null 2>&1 || warn "apk update 失败，继续" ;;
        apt)    apt-get update >/dev/null 2>&1 || warn "apt-get update 失败，继续" ;;
        dnf)    dnf makecache >/dev/null 2>&1 || warn "dnf makecache 失败，继续" ;;
        yum)    yum makecache >/dev/null 2>&1 || warn "yum 缓存失败，继续" ;;
        pacman) pacman -Sy >/dev/null 2>&1 || warn "pacman -Sy 失败，继续" ;;
        *)      warn "未识别包管理器，跳过" ;;
    esac
    ok "软件包索引已更新"
}

install_base_tools() {
    step "2/7 安装基础工具"
    pkgs=""
    need_cmd curl || pkgs="$pkgs curl"
    need_cmd tar || pkgs="$pkgs tar"
    need_cmd ss || need_cmd netstat || true
    if [ -n "$pkgs" ]; then
        pkg_install $pkgs >/dev/null 2>&1 || warn "基础工具安装失败，请手动安装：$pkgs"
    fi
    ok "基础工具就绪（curl/tar）"
}

# ---------- 安装面板 ----------
find_payload() {
    if [ -n "$QDP_PAYLOAD" ]; then
        if [ -f "$QDP_PAYLOAD" ] && [ -r "$QDP_PAYLOAD" ] && [ -s "$QDP_PAYLOAD" ]; then
            printf '%s' "$QDP_PAYLOAD"
            return 0
        fi
        warn "QDP_PAYLOAD 指定的文件不可用：$QDP_PAYLOAD"
    fi
    for f in "$SCRIPT_DIR/qdpanel-full.tar.gz" "$SCRIPT_DIR/qdpanel-server" "$SCRIPT_DIR/../qdpanel-full.tar.gz"; do
        [ -f "$f" ] && [ -r "$f" ] && [ -s "$f" ] && printf '%s' "$f" && return 0
    done
    return 1
}

verify_payload() {
    f="$1"
    [ -f "$f" ] || return 1
    [ -r "$f" ] || return 1
    [ -s "$f" ] || return 1
    size=$(wc -c < "$f" 2>/dev/null | tr -d ' ')
    [ -n "$size" ] || return 1
    [ "$size" -ge 1048576 ] || return 1
    tar -tzf "$f" >/dev/null 2>&1 || return 1
    return 0
}

verify_remote_sums() {
    u="$1"; f="$2"
    base="${u%/*}"
    sums="/tmp/qd-sha256sums.$$"
    rm -f "$sums"
    if need_cmd curl; then
        curl -fsSL --http1.1 --max-time 20 -o "$sums" "$base/SHA256SUMS" 2>/dev/null || return 0
    elif need_cmd wget; then
        wget --no-check-certificate -q -T 20 -O "$sums" "$base/SHA256SUMS" 2>/dev/null || return 0
    else
        return 0
    fi
    want=$(awk '/qdpanel-full\.tar\.gz/ {print $1; exit}' "$sums" 2>/dev/null)
    rm -f "$sums"
    [ -z "$want" ] && return 0
    got=$(sha256sum "$f" 2>/dev/null | awk '{print $1}')
    [ "$want" = "$got" ]
}

download_payload() {
    target="/tmp/qdpanel-full.tar.gz"
    urls="${QDP_MIRROR:-$GITEE_RELEASE_URL $JSDELIVR_RELEASE_URL $GCORE_RELEASE_URL $RELEASE_URL}"
    for u in $urls; do
        rm -f "$target"
        log "尝试下载：$u"
        if need_cmd curl; then
            curl -fL --http1.1 --retry 3 --retry-delay 2 --connect-timeout 20 --max-time 600 \
                -o "$target" "$u" >/dev/null 2>&1 || true
        elif need_cmd wget; then
            wget --no-check-certificate -q --tries=3 --timeout=60 -O "$target" "$u" >/dev/null 2>&1 || true
        else
            return 1
        fi
        if verify_payload "$target"; then
            if verify_remote_sums "$u" "$target"; then
                ok "安装包下载完成（$(du -h "$target" 2>/dev/null | awk '{print $1}')，校验通过）"
                printf '%s' "$target"
                return 0
            fi
            warn "SHA256 校验不匹配，丢弃该源"
            rm -f "$target"
            continue
        fi
        warn "该源不可用（TLS 中断 / 403 / 文件不完整），尝试下一个"
    done
    return 1
}

install_panel() {
    step "4/7 部署 QdPanel 面板"
    mkdir -p "$INSTALL_DIR" "$DATA_DIR"

    # 安装前备份，失败时回滚
    backdir=""
    if [ -f "$BIN" ] || [ -d "$WEB_DIR" ]; then
        backdir="$INSTALL_DIR/.backup-$(date +%Y%m%d%H%M%S 2>/dev/null || echo $$)"
        mkdir -p "$backdir" 2>/dev/null || backdir=""
        if [ -n "$backdir" ]; then
            [ -f "$BIN" ] && cp "$BIN" "$backdir/qdpanel-server" 2>/dev/null || true
            [ -d "$WEB_DIR" ] && cp -R "$WEB_DIR" "$backdir/webdist" 2>/dev/null || true
            log "已备份现有版本到 $backdir"
        fi
    fi

    rollback_install() {
        [ -n "$backdir" ] && [ -d "$backdir" ] || return 0
        warn "安装失败，回滚到上一版本"
        [ -f "$backdir/qdpanel-server" ] && cp "$backdir/qdpanel-server" "$BIN" 2>/dev/null || true
        [ -d "$backdir/webdist" ] && { rm -rf "$WEB_DIR"; cp -R "$backdir/webdist" "$WEB_DIR" 2>/dev/null || true; }
    }

    payload=""
    payload=$(find_payload 2>/dev/null) || payload=""
    if [ -n "$payload" ] && ! verify_payload "$payload"; then
        warn "本地安装包不完整（$(du -h "$payload" 2>/dev/null | awk '{print $1}')），已删除并重新下载"
        rm -f "$payload"
        payload=""
    fi
    if [ -z "$payload" ]; then
        payload=$(download_payload 2>/dev/null) || payload=""
    fi
    if [ -z "$payload" ]; then
        printf '\n  未获取到有效的安装包，请任选一种方式：\n\n'
        printf '  1) 手动下载后上传到服务器：\n'
        printf '     %s\n' "$JSDELIVR_RELEASE_URL"
        printf '     %s\n' "$RELEASE_URL"
        printf '  2) 从仓库 dist/ 目录下载：\n'
        printf '     https://github.com/%s/tree/main/dist\n' "$REPO_SLUG"
        printf '  3) 指定可用镜像后重试：\n'
        printf '     QDP_MIRROR=<安装包URL> sh qdcop.sh install\n\n'
        die "安装包下载失败（网络受限或被限流）"
    fi

    case "$payload" in
        *.tar.gz)
            if ! verify_payload "$payload"; then
                sz=$(wc -c < "$payload" 2>/dev/null | tr -d ' ')
                die "安装包校验失败：$payload（${sz:-0} 字节），请执行 rm -f '$payload' 后重试，或用 QDP_MIRROR 指定下载地址"
            fi
            log "解压安装包"
            tmpd=$(mktemp -d 2>/dev/null || echo "/tmp/qdp.$$")
            mkdir -p "$tmpd"
            if ! tar -xzf "$payload" -C "$tmpd"; then
                rm -rf "$tmpd"
                rollback_install
                die "解压失败，已回滚"
            fi
            if [ ! -f "$tmpd/qdpanel-server" ]; then
                rm -rf "$tmpd"
                rollback_install
                die "安装包缺少 qdpanel-server，已回滚"
            fi
            install -m 755 "$tmpd/qdpanel-server" "$BIN" 2>/dev/null || { cp "$tmpd/qdpanel-server" "$BIN"; chmod 755 "$BIN"; }
            if [ -d "$tmpd/webdist" ]; then
                rm -rf "$WEB_DIR"
                cp -R "$tmpd/webdist" "$WEB_DIR" || { rm -rf "$tmpd"; rollback_install; die "写入 webdist 失败，已回滚"; }
            fi
            [ -f "$tmpd/qdcop.sh" ] && install -m 755 "$tmpd/qdcop.sh" "$INSTALL_DIR/qdcop.sh" 2>/dev/null || true
            rm -rf "$tmpd"
            ;;
        *)
            install -m 755 "$payload" "$BIN" 2>/dev/null || { cp "$payload" "$BIN"; chmod 755 "$BIN"; }
            if [ -d "$SCRIPT_DIR/webdist" ]; then
                rm -rf "$WEB_DIR"
                cp -R "$SCRIPT_DIR/webdist" "$WEB_DIR"
            fi
            ;;
    esac

    [ -f "$BIN" ] || die "后端可执行文件缺失"
    chmod 755 "$BIN"
    ok "面板程序已安装到 $INSTALL_DIR"

    if [ ! -d "$WEB_DIR" ]; then
        warn "未找到 webdist，面板将只提供 API"
    fi

    # 脚本自身安装到固定位置，便于后续 update
    if [ ! -f "$INSTALL_DIR/qdcop.sh" ]; then
        cp "$0" "$INSTALL_DIR/qdcop.sh" 2>/dev/null || true
        chmod 755 "$INSTALL_DIR/qdcop.sh" 2>/dev/null || true
    fi
    if [ -d /usr/local/bin ] && [ ! -e /usr/local/bin/qd ]; then
        ln -s "$INSTALL_DIR/qdcop.sh" /usr/local/bin/qd 2>/dev/null || true
    fi
}

# ---------- 服务托管 ----------
write_systemd() {
    cat > "/etc/systemd/system/$SERVICE_NAME.service" <<EOF
[Unit]
Description=QdPanel Server Panel
After=network-online.target
Wants=network-online.target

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
    systemctl enable "$SERVICE_NAME" >/dev/null 2>&1 || true
}

write_openrc() {
    cat > "/etc/init.d/$SERVICE_NAME" <<EOF
#!/sbin/openrc-run
name="qdpanel"
description="QdPanel Server Panel"
command="$BIN"
command_args="-addr 0.0.0.0:$PORT -data $DATA_DIR -web $WEB_DIR"
command_background="yes"
pidfile="/run/$SERVICE_NAME.pid"
output_log="$LOG_FILE"

depend() {
    need net
}
EOF
    chmod 755 "/etc/init.d/$SERVICE_NAME"
    rc-update add "$SERVICE_NAME" default >/dev/null 2>&1 || true
}

setup_service() {
    step "4/7 配置服务托管（首次启动自动创建后端管理器）"
    if [ -d /run/systemd/system ]; then
        write_systemd
        ok "已写入 systemd 服务 $SERVICE_NAME.service（已设置开机自启）"
    elif [ -x /sbin/openrc-run ]; then
        write_openrc
        ok "已写入 OpenRC 服务 /etc/init.d/$SERVICE_NAME"
    else
        warn "未检测到 systemd / OpenRC，使用 nohup 后台运行（不支持开机自启）"
    fi
}

# 设置或取消面板开机自启
set_autostart() {
    action="${1:-on}"
    require_root
    if [ -d /run/systemd/system ]; then
        if [ "$action" = "off" ]; then
            systemctl disable "$SERVICE_NAME" >/dev/null 2>&1 && ok "已取消开机自启（systemd）" || warn "取消失败"
        else
            systemctl enable "$SERVICE_NAME" >/dev/null 2>&1 && ok "已设置开机自启（systemd）" || warn "设置失败，请确认已安装面板服务"
        fi
    elif command -v rc-update >/dev/null 2>&1; then
        if [ "$action" = "off" ]; then
            rc-update del "$SERVICE_NAME" default >/dev/null 2>&1 && ok "已取消开机自启（OpenRC）" || warn "取消失败"
        else
            rc-update add "$SERVICE_NAME" default >/dev/null 2>&1 && ok "已设置开机自启（OpenRC）" || warn "设置失败，请确认已安装面板服务"
        fi
    else
        warn "当前系统没有 systemd / OpenRC，面板以 nohup 运行，无法设置开机自启"
        return 1
    fi
    if [ -f "/etc/systemd/system/${SERVICE_NAME}-user.service" ]; then
        if [ "$action" = "off" ]; then
            systemctl disable "${SERVICE_NAME}-user" >/dev/null 2>&1 || true
        else
            systemctl enable "${SERVICE_NAME}-user" >/dev/null 2>&1 || true
        fi
    fi
}

menu_autostart() {
    while :; do
        step "设置开机自启"
        if [ -d /run/systemd/system ]; then
            state=$(systemctl is-enabled "$SERVICE_NAME" 2>/dev/null || echo "unknown")
            printf '  当前状态  %s（systemd）\n' "$state"
        elif command -v rc-update >/dev/null 2>&1; then
            printf '  当前状态  %s（OpenRC）\n' "$(rc-update show default 2>/dev/null | grep -q "$SERVICE_NAME" && echo enabled || echo disabled)"
        else
            warn "当前系统没有 systemd / OpenRC，无法设置开机自启"
            return 0
        fi
        printf '  1. 开启开机自启   2. 关闭开机自启   0. 返回\n'
        c=$(ask_value "请选择" "")
        case "$c" in
            1) set_autostart on ;;
            2) set_autostart off ;;
            0|"") return ;;
            *) warn "无效选项：$c" ;;
        esac
    done
}

service_start() {
    if [ -d /run/systemd/system ]; then
        systemctl restart "$SERVICE_NAME"
        return
    fi
    if [ -x /sbin/openrc-run ] && [ -f "/etc/init.d/$SERVICE_NAME" ]; then
        rc-service "$SERVICE_NAME" restart
        return
    fi
    if [ -f "$PID_FILE" ]; then
        old=$(cat "$PID_FILE" 2>/dev/null || echo "")
        if [ -n "$old" ] && kill -0 "$old" 2>/dev/null; then
            kill "$old" 2>/dev/null || true
            sleep 1
        fi
    fi
    nohup "$BIN" -addr "0.0.0.0:$PORT" -data "$DATA_DIR" -web "$WEB_DIR" > "$LOG_FILE" 2>&1 &
    echo $! > "$PID_FILE"
}

service_stop() {
    if [ -d /run/systemd/system ]; then
        systemctl stop "$SERVICE_NAME" >/dev/null 2>&1 || true
        return
    fi
    if [ -x /sbin/openrc-run ] && [ -f "/etc/init.d/$SERVICE_NAME" ]; then
        rc-service "$SERVICE_NAME" stop >/dev/null 2>&1 || true
        return
    fi
    if [ -f "$PID_FILE" ]; then
        kill "$(cat "$PID_FILE")" 2>/dev/null || true
        rm -f "$PID_FILE"
    fi
}

service_running() {
    if [ -d /run/systemd/system ]; then
        systemctl is-active --quiet "$SERVICE_NAME" 2>/dev/null && return 0
    fi
    if [ -f "$PID_FILE" ] && kill -0 "$(cat "$PID_FILE" 2>/dev/null || echo 0)" 2>/dev/null; then
        return 0
    fi
    pgrep -f "$BIN" >/dev/null 2>&1
}

wait_health() {
    i=0
    while [ "$i" -lt 20 ]; do
        if need_cmd curl && curl -fsS "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; then
            return 0
        fi
        if ! service_running; then
            return 1
        fi
        sleep 1
        i=$((i + 1))
    done
    return 0
}

start_panel() {
    service_start
    if wait_health; then
        ok "面板已启动，健康检查通过"
    else
        warn "面板启动异常，请查看日志：$LOG_FILE"
        tail -n 20 "$LOG_FILE" 2>/dev/null || true
    fi
}

# ---------- 信息 ----------
detect_ip() {
    ip_addr=""
    if need_cmd ip; then
        ip_addr=$(ip route get 1.1.1.1 2>/dev/null | sed -n 's/.* src \([0-9][0-9.]*\).*/\1/p' | head -n1)
    fi
    if [ -z "$ip_addr" ] && need_cmd hostname; then
        ip_addr=$(hostname -I 2>/dev/null | tr ' ' '\n' | awk 'NF && $1 !~ /^127\./ && $1 !~ /^172\.(1[7-9]|2[0-9]|3[01])\./ { print; exit }')
    fi
    if [ -z "$ip_addr" ] && need_cmd ip; then
        ip_addr=$(ip -o -4 addr show 2>/dev/null | awk '$2 != "lo" && $2 !~ /^(docker|br-|veth|virbr)/ { sub(/\/.*/, "", $4); if ($4 !~ /^127\./) { print $4; exit } }')
    fi
    if [ -z "$ip_addr" ] && need_cmd ifconfig; then
        ip_addr=$(ifconfig 2>/dev/null | awk '/inet / { ip=$2; sub(/^addr:/, "", ip); sub(/\/.*/, "", ip); if (ip != "127.0.0.1") { print ip; exit } }')
    fi
    [ -z "$ip_addr" ] && ip_addr="<服务器IP>"
    printf '%s' "$ip_addr"
}

# 国内网络判定：国内服务器优先推荐内网/转发地址
cn_network() {
    isp=$(curl -s --max-time 3 http://ipinfo.io/org 2>/dev/null)
    [ -z "$isp" ] && return 1
    printf '%s' "$isp" | grep -Eiq 'CHINANET|unicom|telecom|mobile|China|Alibaba|Tencent|Huawei'
}

security_entry() {
    if [ -f "$DATA_DIR/state.json" ]; then
        sed -n 's/.*"security_entry": *"\([^"]*\)".*/\1/p' "$DATA_DIR/state.json" | head -1
    fi
}

initial_password_hint() {
    if [ -f "$LOG_FILE" ]; then
        grep -m1 '初始密码' "$LOG_FILE" 2>/dev/null || true
    fi
}

dir_size() {
    du -sh "$1" 2>/dev/null | awk '{print $1}'
}

proc_mem() {
    pid=""
    if [ -f "$PID_FILE" ]; then
        pid=$(cat "$PID_FILE" 2>/dev/null || echo "")
    fi
    [ -z "$pid" ] && pid=$(pgrep -f "$BIN" 2>/dev/null | head -1)
    [ -z "$pid" ] && return 0
    ps -o rss= -p "$pid" 2>/dev/null | awk '{ printf "%.0f MB", $1/1024 }'
}

show_panel_info() {
    step "面板信息"
    local_ip=$(detect_ip)
    public_ip=$(public_ip_quick)
    entry=$(security_entry)
    suffix=""
    [ -n "$entry" ] && suffix="/$entry"
    if [ -n "$public_ip" ] && [ "$public_ip" != "-" ] && [ "$public_ip" != "$local_ip" ]; then
        if cn_network; then
            printf '  推荐地址  http://%s:%s%s/（内网，公网需开放端口或反代）\n' "$local_ip" "$PORT" "$suffix"
            printf '  公网地址  http://%s:%s%s/\n' "$public_ip" "$PORT" "$suffix"
        else
            printf '  推荐地址  http://%s:%s%s/（公网）\n' "$public_ip" "$PORT" "$suffix"
            printf '  内网地址  http://%s:%s%s/\n' "$local_ip" "$PORT" "$suffix"
        fi
    else
        printf '  访问地址  http://%s:%s%s/\n' "$local_ip" "$PORT" "$suffix"
    fi
    printf '  端口      %s\n' "$PORT"
    printf '  数据目录  %s\n' "$DATA_DIR"
    printf '  程序版本  %s\n' "$QDP_VERSION"
    printf '  磁盘占用  %s\n' "$(dir_size "$INSTALL_DIR")"
    mem=$(proc_mem)
    [ -n "${mem:-}" ] && printf '  运行内存  %s\n' "$mem"
    if service_running; then
        printf '  运行状态  %s运行中%s\n' "$c_ok" "$c_off"
    else
        printf '  运行状态  %s未运行%s\n' "$c_warn" "$c_off"
    fi
    hint=$(initial_password_hint)
    [ -n "$hint" ] && printf '  初始账户  admin（%s）\n' "$hint"
    printf '  管理脚本  %s\n' "$INSTALL_DIR/qdcop.sh"
}

# ---------- 组件选择 ----------
kvm_compatible() {
    [ -r /dev/kvm ] || return 1
    grep -qE 'vmx|svm|(^Features.*(kvm|hyp))' /proc/cpuinfo 2>/dev/null || return 1
    return 0
}

lxc_compatible() {
    [ -f /.dockerenv ] && return 1
    [ -f /run/.containerenv ] && return 1
    if grep -qaE 'docker|lxc|kubepods|containerd' /proc/1/cgroup 2>/dev/null; then
        return 1
    fi
    return 0
}

docker_write_mirrors() {
    [ -f /etc/docker/daemon.json ] && return 0
    mkdir -p /etc/docker 2>/dev/null || return 0
    cat > /etc/docker/daemon.json <<'EOF'
{
  "registry-mirrors": [
    "https://docker.1ms.run",
    "https://docker.xuanyuan.me",
    "https://docker.m.daocloud.io",
    "https://hub.rat.dev"
  ]
}
EOF
    ok "已写入 Docker 镜像加速配置（/etc/docker/daemon.json）"
}

install_docker() {
    step "安装 Docker"
    if need_cmd docker; then
        ok "Docker 已安装：$(docker --version 2>/dev/null)"
        docker_write_mirrors
        return 0
    fi

    pm=$(detect_pm)
    mirror="${QDP_DOCKER_MIRROR:-https://mirrors.aliyun.com/docker-ce}"
    installed=1
    case "$pm" in
        apt)
            . /etc/os-release 2>/dev/null || true
            distro="${ID:-ubuntu}"
            [ "$distro" = "linuxmint" ] && distro="ubuntu"
            codename="${VERSION_CODENAME:-$(lsb_release -cs 2>/dev/null || echo bookworm)}"
            arch="$(dpkg --print-architecture 2>/dev/null || echo amd64)"
            install -m 0755 -d /etc/apt/keyrings 2>/dev/null || true
            if curl -fsSL --max-time 30 "$mirror/linux/$distro/gpg" -o /etc/apt/keyrings/docker.asc 2>/dev/null; then
                chmod a+r /etc/apt/keyrings/docker.asc 2>/dev/null || true
                printf 'deb [arch=%s signed-by=/etc/apt/keyrings/docker.asc] %s/linux/%s %s stable\n' \
                    "$arch" "$mirror" "$distro" "$codename" > /etc/apt/sources.list.d/docker.list
                update_index >/dev/null 2>&1 || true
                DEBIAN_FRONTEND=noninteractive apt-get install -y docker-ce docker-ce-cli containerd.io docker-compose-plugin >/dev/null 2>&1 && installed=0
                [ "$installed" != "0" ] && { rm -f /etc/apt/sources.list.d/docker.list; pkg_install docker.io >/dev/null 2>&1 && installed=0; }
            else
                pkg_install docker.io >/dev/null 2>&1 && installed=0
            fi
            ;;
        yum|dnf)
            if curl -fsSL --max-time 30 "$mirror/linux/centos/docker-ce.repo" -o /etc/yum.repos.d/docker-ce.repo 2>/dev/null; then
                sed -i 's|download.docker.com|mirrors.aliyun.com/docker-ce|g' /etc/yum.repos.d/docker-ce.repo 2>/dev/null || true
                $pm install -y docker-ce docker-ce-cli containerd.io >/dev/null 2>&1 && installed=0
            fi
            [ "$installed" != "0" ] && { $pm install -y docker >/dev/null 2>&1 && installed=0; }
            ;;
        apk)
            if grep -q 'dl-cdn.alpinelinux.org' /etc/apk/repositories 2>/dev/null; then
                sed -i 's|dl-cdn.alpinelinux.org|mirrors.aliyun.com|g' /etc/apk/repositories 2>/dev/null || true
            fi
            update_index >/dev/null 2>&1 || true
            apk add --no-cache docker docker-cli-compose >/dev/null 2>&1 && installed=0
            ;;
        pacman)
            pacman -Sy --noconfirm docker >/dev/null 2>&1 && installed=0
            ;;
    esac

    # 国内镜像源均不可用时，回退官方脚本
    if [ "$installed" != "0" ]; then
        warn "包管理器安装失败，尝试官方脚本（国内可能较慢）"
        curl -fsSL --max-time 120 https://get.docker.com | sh >/dev/null 2>&1 && installed=0
    fi

    if [ "$installed" = "0" ]; then
        docker_write_mirrors
        (systemctl enable --now docker >/dev/null 2>&1 || rc-update add docker default >/dev/null 2>&1 || service docker start >/dev/null 2>&1 || true)
        ok "Docker 已安装并配置国内镜像加速"
        return 0
    fi
    warn "Docker 安装失败：请检查网络，或手动执行 curl -fsSL https://get.docker.com | sh"
    return 1
}

install_kvm() {
    case "$(uname -m)" in
        x86_64|amd64) qemupkg="qemu-system-x86_64" ;;
        aarch64|arm64) qemupkg="qemu-system-aarch64" ;;
        *) qemupkg="qemu-img" ;;
    esac
    case "$(detect_pm)" in
        apk) pkg_install libvirt-daemon qemu-img libvirt-client "$qemupkg" ;; 
        apt) pkg_install qemu-kvm libvirt-daemon-system libvirt-clients virtinst ;; 
        dnf|yum) pkg_install qemu-kvm libvirt virt-install ;; 
        pacman) pkg_install libvirt qemu-full virt-install ;; 
        *) return 1 ;; 
    esac && {
        (systemctl enable --now libvirtd >/dev/null 2>&1 || rc-update add libvirtd default >/dev/null 2>&1 || true)
        ok "KVM / libvirt 已安装"
    }
}

install_lxc() {
    case "$(detect_pm)" in
        apk) pkg_install lxc lxc-templates ;; 
        apt) pkg_install lxc ;; 
        dnf|yum) pkg_install lxc lxc-templates ;; 
        *) return 1 ;; 
    esac && ok "LXC 已安装"
}

install_nginx() {
    case "$(detect_pm)" in
        apk) pkg_install nginx ;; 
        apt) pkg_install nginx ;; 
        dnf|yum) pkg_install nginx ;; 
        pacman) pkg_install nginx ;; 
        *) return 1 ;; 
    esac && ok "Nginx 已安装"
}

install_mesh_note() {
    case "$1" in
        5) log "MeshLink 属于面板内置组件，请登录面板 → 应用市场安装" ;; 
        6) log "EasyTier 属于面板内置组件，请登录面板 → 应用市场安装" ;; 
        7) log "FRP 属于面板内置组件，请登录面板 → 应用市场安装" ;; 
    esac
}

# 选择项：0 面板本体，1-8 组件，9 全部跳过
CHOSEN=""

choose_components() {
    step "3/7 选择安装内容（直接回车默认仅安装面板本体）"
    printf '   0) QdPanel 面板本体\n'
    printf '   1) Docker 容器运行时\n'
    if kvm_compatible; then
        printf '   2) KVM / libvirt 虚拟机\n'
    fi
    if lxc_compatible; then
        printf '   3) LXC 容器\n'
    fi
    printf '   4) Nginx Web 服务\n'
    printf '   5) 异地组网 MeshLink（面板内安装）\n'
    printf '   6) 异地组网 EasyTier（面板内安装）\n'
    printf '   7) FRP 中转（面板内安装）\n'
    printf '   8) 常用 Linux 工具\n'
    printf '   9) 全部跳过\n'
    sel=$(ask_value "请输入编号（空格或逗号分隔）" "${QDP_COMPONENTS:-0}")
    sel=$(printf '%s' "$sel" | tr ',' ' ')
    [ -z "$sel" ] && sel="0"
    CHOSEN="$sel"
    log "已选择：$CHOSEN"
}

has_choice() {
    for c in $CHOSEN; do
        [ "$c" = "$1" ] && return 0
    done
    return 1
}

apply_components() {
    step "5/7 安装所选组件"
    if has_choice 9; then
        log "已选择全部跳过"
        return 0
    fi
    done_any=0
    for n in $CHOSEN; do
        case "$n" in
            0) ;;
            1) install_docker || warn "Docker 安装失败，请检查源"; done_any=1 ;;
            2) if kvm_compatible; then install_kvm || warn "KVM 安装失败"; else warn "当前平台不支持 KVM（无 /dev/kvm 或未开启虚拟化），已自动忽略"; fi; done_any=1 ;;
            3) if lxc_compatible; then install_lxc || warn "LXC 安装失败"; else warn "面板运行在容器环境，无法安装 LXC，已自动忽略"; fi; done_any=1 ;;
            4) install_nginx || warn "Nginx 安装失败"; done_any=1 ;;
            5|6|7) install_mesh_note "$n"; done_any=1 ;;
            8) install_common_tools; done_any=1 ;;
            *) warn "未知选项：$n" ;;
        esac
    done
    [ "$done_any" = "0" ] && log "未选择额外组件，可随时执行 qd components 补装"
    return 0
}

# ---------- 常用工具 ----------
install_common_tools() {
    step "安装常用 Linux 工具"
    pm=$(detect_pm)
    mapping=""
    case "$pm" in
        apk)  mapping="htop:htop vim:vim git:git jq:jq curl:curl socat:socat netstat:net-tools lsof:lsof firewall:nftables" ;;
        apt)  mapping="htop:htop vim:vim git:git jq:jq curl:curl socat:socat netstat:net-tools lsof:lsof firewall:nftables" ;;
        dnf|yum) mapping="htop:htop vim-enhanced:vim git:git jq:jq curl:curl socat:socat net-tools:netstat lsof:lsof nftables:firewall" ;;
        *)    mapping="" ;;
    esac
    if [ -z "$mapping" ]; then
        warn "未识别包管理器，跳过常用工具安装"
        return 0
    fi
    log "可安装：htop 监控、vim 编辑器、git、jq、curl、socat、net-tools、lsof、nftables"
    if ! ask_yn "是否安装这些常用工具" y; then
        log "已跳过常用工具安装"
        return 0
    fi
    to_install=""
    for item in $mapping; do
        name=${item%%:*}
        pkg=${item#*:}
        if ! need_cmd "$name" && [ "$name" != "firewall" ]; then
            to_install="$to_install $pkg"
        fi
    done
    if [ -z "$to_install" ]; then
        ok "常用工具已全部就绪"
        return 0
    fi
    log "安装：$to_install"
    pkg_install $to_install >/dev/null 2>&1 || warn "部分工具安装失败，可稍后手动安装"
    ok "常用工具处理完成"
}

# ---------- 数据中心 / 群组 ----------
add_to_datacenter() {
    step "6/7 将服务器加入数据中心群组"
    ip_addr=$(detect_ip)
    is_public=$(ask_yn "是否为公网服务器（有公网 IP 可供外网访问）" n && echo y || echo n)
    if [ "$is_public" != "y" ]; then
        log "非公网服务器：若不需异地/外网访问，此步可直接忽略"
    fi
    need_mesh=$(ask_yn "是否需要异地组网（跨机房/内网互通）" n && echo y || echo n)
    if [ "$need_mesh" = "y" ]; then
        log "组网方案可在面板「网络 → 异地组网」中选择：Qd 内置中继 / MeshLink / EasyTier / FRP"
    else
        log "跳过异地组网"
    fi
    is_lan=$(ask_yn "是否为本地内网服务器" n && echo y || echo n)
    group="默认分组"
    if [ "$is_lan" = "y" ]; then
        group="本地机房"
        log "已标记为本地内网，分组使用「$group」"
    elif [ "$is_public" = "y" ]; then
        group="公网节点"
    fi

    name=$(ask_value "节点名称" "$(hostname 2>/dev/null || echo qd-node)")
    addr=$(ask_value "节点地址（IP:端口）" "$ip_addr:$PORT")
    panel=$(ask_value "管理端面板地址（留空则稍后在面板中添加）" "")
    token=$(ask_secret "管理端 API Token（可留空）")

    if [ -n "$panel" ] && [ -n "$token" ]; then
        payload=$(printf '{"name":"%s","addr":"%s","group":"%s","note":"由 qdcop.sh 自动注册"}' "$name" "$addr" "$group")
        if need_cmd curl && curl -fsS -X POST "$panel/api/nodes" \
            -H "Authorization: Bearer $token" -H "Content-Type: application/json" \
            -d "$payload" >/dev/null 2>&1; then
            ok "已注册到管理端：$panel"
            return 0
        fi
        warn "注册失败，请检查管理端地址与 Token"
    fi

    printf '\n  请在面板「数据中心 → 添加服务器」中录入：\n'
    printf '    名称  %s\n' "$name"
    printf '    地址  %s\n' "$addr"
    printf '    分组  %s\n' "$group"
    printf '    模式  本地/多地数据中心统一管理\n'
}

# ---------- 菜单辅助 ----------
os_release_name() {
    if [ -f /etc/os-release ]; then
        . /etc/os-release 2>/dev/null || true
        printf '%s' "${PRETTY_NAME:-Linux}"
    else
        uname -o 2>/dev/null || echo Linux
    fi
}

cpu_model() {
    awk -F: '/model name|Model|Hardware/ { gsub(/^ +| +$/, "", $2); print $2; exit }' /proc/cpuinfo 2>/dev/null || echo '-'
}

mem_summary() {
    if need_cmd free; then
        free -h 2>/dev/null | awk 'NR==2 { print $3" / "$2 }'
    else
        awk '/MemTotal/ { t=$2 } /MemAvailable/ { a=$2 } END { if (t>0) printf "%.1f / %.1f GiB", (t-a)/1048576, t/1048576 }' /proc/meminfo 2>/dev/null || echo '-'
    fi
}

disk_summary() {
    df -h / 2>/dev/null | awk 'NR==2 { print $3" / "$2" ("$5")" }'
}

public_ip_quick() {
    if need_cmd curl; then
        curl -s --max-time 5 https://api.ipify.org 2>/dev/null || echo '-'
    elif need_cmd wget; then
        wget -qO- -T 5 https://api.ipify.org 2>/dev/null || echo '-'
    else
        echo '-'
    fi
}

random_pass() {
    head -c 8 /dev/urandom 2>/dev/null | base64 2>/dev/null | tr -d '/+=' | cut -c1-10
}

pkg_or() {
    if [ "$(detect_pm)" = "apk" ]; then printf '%s' "$1"; else printf '%s' "$2"; fi
}

app_pkg_of() {
    case "$1" in
        1) echo htop ;; 2) echo vim ;; 3) echo git ;; 4) echo curl ;;
        5) echo wget ;; 6) echo jq ;; 7) echo tmux ;; 8) echo socat ;;
        9) echo lsof ;; 10) echo unzip ;; *) echo "" ;;
    esac
}

service_restart_hint() {
    printf '  提示：若面板已在运行，需重启生效：sh %s restart\n' "$INSTALL_DIR/qdcop.sh"
}

payload_path() {
    p=$(find_payload 2>/dev/null) || p=""
    if [ -z "$p" ]; then
        p=$(download_payload 2>/dev/null) || p=""
    fi
    printf '%s' "$p"
}

install_frontend_only() {
    p=$(payload_path)
    [ -z "$p" ] && die "未找到安装包"
    tmpd=$(mktemp -d 2>/dev/null || echo "/tmp/qdfe.$$")
    mkdir -p "$tmpd"
    tar -xzf "$p" -C "$tmpd" || die "解压失败"
    [ -d "$tmpd/webdist" ] || die "安装包内不含 webdist"
    mkdir -p "$INSTALL_DIR"
    rm -rf "$WEB_DIR"
    cp -R "$tmpd/webdist" "$WEB_DIR"
    rm -rf "$tmpd"
    ok "前端已安装到 $WEB_DIR"
    service_restart_hint
}

install_backend_only() {
    p=$(payload_path)
    [ -z "$p" ] && die "未找到安装包"
    tmpd=$(mktemp -d 2>/dev/null || echo "/tmp/qdbe.$$")
    mkdir -p "$tmpd"
    tar -xzf "$p" -C "$tmpd" || die "解压失败"
    [ -f "$tmpd/qdpanel-server" ] || die "安装包内不含后端文件"
    mkdir -p "$INSTALL_DIR" "$DATA_DIR"
    install -m 755 "$tmpd/qdpanel-server" "$BIN" 2>/dev/null || { cp "$tmpd/qdpanel-server" "$BIN"; chmod 755 "$BIN"; }
    rm -rf "$tmpd"
    setup_service
    start_panel
    ok "后端已安装并启动"
}

docker_ready() {
    if ! need_cmd docker; then
        warn "Docker 未安装，请先在应用市场或面板中安装"
        return 1
    fi
    if ! docker ps >/dev/null 2>&1; then
        warn "Docker 守护进程未运行，请先启动 docker 服务"
        return 1
    fi
    return 0
}

docker_list_containers() {
    docker_ready || return 0
    step "容器列表"
    printf '  %-24s %-30s %-14s %s\n' "名称" "镜像" "状态" "端口"
    docker ps -a --format '{{.Names}}|{{.Image}}|{{.Status}}|{{.Ports}}' | while IFS='|' read -r name image status ports; do
        printf '  %-24s %-30s %-14s %s\n' "$name" "$image" "$status" "$ports"
    done
}

docker_run_simple() {
    label="$1"; image="$2"; args="$3"; cname="$4"
    log "拉取镜像 $image"
    if ! docker pull "$image" >/dev/null 2>&1; then
        warn "镜像拉取失败，请检查网络或镜像源"
        return 1
    fi
    if docker ps -a --format '{{.Names}}' | grep -qx "$cname"; then
        warn "容器 $cname 已存在，已跳过创建"
        return 0
    fi
    if docker run -d --name "$cname" --restart unless-stopped $args "$image" >/dev/null 2>&1; then
        ok "$label 已启动（容器 $cname）"
    else
        warn "$label 启动失败"
    fi
}

docker_market() {
    docker_ready || return 0
    step "容器应用市场"
    printf '   1) Nginx     2) Redis      3) MySQL      4) PostgreSQL\n'
    printf '   5) MongoDB   6) Portainer  7) 自定义镜像\n'
    c=$(ask_value "请选择" "")
    case "$c" in
        1) docker_run_simple "Nginx" "nginx:latest" "-p 8080:80" "web-nginx" ;;
        2) docker_run_simple "Redis" "redis:7-alpine" "-p 6379:6379" "redis" ;;
        3) pw=$(random_pass); docker_run_simple "MySQL" "mysql:8" "-e MYSQL_ROOT_PASSWORD=$pw -p 3306:3306" "mysql"; printf '  MySQL root 初始密码：%s\n' "$pw" ;;
        4) pw=$(random_pass); docker_run_simple "PostgreSQL" "postgres:16" "-e POSTGRES_PASSWORD=$pw -p 5432:5432" "postgres"; printf '  PostgreSQL 初始密码：%s\n' "$pw" ;;
        5) docker_run_simple "MongoDB" "mongo:7" "-p 27017:27017" "mongo" ;;
        6) docker_run_simple "Portainer" "portainer/portainer-ce:latest" "-p 9000:9000 -v /var/run/docker.sock:/var/run/docker.sock" "portainer" ;;
        7) img=$(ask_value "镜像名（如 nginx:latest）" ""); [ -n "$img" ] && docker pull "$img" ;;
    esac
}

docker_remove_container() {
    docker_ready || return 0
    docker ps -a --format '  {{.Names}}  ({{.Status}})' | head -30
    name=$(ask_value "要卸载的容器名" "")
    [ -z "$name" ] && return 0
    if ask_yn "确认删除容器 $name" n; then
        docker rm -f "$name" >/dev/null 2>&1 && ok "已删除 $name" || warn "删除失败"
    fi
}

docker_check_update() {
    docker_ready || return 0
    step "检查容器更新"
    docker ps --format '{{.Names}}|{{.Image}}' | while IFS='|' read -r name image; do
        old_id=$(docker inspect --format '{{.Image}}' "$name" 2>/dev/null)
        docker pull "$image" >/dev/null 2>&1 || { warn "$name 拉取失败（$image）"; continue; }
        new_id=$(docker image inspect --format '{{.Id}}' "$image" 2>/dev/null)
        if [ "$old_id" = "$new_id" ]; then
            printf '  最新    %-20s %s\n' "$name" "$image"
        else
            printf '  可更新  %-20s %s（重建容器后生效）\n' "$name" "$image"
        fi
    done
}

install_user_panel() {
    require_root
    if [ -f "/opt/qdpanel/qdpanel-server" ] || [ -f "/opt/qdpanel/qdcop.sh" ]; then
        die "本机已安装主面板（/opt/qdpanel），用户子面板必须部署在另一台服务器"
    fi
    if pgrep -f "qdpanel-server" >/dev/null 2>&1; then
        die "检测到主面板进程正在运行，用户子面板必须部署在另一台服务器"
    fi

    UP_DIR="/opt/qdpanel-user"
    UP_DATA="$UP_DIR/data"
    UP_BIN="$UP_DIR/qdpanel-server"
    UP_WEB="$UP_DIR/webdist"
    UP_PORT="${QDP_USER_PORT:-8091}"
    master_url=$(ask_value "主面板地址（用于关联认证，如 http://1.2.3.4:8090）" "${QDP_MASTER:-}")
    if [ -z "$master_url" ]; then
        die "必须填写主面板地址：子面板需要向主面板校验认证密钥"
    fi

    step "安装用户子面板（仅用户视图，无管理功能）"
    p=$(payload_path)
    [ -z "$p" ] && die "未找到安装包"
    tmpd=$(mktemp -d 2>/dev/null || echo "/tmp/qdup.$$")
    mkdir -p "$tmpd"
    tar -xzf "$p" -C "$tmpd" || die "解压失败"
    [ -f "$tmpd/qdpanel-server" ] || die "安装包内不含后端文件"
    mkdir -p "$UP_DIR" "$UP_DATA"
    install -m 755 "$tmpd/qdpanel-server" "$UP_BIN" 2>/dev/null || { cp "$tmpd/qdpanel-server" "$UP_BIN"; chmod 755 "$UP_BIN"; }
    if [ -d "$tmpd/webdist" ]; then
        rm -rf "$UP_WEB"
        cp -R "$tmpd/webdist" "$UP_WEB"
    fi
    rm -rf "$tmpd"

    if [ -d /run/systemd/system ]; then
        cat > /etc/systemd/system/qdpanel-user.service <<EOF
[Unit]
Description=QdPanel User Panel
After=network.target

[Service]
Type=simple
ExecStart=$UP_BIN -mode user -master $master_url -addr 0.0.0.0:$UP_PORT -data $UP_DATA -web $UP_WEB
Restart=on-failure
RestartSec=3
LimitNOFILE=65535

[Install]
WantedBy=multi-user.target
EOF
        systemctl daemon-reload
        systemctl enable qdpanel-user >/dev/null 2>&1 || true
        systemctl restart qdpanel-user
    else
        nohup "$UP_BIN" -mode user -master "$master_url" -addr "0.0.0.0:$UP_PORT" -data "$UP_DATA" -web "$UP_WEB" \
            > "$UP_DIR/panel.log" 2>&1 &
        echo $! > "$UP_DIR/qdpanel.pid"
    fi

    ok "用户子面板已安装到 $UP_DIR"
    printf '  访问地址  http://%s:%s/\n' "$(detect_ip)" "$UP_PORT"
    printf '  主面板    %s\n' "$master_url"
    printf '  使用方式  用主面板生成的认证密钥在子面板注册账户后登录\n'
}

# ---------- 交互菜单 ----------
service_menu() {
    printf '  1) 启动  2) 停止  3) 重启  4) 状态\n'
    c=$(ask_value "请选择" "")
    case "$c" in
        1) require_root; start_panel ;;
        2) require_root; service_stop; ok "已停止" ;;
        3) require_root; service_stop; start_panel ;;
        4) if service_running; then ok "运行中"; else warn "未运行"; fi ;;
        *) warn "无效选项" ;;
    esac
}

do_uninstall() {
    require_root
    if [ ! -d "$INSTALL_DIR" ] && [ ! -f "$BIN" ]; then
        warn "未检测到已安装的 QdPanel（$INSTALL_DIR 不存在）"
        return 0
    fi
    printf '\n  将删除 QdPanel 服务与程序文件：%s\n' "$INSTALL_DIR"
    ask_yn "确认卸载 QdPanel？" "n" || { log "已取消卸载"; return 0; }
    keep_data=0
    ask_yn "保留数据目录（$DATA_DIR，含账户、配置与监控历史）？" "y" && keep_data=1

    service_stop
    if [ -d /run/systemd/system ]; then
        systemctl disable "$SERVICE_NAME" >/dev/null 2>&1 || true
        rm -f "/etc/systemd/system/$SERVICE_NAME.service"
        if [ -f "/etc/systemd/system/${SERVICE_NAME}-user.service" ]; then
            systemctl disable "${SERVICE_NAME}-user" >/dev/null 2>&1 || true
            rm -f "/etc/systemd/system/${SERVICE_NAME}-user.service"
        fi
        systemctl daemon-reload >/dev/null 2>&1 || true
    fi
    if [ -f "/etc/init.d/$SERVICE_NAME" ]; then
        rc-update del "$SERVICE_NAME" default >/dev/null 2>&1 || true
        rm -f "/etc/init.d/$SERVICE_NAME"
    fi
    rm -f /usr/local/bin/qd
    if [ "$keep_data" = "1" ]; then
        find "$INSTALL_DIR" -mindepth 1 -maxdepth 1 ! -name data -exec rm -rf {} + 2>/dev/null || true
        ok "已卸载 QdPanel，数据保留在 $DATA_DIR"
    else
        rm -rf "$INSTALL_DIR"
        ok "已卸载 QdPanel（含数据目录）"
    fi
}

main_menu() {
    while :; do
        printf '\n'
        printf '%s========================================%s\n' "$c_info" "$c_off"
        printf '          QdPanel 管理脚本  v%s\n' "$QDP_VERSION"
        printf '          命令行输入 qd 快速启动脚本\n'
        printf '%s----------------------------------------%s\n' "$c_info" "$c_off"
        printf '  1.    系统信息查询\n'
        printf '  2.    更新软件包\n'
        printf '  3.    安装 QdPanel 管理面板\n'
        printf '  4.    用脚本管理服务器\n'
        printf '  5.    生成本机接入凭据\n'
        printf '  6.    卸载 QdPanel 面板\n'
        printf '  7.    更新面板（含备份与失败回滚）\n'
        printf '  8.    设置开机自启（开/关）\n'
        printf '%s----------------------------------------%s\n' "$c_info" "$c_off"
        printf '  0.0   更新脚本\n'
        printf '  0.    退出脚本\n'
        printf '%s----------------------------------------%s\n' "$c_info" "$c_off"
        choice=$(ask_value "请输入你的选择" "")
        case "$choice" in
            1) menu_system_info ;;
            2) require_root; update_index; ok "软件包索引已更新" ;;
            3) menu_install ;;
            4) menu_manage ;;
            5) gen_cluster_credential ;;
            6) do_uninstall ;;
            7) require_root; do_update ;;
            8) menu_autostart ;;
            0.0) self_update ;;
            0|"") log "退出脚本"; break ;;
            *) warn "无效选项：$choice" ;;
        esac
    done
}

menu_system_info() {
    step "系统信息查询"
    printf '  主机名    %s\n' "$(hostname 2>/dev/null || echo -)"
    printf '  操作系统  %s\n' "$(os_release_name)"
    printf '  内核      %s\n' "$(uname -r 2>/dev/null || echo -)"
    printf '  架构      %s\n' "$(uname -m 2>/dev/null || echo -)"
    printf '  CPU       %s\n' "$(cpu_model)"
    printf '  内存      %s\n' "$(mem_summary)"
    printf '  磁盘      %s\n' "$(disk_summary)"
    printf '  内网 IP   %s\n' "$(detect_ip)"
    printf '  公网 IP   %s\n' "$(public_ip_quick)"
    if need_cmd uptime; then
        printf '  运行时长  %s\n' "$(uptime -p 2>/dev/null || uptime | sed 's/.*up //;s/, *[0-9]* user.*//')"
    fi
    if [ -f "$BIN" ]; then
        show_panel_info
    fi
}

menu_install() {
    while :; do
        step "安装 QdPanel 管理面板"
        printf '  1. 安装完整的管理面板（前端 + 后端）\n'
        printf '  2. 仅安装前端（webdist）\n'
        printf '  3. 仅安装后端（可执行文件 + 服务）\n'
        printf '  4. 安装用户子面板（独立服务器，需主面板才能运行，不可同机）\n'
        printf '  5. 环境预检（不安装，仅检查）\n'
        printf '  0. 返回上级\n'
        c=$(ask_value "请选择" "")
        case "$c" in
            1) do_install; return ;;
            2) require_root; install_frontend_only; return ;;
            3) require_root; install_backend_only; return ;;
            4) install_user_panel; return ;;
            5) require_root; preflight_check; return ;;
            0|"") return ;;
            *) warn "无效选项：$c" ;;
        esac
    done
}

menu_manage() {
    while :; do
        step "用脚本管理服务器"
        printf '  1. Docker 管理\n'
        printf '  2. 应用市场\n'
        printf '  3. 虚拟化管理\n'
        printf '  0. 返回上级\n'
        c=$(ask_value "请选择" "")
        case "$c" in
            1) menu_docker ;;
            2) menu_apps ;;
            3) menu_vm ;;
            0|"") return ;;
            *) warn "无效选项：$c" ;;
        esac
    done
}

menu_docker() {
    while :; do
        step "Docker 管理"
        printf '  1. 查看所有容器\n'
        printf '  2. 容器应用市场\n'
        printf '  3. 卸载容器\n'
        printf '  4. 检查容器更新\n'
        printf '  0. 返回上级\n'
        c=$(ask_value "请选择" "")
        case "$c" in
            1) docker_list_containers ;;
            2) docker_market ;;
            3) docker_remove_container ;;
            4) docker_check_update ;;
            0|"") return ;;
            *) warn "无效选项：$c" ;;
        esac
    done
}

menu_apps() {
    step "应用市场（常用 Linux 软件）"
    printf '   1) htop    2) vim     3) git     4) curl\n'
    printf '   5) wget    6) jq      7) tmux    8) socat\n'
    printf '   9) lsof   10) unzip  11) nftables  12) btop\n'
    printf '   13) 全部安装\n'
    sel=$(ask_value "输入编号（空格分隔）" "")
    [ -z "$sel" ] && return 0
    pkgs=""
    for n in $sel; do
        case "$n" in
            1|2|3|4|5|6|7|8|9|10) pkgs="$pkgs $(app_pkg_of "$n")" ;;
            11) pkgs="$pkgs $(pkg_or 'nftables' 'nftables')" ;;
            12) pkgs="$pkgs $(pkg_or 'btop' 'btop')" ;;
            13) pkgs="htop vim git curl wget jq tmux socat lsof unzip" ;;
        esac
    done
    [ -z "$pkgs" ] && return 0
    log "安装：$pkgs"
    pkg_install $pkgs >/dev/null 2>&1 || warn "部分软件安装失败"
    ok "应用安装完成"
}

menu_vm() {
    step "虚拟化管理"
    if ! need_cmd virsh; then
        warn "KVM / libvirt 未安装，可在面板「应用市场 → KVM」安装"
        return 0
    fi
    if ! virsh list --all >/dev/null 2>&1; then
        warn "libvirt 服务未运行，无法读取虚拟机"
        return 0
    fi
    virsh list --all | sed 's/^/  /'
    printf '  1. 启动虚拟机   2. 关闭虚拟机   3. 强制关机   4. 快照列表\n'
    c=$(ask_value "请选择（0 返回）" "")
    case "$c" in
        1|2|3)
            name=$(ask_value "虚拟机名称" "")
            [ -z "$name" ] && return 0
            case "$c" in
                1) virsh start "$name" ;;
                2) virsh shutdown "$name" ;;
                3) virsh destroy "$name" ;;
            esac
            ;;
        4)
            name=$(ask_value "虚拟机名称" "")
            [ -n "$name" ] && virsh snapshot-list "$name" | sed 's/^/  /'
            ;;
    esac
}

# ---------- 集群接入凭据 ----------
gen_cluster_credential() {
    step "生成本机接入凭据"
    if [ ! -f "$BIN" ]; then
        warn "未检测到面板后端（$BIN），请先执行「3 → 3 仅安装后端」或「3 → 1 安装完整面板」"
        return 0
    fi
    if ! need_cmd curl; then
        warn "缺少 curl，无法调用面板接口"
        return 0
    fi
    if ! service_running && ! curl -fsS --max-time 5 "http://127.0.0.1:$PORT/healthz" >/dev/null 2>&1; then
        warn "面板未运行，正在尝试启动…"
        start_panel || true
        sleep 2
    fi

    base="http://127.0.0.1:$PORT"
    entry=$(security_entry)
    [ -n "$entry" ] && base="$base/$entry"
    url="${QDP_PANEL_URL:-$(ask_value "面板地址（含安全入口时需填写完整）" "$base")}"
    user="${QDP_ADMIN_USER:-$(ask_value "管理员账户" "admin")}"
    pass="${QDP_ADMIN_PASS:-$(ask_secret "管理员密码")}"
    [ -z "$pass" ] && { warn "密码不能为空"; return 0; }

    escaped=$(printf '%s' "$pass" | sed 's/\\/\\\\/g; s/"/\\"/g')
    payload=$(printf '{"username":"%s","password":"%s"}' "$user" "$escaped")
    resp=$(curl -fsS --max-time 10 -X POST "$url/api/auth/login" -H 'Content-Type: application/json' -d "$payload" 2>/dev/null) || {
        warn "登录失败：无法连接 $url"
        return 0
    }
    token=$(printf '%s' "$resp" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p' | head -n 1)
    [ -z "$token" ] && { warn "登录失败：账户或密码不正确"; return 0; }

    resp2=$(curl -fsS --max-time 10 -X POST "$url/api/cluster/access-token" -H "Authorization: Bearer $token" 2>/dev/null)
    cred=$(printf '%s' "$resp2" | sed -n 's/.*"credential":"\([^"]*\)".*/\1/p' | sed 's/\\n/\n/g')
    [ -z "$cred" ] && { warn "生成失败：$resp2"; return 0; }
    expires=$(printf '%s' "$resp2" | sed -n 's/.*"expires_at":\([0-9]*\).*/\1/p')

    printf '\n%s本机接入凭据（5 分钟内有效，一次性）%s\n\n' "$c_ok" "$c_off"
    printf '%s\n\n' "$cred"
    if [ -n "$expires" ]; then
        printf '  到期时间  %s\n' "$(date -d "@$expires" '+%Y-%m-%d %H:%M:%S' 2>/dev/null || echo "$expires")"
    fi
    printf '  使用方式  在另一台面板的「集群管理 → 添加主机」粘贴该凭据\n'
}

# ---------- 脚本更新 / 复制 ----------
self_update() {
    step "更新脚本"
    tmp="/tmp/qdcop.sh.$$"
    ok_dl=1
    for u in "${QDP_SCRIPT_URL:-$GITEE_RAW_URL}" "$JSDELIVR_RAW_URL" "$GCORE_RAW_URL" "$RAW_URL"; do
        if need_cmd curl; then
            curl -fsSL --http1.1 --max-time 60 -o "$tmp" "$u" && { ok_dl=0; break; }
        elif need_cmd wget; then
            wget --no-check-certificate -q -O "$tmp" "$u" && { ok_dl=0; break; }
        else
            die "缺少 curl/wget"
        fi
        warn "下载失败，尝试下一个源：$u"
    done
    [ "$ok_dl" = "0" ] || die "下载脚本失败"
    head -n 5 "$tmp" | grep -q 'QdPanel' || die "下载到的不是脚本内容，已放弃更新"
    sh -n "$tmp" || die "下载的脚本语法校验失败，已放弃更新"

    new_ver=$(sed -n 's/^QDP_VERSION="\([^"]*\)".*/\1/p' "$tmp" | head -n 1)
    updated=0

    # 1) 更新安装目录副本
    if [ -d "$INSTALL_DIR" ]; then
        if cp "$tmp" "$INSTALL_DIR/qdcop.sh" 2>/dev/null; then
            chmod 755 "$INSTALL_DIR/qdcop.sh" 2>/dev/null || true
            updated=1
        fi
    fi

    # 2) 更新当前运行的脚本自身
    self_path="$0"
    if [ -f "$self_path" ] && [ ! -L "$self_path" ]; then
        if cp "$tmp" "$self_path" 2>/dev/null; then
            chmod 755 "$self_path" 2>/dev/null || true
            updated=1
        fi
    fi

    rm -f "$tmp"
    if [ "$updated" = "1" ]; then
        if [ -n "$new_ver" ]; then
            ok "脚本已更新到 v$new_ver（当前运行 v$QDP_VERSION）"
        else
            ok "脚本已更新"
        fi
        printf '  重新执行以使用新版本：sh %s\n' "$self_path"
    else
        warn "无法写入脚本文件（权限不足）"
        printf '  手动更新：curl -fsSL %s -o /opt/qdpanel/qdcop.sh\n' "$GITEE_RAW_URL"
    fi
}

copy_script() {
    step "复制脚本"
    printf '  在其他服务器上执行（按可用性排序）：\n\n'
    printf '    curl -fsSL %s | sh\n\n' "$GITEE_RAW_URL"
    printf '    curl -fsSL %s | sh\n\n' "$JSDELIVR_RAW_URL"
    printf '    curl -fsSL %s | sh\n\n' "$GCORE_RAW_URL"
    printf '    curl -fsSL %s | sh\n\n' "$RAW_URL"
    printf '  网络受限时可离线传输：\n\n'
    printf '    scp %s root@目标IP:/root/qdcop.sh\n' "$INSTALL_DIR/qdcop.sh"
    printf '    scp qdpanel-full.tar.gz root@目标IP:/root/\n'
}

# ---------- 主流程 ----------
preflight_check() {
    step "环境预检"
    pf_fail=0
    pf_warn=0
    pf_f() { printf '%s[FAIL]%s %s\n' "$c_err" "$c_off" "$*"; pf_fail=$((pf_fail + 1)); }
    pf_w() { warn "$*"; pf_warn=$((pf_warn + 1)); }

    if [ "$(id -u)" -eq 0 ]; then
        ok "root 权限"
    else
        pf_f "当前非 root，安装需要 root 权限"
    fi

    printf '  系统      %s\n' "$(os_release_name)"
    printf '  架构      %s\n' "$(uname -m 2>/dev/null || echo -)"
    printf '  内核      %s\n' "$(uname -r 2>/dev/null || echo -)"

    pm=$(detect_pm)
    case "$pm" in
        apt|dnf|yum|apk|pacman|zypper) ok "包管理器 $pm" ;;
        *) pf_w "未识别包管理器，组件安装可能失败" ;;
    esac

    if [ -d /run/systemd/system ]; then
        ok "初始化系统 systemd"
    elif command -v rc-update >/dev/null 2>&1; then
        ok "初始化系统 OpenRC"
    else
        pf_w "未检测到 systemd/OpenRC，将以 nohup 方式后台运行"
    fi

    avail_kb=$(df -Pk / 2>/dev/null | awk 'NR==2 {print $4}')
    if [ -n "$avail_kb" ] && [ "$avail_kb" -lt 1048576 ]; then
        pf_w "根分区可用空间不足 1GB（$(df -h / 2>/dev/null | awk 'NR==2 {print $4}')）"
    else
        ok "磁盘可用 $(df -h / 2>/dev/null | awk 'NR==2 {print $4}')"
    fi

    mem_kb=$(awk '/MemTotal/ {print $2}' /proc/meminfo 2>/dev/null)
    if [ -n "$mem_kb" ] && [ "$mem_kb" -lt 262144 ]; then
        pf_w "物理内存低于 256MB，建议至少 512MB"
    else
        ok "内存 $(mem_summary)"
    fi

    if need_cmd ss && ss -lnt 2>/dev/null | awk '{print $4}' | grep -qE "[:.]${PORT}$"; then
        pf_w "端口 $PORT 已被占用，可用 QDP_PORT 指定其他端口"
    else
        ok "端口 $PORT 可用"
    fi

    printf '\n  预检结果：%s 项失败，%s 项警告\n' "$pf_fail" "$pf_warn"
    if [ "$pf_fail" -gt 0 ]; then
        if [ "${QDP_FORCE:-0}" = "1" ]; then
            warn "存在失败项，QDP_FORCE=1 继续"
        else
            die "预检未通过，请修复后重试，或 QDP_FORCE=1 强制继续"
        fi
    fi
}

do_install() {
    require_root
    log "QdPanel $QDP_VERSION 安装向导（端口 $PORT，目录 $INSTALL_DIR）"
    preflight_check
    update_index
    install_base_tools
    choose_components

    if has_choice 9; then
        warn "已选择全部跳过：不会部署面板，也不会安装任何组件"
    elif has_choice 0; then
        install_panel
        setup_service
        start_panel
        show_panel_info
    else
        log "未选择面板本体，仅安装所选组件"
    fi

    apply_components
    add_to_datacenter

    printf '\n'
    ok "安装完成"
    if has_choice 0 && [ -f "$BIN" ]; then
        entry=$(security_entry)
        suffix=""
        [ -n "$entry" ] && suffix="/$entry"
        local_ip=$(detect_ip)
        public_ip=$(public_ip_quick)
        if [ -n "$public_ip" ] && [ "$public_ip" != "-" ] && [ "$public_ip" != "$local_ip" ]; then
            if cn_network; then
                printf '  推荐地址  http://%s:%s%s/（内网，公网需开放端口或反代）\n' "$local_ip" "$PORT" "$suffix"
                printf '  公网地址  http://%s:%s%s/\n' "$public_ip" "$PORT" "$suffix"
            else
                printf '  推荐地址  http://%s:%s%s/（公网）\n' "$public_ip" "$PORT" "$suffix"
                printf '  内网地址  http://%s:%s%s/\n' "$local_ip" "$PORT" "$suffix"
            fi
        else
            printf '  面板地址  http://%s:%s%s/\n' "$local_ip" "$PORT" "$suffix"
        fi
        printf '  初始账户  admin / password（请登录后立即修改）\n'
        printf '  下一步    登录后到「设置 → 安全入口」自定义访问路径\n'
        printf '  管理命令  输入 qd 打开菜单；或 qd info / qd components / qd update\n'
    else
        printf '  未部署面板：可随时执行 qd install 重新运行向导\n'
    fi
    if [ ! -f "$DATA_DIR/state.json" ] && [ -f "$BIN" ]; then
        warn "首次启动尚未写入数据，稍等几秒后执行 qd info 查看初始信息"
    fi
}

do_update() {
    require_root
    step "更新面板"
    service_stop
    install_panel
    setup_service
    start_panel
    show_panel_info
}

case "${1:-}" in
    "")
        if [ -c /dev/tty ]; then
            main_menu
        else
            printf '检测到非交互环境，请指定子命令，例如：sh qdcop.sh install\n'
            printf '自动化安装可设置 QDP_ASSUME_YES=1 QDP_COMPONENTS="0 4"\n'
            exit 1
        fi
        ;;
    menu)           main_menu ;;
    install)        do_install ;;
    update)         do_update ;;
    info)           show_panel_info ;;
    tools)          install_common_tools ;;
    components)
        require_root
        choose_components
        apply_components
        ;;
    node)           add_to_datacenter ;;
    credential)     gen_cluster_credential ;;
    self-update)    self_update ;;
    copy)           copy_script ;;
    start)          require_root; start_panel ;;
    stop)           require_root; service_stop; ok "已停止" ;;
    restart)        require_root; service_stop; start_panel ;;
    status)
        if service_running; then ok "运行中"; else warn "未运行"; fi
        show_panel_info
        ;;
    reset-password)
        require_root
        shift || true
        [ "$#" -ge 1 ] || die "用法：qdcop.sh reset-password <新密码>"
        "$BIN" -data "$DATA_DIR" -reset-password "$1"
        ok "密码已重置"
        ;;
    uninstall)
        do_uninstall
        ;;
    -h|--help|help)
        sed -n '2,25p' "$0" | sed 's/^# \{0,1\}//'
        ;;
    *)
        die "未知命令：$1（可用：install|update|info|tools|components|node|credential|self-update|copy|start|stop|restart|status|reset-password|uninstall）"
        ;;
esac
