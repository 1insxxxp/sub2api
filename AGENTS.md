# Sub2API 开发说明

## UI 设计约定

### Passion UI 全站设计规则（2026-12-22，取代旧视觉基准）

- 后续 UI 整改以高级、专业、克制为准：明确主次，统一同级字段的间距和对齐线，数字使用等宽数字，状态不能只靠颜色区分。桌面与移动端均核对浅深主题的可读性、长文本、空值和操作热区，避免溢出、错位或遮挡。
- 后续所有 UI 任务（新建、修改、重构，含用户端、管理员、公开入口、独立状态站和浮层）统一执行 [Passion UI](docs/design/README.md)。先读规则和 [组件登记表](docs/design/catalog.json)，从 [公共入口](frontend/src/components/passion/index.ts) 复用已实现组件。旧页面仅供核对功能、字段和兼容行为。2026-09-19 的密钥页、分组卡片等视觉约定已废止。
- 实施前阅读 [全站品牌与页面基准](docs/design/brand-language.md)、[公共交互](docs/design/interaction.md)、涉及的 [逐组件详细规范](docs/design/specs/README.md)、[图像和动效](docs/design/assets-motion.md)、[主题规则](docs/design/themes.md) 和 [页面流程](docs/design/patterns.md)，再按 [实际差异](docs/design/implementation-gaps.md) 核对源码能力。详细规范 1.3.0 为目标，0.4.0 预览实现仅覆盖部分组件。按 [测试矩阵](docs/design/test-matrix.md) 与 [交付规则](docs/design/handoff.md) 记录验证和未覆盖项。
- 后续界面沿用用户确认的首页风格。采用纸白与黑色画布、Geist 与中文系统字体、中性高对比主操作、细线和留白。四套色盘用于强调，业务状态色独立保留。使用 `--p-*` 语义变量与公开变体，按范围逐页迁移，缺少能力先更新组件契约、实现、样板与测试。规划项不能当成已有导出。例外记录在 [决策表](docs/design/decisions.md)。
- [营销首页规范](docs/design/marketing-home.md)定义首页专用构图和网关 P 光照。登录、注册和网站图标共用 P 轮廓，保留管理员上传标识和站点自定义入口。首页、登录、注册均不挂载悬浮助手。工作台和认证页保留各自的业务布局。
- 按任务范围接入，保留业务字段、权限、计费、接口和提交语义，不批量改动无关页面。实施前查看[页面迁移台账](docs/design/page-migrations.md)，同步路由及单元登记。交付前在 `frontend` 执行 `pnpm check:ui` 和相关测试，核对 PC、平板、移动 H5、浅深色、键盘与触控，注明验证范围。组件库和页面迁移分别登记。后台共享框架已接入 Passion UI，其他页面内部不能据此视为已迁移。

### 未迁移页面的兼容边界

- `frontend/src/styles/user-workspace.css` 只服务已有 `user-workspace` 页面，`workspace-tokens.css` 只保留兼容。不要全局覆盖旧组件。保持后台表格信息密度、状态含义与业务操作。
- 管理路由通过 `App.vue` 单独启用 `admin-console-theme`，样式集中在 `frontend/src/styles/admin-workspace.css`，包括传送到 body 的菜单；离开管理路由后移除此标识，避免影响用户页。
- 通过外观上下文让后台 `BaseDialog` 默认使用中性样式、`Pagination` 默认使用紧凑样式，显式传入的外观参数优先。不要为视觉统一改动接口、权限、计费或提交逻辑。
- 首批实际布局重构覆盖管理员仪表盘、账号、用户、分组以及独立的“管理员页面”工作台五页；其他后台页面目前仅统一了基础样式，不视为已完成逐页重构。
- “管理员页面”工作台沿用紧凑页签，页面内不重复显示余额栏，保留转赠余额校验；返利设置、日历与历史记录采用无外框分区，转赠表单和生成结果作为功能工具保留统一材质；移动端历史记录的复制、删除使用 44px 图标按钮，不扩展为整行按钮。
- 列表页使用 `AdminListToolbar.vue` 分离搜索、主要操作和筛选，H5 默认收起筛选并显示已选条件数量。`DataTable` 的 `mobileLayout` 为显式接入：复用原单元格插槽展示身份、状态和核心数据，其余可见字段放入原生详情展开区，复选框和操作保持常显；未接入页面不改变原布局。

### 轻量操作菜单

- 少量快捷操作使用锚定菜单，宽度适应内容和视口，采用 Passion UI 浮层规则。
- 动效保持短促克制，使用轻微淡入和位移，并尊重系统减少动态效果的设置。
- 轻量菜单不添加大标题区、独立关闭按钮、整屏遮罩或大面积彩色渐变；支持再次点击触发按钮、点击外部、Esc、Tab 收起，并正确处理键盘焦点与滚动定位。
- 表单、复杂设置、确认操作按实际需要保留对话框；在逐页重构时采用本约定，不进行全站批量替换。移动端按网页 H5 设计，保持现有业务功能与接口，尽量减少与上游代码的冲突。

### 本地开发启动链路（2026-11-29 核对）

- 日常本地运行使用主工作副本 `/Users/alien/Documents/sub2` 的 `dev`。其他对话的 worktree 完成并验证后先合入此分支，再从此目录构建和启动。启动前核对分支与提交。
- 启动链路为浏览器 `http://127.0.0.1:3000/` → 主目录 `frontend` 的 Vite → `http://127.0.0.1:8081` 后端 → 本机 PostgreSQL 与 Redis。前端设置 `VITE_DEV_PROXY_TARGET=http://127.0.0.1:8081`，端口 3000 使用 `--strictPort`，避免自动换端口。
- 环境变量加载自 `/Users/alien/Documents/sub2/.local-dev/env-restored`，只在本机读取，不输出或提交凭据。`DATA_DIR=/Volumes/Sub2LocalData/runtime/data`，配置文件位于其下 `config.yaml`。先确认外接卷 `Sub2LocalData` 已挂载，不在挂载缺失时创建替代空目录或新数据库。
- PostgreSQL 使用本机 PostgreSQL 18，地址 `127.0.0.1:55429`，数据目录 `/Volumes/Sub2LocalData/postgres/data`。工具为 `/opt/homebrew/opt/postgresql@18/bin/pg_isready`、`pg_ctl`，已有启动脚本中的日志为 `/Volumes/Sub2LocalData/runtime/postgres.log`，socket 目录为 `/Volumes/Sub2LocalData/runtime/pgsocket`。数据库名与凭据从本机环境文件读取。
- Redis 地址 `127.0.0.1:56331`。已有启动脚本使用工作目录 `/Volumes/Sub2LocalData/runtime/redis`、PID 文件 `redis.pid`，日志位于 `/Volumes/Sub2LocalData/runtime/logs/redis.log`。启动前先执行本地 ping 检查，复用现有实例。
- 本机另有 5432/6379 实例，Sub2 本地运行必须按上述专用端口连接。连接生产数据库、运行同步恢复、切换数据目录须另有明确任务授权。
- 默认快速启动入口：`cd /Users/alien/Documents/sub2 && python3 deploy/local_dev.py start`。先复用本机既有 PostgreSQL/Redis，再按需构建并启动前后端；前端保持 Vite 热更新，不要求先打生产包。`python3 deploy/local_dev.py status` 查看四个端口的监听 PID；此命令只报告监听情况，不替代 HTTP 健康检查。
- 后端使用 `.local-dev/server-dev-fast`，构建指纹在 `.local-dev/fast-build.json`，运行配置指纹在 `.local-dev/fast-runtime.json`。启动器按后端工作区的实际文件内容和 Go 编译环境判断是否重建。只修改前端、只修改 Go 测试文件，或仅提交已构建过的相同源码时，复用现有二进制。重建使用 `go build -p 2` 和 Go 缓存，快速启动的二进制通过 `-ldflags "-s -w"` 省去调试符号，并单独记录 Go 构建耗时。构建失败不停止原服务，环境/配置指纹仅保存哈希，不保存明文凭据。
- `python3 deploy/local_dev.py start --restart` 可强制重启本项目的前后端，保留数据库、Redis和构建缓存。启动器会核对监听进程的工作目录及命令/二进制路径；相对二进制路径按进程 cwd 解析。遇到其他项目占用 3000/8081 时退出，不自动杀进程。启动锁防止同一主目录重复启动。
- 快速启动器仅为前端子进程设置 `VITE_DEV_SKIP_TYPECHECKER=true`，开发模式跳过 Vite 的后台全量 `vue-tsc`，降低启动负担；普通开发不设置此开关则保持原行为，生产构建即使设置此开关也不跳过。提交前仍需按检查规则在 `frontend` 执行 `pnpm typecheck`；本地启动健康不代表全量类型检查通过。
- 快速启动日志为 `.local-dev/logs/backend-fast.log`、`frontend-fast.log`，PID 记录为 `.local-dev/backend-current.pid` 与 `frontend-current.pid`；前端 PID 文件可能记录 pnpm 父进程，以实际监听和进程身份核验为准。启动器对健康接口最多等待 90 秒，超时需排查日志。
- 2026-11-29 主目录 dev 实测（数据库/Redis 已运行，已有 Go 构建缓存）：首次按需 Go 编译与启动 16.77 秒；启用快速前端模式后，缓存下强制重启两次为 1.45 / 1.24 秒，复用健康进程为 0.23 秒。后端 `/health`、首页及前端代理 `/api/v1/settings/public` 均为 HTTP 200；这是本机本次结果，不是无缓存安装或浏览器所有页面加载耗时保证。
- `.local-dev/start-latest.sh`、`start-current.sh` 及 `server-integrated-new` 属于历史入口/二进制，不再作为默认启动方式；需要使用时先核对源码版本和端口归属。
- 本机 LaunchAgent 仍有指向 `/Users/alien/Workspace/sub2-local-dev` 的旧配置，使用前先核对并修正目标目录，不直接以其为当前启动入口。本条记录不修改 LaunchAgent。
- 启动后同时验证后端 `http://127.0.0.1:8081/health`、前端首页，以及经前端代理的 `/api/v1/settings/public`，确认实际运行主目录最新代码。
- Vite 依赖缓存固定在每个工作副本自己的 `frontend/.vite`，该目录已被 Git 忽略。主目录和 worktree 可以共享 `node_modules`，但不能共用其中的 `.vite` 预构建缓存。多个 Vite 实例共用缓存会产生不同依赖哈希，重复加载 Vue 运行时，出现 `RouterView` 的 `__vrv_devtools` 异常和整页白屏。遇到类似问题时核对各实例的缓存路径，并在修正配置后重启对应前端实例。
- Vite 配置源文件为 `frontend/vite.config.ts`。`tsconfig.node.json` 仅输出声明，避免生成同名 JavaScript 并被 Vite 优先加载。旧工作副本若有编译生成的 `vite.config.js`，先核对并备份后清理该产物，不能删除手写配置。开发代理使用 `/setup/` 匹配安装 API，保留 `/setup` 页面路由。

## 开发收尾与部署执行（2026-11-30 用户确认）

- 每个对话完成新需求或 Bug 修复并验证通过后，都必须将本次改动合入主工作副本 `/Users/alien/Documents/sub2` 的本地 `dev`，核对整合结果后等待部署。收尾时报告提交号、验证结果和是否已合入本地 `dev`。
- 合并时保留其他对话的功能及未提交修改，解决冲突后验证。合入本地 `dev` 属于开发收尾步骤；推送和生产部署按用户的发布指令执行。
- 每次发布严格执行本文规定的分支同步、检查门禁、独立构建环境、镜像校验、现网预检、备份、滚动切换和上线验证流程。部署前核对当前有效流程及实际服务器、路由和运行提交。
- 流程受阻时说明具体阻塞及拟调整步骤，取得本次明确确认后再调整。历史发布中的例外授权仅用于当次发布，后续发布重新按规定流程执行。

## 版本管理策略

### 版本号规则

应用版本号与实际已合入的上游官方版本一致，不追加第四段定制版本号。

- 上游基线为 `v0.2.4` 时，`backend/cmd/server/VERSION` 和页面均显示 `0.2.4`。
- 定制修复、重复部署保留该版本号，通过 Git 提交号和唯一镜像标签区分构建。
- 仅拉取新上游版本不代表已合入；必须实际合并并验证后才更新官方版本号。
- 不创建或覆盖上游官方标签，不再创建第四段版本标签。构建时明确传入 `VERSION` 与 `COMMIT`。

### 多对话并行开发约定

- 多个对话同时开发时，各自在独立分支和 Git worktree 中完成需求，避免互相覆盖。
- 每次需求或 Bug 修复完成并验证通过后，统一合入主工作副本的本地 `dev`，核对整合结果后等待用户安排部署。
- 新对话或同一对话中的新需求不强制新建分支；可以继续使用适合当前任务的既有分支和 worktree。
- 合并时保留其他对话的功能与未提交修改，遇到冲突逐项核对。

### 分支策略

| 分支 | 说明 |
|------|------|
| `dev` | 本地开发集成分支，每次需求和 Bug 修复完成后合入，验证后等待部署 |
| `main` | 我们的主分支，包含所有定制功能 |
| `release/custom-X.Y.Z` | 基于官方 `vX.Y.Z` 的发布分支 |
| `upstream/main` | 上游官方仓库 |

---

## 发布流程（基于新官方版本）

当官方发布新版本（如 `v0.1.69`）时：

### 1. 同步上游并创建发布分支

```bash
# 获取上游最新代码
git fetch upstream --tags

# 基于官方标签创建新的发布分支
git checkout v0.1.69 -b release/custom-0.1.69

# 合并我们的 main 分支（包含所有定制功能）
git merge main --no-edit

# 解决可能的冲突后继续
```

### 2. 对齐上游版本号并推送

```bash
# 更新版本号文件
echo "0.1.69" > backend/cmd/server/VERSION
git add backend/cmd/server/VERSION
git commit -m "chore: align version with upstream 0.1.69"

# 推送分支，保留上游原始标签
git push origin release/custom-0.1.69
```

### 3. 更新 main 分支

```bash
# 将发布分支合并回 main，保持 main 包含最新定制功能
git checkout main
git merge release/custom-0.1.69
git push origin main
```

---

## 热修复发布（在现有版本上修复）

当需要在当前版本上发布修复时：

```bash
# 在当前发布分支上修复
git checkout release/custom-0.1.68
# ... 进行修复 ...
git commit -m "fix: 修复描述"

# 保持 VERSION 为上游版本 0.1.68，使用提交号标识本次修复
git push origin release/custom-0.1.68

# 同步修复到 main
git checkout main
git cherry-pick <fix-commit-hash>
git push origin main
```

---

## 服务器部署流程

### Passion 现网迁移（2026-12-19）

- 当前生产服务器为 `root@69.63.216.119`，本机 SSH 别名为 `passion-dmit`。发布前仍需读取实际 Nginx 路由、容器参数及运行提交。
- 本机连接使用 `ssh passion-dmit`，私钥路径为 `~/.ssh/passion-dmit`，SSH 端口为 `22`。完整连接命令、主机指纹、IPv6 与数据挂载见 [`deploy/PASSION_SERVER.md`](deploy/PASSION_SERVER.md)，不在仓库记录密码或私钥内容。
- `38.114.93.168`（本机别名 `passion-new`）已退为 DNS 缓存过渡期的转发入口。其 37 个应用与数据容器均已停止，重启策略为 `no`；只保留 Nginx 转发和备份，不向该机发布、不恢复旧数据库写入。`142.252.101.47` 为更早的旧服务器，不能作为当前发布目标。
- 新服务器三套 PostgreSQL 和三套 Redis 已提升为唯一写入端。新端已有生产写入，回退不能只改 DNS 或启动旧数据库；必须先处理新端写入并重新制定数据回退方案。
- 本次迁移保持应用 `0.2.30`、运行提交 `ea5fd687f`，不代表本地 `dev` 后续提交已发布。现有数据库挂载按 `docker inspect` 核对，不套用历史 Compose 目录或重建数据容器。
- 服务器迁移凭据与验证结果位于两机受保护目录 `/root/passion-migration-20261218`。本机汇总为 `/Users/alien/Documents/sub2/.local-dev/reports/migration-preparation-20261219.md`，其中开头的迁移完成记录覆盖后面的准备阶段历史内容。
- 以下 2026-09-17 及更早服务器地址、端口、容器和备份目录仅作历史参考；本节当前现网记录与实际检查结果优先。

### Passion 现网核对（2026-09-17）

Passion 当前完整发布步骤见 [`deploy/PASSION_RELEASE.md`](deploy/PASSION_RELEASE.md)。本节保留现网拓扑、历史发布记录和风险提示；后文旧 SSH 构建机及 Docker Compose 步骤仅作历史参考，不能用于 Passion 当前发布。

- 本节记录 2026-09-17 的旧环境，当时服务器为 `root@142.252.101.47`，入口为 `api.passionapi.com` 和 `direct.passionapi.com`。当前服务器地址见上方现网迁移记录。
- 两个入口由独立应用容器承载，通过 `/etc/nginx/sites-enabled/sub2api.conf` 和 `direct-passionapi.conf` 切换端口；部署前读取实际配置，不硬编码历史容器名。
- 当前运行数据目录为 `/opt/sub2api-custom-prod/deploy/data`，PostgreSQL/Redis 容器为 `sub2api-postgres`、`sub2api-redis`。更新应用时保留其环境变量、挂载与网络，不重建数据库容器。
- 现网分组排序同步补丁要求公共快照保留 `sort_order` 字段。全量更新前必须核对线上补丁，避免回退未同步到 Git 的修复。
- 下文的 `us-asaki-root`、`clicodeplus` 与 `/root/sub2api` 属于旧环境流程；本机未配置这两个 SSH 别名，不能将代理分配的 `198.18.*` 虚拟地址当成真实服务器地址。
- 旧 SSH 构建机不可用时，可使用本仓库 GitHub Actions 的 `ubuntu-latest` 作为独立构建环境；生产服务器只加载、运行镜像。按实际提交检出源码，使用仓库 `Dockerfile` 并显式传入 `VERSION`、`COMMIT`，将镜像与 SHA-256 校验文件作为 Actions artifact 下载、传输。
- 2026-09-17 发布源码为 `3a9152af00868c4e4de519ebb4b53b3f5605a185`，镜像为 `sub2api-custom:0.2.5-3a9152af0`。独立构建流程位于 `codex/build-0.2.5-3a9152af0` 分支的 `.github/workflows/deployment-image.yml`，构建记录为 Actions run `35172334069`；不要通过旧 `release.yml` 替代此流程，以免创建官方版本标签或发送发布通知。
- 本次发布文件位于 `/opt/sub2api-releases/0.2.5-3a9152af0`，源码位于 `/opt/sub2api-builds/deploy-20260917-3a9152af0`，回退备份位于 `/opt/backups/sub2api-tag-20260917-3a9152af0`。Nginx 平滑重载返回后需等待新页面资源实际生效，再验证健康状态和新旧静态资源；保留原应用容器用于资源回退。

### 图生图参考图预览配置修复（2026-09-19）

- 线上 `config.yaml` 的自定义 CSP 缺少 `img-src blob:`，导致 Image Studio 使用 `URL.createObjectURL` 的参考图缩略图被浏览器拦截。已在 `/opt/sub2api-custom-prod/deploy/data/config.yaml` 的 `img-src` 中补上 `blob:`。
- 本次为配置修复，应用镜像仍为 `sub2api-custom:0.2.6-0597f9c1b`。当前入口实例为 `sub2api-api-026-image-preview-20260919`（`127.0.0.1:18192`）和 `sub2api-direct-026-image-preview-20260919`（`127.0.0.1:18193`）；环境变量、挂载与网络沿用对应原实例。
- Nginx 两个入口已平滑切换，原 `sub2api-api-026-0597f9c1b`（18190）和 `sub2api-direct-026-0597f9c1b`（18191）保留供回退。部署前仍须读取实际路由，不硬编码上述端口。
- 配置、Nginx 路由和原容器参数备份位于 `/opt/backups/sub2api-image-preview-20260919`。目录含敏感配置，只供服务器运维使用；回退前核对是否有后续配置变更。
- 仓库安全头中间件已补充旧 CSP 的兼容逻辑和回归测试，尚未随新镜像发布；后续发布按正常 CI 门禁执行。

### 支付异常来源封禁（2026-10-17）

- 关联异常账号通过用户管理 API 停用，余额和订单证据保留；认证 IP 黑名单采用追加精确 IP 的方式，保留原有规则和自动封禁配置。
- `api.passionapi.com` 与 `direct.passionapi.com` 的 Nginx server 块均增加了标记为 `Payment abuse containment 2026-10-17` 的精确来源拦截。后续更新或重建入口配置时须保留，不能仅依赖认证入口黑名单。
- 配置备份和验证结果位于 `/opt/backups/sub2api-payment-abuse-20261017`，目录含敏感运维数据，只保留在服务器。已验证正常健康检查为 200，模拟命中封禁来源为 403；未重启应用或数据库。

### 历史流程：SSH 构建机与 Docker Compose（Passion 不适用）

> 以下 SSH 别名、旧构建机、`release/custom-*` 分支、`docker compose up` 和首次部署步骤是历史流程，不能用于 Passion 当前正式环境。当前操作请按 [`deploy/PASSION_RELEASE.md`](deploy/PASSION_RELEASE.md) 执行。Beta 等独立环境的专属说明仍以对应小节为准。

#### 前置条件

- 本地已配置 SSH 别名 `clicodeplus` 连接到生产服务器（运行服务）
- 本地已配置 SSH 别名 `us-asaki-root` 连接到构建服务器（拉取代码、构建镜像）
- 生产服务器部署目录：`/root/sub2api`（正式）、`/root/sub2api-beta`（测试）、`/root/sub2api-star`（Star）
- 生产服务器使用 Docker Compose 部署
- **镜像统一在构建服务器上构建**，避免生产服务器因编译占用 CPU/内存影响线上服务

### 服务器角色说明

| 服务器 | SSH 别名 | 职责 |
|--------|----------|------|
| 构建服务器 | `us-asaki-root` | 拉取代码、`docker build` 构建镜像 |
| 生产服务器 | `clicodeplus` | 加载镜像、运行服务、部署验证 |
| 数据库服务器 | `db-clicodeplus` | PostgreSQL 16 + Redis 7，所有环境共用 |

> 数据库服务器运维手册：`db-clicodeplus:/root/README.md`

### 部署环境说明

| 环境 | 目录（生产服务器） | 端口 | 数据库 | Redis DB | 容器名 |
|------|------|------|--------|----------|--------|
| 正式 | `/root/sub2api` | 8080 | `sub2api` | 0 | `sub2api` |
| Beta | `/root/sub2api-beta` | 8084 | `beta` | 2 | `sub2api-beta` |
| OpenAI | `/root/sub2api-openai` | 8083 | `openai` | 3 | `sub2api-openai` |
| Star | `/root/sub2api-star` | 8086 | `star` | 4 | `sub2api-star` |

### 外部数据库与 Redis

所有环境（正式、Beta、OpenAI、Star）共用 `db.clicodeplus.com` 上的 **PostgreSQL 16** 和 **Redis 7**，不使用容器内数据库或 Redis。

**PostgreSQL**（端口 5432，TLS 加密，scram-sha-256 认证）：

| 环境 | 用户名 | 数据库 |
|------|--------|--------|
| 正式 | `sub2api` | `sub2api` |
| Beta | `beta` | `beta` |
| OpenAI | `openai` | `openai` |
| Star | `star` | `star` |

**Redis**（端口 6379，密码认证）：

| 环境 | DB |
|------|-----|
| 正式 | 0 |
| Beta | 2 |
| OpenAI | 3 |
| Star | 4 |

**配置方式**：
- 数据库通过 `.env` 中的 `DATABASE_HOST`、`DATABASE_SSLMODE`、`POSTGRES_USER`、`POSTGRES_PASSWORD`、`POSTGRES_DB` 配置
- Redis 通过 `docker-compose.override.yml` 覆盖 `REDIS_HOST`（因主 compose 文件硬编码为 `redis`），密码通过 `.env` 中的 `REDIS_PASSWORD` 配置
- 各环境的 `docker-compose.override.yml` 已通过 `depends_on: !reset {}` 和 `redis: profiles: [disabled]` 去掉了对容器 Redis 的依赖

#### 数据库操作命令

通过 SSH 在服务器上执行数据库操作：

```bash
# 正式环境 - 查询迁移记录
ssh clicodeplus "source /root/sub2api/deploy/.env && PGPASSWORD=\"\$POSTGRES_PASSWORD\" psql -h \$DATABASE_HOST -U \$POSTGRES_USER -d \$POSTGRES_DB -c 'SELECT * FROM schema_migrations ORDER BY applied_at DESC LIMIT 5;'"

# Beta 环境 - 查询迁移记录
ssh clicodeplus "source /root/sub2api-beta/deploy/.env && PGPASSWORD=\"\$POSTGRES_PASSWORD\" psql -h \$DATABASE_HOST -U \$POSTGRES_USER -d \$POSTGRES_DB -c 'SELECT * FROM schema_migrations ORDER BY applied_at DESC LIMIT 5;'"

# Beta 环境 - 清除指定迁移记录（重新执行迁移）
ssh clicodeplus "source /root/sub2api-beta/deploy/.env && PGPASSWORD=\"\$POSTGRES_PASSWORD\" psql -h \$DATABASE_HOST -U \$POSTGRES_USER -d \$POSTGRES_DB -c \"DELETE FROM schema_migrations WHERE filename LIKE '%049%';\""

# Beta 环境 - 更新账号数据
ssh clicodeplus "source /root/sub2api-beta/deploy/.env && PGPASSWORD=\"\$POSTGRES_PASSWORD\" psql -h \$DATABASE_HOST -U \$POSTGRES_USER -d \$POSTGRES_DB -c \"UPDATE accounts SET credentials = credentials - 'model_mapping' WHERE platform = 'antigravity';\""
```

> **注意**：使用 `source .env` 加载环境变量，避免在命令行中暴露密码。

### 部署步骤

**重要：应用版本必须与已合入的上游版本一致；每次部署用提交号区分构建，不递增第四段！**

#### 0. 核对上游版本并推送（本地操作）

每次部署前，核对上游基线与版本文件并确保推送成功：

```bash
# 查看当前版本号
cat backend/cmd/server/VERSION
# 例如已合入上游 v0.1.69，文件应为 0.1.69；定制修复不改版本
# 记录本次实际提交，构建镜像时作为 COMMIT 传入
git rev-parse HEAD
git push origin release/custom-0.1.69

# ⚠️ 确认推送成功（必须看到分支更新输出，不能有 rejected 错误）
```

> **检查点**：如果有其他未提交的改动，应先 commit 并 push，确保 release 分支上的所有代码都已推送到远程。

#### 1. 构建服务器拉取代码

```bash
# 拉取最新代码并切换分支
ssh us-asaki-root "cd /root/sub2api && git fetch origin && git checkout -B release/custom-0.1.69 origin/release/custom-0.1.69"

# ⚠️ 验证版本号与步骤 0 一致
ssh us-asaki-root "cat /root/sub2api/backend/cmd/server/VERSION"
```

> **首次使用构建服务器？** 需要先初始化仓库，参见下方「构建服务器首次初始化」章节。

#### 2. 构建服务器构建镜像

```bash
ssh us-asaki-root "cd /root/sub2api && docker build --no-cache -t sub2api:latest -f Dockerfile ."

# ⚠️ 必须看到构建成功输出，如果失败需要先排查问题
```

> **常见构建问题**：
> - `buildx` 版本过旧导致 API 版本不兼容 → 更新 buildx：`curl -fsSL "https://github.com/docker/buildx/releases/latest/download/buildx-$(curl -fsSL https://api.github.com/repos/docker/buildx/releases/latest | grep tag_name | cut -d'"' -f4).linux-amd64" -o ~/.docker/cli-plugins/docker-buildx && chmod +x ~/.docker/cli-plugins/docker-buildx`
> - 磁盘空间不足 → `docker system prune -f` 清理无用镜像

#### 3. 传输镜像到生产服务器并加载

```bash
# 导出镜像 → 通过管道传输 → 生产服务器加载
ssh us-asaki-root "docker save sub2api:latest" | ssh clicodeplus "docker load"

# ⚠️ 必须看到 "Loaded image: sub2api:latest" 输出
```

#### 4. 生产服务器同步代码、更新标签并重启

```bash
# 同步代码（用于版本号确认和 deploy 配置）
ssh clicodeplus "cd /root/sub2api && git fetch fork && git checkout -B release/custom-0.1.69 fork/release/custom-0.1.69"

# 更新镜像标签并重启
ssh clicodeplus "docker tag sub2api:latest weishaw/sub2api:latest"
ssh clicodeplus "cd /root/sub2api/deploy && docker compose up -d --force-recreate sub2api"
```

#### 5. 验证部署

```bash
# 查看启动日志
ssh clicodeplus "docker logs sub2api --tail 20"

# 确认版本号（必须与步骤 0 中设置的版本号一致）
ssh clicodeplus "cat /root/sub2api/backend/cmd/server/VERSION"

# 检查容器状态（必须显示 healthy）
ssh clicodeplus "docker ps | grep sub2api"
```

---

### 构建服务器首次初始化

首次使用 `us-asaki-root` 作为构建服务器时，需要执行以下一次性操作：

```bash
ssh us-asaki-root

# 1) 克隆仓库
cd /root
git clone https://github.com/touwaeriol/sub2api.git sub2api
cd sub2api

# 2) 验证 Docker 和 buildx 版本
docker version
docker buildx version
# 如果 buildx 版本过旧（< v0.14），执行更新：
# LATEST=$(curl -fsSL https://api.github.com/repos/docker/buildx/releases/latest | grep tag_name | cut -d'"' -f4)
# curl -fsSL "https://github.com/docker/buildx/releases/download/${LATEST}/buildx-${LATEST}.linux-amd64" -o ~/.docker/cli-plugins/docker-buildx
# chmod +x ~/.docker/cli-plugins/docker-buildx

# 3) 验证构建能力
docker build --no-cache -t sub2api:test -f Dockerfile .
docker rmi sub2api:test
```

---

## Beta 并行部署（不影响现网）

目标：在同一台服务器上并行启动一个 beta 实例（例如端口 `8084`），**严禁改动/重启**现网实例（默认目录 `/root/sub2api`）。

### 设计原则

- **新目录**：beta 使用独立目录，例如 `/root/sub2api-beta`。
- **敏感信息只放 `.env`**：beta 的数据库密码、JWT_SECRET 等只写入 `/root/sub2api-beta/deploy/.env`，不要提交到 git。
- **独立 Compose Project**：通过 `docker compose -p sub2api-beta ...` 启动，确保 network/volume 隔离。
- **独立端口**：通过 `.env` 的 `SERVER_PORT` 映射宿主机端口（例如 `8084:8080`）。

### 前置检查

```bash
# 1) 确保 8084 未被占用
ssh clicodeplus "ss -ltnp | grep :8084 || echo '8084 is free'"

# 2) 确认现网容器还在（只读检查）
ssh clicodeplus "docker ps --format 'table {{.Names}}\t{{.Image}}\t{{.Ports}}' | sed -n '1,200p'"
```

### 首次部署步骤

> **构建服务器说明**：正式和 beta 共用构建服务器上的 `/root/sub2api` 仓库，通过不同的镜像标签区分（`sub2api:latest` 用于正式，`sub2api:beta` 用于测试）。

```bash
# 1) 构建服务器构建 beta 镜像（共用 /root/sub2api 仓库，切到目标分支后打 beta 标签）
ssh us-asaki-root "cd /root/sub2api && git fetch origin && git checkout -B release/custom-0.1.71 origin/release/custom-0.1.71"
ssh us-asaki-root "cd /root/sub2api && docker build --no-cache -t sub2api:beta -f Dockerfile ."

# ⚠️ 构建完成后如需恢复正式分支：
# ssh us-asaki-root "cd /root/sub2api && git checkout release/custom-<正式版本>"

# 2) 传输镜像到生产服务器
ssh us-asaki-root "docker save sub2api:beta" | ssh clicodeplus "docker load"
# ⚠️ 必须看到 "Loaded image: sub2api:beta" 输出

# 3) 在生产服务器上准备 beta 环境
ssh clicodeplus

# 克隆代码（仅用于 deploy 配置和版本号确认，不在此构建）
cd /root
git clone https://github.com/touwaeriol/sub2api.git sub2api-beta
cd /root/sub2api-beta
git checkout release/custom-0.1.71

# 4) 准备 beta 的 .env（敏感信息只写这里）
cd /root/sub2api-beta/deploy

# 推荐：从现网 .env 复制，保证除 DB 名/用户/端口外完全一致
cp -f /root/sub2api/deploy/.env ./.env

# 仅修改以下三项（其他保持不变）
perl -pi -e 's/^SERVER_PORT=.*/SERVER_PORT=8084/' ./.env
perl -pi -e 's/^POSTGRES_USER=.*/POSTGRES_USER=beta/' ./.env
perl -pi -e 's/^POSTGRES_DB=.*/POSTGRES_DB=beta/' ./.env

# 5) 写 compose override（避免与现网容器名冲突，镜像使用构建服务器传输的 sub2api:beta，Redis 使用外部服务）
cat > docker-compose.override.yml <<'YAML'
services:
  sub2api:
    image: sub2api:beta
    container_name: sub2api-beta
    environment:
      - DATABASE_HOST=${DATABASE_HOST:-postgres}
      - DATABASE_SSLMODE=${DATABASE_SSLMODE:-disable}
      - REDIS_HOST=db.clicodeplus.com
    depends_on: !reset {}
  redis:
    profiles:
      - disabled
YAML

# 6) 启动 beta（独立 project，确保不影响现网）
cd /root/sub2api-beta/deploy
docker compose -p sub2api-beta --env-file .env -f docker-compose.yml -f docker-compose.override.yml up -d

# 7) 验证 beta
curl -fsS http://127.0.0.1:8084/health
docker logs sub2api-beta --tail 50
```

### 数据库配置约定（beta）

- 数据库地址/SSL/密码：与现网一致（从现网 `.env` 复制即可），均指向 `db.clicodeplus.com`。
- 仅修改：
  - `POSTGRES_USER=beta`
  - `POSTGRES_DB=beta`
  - `REDIS_DB=2`

注意：需要数据库侧已存在 `beta` 用户与 `beta` 数据库，并授予权限；否则容器会启动失败并不断重启。

### 更新 beta（构建服务器构建 + 传输 + 仅重启 beta 容器）

```bash
# 1) 构建服务器拉取代码并构建镜像（共用 /root/sub2api 仓库）
ssh us-asaki-root "cd /root/sub2api && git fetch origin && git checkout -B release/custom-0.1.71 origin/release/custom-0.1.71"
ssh us-asaki-root "cd /root/sub2api && docker build --no-cache -t sub2api:beta -f Dockerfile ."
# ⚠️ 必须看到构建成功输出

# 2) 传输镜像到生产服务器
ssh us-asaki-root "docker save sub2api:beta" | ssh clicodeplus "docker load"
# ⚠️ 必须看到 "Loaded image: sub2api:beta" 输出

# 3) 生产服务器同步代码（用于版本号确认和 deploy 配置）
ssh clicodeplus "set -e; cd /root/sub2api-beta && git fetch --all --tags && git checkout -f release/custom-0.1.71 && git reset --hard origin/release/custom-0.1.71"

# 4) 重启 beta 容器并验证
ssh clicodeplus "cd /root/sub2api-beta/deploy && docker compose -p sub2api-beta --env-file .env -f docker-compose.yml -f docker-compose.override.yml up -d --no-deps --force-recreate sub2api"
ssh clicodeplus "sleep 5 && curl -fsS http://127.0.0.1:8084/health"
ssh clicodeplus "cat /root/sub2api-beta/backend/cmd/server/VERSION"
```

### 停止/回滚 beta（只影响 beta）

```bash
ssh clicodeplus "cd /root/sub2api-beta/deploy && docker compose -p sub2api-beta -f docker-compose.yml -f docker-compose.override.yml down"
```

---

## 服务器首次部署

### 1. 构建服务器：克隆代码并配置远程仓库

```bash
ssh us-asaki-root
cd /root
git clone https://github.com/Wei-Shaw/sub2api.git
cd sub2api

# 添加 fork 仓库
git remote add fork https://github.com/touwaeriol/sub2api.git
```

### 2. 构建服务器：切换到定制分支并构建镜像

```bash
git fetch fork
git checkout -B release/custom-0.1.69 fork/release/custom-0.1.69

cd /root/sub2api
docker build -t sub2api:latest -f Dockerfile .
exit
```

### 3. 传输镜像到生产服务器

```bash
ssh us-asaki-root "docker save sub2api:latest" | ssh clicodeplus "docker load"
```

### 4. 生产服务器：克隆代码并配置环境

```bash
ssh clicodeplus
cd /root
git clone https://github.com/Wei-Shaw/sub2api.git
cd sub2api

# 添加 fork 仓库
git remote add fork https://github.com/touwaeriol/sub2api.git
git fetch fork
git checkout -B release/custom-0.1.69 fork/release/custom-0.1.69

# 配置环境变量
cd deploy
cp .env.example .env
vim .env  # 配置 DATABASE_HOST=db.clicodeplus.com, POSTGRES_PASSWORD, REDIS_PASSWORD, JWT_SECRET 等

# 创建 override 文件（Redis 指向外部服务，去掉容器 Redis 依赖）
cat > docker-compose.override.yml <<'YAML'
services:
  sub2api:
    environment:
      - REDIS_HOST=db.clicodeplus.com
    depends_on: !reset {}
  redis:
    profiles:
      - disabled
YAML
```

### 5. 生产服务器：更新镜像标签并启动服务

```bash
docker tag sub2api:latest weishaw/sub2api:latest
cd /root/sub2api/deploy && docker compose up -d
```

### 6. 验证部署

```bash
# 查看应用日志
docker logs sub2api --tail 50

# 检查健康状态
curl http://localhost:8080/health

# 确认版本号
cat /root/sub2api/backend/cmd/server/VERSION
```

### 7. 常用运维命令

```bash
# 查看实时日志
docker logs -f sub2api

# 重启服务
docker compose restart sub2api

# 停止所有服务
docker compose down

# 停止并删除数据卷（慎用！会删除数据库数据）
docker compose down -v

# 查看资源使用情况
docker stats sub2api
```

---

## 定制功能说明

当前定制分支包含以下功能（相对于官方版本）：

### UI/UX 定制

| 功能 | 说明 |
|------|------|
| 首页优化 | 面向用户的价值主张设计 |
| 移除 GitHub 链接 | 用户菜单中不显示 GitHub 导航 |
| 微信客服按钮 | 首页悬浮微信客服入口 |
| 限流时间精确显示 | 账号限流时间显示精确到秒 |

### Antigravity 平台增强

| 功能 | 说明 |
|------|------|
| Scope 级别限流 | 按配额域（claude/gemini_text/gemini_image）独立限流，避免整个账号被锁定 |
| 模型级别限流 | 按具体模型（如 claude-opus-4-5）独立限流，更精细的限流控制 |
| 限流预检查 | 调度时预检查账号/模型限流状态，避免选中已限流账号 |
| 秒级冷却时间 | 支持 429 响应的秒级精确冷却时间 |
| 身份注入优化 | 模型身份信息注入 + 静默边界防止身份泄露 |
| thoughtSignature 修复 | Gemini 3 函数调用 400 错误修复 |
| 思考预算兼容修正 | 在客户端输出上限内调整 thinking 预算，不放大或补造输出上限 |

### 调度算法优化

| 功能 | 说明 |
|------|------|
| 分层过滤选择 | 调度算法从全排序改为分层过滤，提升性能 |
| LRU 随机选择 | 相同 LRU 时间时随机选择，避免账号集中 |
| 限流等待阈值配置化 | 可配置的限流等待阈值 |

### 运维增强

| 功能 | 说明 |
|------|------|
| Scope 限流统计 | 运维界面展示 Antigravity 账号 scope 级别限流统计 |
| 账号限流状态显示 | 账号列表显示 scope 和模型级别限流状态 |
| 清除限流按钮增强 | 有 scope/模型限流时也显示清除限流按钮 |

### 其他修复

| 功能 | 说明 |
|------|------|
| .gitattributes | 确保迁移文件使用 LF 换行符（解决 Windows 下 SQL 摘要不一致） |
| 部署配置优化 | DATABASE_HOST 和 DATABASE_SSLMODE 可通过 .env 配置 |

---

## Admin API 接口文档

### ⚠️ API 操作流程规范

当收到操作正式环境 Web 界面的新需求，但文档中未记录对应 API 接口时，**必须按以下流程执行**：

1. **探索接口**：通过代码库搜索路由定义（`backend/internal/server/routes/`）、Handler（`backend/internal/handler/admin/`）和请求结构体，确定正确的 API 端点、请求方法、请求体格式
2. **更新文档**：将新发现的接口补充到本文档的 Admin API 接口文档章节中，包含端点、参数说明和 curl 示例
3. **执行操作**：根据最新文档中记录的接口完成用户需求

> **目的**：避免每次遇到相同需求都重复探索代码库，确保 API 文档持续完善，后续操作可直接查阅文档执行。

---

### 认证方式

所有 Admin API 通过 `x-api-key` 请求头传递 Admin API Key 认证。

```
x-api-key: admin-xxx
```

> **使用说明**：Admin API Key 统一存放在项目根目录 `.env` 文件的 `ADMIN_API_KEY` 变量中（该文件已被 `.gitignore` 排除，不会提交到代码库）。操作前先从 `.env` 读取密钥；若密钥失效（返回 401），应提示用户提供新的密钥并更新到 `.env` 中。Token 格式为 `admin-` + 64 位十六进制字符，在管理后台 `设置 > Admin API Key` 中生成。**请勿将实际 token 写入文档或代码中。**

### 环境地址

| 环境 | 基础地址 | 说明 |
|------|----------|------|
| 正式 | `https://clicodeplus.com` | 生产环境 |
| Beta | `http://<服务器IP>:8084` | 仅内网访问 |
| OpenAI | `http://<服务器IP>:8083` | 仅内网访问 |
| Star | `https://hyntoken.com` | 独立环境 |

> 以下接口文档中，`${BASE}` 代表环境基础地址，`${KEY}` 代表 `.env` 中的 `ADMIN_API_KEY`。操作前执行 `source .env` 或 `export KEY=$ADMIN_API_KEY` 加载。

### 客户提示映射（2026-11-27）

- 入口位于账号管理的“更多操作 → 错误处理规则 → 客户提示映射”，沿用完整管理员权限。
- `GET /api/v1/admin/settings/public-gateway-errors` 返回 `rules`、`fallback` 和 `bad_request_fallback`。尚未保存配置时返回内置规则。
- `PUT /api/v1/admin/settings/public-gateway-errors` 整体保存上述配置。规则包含 `id`、`name`、`enabled`、`priority`、`upstream_statuses`、`pattern`、`status`、`code`、`message`。优先级数值较小的先匹配，同值按列表顺序匹配。配置存入共享设置，两端网关的新请求使用保存后的规则。
- `POST /api/v1/admin/settings/public-gateway-errors/preview` 接受 `settings`、`status`、`diagnostic`、`format`，返回命中规则和脱敏后的协议错误。`format` 支持 `http`、`sse`、`responses`、`gemini`，未知来源状态码填 `0`。预览使用提交的草稿配置，原始诊断仅作为匹配输入。
- 本站认证和余额错误优先保留其可信提示。单个请求及其流使用同一份配置快照，成功请求无需读取映射设置。
- 管理员模板保留中文，仍过滤地址、凭据和渠道词；上游原始诊断继续采用严格过滤。HTTP、SSE 和异步错误优先匹配当前上游的原始状态和诊断，未命中时再匹配转换后的错误代码与诊断。来源状态码和表达式同时填写时需要同时满足。
- 298 迁移为已保存配置补充 8 类错误，保留已有规则及默认提示；账号停用、上游余额不足的具体规则插在对应旧规则前，其他新增规则排在原规则后。配置读取或编译失败时回退内置规则并限频告警。客户提示映射不控制账号重试、停用或调度。

更新文件应先读取并合并现有完整配置。预览文件的 `settings` 可填写待保存的草稿。

```bash
curl -fsS "${BASE}/api/v1/admin/settings/public-gateway-errors" \
  -H "x-api-key: ${KEY}"
curl -fsS -X PUT "${BASE}/api/v1/admin/settings/public-gateway-errors" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data-binary @public-gateway-errors.json
curl -fsS -X POST "${BASE}/api/v1/admin/settings/public-gateway-errors/preview" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data-binary @public-gateway-error-preview.json
```

---

### 已手动补偿的空回登记（2026-11-09）

- `GET /api/v1/admin/users/:id/balance-history?type=admin_balance` 可核对管理员加款流水；`GET /api/v1/admin/usage/empty-response-claims?user_id=:id` 可核对既有空回申请。
- 现有批准接口 `POST /api/v1/admin/usage/empty-response-claims/:id/approve` 会实际退款，不能用于登记已经手动加过余额的记录。目前没有“仅登记既有补偿”的 API。
- 经用户确认后，先在服务器备份相关记录，再用受控事务更新 `usage_logs.compensated_cost`，并在原有手动加款流水备注中关联使用记录。保留原始扣费和 Token；不再次增加余额、不重复创建加款流水或空回申请、不虚记 API Key 额度退款。并发防护沿用用户日级事务建议锁及记录锁，遇到身份、金额、既有补偿不一致则整体回滚。
- 按实际到账金额登记，不能把舍入后的加款虚记成精确全额；同一笔加款覆盖多条使用记录时记录分摊方式。无既有申请且 `compensated_cost > 0` 的记录会被空回列表排除，提交判定为 `already_compensated`；管理员仍能查阅原始加款和登记备注。

### 分组账号汇总与渠道定价（2026-12-02）

- `GET /api/v1/admin/groups/all?include_inactive=true` 同时读取启用和停用分组，默认仅返回启用分组。操作前核对目标名称、ID、平台及状态。
- `GET /api/v1/admin/accounts?group=${GROUP_ID}&page=1&page_size=100&lite=true` 按分组查询账号，筛选参数为 `group`，返回 `items` 和 `total`，按总数读取全部分页。账号响应包含敏感凭据，运维输出仅选取 ID、名称、平台、状态与关联分组等必要字段。
- `PUT /api/v1/admin/groups/:id` 接受 `copy_accounts_from_group_ids: number[]`，取来源账号并集，清空目标原有关联后重新绑定。原来源关联继续保留，同一账号 ID 共用凭据、限额及调度状态。目标已有额外账号时，改用账号更新接口合并 `group_ids`，避免覆盖这些关联。
- 普通目标分组只能复制同平台来源，`platform: "composite"` 支持汇总多平台。`key_display_category: "gemini"` 可保留 Gemini 展示分类。操作前核对现有模型限制、定价和路由，按用户要求处理启停状态。
- `GET /api/v1/admin/channels?page=1&page_size=100`、`GET /api/v1/admin/channels/:id` 读取渠道及其 `group_ids`、`model_pricing`、`model_mapping`、`billing_model_source` 和功能设置。单个分组只能关联一个渠道，同名渠道创建会被拒绝。
- `POST /api/v1/admin/channels` 创建渠道，必填 `name`，可传 `description`、`group_ids`、`model_pricing`、`model_mapping`、`billing_model_source`、`restrict_models`、`features_config`、`apply_pricing_to_account_stats`、`account_stats_pricing_rules`。`PUT /api/v1/admin/channels/:id` 更新渠道，传入 `group_ids` 或 `model_pricing` 时整体替换对应集合，须先合并完整配置。
- `model_pricing` 每条包含具体 `platform`、`models`、`billing_mode` 及对应价格。按次使用 `billing_mode: "per_request"` 和美元单价 `per_request_price`，`price_multiplier` 默认 1。复制时保留原有单价、分段、时段和附加倍率，省略原记录及区间的数据库 ID。混合分组的定价按请求解析出的实际平台匹配。
- `GET /api/v1/admin/groups/:id/composite-routes` 查看混合分组路由。`POST` 同路径创建路由，接受 `public_model`、`match_type: "exact"|"prefix"`、`target_platform`、`upstream_model`、`endpoint`、`priority`、`enabled`、`notes`。`upstream_model` 留空时由账号原有映射处理。`POST .../composite-routes/preview` 接受 `model` 和 `endpoint`，可验证目标协议而无需发起模型生成请求。
- 写操作前在服务器受限目录备份目标、来源、账号关联及渠道配置。操作后回读账号并集、来源关联、调度状态、模型映射和逐条定价，核对重复提交情况。

以下示例沿用本节认证变量，JSON 文件填入经核对的完整配置。

```bash
curl -fsS "${BASE}/api/v1/admin/accounts?group=${GROUP_ID}&page=1&page_size=100&lite=true" \
  -H "x-api-key: ${KEY}"
curl -fsS -X PUT "${BASE}/api/v1/admin/groups/${GROUP_ID}" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data-binary @group-account-copy.json
curl -fsS -X POST "${BASE}/api/v1/admin/channels" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data-binary @channel-create.json
curl -fsS -X POST "${BASE}/api/v1/admin/groups/${GROUP_ID}/composite-routes" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data-binary @composite-route-create.json
curl -fsS -X POST "${BASE}/api/v1/admin/groups/${GROUP_ID}/composite-routes/preview" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data-binary @composite-route-preview.json
```

### 模型来源优先路由（2026-11-11）

- `GET /api/v1/admin/groups/:id` 读取分组现有配置，`PUT /api/v1/admin/groups/:id` 接受 `model_routing_enabled: boolean` 和 `model_routing: { [公开模型名]: number[] }`。当前在 Anthropic/OpenAI 调度中生效。按原路由表合并更新，列表中的账号优先参与选择，仍执行账号状态、模型支持、并发、配额和盈利校验，路由账号不可用时沿用调度器的后续选择。
- Gemini 调度使用账号优先级和会话粘性。`PUT /api/v1/admin/accounts/:id` 接受 `priority: number`（较小值优先）；`POST /api/v1/admin/accounts/:id/schedulable` 接受 `schedulable: boolean`。暂停已复现异常的来源前核对其模型与分组范围，调度会重新校验已有会话绑定的账号可用性。
- `GET /api/v1/admin/accounts/:id`、`PUT /api/v1/admin/accounts/:id` 可读取和更新 `credentials.model_mapping`。更新前完整合并现有 credentials，再加入已经验证的公开名到上游模型名映射。凭据更新文件仅存放于服务器权限为 0600 的运维目录。
- `PUT /api/v1/admin/api-keys/:id` 接受 `group_id: number`，用于调整管理员自有测试密钥的分组。正式入口验证需使用管理员自有密钥，记录原分组，并在结束或失败时恢复。
- 2026-11-11 Ultra 分组 142 调整为优先使用账号 5920（priority=0），补充 `ultra/gemini-4-carbon` → `gemini-4-carbon` 映射；账号 5937 移除已持续返回无可用渠道的 `ultra/gemini-4-argon` 映射。账号 6029、5921 在隔离复测后恢复可调度，以承接首选来源配额耗尽时的备用流量。
- 6029、5921 已复现相同输入、不同 seed 仍返回相同正文，5920 能返回不同正文，但存在上游配额 429。上述配置属于缓解措施。修改前备份位于服务器 `/opt/backups/sub2api-ultra-repeat-20261111-022246`，其中含凭据，按服务器敏感运维备份管理。

分组路由更新请求示例沿用本节的认证变量，更新文件包含合并后的路由表。

```bash
curl -fsS -X PUT "${BASE}/api/v1/admin/groups/${GROUP_ID}" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data-binary @group-routing-update.json
curl -fsS -X POST "${BASE}/api/v1/admin/accounts/${ACCOUNT_ID}/schedulable" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data '{"schedulable":false}'
```

### 分类默认分组（2026-11-06，自动跟随来源）

- 仅完整管理员可管理六类入口：`anthropic/openai/gemini/grok/domestic/other`。入口为真实、稳定的余额 `group_id`，标识 `is_category_default`；不与系统自定义订阅容器混用，不直接绑定账号。
- `GET /api/v1/admin/category-default-groups` 读取六类配置；`GET /api/v1/admin/category-default-groups/:category/candidates` 读取同分类可关联来源。
- `POST .../:category/sync-preview` 接受 `source_group_ids: number[]`，返回 `revision`、`preview_hash`、新增/修改/移除及冲突清单。`POST .../:category/sync-apply` 接受相同来源集合、`expected_revision`、`preview_hash`，服务端事务重新校验；过期或重名返回 409，保留旧发布版本。
- `PUT .../:category/status` 接受 `enabled: boolean`；首次发布启用，后续发布保留启停状态。入口已关闭时保留现有密钥绑定并拒绝调用。
- 客户调用名跨来源按 trim + 忽略大小写唯一。保存关联后自动跟随来源模型的新增、删除、改名和映射变化；模型目录、实际路由和公共导出使用当前有效声明。来源停用或删除时在同一事务内自动解除关联并移除模型，重新启用后须管理员手动重新关联；历史停用关联由迁移 263 清理。其他资格变化暂时移除模型，恢复有效后自动恢复；跨来源重名仅隔离冲突模型，不任意选择来源。用户来源权限仍在每次请求校验，不让单用户撤权影响其他人。
- 默认入口与关联来源声明在同一个只读一致性快照中读取。历史发布清单用于关联修改预览与审计，不再阻断合法模型变更；变更关联集合仍须预览并在事务中重新校验，不能绕过冲突及过期预览检查。
- 请求内解析到来源后应用来源白名单、RPM、价格、用户倍率、高峰倍率和 Gemini 输入优惠；`usage_logs.group_id` 仍记实际来源，`category_default_group_id` 单独记入口。原密钥身份、额度和数据库绑定不变，禁止跨来源回退。
- 发布需迁移 260/261、认证缓存 v31（保留分类入口标识，并加入分组隐私与 RPM 覆盖作用域）和含入口审计的 outbox v4。全部运行实例与消费者升级后才配置启用；回退先关闭入口，再回退应用。历史配置快照仅保存模型声明白名单字段，不保存凭据或上游地址。
- 常规文本 HTTP、流式、计数、模型目录及 Codex HTTP 已接入。特殊会话、WebSocket、实时与异步任务要求选择具体分组。

示例（认证变量沿用本节约定，不写入实际密钥）：

```bash
curl -fsS -X POST "${BASE}/api/v1/admin/category-default-groups/gemini/sync-preview" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data '{"source_group_ids":[101,102]}'
# 从预览读取 revision 和 preview_hash；按原来源集合确认发布。
curl -fsS -X POST "${BASE}/api/v1/admin/category-default-groups/gemini/sync-apply" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data '{"source_group_ids":[101,102],"expected_revision":0,"preview_hash":"<preview_hash>"}'
```

### Image Studio GIF（2026-11-06）

- GIF 仅对最终账号映射到 `gpt-image-2.6` / `gpt-image-2.6-sunburst` / `gpt-image-2.6-flare` 的 OpenAI API-key 生成线路开放；公开别名可以映射到这三个模型，混合账号池会跳过不支持 GIF 的账号。
- GIF 图生图仅对最终映射到已验证的 `gpt-image-2.6` 的 OpenAI API-key 账号开放（含公开别名），使用 multipart `/v1/images/edits`，保留参考图原始字节；sunburst/flare 暂只开放 GIF 文生图。前端分别读取 `output_formats` 与 `edit_output_formats`，后端按最终映射再次校验并跳过不支持当前模式的账号。
- 文生图使用 `/v1/images/generations`；两种模式均传 `output_format: "gif"`、`size: "auto"`，沿用上游默认帧数和间隔，不携带 `response_format` 或静态质量档位，不注入画幅提示词；不开放透明背景或分片流式输出。GIF 图生图保留原有用户权限、参考图大小和类型校验。
- 根据实际图片字节识别 MIME 和扩展名；GIF 原始字节直接保存、预览和下载，不做静态裁剪或转码。上游返回静态图片时记录真实格式，不伪装成 GIF。
- 模型名称表示兼容能力，不保证上游账号拥有 GIF 预览权限；收费仍由现有实际用量和来源定价处理。

### Ent 输入计数可选策略（2026-11-01 历史实现，分组配置已由下节取代）

- 默认关闭。在管理员“分组管理”的新建/编辑表单，通过“Gemini 输入 Token 优惠”控制指定 Gemini/普通 composite 分组，持久化字段为 `gemini_input_counting_enabled`。按认证时冻结的实际计费分组生效，不随组合来源分组、故障切换或共享账号串组；该分组关闭时，账号级旧配置不能绕过。仅实际 Gemini API-key 账号及安全的最终上游模型路径适用，不按账号名称或分组名猜测。
- 旧账号配置 `{"gemini_input_counting":{"mode":"vertex_like_discount_v1","models":["[量]gemini-4-argon"]}}` 仅保留为无绑定分组调用的兼容入口，模型仍精确匹配最终上游模型名；有绑定分组但资料缺失/不可信时不套用优惠。本次不自动开启任何现有分组，不修改现网配置、历史记录或应用版本。
- 只对已收到准确上游输入且缓存明确为零的受支持纯文本请求下调。候选值来自固定 SHA 的本地 SentencePiece 词表及版本化封装开销；用户输入为 `min(上游原始输入, 本地候选)`，输出保留上游用量。它是接近 vertex 的估计口径，不是官方 Argon 用量。
- 工具、图片、音视频、外部缓存、签名、未知请求字段等不适用；缓存字段缺失、非零缓存、输入明确为零或输入本身为估计时不套用。独立留出样本误差最高约 5.53%，不能承诺所有请求都在此范围内。
- 用户扣费、密钥配额、使用记录和三种协议的客户 usage 使用同一投影。上游原始输入及候选/策略版本作为内部标量保存在 `usage_response_outcomes`，普通用户 DTO 不暴露；原始账号成本、账号配额继续用上游输入计算。
- 用户费用按新输入重算，但以原输入下的费用为上限；如果合法的量大优惠阶梯导致少 token 反而更贵，则沿用原费用明细封顶，输入显示仍为投影值。
- 分组优惠开关不改变缺失 usage 时的原生 `countTokens`、逐笔账单或校准恢复流程。旧账号/模型精确配置仍保留其“计数接口已验证不可用、原始 ent 输入不训练旧校准”的渠道约束；不把优惠估算伪装为实测。
- 迁移 `257_gemini_input_counting_audit.sql` 为增量字段；仅含新审计证据的 outbox 使用 v3，无审计请求维持 v2。发布时所有活跃 outbox 消费者须支持 v3；旧消费者会拒绝并保留 v3 任务以待重试，不能让旧容器长期消费新任务。

### 分组按量输入保护配置（2026-11-20，本地实现）

- 普通分组和系统自定义订阅组沿用布尔字段 `gemini_input_counting_enabled`。管理员可通过 `POST /api/v1/admin/groups`、`PUT /api/v1/admin/groups/:id` 及对应的 `/api/v1/admin/system-custom-groups` 创建和编辑入口设置。管理员分组响应和系统自定义容器详情返回该值，普通用户 DTO 不暴露。
- 按量请求比较客户原始输入估算与上游输入总量。本地估算低于 20,000 Token 时直接取较小值为上限；估算达到 20,000 时，相差 5,000 以内采用较大值为上限，超过 5,000 取较小值。裁减时依次保留缓存写入、普通输入、缓存读取。客户费用最高为原价；证据不足时沿用原结算流程，按次请求沿用原价。
- 创建省略时默认开启，显式 `false` 关闭。旧分组保留原值，更新省略或切换平台时沿用已存配置。复制分组沿用来源的明确配置。简易模式创建时采用默认值，简易编辑仅提交基础字段。
- 分类默认组与用户自定义组按已解析的来源组配置，系统自定义订阅组使用订阅容器自身的开关。
- 迁移 `007a` 让全新安装的初始种子组在插入时取得开启值，`269` 将已有数据库后续插入的默认值设为开启，两者都保留既有行。历史迁移 `008`、`258` 的内容和校验和保留。
- 示例（`${BASE}`、`${KEY}` 继续按认证章节在内存加载，以下示例不会自动执行）：

```bash
curl -fsS -X PUT "${BASE}/api/v1/admin/groups/${GROUP_ID}" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  --data '{"gemini_input_counting_enabled":true}'
```

### Gemini 流式计费隔离验收（2026-10-23）

新版本验收可创建专用普通用户、独占 Gemini 分组与假上游账号，不得借用客户身份、余额、密钥或真实付费渠道。管理接口只调用已核对容器的回环端口，Admin key 仅在内存读取；用户密钥接口使用本次测试用户的短期 JWT。随机测试名称必须先检查无碰撞，记录创建后的 ID 和归属，以便异常清理。

创建接口及关键字段：

- `POST /api/v1/admin/groups`：`name`、`platform: "gemini"`、`rate_multiplier: 1`、`is_exclusive: true`、`subscription_type: "standard"`、`empty_response_compensation_enabled: false`。可通过 `model_pricing` 设置测试模型的单 token 价格，通过 `model_allowlist` 限定仅该模型；不复制现有分组账号。
- `POST /api/v1/admin/users`：`email`、随机 `password`、`username`、`notes`、`role: "user"`、少量测试 `balance`、`concurrency: 1`、`allowed_groups: [测试分组ID]`、`restrict_public_groups: true`。不授予管理员权限。
- `POST /api/v1/admin/accounts`：`name`、`platform: "gemini"`、`type: "apikey"`、`credentials`、`group_ids: [测试分组ID]`、`concurrency: 1`、`priority: 1`、`rate_multiplier: 1`、`upstream_billing_probe_enabled: false`。`credentials` 包含模拟器专用 `api_key`、私网 `base_url` 和精确 `model_mapping`，不使用真实上游凭证。
- `POST /api/v1/keys`：本次测试用户 Bearer JWT；`name`、`group_id`、少量 `quota`、`expires_in_days: 1`。返回密钥仅保存在内存，不写日志。

示例中的 JSON 文件只能包含本次隔离资源；凭证由调用进程在内存设置，不写入仓库：

```bash
curl -fsS -X POST "${BASE}/api/v1/admin/groups" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' --data-binary @test-group.json
curl -fsS -X POST "${BASE}/api/v1/admin/users" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' --data-binary @test-user.json
curl -fsS -X POST "${BASE}/api/v1/admin/accounts" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' --data-binary @test-account.json
curl -fsS -X POST "${BASE}/api/v1/keys" \
  -H "Authorization: Bearer ${TEST_USER_JWT}" -H 'Content-Type: application/json' --data-binary @test-key.json
```

假上游只监听两个新容器共用的 Docker 桥接私网地址；必须复核现有 URL 安全策略允许私网 HTTP，不允许为验收放宽全局安全配置。模拟器不含外部转发功能，要求专用随机密钥与每例 marker 匹配。推理请求可经 `api.passionapi.com` 和 `direct.passionapi.com` 的真实 HTTPS 入口发送，管理操作仍只用回环端口。

验收覆盖 `/v1/chat/completions`、`/v1/messages`、`/v1beta/models/<model>:streamGenerateContent?alt=sse`。2026-10-27 用户最后确认的规则：优先使用本次响应 usage，缺失时按实际直接上游请求 ID 查询同账号逐笔账单；仍无法确认时，输入先尝试同账号同模型的原生 `countTokens`，最后使用最终请求语义分词及经留出样本验证的校准，输出使用实际收到的正文、工具和思考内容兜底，不再因缺失 usage 新建“待核对”。已报告的字段及明确零不得被估算覆盖，估算来源保留在内部和管理员诊断，不得冒充实测 usage；普通用户页面不展示估算诊断，普通用户 API 将估算来源投影为 unknown。计数查询不得换号、继续生成、自动跟随重定向或重复扣费；缺少上游接受/生成证据时不凭空加收输入。取消前无 usage、只有思考后取消、部分正文后取消、终帧写入失败、完整显式零、正常完成、SAFETY、累计流帧、工具参数及显式缓存均需覆盖。以响应 `X-Client-Request-ID` 关联，账务 request_id 为 `client:<UUID>`，Ops client_request_id 为原 UUID；客户端自填 ID 不作为账务关联依据。

只读核对 `users.balance`、`api_keys.quota_used`、`usage_logs`、`usage_billing_dedup`、`usage_response_outcomes`、`usage_pending_records`、`ops_error_logs`。2026-10-28 补充规则：经过用量恢复后，完整证据确认未受理、无生成或下发内容、无实际消耗的纯失败，只保留请求诊断，不写使用记录、账务、去重键或 outbox，也不扣按次费用。不能仅凭 0/0 token、HTTP 状态或取消就过滤；已受理、有实测消耗、正文、工具、思考、缓存、媒体或前序续写消耗的请求仍按既有恢复与兜底规则结算，成功且显式零的按次请求保留。其余缺失 usage 的验收用例应进入正常使用记录，且不新增待核对行；兼容保留的历史待核对记录不得占用结算去重键。每例账务至多一笔，余额及额度变化必须与该笔 actual_cost 一致。Ops 的 `usage_state: "unreported"` 表示响应未上报 usage，不能当成已报告零 token，也不能据此断言后续账单恢复或估算结算没有发生。历史记录不得仅凭时间相近自动补扣。

清理接口（每步先 GET 对应资源，核对本次随机名称及精确归属）：

1. 用户 JWT：`GET /api/v1/keys/:id`；`PUT /api/v1/keys/:id` body `{"status":"inactive"}`；`DELETE /api/v1/keys/:id`。
2. Admin：`GET /api/v1/admin/users/:id`；`PUT /api/v1/admin/users/:id` body `{"status":"disabled"}`，保留测试钱包证据。
3. Admin：`GET /api/v1/admin/accounts/:id`；`PUT /api/v1/admin/accounts/:id` body `{"status":"inactive","group_ids":[]}`；`DELETE /api/v1/admin/accounts/:id`。
4. Admin：`GET /api/v1/admin/groups/:id`；`PUT /api/v1/admin/groups/:id` body `{"status":"inactive"}`；`DELETE /api/v1/admin/groups/:id`。

停止模拟器并销毁内存凭证，不删除 usage、dedup、outcome、Ops 或调整测试后余额。POST 已提交但响应丢失时，仅按本次碰撞检查通过的唯一名称、创建时间及模拟器 base_url 恢复 ID 后清理；清理失败必须报告，不能标记验收成功。

### 1. 账号管理

#### 模型首字超时运行设置（2026-10-21）

```
GET /api/v1/admin/settings/model-first-output-timeout
PUT /api/v1/admin/settings/model-first-output-timeout
```

PUT 接收完整设置对象：`enabled`、`default`、`profiles`，以及可选的
`platforms`、`models`。策略字段为 `enabled`、`target_seconds`、
`switch_seconds`、`hard_cap_seconds`，单位均为秒；满足
`0 < target_seconds <= switch_seconds <= hard_cap_seconds <= 900`。
更新前先 GET 并备份，合并需要新增的覆盖项，保留其他设置。

`models` 按入口实际模型名精确匹配，不支持通配符。带前缀的模型别名需逐条配置；
账号的模型映射不会自动补齐入口策略。运行设置保存在共享数据库，两个入口的
新请求立即读取，在途请求保持原策略。Gemini 文本流式请求启用该策略时，
首字前的可换号错误优先切换其他账号；该时间限制不限制出字后的输出长度。

```bash
curl -fsS "${BASE}/api/v1/admin/settings/model-first-output-timeout" \
  -H "x-api-key: ${KEY}"
# updated-first-output.json 必须基于上述 GET 结果合并生成，不得清空其他覆盖项。
curl -fsS -X PUT "${BASE}/api/v1/admin/settings/model-first-output-timeout" \
  -H "x-api-key: ${KEY}" -H "Content-Type: application/json" \
  --data-binary @updated-first-output.json
```

明确无渠道的 Gemini 503 可沿用下述账号更新接口，读取现有 `credentials` 后
合并 `temp_unschedulable_enabled: true` 及 `temp_unschedulable_rules` 条目：
`{"error_code":503,"keywords":["No available channel"],"duration_minutes":1,"description":"上游模型无可用渠道","scope":"model"}`。
只冷却失败模型；不要改为账号级暂停。追加前核对已有规则及
`custom_error_codes_enabled`，避免覆盖原策略。账号 PUT 中的非敏感 credentials
采用替换语义，必须保留原有模型映射、上游地址等字段；敏感字段不得写入文档。

2026-10-21 已通过该接口给 `gemini-4-argon` 和 12 个 `按量vet/` 文本别名补齐
覆盖项：Flash 单账号 30 秒、Pro/Argon 60 秒，首字前总预算 300 秒；原有默认和
profile 保持不变。账号 5505、5853、5890、5913、5926 已追加上述一分钟模型冷却规则。
两个入口均已回读核对；真实新请求已验证故障账号一次 503 后直接换号。
备份及应用记录位于服务器 `/opt/backups/sub2api-gemini-latency-20261021`，
该目录仅供运维使用，不应提交其中内容。此变更为共享运行设置，无需重建应用镜像。

2026-10-23 为减少正常思考阶段被提前取消后重复调用上游的成本，已将现网
3 个启用的 Gemini profile 和 13 个精确模型覆盖的 `switch_seconds` 统一设为
300；`hard_cap_seconds` 原本即为 300，保持不变，`target_seconds`、总开关、
默认策略及其他字段均保留。单账号计时与全请求截止点一致，每次换号不会重新
获得 5 分钟；明确错误仍快速换号，并保留首输出前保活。有效输出开始后按既有
协议语义停止该预算，不限制后续正常长输出。仅新请求读取新策略，在途请求保留
快照；此为运行设置调整，应用镜像仍为 `0.2.18-94cfcfd68`。两个入口均已回读
核对，后续部署须保留此策略，不能恢复历史 30/60/120 秒提前换号设置。
配置备份位于服务器 `/opt/backups/sub2api-gemini-total-budget-20261023-95zq8lwz`，
只供运维使用，不提交其中内容。

#### 1.1 获取账号列表

```
GET /api/v1/admin/accounts
```

**查询参数**：

| 参数 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `platform` | string | 否 | 平台筛选：`antigravity` / `anthropic` / `openai` / `gemini` |
| `type` | string | 否 | 账号类型：`oauth` / `api_key` / `cookie` |
| `status` | string | 否 | 状态：`active` / `disabled` / `error` |
| `search` | string | 否 | 搜索关键词（名称、备注） |
| `page` | int | 否 | 页码，默认 1 |
| `page_size` | int | 否 | 每页数量，默认 20 |

```bash
curl -s "${BASE}/api/v1/admin/accounts?platform=antigravity&page=1&page_size=100" \
  -H "x-api-key: ${KEY}"
```

**响应**：
```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [{"id": 1, "name": "xxx@gmail.com", "platform": "antigravity", "status": "active", ...}],
    "total": 66
  }
}
```

#### 1.2 获取账号详情

```
GET /api/v1/admin/accounts/:id
```

```bash
curl -s "${BASE}/api/v1/admin/accounts/1" -H "x-api-key: ${KEY}"
```

#### 1.3 测试账号连接

```
POST /api/v1/admin/accounts/:id/test
```

**请求体**（JSON，可选）：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `model_id` | string | 否 | 指定测试模型，如 `claude-opus-4-6`；不传则使用默认模型 |
| `prompt` | string | 否 | 普通文本测试的用户消息，默认 `hi`。管理后台的「渠道身份与能力自检」通过此字段发送完整问卷。生图测试可传图片描述。 |
| `mode` | string | 否 | Grok 生图传 `image`；OpenAI 常规测试传 `default` |
| `image_data_url` | string | 否 | Grok 图片编辑参考图，格式为 `data:<mime>;base64,...` |

生图测试会消耗上游额度。SSE 必须返回可解码的 `image` 事件及成功的结束事件
（当前生图分支为 `test_complete`，部分分支为 `test_end`），
不能仅凭 HTTP 200 判定成功。该接口直接测试账号，不代表用户分组计费已验证；
成功后还会尝试恢复该账号可恢复的运行状态。

**响应格式**：SSE（Server-Sent Events）流

```bash
curl -N -X POST "${BASE}/api/v1/admin/accounts/1/test" \
  -H "x-api-key: ${KEY}" \
  -H "Content-Type: application/json" \
  -d '{"model_id": "claude-opus-4-6"}'
```

**SSE 事件类型**：

| type | 字段 | 说明 |
|------|------|------|
| `test_start` | `model` | 测试开始，返回测试模型名 |
| `content` | `text` | 模型响应内容（流式文本片段） |
| `test_end` | `success`, `error` | 测试结束，`success=true` 表示成功 |
| `error` | `text` | 错误信息 |

#### 1.4 清除账号限流

```
POST /api/v1/admin/accounts/:id/clear-rate-limit
```

```bash
curl -X POST "${BASE}/api/v1/admin/accounts/1/clear-rate-limit" \
  -H "x-api-key: ${KEY}"
```

#### 1.5 清除账号错误状态

```
POST /api/v1/admin/accounts/:id/clear-error
```

```bash
curl -X POST "${BASE}/api/v1/admin/accounts/1/clear-error" \
  -H "x-api-key: ${KEY}"
```

#### 1.6 获取账号可用模型

```
GET /api/v1/admin/accounts/:id/models
```

```bash
curl -s "${BASE}/api/v1/admin/accounts/1/models" -H "x-api-key: ${KEY}"
```

#### 1.7 刷新 OAuth Token

```
POST /api/v1/admin/accounts/:id/refresh
```

```bash
curl -X POST "${BASE}/api/v1/admin/accounts/1/refresh" -H "x-api-key: ${KEY}"
```

#### 1.8 刷新账号等级

```
POST /api/v1/admin/accounts/:id/refresh-tier
```

```bash
curl -X POST "${BASE}/api/v1/admin/accounts/1/refresh-tier" -H "x-api-key: ${KEY}"
```

#### 1.9 获取账号统计

```
GET /api/v1/admin/accounts/:id/stats
```

```bash
curl -s "${BASE}/api/v1/admin/accounts/1/stats" -H "x-api-key: ${KEY}"
```

#### 1.10 获取账号用量

```
GET /api/v1/admin/accounts/:id/usage
```

```bash
curl -s "${BASE}/api/v1/admin/accounts/1/usage" -H "x-api-key: ${KEY}"
```

#### 1.11 更新单个账号

```
PUT /api/v1/admin/accounts/:id
```

**请求体**（JSON，所有字段均为可选，仅传需要更新的字段）：

| 字段 | 类型 | 说明 |
|------|------|------|
| `name` | string | 账号名称 |
| `notes` | *string | 备注 |
| `type` | string | 类型：`oauth` / `setup-token` / `apikey` / `upstream` |
| `credentials` | object | 凭证信息 |
| `extra` | object | 额外配置 |
| `proxy_id` | *int64 | 代理 ID |
| `concurrency` | *int | 并发数 |
| `priority` | *int | 优先级（默认 50） |
| `rate_multiplier` | *float64 | 速率倍数 |
| `status` | string | 状态：`active` / `inactive` |
| `group_ids` | *[]int64 | 分组 ID 列表 |
| `expires_at` | *int64 | 过期时间戳 |
| `auto_pause_on_expired` | *bool | 过期后自动暂停 |

> 使用指针类型（`*`）的字段可以区分"未提供"和"设置为零值"。

```bash
# 示例：更新账号优先级为 100
curl -X PUT "${BASE}/api/v1/admin/accounts/1" \
  -H "x-api-key: ${KEY}" \
  -H "Content-Type: application/json" \
  -d '{"priority": 100}'
```

#### 1.12 批量更新账号

```
POST /api/v1/admin/accounts/bulk-update
```

**请求体**（JSON）：

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| `account_ids` | []int64 | **是** | 要更新的账号 ID 列表 |
| `priority` | *int | 否 | 优先级 |
| `concurrency` | *int | 否 | 并发数 |
| `rate_multiplier` | *float64 | 否 | 速率倍数 |
| `status` | string | 否 | 状态：`active` / `inactive` / `error` |
| `schedulable` | *bool | 否 | 是否可调度 |
| `group_ids` | *[]int64 | 否 | 分组 ID 列表 |
| `proxy_id` | *int64 | 否 | 代理 ID |
| `credentials` | object | 否 | 凭证信息（批量覆盖） |
| `extra` | object | 否 | 额外配置（批量覆盖） |

```bash
# 示例：批量设置多个账号优先级为 100
curl -X POST "${BASE}/api/v1/admin/accounts/bulk-update" \
  -H "x-api-key: ${KEY}" \
  -H "Content-Type: application/json" \
  -d '{"account_ids": [1, 2, 3], "priority": 100}'
```

#### 1.13 批量测试账号（脚本）

批量测试指定平台所有账号的指定模型连通性：

```bash
# 用户需提供：BASE（环境地址）、KEY（admin token）、MODEL（测试模型）
ACCOUNT_IDS=$(curl -s "${BASE}/api/v1/admin/accounts?platform=antigravity&page=1&page_size=100" \
  -H "x-api-key: ${KEY}" | python3 -c "
import json, sys
data = json.load(sys.stdin)
for item in data['data']['items']:
    print(f\"{item['id']}|{item['name']}\")
")

while IFS='|' read -r ID NAME; do
    echo "测试账号 ID=${ID} (${NAME})..."
    RESPONSE=$(curl -s --max-time 60 -N \
      -X POST "${BASE}/api/v1/admin/accounts/${ID}/test" \
      -H "x-api-key: ${KEY}" \
      -H "Content-Type: application/json" \
      -d "{\"model_id\": \"${MODEL}\"}" 2>&1)
    if echo "$RESPONSE" | grep -q '"success":true'; then
        echo "  ✅ 成功"
    elif echo "$RESPONSE" | grep -q '"type":"content"'; then
        echo "  ✅ 成功（有内容响应）"
    else
        ERROR_MSG=$(echo "$RESPONSE" | grep -o '"error":"[^"]*"' | tail -1)
        echo "  ❌ 失败: ${ERROR_MSG}"
    fi
done <<< "$ACCOUNT_IDS"
```

---

### 2. 运维监控

#### 2.1 并发统计

```
GET /api/v1/admin/ops/concurrency
```

```bash
curl -s "${BASE}/api/v1/admin/ops/concurrency" -H "x-api-key: ${KEY}"
```

#### 2.2 账号可用性

```
GET /api/v1/admin/ops/account-availability
```

```bash
curl -s "${BASE}/api/v1/admin/ops/account-availability" -H "x-api-key: ${KEY}"
```

#### 2.3 实时流量摘要

```
GET /api/v1/admin/ops/realtime-traffic
```

```bash
curl -s "${BASE}/api/v1/admin/ops/realtime-traffic" -H "x-api-key: ${KEY}"
```

#### 2.4 请求错误列表

```
GET /api/v1/admin/ops/request-errors
```

**查询参数**：`page`、`page_size`

```bash
curl -s "${BASE}/api/v1/admin/ops/request-errors?page=1&page_size=50" \
  -H "x-api-key: ${KEY}"
```

#### 2.5 上游错误列表

```
GET /api/v1/admin/ops/upstream-errors
```

```bash
curl -s "${BASE}/api/v1/admin/ops/upstream-errors?page=1&page_size=50" \
  -H "x-api-key: ${KEY}"
```

#### 2.6 仪表板概览

```
GET /api/v1/admin/ops/dashboard/overview
```

```bash
curl -s "${BASE}/api/v1/admin/ops/dashboard/overview" -H "x-api-key: ${KEY}"
```

---

### 3. 系统设置

#### 3.1 获取系统设置

```
GET /api/v1/admin/settings
```

```bash
curl -s "${BASE}/api/v1/admin/settings" -H "x-api-key: ${KEY}"
```

#### 3.2 更新系统设置

```
PUT /api/v1/admin/settings
```

```bash
curl -X PUT "${BASE}/api/v1/admin/settings" \
  -H "x-api-key: ${KEY}" \
  -H "Content-Type: application/json" \
  -d '{ ... }'
```

#### 3.3 Admin API Key 状态（脱敏）

```
GET /api/v1/admin/settings/admin-api-key
```

```bash
curl -s "${BASE}/api/v1/admin/settings/admin-api-key" -H "x-api-key: ${KEY}"
```

---

### 3.4 AI 生图配置

```
GET /api/v1/admin/settings/image-studio
PUT /api/v1/admin/settings/image-studio
```

`allowed_models` 为默认模型列表，`default_model` 必须在列表内。PUT 为完整配置更新，
应先 GET 并保留开关、存储、保留天数、数量限制和比例配置，仅调整目标字段；
响应中的 `storage_status` 是只读字段，不需回传。
若分组启用了 `model_allowlist`，生图页面优先使用该分组白名单，并按平台过滤生图模型，
不会简单展示全局列表。新增模型应先真实出图验证，并核对分组价格覆盖。

```bash
curl -s "${BASE}/api/v1/admin/settings/image-studio" -H "x-api-key: ${KEY}"
# image-studio.json 为读取现有配置后仅修改目标字段的完整 JSON，不含密钥。
curl -X PUT "${BASE}/api/v1/admin/settings/image-studio" \
  -H "x-api-key: ${KEY}" -H "Content-Type: application/json" \
  --data-binary @image-studio.json
```

#### 3.4.1 AI 生图价格验收（2026-10-24）

用户工作台接口使用本次测试普通用户的 Bearer JWT，不使用 Admin key：

- `GET /api/v1/user/images/options`：返回可用分组、模型、清晰度与价格预估；按选定分组和模型核对价格，不把预估字段当成钱包结算证据。
- `POST /api/v1/user/images/edit`：用户 JWT 认证的同步 `multipart/form-data` 编辑接口；字段包括 `api_key_id`、`group_id`、`model`、`prompt`、`aspect_ratio`、`quality`、`output_format`，多张参考图使用重复的 `image` 文件字段。返回图片记录及 `source_image_count`；该数量证明接收了参考图，实际模型识图能力须结合生成结果验证。真实上游测试需用户明确授权，失败不自动重试生成。
- `GET /api/v1/user/images/:id/download`：用户 JWT 下载本人生成的图片；验收时仅下载本次专用测试用户的图片，并在停用用户前完成。保留生成结果及账务证据。
- `POST /api/v1/user/images/tasks`：JSON 字段为 `mode: "generation"`、`api_key_id`、`group_id`、`model`、`prompt`、`aspect_ratio`、`quality`、`output_format`；成功返回 202 和任务 ID。创建有真实上游成本，只有用户已授权测试该渠道时才使用真实渠道。
- `GET /api/v1/user/images/tasks/:id`：只读取本次测试用户的任务，终态为 `succeeded` 或 `failed`；成功任务可含 `image.cost`、`estimated_cost` 和图片元数据。
- `GET /api/v1/user/profile`：核对本次测试用户的余额。

真实价格验收创建专用普通用户（`POST /api/v1/admin/users`），仅授予目标分组、少量测试余额，设置 `restrict_public_groups: true`。使用该用户自己的 `POST /api/v1/auth/login`（`email`、`password`）取得短期 JWT，再创建仅绑定目标分组、限额且一天到期的测试密钥。不得借用客户身份、密钥、余额；凭证只留在进程内存，不写日志或仓库。

```bash
curl -fsS "${BASE}/api/v1/user/images/options" \
  -H "Authorization: Bearer ${TEST_USER_JWT}"
# test-image-task.json 仅含本次专用用户的 key/group ID 和测试参数，不含凭证。
curl -fsS -X POST "${BASE}/api/v1/user/images/tasks" \
  -H "Authorization: Bearer ${TEST_USER_JWT}" -H 'Content-Type: application/json' \
  --data-binary @test-image-task.json
curl -fsS "${BASE}/api/v1/user/images/tasks/${TEST_TASK_ID}" \
  -H "Authorization: Bearer ${TEST_USER_JWT}"
```

管理操作只调用已核对应用容器的回环端口。对每模型至多生成一张测试图，以测试用户余额变化、密钥 `quota_used` 和 `usage_logs.actual_cost` 核对实际扣费，并单独检查任务/图片的展示价格。完成后先 GET 核对精确归属，再停用、删除测试密钥并停用测试用户；保留账务和生成证据，不回写客户余额或修改渠道/分组定价。

#### 3.4.2 GIF 线上功能验收补充（2026-11-06）

- `GET /api/v1/user/images/tasks?page=1&page_size=20`：用户 JWT，只返回本人任务。生成 POST 响应丢失时，按专用用户、密钥、分组、模型及唯一提示词精确匹配恢复任务 ID；不重复提交生成。
- `GET /api/v1/keys?search=<唯一名称>&page=1&page_size=20`：用户 JWT，搜索为部分匹配，读取后仍须核对 `name/user_id/group_id`。响应可能含明文密钥，仅在内存筛选，不能直接打印完整响应。
- `GET /api/v1/usage?api_key_id=<测试密钥ID>&page=1&page_size=20`：用户 JWT，服务端校验本人及密钥归属。只投影 `id/user_id/api_key_id/group_id/account_id/model/actual_cost/image_count/billing_status` 等验收字段；`billing_status` 为 `settled` 后再核对余额、额度与费用，嵌套对象可能含凭证，不记录完整响应。
- `GET /api/v1/user/images/:id/download`：用户 JWT，返回图片原始字节及附件文件名。公开预览按 `image.image_url` 读取，不携带任何认证头；R2 URL 可为外部域名，本地存储公开路由为 `/api/v1/user/images/files/*objectKey`。
- 管理员查找专用用户时，`GET /api/v1/admin/users` 可传 `search`、`include_subscriptions=false`、`page`、`page_size`；须精确匹配 `email/username/notes`，不操作其他用户。
- GIF 验收要求基础模型的 `output_formats` 包含 `gif`，下载与预览的字节摘要一致，实际解码得到多个不同画面且帧延时为正。HTTP 200、文件后缀或 MIME 单独不能证明动画有效。

```bash
# 下列变量仅来自本次专用测试用户；生成请求仅提交一次。
curl -fsS -X POST "${BASE}/api/v1/user/images/tasks" \
  -H "Authorization: Bearer ${TEST_USER_JWT}" -H 'Content-Type: application/json' \
  --data-binary @gif-verification-task.json
# JSON: {"mode":"generation","api_key_id":<TEST_KEY_ID>,"group_id":<TEST_GROUP_ID>,
#        "model":"gpt-image-2.6","prompt":"<唯一动画测试提示词>","aspect_ratio":"auto","output_format":"gif"}
curl -fsS "${BASE}/api/v1/user/images/tasks?page=1&page_size=20" \
  -H "Authorization: Bearer ${TEST_USER_JWT}"
curl -fsS "${BASE}/api/v1/user/images/${TEST_IMAGE_ID}/download" \
  -H "Authorization: Bearer ${TEST_USER_JWT}" --output test-animation.gif
```

### 3.5 支付取消频率限制

```
GET /api/v1/admin/payment/config
PUT /api/v1/admin/payment/config
```

PUT 支持部分更新，未提供的字段保留原值。取消限频字段如下：

| 字段 | 说明 |
|------|------|
| `cancel_rate_limit_enabled` | 是否启用 |
| `cancel_rate_limit_max` | 窗口内最大取消次数 |
| `cancel_rate_limit_window` | 窗口长度 |
| `cancel_rate_limit_unit` | `minute` / `hour` / `day` |
| `cancel_rate_limit_window_mode` | `rolling`（滚动）/ `fixed`（固定） |

例如启用滚动 10 分钟最多取消 5 次：用户达到该次数后，在窗口内无法创建新订单；
已有订单的支付、查单、取消流程保持原有行为。操作前备份这五个字段，操作后在两个
线上实例分别 GET 核对。无需重启或部署应用。

```bash
curl -X PUT "${BASE}/api/v1/admin/payment/config" \
  -H "x-api-key: ${KEY}" -H "Content-Type: application/json" \
  -d '{"cancel_rate_limit_enabled":true,"cancel_rate_limit_max":5,"cancel_rate_limit_window":10,"cancel_rate_limit_unit":"minute","cancel_rate_limit_window_mode":"rolling"}'
```

### 4. 用户管理

#### 4.1 用户列表

```
GET /api/v1/admin/users
```

```bash
curl -s "${BASE}/api/v1/admin/users?page=1&page_size=20" -H "x-api-key: ${KEY}"
```

#### 4.2 用户详情

```
GET /api/v1/admin/users/:id
```

```bash
curl -s "${BASE}/api/v1/admin/users/1" -H "x-api-key: ${KEY}"
```

#### 4.2.1 更新用户状态

```
PUT /api/v1/admin/users/:id
```

请求体仅传需要修改的字段。`status` 支持 `active` / `disabled`；封禁使用
`{"status":"disabled"}`，不传 `balance`，保留余额与订单用于核对。

```bash
curl -X PUT "${BASE}/api/v1/admin/users/1" \
  -H "x-api-key: ${KEY}" -H "Content-Type: application/json" \
  -d '{"status":"disabled"}'
```

#### 4.2.2 认证入口 IP 黑名单

```
GET /api/v1/admin/settings/auth-ip-blacklist
PUT /api/v1/admin/settings/auth-ip-blacklist
```

配置字段：`enabled`（总开关）、`rules`（IP/CIDR 字符串数组）、`auto_block`
（`enabled`、`window_minutes`、`register_threshold`、`verify_code_threshold`、
`login_failure_threshold`）。PUT 为完整更新；先 GET 保留全部原规则和自动封禁配置，
追加目标精确 IP 后回写。该配置只保护认证入口，不等同于 Nginx 全站访问封禁。

```bash
curl -s "${BASE}/api/v1/admin/settings/auth-ip-blacklist" -H "x-api-key: ${KEY}"
curl -X PUT "${BASE}/api/v1/admin/settings/auth-ip-blacklist" \
  -H "x-api-key: ${KEY}" -H "Content-Type: application/json" \
  --data-binary @auth-ip-blacklist.json
```

Passion 正式环境使用 `BASE=https://api.passionapi.com`；密钥从本地 `.env` 读取，
不得将实际密钥、目标用户信息或封禁 IP 写入仓库。

#### 4.3 更新用户余额

```
POST /api/v1/admin/users/:id/balance
```

```bash
curl -X POST "${BASE}/api/v1/admin/users/1/balance" \
  -H "x-api-key: ${KEY}" \
  -H "Content-Type: application/json" \
  -d '{"amount": 100, "reason": "充值"}'
```

#### 4.4 查询用户使用记录与费用统计

先按邮箱搜索用户，取得 `user_id`；再使用用量接口查询明细和汇总。日期按 `timezone` 解释，`end_date` 包含当天。

```
GET /api/v1/admin/usage/search-users?q=<邮箱>
GET /api/v1/admin/usage/stats
GET /api/v1/admin/usage
```

常用筛选参数：`user_id`、`model`、`start_date`、`end_date`、`timezone`、`page`、`page_size`、`exact_total`。统计接口可传 `nocache=true` 绕过缓存；明细接口建议 `page_size=1000&exact_total=true`，并按页读取直到结束。明细包含输入/输出及缓存 Token、各项成本、`actual_cost`、`net_actual_cost`、`rate_multiplier`、服务层级、推理强度、上游模型和长上下文计费标记。

```bash
curl -s "${BASE}/api/v1/admin/usage/search-users?q=3384204914%40qq.com" \
  -H "x-api-key: ${KEY}"

curl -s "${BASE}/api/v1/admin/usage/stats?user_id=123&model=gpt-5.6-luna&start_date=2026-09-10&end_date=2026-09-10&timezone=Asia%2FShanghai&nocache=true" \
  -H "x-api-key: ${KEY}"

curl -s "${BASE}/api/v1/admin/usage?user_id=123&model=gpt-5.6-luna&start_date=2026-09-10&end_date=2026-09-10&timezone=Asia%2FShanghai&page=1&page_size=1000&exact_total=true" \
  -H "x-api-key: ${KEY}"
```

不要使用 `GET /api/v1/admin/users/:id/usage` 作为费用分析依据；该接口当前返回占位统计。

---

### 5. 分组管理

#### 5.1 分组列表

```
GET /api/v1/admin/groups
```

```bash
curl -s "${BASE}/api/v1/admin/groups" -H "x-api-key: ${KEY}"
```

#### 5.2 所有分组（不分页）

```
GET /api/v1/admin/groups/all
```

```bash
curl -s "${BASE}/api/v1/admin/groups/all" -H "x-api-key: ${KEY}"
```

#### 5.3 分组详情（含支持模型与分组定价）

```
GET /api/v1/admin/groups/:id
```

返回的 `data` 为分组对象；其中 `model_pricing` 是该分组覆盖的模型定价数组，
`models` 为模型名列表，`input_price`/`output_price` 等价格均按“每 token 的站内额度”保存。
`billing_mode` 可为 `token`、`per_request`、`image` 或 `video`；按 token 模式通常直接填写
输入/输出单 token 价格。分组倍率由 `rate_multiplier` 表示。

```bash
curl -s "${BASE}/api/v1/admin/groups/123" -H "x-api-key: ${KEY}"
```

#### 5.4 更新分组及模型定价

分组支持自定义展示标签 `tag` 和颜色 `tag_color`，普通分组及系统自定义分组均适用：
- `tag`：UTF-8 文字，去掉首尾空白后最多 20 个 Unicode 码点；允许空值，不允许控制字符或换行。
- `tag_color`：`#RRGGBB` 十六进制颜色（大小写均可），或 `""` 使用默认配色。
- 旧标签 `chat`（对话）、`image`（生图）、`airp`（AIRP）保持兼容；未设置颜色时沿用默认配色。
- 创建时两字段均可省略；更新时省略字段保留原值，显式 `""` 清空该字段；清空标签同时清空颜色。
例如 `PUT /api/v1/admin/groups/123` 的请求体 `{"tag":"高速线路","tag_color":"#14B8A6"}` 修改标签及颜色。
标签会在管理列表、分组选择及用户侧分组卡片展示，不影响调度和计费。

```bash
curl -X PUT "${BASE}/api/v1/admin/groups/123" \
  -H "x-api-key: ${KEY}" -H "Content-Type: application/json" \
  -d '{"tag":"高速线路","tag_color":"#14B8A6"}'
```

```
PUT /api/v1/admin/groups/:id
```

请求体字段均可选；只修改定价时建议仅提交 `model_pricing`，避免覆盖其他分组设置。
一旦提供 `model_pricing`，该数组会作为分组完整定价配置写入（不是局部 patch）。每个条目
至少需要一个 `models`，且同一分组内模型不能重复；`id`、`channel_id`、时间戳无需提交。
价格字段使用每 token 的站内额度（例如 2.4 额度/百万 token 应填 `0.0000024`）。

```bash
curl -X PUT "${BASE}/api/v1/admin/groups/123" \
  -H "x-api-key: ${KEY}" \
  -H "Content-Type: application/json" \
  -d '{
    "model_pricing": [
      {
        "platform": "deepseek",
        "models": ["deepseek-chat"],
        "billing_mode": "token",
        "input_price": 0.0000024,
        "output_price": 0.0000036,
        "cache_read_price": 0.0000002,
        "cache_write_price": 0.0000024
      }
    ]
  }'
```

如需同时调整倍率，可在同一请求中增加 `rate_multiplier`；倍率为 `1` 时不额外放大或折扣。
更新成功后返回更新后的分组对象。提交前可使用 `POST /api/v1/admin/groups/pricing-coverage`
预览指定分组/模型的定价覆盖情况（只读校验，不会写入）。

#### 5.5 分组模型候选与白名单

```
GET /api/v1/admin/groups/:id/model-allowlist-candidates
PUT /api/v1/admin/groups/:id
```

候选接口返回 `data.models`，表示配置推导的候选，不保证上游实际可用。
更新字段为 `model_allowlist: {"enabled": true, "models": [...]}`，完整替换该分组白名单；
启用后会限制可请求模型，不仅影响显示。修改时保留原有非生图模型，不能为展示新模型
盲目启用白名单或扩大到其他分组。

```bash
curl -s "${BASE}/api/v1/admin/groups/123/model-allowlist-candidates" \
  -H "x-api-key: ${KEY}"
curl -X PUT "${BASE}/api/v1/admin/groups/123" \
  -H "x-api-key: ${KEY}" -H "Content-Type: application/json" \
  -d '{"model_allowlist":{"enabled":true,"models":["gpt-image-2"]}}'
```

#### 5.6 分组内的账号用户限制（仅超级管理员）

```
GET    /api/v1/admin/groups/:id/account-user-exclusions
POST   /api/v1/admin/groups/:id/account-user-exclusions
DELETE /api/v1/admin/groups/:id/account-user-exclusions/:exclusion_id
```

仅 `role=admin` 可以读取或修改；二级管理员不可查看被限制用户的身份或规则。
规则按内部用户 ID 生效，覆盖该用户现有及后续密钥，但只作用于指定分组。
同一账号在其他分组中的使用不受这条规则影响；删除规则后恢复使用。

GET 支持 `page`、`page_size`，返回普通分页结构
`data.items`、`data.total`、`data.page`、`data.page_size`。每条规则包含
`id`、`group_id`、`account_id`、`account_name`、`user_id`、`user_email`、
`username`、`notes`（用户管理员备注）和 `created_at`。
POST 请求体为 `{"account_id":21,"user_id":7}`，重复提交返回已有规则。
用户必须存在且正常启用，账号必须属于该分组且未删除。

```bash
curl -fsS "${BASE}/api/v1/admin/groups/10/account-user-exclusions?page=1&page_size=20" \
  -H "x-api-key: ${KEY}"
curl -fsS -X POST "${BASE}/api/v1/admin/groups/10/account-user-exclusions" \
  -H "x-api-key: ${KEY}" -H "Content-Type: application/json" \
  -d '{"account_id":21,"user_id":7}'
curl -fsS -X DELETE "${BASE}/api/v1/admin/groups/10/account-user-exclusions/1" \
  -H "x-api-key: ${KEY}"
```

修改与认证缓存失效事件在同一数据库事务中提交，并主动清除该用户的认证缓存。
认证仅在缓存未命中或重新读取密钥时加载规则，查询失败时拒绝继续认证。
这些规则不出现在普通用户、分组或公共快照接口中。

---

#### 5.7 删除来源分组并清理用户自定义模型引用（2026-11-02，本地实现）

`DELETE /api/v1/admin/groups/:id` 删除普通来源分组时，在现有删除事务内同步删除
`user_custom_group_models.source_group_id` 指向它的模型映射，不再因这些引用返回
`CUSTOM_GROUP_SOURCE_IN_USE`。失败时整个事务回滚。

保留用户自定义分组本身、其密钥绑定和其他来源模型；删完最后一个模型后保留空分组，
原密钥不能因此变成可访问默认/公共分组的密钥。历史使用记录、费用及余额不改写。
提交成功后失效受影响用户的认证缓存。并发保存自定义模型会先锁定存活来源分组，
避免删除完成后重新写入失效引用。系统托管分组及 Simple 模式非空账号保护继续生效。
本次仅调整用户自定义模型引用，系统订阅来源编排和 fallback 配置仍沿用其专用管理流程。

示例（只有执行删除操作时才使用；不用于只读排查）：

```bash
curl -fsS -X DELETE "${BASE}/api/v1/admin/groups/${GROUP_ID}" \
  -H "x-api-key: ${KEY}"
```

#### 用户自定义分组验收接口（2026-11-02）

以下为用户 JWT 会话接口，不能用 Admin API Key 冒充用户：

| 方法 | 端点 | 请求和说明 |
|------|------|------------|
| GET | `/api/v1/custom-groups` | 返回当前登录用户的自定义分组列表 |
| GET | `/api/v1/custom-groups/:id` | 仅返回该用户拥有的分组，包括 `models` |
| POST | `/api/v1/custom-groups` | `{ "name":"测试组合", "models":[{"public_model":"测试别名","source_group_id":123,"source_model":"claude-sonnet-4-6"}] }`；来源须启用、对用户开放且模型可用 |
| PUT | `/api/v1/custom-groups/:id` | 可选 `name`、`status`（`active`/`disabled`）、`models`（完整替换）；来源校验同创建 |
| DELETE | `/api/v1/custom-groups/:id` | 有绑定密钥时返回冲突；`?force=true` 会先解除该组的密钥绑定，再删除组。清理测试数据时应先删除专属测试密钥，避免解绑定产生意外回退 |
| POST | `/api/v1/keys` | `{ "name":"测试密钥", "custom_group_id":456, "expires_in_days":1 }` 创建绑定当前用户自定义分组的密钥 |
| GET / DELETE | `/api/v1/keys/:id` | 读取 / 删除当前用户拥有的专属测试密钥 |

所有成功响应继续使用 `{code:0,data:...}` 包装。删除普通来源分组后，自定义组可变为空；其已有密钥保留 `custom_group_id`，不得自动解除绑定。使用独立测试普通用户、独占来源组和随机名称验收，不借用客户身份/密钥，不删除客户分组；最后先删除专属密钥，再删自定义组和来源组并停用测试用户。空组推理验证只检查本地拒绝，不创建真实上游账号、不触发付费请求。

示例（`${USER_JWT}` 仅使用本次专属测试用户的短期会话，不写入文件或日志）：

```bash
curl -fsS "${BASE}/api/v1/custom-groups/${CUSTOM_GROUP_ID}" \
  -H "Authorization: Bearer ${USER_JWT}"
```

### 6. 收益管理客户排除名单

仅主管理员可读取和管理名单，沿用 Admin API 认证。二级管理员只能查看应用排除规则后的收益汇总。名单不影响用户状态、余额扣费、真实使用记录或分组管理统计。

| 方法 | 端点 | 参数与响应 |
|------|------|------------|
| GET | `/api/v1/admin/sub-admin-commissions/exclusions` | `page`、`page_size`；分页返回当前有效名单，字段 `id`、`user_id`、`user_email`、`username`、`notes`（管理员备注）、`started_at`；仅超级管理员可访问 |
| GET | `/api/v1/admin/sub-admin-commissions/exclusions/status` | `user_ids` 为逗号分隔的正整数列表，最多 100 个，返回当前有效名单中的 `{ "user_ids": [123] }`；搜索结果通过此接口判断跨分页状态 |
| POST | `/api/v1/admin/sub-admin-commissions/exclusions` | JSON `{ "user_id": 123 }`；返回当前排除记录，重复添加不会重置开始时间 |
| DELETE | `/api/v1/admin/sub-admin-commissions/exclusions/:user_id` | 移除该客户当前排除状态，返回成功信息；重复移除安全 |

```bash
curl -s "${BASE}/api/v1/admin/sub-admin-commissions/exclusions?page=1&page_size=20" \
  -H "x-api-key: ${KEY}"

curl -s "${BASE}/api/v1/admin/sub-admin-commissions/exclusions/status?user_ids=123,456" \
  -H "x-api-key: ${KEY}"

curl -s -X POST "${BASE}/api/v1/admin/sub-admin-commissions/exclusions" \
  -H "x-api-key: ${KEY}" -H "Content-Type: application/json" \
  -d '{"user_id":123}'

curl -s -X DELETE "${BASE}/api/v1/admin/sub-admin-commissions/exclusions/123" \
  -H "x-api-key: ${KEY}"
```

生效时间由数据库生成，按用量记录 `created_at` 匹配 `[加入时间, 移除时间)`。加入前的收益不变，移除后新用量恢复计入，之前排除期间的收益不会恢复计入。历史区间保留用于统计，不能直接删除区间行。历史分组日桶的 `commission_excluded_cost` 仅供收益计算扣除，原 `actual_cost` 保持全部真实消耗。

收益页只展示月份/日/分组汇总。原 `/api/v1/admin/workbench/commission/days/:date/groups/:group_id/logs` 流水接口已移除；正常管理员用量管理接口保持不变。

#### 收益月报与分组趋势

```
GET /api/v1/admin/workbench/commission/monthly-report?month=2026-10
```

`month` 为可选的 `YYYY-MM`；默认当前月份。主管理员和二级管理员均可访问，
沿用收益工作台的共享分组授权范围，只返回获授权分组的金额汇总，不返回客户身份、
备注或排除名单。响应 `data.days` 是总计逐日数据，`data.groups` 包含
`group_id`、`group_name`、`days`；每日字段为 `date`、`enabled`、`actual_cost`、
`commission_amount`。一次请求供概览、分组趋势及日历复用，不读取完整请求流水。

```bash
curl -fsS "${BASE}/api/v1/admin/workbench/commission/monthly-report?month=2026-10" \
  -H "x-api-key: ${KEY}"
```

**部署 249 迁移后的兼容约束**：启用排除名单前，必须停止旧镜像的后台分组日汇总任务。旧代码重建日桶时不写 `commission_excluded_cost`，可能把排除金额重置为 0。不能将旧应用容器长期运行作为静态资源回退；应单独保留旧静态文件，或先停止旧应用后台任务。应用回退也不能继续使用忽略此字段的旧聚合器。

#### 历史日汇总的在线维护（2026-11-09）

- 当前 Passion 使用独立的 `sub2api-group-usage-rollup.timer` 每小时北京时间 10 分后运行，配置位于 `/etc/systemd/system/`。程序和 SQL 位于 `/opt/sub2api-maintenance/group-usage-rollup/`，仓库源码为 `deploy/maintenance/group_usage_rollup.py`、同名 SQL 和 systemd 模板。
- 持久游标和逐日最新审计位于 `/var/lib/sub2api-group-usage-rollup/`。每次最多追补 7 个漏跑日期，并复核最近两个完整自然日；失败日期保持待处理，成功日期原子推进。首次安装须根据已核验的历史边界显式指定起始日期，不能根据存在零星日桶跳过缺口。
- SQL 逐天读取原始实际扣费，按排除名单的历史生效区间计算 `commission_excluded_cost`，原子发布到 `usage_group_daily_rollups`。每条语句限时 30 秒，聚合完成后短暂取得原生发布水位的 KEY SHARE 栅栏，兼容普通用量写入。空源数据与已有历史冲突、金额非法或发布校验失败时整体回滚。
- 原生 `dashboard_aggregation.group_usage_rollups_enabled` 默认关闭。全局脏水位可能退到很早的日期，直接启用会触发长历史重扫。切回原生维护前，应先协调关闭独立 timer，再核对历史水位和原生任务的资源消耗。
- 排查入口为 `systemctl status sub2api-group-usage-rollup.timer`、`systemctl status sub2api-group-usage-rollup.service` 和 `journalctl -u sub2api-group-usage-rollup.service`。首次修复前备份相关日桶、发布水位、授权口径与配置，备份只保存在服务器。

### 7. 用户支持与一次测试额度（2026-11-01，本地改造）

“管理员页面”工作台 `/admin/workbench?tab=user-support` 内的“用户支持”页签。仅主管理员和单独授权的二级管理员可用，普通用户即使残留授权记录也拒绝。旧 `/admin/user-support` 仅重定向到工作台，不保留独立菜单。主管理员默认可用。支持操作使用 Bearer JWT；授权管理沿用主管理员认证，受限 Admin API Key 不获得此能力。

| 方法 | 端点 | 参数与响应 |
|------|------|------------|
| GET | `/api/v1/admin/workbench/access` | 当前工作台 `{commission,affiliate_leaderboard,user_support,balance_transfer}` 四项布尔能力 |
| GET/PUT | `/api/v1/admin/users/:id/workbench-access` | 仅主管理员读取或保存指定二级管理员三项权限；PUT精确 `{commission:boolean,affiliate_leaderboard:boolean,user_support:boolean}`，同事务保存 |
| GET | `/api/v1/admin/user-support/access` | 当前登录人员的 `{enabled:boolean}`，不发生赠额 |
| POST | `/api/v1/admin/user-support/search` | 精确 `{query:"邮箱片段或用户ID前缀"}`；只读联想，最多8条 `{id,email}`；只匹配有效且未删除的账号，`%`、`_` 按字面匹配 |
| POST | `/api/v1/admin/user-support/lookup` | 精确 `{account:"完整邮箱或用户ID"}`；只读查询，不发放额度、不写领取标记；返回用户ID/邮箱/余额、`eligible/already_received` 资格、各最多10条的使用/报错记录 |
| POST | `/api/v1/admin/user-support/grant` | 精确 `{user_id:123}`；仅点击发送按钮时调用，固定15额度；事务内重新校验权限、账号状态和一次性资格，返回 `{user,trial}`；状态为 `granted/already_received` |
| GET | `/api/v1/admin/users/:id/support-access` | 仅主管理员读取该账号的支持权限 |
| PUT | `/api/v1/admin/users/:id/support-access` | 仅主管理员提交 `{enabled:true/false}`，仅二级管理员可单独授权；不可修改普通用户或主管理员默认能力 |

```bash
curl -fsS "${BASE}/api/v1/admin/user-support/access" \
  -H "Authorization: Bearer ${STAFF_JWT}"
curl -fsS -X POST "${BASE}/api/v1/admin/user-support/search" \
  -H "Authorization: Bearer ${STAFF_JWT}" -H 'Content-Type: application/json' \
  -d '{"query":"customer"}'
curl -fsS -X POST "${BASE}/api/v1/admin/user-support/lookup" \
  -H "Authorization: Bearer ${STAFF_JWT}" -H 'Content-Type: application/json' \
  -d '{"account":"customer@example.com"}'
# 实际赠送操作：仅在工作人员点击发送后调用，不用于搜索、查询或刷新。
curl -fsS -X POST "${BASE}/api/v1/admin/user-support/grant" \
  -H "Authorization: Bearer ${STAFF_JWT}" -H 'Content-Type: application/json' \
  -d '{"user_id":123}'
curl -fsS -X PUT "${BASE}/api/v1/admin/users/123/support-access" \
  -H "x-api-key: ${KEY}" -H 'Content-Type: application/json' \
  -d '{"enabled":true}'
```

搜索和查询均为只读，只有 `/grant` 触发发放；前端查询后显示资格，符合条件时由工作人员点击发送。发送绑定当前查询结果的用户ID，不把模糊输入直接用于赠送。服务端固定15且拒绝金额、任意数量/分页等额外字段。历史已使用 `admin_balance` 正15流水视为已领取；普通充值码不算。永久领取标记独立于可删除兑换流水；唯一约束与同事务钱包增量/赠额账本防止重复、并发和重试再次赠额。gift_balance 增加，不增加累计充值、不触发邀请返利。赠送后独立刷新余额/认证缓存，缓存故障不能把已提交发放报告为失败。

测试额度赠送流水的备注统一为 `测试额度-15刀`，沿用既有手动赠送口径。迁移 `259_support_trial_notes.sql` 仅修正来源为 `support_trial`、已使用正15余额流水、备注精确为 `Support trial credit`，且与非历史永久领取标记的用户/操作人/流水ID对应的记录；不改金额、余额、赠额余额、累计充值或领取状态，其他人工备注保留。

安全数据采用专用白名单：公开模型、客户分组名称、用量/客户扣费/耗时/状态。使用记录和报错以两个紧凑Tab切换。报错记录提供 `group_name`、`status_code`、`error_kind`、分类及 `original_message`；`original_message` 保留字段名，页面标为“原始报错”，保留已记录的文字原因，不展示“已脱敏”或整段隐藏细节的提示。优先提取本次请求的 `error_message`，仅在没有可提取原因时参考 `upstream_error_message`；未知主原因不能被较早上游尝试覆盖。只从审核过的 JSON message/error 位置提取原因，保留参数诊断、内容拦截等原始文字，不用固定模板替换；仅在 message 缺失时返回同一错误对象中已审核的精确 status/code。凭据、地址、项目/组织/账号/渠道/请求标识及资源路径等敏感值统一用 `*` 替换，旧占位符也转为 `*`；请求/调试正文、HTML、堆栈与私钥块不作为原因回显。带引号或 JSON 的正文按可解析边界遮盖；没有可靠边界的明文正文从该字段起遮盖剩余内容，不能用分号或换行猜测结束位置。输出最多2000字符，并限制输入大小、JSON深度和转义层数。输出幂等，仓储和服务层均投影，内部 Ops 原始记录不变；前端在原文下追加“中文说明”，仅用本地审核规则翻译已过滤的公开原因，不调用模型或第三方翻译；技术参数名和 `*` 保留，未知内容明确提示暂无中文翻译，不能仅凭HTTP状态或分类编造原因；不读取或返回原始error_body/upstream_errors，不使用v-html。客户分组名属于有意公开的业务标签，正常名称保留；含明确凭据、地址、内部身份/资源标记或控制字符时整名替换 `[REDACTED]`，不修改分组配置。无标记的任意别名不能自动与公开名称区分，不承诺从公开分组标签中推断并消除所有来源线索。`status_code` 使用日志保存的状态码，不用上游状态码替换，有效范围100–599，缺失/无效为null；流式记录的该值不承诺等于已打开连接的HTTP状态。`error_kind` 仅允许 `request/auth/account_auth/routing/upstream/network/internal/unknown`，对应既有错误阶段类型，未知历史字符串不回显。不返回请求正文、URL/IP/域名、密钥、上游账号/渠道/映射/请求ID/成本等内部信息；无法确认的模型显示未知，不回退内部模型。查询无记录与暂不可用分别表示。授权撤销由后端实时校验。收益管理和邀请排行榜的全部工作台接口分别检查独立能力，不能只隐藏页签。256迁移保留既存二级管理员原两项权限，新升角色默认关闭；用户支持授权不连带开放其它能力。普通用户不增加任何后台登录或身份读取例外。共享收益分组、计算及历史授予日保持原口径。

用户支持模型名展示（2026-11-08）：两类记录统一标为“调用模型”，保留安全的完整公开 `requested_model`（包括业务前缀）。已审核模型支持历史安全前缀；新增模型及别名按该记录来源分组的本地公开声明核对，不请求上游、不回显映射目标。仓储上下文仅内部使用，不序列化到 API，服务层再次投影；两类面板合并最多20个来源分组，目录读取限时5秒。敏感值、缺失 requested_model、已删除且无法确认的别名显示未知，不回退内部 `model`。不改计费、路由、权限或原始记录。

使用记录新增只读 `usage.items[].output_tps`，为可空数值，按公开输出 Token × 1000 ÷ `duration_ms` 计算，包含首字等待时间，不再次叠加推理 Token。仅输出 Token 和总耗时均为正值、无图片数量或图片输出 Token、非图片计费，且请求类型为 sync/stream/ws_v2/cyber 时提供；未上报输出、Live、未知请求类型及无效数据返回 null。已有正值估算和无来源的历史公开输出沿用既有显示口径。前端保留一位小数和 `tok/s` 单位，null 显示横线；不额外返回图片、请求类型或 Token 来源等内部元数据，不改计费或用量记录。

### 7.1 站内客服与试吃审核（2026-12-02，本地实现）

用户入口为登录后页面右下角的悬浮客服球，旧链接 `/support` 跳转至仪表盘并展开客服。聊天窗收起与切换页面保留本次会话，切换账号后清空；首次展开才加载状态，收起时暂停审核状态轮询。后台入口 `/admin/workbench?tab=trials`。默认开放试吃、金额15，主管理员可配置1至1000的整数额度及客服AI。二级管理员沿用 `user_support` 授权查看与审核，配置仅主管理员可改。接口均使用 Bearer JWT。

| 方法 | 端点 | 参数与响应 |
|------|------|------------|
| GET | `/api/v1/support` | 返回 `enabled/amount/ai_enabled/application`，同时初始化已有签到浏览器身份cookie |
| POST | `/api/v1/support/claim` | 精确 `{}`；复用签到关联风险规则，低风险自动发放，有风险进入人工审核 |
| POST | `/api/v1/support/chat` | `{message,history:[{role,content}]}`，返回 `reply/mode/suggest_claim`；未配置AI或请求失败时使用内置FAQ |
| GET | `/api/v1/admin/trials` | 可选 `status/q/from/to/page/page_size`，返回列表与待审核数；日期按北京时间包含首尾日 |
| GET/PUT | `/api/v1/admin/trials/config` | 读取或保存 `enabled/amount/ai_base_url/ai_model/ai_api_key/clear_ai_key`；读取仅返回 `ai_key_configured`，不回传密钥 |
| GET | `/api/v1/admin/trials/:id` | 查看申请、风险原因与关联账号 |
| POST | `/api/v1/admin/trials/:id/review` | `{decision:"approve"或"reject",reason:"审核说明"}`；同决定重试幂等，冲突决定返回409 |

领取、人工审核、旧用户支持入口与QQ机器人共用永久领取标记和事务赠额，历史 `admin_balance` 正15记录视为已领取。待审核或已拒绝申请不能从旧入口绕过。申请保留提交时金额，后台调整金额不影响已有申请。赠额增加 `gift_balance`，不计累计充值或邀请资格。迁移 `289_onsite_trial_support.sql` 建表并回填历史领取。

AI配置使用兼容OpenAI的公网HTTPS地址、模型和密钥，聊天不保存到数据库。模型仅答疑和引导领取，发放由服务端确定性规则完成。配置保存于 `onsite_support_config`，不得输出或提交密钥。

### 8. 分组模型探测（2026-11-02，本地实现）

工作台入口 `/admin/workbench?tab=model-probes`，复用 `user_support` 权限：主管理员默认可用，二级管理员需用户支持授权。接口仅接受工作人员 Bearer JWT；普通用户和受限 Admin API Key 不获得该能力。每次请求实时校验有效账号与权限，不开放账号管理接口。

| 方法 | 端点 | 参数与响应 |
|------|------|------------|
| GET | `/api/v1/admin/model-probes/groups` | 返回 `{items:[{id,name,platform}]}`，取当前账号普通 API 密钥页可绑定分组与超级管理员探测配置的交集；只接受通用可选 `timezone` 查询参数 |
| GET | `/api/v1/admin/model-probes/groups/:id/models` | 返回 `{group:{id,name,platform},items:[{id}]}`，已开放分组返回当前公开目录中的全部安全模型与别名，无需逐模型配置 |
| POST | `/api/v1/admin/model-probes/run` | 精确 JSON `{group_id:123,model:"公开模型名"}`；返回 `{group_id,model,status,duration_ms,started_at,error_code?}` |
| GET | `/api/v1/admin/model-probes/config/groups` | 仅超级管理员，返回可配置的活跃分组 `{items:[{id,name,platform,enabled}]}`；配置范围不授予实际探测分组权限 |
| PUT | `/api/v1/admin/model-probes/config/groups` | 仅超级管理员，精确 JSON `{groups:[{group_id:123,enabled:true}]}`，原子保存最多500个分组的变更；返回 `{items:[{group_id,enabled}]}`。未提交分组保持原值 |
| GET | `/api/v1/admin/model-probes/config/groups/:id` | 仅超级管理员，返回 `{group:{id,name,platform},enabled}`，不查询模型目录 |
| PUT | `/api/v1/admin/model-probes/config/groups/:id` | 仅超级管理员，精确 JSON `{enabled:true/false}`，返回 `{group_id,enabled}`；`false` 关闭该组探测 |

```bash
curl -fsS "${BASE}/api/v1/admin/model-probes/groups" \
  -H "Authorization: Bearer ${STAFF_JWT}"
curl -fsS "${BASE}/api/v1/admin/model-probes/groups/${GROUP_ID}/models" \
  -H "Authorization: Bearer ${STAFF_JWT}"
# 实际探测：会调用该分组调度选中的上游，仅在工作人员主动探测时执行。
curl -fsS -X POST "${BASE}/api/v1/admin/model-probes/run" \
  -H "Authorization: Bearer ${STAFF_JWT}" -H 'Content-Type: application/json' \
  --data '{"group_id":123,"model":"gemini-2.5-flash"}'
# 超级管理员只选择开放的分组，开放后可探测该组实时公开目录中的模型。
curl -fsS "${BASE}/api/v1/admin/model-probes/config/groups" \
  -H "Authorization: Bearer ${SUPER_ADMIN_JWT}"
curl -fsS -X PUT "${BASE}/api/v1/admin/model-probes/config/groups/${GROUP_ID}" \
  -H "Authorization: Bearer ${SUPER_ADMIN_JWT}" -H 'Content-Type: application/json' \
  --data '{"enabled":true}'
# 批量仅提交有变化的分组，单次SQL原子写入，防止出现部分保存。
curl -fsS -X PUT "${BASE}/api/v1/admin/model-probes/config/groups" \
  -H "Authorization: Bearer ${SUPER_ADMIN_JWT}" -H 'Content-Type: application/json' \
  --data '{"groups":[{"group_id":123,"enabled":true},{"group_id":124,"enabled":false}]}'
```

分组可见范围直接复用 `APIKeyService.GetAvailableGroups(当前登录账号ID)`：活跃公开组按账号公开组限制筛选，专属组需显式授权，订阅组需有效订阅；管理员角色不额外扩大范围。不借其他客户身份。列表、模型查询与执行均实时检查同一范围，不可见分组 ID 统一拒绝且不读取模型目录或调用上游；授权/订阅查询失败时不回退完整管理员列表。

可探测范围由超级管理员在“配置探测分组”中勾选分组，保存后开放该组实时公开目录中的全部安全模型；新增公开模型随目录更新，无需再次逐模型勾选。采用按分组独立的设置项 `admin_model_probe_group_<id>`，v2为 `{version:2,enabled:true/false}`。旧v1有效非空模型配置视为该分组已开放，旧空列表及未配置仍关闭；损坏配置读取失败时拒绝探测，不自动放行。配置不改分组计费或普通用户模型目录。配置入口仅 `admin` 可见，接口仅接受JWT并实时核对有效、未删除的 `admin` 身份，二级管理员即使具有用户支持权限也不能读取或保存配置。请求体最大64KiB，批量最多500个不同分组，只写变化项；配置查询和保存不请求模型目录或探测上游。执行时仍验证实时分组公开目录，并在目录查询后再次检查分组是否开放，关闭后旧页面不能继续发起探测。配置改变不追溯取消已经开始的原生探测。部署此限制时两个入口的所有活跃应用实例均须更新；旧版本无法读取v2，不能长期混合运行。

每个模型重新核对分组和公开目录，绑定操作者在实际来源分组内的账号排除规则，按实际路由、模型映射与用户请求调度选取账号。取得业务并发槽后调用同一生产转发服务；失败时沿用各渠道的同账号重试、失败账号排除、切号上限和首字超时规则，成功即结束，不逐一检测所有账号。首字策略在本次探测内冻结，换号不重置总预算；已输出正文或已接受异步任务后不重放请求。状态为 `success/failed/timeout/cancelled/unsupported`；只有明确的成功结束事件才能判定成功，空响应和中途断流不能算成功。服务端限时120秒，前端单次请求限时180秒，批量最多3个并发，支持停止、重试和切组取消。结果只返回公开模型、闭集状态与静态原因，不返回上游账号、真实映射、地址、凭据、原始报错或生成内容。探测可能产生上游费用和账号健康状态更新；不使用客户密钥、钱包或客户用量账单，也不代表某个客户的余额、订阅或密钥权限验收。

## 注意事项

1. **前端必须打包进镜像**：使用 `docker build` 在构建服务器（`us-asaki-root`）上构建，Dockerfile 会自动编译前端并 embed 到后端二进制中，构建完成后通过 `docker save | docker load` 传输到生产服务器（`clicodeplus`）

2. **镜像标签**：docker-compose.yml 使用 `weishaw/sub2api:latest`，本地构建后需要 `docker tag` 覆盖

3. **Windows 换行符问题**：已通过 `.gitattributes` 解决，确保 `*.sql` 文件始终使用 LF

4. **版本号管理**：`backend/cmd/server/VERSION` 与实际已合入的上游版本一致；定制发布用提交号和唯一镜像标签区分，不追加第四段版本或覆盖官方标签

5. **合并冲突**：合并上游新版本时，重点关注以下文件可能的冲突：
   - `backend/internal/service/antigravity_gateway_service.go`
   - `backend/internal/service/gateway_service.go`
   - `backend/internal/pkg/antigravity/request_transformer.go`

---

## Go 代码规范

### 1. 函数设计

#### 单一职责原则
- **函数行数**：单个函数常规不应超过 **30 行**，超过时应拆分为子函数。若某段逻辑确实不可拆分（如复杂的状态机、协议解析等），可以例外，但需添加注释说明原因
- **嵌套层级**：避免超过 3 层嵌套，使用 early return 减少嵌套

```go
// ❌ 不推荐：深层嵌套
func process(data []Item) {
    for _, item := range data {
        if item.Valid {
            if item.Type == "A" {
                if item.Status == "active" {
                    // 业务逻辑...
                }
            }
        }
    }
}

// ✅ 推荐：early return
func process(data []Item) {
    for _, item := range data {
        if !item.Valid {
            continue
        }
        if item.Type != "A" {
            continue
        }
        if item.Status != "active" {
            continue
        }
        // 业务逻辑...
    }
}
```

#### 复杂逻辑提取
将复杂的条件判断或处理逻辑提取为独立函数：

```go
// ❌ 不推荐：内联复杂逻辑
if resp.StatusCode == 429 || resp.StatusCode == 503 {
    // 80+ 行处理逻辑...
}

// ✅ 推荐：提取为独立函数
result := handleRateLimitResponse(resp, params)
switch result.action {
case actionRetry:
    continue
case actionBreak:
    return result.resp, nil
}
```

### 2. 重复代码消除

#### 配置获取模式
将重复的配置获取逻辑提取为方法：

```go
// ❌ 不推荐：重复代码
logBody := s.settingService != nil && s.settingService.cfg != nil && s.settingService.cfg.Gateway.LogUpstreamErrorBody
maxBytes := 2048
if s.settingService != nil && s.settingService.cfg != nil && s.settingService.cfg.Gateway.LogUpstreamErrorBodyMaxBytes > 0 {
    maxBytes = s.settingService.cfg.Gateway.LogUpstreamErrorBodyMaxBytes
}

// ✅ 推荐：提取为方法
func (s *Service) getLogConfig() (logBody bool, maxBytes int) {
    maxBytes = 2048
    if s.settingService == nil || s.settingService.cfg == nil {
        return false, maxBytes
    }
    cfg := s.settingService.cfg.Gateway
    if cfg.LogUpstreamErrorBodyMaxBytes > 0 {
        maxBytes = cfg.LogUpstreamErrorBodyMaxBytes
    }
    return cfg.LogUpstreamErrorBody, maxBytes
}
```

### 3. 常量管理

#### 避免魔法数字
所有硬编码的数值都应定义为常量：

```go
// ❌ 不推荐
if retryDelay >= 10*time.Second {
    resetAt := time.Now().Add(30 * time.Second)
}

// ✅ 推荐
const (
    rateLimitThreshold       = 10 * time.Second
    defaultRateLimitDuration = 30 * time.Second
)

if retryDelay >= rateLimitThreshold {
    resetAt := time.Now().Add(defaultRateLimitDuration)
}
```

#### 注释引用常量名
在注释中引用常量名而非硬编码值：

```go
// ❌ 不推荐
// < 10s: 等待后重试

// ✅ 推荐
// < rateLimitThreshold: 等待后重试
```

### 4. 错误处理

#### 使用结构化日志
优先使用 `slog` 进行结构化日志记录：

```go
// ❌ 不推荐
log.Printf("%s status=%d model_rate_limit_failed model=%s error=%v", prefix, statusCode, modelName, err)

// ✅ 推荐
slog.Error("failed to set model rate limit",
    "prefix", prefix,
    "status_code", statusCode,
    "model", modelName,
    "error", err,
)
```

### 5. 测试规范

#### Mock 函数签名同步
修改函数签名时，必须同步更新所有测试中的 mock 函数：

```go
// 如果修改了 handleError 签名
handleError func(..., groupID int64, sessionHash string) *Result

// 必须同步更新测试中的 mock
handleError: func(..., groupID int64, sessionHash string) *Result {
    return nil
},
```

#### 测试构建标签
统一使用测试构建标签：

```go
//go:build unit

package service
```

### 6. 时间格式解析

#### 使用标准库
优先使用 `time.ParseDuration`，支持所有 Go duration 格式：

```go
// ❌ 不推荐：手动限制格式
if !strings.HasSuffix(delay, "s") || strings.Contains(delay, "m") {
    continue
}

// ✅ 推荐：使用标准库
dur, err := time.ParseDuration(delay) // 支持 "0.5s", "4m50s", "1h30m" 等
```

### 7. 接口设计

#### 接口隔离原则
定义最小化接口，只包含必需的方法：

```go
// ❌ 不推荐：使用过于宽泛的接口
type AccountRepository interface {
    // 20+ 个方法...
}

// ✅ 推荐：定义最小化接口
type ModelRateLimiter interface {
    SetModelRateLimit(ctx context.Context, id int64, modelKey string, resetAt time.Time) error
}
```

### 8. 并发安全

#### 共享数据保护
访问可能被并发修改的数据时，确保线程安全：

```go
// 如果 Account.Extra 可能被并发修改
// 需要使用互斥锁或原子操作保护读取
func (a *Account) GetRateLimitRemainingTime(model string) time.Duration {
    a.mu.RLock()
    defer a.mu.RUnlock()
    // 读取 Extra 字段...
}
```

### 9. 命名规范

#### 一致的命名风格
- 常量使用 camelCase：`rateLimitThreshold`
- 类型使用 PascalCase：`AntigravityQuotaScope`
- 同一概念使用统一命名：`Threshold` 或 `Limit`，不要混用

```go
// ❌ 不推荐：命名不一致
antigravitySmartRetryMinWait    // 使用 Min
antigravityRateLimitThreshold   // 使用 Threshold

// ✅ 推荐：统一风格
antigravityMinRetryWait
antigravityRateLimitThreshold
```

### 10. 代码审查清单

在提交代码前，检查以下项目：

- [ ] 函数是否超过 30 行？（不可拆分的逻辑除外，需注释说明）
- [ ] 嵌套是否超过 3 层？
- [ ] 是否有重复代码可以提取？
- [ ] 是否使用了魔法数字？
- [ ] Mock 函数签名是否与实际函数一致？
- [ ] 测试是否覆盖了新增逻辑？
- [ ] 日志是否包含足够的上下文信息？
- [ ] 是否考虑了并发安全？

---

### 无损部署提速（2026-11-29）

- 镜像上传前生成 SHA-256，上传后在服务器复核再执行 `docker load`。将本次发布使用的 `deploy/rolling_deploy.py` 上传至生产服务器，执行 `python3 /tmp/rolling_deploy.py <commit> --version <version> --image <image> --old-version <old-version> --old-rev <old-rev>`。目标使用完整提交，当前版本使用容器名中的 9 位提交前缀。追加 `--check` 可预检现网容器和路由，预检不启动容器或重载 Nginx。
- 脚本从 Nginx 读取当前路由，由 Docker 分配候选实例的回环端口。两个候选并行启动，启动前核对环境和挂载，切换前核对健康和完整提交。直连、主站和状态页逐个切换，每次等待新 Nginx worker 就绪。主站和直连同时验证新旧入口资源，旧实例用于静态资源回退。
- 发布通过 `/var/lock/sub2api-deployment.lock` 串行化。切换前写入路由备份与恢复记录，切换验证失败时恢复已修改的路由。发布进程异常终止后，下次执行会先核对恢复记录，再处理未完成的切换。候选实例沿用共享数据库，滚动发布期间 SQL 迁移需兼容新旧应用版本。Nginx 回退只恢复流量路由。
- 发布记录位于 `/opt/sub2api-releases/<version>-<rev>/deployment-result.json`，包含预检、候选并行启动、路由切换和整体耗时。镜像构建及上传发生在脚本运行前。

## CI 检查与发布门禁

### GitHub Actions 检查项

本项目有 4 个 CI 任务，**任何代码推送或发布前都必须全部通过**：

| Workflow | Job | 说明 | 本地验证命令 |
|----------|-----|------|-------------|
| CI | `test` | 单元测试 + 集成测试 | `cd backend && make test-unit && make test-integration` |
| CI | `golangci-lint` | Go 代码静态检查（golangci-lint v2.7） | `cd backend && golangci-lint run --timeout=5m` |
| Security Scan | `backend-security` | govulncheck + gosec 安全扫描 | `cd backend && govulncheck ./... && gosec -severity high -confidence high ./...` |
| Security Scan | `frontend-security` | pnpm audit 前端依赖安全检查 | `cd frontend && pnpm audit --prod --audit-level=high` |

### 向上游提交 PR

PR 目标是上游官方仓库，**只包含通用功能改动**（bug fix、新功能、性能优化等）。

**以下文件禁止出现在 PR 中**（属于我们 fork 的定制化内容）：
- `CLAUDE.md`、`AGENTS.md` — 我们的开发文档
- `backend/cmd/server/VERSION` — 我们的版本号文件
- UI 定制改动（GitHub 链接移除、微信客服按钮、首页定制等）
- 部署配置（`deploy/` 目录下的定制修改）

**PR 流程**：
1. 从 `develop` 创建功能分支，只包含要提交给上游的改动
2. 推送分支后，**等待 4 个 CI job 全部通过**
3. 确认通过后再创建 PR
4. 使用 `gh run list --repo touwaeriol/sub2api --branch <branch>` 检查状态

### 自有分支推送（develop / main）

推送到我们自己的 `develop` 或 `main` 分支时，包含所有改动（定制化 + 通用功能）。

**推送前必须在本地执行全部 CI 检查**（不要等 GitHub Actions）：

```bash
# 确保 Go 工具链可用（macOS homebrew）
export PATH="/opt/homebrew/bin:$HOME/go/bin:$PATH"

# 1. 单元测试（必须）
cd backend && make test-unit

# 2. 集成测试（推荐，需要 Docker）
make test-integration

# 3. golangci-lint 静态检查（必须）
golangci-lint run --timeout=5m

# 4. gofmt 格式检查（必须）
gofmt -l ./...
# 如果有输出，运行 gofmt -w <file> 修复
```

**推送后确认**：
1. 使用 `gh run list --repo touwaeriol/sub2api --branch <branch>` 检查 GitHub Actions 状态
2. 确认 CI 和 Security Scan 两个 workflow 的 4 个 job 全部绿色 ✅
3. 任何 job 失败必须立即修复，**禁止在 CI 未通过的状态下继续后续操作**

### 发布版本

1. 本地执行上述全部 CI 检查通过
2. 核对 `backend/cmd/server/VERSION` 与已合入的上游版本一致，提交并推送；定制修复不递增版本号
3. 推送后确认 GitHub Actions 的 4 个 CI job 全部通过
4. **CI 未通过时禁止部署** — 必须先修复问题
5. 使用 `gh run list --repo touwaeriol/sub2api --limit 10` 确认状态

### 常见 CI 失败原因及修复
- **gofmt**：struct 字段对齐不一致 → 运行 `gofmt -w <file>` 修复
- **golangci-lint**：未使用的变量/导入 → 删除或使用 `_` 忽略
- **test 失败**：mock 函数签名不一致 → 同步更新 mock
- **gosec**：安全漏洞 → 根据提示修复或添加例外

---

## PR 描述格式规范

所有 PR 描述使用中英文同步（先中文、后英文），包含以下三个部分：

### 模板

```markdown
## 背景 / Background

<一两句说明问题现状或触发原因>

<English version of the background>

---

## 目的 / Purpose

<本次改动要解决的问题或达到的目标>

<English version of the purpose>

---

## 改动内容 / Changes

### 后端 / Backend

- **改动点 1**：说明
- **改动点 2**：说明

---

- **Change 1**: description
- **Change 2**: description

### 前端 / Frontend

- **改动点 1**：说明
- **改动点 2**：说明

---

- **Change 1**: description
- **Change 2**: description

---

## 截图 / Screenshot（可选）

ASCII 示意图或实际截图
```

### 规范要点

- **标题**：使用 conventional commits 格式，如 `feat(scope): description`
- **中英文顺序**：同一段落先中文后英文，用空行分隔，不用 `---` 分割同段内容
- **改动分类**：按 Backend / Frontend / Config 等模块分组，先列中文要点再列英文要点
- **截图/示意图**：有 UI 变动时必须附上，可用 ASCII 示意布局
- **目标分支**：提交到 `touwaeriol/sub2api` 的 `main` 分支

### QQ 邮箱数字账号限制（2026-11-28）

- 管理员注册设置增加 `registration_qq_numeric_only`，默认关闭。`PUT /api/v1/admin/settings` 可传布尔值，省略时保留现值，`GET /api/v1/admin/settings` 与公共设置返回当前值。
- 开启后，`qq.com` 邮箱的账号部分仅接受 ASCII 数字，字母别名、加号别名和全角数字被拒绝。其他域名继续遵守既有后缀白名单。仅允许数字 QQ 邮箱时同时将白名单设为 `@qq.com`。
- 注册、注册验证码、OAuth 新账号补全与邮箱绑定统一执行后端校验，返回 `QQ_EMAIL_NUMERIC_REQUIRED` 及中文提示。现有账号登录不受该注册校验影响。
- 邮箱验证码注册在点击“继续”时调用发送接口，先校验邮箱限制和重复注册。已注册邮箱及已占用别名返回 `EMAIL_EXISTS`，前端留在注册页显示中文提示，不进入验证码页。只有检查通过的新邮箱才入队发信。此入口按产品要求明确提示邮箱已注册，保留既有验证码和限流保护。
- 公开设置接口和 HTML 注入设置都必须返回实际的 `registration_qq_numeric_only`。返回 DTO 时显式赋值，避免数据库已启用限制、前端却收到默认 `false`。注册页读取后在点击“继续”时先拦截非纯数字 QQ 邮箱，发信接口继续执行后端校验。
- 进入验证码页时复用已发送状态及绝对截止时间，刷新页面不自动重复发信，手动重发后更新截止时间。发送时已消费的人机验证凭据不写入注册草稿。旧草稿和 OAuth 补全流程保持兼容。

### 更新日志生成与审核规则

- 更新日志以实际部署为触发点，普通 `git commit` 或普通 `git push` 不直接生成日志。
- 每次部署必须携带实际部署 commit，并根据上一次部署到当前部署之间的提交摘要生成待审核内容。
- 同一版本多次部署必须合并到同一条版本日志中，`版本号 + commit` 幂等，部署重试和服务重启不能重复追加。
- 管理员审核页按版本展示一条合并后的富文本草稿，超级管理员审核通过后才对用户端发布。
- 后续新增部署流程前先阅读 `docs/release-notes-policy.md`，并保持上述规则。
