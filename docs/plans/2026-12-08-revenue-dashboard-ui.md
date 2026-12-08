# 二级管理员收益页面 UI 改造实施计划

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** 让收益管理页面的趋势与分组数据更清晰、紧凑，并改善移动端浏览体验。

**Architecture:** 保留收益日历和现有 API、数据口径及交互。将 Three.js WebGL 3D 主图替换为 Chart.js 2D 面积折线图；将重复的分组折线卡改为紧凑排行榜行，突出所选指标、收益占比及另一项金额。统一使用现有后台材质变量，兼顾浅深色与窄屏布局。

**Tech Stack:** Vue 3、TypeScript、Chart.js / vue-chartjs、Tailwind CSS、Vitest、Vue Test Utils。

---

### Task 1: 固化收益页视觉与交互回归

**Files:**
- Modify: `frontend/src/components/admin/workbench/__tests__/SubAdminCommissionTrendChart.spec.ts`
- Create: `frontend/src/components/admin/workbench/__tests__/SubAdminCommissionGroupStats.spec.ts`

**Step 1: 写出 2D 主图测试**

验证主图直接渲染 Chart.js、保留日期顺序/零值/负值语义、悬停和键盘读数；不再依赖 3D 场景组件。

**Step 2: 写分组排行测试**

使用多组不同收益与消耗数据，验证按收益排序、选中项指标展示、收益占比、点击仍发出原分组 ID，以及加载/错误/空状态。

**Step 3: 运行相关测试确认失败**

Run: `pnpm exec vitest run src/components/admin/workbench/__tests__/SubAdminCommissionTrendChart.spec.ts src/components/admin/workbench/__tests__/SubAdminCommissionGroupStats.spec.ts`

Expected: 新增断言因当前仍渲染 WebGL 场景和分组迷你图而失败。

### Task 2: 移除 3D 主趋势场景

**Files:**
- Modify: `frontend/src/components/admin/workbench/SubAdminCommissionTrendChart.vue`
- Modify: `frontend/src/components/admin/workbench/__tests__/SubAdminCommissionTrendChart.spec.ts`
- Modify: `frontend/src/components/admin/workbench/__tests__/CommissionTrendScene.component.spec.ts`
- Delete: `frontend/src/components/admin/workbench/CommissionTrendScene.vue`
- Delete: `frontend/src/components/admin/workbench/commissionTrendScene.ts`
- Delete: `frontend/src/components/admin/workbench/__tests__/commissionTrendScene.spec.ts`

**Step 1: 让 Chart.js 成为唯一趋势图渲染方式**

移除 WebGL 能力探测、动态导入、场景失效回退状态和 Three.js 专属焦点状态。保留 line chart 的日期检查、键盘日期选择、悬停读数、零值与收益/消耗切换。

**Step 2: 简化图表表面**

移除透视网格背景及装饰性底板；采用柔和填充的 2D 曲线、轻量横向网格、清晰日期读数和适合窄屏的图表高度。选中日期/焦点显示方式需保留可访问读数。

**Step 3: 删除仅服务于 3D 场景的测试**

删除 Three.js 投影、WebGL picking 和场景生命周期测试；确认 Three.js 仍被首页场景引用，不移除项目依赖。

**Step 4: 运行趋势图测试**

Run: `pnpm exec vitest run src/components/admin/workbench/__tests__/SubAdminCommissionTrendChart.spec.ts`

Expected: 趋势、指标切换、零值、日期键盘操作、指针读取和空/加载状态均通过。

### Task 3: 将重复分组卡改为紧凑排行

**Files:**
- Modify: `frontend/src/components/admin/workbench/SubAdminCommissionGroupStats.vue`
- Create: `frontend/src/components/admin/workbench/__tests__/SubAdminCommissionGroupStats.spec.ts`
- Modify: `frontend/src/i18n/locales/zh/common.ts`
- Modify: `frontend/src/i18n/locales/en/common.ts`

**Step 1: 渲染紧凑分组行**

每行展示排名、可点击分组名、当前指标金额、收益占比、另一项金额及按数值比例绘制的轻量占比条。删除重复的 31 日迷你图和重复卡片外框；保留收益排序和选中态边框/标识。

**Step 2: 保持口径稳定**

收益占比继续使用全组总收益作为分母。`actual` 指标下主值显示余额消耗、次值显示收益金额；`commission` 指标下主值显示收益金额、次值显示余额消耗。宽度不足时允许标签折叠换行，不产生横向溢出。

**Step 3: 添加少量需要的本地化文案**

若新的行布局需要“占比”或说明文案，为中英文 locale 同步补齐，并更新 locale 配对测试。

**Step 4: 运行分组测试**

Run: `pnpm exec vitest run src/components/admin/workbench/__tests__/SubAdminCommissionGroupStats.spec.ts src/i18n/__tests__/adminWorkbenchLocales.spec.ts`

Expected: 排序、口径、占比、选中和分组选择事件及中英文 locale 测试通过。

### Task 4: 调整总览密度和响应式布局

**Files:**
- Modify: `frontend/src/components/admin/workbench/SubAdminCommissionCalendar.vue`
- Modify: `frontend/src/components/admin/workbench/SubAdminCommissionTrendChart.vue`
- Modify: `frontend/src/components/admin/workbench/SubAdminCommissionGroupStats.vue`
- Modify: `frontend/src/components/admin/workbench/__tests__/SubAdminCommissionCalendar.spec.ts`

**Step 1: 收紧摘要指标**

将收益和消耗作为同一组中性摘要切换项，明确选中指标，减少独立半屏块的视觉重量；保留原来的 `aria-pressed` 与 metric 更新行为。

**Step 2: 调整图表及排行布局**

降低趋势区域高度和内边距；排行榜桌面端用紧凑双栏或列表布局，容器变窄时自动单栏。维持顶部日期控件、筛选 chip、日历弹层和明细抽屉原位工作。

**Step 3: 确认日历和图表联动**

测试选中日期、选中分组、切换实际消耗与收益时，月历、主趋势读数、指标摘要和排行行均同步更新。

**Step 4: 运行收益页组件测试**

Run: `pnpm exec vitest run src/components/admin/workbench/__tests__/SubAdminCommissionCalendar.spec.ts src/components/admin/workbench/__tests__/SubAdminCommissionTrendChart.spec.ts src/components/admin/workbench/__tests__/SubAdminCommissionGroupStats.spec.ts src/components/admin/workbench/__tests__/SubAdminCommissionPanel.spec.ts`

Expected: 收益页主要交互测试全部通过。

### Task 5: 类型检查、整体验证与集成

**Files:**
- Verify: 上述收益页面文件及 locale 文件。

**Step 1: 运行收益页完整定向测试**

Run: `pnpm exec vitest run src/components/admin/workbench/__tests__/SubAdminCommissionCalendar.spec.ts src/components/admin/workbench/__tests__/SubAdminCommissionTrendChart.spec.ts src/components/admin/workbench/__tests__/SubAdminCommissionGroupStats.spec.ts src/components/admin/workbench/__tests__/SubAdminCommissionPanel.spec.ts src/i18n/__tests__/adminWorkbenchLocales.spec.ts`

Expected: 所有相关测试通过。

**Step 2: 运行前端类型检查**

Run: `pnpm typecheck`

Expected: TypeScript / Vue 类型检查通过。

**Step 3: 检查补丁并记录截图**

Run: `git diff --check`，并以桌面与 390px 窄屏、浅色与深色各检查一次收益页，确认无横向溢出、日期弹层和明细仍可用。

**Step 4: 提交并合入本地 dev**

只暂存本任务文件；提交验证过的 UI 改造；将提交 fast-forward 合入 `/Users/alien/Documents/sub2` 的本地 `dev`。保留其他对话已暂存和未提交内容，不推送或部署。
