# 规范与预览实现差异

2026年12月20日核对。详细规范为1.0.0，当前组件代码仍为0.2.0预览。下表列出所有24项导出的主要接口差异，完整实际接口以源码和library.md为准。本轮只完善文档，未修改这些组件。

| 组件 | 当前预览 | 规范目标中的扩展或行为核对 |
| --- | --- | --- |
| PButton | 四种variant、三档size、原生type、disabled/loading、三插槽 | 显式pressed/expanded/controls及公开focus方法需补齐；当前可通过原生aria透传。 |
| PIconButton | icon/label、size/variant/loading/disabled，原生title | 完整PTooltip、显式切换/展开语义、focus方法需补，当前不要依赖目标tooltip属性。 |
| PIcon | 使用small/default/large尺寸，按label提供语义 | 目标数值16/18/20/24、decorative显式契约需要适配，不把数值size示例直接用于预览。 |
| PInput | 字符串v-model、type、前后插槽、focus/select、原生属性 | 组合标签/错误仍使用PFormField；目标独立字段包装、size、显式事件与密码显隐需要核对/补齐。 |
| PTextarea | 字符串v-model、rows、原生textarea属性 | 当前无独立标签包装/显式focus/select，使用PFormField；resize变体和目标事件需补。 |
| PFormField | label/id/help/error/required、默认作用域插槽 | 当前error带role=alert，目标改为由提交层统一播报；hideLabel、invalid、具名help/error与组语义需补。 |
| PCheckbox | 布尔值、label、indeterminate、hideLabel；disabled由原生input属性透传 | 目标显式change、focus和组错误关联需补充验证；不把原生透传当所有状态已验收。 |
| PSwitch | 布尔值、label、loading/disabled、原生button语义 | 目标公开focus、name与说明关联需核对；即时保存仍是父层职责。 |
| PSelect | 单选、占位、禁用、原生popover、活动项键盘 | 尚无目标字段包装、readonly/loading、clear、empty文案、option插槽、前缀定位、公开focus/open事件。 |
| PSegmentedControl | 标量选择、options/label、组disabled与逐项disabled、原生radio | 目标size、focus和长文案降级需补齐或明确适配。 |
| PDialog | 五档width、受控open、title、closeLabel、dismissible、backdrop、initialFocus、side | returnFocus、description、统一关闭原因和遮罩拖动取消、嵌套/软键盘仍需补充；side后续转PDrawer并保留兼容。 |
| PBadge | tone与默认内容 | size变体需补；静态标签不开放click。 |
| PStatusBadge | label/tone/icon | 目标显式dot与优先级需要补；业务映射仍外置。 |
| PStat | label/value/unit/trend/loading，trend为字符串 | 目标结构化trend与方向语义、description、help插槽需补齐，不扩大已验证的数据口径。 |
| PChartFrame | title/unit/range/loading/error，图/图例/fallback/actions插槽 | 目标description、retry事件和等价数据契约需落实；图表实例仍由父层提供。 |
| PTable | caption、默认原生table内容、可聚焦滚动容器 | density、stickyHeader与复杂表头/读屏需补，未提供排序和选择。 |
| PRecordCard | 六个命名区域插槽，无受控展开状态 | labelledBy、expanded/update与内建详情语义需补，当前details内容由消费者自行提供。 |
| PEmptyState | title/description/icon、action插槽 | compact变体与不同空原因的组合验收需补。 |
| PInlineAlert | tone/title/urgent、正文和actions | dismissible/dismissLabel/dismiss事件尚未实现，不能据目标属性期待关闭。 |
| PProgress | 原生progress，value可number/null、max、valueText | 目标tone尚未开放；null现有不可测语义必须兼容，目标undefined用法有效。 |
| PAppShell | navigationLabel/closeLabel、四插槽、内部移动导航 | sidebar/contentWidth/mobileOpen受控接口和focusMain需补，预览不暴露移动导航状态。 |
| PPageHeader | title/description、actions | breadcrumbs插槽需补，路由焦点仍由页面管理。 |
| PListToolbar | filtersOpen v-model、activeFilters/filterLabel、四插槽 | density与PFilterPanel整合需补；现有展开区域不可叠加第二层重复region。 |
| PSettingsSection | title/description/dirty/saving、默认/actions | id原生透传可用；保存/离页逻辑本就归父层，仍需真实消费者与权限验收。 |

## 尚无导出的32项

PLink、PCopyButton、PNumberInput、PSearchInput、PRadioGroup、PSlider、PFormSection、PCombobox、PMultiSelect、PDateRangePicker、PFileUpload、PToast、PSpinner、PSkeleton、PErrorState、PAvatar、PSecretText、PTooltip、PPopover、PMenu、PConfirmDialog、PDrawer、PTabs、PBreadcrumbs、PPagination、PDataTable、PDescriptionList、PCodeBlock、PLogViewer、PFilterPanel、PBatchBar、PDetailPanel。

这些组件已有详细规则及目标示例，实现任务开始时从规范补代码、测试、预览和公开导出。应用页面继续沿用现有兼容组件，不为匹配文档一次性替换。

## 实现升级要求

预览示例大量文案由调用方传入，部分占位与状态仍为静态合成文字。完整中英文、通用控件翻译适配、真实辅助技术和全部九类状态尚需按组件补充，不能从56项文档检查通过推导已经完成。

逐项对照详细契约、用例和test-matrix。新增属性不能悄悄覆盖原生aria透传，删除/改名有兼容记录。实现一项更新catalog.preview、实际手册、差异表、样板与测试，再按真实证据登记。文档结构通过不能将整张差异表自动标为完成。
