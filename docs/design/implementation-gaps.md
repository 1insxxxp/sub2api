# 规范与预览实现差异

2026年12月21日核对。详细规范为1.2.0，组件代码为0.4.0预览。下表列出42项组件导出的能力与主要接口差异，完整实际接口以源码和[组件库手册](library.md)为准。

| 组件 | 当前预览 | 规范目标中的扩展或行为核对 |
| --- | --- | --- |
| PButton | 四种variant、三档size、原生type、disabled/loading、三插槽 | 显式pressed/expanded/controls及公开focus方法需补齐；当前可通过原生aria透传。 |
| PIconButton | icon/label、size/variant/loading/disabled，tooltip=false 可关闭原生title，由外部PTooltip统一提示 | 显式切换/展开语义、focus方法需补；单独使用的现有调用保留原生title。 |
| PIcon | 使用small/default/large尺寸，按label提供语义 | 目标数值16/18/20/24、decorative显式契约需要适配，不把数值size示例直接用于预览。 |
| PInput | 字符串v-model、type、前后插槽、focus/select、原生属性 | 组合标签/错误仍使用PFormField；目标独立字段包装、size、显式事件与密码显隐需要核对/补齐。 |
| PTextarea | 字符串v-model、rows、原生textarea属性 | 当前无独立标签包装/显式focus/select，使用PFormField；resize变体和目标事件需补。 |
| PFormField | label/id/help/error/required、默认作用域插槽 | 当前error带role=alert，目标改为由提交层统一播报；hideLabel、invalid、具名help/error与组语义需补。 |
| PCheckbox | 布尔值、label、indeterminate、hideLabel、description 插槽与 `.p-choice-grid` 组合；disabled 由原生 input 属性透传 | 目标显式change、focus和组错误关联需补充验证；不把原生透传当所有状态已验收。 |
| PSwitch | 布尔值、label、loading/disabled、原生button语义 | 目标公开focus、name与说明关联需核对；即时保存仍是父层职责。 |
| PSelect | 单选、占位、禁用、原生popover、活动项键盘 | 尚无目标字段包装、readonly/loading、clear、empty文案、option插槽、前缀定位、公开focus/open事件。 |
| PSegmentedControl | 标量选择、options/label、组disabled与逐项disabled、原生radio | 目标size、focus和长文案降级需补齐或明确适配。 |
| PThemePicker | 四个命名预设、原生单选、禁用、focus、浅深色样 | 偏好由独立helper保存当前浏览器，未接入云端、任意HEX、账号隔离或旧业务主题入口。 |
| PDialog | 五档width、受控open、title、closeLabel、dismissible、backdrop、initialFocus、side | returnFocus、description、统一关闭原因和遮罩拖动取消、嵌套/软键盘仍需补充；side后续转PDrawer并保留兼容。 |
| PConfirmDialog | 受控打开、危险操作取消初始聚焦、详情槽、loading 防重复和分开的 confirm/cancel/close 事件 | 批量对象摘要由调用方提供；未在业务页面批量迁移。 |
| PBadge | tone与默认内容 | size变体需补；静态标签不开放click。 |
| PStatusBadge | label/tone/icon | 目标显式dot与优先级需要补；业务映射仍外置。 |
| PStat | label/value/unit/trend/loading，trend为字符串；animated 与 formatValue 支持数值按位滚动 | 目标结构化trend与方向语义、description、help插槽需补齐，不扩大已验证的数据口径。 |
| PChartFrame | title/unit/range/loading/error，图/图例/fallback/actions插槽 | 目标description、retry事件和等价数据契约需落实；图表实例仍由父层提供。 |
| PPagination | 已知与未知总数、容量选项、加载锁定、容器宽度响应 | 数字跳页由旧组件兼容，仍需真机和读屏核对。 |
| PTable | caption、默认原生table内容、可聚焦滚动容器 | density、stickyHeader与复杂表头/读屏需补，未提供排序和选择。 |
| PCodeBlock | 文本转义、原文复制、失败事件、可聚焦滚动区域、换行、行号、限高与 selectAll | 仅展示纯文本，语言字段不启用高亮或远端脚本。复制依赖安全上下文 Clipboard API，失败交给调用方反馈。移动真机、跨浏览器与读屏待验收。 |
| PRecordCard | 六个命名区域插槽，无受控展开状态 | labelledBy、expanded/update与内建详情语义需补，当前details内容由消费者自行提供。 |
| PSearchInput | 受控输入、IME、清空、回焦、help/error、suffix、focus/select | 无可见标签包装，需由父层处理去抖、取消和真实查询，移动端原生输入法需真机复核。 |
| PAvatar | 图片加载、名称回退、四档尺寸、装饰或具名 | 资源来源由业务层控制。品牌角色沿用原入口，复杂文字截取按 Unicode 码点。 |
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
| PListToolbar | filtersOpen v-model、activeFilters/filterLabel、四插槽 | density与PFilterPanel整合需补；现有展开区域不可叠加第二层重复region。 |
| PSettingsSection | split/panel、标题说明、dirty/saving、controlAttrs、aside/actions；账户及系统设置已接入 | 保存及离页逻辑由父层管理，真实权限与保存仍待验收。 |
| PTabs | 横向或纵向、可移动列表、关联语义、手动或自动激活、懒挂载及状态保留、禁用跳过、移除面板卸载、滚动与焦点方法 | 非法值由父层修复并在 invalid 插槽提供说明。移动真机、读屏和复杂嵌套面板仍需逐页验收。 |
| PCombobox | 受控查询和选中值、本地筛选与远端搜索事件、禁用与只读、中文输入、加载与失败重试、焦点方法，共用选择器浮层定位 | 不支持自由添加和清空按钮。远端请求去抖和过期响应由父层管理，千条目录暂未虚拟化；移动真机软键盘待验收。 |
| PNumberInput | 数值与空值、编辑缓冲、范围与精度校验、输入法、受控更新、原生表单有效性、locale 记号、可选命名步进按钮、focus/select | 采用 JS number，不能处理账务高精度字符串。locale 不接受分组符，缺少步进按钮名称时保留纯文本输入。移动真机软键盘、跨浏览器和读屏待验收。 |
| PMenu | 单层命令、禁用和危险状态、链接、触控、键盘前缀、焦点恢复和视口定位 | 触发器绑定 triggerProps。嵌套菜单、真机键盘和读屏待验收。 |
| PTooltip | 纯文字、十种定位、悬停与焦点、连续切换、原有ref与事件保留、滚动和Esc关闭、顶层主题继承 | 要求单根触发器。Popover API缺失回退原生title，体验取决于浏览器。触屏只作为增强，重要信息需显式入口。跨浏览器和读屏待验收。 |
| PDateRangePicker | 受控日期、八个业务预设、单月网格、快捷键、边界、显式应用、清空、移动抽屉与时区 | 仅日期模式，datetime、移动真机和读屏未验收。 |

## 尚无导出的16项

PLink、PCopyButton、PRadioGroup、PSlider、PFormSection、PMultiSelect、PFileUpload、PSecretText、PPopover、PDrawer、PBreadcrumbs、PDescriptionList、PLogViewer、PFilterPanel、PBatchBar、PDetailPanel。

这些组件已有详细规则及目标示例，实现任务开始时从规范补代码、测试、预览和公开导出。应用页面继续沿用现有兼容组件，不为匹配文档一次性替换。

## 实现升级要求

预览示例大量文案由调用方传入，部分占位与状态仍为静态合成文字。完整中英文、通用控件翻译适配、真实辅助技术和全部九类状态尚需按组件补充，文档检查仅覆盖契约结构和示例。

逐项对照详细契约、用例和test-matrix。新增属性不能悄悄覆盖原生aria透传，删除/改名有兼容记录。实现一项更新catalog.preview、实际手册、差异表、样板与测试，再按真实证据登记。文档结构通过不能将整张差异表自动标为完成。
