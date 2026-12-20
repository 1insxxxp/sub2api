# 用户管理接口优化

## 范围

本次只优化管理员用户列表、平台额度读取和用户批量用量查询。余额、权限、
订阅、倍率和额度读取仍使用原数据。计费、账号调度、模型转发和 SSE 参数保持原样。
未启用用户仪表盘历史汇总任务，也未调整独立状态站。

最近调用倒序使用最多 4096 条近期日志筛选候选用户。只有候选数量及时间边界能
证明覆盖完整分页时才缩小范围。其他情况保留原始精确排序，包括升序、深分页、
低活跃度筛选以及边界时间相同的情况。排序与筛选共享同一条 SQL 的数据快照。

用户用量查询按用户读取索引，并先按分组和账号汇总，再解析当前平台归属。
保留原有最近 30 天、今日、正费用记录和复合分组的平台规则。
平台额度列从逐用户请求改为一次批量读取，沿用 `users.quotas.read` 权限。
切页或离开页面会取消旧请求。列表不再等待自定义字段定义返回。

## 独立索引准备

`maintenance/admin_users_usage_index.sql` 是独立维护脚本，不在应用启动迁移中执行。
发布前需要核对目标数据库、已有索引定义、可用磁盘、复制状态和实时负载。
在恢复库约 1136 万条日志上，本次索引已完成验证，大小约 637MB。
实际大小和耗时须在目标环境重新测量。

脚本使用 `CREATE INDEX CONCURRENTLY`、单个维护进程、64MB 维护内存和 500ms 锁等待。
它不修改业务行，也不删除已有索引。构建仍会读取大表并产生 I/O 和 WAL，
不能视为没有资源开销。选择低负载窗口，观察 API 延迟、磁盘、WAL、复制延迟和索引进度。
出现异常应取消本次构建并检查残留索引，不自动终止其他会话。

使用专用维护连接运行，不附加 `--single-transaction`。

```sh
psql -X --file=deploy/maintenance/admin_users_usage_index.sql
```

运行结束核对 `indisvalid`、`indisready` 均为真，定义包含 `(user_id, created_at)`、
`INCLUDE (actual_cost, group_id, account_id)` 和 `WHERE actual_cost > 0`。
若构建被取消或失败，先检查错误及 `pg_index`。确认只有本次新建索引无效时，
可以单独 `DROP INDEX CONCURRENTLY public.idx_usage_logs_user_created_platform_cost` 后重试。
不要删除既有用户时间索引或重建日志表。新增索引有存储和写入维护成本，
上线后仍需观察日志写入延迟，不能据本机读取基准承诺生产零开销。

没有这个索引时代码仍能正确返回数据，但无法承诺批量用量查询达到同等速度。
本次没有给余额等实时字段增加缓存，用量接口原有 30 秒快照缓存保持原样。

## 本地验证

日常单元测试沿用本机并发限制。

```sh
cd backend
go test -p 2 -tags unit ./internal/repository ./internal/handler/admin ./internal/pkg/adminaccess
```

带 `localprobe` 标签的测试默认跳过。显式启用后还会校验数据库必须为
`127.0.0.1:55429`。从本机环境文件加载连接信息，禁止输出凭据。

```sh
source /Users/alien/Documents/sub2/.local-dev/env-restored
SUB2API_USER_LIST_LOCAL_PROBE=1 go test -p 2 -tags localprobe ./internal/repository \
  -run 'TestUserListRecentWindowCorrectnessLocal|TestUserListRestoredPerformanceLocal|TestAdminUsersHTTPLocal' -count=1 -v
```

正确性测试只写会话临时表并回滚。恢复库对照查询为只读，比较用户排序、分页和
每个平台的精确费用。HTTP 基准包含真实处理器、服务、数据库读取和 JSON 序列化，
不包含认证、Redis 并发查询、网络、Nginx 或浏览器渲染耗时。日志仅记录耗时与数量。

2026-12-20 本地恢复库测量，用户约 10486 个，日志约 1136 万条。

| 项目 | 结果 |
| --- | --- |
| 原用量 SQL，缺少新索引 | 16.1–17.9 秒 |
| 新用量 SQL，缺少新索引 | 3.8–13.3 秒 |
| 新用量 SQL，具备新索引 | 103–118ms |
| 用户列表处理器，首页 50 条，最近调用倒序 | 首次 31–58ms，随后约 6–12ms |
| 平台额度批量处理器，50 个用户 | 首次 3–12ms，随后约 0.4–0.6ms |
| 用量批量处理器，50 个用户 | 未命中快照 125–454ms，原有快照命中约 0.1–0.3ms |
| 用户列表其他入口 | 注册时间、余额、状态筛选约 9–13ms，最近调用升序约 26ms，未命中搜索约 70ms |
| 按最近 30 天用量排序 | 总费用约 637ms，Gemini 费用约 584ms |

以上是本机样本结果，未清空系统或数据库缓存。不能外推为生产 P95，
也不能承诺任意数据量、筛选或用量排序都具有相同延迟。
生产发布后需使用只读实际请求重新验证，并对比 API 转发和日志写入表现。
