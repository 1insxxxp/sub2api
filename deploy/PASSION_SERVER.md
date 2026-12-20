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

## 2026-12-20 重启故障恢复

- 本次恢复继续运行 `0.2.30`、提交 `d1376a65aac90b08429316245060f81331ed09e4`。主站容器为 `sub2api-api-0.2.30-d1376a65a-c5cf8a`，直连为 `sub2api-direct-0.2.30-d1376a65a-c5cf8a`，恢复时回环端口分别为 `32771`、`32769`。端口以实际 Docker 状态为准，发布记录中的端口是当时快照。
- 重启后动态端口变化使 Nginx 转到了其他版本，固定内网地址也被动态分配的应用占用，导致 Redis、New API、卡站和模型截图服务启动失败。保留容器及挂载，调整了冲突的网络地址并恢复路由。
- Sub2 Redis 在应用网络中调整为 `172.19.0.50`。New API、卡站、截图服务在 `migration-ingress` 分别调整为 `172.30.250.50`、`.51`、`.52`，截图服务在应用网络中为 `172.19.0.51`。应用继续通过容器名连接数据服务。
- 三套 Redis 的配置保存了 `loadmodule`，而当前镜像入口也自动添加这些模块，重复加载会导致启动退出。本次仅从三份 `redis.conf` 去掉重复指令，保留镜像自动加载、密码和持久化配置，未删除数据或重建数据容器。后续执行 Redis `CONFIG REWRITE` 或更换镜像入口时需重新核对模块配置。
- Nginx 启动前核对脚本为 `deploy/reconcile_gateway_ports.py`，服务器安装到 `/usr/local/lib/passion/reconcile_gateway_ports.py`，对应 drop-in 为 `/etc/systemd/system/nginx.service.d/20-passion-gateway-ports.conf`。脚本按最新成功发布记录验证容器名、提交、健康状态及实际回环端口，原子更新三个入口的转发配置并执行 `nginx -t`。脚本复用发布锁，不会启动或停止容器，也不会重载正在运行的 Nginx。未完成发布记录存在时拒绝自动修改，超时失败保留原配置并允许 Nginx 继续启动，避免阻断同机其他站点。
- 手工只读核对可执行 `ssh passion-dmit 'python3 /usr/local/lib/passion/reconcile_gateway_ports.py --check'`。脚本修复配置后若需让已运行的 Nginx 生效，应先 `nginx -t` 再平滑重载。不要为验证启动保护再次重启生产服务器。
- 恢复前的容器参数和 Nginx 配置位于 `/opt/backups/passion-incident-20261220T142614Z`，Redis 配置位于 `/opt/backups/passion-redis-startup-20261220T142921Z`。备份包含敏感数据，仅保留在服务器。
- 重启前整机失联的起因仍需继续调查。此前内核日志未检出 OOM 或磁盘错误，不能由本次启动故障断言之前发生了内存耗尽。历史应用容器本次继续保留，未实施清理或数据库回退。
- 本机开发仍使用 `/Users/alien/Documents/sub2` 的 `dev`、外接卷上的本地数据库和专用端口，不将开发连接改为生产数据库。
