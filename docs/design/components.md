# 组件契约

以下为 59 项组件的摘要与选型速查。完整目标接口、默认值、事件、插槽、状态、交互及验收见 [逐组件手册](specs/README.md)，共享类型与事件时序见 [公共交互](interaction.md)。当前可用子集与必填参数见 [组件库手册](library.md)，目标扩展见 [实现差异](implementation-gaps.md)。[组件登记表](catalog.json) 的 `preview` 数组列举实际导出，`existing` 只记录待核对的兼容来源。

Vercel 参考只通过 Passion 组件和已登记的页面模式进入项目。组件映射、采用边界和后续更新流程见 [Vercel 参考采纳规范](references/vercel.md)。页面不得直接复制参考站的品牌资产或在局部样式中重新声明参考色值。

## 通用契约

| 项目 | 统一规则 |
| --- | --- |
| 尺寸 | `size=default`，可选 compact／comfortable，触控目标仍至少 44px |
| 颜色语义 | `tone=neutral`，可选 brand／success／warning／danger／info，组件按实际职责开放子集 |
| 表单值 | 受控 `modelValue`，通过 `update:modelValue` 变更，不修改传入对象 |
| 浮层值 | `open` 受控必填，调用方初始 false，通过 `update:open` 请求变更，可附 `close` 事件说明原因 |
| 透传 | `id`、`name`、`autocomplete`、`inputmode`、`aria-*` 落在实际控件，容器 class 单独处理 |
| 禁用 | 原生 disabled 优先，禁用时不发动作事件，原因在附近说明或可聚焦帮助入口中提供 |
| 只读 | 可以聚焦、选择和复制，不允许修改值，不能以 disabled 替代 |
| 加载 | `loading=false`，保持几何尺寸与名称，阻止重复动作，必要时 `aria-busy` |
| 错误 | `invalid=false` 与 `error` 文案分别表达状态和内容，关联同一个字段错误 ID |
| 插槽 | 带类型，明确接收的数据，不通过 DOM 查询反向读取业务值 |
| 暴露 | 只按需提供 `focus()`、`select()`、`scrollTo...()`，不暴露内部 DOM 树作为 API |
| 样式 | 公开变体和语义变量优先，页面 class 只用于外部布局，不破坏内部状态 |
| 兼容 | 迁移适配保留原字段、事件时机、返回类型及默认关闭行为 |

## 动作控件

| 组件 | 最小接口 | 行为 |
| --- | --- | --- |
| `PButton` | `variant=secondary`，primary／secondary／ghost／danger，size、disabled、loading，默认插槽、leading／trailing 插槽，click | 默认 button，提交显式 type=submit，加载不重复提交，宽度不跳动 |
| `PIconButton` | icon、必填 label、variant=ghost、size、disabled、loading，click | 图标居中，label 生成可访问名称与 Tooltip，选中态使用 pressed 或 expanded 语义 |
| `PLink` | href 或 to 二选一，external=false，默认插槽 | 导航使用链接，支持浏览器打开新页，外链标志与可访问提示一致 |
| `PCopyButton` | text、label、disabled，copied／error | 仅用户动作触发剪贴板，失败保留文本入口，成功反馈不抢焦点 |
| `PIcon` | name、size、decorative=true、label | 复用现有图标系统，decorative 时隐藏语义，独立信息图标需 label |

工作区顶部的语言、主题与公告入口共用 `PIconButton` 的 ghost 样式。图标统一 18px，桌面按钮 36px，触控按钮 44px。图标中心与按钮中心重合，悬停反馈一致，未读点不占布局空间。公告抽屉的列表、详情共用一个动态标题。

具有熟悉图标的工具操作使用图标按钮，例如刷新、复制、删除和展开。创建、保存、支付等主要命令使用清晰文字，可配图标。不能仅为了整齐把所有操作变成同宽大色块。

## 字段与输入

`PFormField` 负责 label、help、error、required、稳定 ID、标签关联与字段间距。既可包裹控件，也可供 PInput 等组合使用，不能产生重复 label 或重复朗读。默认插槽提供 controlId、describedBy、invalid。未传 ID 时生成实例唯一且稳定的 ID，多实例和 Teleport 不冲突。

认证入口与邮箱验证的页面级模式均复用 `PFormField` / `PInput`，不在页面内伪造新的通用输入组件。密码字段统一使用 `PPasswordInput`，由组件负责显隐状态、可访问名称和触控命中区，页面只提供本地化文案和业务状态。邮箱验证使用单个可访问原生输入配六格装饰视图，具体规范见[认证入口 PInput 与邮箱验证码 PInput](specs/inputs.md#pinput)。

| 组件 | 最小接口 | 特定规则 |
| --- | --- | --- |
| `PFormField` | label、id、help、error、required，默认插槽提供 controlId、describedBy、invalid | 控件与文字建立唯一关联，错误优先于帮助 |
| `PInput` | `modelValue: string`、type=text、label、help、error、disabled、readonly、原生输入属性，prefix／suffix，input／change／blur／focus | 输入事件不自动 trim、截断或变数值，密码切换按钮有名称 |
| `PPasswordInput` | `modelValue: string`、`revealed: boolean`、`showLabel`、`hideLabel`、disabled 和原生输入属性 | 基于 `PInput` 的密码字段组合。显隐按钮默认 44px 触控命中区，保留 `aria-pressed`，不改变值、不自动校验或提交。所有认证密码字段优先使用此组件。 |
| `PTextarea` | 字符串值、rows=4、resize=vertical，其余字段契约 | 换行保留，默认不无限自动增长，日志和 JSON 不使用此组件模拟只读终端 |
| `PNumberInput` | `modelValue: number|null`、step、可选 min／max、precision，change | 允许编辑中的空值与负号，失焦或提交时校验，不在每次按键时偷偷钳制数值 |
| `PSearchInput` | 字符串值、clearLabel、clearable=true，search／clear／update:modelValue | 清空立即发出值变更，IME 完成前不搜索，去抖由单一层负责 |
| `PCheckbox` | 布尔值、indeterminate=false、label，update:modelValue | 原生 checkbox 语义，Space 切换，部分选择与全选区分 |
| `PRadioGroup` | 标量值、options、label、orientation=vertical | 单选语义，方向键移动，触控标签整行命中 |
| `PSwitch` | 布尔值、label、disabled、loading，update:modelValue | 用于立即开启／关闭的二元配置，不能替代多选勾选 |
| `PSlider` | 数值、min、max、step、label、valueText | 提供键盘、数值可读文本及需要精确值时的输入方式 |
| `PThemePicker` | `modelValue,options,label,mode,disabled` | 有名称与选中标记的预设主题色盘 |
| `PFormSection` | title、可选 description，default／actions | 无外层卡片，按语义 fieldset／legend 或标题组织 |

数值上下限来自实际业务参数，不因组件默认而限制请求上下文、输出 Token、预算或超时。PNumberInput 的 `precision` 只控制合法输入与显示，不替代服务端计费精度。

表单默认在失焦或提交后校验，用户修改已报错字段时可以即时重验。首次打开不满屏报错。提交失败定位并聚焦首个错误，长表单可加一次错误摘要，逐项错误仍就近显示。

多行错误完整换行，不能仅弹 Toast。服务端返回的业务文案沿用现有脱敏与权限策略，控件不另写一套禁词清洗逻辑。

## 选择与日期

| 组件 | 最小接口 | 选型与操作 |
| --- | --- | --- |
| `PSelect` | `modelValue: string|number|null`，options 的 value／label／disabled，placeholder、clearable=false | 已知少量选项单选，Enter／Space 打开，方向键、Home／End 移动，Esc 关闭，选择后关闭 |
| `PCombobox` | 标量值、options、query、loading、error、allowCustom=false、clearable=false，update:query／search | 可搜索长选项，输入与选中值分离；`displayLabel` 只改变已选值的关闭态展示，不改变搜索和候选名称；自由值仅以明确候选项提交，具名清空不改变查询契约，IME、无结果、加载失败均有状态 |
| `PMultiSelect` | `modelValue: Array<string|number>`、options、searchable、selectAll=false | 明确全选当前结果／全部可选项的范围，部分选择可见，保留未知已选值的业务处理 |
| `PDateRangePicker` | `modelValue: DateRange 或 null`、timezone、locale、presets、min／max、clearable、apply／clear | 日期单月网格、手机底部抽屉；草稿与已应用值分离，取消不修改筛选，按日查询不做 UTC 偏移 |
| `PFileUpload` | files、accept、multiple=false、来自业务的限制，select／remove／error | 点击和拖放能力一致，原生文件入口可聚焦，不在通用组件中写死文件业务上限 |

选择器触发器具有展开状态与列表关联，单选使用 listbox／option 模式，可编辑搜索使用 combobox 模式，支持读屏当前选项。焦点管理在 DOM 焦点与 `aria-activedescendant` 中选定一种并保持一致，不能混用造成两处活动项。

H5 短选项使用锚定列表，选项过多或软键盘挤压时可用单个抽屉，共享同一值和键盘契约。单选优先 `PSelect`，短互斥模式使用 `PSegmentedControl`，业务页不混入裸 select。颜色、分组、模型、异步搜索和多选按其真实职责选择专用组件。

自有选择器最多显示八个 44px 触控选项的高度，超出在列表内部滚动并受可视视口限制。选中项滚入可见区域，不重置页面滚动。连续日期与日历的方向键、月份切换和日期禁用另有测试夹具。

## 反馈与状态

| 组件 | 最小接口 | 规则 |
| --- | --- | --- |
| `PInlineAlert` | tone=info、title 可选、dismissible=false，default／actions | 关键错误留在任务附近，只有紧急错误使用 alert，普通状态使用 status |
| `PToast` | id、message、dismissLabel，title、tone、duration、action 可选，dismiss／action | 中性浮层、状态图标及独立关闭按钮。组件默认 4 秒、带操作 8 秒，应用宿主沿用既有时长；悬停、聚焦和后台暂停 |
| `PProgress` | value 可空、max=100、label、valueText | 区分不可测进度与真实百分比，不以动画伪造完成比例 |
| `PSpinner` | size、label | 仅在确实加载时显示，区域设置 busy，重复 spinner 不重复播报 |
| `PSkeleton` | width、height、shape | 与目标内容几何一致，aria-hidden，减少动态时静态显示 |
| `PEmptyState` | title、description、icon、compact、illustration，action | 区分无数据、无搜索结果、尚未配置，禁止错误时展示空状态 |
| `PErrorState` | title、message、illustration、retryable=false、retryLabel，retry | 保留可恢复输入，错误含可用操作，不泄露内部来源或凭据 |
| `PIllustration` | scene、size、label、animated=true | 六种反馈场景和工作区品牌图共用主题色，小图静止，减少动态时直接展示终态 |
| `PBadge` | tone=neutral、size、默认插槽 | 只展示标签，不承担点击、选择和按钮职责；工作区分组标题中的倍率、专属/订阅等元信息默认使用 `neutral`，平台色只保留在图标或价格等需要辨识来源的位置 |
| `PStatusBadge` | label、tone、icon 可选 | 由业务传入状态，不在内部推断 HTTP、余额或请求结果 |
| `PStat` | label、value、unit、trend、loading、animated、formatValue | 单个指标，0 与未知分开。数值可按位滚动，`animated="updates"` 仅在更新时播放；业务决定精度与趋势含义 |
| `PMetricCard` | icon、accent=brand、默认插槽 | 承载单项 PStat 及明细或操作；图标不抢读数，卡片本身不可点击 |
| `PAvatar` | src、name、size、fallback、fallbackStyle | 通用图片头像，加载失败回退文字或指定图案；账号缺省头像由 `DefaultUserAvatar` 显示 Passion logo，用户上传的头像仍优先展示 |
| `PSecretText` | value、masked=true、revealable=false、copyable=false | 默认遮罩、按权限显隐，复制原值必须为明确操作，不将明文写入 title／日志 |

Toast 队列屏幕最多显示三条，相同事件可合并计数，其余排队。不可逆操作、支付结果和字段错误不能仅依靠短暂 Toast。组件文案可简短，业务原因必须足够支持用户采取下一步。

## 浮层

| 组件 | 最小接口 | 内容与关闭 |
| --- | --- | --- |
| `PTooltip` | content、placement=top，trigger | 纯文字说明，不放输入或按钮，hover／focus 显示，Esc 收起，有焦点时不自动消失 |
| `PPopover` | open、placement=bottom-start、triggerMode、interactive=false，trigger／default | 读数气泡默认非模态，不锁背景，不偷焦点，可交互内容需点击／键盘入口 |
| `PMenu` | open、items 或菜单项插槽，trigger，select | Enter／Space／方向键打开，roving focus，Esc 回到触发器，Tab 关闭并继续正常焦点顺序 |
| `PDialog` | open、title、可选 description、width=normal、dismissible=true、closeOnBackdrop=false、initialFocus 可选，default／footer | 同时处理焦点约束、背景 inert、滚动锁、模态层级、安全区域和主题；description 与 aria-describedby 关联 |
| `PDrawer` | id 可选，open、title、closeLabel、side=right、modal=true、width=normal、dismissible=true、initialFocus/returnFocus 可选，default／footer | 模态抽屉复用原生 dialog 的焦点循环、Esc、背景锁和回焦；非模态抽屉使用 complementary 语义，不锁背景；桌面侧向、手机全宽或 bottom 形态共享同一内容槽 |
| `PConfirmDialog` | open、title、message、confirmLabel、tone、loading，confirm | message 作为可见说明并关联 aria-describedby；具体动作文字，危险动作初始聚焦取消，关闭不重复提交 |

通用关闭原因记录为 trigger、escape、outside、select、cancel、programmatic。关闭请求只发一次，受控值由父层更新。关闭后焦点返回触发器，触发器已删除时转到相邻记录、列表标题或流程指定位置。

模态打开后 Tab／Shift+Tab 在当前模态及其所属浮层内循环。背景不可操作，不能只加 aria-modal。长结构内容初始聚焦标题，常规短表单聚焦首个合理字段，破坏性确认优先取消。关闭按钮、Esc、遮罩路径对同一关闭策略保持一致。

未保存修改的确认与在途请求能否取消由业务负责。提交期间防重复点击，关闭窗体不能被解释为第三方付费请求已经取消。状态气泡优先 hover／focus／轻触显示，滚动或 pointercancel 即关闭，手指滑动不出现晃动或卡住滚动。

轻量更多菜单不加大标题、独立关闭按钮、全屏遮罩或重复说明。点击触发器、外部、Esc、Tab 均能收起。菜单必须在锚点翻转和滚动后仍可使用。

## 导航与分页

| 组件 | 最小接口 | 行为 |
| --- | --- | --- |
| `PTabs` | modelValue、items、activation=manual、orientation、listTarget | 横向左右键、纵向上下键移动，Enter／Space 激活；切换目录容器仅移动 tablist，保留面板 |
| `PSegmentedControl` | modelValue、options、label | 切换小型互斥模式，使用 radio-group 语义，不当作任意路由菜单 |
| `PBreadcrumbs` | items、current | 使用导航语义，最后一项标记当前页，手机可折叠中间层但保留访问 |
| `PPagination` | page、pageSize、total、pageSizeOptions、loading，update:page／update:pageSize | 一基页码，空数据禁止无效翻页，页容量改变由业务统一重置页码，触控目标完整 |

路由型页签继续使用链接和 Router 的当前位置语义，不能直接套用局部内容切换的 ARIA tab 模式。

## 表格与数据展示

| 组件 | 最小接口 | 责任 |
| --- | --- | --- |
| `PTable` | caption、default 插槽 | 静态 table 语义与基础单元格，无查询和选择状态 |
| `PDataTable` | rows、columns、rowKey、caption、loading、selectedKeys、sort、sortMode、mobileLayout、mobileDetailsOpen、mobileLeading、mobileSubtitle、mobileSelection、desktopFrom、resizableColumns，cell／empty／mobile-row／row-actions 插槽 | 受控三态排序和选择，复用同一单元格与格式化，保留现有虚拟化能力；records 布局可声明移动端头部来源、编号、选择框和详情默认展开状态；可选启用桌面列宽分隔条，默认关闭 |
| `PRecordCard` | identity／status／summary／details／actions／selection 插槽 | 组织手机记录结构，不获取业务数据，不再嵌套表面卡片 |
| `PDescriptionList` | items 或 default 插槽，columns=1 | 键值说明，长值换行，未知值按统一占位 |
| `PChartFrame` | title、unit、range、loading、error，chart／legend／fallback／actions | 提供标题、数据状态、读数容器和替代展示，图表算法留在业务层 |
| `PCodeBlock` | code、language=text、wrap=false、copyable=true | 只读文本默认转义，长行局部横向滚动，复制有反馈 |
| `PLogViewer` | entries、running、follow=true、height，update:follow | 固定高度、向下追加、暂停跟随、批量更新与结束状态 |

列定义至少包含 key、label、align、sortable、formatter、mobileRole。角色为 identity、status、summary、detail、actions 或 hidden，hidden 仅在权限或业务明确不展示时使用。排序由业务决定本地或服务端，不能对当前页做本地排序后声称全量排序。

rowKey 使用稳定业务 ID。选择范围明确为本页、当前筛选或全部，跨页选择必须有已有 API 支持。表头全选具有部分选中状态。排序列有 aria-sort，表格有标题或 caption，操作列有名称。

时间、数值和金额右对齐，标识与描述左对齐。可以横向滚动的桌面表格保留首列或操作列的可见性，但须测试叠层与遮挡。移动端不直接隐藏核心业务字段，其余字段在详情中保留。

虚拟化按实际 DOM 和交互规模测量后启用，不把启用阈值当成最大数据条数。动态高度卡片、展开详情和辅助技术阅读顺序必须单独验证。

日志使用等宽字体与深色终端表面，外层弹窗继续随全站浅深主题。手机固定目标高度 320px，桌面 384px，实际高度受可视视口限制。新行从下方追加，超出后内部滚动。显示指标用途、观测值、分析与结论，但避免重复输出相同元数据。状态消息有时间与级别，颜色之外保留文字，既有敏感词脱敏规则继续适用。

日志按批次短淡入，实时进度直接更新，不等待逐字动画。用户向上查看历史后停止自动跟随，并显示回到底部入口。默认可见 DOM 不超过 500 行，完整结果通过现有报告、按需加载或导出访问，不能静默丢弃业务证据。

## 页面布局组件

| 组件 | 最小接口 | 责任 |
| --- | --- | --- |
| `PAppShell` | navigation／header／default／overlays | 按用户、管理员、公开入口组合，不自行判断权限 |
| `PPageHeader` | title、description 可选，actions | 唯一 H1 与主要动作，不重复业务概览 |
| `PListToolbar` | activeFilters、filtersOpen、filterLabel，search／actions／filters／secondary | H5 显示筛选数量，支持显式默认展开 |
| `PFilterPanel` | label、activeCount 可选、layout=rail/bar，leading／default／actions | 默认 rail 可组合窄侧栏，bar 适用于全宽列表顶部，可把页签放入 leading。1024px 起默认展开，手机和平板默认收起。没有筛选字段时隐藏展开按钮。触屏目标至少 44px，跨断点隐藏字段前回焦触发按钮。不保存查询、不发请求 |
| `PBatchBar` | selectedCount、scope、loading，actions，clear | 清楚说明范围，避让底部内容，操作保持现有权限 |
| `PDetailPanel` | open、title、modal=false，default／actions | 宽屏侧栏与窄屏详情容器共享内容，不绑定业务 API |
| `PSettingsSection` | title、description、dirty、saving、layout，default／aside／actions | split 分区或 panel 面板；单字段可绑定 controlAttrs，保存由页面控制 |

## 参考采纳的组合模式

这些是由多个公共组件组合出来的页面模式，不是新的业务组件。实现时优先复用已有入口，只有出现第二个真实消费者并且交互语义一致时，才抽取新的公共组件。

| 模式 | 组合 | 规则 |
| --- | --- | --- |
| `PublicHeader` | `PublicLogo`、`PublicPreferences`、`PButton`、`PIconButton` | 紧凑品牌入口和主要导航共享一条基线，手机将菜单和偏好保留为可触控操作 |
| `PublicHero` | `PBadge`、`PButton`、`PLink`、领域视觉组件 | 只保留一个主操作，视觉内容使用 PassionAPI 自有资产，首屏信息顺序在窄屏不改变 |
| `PublicFeatureSection` | `PChartFrame`、`PCodeBlock`、`PListToolbar` 或领域展示组件 | 内容和演示交替排列，数据与说明使用同一阅读起始线 |
| `AuthEntryShell` | `AuthLayout`、`PButton`、`PFormField`、`PInput`、`PInlineAlert` | 保留认证流程与协议，局部主题样式通过公共变量接入，不能改变请求顺序 |
| `AuthProviderStack` | `PButton`、`PIcon`、`PMenu` | 主要邮箱动作优先，附加方式单列，触控高度至少 44px，其他方式渐进展开 |
| `OverlaySurface` | `PTooltip`、`PMenu`、`PDialog`、`PDrawer` | 浮层才使用升高表面，焦点、Esc、外部点击和主题继承遵循公共交互契约 |
| `SidebarNavigation` | `AppLayout`、权限感知路由、`PIconButton`、`PMenu` | 品牌和侧栏设置固定，导航区独立滚动；折叠、展开、子项和 H5 抽屉沿用现有权限及路由行为。用户入口按工作台、模型服务、资金账户、我的账户分组，首组标题直接进入列表，后续分组以细分隔线和额外留白建立层级，不使用套卡片。底部账户行高约 50px，显示 20px 圆形头像和单行用户名；无上传头像时显示 Passion logo，更多与公告采用圆形图标操作；邮箱与角色放在账户浮层内，折叠时只显示头像 |
| `SidebarSearch` | `PSearchInput`、`PIcon`、当前可见菜单 | 仅桌面展开侧栏显示，点击或按 F 打开左侧锚定面板。按译名与路径筛选，分组作次行，上下键选择、Enter 跳转、Esc 关闭。收起态及移动抽屉不挂载。见[导航规范](specs/navigation.md) |
| `HeaderToolbar` | `AppHeader`、`PIconButton`、页面上下文 | 最左侧图标控制桌面侧栏或打开移动抽屉，右侧固定为语言、主题、公告。账户身份与常用操作由侧栏底部的账户浮层承载，页面标题只在一个位置出现 |
| `SidebarAccountPopover` | `AppSidebar`、`SidebarItemsPanel`、`DefaultUserAvatar`、`PAvatar`、`AnnouncementBell`、`PIconButton` | [底部账户行](specs/navigation.md#侧栏底部账户行)使用单行用户名和独立公告入口；有上传头像时保留图片，无头像时使用 Passion logo。账户菜单右侧打开独立排序面板，窄屏原位切换。固定项可拖动不可隐藏，支持键盘和单步调整。Esc 逐层回焦。 |

## 必备交付材料

每个组件实现时提供同目录测试、公开类型、使用示例、状态矩阵和兼容说明。示例覆盖长中文、长英文、未知值、错误、加载、禁用、只读、浅深主题与触控。只有完成 [质量标准](quality.md) 才标记稳定，尚无多个实际消费者的业务组件不包装成空泛的通用组件。
