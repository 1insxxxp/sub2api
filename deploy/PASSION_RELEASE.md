# Passion 现网发布手册

本文是 Passion 正式环境当前使用的发布流程。镜像构建与线上部署是两个独立阶段：GitHub Actions 只构建并上传镜像 artifact，不会自动切换线上流量。部署前核对现网、目标提交和迁移兼容性；不要照搬本仓库中标注为历史的 SSH 构建机/Compose 示例。

2026-12-19 服务器迁移后，当前生产目标为 `root@69.63.216.119`，本机使用 SSH 别名 `passion-dmit`。`38.114.93.168` 只在 DNS 过渡期间转发流量，其应用与数据库已停止；不要向该机发布、重启旧数据库或仅通过 DNS 回退。更早的 `142.252.101.47` 已不属于当前环境。新端已有生产写入，任何服务器回退均需先处理数据一致性。

服务器连接命令、本机密钥路径、主机指纹与生产数据挂载见 [服务器连接与运维](PASSION_SERVER.md)。

## 1. 提交代码并等待检查

1. 确认待发布提交已合入本地 `dev`，工作区没有未提交的发布改动，并记录完整提交号和 `backend/cmd/server/VERSION`。
2. 按发布安排推送该提交到 `origin/dev`。推送会并行触发 CI、Security Scan 和 Build deployment image；镜像工作流也支持 GitHub Actions 手动派发。
3. 在 GitHub Actions 检查与该提交对应的 CI、Security Scan、Build deployment image 均成功。镜像工作流完成后，从同一次运行下载 artifact：
   `sub2api-<版本>-<提交前9位>-linux-amd64`。
4. artifact 保留 3 天，包含镜像归档、`SHA256SUMS`、`image-id.txt` 和 `version.txt`。确认记录的版本和完整提交号与目标一致。**不要使用其他提交运行产生的 artifact。**

镜像工作流使用独立的 BuildKit GHA cache scope。首次启用或缓存未命中时仍需完整构建；后续构建的耗时和缓存命中情况以 Actions 日志为准。

## 2. 校验并传输镜像

在下载 artifact 解压后的目录里校验归档：

```sh
shasum -a 256 -c SHA256SUMS
```

在本地设置本次发布信息，并从目标提交导出同一版本的滚动部署脚本。先替换示例值，确认 artifact 与这些值匹配：

```sh
PROD_HOST="passion-dmit" # 本机 SSH 别名，指向 root@69.63.216.119
TARGET_COMMIT="替换为完整40位提交号"
TARGET_VERSION="替换为版本号"
TARGET_SHORT="替换为目标提交前9位"
ARCHIVE="sub2api-$TARGET_VERSION-$TARGET_SHORT.tar.gz"
RELEASE_DIR="/tmp/sub2api-release-$TARGET_SHORT"
IMAGE="sub2api-custom:$TARGET_VERSION-$TARGET_SHORT"
git show "$TARGET_COMMIT:deploy/rolling_deploy.py" > /tmp/rolling_deploy.py
```

把归档、校验文件、镜像 ID、版本记录和脚本传到生产服务器的临时目录。以下命令使用上一段定义的变量：

```sh
ssh "$PROD_HOST" "install -d -m 700 '$RELEASE_DIR'"
scp "$ARCHIVE" SHA256SUMS image-id.txt version.txt /tmp/rolling_deploy.py \
  "$PROD_HOST:$RELEASE_DIR/"
ssh "$PROD_HOST" "cd '$RELEASE_DIR' && sha256sum -c SHA256SUMS"
```

只有校验成功后才加载镜像并核对镜像 ID：

```sh
ssh "$PROD_HOST" "cd '$RELEASE_DIR' && gzip -dc '$ARCHIVE' | docker load"
ssh "$PROD_HOST" "docker image inspect '$IMAGE' --format '{{.Id}}'"
ssh "$PROD_HOST" "cat '$RELEASE_DIR/image-id.txt'"
```

`docker image inspect` 输出必须与 `image-id.txt` 完全一致。版本归档名以 artifact 内实际文件名为准。

## 3. 预检并滚动切换

登录生产机后，从 Nginx `location /` 中的活动路由和 Docker 发布端口对应关系识别主站、直连当前使用的容器：

```sh
ssh "$PROD_HOST"
```

在登录后的生产机 shell 中执行：

```sh
grep -nE 'proxy_pass http://127\.0\.0\.1:[0-9]+' \
  /etc/nginx/sites-enabled/sub2api.conf \
  /etc/nginx/sites-enabled/direct-passionapi.conf
docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}'
ACTIVE_CONTAINER="替换为对应活动容器名"
docker exec "$ACTIVE_CONTAINER" /app/sub2api -version
```

把主站、直连活动容器名分别填入 `ACTIVE_CONTAINER` 并各执行一次；确认两个输出的版本和提交号一致。也可以用最近一次 `/opt/sub2api-releases/<版本>-<提交前9位>/deployment-result.json` 交叉核对。不要根据某个镜像 tag 猜当前运行的版本或提交号。目标和当前提交必须不同。在生产机 shell 中设置本次目标版本、完整提交号、镜像 tag，以及当前线上版本和 9 位提交前缀：

```sh
TARGET_COMMIT="替换为完整40位提交号"
TARGET_VERSION="替换为目标版本"
TARGET_SHORT="替换为目标提交前9位"
IMAGE="sub2api-custom:$TARGET_VERSION-$TARGET_SHORT"
OLD_VERSION="替换为当前线上版本"
OLD_REV="替换为当前线上提交前9位"
RELEASE_DIR="/tmp/sub2api-release-$TARGET_SHORT"
python3 "$RELEASE_DIR/rolling_deploy.py" "$TARGET_COMMIT" \
  --version "$TARGET_VERSION" \
  --image "$IMAGE" \
  --old-version "$OLD_VERSION" \
  --old-rev "$OLD_REV" \
  --check
```

确认预检通过后，使用**完全相同的参数**移除 `--check` 执行发布。预检只读取并验证当前路由、容器和版本，不启动候选容器，也不重载 Nginx。

```sh
python3 "$RELEASE_DIR/rolling_deploy.py" "$TARGET_COMMIT" \
  --version "$TARGET_VERSION" \
  --image "$IMAGE" \
  --old-version "$OLD_VERSION" \
  --old-rev "$OLD_REV"
```

滚动脚本会读取线上 Nginx 的实际配置和活动端口，不依赖硬编码容器名或端口；用 Docker 动态分配仅监听回环地址的候选端口，并行启动主站、直连候选实例。它会核对候选容器的环境、挂载、网络、镜像提交号和健康状态，再依次切换直连、主站及状态页路由。每次切换均检查 Nginx 配置、等待新 worker，并通过本机 Nginx（域名 Host/SNI 指向本机）验证新版本及新旧前端资源；最后再通过常规域名请求检查健康状态和状态页版本。发布锁避免并发部署。

生产应用与现有 PostgreSQL/Redis 共用数据服务，部署不重建数据库容器。若本次包含数据库迁移，部署前必须完成数据库备份，并确认迁移在新旧应用并存期间兼容；不得在滚动发布中执行要求旧应用立即停止的破坏性迁移。

迁移后的旧实例可能带有固定内网 IP。确认应用通过现有网络和数据库主机名连接后，可在预检和正式执行的相同参数中都追加 `--allow-dynamic-network-addresses`。候选实例在原有网络中领取新地址，保留网络模式和网关优先级，旧实例地址、数据库和 Redis 保持不变。默认仍拒绝固定地址，带有自定义别名、链接或驱动选项的网络继续拒绝自动复制。

## 4. 验证、回退与耗时记录

只有脚本输出 `DEPLOYMENT_VERIFIED` 且公网验证通过，才视为发布成功。结果写入：

```text
/opt/sub2api-releases/<版本>-<提交前9位>/deployment-result.json
```

记录包含预检、候选启动、切流和整体耗时。Nginx 与原容器的回退备份位于脚本输出的 `/opt/backups/sub2api-release-...` 目录。切流验证失败时脚本会恢复已修改的路由；不要在脚本运行时手工改 Nginx 或删除旧实例。若进程异常中断，先检查 `/opt/sub2api-releases/.rolling-pending.json` 与对应发布记录，再按运维处置流程恢复；下一次正式运行会先处理脚本记录的未完成路由恢复。

镜像构建耗时看 GitHub Actions 的 Build deployment image job；线上候选启动、切流和总耗时看 `deployment-result.json`。两者是不同阶段，不要用切流耗时代表完整发布耗时。

发布脚本在所有路由、公网健康检查和发布记录写入成功后，会自动清理旧网关容器。它保留当前候选实例和切流前的上一版主站/直连实例，供回退和旧资源兼容；其余同时带有 `passion.release.commit` 标签且名称以 `sub2api-api-` 或 `sub2api-direct-` 开头的容器会先停止再删除。清理不会删除镜像或 `/opt/backups` 回退文件。清理失败只输出警告，不会回滚已经验证成功的路由；`--check` 预检不会执行清理。
