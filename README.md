# QdPanel

前后端分离的 Linux 服务器管理面板，参考 1Panel 与 kpanel 的交互与视觉风格：左侧分组菜单、深色卡片布局、实时资源监控。

后端为 Go 标准库实现（无任何第三方依赖），前端为 Vue 3 + Vite + TypeScript + Element Plus + ECharts，容器、虚拟机、组网等能力全部按需选装，不预装也不强依赖。

- 发布包体积约 3.2 MB，后端二进制 5.8 MB，常驻内存约 30–50 MB
- 一条命令打开管理菜单（选择型安装，不会静默全装）：`curl -fsSL https://cdn.jsdelivr.net/gh/cchehcrchehch/qdpanel@v1.3.0/scripts/qdcop.sh | sh`

## 仓库与下载源

| 用途 | 地址 |
| --- | --- |
| GitHub 源码 | https://github.com/cchehcrchehch/qdpanel |
| Gitee 源码 | https://gitee.com/Sddccce/qdpanel |
| CDN 脚本（备用） | https://cdn.jsdelivr.net/gh/cchehcrchehch/qdpanel@v1.3.0/scripts/qdcop.sh |
| CDN 备二 | https://gcore.jsdelivr.net/gh/cchehcrchehch/qdpanel@v1.3.0/scripts/qdcop.sh |
| CDN 安装包 | https://cdn.jsdelivr.net/gh/cchehcrchehch/qdpanel@v1.3.0/dist/qdpanel-full.tar.gz |

安装脚本会按「Gitee → jsDelivr → gcore → GitHub」依次尝试下载安装包，每个源下载后都校验文件完整性，不可用则自动切换；也可用 `QDP_MIRROR` 指定自定义镜像。

## 功能

| 模块 | 能力 |
| --- | --- |
| 首页 | CPU / 内存 / 磁盘 / 网络 / GPU 实时监控，SSE 推送曲线，历史监控（1 小时 / 6 小时 / 24 小时 / 7 天） |
| 文件管理 | 目录浏览与快捷路径、上传下载、新建目录与文本文件、重命名、删除、权限与所有者显示、列表/网格视图 |
| 应用市场 | 组件目录与在线安装，安装日志实时回显，完成后自动刷新能力 |
| Web 服务 | Nginx 状态、站点与反向代理创建，配置写入 `conf.d` 并通过 `nginx -t` 校验 |
| 容器 | Docker 容器列表、启停、重启、删除、日志、镜像列表与拉取 |
| 虚拟机 | KVM / libvirt：新建向导、启停、克隆、快照回滚/删除、磁盘扩容、存储池与镜像管理（界面参照 PVE） |
| LXC | 系统级容器列表与状态 |
| 网络 | 网卡、防火墙规则增删、端口转发、异地组网方案切换、FRP 状态 |
| 集群管理 | 接入凭据（一次性、5 分钟）与动态密钥两种接入方式，分组、在线探测、延迟与授权管理 |
| 集群监控 | 本机资源与节点在线率、平均延迟汇总，节点状态表与趋势图 |
| 桌面模式 | 第二套界面：浅色桌面图标、Windows 风格窗口（拖动/缩放/最小化/最大化）、右键菜单与新建文件、开始菜单与任务栏 |
| 云服务管理 | 子账户资源池与配额（vCPU / 内存 / 磁盘 / 实例数），按配额分配虚拟机，账户自助启停 |
| 终端 | 多标签 WebSocket + PTY 终端，左侧连接列表、命令发送栏、尺寸自适应与 shell 回退 |
| 安全 | 安全入口、登录失败锁定、账户管理 |
| 活动记录 | 写操作与登录行为审计，记录用户、路径、状态与来源 IP，最多保留 500 条 |
| 设置 | 面板标题、安全入口、密码、浅色/深色主题、专业模式、Docker 镜像源、SSH 端口、时区 |
| 专业模式 | 开关常驻「设置 → 专业设置」，开启后显示集群管理与集群监控菜单 |
| AI Agent | 接入 OpenAI 兼容接口（DeepSeek / 通义 / Kimi / OpenAI），工具调用只做只读诊断，多会话与流式回答 |
| 新手引导 | 初始化步骤进度，未完成项按需引导到对应模块 |

## 按需选装与能力探测

以下能力默认不安装，未安装时面板正常运行，对应页面展示安装引导：

- Docker（容器管理）
- KVM / libvirt（虚拟机）
- LXC（系统级容器）
- MeshLink / EasyTier / FRP（异地组网与中转）
- Nginx（Web 服务）、Samba（文件共享）

探测规则：

- **KVM**：需要可访问的 `/dev/kvm` 且 CPU 具备虚拟化扩展（`vmx` / `svm` / `kvm`）。不满足时后端标记为不兼容，前端菜单不出现虚拟化入口，应用市场也过滤掉对应条目。
- **嵌套虚拟化**：仅在运行于虚拟化环境（DMI、hypervisor CPU flag）且宿主机已开启嵌套时才出现。
- **LXC**：在容器环境内（`/.dockerenv`、cgroup 特征）判定为不兼容并隐藏。

## 架构

```
qdpanel/
├── server/                 # Go 后端（标准库，无第三方依赖）
│   ├── main.go             # 入口：初始化数据、启动 HTTP 服务
│   └── internal/
│       ├── api/            # 路由、认证、各模块接口
│       ├── auth/           # PBKDF2 口令哈希、HS256 JWT
│       ├── ws/             # 最小 WebSocket 实现（用于终端）
│       ├── sysinfo/        # /proc 采集：CPU、内存、磁盘、网络、GPU
│       ├── capability/     # 能力探测与兼容性判定
│       ├── dockerx/        # docker CLI 封装
│       ├── kvmx/           # virsh 封装
│       ├── netx/           # 网卡、防火墙、端口转发、组网、FRP
│       ├── webx/           # Nginx 站点配置生成与校验
│       ├── termx/          # PTY 会话
│       ├── appstore/       # 应用目录与安装任务
│       └── kvstore/        # JSON 状态存储（data/state.json）
├── web/                    # Vue3 前端
│   ├── src/api/            # HTTP 封装与接口定义
│   ├── src/stores/         # Pinia：登录态、能力与设置
│   ├── src/layouts/        # 侧栏 + 顶栏布局（窄屏抽屉菜单）
│   ├── src/views/          # 各功能页面
│   └── src/components/     # 统计卡、趋势图、空状态等
├── scripts/qdcop.sh        # 安装与管理脚本
├── build.sh                # 构建发布包
└── release/                # 构建产物（不入库）
```

前后端通过 `/api/*` 通信，前端使用 hash 路由，因此可直接部署在任意子路径（安全入口）下；`axios` 的 baseURL 为相对路径 `api`，配合后端的安全入口前缀自动生效。

## 快速开始

### 在线安装

```sh
# CDN（推荐，国内外均可访问）
curl -fsSL https://cdn.jsdelivr.net/gh/cchehcrchehch/qdpanel@v1.3.0/scripts/qdcop.sh | sh

# GitHub
curl -fsSL https://raw.githubusercontent.com/cchehcrchehch/qdpanel/main/scripts/qdcop.sh | sh
```

执行后先进入管理菜单，选 `1` 才开始安装；安装过程会列出面板本体与可选组件供勾选，不会静默全装。非交互场景可直接指定：

```sh
QDP_ASSUME_YES=1 QDP_COMPONENTS="0 4" sh qdcop.sh install   # 仅面板 + Nginx
```

> Gitee 仓库暂未转为公开（受账号安全策略限制），其 `raw` 地址会返回 403，公开后可用：
> `curl -fsSL https://gitee.com/Sddccce/qdpanel/raw/main/scripts/qdcop.sh | sh`

安装向导会依次完成：检查 root → 更新软件包索引 → 安装基础工具 → 安装面板并配置服务托管（systemd / OpenRC / nohup）→ 启动并健康检查 → 展示面板信息 → 可选安装常用工具 → 可选登记到数据中心群组。

初始账户为 `admin` / `password`，首次登录后请立即在「设置 → 账户」修改密码：

```sh
qd reset-password <新密码>   # 忘记密码时可在服务器上重置
```

### 离线安装

1. 下载安装包并上传到服务器

   - CDN：https://cdn.jsdelivr.net/gh/cchehcrchehch/qdpanel@v1.3.0/dist/qdpanel-full.tar.gz
   - GitHub：https://github.com/cchehcrchehch/qdpanel/releases/download/v1.2.0/qdpanel-full.tar.gz
   - Gitee（公开后）：https://gitee.com/Sddccce/qdpanel/releases/download/v1.2.0/qdpanel-full.tar.gz

2. 解压后执行安装

```sh
tar -xzf qdpanel-full.tar.gz
sh qdcop.sh install
```

### 从源码构建

```sh
# 依赖：Go >= 1.22、Node >= 18
sh build.sh          # 产出 release/ 与 qdpanel-full.tar.gz
```

也可以分别构建：

```sh
cd web && npm install && npm run build      # 前端产物在 web/dist
cd server && CGO_ENABLED=0 go build -o qdpanel-server .
```

后端可用 `-web` 指向前端产物目录，自行托管静态资源：

```sh
./qdpanel-server -addr 0.0.0.0:8090 -data /opt/qdpanel/data -web ./webdist
```

### 开发模式

```sh
cd web
npm install
npm run dev     # http://localhost:5173，/api 代理到 127.0.0.1:8090
```

同时启动后端：

```sh
cd server
go run . -addr 127.0.0.1:8090 -data /tmp/qdpanel-data
```

## 管理脚本

脚本安装到 `/opt/qdpanel/qdcop.sh`，并软链为 `qd`。直接输入 `qd` 打开菜单（风格对齐常见服务器工具箱）：

```
1.    系统信息查询
2.    更新软件包
3.    安装 QdPanel 管理面板
        1) 安装完整的管理面板（前端 + 后端）
        2) 仅安装前端（webdist）
        3) 仅安装后端（可执行文件 + 服务）
        4) 安装用户子面板（独立服务器，需主面板才能运行，不可同机）
4.    用脚本管理服务器
        1) Docker 管理 → 1 查看所有容器 / 2 容器应用市场 / 3 卸载容器 / 4 检查容器更新
        2) 应用市场（htop / vim / git / jq / tmux / socat / lsof / unzip / nftables / btop 等）
        3) 虚拟化管理（KVM 列表、启停、快照）
0.0   更新脚本
0.    退出脚本
```

子命令仍可直接调用：

| 命令 | 说明 |
| --- | --- |
| `qd` | 打开管理菜单 |
| `qd install` | 交互式安装向导（默认） |
| `qd info` | 查看地址、端口、数据目录、磁盘占用、运行内存、初始密码位置 |
| `qd tools` | 安装常用 Linux 工具（htop、vim、git、jq、socat、net-tools、lsof、nftables） |
| `qd node` | 将本机加入数据中心群组，可选直接调用管理端 API 注册 |
| `qd update` | 更新面板程序与脚本并重启 |
| `qd self-update` | 仅更新脚本自身 |
| `qd copy` | 输出复制到其他服务器的命令 |
| `qd start` / `stop` / `restart` / `status` | 服务控制 |
| `qd reset-password <新密码>` | 重置管理员密码 |
| `qd uninstall` | 卸载（含数据目录） |

可用环境变量：`QDP_PORT`（默认 8090）、`QDP_INSTALL_DIR`（默认 `/opt/qdpanel`）、`QDP_ASSUME_YES=1`（非交互，全部取默认值）、`QDP_MIRROR`（指定安装包下载地址）、`QDP_SCRIPT_URL`（指定 `self-update` 的脚本源）。

## 配置与数据

- 数据目录：`/opt/qdpanel/data/state.json`（用户、设置、站点、转发、节点、JWT 密钥）
- 安装目录：`/opt/qdpanel`（`qdpanel-server`、`webdist/`、`qdcop.sh`、`qdpanel.log`）
- 服务单元：`/etc/systemd/system/qdpanel.service` 或 `/etc/init.d/qdpanel`

后端启动参数：

| 参数 | 环境变量 | 默认值 |
| --- | --- | --- |
| `-addr` | `QDP_ADDR` | `0.0.0.0:8090` |
| `-data` | `QDP_DATA` | `/opt/qdpanel/data` |
| `-web` | `QDP_WEB` | 可执行文件同级的 `webdist` |
| `-reset-password` | — | 重置指定管理员密码后退出 |

## 接口概览

响应统一为 `{"code":0,"data":...}`，失败为 `{"code":<状态码>,"msg":"..."}`。认证使用 `Authorization: Bearer <JWT>`，SSE 与 WebSocket 可通过 `?token=` 传递。

| 分组 | 主要接口 |
| --- | --- |
| 认证 | `POST /api/auth/login`、`GET /api/auth/me`、`POST /api/auth/password` |
| 系统 | `GET /api/system/overview`、`GET /api/system/stream`（SSE）、`GET /api/system/capabilities` |
| 容器 | `GET /api/docker/containers`、`POST /api/docker/containers/{id}/{action}`、`GET /api/docker/containers/{id}/logs` |
| 虚拟机 | `GET /api/kvm/vms`、`POST /api/kvm/vms/{name}/{action}`、`GET /api/kvm/snapshots` |
| 网络 | `GET /api/net/interfaces`、`GET/POST/DELETE /api/net/firewall/rules`、`GET/POST /api/net/forwards` |
| 组网 | `GET /api/net/mesh/providers`、`POST /api/net/mesh/{key}/{action}` |
| 站点 | `GET/POST /api/web/sites`、`POST /api/web/sites/{id}/toggle` |
| 应用 | `GET /api/apps`、`POST /api/apps/install`、`GET /api/apps/tasks/{id}` |
| 节点 | `GET/POST /api/nodes`、`POST /api/nodes/{id}/probe` |
| 终端 | `GET /api/terminal?shell=/bin/sh&token=...`（WebSocket） |

## 安全说明

- 面板需以 root 运行（管理容器、防火墙、服务等），请仅部署在受控网络中
- 默认账户为 `admin` / `password`，首次登录后必须立即修改密码，否则等同于无口令暴露
- **安全入口**：设置后所有未带前缀的请求返回 404，可显著降低扫描与暴力破解风险
- 登录连续 5 次失败锁定 5 分钟；JWT 有效期 7 天
- 密码使用 PBKDF2-HMAC-SHA256（12 万次迭代）存储
- 建议在面板前再加一层 TLS 反向代理或防火墙白名单

## 已知限制

- Web 服务仅覆盖站点与反向代理，暂未实现 DNS、域名解析、证书申请
- Docker 目前支持已有容器的管理，尚未提供容器创建向导
- 游戏服面板为界面入口与规划说明，未接真实实现
- 端口转发依赖 `iptables`，使用纯 nftables 的系统需要兼容层
- 在禁止访问 `/proc/stat`、`/sys/class/net` 的受限容器（如部分 PRoot 环境）中，CPU、网络与网卡信息会显示为不可用，面板其余功能不受影响

## AI Agent

面板内置 AI 运维助手，需在「设置 → AI Agent」配置后启用：

| 配置项 | 说明 |
| --- | --- |
| 接口地址 | OpenAI 兼容 Base URL，如 `https://api.deepseek.com/v1`、`https://api.openai.com/v1` |
| 模型 | 如 `deepseek-chat`、`gpt-4o-mini` |
| API Key | 仅保存在本机 `data/state.json`，接口返回时持续脱敏，只告知是否已配置 |
| 系统提示 | 可选，留空使用内置提示 |

可调用的只读工具：`system_overview`、`disk_usage`、`capabilities`、`list_containers`、`list_vms`、`list_sites`、`list_nodes`、`firewall_rules`。工具结果超过 4000 字符会被截断，单次对话最多 6 轮工具调用。

设计上的安全边界：

- 只提供读取能力，不提供重启容器、改配置、执行命令等写操作
- 需要改变系统状态时，模型只给出建议与面板页面位置
- 对话内容会缓存到 `data/ai-sessions.json`（最多 30 个会话），可在页面中清空或删除

## 界面与主题

默认浅色主题，顶栏右侧可一键切换深色；选择会保存到面板设置，首屏脚本在渲染前读取本地偏好，避免闪烁。

视觉上参照 1Panel / kpanel / jzpanel 的卡片化布局：侧栏分组菜单、统计卡、紧凑表格、状态徽标，颜色均由 CSS 变量驱动，两套主题共用同一组件结构。

## 云服务管理与公有云模式

「云服务管理」是独立菜单页（需专业模式 + 管理员），参照 QVMConsole 的多租户与配额思路：

- 顶部四个统计卡（账户总数 / 启用中 / 已禁用 / 已分配 vCPU）
- 筛选条：关键字、角色、状态；支持多选后批量启用/禁用，表格分页
- 角色：`user`（普通用户，可执行容器、虚拟机、站点与网络操作）、`admin`（管理员，仅在设置页维护）
- 资源池：按数据中心分组限制子账户可见节点，留空表示不限制
- 配额：vCPU / 内存(GB) / 磁盘(GB) / 实例数，`0` 表示不限制；新建、编辑子账户或行内「配额调整」均可设置
- 支持编辑角色与备注、重置密码、禁用/启用、删除；服务端按角色拦截写接口（普通用户不能修改设置与账户，禁用账户登录直接拒绝）

**管理员账户不在该页面展示**，统一在「设置 → 账户」中维护：管理员列表、重置密码、编辑备注。

**公有云模式**开关在「设置 → 专业设置」，仅当满足以下条件时显示，且必须先设置安全入口：

- 物理机：`/dev/kvm` 可用且 CPU 支持虚拟化
- 虚拟化环境：宿主机已开启嵌套虚拟化

开启后，`http://IP:端口/` 返回用户登录 / 注册入口；管理面板只能通过 `http://IP:端口/<安全入口>/` 访问。登录后只显示三块功能：修改用户名与密码、设置虚拟机操作系统与规格、管理端口转发。

### 主面板与用户面板

用户面板可以独立部署（`-mode user`），开放运维接口但隐藏账号管理、面板设置、组件安装等管理接口：

```sh
# 主面板
qdpanel-server -mode admin -addr 0.0.0.0:8090 -data /opt/qdpanel/data
# 用户面板（另一台服务器，-master 指向主面板）
qdpanel-server -mode user -master http://主面板IP:8090 \
  -addr 0.0.0.0:8091 -data /opt/qdpanel-user/data
```

**认证密钥与关联模式**：

- 主面板「云服务管理 → 认证密钥」可生成密钥（永久有效，列表只显示前缀，可删除）
- 子面板注册账户时必须填写认证密钥，服务端会调用主面板 `/api/pair/verify` 校验；登录本身不再需要密钥
- 子面板未配置 `-master` 时无法注册，会提示未关联主面板
- 安装脚本的「安装管理面板 → 4) 安装用户子面板」会要求填写主面板地址，并检查本机未安装主面板（保证不同机）

- 开启后，`http://IP:端口/` 返回子账户登录 / 注册入口；管理面板只能通过 `http://IP:端口/<安全入口>/` 访问
- 注册的账户默认为普通用户，可在「云服务管理」页调整角色、资源池与配额
- 门户提供资源概览、个人中心与角色说明，管理员可一键跳转管理面板

每个账户都有「个人中心」（顶栏用户菜单进入）：查看账户信息、角色、资源池与配额、修改密码、退出。

## 域名与 DDNS

「域名」菜单支持多家服务商：

| 服务商 | 需要填写 |
| --- | --- |
| Cloudflare | 完整域名 + API Token（Zone.DNS 编辑）；Zone ID / Record ID 可留空自动查询 |
| DNSPod / 腾讯云 | 完整域名 + 登录令牌（`ID,Token` 格式） |
| 阿里云 DNS | 完整域名 + `AccessKeyId,AccessKeySecret`（建议仅授权 AliyunDNSFullAccess 的 RAM 子账号） |
| 华为云 DNS | 完整域名 + `AccessKey,SecretKey`（Zone ID 可留空自动查询） |
| NameSilo | 完整域名 + 账号 API Key |
| 通用 Webhook | 地址支持 `{ip}` / `{domain}` 占位符，可直接对接 Lucky 等工具 |

记录启用后每 10 分钟自动同步，也可手动「立即同步全部」。公网 IP 依次从 ipify、ifconfig.me、ip.sb 获取。

## 检测更新

「设置 → 更新」可检查最新版本（优先 Gitee，失败回退 GitHub），展示版本号、发布时间与更新日志，并在服务器执行 `qd update` 完成升级。

## 虚拟化管理（KVM）

虚拟机页面参考 PVE 的操作模型，全部基于本地 `virsh` / `virt-install`，不依赖外部管理平台：

- **新建虚拟机**：名称、ISO、vCPU、内存、磁盘容量、网络、系统类型；磁盘以 qcow2 创建在 `/var/lib/libvirt/images`
- **生命周期**：启动、关机、重启、强制删除（含磁盘）
- **快照**：创建、回滚、删除，列表展示时间
- **克隆**：`virt-clone --auto-clone` 完整复制
- **磁盘扩容**：`qemu-img resize`，在线扩容后需在系统内刷新分区
- **存储池与镜像**：列出 libvirt 存储池、卷与可用 ISO

安全约束：ISO 只能从 `/var/lib/libvirt/images`、`/opt/qdpanel/iso`、`/var/lib/vz/template/iso` 选择；虚拟机名称限定字母数字与 `. _ -`；参数在服务端二次校验。

## Docker 镜像加速

「设置 → Docker 镜像」可维护镜像地址，默认预置国内源：

```
https://docker.1ms.run
https://docker.xuanyuan.me
https://docker.m.daocloud.io
https://hub.rat.dev
```

保存时写入 `/etc/docker/daemon.json` 的 `registry-mirrors`（保留其他配置，原文件备份为 `.bak`），并尝试通过 systemd / OpenRC 重启 Docker。Docker 未安装时也会写入配置，装好后即生效。

## 常见问题

**`curl: (22) The requested URL returned error: 403`**

访问的是 Gitee 私有仓库的 `raw` 或 Release 地址。改用 CDN 地址，或在 Gitee 完成账号安全设置（2FA 或绑定第三方账号）后把仓库转为公开。

**`curl: (35) Recv failure: Connection reset by peer` / `OpenSSL SSL_connect: ...`**

TLS 握手阶段就连接失败，与文件内容无关，通常是服务器访问该域名被拦截（`raw.githubusercontent.com`、`cdn.jsdelivr.net` 在国内部分网络会这样）。依次换上备选域名试试：

```sh
# 国内 Gitee
curl -fsSL https://gitee.com/Sddccce/qdpanel/raw/main/scripts/qdcop.sh | sh
# jsDelivr 备用节点
curl -fsSL https://gcore.jsdelivr.net/gh/cchehcrchehch/qdpanel@v1.3.0/scripts/qdcop.sh | sh
# 用 wget（TLS 栈不同，部分环境能过）
wget -O - https://gitee.com/Sddccce/qdpanel/raw/main/scripts/qdcop.sh | sh
```

若全部域名都不通，说明服务器出网受限，改用离线传输：从任意能上网的机器下载安装包，上传后本地执行。

```sh
# 本机
curl -fLO https://gitee.com/Sddccce/qdpanel/releases/download/v1.2.0/qdpanel-full.tar.gz
scp qdpanel-full.tar.gz root@服务器IP:/root/

# 服务器
tar -xzf qdpanel-full.tar.gz
sh qdcop.sh install
```

安装包内已包含脚本与前端，本地包存在时不会再联网下载。

**`gzip: stdin: unexpected end of file` / `tar: Child returned status 2`**

下载到的安装包不完整，通常由镜像拦截、限流或连接中断导致。1.0.2 起脚本会在解压前校验文件（大小与完整性），自动换源重试；若仍失败，可手动下载安装包后与脚本放在同一目录执行：

```sh
tar -xzf qdpanel-full.tar.gz -C /tmp/qdpkg
sh /tmp/qdpkg/qdcop.sh install
```

或在服务器上指定可用镜像：

```sh
QDP_MIRROR=https://你的镜像/qdpanel-full.tar.gz sh qdcop.sh install
```

**面板启动后访问 404**

已设置安全入口时，必须通过 `http://IP:端口/<入口>/` 访问，根路径会返回 404。入口可在「设置 → 安全入口」查看或修改。

## 许可

本项目采用 GNU Affero General Public License v3.0（AGPL-3.0），详见 [LICENSE](LICENSE)。
