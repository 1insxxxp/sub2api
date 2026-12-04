# QQ 群模型监控后台管理实施计划

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 在 Sub2API 管理后台集中配置 QQ 群模型监控，并让 QQ 机器人安全同步配置、回报运行状态。

**Architecture:** 配置以 Sub2API 为权威来源，按群保存目标模型、启停状态与更新时间。后台使用现有 Vue 管理页面调用超级管理员 API；机器人使用专用 bearer 凭证只读获取配置并上报每群最近状态，机器人继续执行探测和 QQ 推送。接口采用版本/更新时间轮询，机器人保留最后一次成功配置；不共享数据库、不允许机器人写监控设置。

**Tech Stack:** 现有 Go/Gin、Ent/PostgreSQL/Redis、Vue 3/TypeScript、AstrBot Python 插件。

---

### Task 1: 选定配置存储与机器人认证方式

**Files:** backend settings/repository/service/handler/routes；相关 tests。

1. 检查现有设置存储的并发更新和机密配置模式。
2. 给群监控配置定义严格 DTO：group_id、origin、models、enabled；验证模型名、去重、数量与长度上限。
3. 增加仅机器人凭证可访问的 GET config 和 POST status API；管理员读写 API 仅限超级管理员。
4. 机器人凭证用服务端配置的独立随机 secret，常量时间比较；响应不含其他敏感设置。
5. 测试权限、校验、并发写入、损坏配置拒绝及 status 上报。

### Task 2: 管理后台监控设置页

**Files:** `frontend/src/views/admin/QQModelMonitorView.vue`（或按现有导航选择合适位置）；`frontend/src/api/admin/qqModelMonitor.ts`；路由、菜单、i18n、测试。

1. 展示群列表、监控模型、启停状态、机器人最近同步/探测状态。
2. 支持按群编辑模型列表，追加、移除、去重与保存；保存前校验完整模型 ID。
3. 显示保存结果及机器人离线/状态过期提示，不展示机器人凭证。
4. 覆盖 API 类型和关键 UI 测试，兼容深浅色与移动端。

### Task 3: QQ 机器人改为同步配置

**Files:** `plugins/astrbot_plugin_passion_admin/main.py`、配置 schema、对应 tests。

1. 添加独立同步地址与机器人密钥配置项。
2. 启动后及定期轮询 Sub2API 配置；仅配置版本变化时替换内存任务。
3. 远端可用时优先使用 Sub2API 配置；失败时保留最后一次成功配置，不清空现有任务。
4. 每群定时任务完成后上报安全摘要：群 ID、配置版本、时间、模型状态；不发送异常原文或密钥。
5. 兼容机器人旧本地 JSON 配置作为首次同步前的 fallback；同步成功后不再把本地文件当权威源。
6. 测试轮询、失败回退、任务替换、状态上报与凭证不泄漏。

### Task 4: 本地联调与交付

1. 运行 Python 相关测试。
2. 按本机 AGENTS 规则检查其他同项目重型测试，串行运行涉及的 Go 测试及前端 typecheck/UI tests；全量检查最多各一组。
3. 在现有本地运行服务中验证管理员页读取和保存、机器人同步、一个群状态上报、配置重启持久化。
4. 不部署服务器；交付本地分支、访问页面路径和联调结果。
