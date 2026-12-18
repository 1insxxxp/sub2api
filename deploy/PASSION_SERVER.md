# Passion 服务器连接与运维

本说明记录 2026-12-19 迁移后核对的服务器地址、本机连接方式及数据挂载。后续发布按 [Passion 现网发布手册](PASSION_RELEASE.md) 执行，操作前重新核对实际目标与运行状态。

## 现网地址

| 项目 | 地址或状态 |
| --- | --- |
| 生产主 IPv4 | `69.63.216.119` |
| SSH 用户和端口 | `root`，`22` |
| 本机 SSH 别名 | `passion-dmit` |
| 服务器主机名 | `passionapi` |
| 附加 IPv4 | `69.63.216.128`，本次检查未见绑定到系统网卡，暂不用于生产连接 |
| 已分配 IPv6 网段 | `2605:52c0:2:7bdf::/64` |
| 网卡实际 IPv6 | `2605:52c0:2:7bdf:be24:11ff:feb4:bd5f/64` |
| 上一台服务器 | `38.114.93.168`，本机别名 `passion-new`，迁移过渡期保留转发和备份 |
| 更早的旧服务器 | `142.252.101.47`，不再作为发布目标 |

IPv4 密钥登录已经验证。IPv6 地址来自新机网卡配置，尚未单独验证 IPv6 外网 SSH 连通性，默认继续使用主 IPv4。

## 本机连接

在这台 Mac 的终端执行以下命令即可连接新服务器。

```sh
ssh passion-dmit
```

本机 SSH 配置位于 `~/.ssh/config`，别名使用的关键字段如下。

```sshconfig
Host passion-dmit
    HostName 69.63.216.119
    User root
    Port 22
    IdentityFile ~/.ssh/passion-dmit
    IdentitiesOnly yes
```

实际私钥位于 `/Users/alien/.ssh/passion-dmit`，服务器已有对应公钥授权，当前 Mac 已验证可通过密钥登录。私钥只保存在本机，不提交 Git，不粘贴到文档或聊天中。此处不保存服务器密码、密钥内容或数据库凭据。

需要绕过别名并明确使用 IPv4 直连时，执行以下命令。连接超时与保活参数只作用于这次 SSH 会话。

```sh
ssh -4 -p 22 -i ~/.ssh/passion-dmit \
  -o IdentitiesOnly=yes \
  -o ProxyCommand=none -o ProxyJump=none \
  -o ConnectTimeout=12 \
  -o ServerAliveInterval=10 -o ServerAliveCountMax=3 \
  root@69.63.216.119
```

## 主机身份

新服务器的 ED25519 主机公钥 SHA-256 指纹已通过现有 SSH 连接核对。

```text
SHA256:8F/vaUimDFBEawQpP70d0za+q2Dd/t+wQb/+sRfXRd8
```

首次连接时可对照此指纹。以后遇到主机密钥变化警告，先核实目标服务器和是否重装，再处理本机 known_hosts；不通过关闭主机密钥检查来跳过警告。

## 常用只读检查

以下命令在本机终端执行，不重启或修改线上服务。

```sh
ssh passion-dmit 'hostname'
ssh passion-dmit 'docker ps --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"'
ssh passion-dmit 'free -h'
ssh passion-dmit 'df -h /'
ssh passion-dmit 'nginx -t'
ssh passion-dmit 'curl -fsS --max-time 15 --resolve api.passionapi.com:443:127.0.0.1 https://api.passionapi.com/health'
```

最后一条通过新机本地 Nginx 检查主站，仍校验域名及 TLS。健康接口正常时返回 `{"status":"ok"}`。检查具体应用日志或容器参数前，先根据 `docker ps` 和活动 Nginx 路由确认当前容器，避免硬编码历史名称和端口。

## 生产数据挂载

以下为本次从 `docker inspect` 核对的宿主机挂载目录。目录名保留迁移时的命名，目前承载生产数据，不能当作迁移垃圾清理。

| 数据容器 | 宿主机挂载目录 |
| --- | --- |
| `sub2api-postgres` | `/opt/migration-replicas/sub2api-postgres` |
| `new-api-postgres` | `/opt/migration-replicas/new-api-postgres` |
| `dujiao-card-db` | `/opt/migration-replicas/dujiao-card-db` |
| `sub2api-redis` | `/opt/migration-replicas/sub2api-redis` |
| `new-api-redis` | `/opt/migration-replicas/new-api-redis` |
| `dujiao-card-redis` | `/opt/migration-replicas/dujiao-card-redis` |

PostgreSQL 的上述目录挂载到容器 `/var/lib/postgresql/data`，Redis 挂载到 `/data`。表格列出数据目录的绑定挂载，其他挂载及实际 PGDATA 仍以容器参数为准。后续应用发布沿用既有数据库与 Redis，不用历史 Compose 配置重建它们，不执行删除数据卷的清理。

新旧两机受保护目录 `/root/passion-migration-20261218` 保存迁移凭据、配置清单和验证结果，其中含敏感运维数据。最新独立备份位于新机该目录下的 `independent-backup-20261218T191739Z`，不复制这些敏感文件到仓库。

## 迁移边界

- 新机三套 PostgreSQL 和三套 Redis 已承担生产写入。旧机应用与数据容器已停用并关闭自动重启，Nginx 在 DNS 过渡期间转发到新机。
- 后续部署默认连接 `passion-dmit`。`passion-new` 用于旧机过渡维护，不向其发布或恢复旧库写入。
- 新机已有迁移后的新增数据，回退前需处理数据一致性，不能只切回旧 IP 或启动旧库。
- 迁移时运行版本为 `0.2.30`、提交 `ea5fd687f`。这是一条迁移快照，后续发布以实际容器版本及发布结果为准。
- 本机开发仍使用 `/Users/alien/Documents/sub2` 的 `dev`、外接卷上的本地数据库和专用端口，不将开发连接改为生产数据库。
