# 公共交互与接口规范

规范 `1.2.0` 的强制规则。本文、各组件详细章节、[页面流程](patterns.md) 一起使用。原有业务行为优先保留，发现不一致时列出兼容差异，不通过视觉改造悄悄改变。接口代码描述目标契约，当前可用能力查 [组件库手册](library.md)。

## 阅读约定

“必须”属于验收条件。“默认”允许通过列出的公开属性覆盖。“不适用”表示组件没有该能力，不得为了满足状态数量添加假交互。所有尺寸为 CSS px，排版按根字号换算 rem。未逐项重述的基础颜色、间距、图标和动效遵守 [视觉基础](foundations.md)。

每个组件规范包含用途、完整公共接口、尺寸、九类状态、键盘和触控、响应式、组合示例、兼容及可验证用例。示例使用合成变量，展示契约写法，规划组件不能从真实入口导入。示例中的 `rows`、`options`、`errors` 等由调用方提供，不能据此推断组件自行查询接口。

## 共享类型

以下为详细章节使用的类型简称。属性带 `?` 为可选，未声明默认的可选属性默认为 `undefined`。事件和插槽未列出即不公开。控件均不修改传入数组或对象。公共导出是否已有对应类型，以源码为准。

```ts
type Size = 'compact' | 'default' | 'comfortable'
type Tone = 'neutral' | 'brand' | 'success' | 'warning' | 'danger' | 'info'
type ThemePalette = 'blue' | 'teal' | 'coral' | 'graphite'
type ThemeMode = 'light' | 'dark'
type IllustrationScene = 'empty' | 'search' | 'offline' | 'complete' | 'locked' | 'missing' | 'workspace'
type Value = string | number
type Key = string | number
type IconName = string // 文档占位，实际实现引用仓库已有 IconName 联合类型
type Slot<T = Record<string, never>> = (context: T) => unknown
type Placement = 'top' | 'top-start' | 'top-end' | 'bottom' | 'bottom-start' |
  'bottom-end' | 'left' | 'left-start' | 'right' | 'right-start'
type CloseReason = 'trigger' | 'escape' | 'outside' | 'select' | 'cancel' | 'programmatic'
type Control = { size?: Size; disabled?: boolean; loading?: boolean }
type Field = {
  id?: string; name?: string; label?: string; help?: string; error?: string
  required?: boolean; invalid?: boolean; disabled?: boolean; readonly?: boolean
}
type Choice<T extends Value = Value> = {
  value: T; label: string; disabled?: boolean; description?: string
}
type FocusMethods = { focus: (options?: FocusOptions) => void }
type Overlay = {
  open: boolean; placement?: Placement
  initialFocus?: () => HTMLElement | null
  returnFocus?: () => HTMLElement | null
}
type OverlayEvents = {
  'update:open': [open: boolean]
  close: [reason: CloseReason]
}
type AsyncState = 'initial' | 'loading' | 'ready' | 'empty' | 'error' | 'refreshing'
```

`Control` 默认 size 为 default，disabled 和 loading 为 false。`Field` 的布尔值默认 false，label 不代替真实可访问名称。`Overlay` 的 open 是受控必填值，placement 默认 bottom-start。所有有界浮层实例生成唯一 ID。只读与禁用组件不通过虚构 CSS 隐藏来模拟。

## 属性、插槽与透传

| 事项 | 强制规则 |
| --- | --- |
| 原生属性 | 兼容的 `id`、`name`、`form`、`autocomplete`、`inputmode`、`aria-*`、`data-*` 落在真实控件。`class`、`style` 只控制外部布局，不覆盖内部状态。冲突时显式组件属性优先并在开发环境警告。 |
| 标签 | 组合 PFormField 时由字段层提供 label/help/error，控件不再生成第二份。独立控件必须由 label、aria-label 或 aria-labelledby 获得名称。placeholder 只举例。 |
| 受控值 | 值只随父组件新值改变。事件表示请求变更，父层拒绝时 UI 恢复原值。不会同时维护不一致的内部选中值。原生暂态输入允许内部编辑缓冲。 |
| 类型 | 字符串 `"1"` 与数字 `1` 区分。文本空内容为 `''`，数值及单选未选为 null，多选未选为 `[]`。未知业务数据为 null/undefined，均不自动变 0。对象选择以稳定 key 比较。 |
| 插槽 | 已声明的具名插槽稳定，所有作用域参数有类型。插槽替代默认内容时须保留名称、键盘、状态和尺寸。不得向插槽泄漏原始凭据。 |
| 方法 | 仅公开 focus、select 或明确的滚动方法。不以组件 ref 私有 DOM 路径作为调用协议。 |
| 文案 | 业务标题、说明、状态与已公开的文案属性由消费者通过现有 i18n 提供。未单独开放属性的标准操作词复用现有 common 翻译，由本地 i18n 适配提供。组件不得自行向外请求翻译，也不在源码中硬编码中文。 |

## 事件时机与数据

1. 动作按钮每次用户激活最多发出一个 click，Enter 和 Space 遵循原生 button，不能额外绑定 keydown 再重复执行。
2. 输入先更新编辑显示，再发 `update:modelValue` 和该组件声明的 input。change 采用原生提交语义，blur 不重复发送相同值。父层根据真实事件决定保存。
3. 中文等 IME 合成期间不搜索、不提交、不接受 Enter 选项。compositionend 后只触发一次最终搜索意图。
4. 选择器一次提交一个不可变新值，随后请求关闭并回焦。多选在每次勾选时更新，关闭不撤销。日期范围属于具有显式应用步骤的例外。
5. 浮层关闭一次发 `update:open(false)` 与 `close(reason)`。父层主动置 false 时不反向再次 emit，防止关闭循环。
6. 真实请求由调用方处理并保留请求 ID。旧响应不得覆盖新条件结果。视觉 loading 不创建额外业务超时、重试或自动取消。
7. 异步乐观更新由业务层持有待确认值和恢复值。组件不因为网络失败擅自切换账号、付款方式、模型或计费分组。

## 状态优先级

| 组合 | 展示与行为 |
| --- | --- |
| disabled 与其他状态 | 首先禁止用户修改和动作。保留值与说明，已存在错误可以保留。原生禁用不进入 Tab。 |
| readonly 与 invalid | 保留焦点、选择和复制，错误文字可见，不允许修改。只读控件无需弱化成看不见。 |
| loading 与 invalid | 保留错误和输入，加载标识只表示当前工作。是否允许继续编辑由实际流程明确，不能对所有表单全量禁用。 |
| selected 与 hover | 保留选中标识，悬停只能调整选中表面，不能消除勾选或当前页语义。 |
| invalid 与 focus-visible | 错误边界与外侧焦点环并存，焦点不能被错误色覆盖。 |
| pressed 与 loading | 动作开始后维持尺寸与名称，防止重复动作，不叠加缩放或位移。 |
| 不适用状态 | 不添加 tabindex、role 或假 hover。静态 Badge 不能为了拥有 selected 变成按钮。 |

颜色默认使用 surface/text/borderControl，中性控件 hover 使用 hover，按下使用 active。primary 使用 primary/onPrimary，悬停和按下使用 primaryHover/onPrimary。危险实心控件保持 danger/onDanger，按下增加内侧轮廓，不能将浅色 active 与 onDanger 组合。选择使用 brandSoft/brand。禁用使用 surfaceMuted/textDisabled，不对整个容器统一降低透明度。焦点为 2px focus 环、偏移 2px。控件 invalid 边框使用 danger 并配错误文字。每个组件的状态矩阵进一步限定。

## 浮层定位与输入方式

- 共享定位逻辑计算可视视口、8px 边距与安全区域，默认锚点间距 6px。顺序为首选方向、翻转、沿边偏移、限制内部高度。禁止通过挤压字号适配。
- trigger 插槽必须恰好返回一个真实可聚焦触发控件。浮层层通过该控件的根节点合并指针、焦点和键盘监听，不额外生成 button 或 tabindex 包装。插槽提供的 toggle 只由点击调用一次，内部不能再重复处理同次点击。aria 关联显式绑定到该控件，调用方监听不会被覆盖。
- Teleport 必须继承最近作用域的主题、密度、方向和模态所有权。弹窗里的选项层归属该弹窗，不能落到背景 inert 区域。
- 只允许最上层处理 Esc。普通菜单关闭以后不顺带关闭父弹窗。打开二级确认可以保留父表单数据。
- Tooltip 支持 pointer hover 与键盘 focus。包含交互控件的内容采用 Popover、Menu 或 Dialog。
- 指针离开触发器进入浮层时，支持 hover 的浮层保持可见，用户可按 Esc 关闭。非持久状态气泡在滚动、pointercancel 和开始拖动时立即收起。
- 触屏无 hover，轻触读数显示，第二次触发或外部轻触关闭。滚动手势过程中不显示、不阻止惯性滚动。菜单与按钮在 pointerup 确认激活，拖动取消点击。
- 非模态浮层不使用遮罩、不锁背景。需要输入的 Popover 使用显式点击或键盘打开，焦点进入内容，关闭恢复，Tab 可按正常页面顺序离开并关闭。
- 模态打开后背景 inert，滚动锁按层引用计数。内部 Tab 循环包含所属子浮层。关闭恢复合理焦点，触发器消失时使用调用方返回位置，最后回到列表标题。

## 加载、错误与反馈

首次加载保留已知几何，列表用相同行高骨架。刷新保留旧数据、当前选择与滚动，标注最后成功更新时间。刷新失败保持旧数据并提供重试，禁止展示成“暂无数据”。部分失败逐项保留结果，展示总进度与失败重试范围。

提交默认不因按钮动画延迟。字段失败在原位置展示，首个错误聚焦，长表单可有错误摘要。全局错误包含下一步与安全请求 ID，遵守后台统一脱敏。未知错误不编造“参数错误”。UI 规范不重写服务器错误规则。

成功不默认关闭包含后续操作的流程。危险动作使用明确对象与后果，确认规则继承业务要求。充值、返利、删除、探测等最终结果依服务端状态，关闭窗口不代表取消第三方请求。自动消失通知不能成为唯一业务证据。

## 国际化与多语言

采用现有中英文 i18n 命名空间。句子整体翻译，变量使用占位符，复数通过 i18n 处理。按钮预留英文长度，测试 200% 文案膨胀和双向文本。模型名、邮箱、Request ID 使用 `dir="auto"` 或 bdi 隔离，不改变其复制值。布局使用 inline/block 逻辑属性，方向键规则随真实方向处理。

数字、日期使用明确 locale 和时区。币种始终可辨，格式化结果不能回写账务数据。必填标记附文字或朗读说明。正负号、单位、错误原因不能依赖红绿和图标单独传达。

### 标准控件文案来源

以下键已存在于当前 common 语言包，后续实现优先复用，中英文完整性一并验证。公开的 label、closeLabel 等属性始终优先。日期翻月、显示密码、跳过导航、日志运行/等待等尚无已确认通用键的文字，实施对应组件时补同层中英文键并登记，不能把下表理解为这些组件已完成国际化。

| 控件用途 | 既有翻译键 | 参数或覆盖要求 |
| --- | --- | --- |
| 清空、查询、重置 | common.clear / common.search / common.reset | 搜索框清空不能改变原查询语义。 |
| 复制与结果 | common.copy / common.copied / common.copyFailed | 复制失败不在文案参数中包含秘密。 |
| 关闭、取消、应用 | common.close / common.cancel / common.apply | 危险命令仍使用业务明确动词。 |
| 全选与已选摘要 | common.selectAll / common.selectedCount | count 为数值，完整句由翻译插值，范围另用明确标签。 |
| 展开、收起、详情 | common.expand / common.collapse / common.details | 展开对象通过 labelledby/describedby 关联。 |
| 文件选择与移除 | common.chooseFile / common.remove / common.retry | 文件名为纯文本，不能拼接HTML。 |
| 加载与处理 | common.loading / common.processing / common.saving | 只表示真实在途工作，不通过文案伪造完成。 |
| 未知、不可用、无选项 | common.unknown / common.notAvailable / common.noOptionsFound | 未知和明确零值分开。 |
| 必填与可选 | common.required / common.optional | 星号不作为唯一识别。 |

公共行为可以依赖既有本地翻译接口，不能依赖业务Store、远端翻译或页面私有文案。隔离夹具提供等价本地消息，缺少键时开发检查失败，测试不能将原始key当作合格界面文字。

## 参考与适用边界

自定义控件的语义和键盘参考 WAI-ARIA APG 中对应模式，模态、combobox、listbox、menu、tabs、radio 和 slider 各自使用对应模式。可访问性目标沿用 [质量标准](quality.md)。APG 是交互参考，达到文档结构检查不等于实际辅助技术验收通过。
