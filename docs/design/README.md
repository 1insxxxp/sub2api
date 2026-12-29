# Passion UI · PassionAPI 全站设计系统

详细规范 `1.3.0`，2026 年 12 月 22 日。语义变量与 Vue 预览为 `0.4.0`。适用于所有新 UI 和后续界面变更。用户端、管理员、认证、公开状态、独立入口使用同一套视觉基础和组件契约。旧页面保留功能与兼容约束。

## 当前状态

本版提供 59 项详细公共契约，每项含类型接口、尺寸、九类状态、交互、响应式、Vue 示例、兼容与至少三个验收用例。另有 13 种页面流程、14 组合成夹具、交付治理与完整性检查。[Vue 公共入口](../../frontend/src/components/passion/index.ts) 已导出 44 个预览组件，其余 15 项为规划。现有 42 个 common 组件各有明确去向。页面接入范围与保留的兼容组件见[页面迁移台账](page-migrations.md)。运行时依赖、接口与业务数据未改动。

规范状态为 specified，描述可以据此开发和审查的目标。组件代码状态仍为 preview，具体差异见 [实现差异表](implementation-gaps.md)。新业务或新控件超出登记范围时补充相应规范和测试，再按任务接入。文档覆盖完整度、代码完成度和全站页面验收分别跟踪。

Vercel 参考的当前采纳范围、组件映射和后续登记流程见 [Vercel 参考采纳规范](references/vercel.md) 与 [参考采纳台账](reference-adoptions.json)。后续页面只能复用已经登记的 Passion 组件和模式，新增参考必须先更新这两份文件及对应的详细规范。

Passion UI 以已确认的 PassionAPI 首页为[全站视觉基准](brand-language.md)。纸白与黑色画布、中性高对比主操作、Geist 字体、原创 P 标识、细线与留白共同建立层级。默认浅色使用主题蓝、深色使用荧光绿作少量强调，青绿、珊瑚和石墨三套色盘提供可选强调，成功状态跟随当前强调色，错误和警告保持独立语义。列表用水平线分隔，金额沿同一右边线排列。桌面展示比较关系，手机将同一记录整理为身份、状态、核心数据和详情。

## 查看和开发

从仓库根目录运行 `node frontend/passion-preview/build.mjs`，浏览器打开输出路径 `frontend/.vite/passion-ui.html`。仅使用示例数据，支持离线查看、主题切换、时段切换、筛选、详情和表单交互。预览不进入生产导航或后端静态目录。

从导航进入“插画与动效”，或打开 `passion-ui.html#motion`。可分别查看六个状态场景和一张品牌插画、重播动画、模拟连接恢复及触发通知。选图规则和已有业务素材范围见[图像和动效](assets-motion.md)。

导航下方的“主题色”提供四个有名称的色盘，顶部图标切换浅深模式，刷新后恢复本地选择。此预览的外观记录独立于现有站点设置。调用方通过 `PThemePicker`、`usePassionTheme` 和根容器的 `data-palette` / `data-theme` 接入，详见[主题规则](themes.md)。

1. 先选 [页面模板](layouts.md) 与 [业务流程模式](patterns.md)，确定优先字段、主命令、页面状态与手机布局。
2. 阅读 [公共交互](interaction.md) 和 [逐组件手册](specs/README.md)，再查 [组件登记表](catalog.json) 的 `preview`、[实际用法](library.md) 及 [实现差异](implementation-gaps.md)。通过统一入口导入。缺少能力时先补公共组件，再在需求涉及范围内接入。领域逻辑和权限留在原层。
3. 颜色、间距、密度从 [设计变量](tokens.json) 和组件参数选择。新增值需要记录用途与浅深色规则。改动变量后运行 `node docs/design/tools/styles.mjs` 更新生成文件。
4. 按 [验收要求](quality.md)、[测试矩阵](test-matrix.md) 与组件用例检查，按 [交付模板](handoff.md) 登记证据。涉及功能调整时另外记录产品决策，页面迁移需有对应任务。

## 阅读顺序

| 文档 | 解决的问题 |
| --- | --- |
| [个人返利页面](affiliate-page.md) | 返利概览、邀请工具、等级规则折叠、记录页签与资金操作边界 |
| [蛋黄侧边工具栏](support-toolbar.md) | 站内固定工具、聊天面板、响应式、焦点、会话与新用户欢迎边界 |
| [账号选择字段](account-choice-fields.md) | 类别、供应商接入模式和 API 协议的统一单选及业务边界 |
| [Gemini 授权选择](account-gemini-oauth.md) | 授权类型、能力提示、独立等级与表单提交边界 |
| [账号授权流程](account-authorization.md) | 授权方式、手动步骤、凭据草稿、复制和批量反馈 |
| [账号 API 凭据](account-api-credentials.md) | 基础地址、分协议端点、秘密输入及模式选择的复用与数据边界 |
| [账号模型协议分流](account-protocol-rules.md) | 规则字段、附加协议、稳定焦点与供应商回退的复用边界 |
| [账号模型选择](account-model-selection.md) | 白名单复选浮层、独立复制、上游同步与批量映射的复用边界 |
| [账号高级设置](account-advanced-settings.md) | 池模式、显式缓存、错误码、会话和调度设置的共享布局与数据边界 |
| [全站品牌与页面基准](brand-language.md) | 首页视觉语言、标识、认证入口、兼容范围和验收 |
| [视觉基础](foundations.md) | 品牌、颜色、字体、间距、尺寸、材质、动效及变量 |
| [图像和动效](assets-motion.md) | 六幅状态图、一幅品牌图、图片用途、动画节奏、降级与验收 |
| [布局与响应式](layouts.md) | PC、平板、H5 布局、页面模板与滚动规则 |
| [组件架构](architecture.md) | 自有组件库分层、目录、命名、依赖及兼容策略 |
| [主题规则](themes.md) | 中性主操作、四套强调色盘、偏好保存和状态色保护 |
| [组件契约摘要](components.md) | 58 项组件的选型与最小接口速查 |
| [逐组件详细手册](specs/README.md) | 全部接口、默认值、事件、插槽、九类状态、交互与验收 |
| [公共交互](interaction.md) | 共享类型、事件时序、透传、状态优先级、焦点与浮层 |
| [页面流程模式](patterns.md) | 13 种 PC/H5 组合方式和必须保留的业务边界 |
| [PassionAPI 营销首页](marketing-home.md) | 公开首页专属结构、Vercel 信息架构参考、主题、响应式、内容资产与兼容规则 |
| [Vercel 参考采纳规范](references/vercel.md) | 已采用的 Vercel 细节、Passion 组件映射、排除边界和新增参考登记流程 |
| [参考采纳台账](reference-adoptions.json) | 机器可检查的来源、观察结果、组件、实现和证据登记 |
| [内容与数据](content-data.md) | 金额、Token、时间、状态、隐私与图表规则 |
| [质量标准](quality.md) | 可访问性、浏览器、性能与逐项验收 |
| [测试矩阵](test-matrix.md) | 按能力选用例、14 组夹具、失败证据与验证边界 |
| [设计交付与维护](handoff.md) | 任务执行、设计标注、资产、例外、版本与交付模板 |
| [迁移与治理](migration.md) | 各批次边界、多人协作、废弃和回退 |
| [页面迁移台账](page-migrations.md) | 后台公共框架、样板页面、73 条路由绑定及自动检查的实际边界 |
| [依据与决策](decisions.md) | 代码证据、外部参考、取舍及验证限制 |
| [规则变量](tokens.json) | 公共组件样式的唯一取值源，生成限定作用域的 CSS 和图表、色样共用的 `theme-colors.json` |
| [组件库手册](library.md) | 预览版覆盖范围、导入、组合方式和验收边界 |
| [规范与实现差异](implementation-gaps.md) | 35 个预览实现与目标契约的逐项差异 |
| [结构化规范索引](specification.json) | 规范版本、状态、章节及组件锚点映射 |
| [本版验收记录](verification.md) | 已执行的检查、浏览器覆盖和未验证范围 |
| [源码清单](inventory/README.md) | 全部 Vue 文件及路由的分类、快照和迁移去向 |
| [后续实施计划](../plans/2026-12-15-passion-design-system.md) | 仅在获得改造指令后执行的工程任务 |

## 使用规则

1. 用户最新明确指令优先，其次为仓库 `AGENTS.md`，然后是本目录规范。历史方案存在不同取值时，在实施前以本文决策与最新用户确认核对，不静默覆盖业务约定。
2. 视觉依据为本版规范和独立样板。已有页面只核对功能、业务信息与兼容行为。
3. 已存在的业务功能、可见字段、权限判断、接口参数、定价、计费与调度保持不变。UI 简化通过信息层级与渐进展开完成。
4. 新公共能力先查组件契约和源码清单。同一职责只设一个长期维护入口，业务组件保留领域名称与目录。
5. 普通页面不加入 3D、装饰性大标题、大面积渐变或多层卡片。首页、图像工作区、蛋黄与已明确要求的 3D 收益场景有专门边界。
6. 暂不安装组件框架、Storybook、截图工具或新图标包，暂不移动、删除、重命名任何应用组件。

## 完成的定义

规范、组件实现与业务页面迁移分别登记。预览状态表示有可运行的 Vue 代码、演示和公开入口。

后续一个组件只有在浅深主题、所有交互状态、键盘、触控、目标视口及兼容调用均通过后才能标记为稳定。一个页面只有在其业务回归与视觉验收通过后才能标记为已迁移。任何未验证项都保留“待验收”。

## 文档检查

在仓库根目录执行以下命令。检查只读取应用源码，不启动服务、不访问数据库、不发出收费请求。

```bash
node docs/design/tools/check.mjs
node docs/design/tools/migrations.mjs
node --test docs/design/tools/*.test.mjs
node docs/design/tools/examples.mjs --dependencies /Users/alien/Documents/sub2/frontend
node docs/design/tools/inventory.mjs --check --dependencies /Users/alien/Documents/sub2/frontend
git diff --check
```

`frontend` 中的 `pnpm check:ui` 汇总规范检查、迁移登记和检查器测试。规则检查核对链接及锚点、变量、规定色对比、组件登记、详细章节与状态覆盖。迁移检查核对路由、单元、指定样式和公共导入。Node 测试验证检查器能拒绝缺项。示例检查使用现有 TypeScript 与 Vue 编译器，验证目标接口及示例语法，示例使用的调用方变量和规划组件不会由此获得运行能力。源码检查核对快照和路由覆盖。以上检查均不能替代浏览器、辅助技术和业务验收。
