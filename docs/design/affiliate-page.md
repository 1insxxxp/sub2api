# 个人返利页面

适用于 `/affiliate`，实现位于 `frontend/src/views/user/AffiliateView.vue`。沿用 Passion UI 的中性主操作、字体、细分隔线、主题变量和紧凑间距。金额、资格、等级、奖励和转入仍以原接口为准。

## 布局与组件

页面使用单个 `PPageHeader`，右侧保留一个复制邀请链接操作。手机端使用同一入口，随内容正常滚动。

顶部通过四列 `PMetricCard` 和 `PStat` 展示可用返利、累计返利、邀请人数和返利比例。可用返利与转入按钮放在同一区域，冻结金额放在累计返利下。内容宽度不足 855px 时切换为两列。金额最多保留两位小数，沿用既有货币格式。

邀请工具与等级进度在宽屏左右并排，分为两个独立工作区，以间距和细边框区分。内容宽度不足 855px 时上下排列。邀请码、邀请链接和推广文案允许换行，复制操作保留完整原文。等级组件使用 `AffiliateTierIdentity`，通过可选的 `collapsible` 属性启用原生 `details` 规则折叠。属性默认关闭，其他调用继续完整展示规则。

下方复用 `PTabs`，默认展示邀请用户，另提供里程碑奖励与返利规则。奖励为空或活动已到期时移除奖励页签。用户正停留在奖励页签且活动到期时，自动切回邀请用户，避免空白面板。已挂载的非当前面板通过 `hidden` 隐藏，不额外请求数据。

邀请用户桌面端复用 `PTable`，手机端复用 `PRecordCard` 并使用行分隔。列表继续只展示掩码邮箱、达标状态和注册时间。奖励卡保留已领取、可领取和待达标三个状态。规则以定义列表展示，邀请步骤可展开。

## 业务与交互边界

- 页面继续调用 `getAffiliateDetail`、`transferAffiliateQuota` 和 `claimAffiliateReward`，不增加新的写接口或调整金额算法。
- 转入和领取继续保留提交锁。余额为零、负数、正在加载或读取失败时禁止转入，失败重试只重新读取。
- 奖励活动到期以服务器时间偏移为准，不依赖客户端本地时间是否准确。
- 页签保留 `PTabs` 的方向键、Home、End、Enter 与空格交互。等级规则和邀请步骤使用原生 `summary` 键盘操作。
- 浅深色通过现有语义变量适配。成功、警告和错误保留状态语义。等级图像使用灰度显示，交互过渡遵守减少动态效果设置。

## 验证

定向测试覆盖页面资金锁、重试、复制、隐私、活动到期、等级数据和可选折叠。浏览器脚本为 `frontend/passion-preview/check_affiliate_user.py`，覆盖 320、390、768、1024、1280、1440 六档宽度及浅深主题，包含长链接、页签切换、键盘、触控目标、奖励领取和转入后恢复。

浏览器检查使用合成响应并拦截全部写请求，不访问真实返利数据，不发生真实领取或转入。真实交易、移动真机和读屏尚待验收，页面维持 `review` 状态。

首轮相关 4 个测试文件共 97 项通过，独立分支与主目录完整类型检查通过，改动文件 ESLint 通过。浏览器六档宽度、浅深主题共 12 组通过，截图位于 `/tmp/passion-affiliate-layout`。独立分支的设计规范、迁移登记与 30 项检查器测试通过。首轮主目录检查曾报告 `AppSidebar.vue` 缺少已删除的 `PSearchInput`。2026-12-26 再次检查主目录时该登记问题已解决，设计检查覆盖 74 条路由、68 个迁移单元与 30 项检查器测试。

2026-12-26 增加 `passion-preview/affiliate-user.html` 合成入口，直接挂载实际页面和应用框架。专用 API 适配器返回掩码用户、长域名、等级、奖励及余额，领取和转入只更新内存夹具，不向本地后端或生产转发应用请求，不持久化登录凭据。响应式预览壳通过 `page=affiliate` 选择此入口，宽度与主题可独立切换。新增的预览类型配置同时检查账号预览和返利入口。

合成入口在六档宽度与浅深主题完成 12 组复查，覆盖概览列数、邀请与等级分区、长文本、三个页签、奖励领取与转入后刷新。应用框架有短暂宽度过渡，截图及边界测量需在过渡稳定后读取。这些检查不替代真实资金操作、真机软键盘、读屏与跨浏览器验收。

```bash
cd frontend
pnpm exec vitest run src/views/user/__tests__/AffiliateView.spec.ts src/views/user/__tests__/AffiliateView.tiers.spec.ts src/components/affiliate/__tests__/AffiliateTierIdentity.spec.ts src/config/__tests__/affiliateTierPresentation.spec.ts --maxWorkers=2 --minWorkers=1
pnpm typecheck
python3 -B passion-preview/check_affiliate_user.py --port 3000 --screenshots /tmp/passion-affiliate-layout
```
