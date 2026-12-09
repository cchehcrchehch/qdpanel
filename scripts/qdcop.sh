#!/bin/sh
# QdPanel 安装与管理脚本
#
#   Gitee（国内推荐）：curl -fsSL https://gitee.com/Sddccce/qdpanel/raw/main/scripts/qdcop.sh | sh
#   CDN 备用：       curl -fsSL https://cdn.jsdelivr.net/gh/cchehcrchehch/qdpanel@v1.0.5/scripts/qdcop.sh | sh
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

QDP_VERSION="1.0.5"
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

log()  { printf '%s[QdPanel]%s %s\n' "$c_info" "$c_off" "$*"; }
ok()   { printf '%s[QdPanel]%s %s\n' "$c_ok" "$c_off" "$*"; }
warn() { printf '%s[QdPanel]%s %s\n' "$c_warn" "$c_off" "$*"; }
die()  { printf '%s[QdPanel]%s %s\n' "$c_err" "$c_off" "$*" >&2; exit 1; }
step() { printf '\n%s==> %s%s\n' "$c_info" "$*" "$c_off"; }

tty_ok() { [ -c /dev/tty ] && [ -t 0 ] || [ -c /dev/tty ]; }

ask_yn() {
    prompt="$1"; def="${2:-n}"
    if [ "$ASSUME_YES" = "1" ] || [ ! -c /dev/tty ]; then
        [ "$def" = "y" ] && return 0 || return 1
    fi
    printf '%s [%s]: ' "$prompt" "$def" > /dev/tty
    ans=""
    read -r ans < /dev/tty 2>/dev/null || ans=""
    case "$ans" in
        [Yy]*) return 0 ;;
        [Nn]*) return 1 ;;
    esac
    [ "$def" = "y" ]
}

ask_value() {
    prompt="$1"; def="$2"
    if [ "$ASSUME_YES" = "1" ] || [ ! -c /dev/tty ]; then
        printf '%s' "$def"
        return 0
    fi
    printf '%s [%s]: ' "$prompt" "$def" > /dev/tty
    v=""
    read -r v < /dev/tty 2>/dev/null || v=""
    [ -z "$v" ] && v="$def"
    printf '%s' "$v"
}

ask_secret() {
    prompt="$1"
    if [ "$ASSUME_YES" = "1" ] || [ ! -c /dev/tty ]; then
        printf '%s' ""
        return 0
    fi
    printf '%s: ' "$prompt" > /dev/tty
    stty -echo < /dev/tty 2>/dev/null || true
    v=""
    read -r v < /dev/tty 2>/dev/null || v=""
    stty echo < /dev/tty 2>/dev/null || true
    printf '\n' > /dev/tty
    printf '%s' "$v"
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
    for f in "$SCRIPT_DIR/qdpanel-full.tar.gz" "$SCRIPT_DIR/qdpanel-server" "$SCRIPT_DIR/../qdpanel-full.tar.gz"; do
        [ -e "$f" ] && printf '%s' "$f" && return 0
    done
    return 1
}

verify_payload() {
    f="$1"
    [ -s "$f" ] || return 1
    size=$(wc -c < "$f" 2>/dev/null | tr -d ' ')
    [ -n "$size" ] || return 1
    [ "$size" -ge 1048576 ] || return 1
    tar -tzf "$f" >/dev/null 2>&1 || return 1
    return 0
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
            ok "安装包下载完成（$(du -h "$target" 2>/dev/null | awk '{print $1}')）"
            printf '%s' "$target"
            return 0
        fi
        warn "该源不可用（TLS 中断 / 403 / 文件不完整），尝试下一个"
    done
    return 1
}

install_panel() {
    step "4/7 部署 QdPanel 面板"
    mkdir -p "$INSTALL_DIR" "$DATA_DIR"

    payload=""
    payload=$(find_payload 2>/dev/null) || payload=""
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
            verify_payload "$payload" || die "安装包校验失败：文件不完整，请重新下载（$(du -h "$payload" 2>/dev/null | awk '{print $1}')）"
            log "解压安装包"
            tmpd=$(mktemp -d 2>/dev/null || echo "/tmp/qdp.$$")
            mkdir -p "$tmpd"
            tar -xzf "$payload" -C "$tmpd" || die "解压失败"
            [ -f "$tmpd/qdpanel-server" ] || die "安装包缺少 qdpanel-server"
            install -m 755 "$tmpd/qdpanel-server" "$BIN" 2>/dev/null || { cp "$tmpd/qdpanel-server" "$BIN"; chmod 755 "$BIN"; }
            if [ -d "$tmpd/webdist" ]; then
                rm -rf "$WEB_DIR"
                cp -R "$tmpd/webdist" "$WEB_DIR"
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
        ok "已写入 systemd 服务 $SERVICE_NAME.service"
    elif [ -x /sbin/openrc-run ]; then
        write_openrc
        ok "已写入 OpenRC 服务 /etc/init.d/$SERVICE_NAME"
    else
        warn "未检测到 systemd / OpenRC，使用 nohup 后台运行"
    fi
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
    if need_cmd hostname; then
        ip_addr=$(hostname -I 2>/dev/null | tr ' ' '\n' | awk 'NF && $1 !~ /^127\./ { print; exit }')
    fi
    if [ -z "$ip_addr" ] && need_cmd ip; then
        ip_addr=$(ip -o -4 addr show 2>/dev/null | awk '$2 != "lo" { sub(/\/.*/, "", $4); if ($4 !~ /^127\./) { print $4; exit } }')
    fi
    if [ -z "$ip_addr" ] && need_cmd ifconfig; then
        ip_addr=$(ifconfig 2>/dev/null | awk '/inet / { ip=$2; sub(/^addr:/, "", ip); sub(/\/.*/, "", ip); if (ip != "127.0.0.1") { print ip; exit } }')
    fi
    [ -z "$ip_addr" ] && ip_addr="<服务器IP>"
    printf '%s' "$ip_addr"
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
    ip_addr=$(detect_ip)
    entry=$(security_entry)
    url="http://$ip_addr:$PORT/"
    [ -n "$entry" ] && url="http://$ip_addr:$PORT/$entry/"
    printf '  访问地址  %s\n' "$url"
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

install_docker() {
    case "$(detect_pm)" in
        apk) pkg_install docker ;; 
        apt) pkg_install docker.io ;; 
        dnf|yum|pacman) pkg_install docker ;; 
        *) return 1 ;; 
    esac && {
        (systemctl enable --now docker >/dev/null 2>&1 || rc-update add docker default >/dev/null 2>&1 || true)
        ok "Docker 已安装"
    }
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
    service_stop
    if [ -d /run/systemd/system ]; then
        systemctl disable "$SERVICE_NAME" >/dev/null 2>&1 || true
        rm -f "/etc/systemd/system/$SERVICE_NAME.service"
        systemctl daemon-reload >/dev/null 2>&1 || true
    fi
    if [ -f "/etc/init.d/$SERVICE_NAME" ]; then
        rc-update del "$SERVICE_NAME" default >/dev/null 2>&1 || true
        rm -f "/etc/init.d/$SERVICE_NAME"
    fi
    rm -f /usr/local/bin/qd
    rm -rf "$INSTALL_DIR"
    ok "已卸载 QdPanel（含数据目录）"
}

main_menu() {
    while :; do
        printf '\n%s======== QdPanel 管理菜单 ========%s\n' "$c_info" "$c_off"
        printf '   1) 安装 / 重新安装（含组件选择）\n'
        printf '   2) 更新面板与脚本\n'
        printf '   3) 查看面板信息\n'
        printf '   4) 选择安装组件\n'
        printf '   5) 加入数据中心群组\n'
        printf '   6) 安装常用 Linux 工具\n'
        printf '   7) 更新脚本自身\n'
        printf '   8) 复制到其他服务器的命令\n'
        printf '   9) 服务控制（启动/停止/重启/状态）\n'
        printf '  10) 重置管理员密码\n'
        printf '  11) 卸载\n'
        printf '   0) 退出\n'
        choice=$(ask_value "请选择" "")
        case "$choice" in
            1) do_install ;;
            2) do_update ;;
            3) show_panel_info ;;
            4) require_root; choose_components; apply_components ;;
            5) add_to_datacenter ;;
            6) install_common_tools ;;
            7) self_update ;;
            8) copy_script ;;
            9) service_menu ;;
            10)
                require_root
                newpwd=$(ask_secret "新密码")
                [ -n "$newpwd" ] && "$BIN" -data "$DATA_DIR" -reset-password "$newpwd"
                ;;
            11) if ask_yn "确认卸载面板及全部数据" n; then do_uninstall; fi ;;
            0|"") log "退出"; break ;;
            *) warn "无效选项：$choice" ;;
        esac
    done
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
    head -n 3 "$tmp" | grep -q 'QdPanel' || die "下载到的不是脚本内容，已放弃更新"
    sh -n "$tmp" || die "下载的脚本语法校验失败，已放弃更新"
    cp "$tmp" "$INSTALL_DIR/qdcop.sh"
    chmod 755 "$INSTALL_DIR/qdcop.sh"
    rm -f "$tmp"
    ok "脚本已更新到 $INSTALL_DIR/qdcop.sh"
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
do_install() {
    require_root
    log "QdPanel $QDP_VERSION 安装向导（端口 $PORT，目录 $INSTALL_DIR）"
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
        url="http://$(detect_ip):$PORT/"
        [ -n "$entry" ] && url="http://$(detect_ip):$PORT/$entry/"
        printf '  面板地址  %s\n' "$url"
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
        die "未知命令：$1（可用：install|update|info|tools|components|node|self-update|copy|start|stop|restart|status|reset-password|uninstall）"
        ;;
esac
