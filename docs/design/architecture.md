# 组件架构

## 组件库边界

Passion UI 是仓库内的 Vue 3 与 TypeScript 组件库。通过统一的 `index.ts` 按需导入，颜色与尺寸由语义 CSS 变量提供。兼容现有 Tailwind 工具链、图标和图表，无新增运行时依赖。

公开 API 以 [详细规范](specs/README.md) 为目标，共享契约见 [公共交互](interaction.md)，当前实际能力见 [实现差异](implementation-gaps.md)。版本、破坏性变更、资产和交付按 [维护规则](handoff.md) 执行。规范与代码各自登记状态，不自动将目标接口注册为现有导出。

选择此方案的原因是可以保留既有业务实现和上游合并边界，并逐步减少重复。纯样式覆盖无法统一交互契约，整套更换外部框架会扩大改动范围，这两种路径暂不采用。

## 分层与依赖

| 层 | 职责 | 可以依赖 | 不得依赖 |
| --- | --- | --- | --- |
| 设计变量 | 颜色、尺寸、动效、层级 | 常量与主题输入 | Vue 业务状态、接口 |
| 基础控件 | 按钮、表单、状态、浮层 | 变量、通用行为、基础图标 | 账号、分组、价格 API、业务 Store |
| 数据与布局 | 表格、卡片布局、图表框架、页面骨架 | 基础控件、通用类型 | 具体用户权限、业务请求 |
| 领域组件 | 账号、分组、Token、支付、风控等业务视图 | 上述各层、所属领域类型 | 无关领域的私有内部实现 |
| 页面与流程 | 路由、加载、权限、提交、业务组合 | 公共层与领域层 | 其他页面的内部组件状态 |

通用行为例如焦点、浮层定位、滚动锁、受控选择属于公共基础。网络查询、计费计算、自动刷新频率、账户调度与错误脱敏仍由原业务层负责。

## 目录和入口

`passion/` 与已有组件并列。文件的实现程度以 [组件库手册](library.md) 与公共导出为准。

```text
frontend/src/
  components/
    passion/
      controls/       PButton, PInput, PSearchInput, PSelect 等
      feedback/       PInlineAlert, PProgress, PEmptyState, PErrorState, PIllustration,
                      PSpinner, PSkeleton, PToast 和 useToastQueue
      overlays/       PDialog
      data/           PTable, PChartFrame, PRecordCard, PAvatar 等
      layout/         PAppShell, PListToolbar, PSettingsSection 等
      index.ts        公共入口，导入 tokens.css 和 passion.css
      types.ts        共用类型
    account/          保留账号领域组件
    admin/            保留管理员领域与业务组件
    keys/             保留密钥卡片与业务操作
    ...               其他领域目录继续保留
  composables/
    ...               公共行为按现有组织方式接入
  styles/
    workspace-tokens.css
    user-workspace.css
    admin-workspace.css
```

独立样板位于 `frontend/passion-preview`，以 Vite 单独打包，不进入生产导航、应用构建、公开目录和鉴权流程。演示中的数据、切换、校验和保存均在浏览器内完成。

## 命名与公开接口

- 新通用视觉组件使用 `P` 前缀，避免与原生标签和既有 `Input`、`Select` 混淆。领域组件继续使用清晰的业务名称，不把全部组件机械改名。
- 文件名与 Vue 组件名使用 PascalCase，事件和 TypeScript 属性遵守现有 Vue 风格。模板属性采用 kebab-case。
- 通用变体使用 `size`、`tone`、`variant`、`density`，不加入 `isAccountPage` 或页面名称属性。只有多个真实消费者才提取业务共性。
- 标准表单值使用 `modelValue` 和 `update:modelValue`。浮层的新接口使用 `open` 和 `update:open`。旧 `show/close` 调用通过兼容层保留，不在迁移中强制全量替换。
- 必须声明 props、emits、slots、暴露方法、透传属性归属与默认值。根节点是容器的组件须把 `id`、`name`、`aria-*` 等正确传到实际控件。
- 原生 `button` 默认 `type=button`，链接保留链接语义。禁止通过一个动态标签制造按钮与链接不明确的组件。
- 组件事件表示用户意图或状态变化，不隐式保存、充值、探测、删除或调用 API。父层决定请求及错误恢复。
- 所有公开文案接入既有 i18n。图表图例、无障碍名称、加载状态和默认按钮文字也要有中英文。

## 状态模型

交互状态包括 default、hover、focus-visible、pressed、selected、disabled、readonly、loading、invalid。只读允许聚焦、选中和复制，禁用不触发动作。loading 不改变按钮宽高，阻止重复触发且保留可访问名称。

异步区域使用 initial、loading、ready、empty、error、refreshing。已有数据刷新时保留旧数据并标识刷新中，失败后显示旧数据及刷新失败状态。未知值保持未知，不能从 `null` 推导为 0 或成功。

状态归属只有一个来源。禁止组件同时维护一份未同步的选中值，又直接修改传入对象。乐观更新必须由业务流程决定，失败可恢复。

## 现有 common 组件去向

下表覆盖当前 `components/common` 的全部 42 个 Vue 文件。“扩展”“归并”和“领域保留”均为后续计划，不表示当前已经迁移或将立即删除。

| 当前组件 | 目标入口或归属 | 后续处理 |
| --- | --- | --- |
| Input | PInput | 扩展标签、错误关联、ID 与原生属性契约 |
| TextArea | PTextarea | 与 Input 共用字段状态，保留多行行为 |
| SearchInput | PSearchInput | 保留清空、IME 与去抖边界 |
| Select | PSelect／PCombobox／PMultiSelect | 按真实选型拆分公开接口，复用现有键盘与抽屉经验 |
| Toggle | PSwitch | 明确布尔值、异步提交与读屏状态 |
| BaseDialog | PDialog | 补完整焦点约束、模态归属和层级 |
| ConfirmDialog | PConfirmDialog | 复用 PDialog，保留危险动作语义 |
| MarkdownEditor | 公告与更新日志领域 | 保留 Markdown 编辑、预览和富文本内容边界，公共表面沿用 Passion UI 字段契约 |
| HelpTooltip | PTooltip | 补触控与键盘入口，区分可交互 Popover |
| DateRangePicker | PDateRangePicker | 保留时区、日期边界与 dismiss 测试 |
| DataTable | PDataTable | 保留列插槽、选择、虚拟化，明确移动布局契约 |
| Pagination | PPagination | 保留页码和 pageSize，统一紧凑与触控尺寸 |
| EmptyState | PEmptyState | 区分初始空与筛选空 |
| LoadingSpinner | PSpinner | 可访问名称与减少动态 |
| Skeleton | PSkeleton | 尺寸稳定，不重复朗读 |
| Toast | PToast | 统一 live-region、时长与可关闭行为 |
| StatusBadge | PStatusBadge | 展示 tone，不决定业务状态 |
| StatCard | PStat | 聚焦数值与变化，不给所有分区套卡片 |
| ImageUpload | PFileUpload 的图像领域适配 | 保留预览、排序、安全限制和资源释放 |
| DefaultUserAvatar | PAvatar | 保留占位与实际头像资源 |
| NavigationProgress | 导航反馈适配 | 保留原路由进度控制，不并入通用网络层 |
| AutoRefreshButton | 刷新行为领域适配 | 保留既有刷新策略，视觉使用 PIconButton |
| ExportProgressDialog | 导出流程适配 | PDialog＋PProgress，不改变任务状态机 |
| LocaleSwitcher | 语言业务适配 | 使用 PMenu，保留语言选择持久化 |
| AnnouncementBell | 公告领域 | 使用按钮、Badge 与 Popover 基础 |
| AnnouncementPopup | 公告领域 | 使用浮层基础，保留已读与只显示一次规则 |
| GroupBadge | 分组领域 | 复用 PBadge，保留业务标签 |
| GroupCapacityBadge | 分组容量领域 | 只统一展示，保留计算 |
| GroupOptionItem | 分组选择领域 | 保留分组信息、权限、选中与禁用语义 |
| GroupSelector | 分组领域 | 使用选择器基础，保留完整权限与数据 |
| GroupTagBadge | 分组标签领域 | 保留现有标签语义 |
| PlatformIcon | 厂商图标领域 | 沿用已有品牌入口，统一图形尺寸 |
| PlatformTypeBadge | 平台类型领域 | 保留平台枚举与标签 |
| ModelIcon | 模型图标领域 | 与厂商图标梳理共用解析，不先删除 |
| GrokFreeIcon | 专用品牌／模型图标 | 保留资源与引用，确认去向后再决定合并 |
| ProxySelector | 代理业务 | 选择基础与代理查询分离 |
| ProxyAdBanner | 代理业务 | 保留配置和显示规则，按场景验收 |
| IpGeoBatchToolbar | IP 查询业务 | 与通用列表工具栏组合，保留批量流程 |
| IpGeoCell | IP 信息业务 | 保留权限、查询与脱敏 |
| MonitorQuotaView | 配额监控业务 | 保留数据模型与刷新策略 |
| SubscriptionProgressMini | 订阅业务 | 使用进度基础，保留额度与到期逻辑 |
| VersionBadge | 应用版本业务 | 保留真实版本和提交数据 |
| WechatServiceButton | 客服业务 | 保留客服配置、遮挡避让和渠道入口 |

`common/README.md` 仍描述不存在的 `Modal.vue`，属于后续文档同步项，本轮保留原文件并以本目录新契约为目标。原 `common/index.ts` 只导出部分组件，不把它当作全部组件已经统一的证据。

## 其他公共与领域区域

`components/layout` 保留 AppLayout、AppHeader、AppSidebar、AuthLayout、TablePageLayout 和 SessionOverlays 的职责，逐步以 PAppShell 与页面布局组件提供内部共用能力。登录态浮层仍由 SessionOverlays 按需加载，独立状态域名不得引入账号助手、管理导航或登录态重负载。

`AdminListToolbar` 和 `KeyMobileCard` 用于核对筛选事件与可见字段。新布局由 `PListToolbar` 和 `PRecordCard` 提供。账号、分组、使用记录、支付、收益、风控、试用、QQ 监控、图像和助手组件留在各自领域。全部 Vue 文件的路径与初步去向见 [源码清单](inventory/README.md)。

仅按目录前缀得出的领域分类属于清点结果，不证明所有内部 API 已适合复用。每个模块开始迁移前仍须核对引用图、运行分支和业务测试。

## 抽取与废弃条件

通用抽取需满足至少两个真实场景共用相同语义和交互，或者承担必须全站一致的基础职责，例如焦点管理。外观相似而业务不同的组件只共享基础控件。

只有同时满足公开入口已替代、静态和动态引用已核对、兼容测试通过、调用方全部迁移、相应文档更新，才能删除旧组件。未直接绑定路由不能证明未使用，ChannelStatus 的 V1／V2 分支均保留到其配置引用核对完成。

公共接口变更分为兼容扩展与破坏性变更。默认参数或事件语义变化视为破坏性，必须逐个列出消费者、迁移步骤和回退。规范版本独立于应用版本，不修改上游版本号或发布标签。
