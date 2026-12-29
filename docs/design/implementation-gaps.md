# 规范与预览实现差异

2026年12月25日核对。详细规范为1.3.0，组件代码为0.4.0预览。下表列出45项组件导出的能力与主要接口差异，完整实际接口以源码和[组件库手册](library.md)为准。

## 工作区统一适配层

`workspace-shell.css` 和 `workspace-components.css` 已覆盖用户页、管理员页的公共旧 markup 适配，包括页面头、工具栏、卡片、表单段、统计卡、表格容器、原生输入、操作按钮、空状态、菜单、弹窗、分页和移动端触控尺寸。它们属于迁移期间的兼容层，不计入公共组件导出数量。

后台首批列表页现已统一通过 `PPageHeader` 呈现标题，并由 `TablePageLayout` 固定在筛选栏之上。`TablePageLayout` 和 `AdminListToolbar` 的表面、表头、行高、局部滚动和移动触控尺寸已接入 Passion token；表格和各业务筛选仍处于兼容层，页面迁移台账继续保留逐页验收状态。

当前仍需逐页处理的内容是业务独有布局、复杂图表、账号卡片、模型探测日志、收益看板和运维工作台。页面迁移完成前不得把兼容层状态写成 `migrated`，每个页面仍需补真实接口、浅深主题、320/390/768/1024/1440px、键盘和读屏检查。

| 组件 | 当前预览 | 规范目标中的扩展或行为核对 |
| --- | --- | --- |
| PButton | 四种variant、三档size、原生type、disabled/loading、三插槽 | 显式pressed/expanded/controls及公开focus方法需补齐；当前可通过原生aria透传。 |
| PIconButton | icon/label、size/variant/loading/disabled，tooltip=false 可关闭原生title，由外部PTooltip统一提示 | 显式切换/展开语义、focus方法需补；单独使用的现有调用保留原生title。 |
| PIcon | 使用small/default/large尺寸，按label提供语义 | 目标数值16/18/20/24、decorative显式契约需要适配，不把数值size示例直接用于预览。 |
| PInput | 字符串v-model、type、前后插槽、focus/select、原生属性 | 组合标签/错误仍使用PFormField；目标独立字段包装、size、显式事件与密码显隐需要核对/补齐。 |
| PPasswordInput | 密码显隐、具名切换、自动填充与原生输入透传，沿用公共输入表面 | 真实浏览器密码管理器、真机软键盘和读屏仍待验收。 |
| PTextarea | 字符串v-model、rows、原生textarea属性 | 当前无独立标签包装/显式focus/select，使用PFormField；resize变体和目标事件需补。 |
| PFormField | label/id/help/error/required、默认作用域插槽 | 当前error带role=alert，目标改为由提交层统一播报；hideLabel、invalid、具名help/error与组语义需补。 |
| PCheckbox | 布尔值、label、indeterminate、hideLabel、description 插槽与 `.p-choice-grid` 组合；disabled 由原生 input 属性透传 | 目标显式change、focus和组错误关联需补充验证；不把原生透传当所有状态已验收。 |
| PSwitch | 布尔值、label、loading/disabled、原生button语义；旧 `Toggle` 已通过适配层复用 | 目标公开focus、name与说明关联需核对；即时保存仍是父层职责。 |
| PSelect | 单选、占位、禁用、原生popover、活动项键盘、option插槽；工作区旧 `Select` 自动接入 Passion 触发器与传送菜单 | 目标字段包装、readonly/loading、clear、empty文案、前缀定位和公开focus/open事件仍待实现。 |
| PSegmentedControl | 标量选择、options/label、组disabled与逐项disabled、原生radio | 目标size、focus和长文案降级需补齐或明确适配。 |
| PThemePicker | 四个命名预设、原生单选、禁用、focus、浅深色样 | 偏好由独立helper保存当前浏览器，未接入云端、任意HEX、账号隔离或旧业务主题入口。 |
| PDialog | 五档width、受控open、title/description、closeLabel、dismissible、backdrop、initialFocus、side；description 可见且关联 aria-describedby | returnFocus 显式控制、统一关闭原因、遮罩拖动取消、嵌套/软键盘仍需补充；side 仅保留兼容。 |
| PDrawer | 受控 open、title/closeLabel、三种 side、模态/非模态、两档宽度、焦点循环、关闭原因、回焦、移动安全区与减少动态效果 | 已从公共入口导出并有模态/非模态、断点切换和关闭事件单测；真实页面逐页接入、真机软键盘、读屏和跨浏览器仍待验收。 |
| PConfirmDialog | 受控打开、危险操作取消初始聚焦、详情槽、loading 防重复、遮罩选项和分开的 confirm/cancel/close 事件；旧 common ConfirmDialog 通过适配层复用 | 41 个旧调用仍保留原 props/events，没有批量改业务模板；逐路由实操与辅助技术检查仍待完成。 |
| PBadge | tone与默认内容 | size变体需补；静态标签不开放click。 |
| PStatusBadge | label/tone/icon | 目标显式dot与优先级需要补；业务映射仍外置。 |
| PStat | label/value/unit/trend/loading，trend为字符串；animated 与 formatValue 支持数值按位滚动 | 目标结构化trend与方向语义、description、help插槽需补齐，不扩大已验证的数据口径。 |
| PChartFrame | title/unit/range/loading/error，图/图例/fallback/actions插槽 | 目标description、retry事件和等价数据契约需落实；图表实例仍由父层提供。 |
| PPagination | 已知与未知总数、容量选项、加载锁定、容器宽度响应 | 数字跳页由旧组件兼容，仍需真机和读屏核对。 |
| PTable | caption、默认原生table内容、可聚焦滚动容器、density、stickyHeader | 复杂多级表头和读屏需补；未提供排序和选择。 |
| PDataTable | 旧DataTable适配、稳定rowKey、受控三态排序/选择、原生列对齐与宽度、records/scroll手机布局、cell/empty/mobile-row/row-actions插槽；可选emptyLabel和默认手机记录布局 | 复用旧版表格行为与虚拟化；已接入公告与套餐列表。全站接入仍未完成，列表内复杂筛选、真实数据批量操作、键盘/读屏/真机需逐页验收。 |
| PCodeBlock | 文本转义、原文复制、失败事件、可聚焦滚动区域、换行、行号、限高与 selectAll | 仅展示纯文本，语言字段不启用高亮或远端脚本。复制依赖安全上下文 Clipboard API，失败交给调用方反馈。移动真机、跨浏览器与读屏待验收。 |
| PRecordCard | 六个命名区域插槽，无受控展开状态 | labelledBy、expanded/update与内建详情语义需补，当前details内容由消费者自行提供。 |
| PSearchInput | 受控输入、IME、清空、回焦、help/error、suffix、focus/select | 无可见标签包装，需由父层处理去抖、取消和真实查询，移动端原生输入法需真机复核。 |
| PAvatar | 图片加载、名称或本地网点回退、五档尺寸、装饰或具名 | 资源来源由业务层控制。品牌角色沿用原入口，复杂文字截取按 Unicode 码点。 |
| PDescriptionList | items/default 插槽、单/双列、固定/自适应标签宽、长值换行、0/null/空文本区分 | 已接入 MCP 授权记录的客户端 ID 与生命周期时间；真机软键盘和读屏仍待验收。 |
| PEmptyState | title/description/icon/illustration/compact、action插槽 | 由父层判断初始空和过滤空，保留原查询。 |
| PErrorState | 安全说明、requestId、受控重试、三种插画 | 接口错误分类、幂等、播报和真实恢复需由业务接入时验收。 |
| PIllustration | 六种状态图、一幅工作区品牌图、三种尺寸、主题和减少动态 | 真实产品图、摄影和位图素材另行管理。 |
| PInlineAlert | tone/title/urgent、正文和actions、受控dismiss | 调用方决定关闭后焦点、状态保留和错误文案。 |
| PProgress | 原生progress，tone、max、valueText，null或undefined不可测，越界回退 | 轨道与填充使用语义变量，覆盖 WebKit 与 Firefox 的原生部件。任务进度数值及文字由父层提供，真实辅助技术与其他浏览器待验收。 |
| PSpinner | 可选播报、四种尺寸、隐藏时暂停 | 业务区域仍需提供加载文字及busy状态，多个加载器只播报一次。 |
| PSkeleton | line/rect/circle、行数、尺寸、可选动效 | 骨架须按目标布局组合，真实页面内容替换后的位移待接入时实测。 |
| PToast | 已接入应用全局队列，支持可选标题、前三条显示、暂停、关闭和焦点恢复 | 原生模态层内的关键反馈仍需在对话框内就地显示，不能只靠全局提示。 |
| PAppShell | navigationLabel/closeLabel、四插槽、内部移动导航 | sidebar/contentWidth/mobileOpen受控接口和focusMain需补，预览不暴露移动导航状态。 |
| PPageHeader | title/description、actions | breadcrumbs插槽需补，路由焦点仍由页面管理。 |
| PListToolbar | filtersOpen v-model、activeFilters/filterLabel、四插槽 | 仅负责顶部搜索、操作和可折叠筛选区；侧栏式筛选由独立的PFilterPanel承载，避免重复展开区域。 |
| PFilterPanel | label、activeCount、default/actions插槽，按1024px断点同步默认展开 | 已导出并接入使用记录页。后续页面复用该组件，查询状态和请求仍由业务页面管理。 |
| PSettingsSection | split/panel、标题说明、dirty/saving、controlAttrs、aside/actions；账户及系统设置已接入 | 保存及离页逻辑由父层管理，真实权限与保存仍待验收。 |
| PTabs | 横向或纵向、可移动列表、关联语义、手动或自动激活、懒挂载及状态保留、禁用跳过、移除面板卸载、滚动与焦点方法 | 非法值由父层修复并在 invalid 插槽提供说明。移动真机、读屏和复杂嵌套面板仍需逐页验收。 |
| PCombobox | 受控查询和选中值、本地筛选与远端搜索事件、显式自定义候选、具名清空、禁用与只读、中文输入、加载与失败重试、焦点方法，共用选择器浮层定位 | 远端请求去抖和过期响应由父层管理，千条目录暂未虚拟化；移动真机软键盘、读屏和跨浏览器待验收。 |
| PNumberInput | 数值与空值、编辑缓冲、范围与精度校验、输入法、受控更新、原生表单有效性、locale 记号、可选命名步进按钮、focus/select | 采用 JS number，不能处理账务高精度字符串。locale 不接受分组符，缺少步进按钮名称时保留纯文本输入。移动真机软键盘、跨浏览器和读屏待验收。 |
| PMenu | 单层命令、禁用和危险状态、链接、触控、键盘前缀、焦点恢复和视口定位 | 触发器绑定 triggerProps。嵌套菜单、真机键盘和读屏待验收。 |
| PTooltip | 纯文字、十种定位、悬停与焦点、连续切换、原有ref与事件保留、滚动和Esc关闭、顶层主题继承 | 要求单根触发器。Popover API缺失回退原生title，体验取决于浏览器。触屏只作为增强，重要信息需显式入口。跨浏览器和读屏待验收。 |
| PDateRangePicker | 受控日期、八个业务预设、单月网格、快捷键、边界、显式应用、清空、移动抽屉与时区 | 仅日期模式，datetime、移动真机和读屏未验收。 |

## 尚无导出的14项

PLink、PRadioGroup、PSlider、PFormSection、PMultiSelect、PFileUpload、PSecretText、PPopover、PBreadcrumbs、PLogViewer、PBatchBar、PDetailPanel。

这些组件已有详细规则及目标示例，实现任务开始时从规范补代码、测试、预览和公开导出。应用页面继续沿用现有兼容组件，不为匹配文档一次性替换。

## 实现升级要求

预览示例大量文案由调用方传入，部分占位与状态仍为静态合成文字。完整中英文、通用控件翻译适配、真实辅助技术和全部九类状态尚需按组件补充，文档检查仅覆盖契约结构和示例。

逐项对照详细契约、用例和test-matrix。新增属性不能悄悄覆盖原生aria透传，删除/改名有兼容记录。实现一项更新catalog.preview、实际手册、差异表、样板与测试，再按真实证据登记。文档结构通过不能将整张差异表自动标为完成。
## 用户页迁移状态（2026-12-24）

- 已完成公共用户页兼容层：`AppLayout` 为非管理路由提供 `passion-user-shell` 与 `user-page-shell` 作用域，旧的中性 Tailwind 表面、边框、阴影和表格容器统一读取 Passion token。
- 已完成模型广场移动端价格行的统一布局，避免旧表格压缩后出现大块灰色断层；业务状态色和价格倍率颜色仍由语义组件负责。
- 已验证 `/dashboard`、`/keys`、`/usage`、`/model-plaza`、`/model-status` 的合成数据桌面/H5浅深主题场景；这些页面仍保留 `review`，原因是真实数据、真机、读屏和跨浏览器验收尚未完成。
- 管理员备份页已将 S3、图片存储、定时策略、归档设置和备份操作接入 `PFormField`、`PInput`、`PPasswordInput`、`PNumberInput`、`PCheckbox`、`PSwitch`、`PButton` 与 `PPageHeader`。`BackupView.spec.ts` 14 项、类型检查，以及 390/1440px 浅深主题浏览器场景通过。真实配置保存、真机和读屏验收仍待完成，因此页面继续保持 `review`。
- 尚未完成逐页替换的专用组件包括批量生图、图片工作室、兑换、抽奖、邀请返利、订阅、充值和支付结果页的业务内容重构；它们已接入统一壳层，但不应被标记为“完全复刻”。
