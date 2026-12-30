# 输入与字段详细规范

## 单项与批量表单

密钥表单使用 `PFormField` 将标签、说明和错误关联到实际输入。金额用 `PNumberInput` 的前缀插槽显示单位，监听 `validityChange`，同步校验按钮和提交处理函数。草稿无效时禁止发送上次的有效数值。单项沿用 0.01 的金额步长，留空或 0 表示不限额。批量编辑允许任意有效小数，勾选后必填，0 有效。

批量字段使用左对齐的 `PCheckbox` 明确选择修改项。桌面将控件与勾选项并排，540px 及以下将控件置于勾选项下方。未勾选项不参与校验和提交。失败明细放在可滚动的 `PInlineAlert` 内，重试只包含失败的记录。传送到页面外的表单和底部操作栏分别绑定当前外观。

共享类型、默认值与输入事件顺序见 [公共契约](../interaction.md)。每个字段的业务范围由原业务配置提供，不在 UI 中新增额度、上下文或时间限制。

<a id="pinput"></a>
## PInput

单行文本、邮箱、密码等输入。金额精度与数字暂态采用 PNumberInput，长文本采用 PTextarea。

### 接口

```ts
type Props = Field & {
  modelValue: string; size?: Size
  type?: 'text' | 'email' | 'password' | 'url' | 'tel' | 'search' // text
  placeholder?: string; autocomplete?: string; inputmode?: string
  maxlength?: number; minlength?: number; pattern?: string
  revealable?: boolean // false，仅 password 有效
}
type Events = {
  'update:modelValue': [value: string]; input: [event: Event]
  change: [event: Event]; focus: [event: FocusEvent]; blur: [event: FocusEvent]
}
type Slots = { prefix: Slot; suffix: Slot }
type Methods = FocusMethods & { select: () => void }
```

label/help/error 独立用法可组合字段层，外层已经 PFormField 时不再传。默认 size=default。输入原生 form、enterkeyhint 透传。

### 视觉与状态

高 32/36/40，水平内边距 12，边框 1，圆角 6。触控字体 16，实际目标至少 44 高，prefix/suffix 间距 8，不盖住文本。

全站原生输入框与多行文本框的 `::placeholder` 统一使用 `--p-type-placeholder`（默认 13px、常规字重、站内无衬线字体）。占位文字沿用控件行高和所属主题的提示色；不可通过缩小输入值字号、降低控件高度或改变焦点边框来调整提示文字。

| 状态 | 规则 |
| --- | --- |
| default | surface、text、borderControl，placeholder 使用 textSecondary。 |
| hover | 轻微边界变化，保持 1px。 |
| focus-visible | 所有单行输入、搜索、文本域、日期和选择控件使用 `--p-control-focus-shadow` 强化 Passion 中性灰边界，不显示外扩光圈。颜色按浅深主题取灰阶，但不随蓝、青绿、珊瑚或石墨主题色盘改变。鼠标与键盘聚焦保持一致的 1px 边界，不改变高度。 |
| pressed | 不适用，原生光标定位。 |
| selected | 原生文本选择，不自定义成条目选中。 |
| disabled | 原生禁用，值保留，不发修改事件。 |
| readonly | 可聚焦、选中、复制，表面不弱化。 |
| loading | 不适用，由字段后缀或所在区域显示加载。 |
| invalid | danger 边界与 aria-invalid，聚焦时保持 danger 边界，不叠加品牌色或外扩光圈，错误就近完整换行。 |

### 交互与可访问性

不自动 trim、大小写转换、截断或把字符串变数值。IME 完整保留。密码显隐按钮有“显示/隐藏密码”名称，切换不丢光标或值。粘贴和密码管理器可用，不拦截原生复制。

### 响应式与组合

表单默认占满轨道，min-width=0。窄屏 label 在上，长错误推高字段。父层决定单列或双列，组件不读取视口发业务请求。

### 示例

```vue
<PFormField v-slot="field" label="邮箱" :error="errors.email" required>
  <PInput :id="field.controlId" v-model="email" type="email" autocomplete="email" :aria-describedby="field.describedBy" :aria-invalid="field.invalid" />
</PFormField>
```

### 兼容

预览已导出，密码显隐需按实际实现核对。迁移保留原 maxlength、自动填充与 change 时机，限制值不能从示例复制进业务。

#### 原型：认证入口 PInput

这是 `PInput` 在登录和注册入口中的页面级视觉原型，不是新的公共组件。结构、props、事件和输入行为继续由 `PFormField` 与 `PInput` 提供，视觉样式由 `AuthLayout` 限定在 `.public-entry` 的认证表单中。其他页面继续使用上方的通用 PInput 规范，不自动套用此变体。

| 部位 | 规范 |
| --- | --- |
| 字段组合 | `PFormField` 提供 label、错误和稳定 ID。认证页 label 可视觉隐藏，但必须保留可访问名称。邮箱和密码控件使用单列同宽布局。 |
| 控件外形 | 桌面高度 40px，触屏和平板至少 44px；圆角 8px；左右内边距 12px；宽度填满表单轨道。 |
| 输入文字 | 输入字号 16px、行高 24px、常规字重。placeholder 使用中性次级文字色，不用品牌色模拟真实值。 |
| 表面与边界 | 使用 `--p-public-entry-input-surface`、`--p-public-entry-input-text`、`--p-public-entry-input-placeholder` 和对应的 shadow tokens。1px 边界由内侧阴影绘制，状态变化不改变盒子尺寸。浅色和深色主题分别提供同名语义变量。 |
| 密码操作 | 显示/隐藏按钮保留在输入尾部插槽，沿用 `PInput` 的可访问名称和焦点行为，不遮挡文字或改变控件高度。 |

| 状态 | 视觉规则 |
| --- | --- |
| 默认状态 | 使用主题输入表面和 1px 中性内侧边界。 |
| 悬停状态 | 增强中性边界，不改变尺寸；禁用或错误状态不覆盖各自状态。 |
| 聚焦状态 | 使用 `--p-control-focus-shadow` 只强化中性边界，不显示外扩光圈，焦点变化不移动周边字段。 |
| 错误状态 | 1px danger 边界；聚焦时保持 danger 边界且不显示外扩光圈，错误文字由字段层展示。 |
| 自动填充状态 | 覆盖 `:autofill` 和 `:-webkit-autofill` 的浏览器默认底色、文字和光标颜色，匹配当前主题输入表面，避免蓝灰填充块或色带。 |
| 禁用与只读状态 | 保持 `PInput` 原生语义与基础规范，不因认证主题恢复可编辑状态。 |
| 减少动态与强制颜色 | 减少动态时移除过渡；强制颜色模式使用系统边框与系统焦点色。 |

该原型的样式变量在 `tokens.json` 定义并由 token CSS 输出，`public-brand.css` 负责认证入口主题映射，`AuthLayout.vue` 负责局部套用。后续登录或注册视觉调整先更新本原型，再按此记录验证浅色、深色、自动填充、错误与触屏状态。Vercel 参考的采纳边界见 [Vercel 参考采纳规范](../references/vercel.md)。

#### 原型：邮箱验证码 PInput

邮箱验证页继续由一个原生输入承载验证码，使用 `autocomplete="one-time-code"`、数字键盘、粘贴和密码管理器自动填入。六格是该页面的视觉呈现，不拆成六个输入框，以避免焦点跳转、粘贴丢位和读屏重复朗读。输入满六位后自动验证，提交期间阻止重复请求；失败后保留代码并聚焦输入，用户可直接修正重试。

| 部位 | 规范 |
| --- | --- |
| 页面布局 | 黑色品牌背景在深色模式下铺满视口，Passion 标识置于左上角，主题和语言偏好保留在右上角。主要内容无卡片、居中显示，宽度不超过 328px；底部仅显示已配置的协议链接。 |
| 标题与说明 | 标题使用 32px/40px 中粗字重，手机使用 28px/36px。说明居中，邮箱独立一行并允许长地址断行。 |
| 验证码格 | 六格等宽，间隔 8px，高 48px，细边界和小圆角。当前输入位置用主题焦点色标识，已有数字可见。 |
| 错误与加载 | 字段错误和请求失败就近留在页面内，不同时弹出重复 Toast。加载文本使用 `role="status"`，处理时禁用输入与重复提交。 |
| 辅助输入 | 验证码说明对读屏可见，视觉上可隐藏。支持键盘输入、整段粘贴、移动端一次性验证码建议和原生输入法。 |

六格样式是 `EmailVerifyView.vue` 的页面模式，不登记为可跨页面直接套用的 OTP 组件。若后续登录二次验证需要相同交互，应先抽取可复用组件并补齐公共接口、状态和跨页面测试。

### 验收

1. 中文 IME、首尾空格、邮箱与粘贴保持原值，label 只朗读一次。
2. readonly 能复制，disabled 不可修改，invalid 聚焦环仍可见。
3. 手机聚焦不意外放大，软键盘出现后字段与错误可滚到可见位置。

<a id="ppasswordinput"></a>
## PPasswordInput

用于登录、注册、重置密码和 OAuth 账号绑定。组件组合 `PInput` 与 `PIconButton`，不持有密码业务状态，也不触发认证请求。

### 接口

```ts
type Props = {
  modelValue: string; revealed?: boolean
  showLabel: string; hideLabel: string; controls?: string
  disabled?: boolean
  // PInput 原生输入属性通过 attrs 透传
}
type Events = {
  'update:modelValue': [value: string]
  'update:revealed': [value: boolean]
}
type Slots = { prefix: Slot; suffix: Slot }
type Methods = {}
```

`revealed` 默认 false，`disabled` 默认 false。调用方提供本地化的 show/hide 名称及字段 ID。传入 suffix 时由调用方接管默认显隐控件，其他属性透传至内部原生 input。

### 视觉与状态

沿用 PInput 的宽度、圆角、边界、字体、自动填充、焦点与错误样式。显隐按钮位于末尾，不挤压输入文本；桌面沿用默认控件高度，触屏最小命中区为 44px。

| 状态 | 规则 |
| --- | --- |
| default | 隐藏密码，按钮名称为 showLabel，aria-pressed=false。 |
| hover | 显隐按钮反馈沿用 PIconButton，不改变字段尺寸。 |
| focus-visible | 输入框和显隐按钮分别显示可见焦点，不互相吞掉焦点。 |
| pressed | 按钮更新 revealed，密码值和选区不由组件主动清空。 |
| selected | 原生密码文本选择和密码管理器行为保持可用。 |
| disabled | 输入和显隐按钮同时禁用，值保留，不发更新事件。 |
| readonly | 原生只读语义由透传属性控制，显隐仍可用于查看已有值。 |
| loading | 不适用；所在表单控制加载和提交状态。 |
| invalid | aria-invalid 与 aria-describedby 原样透传到真实 input，边界及说明由 PFormField 和 PInput 呈现。 |

### 交互与可访问性

显隐按钮以 button 呈现，使用 showLabel/hideLabel 作为 aria-label，aria-pressed 与 revealed 同步；可选 controls 写入 aria-controls。切换只改变 input type，不 trim、格式化、验证或提交 modelValue。禁用时不得切换。按钮不应导致表单提交。

### 响应式与组合

内部 input 始终填满 PInput 的剩余宽度，长值不撑宽布局。触屏目标至少 44px，窄屏、软键盘和 200% 字体下不发生横向溢出。与 PFormField 组合时 ID、错误和帮助关联绑定在组件传入的原生属性上。

### 示例

```vue
<PFormField v-slot="field" label="密码" :error="errors.password">
  <PPasswordInput v-model="password" v-model:revealed="showPassword"
    :id="field.controlId" :aria-invalid="field.invalid" :aria-describedby="field.describedBy"
    :show-label="t('auth.showPassword')" :hide-label="t('auth.hidePassword')" />
</PFormField>
```

### 兼容

组件只提供视觉和输入组合，不改变浏览器 autofill、autocomplete、密码长度、校验时机或后端字段。必须通过 attrs 透传原生输入属性；只读、禁用和无障碍关联均需落在内部 input 上。

### 验收

1. 默认 type=password，切换后 type=text，aria-label 与 aria-pressed 同步。
2. 输入值原样保留，空格和输入事件不被组件清理。
3. disabled 同时禁用输入和切换按钮，且不发 update:revealed。

<a id="ptextarea"></a>
## PTextarea

多行可编辑文字、说明或 JSON 输入，保留原始换行。

### 接口

```ts
type Props = Field & {
  modelValue: string; rows?: number // 4
  resize?: 'vertical' | 'none' // vertical
  placeholder?: string; maxlength?: number; minlength?: number
  wrap?: 'soft' | 'hard' // soft
}
type Events = { 'update:modelValue': [value: string]; input: [event: Event]; change: [event: Event]; focus: [event: FocusEvent]; blur: [event: FocusEvent] }
type Slots = Record<string, never>
type Methods = FocusMethods & { select: () => void }
```

### 视觉与状态

默认四行，正文 14/22，触控 16/24，内边距 12，边框 1，圆角 6。最小高度按 rows 计算，不无限随输入增长，不允许横向 resize 撑破布局。

| 状态 | 规则 |
| --- | --- |
| default | 保留换行，surface 背景。 |
| hover | 保持几何，边界反馈。 |
| focus-visible | 控件外环，选区不遮挡。 |
| pressed | 不适用。 |
| selected | 原生多行文本选择。 |
| disabled | 原生禁用，文本不清空。 |
| readonly | 可以滚动、选择、复制。 |
| loading | 不适用。 |
| invalid | danger 边界与字段错误。 |

### 交互与可访问性

Enter 插入换行，Tab 正常移动焦点，不擅自作为代码缩进。自定义快捷提交需要业务显式授权并保留按钮。字符计数只在业务提供上限时显示，不按字节数冒充字符数。

### 响应式与组合

宽度随轨道，手机软键盘不遮挡末行。日志采用 PLogViewer，只读代码采用 PCodeBlock，避免用 textarea 承担所有展示。

### 示例

```vue
<PTextarea v-model="description" label="分组描述" :rows="4" :error="errors.description" />
```

### 兼容

预览已导出。原有业务中的代码编辑能力保留在领域编辑器，不能换成基础文本框后丢失校验或快捷操作。

### 验收

1. 多行粘贴、IME 与空行 round-trip 不改变内容。
2. 200% 字体和 320px 下无整页横向溢出，resize 只影响本字段。
3. readonly 可以选择滚动，错误关联同一控件，Enter 不触发表单提交。

<a id="pnumberinput"></a>
## PNumberInput

需要数值校验的倍率、数量和业务配置。账务原始高精度字符串采用领域十进制输入适配器，不能转 JS number 后丢失精度。

### 接口

```ts
type Props = Field & {
  modelValue: number | null; size?: Size
  min?: number; max?: number; step?: number // 1
  precision?: number; controls?: boolean // false
  locale?: string; placeholder?: string
  incrementLabel?: string; decrementLabel?: string // controls=true 时必传
}
type Events = {
  'update:modelValue': [value: number | null]
  change: [value: number | null]
  invalid: [detail: { input: string; reason: 'syntax' | 'range' | 'precision' }]
  validityChange: [detail: { valid: boolean; reason?: 'syntax' | 'range' | 'precision' }]
  focus: [event: FocusEvent]; blur: [event: FocusEvent]
}
type Slots = { prefix: Slot; suffix: Slot }
type Methods = FocusMethods & { select: () => void }
```

不传 min/max 即无组件范围限制。precision 不传时不额外舍入。step 必须为正数，precision 为非负整数。

### 视觉与状态

同 PInput，数字 tabular-nums，单位后缀与值分离。有步进器时每个按钮独立 44px 触控区，不能覆盖输入。

| 状态 | 规则 |
| --- | --- |
| default | null 显示空，0 显示 0。 |
| hover | 控件边界反馈，步进器沿用按钮。 |
| focus-visible | 输入与步进器分别可聚焦。 |
| pressed | 仅步进器有按下反馈，一次点击一个 step。 |
| selected | 原生文本选择。 |
| disabled | 输入及步进器均禁用。 |
| readonly | 可选中复制，步进器不可改值。 |
| loading | 不适用。 |
| invalid | 暂态失焦后错误，保留原输入，不偷偷钳制。 |

### 交互与可访问性

编辑缓冲允许空、负号、小数点。合法数发 update，清空发 null，无效暂态不把旧值变成 0。失焦/Enter 发 change 或 invalid，一次提交不重复。初始化和编辑有效性变化发 validityChange，自定义保存流程据此禁用提交。无效的非空编辑值也参与原生表单校验，避免带着旧的合法值提交。父层拒绝 update 后恢复真实值，父层外部换值清除旧错误。显式步进需要两个可访问名称，支持上下方向键，滚轮不改变值。spinbutton 仅在实现完整数值键盘模式时使用，否则保留文本输入和明确标签。

不传 locale 使用 ASCII 小数点。显式 locale 使用对应的数字、小数点和负号，输入不接受千位分组符。科学记数法可用，precision 校验展开后的有效小数位，不进行舍入。步进从当前有效值增减一个 step，超出范围的方向禁用；空值从对应 min/max 开始，没有该边界时从 0 开始。不合法的 step、precision 或上下界禁止步进。缺少步进名称时保留纯文本输入，不生成无名称按钮。

### 响应式与组合

inputmode 按允许小数/负数选择，不能因手机键盘没有负号阻止负收益场景。前端显示精度与账务精度分开，单位和倍率说明在字段层。

### 示例

```vue
<PNumberInput v-model="priceMultiplier" label="价格倍率" :step="0.1" :precision="4" :error="errors.multiplier" />
```

### 兼容

预览已导出。迁移核对旧 string/number 值类型和空值处理，高精度金额必须保留现有精确类型，不因为统一 UI 改为浮点计算。字段允许清空时，业务层须决定 null 的提交规则；组件不把 null 变成 0。只读和禁用不提交修改，附加验证与保存状态仍由页面管理。

### 验收

1. 输入空、`-`、`0.`、`0.125` 不跳光标或被提前改值。
2. 超范围失焦保留文本并给出原因，不自动改成边界值。
3. null、0、负数及步进边界正确，disabled/readonly 不发 update。

<a id="psearchinput"></a>
## PSearchInput

查询关键词输入，组件负责输入语义，查询和请求归属父层。

### 接口

```ts
type Props = Field & { modelValue: string; placeholder?: string; clearable?: boolean; clearLabel: string; size?: Size } // clearable=true, size=default
type Events = {
  'update:modelValue': [value: string]
  search: [detail: { value: string; reason: 'input' | 'enter' | 'clear' }]
  clear: []; focus: [event: FocusEvent]; blur: [event: FocusEvent]
}
type Slots = { suffix: Slot }
type Methods = FocusMethods & { select: () => void }
```

### 视觉与状态

同 PInput，前置搜索图标 18，末尾清空按钮固定位置，仅非空显示。桌面工具栏宽 240–416，手机整行。

| 状态 | 规则 |
| --- | --- |
| default | type=search，有独立 label。 |
| hover | 同 PInput。 |
| focus-visible | 输入和清空按钮分别有焦点。 |
| pressed | 仅清空按钮有反馈。 |
| selected | 原生文本选择。 |
| disabled | 输入和清空均不可用。 |
| readonly | 保留值和复制，清空不可用。 |
| loading | 不适用，请求状态在结果区展示。 |
| invalid | 字段层展示不支持的查询语法。 |

### 交互与可访问性

IME 合成不发 search，结束后一次。组件不去抖，父层统一默认 300ms，Enter 立即执行并取消待执行去抖，清空立即查询。输入有值时，Esc 阻止浏览器默认清空，保留用户输入。输入为空时，Esc 交给外层弹窗或菜单处理。点击清除按钮后焦点留在搜索框。原生 search 取消事件归并一次 clear。

### 响应式与组合

用 PListToolbar search 插槽，搜索结果状态在列表区域。清空后焦点回输入，结果更新不抢焦点。

### 示例

```vue
<PSearchInput v-model="query" label="搜索账号" clear-label="清空搜索" placeholder="名称或模型" @search="scheduleSearch" />
```

### 兼容

预览已导出，clearLabel 必传。label 为搜索框的无障碍名称，可见标签交给 PFormField。现有 SearchInput 已有去抖时只保留一层，保留原 query 参数与 URL 同步。

### 验收

1. 输入中文一次合成只触发一次有效搜索，Enter 不重复发请求。
2. 清空更新值、发 clear 并保持焦点，慢旧响应不覆盖新结果。
3. 无结果时仍可修改或清空关键词，手机宽度不与操作栏重叠。

<a id="pcheckbox"></a>
## PCheckbox

独立勾选或多项选择，不用于立即保存远端开关。

### 接口

```ts
type Props = {
  modelValue: boolean; label: string; indeterminate?: boolean // false
  disabled?: boolean; invalid?: boolean; required?: boolean
  id?: string; name?: string; value?: string; hideLabel?: boolean // false
}
type Events = { 'update:modelValue': [checked: boolean]; change: [event: Event] }
type Slots = { description: Slot }
type Methods = FocusMethods
```

### 视觉与状态

方框 16，圆角 4，图文间距 8，点击 label 及周围占位最小 44。选中实色 brand 配可辨勾号，部分选中为横线。

| 状态 | 规则 |
| --- | --- |
| default | surface、borderControl。 |
| hover | 边界和轻微 hover 背景。 |
| focus-visible | 环作用于方框且不被 label 裁切。 |
| pressed | 原生按下反馈。 |
| selected | 勾号或 indeterminate 横线，不只变色。 |
| disabled | 原生禁用，已选仍能辨认。 |
| readonly | 不提供原生 readonly，以静态文本表示只读结论。 |
| loading | 不适用，批量任务区域单独忙碌。 |
| invalid | aria-invalid 与字段错误关联。 |

### 交互与可访问性

原生 checkbox，Space 切换，indeterminate 通过 DOM 属性与 mixed 语义同步。点击部分选中默认请求全选 true，由父层更新集合。hideLabel 仅视觉隐藏，名称仍可读。

### 响应式与组合

长标签换行，框与第一行对齐。表头全选需说明“本页”或实际选择范围，不由组件猜测。

`AccessPolicyEditor` 的 `.p-choice-grid` 依据可用宽度排列，每列基准 220px，列间隔 12px，窄屏单列。每行内边距 6px × 8px，触控目标至少 44px。`description` 插槽在标签下显示可折行的辅助信息，例如等宽权限 ID，不能嵌入其他按钮。禁用项不响应悬停，减少动效时关闭过渡。

分组超过 8 项显示搜索框。用 `fieldset` 和 `legend` 命名每组选择，按规则身份保留筛选条件；删除前一条规则时不可沿用其搜索词。筛选不改选中集合，账户与分组权限共享数组时只能增删目标值。全权确认单独处理，取消后焦点回到复选框。

### 示例

```vue
<PCheckbox :model-value="allSelected" :indeterminate="partSelected" label="选择本页账号" @update:model-value="selectPage" />
```

### 兼容

预览已导出。保留原生表单 value，不能把集合值传入布尔 modelValue。行选择使用稳定 ID。

### 验收

1. mixed 经 Space 请求 true，父层拒绝更新时保持原状态。
2. 点击两行长 label 仅切换一次，隐藏标签仍可访问。
3. disabled 不触发 update，表头三种选择状态均有文本或语义。

<a id="pradiogroup"></a>
## PRadioGroup

明确标签的互斥选项，适合需同时比较的短列表。

### 接口

```ts
type Props = Field & {
  modelValue: Value | null; options: Choice[]
  orientation?: 'vertical' | 'horizontal' // vertical
}
type Events = { 'update:modelValue': [value: Value] }
type Slots = { option: Slot<{ option: Choice; checked: boolean }> }
type Methods = FocusMethods
```

### 视觉与状态

圆形 16，选中中心实点，项间距 8，整行目标 44。长说明在标签下，不能把整页表单包成单选卡片。

| 状态 | 规则 |
| --- | --- |
| default | 未选圆框与可读 label。 |
| hover | 局部 hover，不改变记录尺寸。 |
| focus-visible | 当前 radio 外环。 |
| pressed | 原生按下。 |
| selected | 圆点与 checked。 |
| disabled | 可单项或全组禁用，方向键跳过。 |
| readonly | 以只读选项说明呈现，不伪造禁用。 |
| loading | 不适用，选项加载由区域负责。 |
| invalid | 组级错误和关联。 |

### 交互与可访问性

使用同名原生 radio 或完整 radiogroup。Tab 进入当前选中或首个可用项，方向键循环移动并选择，Space 选择，不把每项都放入 Tab 顺序。无选中 null 保留为空，不能自动选第一项。

### 响应式与组合

水平排列空间不足改为纵向，内容和顺序不变。必须保留字段总标签，复杂业务卡片选项由领域组件组合。

### 示例

```vue
<PRadioGroup v-model="cacheTtl" label="默认缓存时长" :options="ttlOptions" />
```

### 兼容

预览已导出。`RadioOption<T>` 继承 `Option<T>`，增加可选 `description`。通过公共入口导入，保留原值类型及默认 null，缓存 TTL 等行为仍由业务层和后端解释。选项值在同组内唯一，数字 `1` 与字符串 `"1"` 可分别选择。

组级支持 `id`、`name`、`help`、`error`、`required`、`disabled`、`readonly`、`invalid` 和 `describedBy`。原生 radio 使用同名和单一 Tab 入口，方向键循环选择并跳过禁用项。父级拒绝更新时恢复原生 checked 状态。`focus(options?)` 聚焦已选可用项或首个可用项。只读状态展示所选文本和说明，不渲染禁用 radio。

水平模式在小于 640px 时改为纵排，所有选项均保留至少 44px 行目标。选择圈和焦点使用中性文本及输入焦点 token；减少动态时移除背景过渡，强制颜色模式恢复原生圆框。选项插槽只放文本、图标及状态，不嵌套其他交互控件。说明仍保留可访问关联。

账号类别、供应商模式与 API 协议通过[账号选择字段](../account-choice-fields.md)复用。选项与说明由业务提供，控件不解释协议或默认端点。组内选择不能触发表单提交。

### 验收

1. 键盘跳过 disabled 选项，组选中值始终只有一个。
2. null 不被自动变成首项，数字和字符串值区分。
3. 手机标签整行可点，读屏能知道总标签与选中状态。

<a id="pswitch"></a>
## PSwitch

二元状态开关。立即保存与随表单保存由父层明确，同一页面不能混淆。

### 接口

```ts
type Props = { modelValue: boolean; label: string; disabled?: boolean; loading?: boolean; id?: string; name?: string; describedBy?: string }
type Events = { 'update:modelValue': [value: boolean] }
type Slots = Record<string, never>
type Methods = FocusMethods
```

### 视觉与状态

轨道 32×18、滑块 14，触控区域至少 44 高，标签间距 8。关闭为中性，开启 brand。位置与语义共同表达状态。

| 状态 | 规则 |
| --- | --- |
| default | 关闭位置与 aria-checked=false。 |
| hover | 轻微轨道反馈。 |
| focus-visible | 轨道外独立环。 |
| pressed | 不拉伸滑块或放大。 |
| selected | 开启位置与 aria-checked=true。 |
| disabled | 无切换，当前状态可辨。 |
| readonly | 不适用，改用静态状态。 |
| loading | 当前位置保留，标记 busy，禁止再次切换。 |
| invalid | 不适用，保存失败在附近说明并由父层恢复值。 |

### 交互与可访问性

button role=switch 或原生支持实现，Space 切换，Enter 遵循所选原生按钮模式。label 描述状态对象，例如“启用注册”，不随开关改成相反动作名称。父层控制乐观更新及失败回滚。

### 响应式与组合

标签左开关右或开关左标签右，一组统一。长描述占下一行，不挤压轨道。触屏无需滑动手势。

### 示例

```vue
<PSwitch :model-value="enabled" label="启用注册" :loading="saving" @update:model-value="saveEnabled" />
```

### 兼容

预览已导出。原 Toggle 的提交时机不能改变，组件不直接写设置接口。

### 验收

1. loading 时点击不重复保存，失败回滚到父层真实值。
2. 名称在开关前后保持一致，读屏报告开/关。
3. 减少动态时滑块直接到最终位置，布局不移动。

<a id="pslider"></a>
## PSlider

有明确范围的近似连续数值调节。需要精确输入时并列数值控件。

### 接口

```ts
type Props = Field & {
  modelValue: number; min: number; max: number; step?: number // 1
  valueText?: string; orientation?: 'horizontal' | 'vertical' // horizontal
}
type Events = { 'update:modelValue': [value: number]; change: [value: number] }
type Slots = Record<string, never>
type Methods = FocusMethods
```

min/max 必填且 max>min，step>0，非法配置开发环境报错而非无限范围回退。

### 视觉与状态

轨道 4，拇指 16，命中区 44，min/max 与当前值可读。活动轨道 brand，其余 borderControl。

| 状态 | 规则 |
| --- | --- |
| default | 明确范围、标签和当前值。 |
| hover | 拇指轻微颜色反馈，无尺寸变化。 |
| focus-visible | 拇指外环。 |
| pressed | 拖动状态，无弹跳。 |
| selected | 不适用，已走轨道为数值表达。 |
| disabled | 不可键盘或拖动修改。 |
| readonly | 静态数值展示，不创建伪 slider。 |
| loading | 不适用。 |
| invalid | 父层传入超范围时显示错误，不自动回写业务值。 |

### 交互与可访问性

role=slider，aria-valuemin/max/now，valueText 有单位时提供 aria-valuetext。方向键一个 step，Home/End 边界，PageUp/Down 十个 step。RTL 水平按视觉方向处理。拖动发 update，结束发一次 change，pointercancel 结束拖动态且不锁页面。

### 响应式与组合

轨道宽度可伸缩，精确输入在手机下一行。只在轨道命中开始后处理拖动，不拦截页面纵向滚动。

### 示例

```vue
<PSlider v-model="opacity" label="背景透明度" :min="0" :max="100" :step="1" :value-text="`${opacity}%`" />
```

### 兼容

规划组件。不要给原本无限制的上下文长度添加 slider 固定上限，业务未定义范围时使用输入框。

### 验收

1. 方向键、Home/End、PageUp/Down 值与 step 一致且不越界。
2. 触摸拖动和纵向页面滚动可区分，pointercancel 后仍能正常滚动。
3. 当前数值、单位和边界可被读屏获知，精确输入能达到同一值。

<a id="pformfield"></a>
## PFormField

统一字段标签、帮助、必填和错误关联，不持有业务值或执行验证器。

### 接口

```ts
type Props = {
  label: string; id?: string; help?: string; error?: string
  required?: boolean; invalid?: boolean; hideLabel?: boolean
}
type Events = Record<string, never>
type Slots = {
  default: Slot<{ controlId: string; describedBy: string | undefined; invalid: boolean }>
  help: Slot; error: Slot
}
type Methods = Record<string, never>
```

所有布尔值默认 false，非空 error 隐含 invalid。显式 invalid=false 不能掩盖非空错误。

### 视觉与状态

标签 13/20、字重 500，标签到控件 6，控件到提示 6。字段总间距 16。错误优先占提示位，若帮助含必要操作信息可与错误并存且分别关联。

| 状态 | 规则 |
| --- | --- |
| default | label 与 controlId 唯一关联。 |
| hover | 不适用。 |
| focus-visible | 不适用，由真实控件显示。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用，不通过 fieldset 隐式禁用无关后缀动作。 |
| readonly | 不适用，由控件语义表达。 |
| loading | 不适用。 |
| invalid | 错误 danger 文字与稳定 ID，插槽 invalid=true。 |

### 交互与可访问性

点击 label 聚焦控件。多实例、SSR 和 Teleport 的 ID 稳定且唯一。error ID 仅在对应内容存在时进入 describedBy。错误不默认 role=alert，提交摘要负责一次播报，避免每键重复朗读。

### 响应式与组合

标签默认在上，辅助内容换行不截断。Checkbox/radio 自有 label 时字段层使用 legend 或组标签适配，不产生嵌套重复 label。

### 示例

```vue
<PFormField v-slot="field" label="名称" :error="errors.name" required>
  <PInput :id="field.controlId" v-model="name" :aria-describedby="field.describedBy" :aria-invalid="field.invalid" required />
</PFormField>
```

### 兼容

预览已导出，help/error 插槽及 hideLabel 需实现核对。保留已有表单库错误生命周期，组件不新增全局校验。

### 验收

1. 同屏十个字段加嵌套弹窗没有重复 ID，标签均聚焦对应控件。
2. 错误出现和消失时 describedBy 不引用不存在节点。
3. 长错误完整换行，屏幕阅读器不重复朗读标签或每次输入的错误。
