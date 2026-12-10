# 安装与运维

## 支持范围

| 项目 | 说明 |
| --- | --- |
| 初始化系统 | systemd、OpenRC；两者都没有时以 nohup 后台运行 |
| 架构 | AMD64、ARM64（其他架构未验证） |
| 系统 | Debian / Ubuntu、RHEL 系（Rocky / Alma / CentOS Stream / Fedora）、Arch、openSUSE、Alpine |
| 运行依赖 | 仅需 `curl` 与 `tar`；面板本体为单文件二进制 |

## 安装前预检

```sh
sh qdcop.sh            # 菜单 3 → 5
```

检查项：root 权限、发行版、架构、内核、包管理器、init 系统、根分区可用空间（≥1GB）、内存（建议 ≥512MB）、面板端口是否被占用。

`QDP_PORT` 可指定端口，`QDP_INSTALL_DIR` 可指定安装目录（默认 `/opt/qdpanel`）。

## 安装方式

```sh
curl -fsSL https://gitee.com/Sddccce/qdpanel/raw/main/scripts/qdcop.sh -o /tmp/qdcop.sh
sh /tmp/qdcop.sh          # 菜单 3 → 1 完整面板
```

非交互：

```sh
QDP_ASSUME_YES=1 QDP_COMPONENTS="0 4" sh /tmp/qdcop.sh install
```

组件编号：`0` 面板本体、`4` Nginx、`5` Docker、`6` KVM、`7` LXC 等，以菜单实际显示为准。

### 下载源与校验

脚本按 `QDP_MIRROR` → Gitee Release → jsDelivr → gcore → GitHub Release 顺序尝试。每个源下载后：

1. 校验文件存在、可读、大小 ≥1MB、`tar -tzf` 可解压
2. 若同目录存在 `SHA256SUMS`，校验 `qdpanel-full.tar.gz` 的哈希

任一环节失败即丢弃该源并切换下一个。本地残包会被自动清理后重新下载。

Docker 安装使用国内镜像源（阿里云），并写入 `/etc/docker/daemon.json` 镜像加速；`QDP_DOCKER_MIRROR` 可覆盖 Docker CE 源。

## 更新

- 脚本自身：菜单 `0.0 更新脚本`，会同时替换 `$0` 与 `/opt/qdpanel/qdcop.sh`
- 面板本体：菜单 `3 → 1` 重装，或 `sh qdcop.sh update`
- 面板内「设置 → 检测更新」会比对 Gitee / GitHub 最新版本

## 卸载

```sh
sh qdcop.sh            # 菜单 6
```

二次确认后可选择保留数据目录（`/opt/qdpanel/data`，含账户、配置、监控历史）。卸载会停止并移除服务、`qd` 命令与程序文件。

## 面板地址

安装完成与 `qd info` 会输出：

- 公网地址（能取到公网 IP 且与内网不同时）
- 内网地址（默认路由源地址，自动排除 docker / br- / veth / virbr 虚拟网卡）

设置了安全入口时地址自动带上入口前缀。
