# 详细组件手册

规范 `1.2.0`，共58项。每项均含目标API、默认值、九类状态、交互/无障碍、PC/H5规则、Vue组合示例、兼容差异和至少三个验收用例。[共享契约](../interaction.md) 为全部章节的一部分。[实现差异表](../implementation-gaps.md) 单独记录32项预览导出的实际边界。

| 类别 | 逐项规范 |
| --- | --- |
| 动作与图标 | [PButton](actions.md#pbutton)、[PIconButton](actions.md#piconbutton)、[PLink](actions.md#plink)、[PCopyButton](actions.md#pcopybutton)、[PIcon](actions.md#picon) |
| 输入与字段 | [PInput](inputs.md#pinput)、[PTextarea](inputs.md#ptextarea)、[PNumberInput](inputs.md#pnumberinput)、[PSearchInput](inputs.md#psearchinput)、[PCheckbox](inputs.md#pcheckbox)、[PRadioGroup](inputs.md#pradiogroup)、[PSwitch](inputs.md#pswitch)、[PSlider](inputs.md#pslider)、[PFormField](inputs.md#pformfield) |
| 选择与文件 | [PSelect](selection.md#pselect)、[PCombobox](selection.md#pcombobox)、[PMultiSelect](selection.md#pmultiselect)、[PDateRangePicker](selection.md#pdaterangepicker)、[PFileUpload](selection.md#pfileupload) |
| 反馈 | [PInlineAlert](feedback.md#pinlinealert)、[PToast](feedback.md#ptoast)、[PProgress](feedback.md#pprogress)、[PSpinner](feedback.md#pspinner)、[PSkeleton](feedback.md#pskeleton)、[PEmptyState](feedback.md#pemptystate)、[PErrorState](feedback.md#perrorstate)、[PIllustration](feedback.md#pillustration) |
| 标记与读数 | [PBadge](data.md#pbadge)、[PStatusBadge](data.md#pstatusbadge)、[PStat](data.md#pstat)、[PAvatar](data.md#pavatar)、[PSecretText](data.md#psecrettext)、[PDescriptionList](data.md#pdescriptionlist) |
| 浮层 | [PTooltip](overlays.md#ptooltip)、[PPopover](overlays.md#ppopover)、[PMenu](overlays.md#pmenu)、[PDialog](overlays.md#pdialog)、[PConfirmDialog](overlays.md#pconfirmdialog)、[PDrawer](overlays.md#pdrawer) |
| 导航与分页 | [PTabs](navigation.md#ptabs)、[PSegmentedControl](navigation.md#psegmentedcontrol)、[PThemePicker](navigation.md#pthemepicker)、[PBreadcrumbs](navigation.md#pbreadcrumbs)、[PPagination](navigation.md#ppagination) |
| 表格与记录 | [PTable](tables.md#ptable)、[PDataTable](tables.md#pdatatable)、[PRecordCard](tables.md#precordcard) |
| 图表与日志 | [PChartFrame](analytics.md#pchartframe)、[PCodeBlock](analytics.md#pcodeblock)、[PLogViewer](analytics.md#plogviewer) |
| 工作区与分区 | [PFormSection](layout.md#pformsection)、[PAppShell](layout.md#pappshell)、[PPageHeader](layout.md#ppageheader)、[PListToolbar](layout.md#plisttoolbar)、[PFilterPanel](layout.md#pfilterpanel)、[PBatchBar](layout.md#pbatchbar)、[PDetailPanel](layout.md#pdetailpanel)、[PSettingsSection](layout.md#psettingssection) |

## 如何选组件

- 导航用PLink，命令用PButton，熟悉工具动作PIconButton，复制PCopyButton。
- 短文本PInput，多行PTextarea，受控数值PNumberInput，关键词PSearchInput。
- 多项独立勾选PCheckbox，少量互斥PRadioGroup，小型模式切换PSegmentedControl，二元开关PSwitch。
- 已知单选PSelect，长目录搜索PCombobox，多值目录PMultiSelect，有日期草稿PDateRangePicker。
- 纯说明PTooltip，小读数/小交互PPopover，命令菜单PMenu，阻断流程PDialog，确认PConfirmDialog，侧向容器PDrawer。
- 只读表PTable，受控排序/选择与H5转换PDataTable，单条手机结构PRecordCard，键值详情PDescriptionList。
- 持续任务说明PInlineAlert，辅助短反馈PToast，空数据PEmptyState，失败恢复PErrorState，真实进度PProgress。
- 指标PStat，图表公共框PChartFrame，只读代码PCodeBlock，实时终端PLogViewer。

## 状态适用

每项状态表的“不适用”具有明确含义。例如Badge没有pressed，不能绑定点击后继续当静态Badge。组件变成可选择、可关闭或可编辑时，应使用已有对应模式或先记录兼容扩展。实现验收必须覆盖其全部适用状态，不能只看默认浅色截图。
