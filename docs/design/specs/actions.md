# 动作与图标详细规范

所有简称、事件顺序与默认值见 [公共契约](../interaction.md)。以下接口为规范目标，预览差异以 [实现手册](../library.md) 为准。

<a id="pbutton"></a>
## PButton

用于提交、创建、确认等用户命令。导航采用 PLink，同一操作区只设一个 primary。

### 接口

```ts
type Props = Control & {
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger' // secondary
  type?: 'button' | 'submit' | 'reset' // button
  pressed?: boolean
  expanded?: boolean
  controls?: string
}
type Events = { click: [event: MouseEvent] }
type Slots = { default: Slot; leading: Slot; trailing: Slot }
type Methods = FocusMethods
```

原生 form、name、value、autofocus 和 aria 属性传给 button，autofocus 默认不开。loading 默认 false。

### 视觉与状态

高度 32/36/40，水平内边距 12/12/16，图文间距 6，圆角 6。触控目标至少 44，文字换行时自然增高。图标 16/18/20，loading 替代图标或叠于固定区域，保留文字宽度。

小于 768px 的浅深主题共用紧凑比例。默认图标 16px，按钮文字 13px，默认水平内边距 8px，图文间距 4px。按钮保留至少 44×44px 的布局占位，紧凑、默认、舒适三档的绘制区各向内收 6、4、2px；图标按钮横向也内收。选择器、日期和单行输入框沿用默认绘制高度，原生输入文字 16px。状态色用 `background-color`，避免 `background` 简写重置裁切。焦点、悬停和按下均不得重复绘制边框，禁止用缩放整页或缩小触控区实现。

| 状态 | 规则 |
| --- | --- |
| default | variant 对应当前色盘的实心主操作、边框、透明或独立危险实心。 |
| hover | 主按钮 primaryHover/onPrimary，中性按钮 hover/text，危险按钮保持 danger/onDanger。 |
| focus-visible | 键盘使用中性提示，鼠标点击不保留轮廓，不改变宽度。 |
| pressed | 次按钮使用 buttonBorder 与 active/text，主按钮 primaryHover/onPrimary，危险按钮保持 danger/onDanger。无内侧描边，不缩放或移动。 |
| selected | 仅 pressed 属性为真时 aria-pressed=true，不能与展开混淆。 |
| disabled | 原生禁用，不发 click，说明保留在旁。浅色主按钮（含兼容的 `.btn-primary`）保持 primary 黑底，不降低按钮整体透明度。前景色按 onPrimary 65% 与 primary 35% 混合，保留禁用光标。深色及其他变体沿用原有状态。 |
| readonly | 不适用。 |
| loading | 保持名称和宽度，aria-busy=true，禁止重复动作。 |
| invalid | 不适用，提交错误显示在字段或提示区。 |

### 交互与可访问性

原生 Enter/Space 激活，Tab 聚焦。loading 开始时若已聚焦保持视觉焦点位置，不把焦点移到 spinner。不得在 button 内再放链接或按钮。外部事件不绕过 disabled/loading。

### 响应式与组合

窄屏按钮可换行，单一确认可全宽，工具栏按钮不全部强制等宽。表单提交显式 type=submit，旁边取消 type=button。危险确认采用 PConfirmDialog。

### 示例

```vue
<PButton type="submit" variant="primary" :loading="saving">保存</PButton>
```

### 兼容

已有预览导出。pressed、expanded、controls 需要核对实际透传，新增显式属性不得吞掉旧 aria 属性。保留父层 submit 时机，按钮内部不保存。

`ghost` 用作展开工具时，`aria-expanded=true` 保持正文色和透明边框，使用中性 hover 表面表示打开状态。展开语义由箭头、文案和关联属性共同表达，不沿用彩色选中描边。其他按钮变体保持已有规则。

### 验收

1. 连按 Enter 或连续点击加载中的保存，仅收到一次业务动作。
2. 中文 16 字和英文 32 字文案在 320px 可完整阅读，loading 前后相邻按钮不移动。
3. 浅深色、键盘焦点、触控和禁用均符合表中状态，type 默认不会提交表单。

<a id="piconbutton"></a>
## PIconButton

刷新、复制、删除、展开等熟悉的单步工具动作，必有名称。

### 接口

```ts
type Props = Control & {
  icon: IconName; label: string
  variant?: 'primary' | 'secondary' | 'ghost' | 'danger' // ghost
  pressed?: boolean; expanded?: boolean; controls?: string
  tooltip?: boolean // true
}
type Events = { click: [event: MouseEvent] }
type Slots = Record<string, never>
type Methods = FocusMethods
```

### 视觉与状态

方形视觉 32/36/40，图标 16/18/20，圆角 6，触控占位最小 44×44，无重叠透明命中区。名称不作为按钮内可见文本。

| 状态 | 规则 |
| --- | --- |
| default | ghost 为透明，图标 textSecondary，其他 variant 遵循 PButton。 |
| hover | ghost/secondary 使用 hover 底色和 text 图标，primary/danger 保持 PButton 对应色对。 |
| focus-visible | 中性焦点与相同说明提示。行内明细图标以底色和图标深浅反馈，不绘制方框。 |
| pressed | 中性使用 active/text，primary/danger 遵循 PButton，不旋转或位移按钮。 |
| selected | pressed 或 expanded 分别提供正确语义与 brandSoft 标记。 |
| disabled | 原生禁用，原因由旁边说明入口提供。 |
| readonly | 不适用。 |
| loading | 固定大小 spinner，名称保留，阻止 click。 |
| invalid | 不适用。 |

### 交互与可访问性

label 生成 aria-label，规范目标使用 PTooltip 解释，不依赖 title。键盘与 PButton 相同，展开按钮绑定 aria-controls。tooltip 不拦截点击，不在触屏要求长按才能理解动作。

### 响应式与组合

多个图标排列间距至少 4，实际命中区不相交。手机危险动作可进入更多菜单。刷新位于工具栏右侧，菜单触发器状态由 open 决定。

### 示例

```vue
<PIconButton icon="refresh" label="刷新列表" :loading="refreshing" @click="refresh" />
```

### 兼容

预览已导出，独立使用时默认保留原生 title。需要统一提示外观时，由 PTooltip 的 trigger 插槽包裹并传 tooltip=false，保持按钮单根结构、原有 ref 与事件。显式切换属性与公开 focus 方法仍待补齐，图标名称以既有 IconName 为准。

### 验收

1. 读屏可识别“刷新列表”，无单独重复图标名称。
2. 聚焦后可访问提示，Esc 可关闭，提示不覆盖当前操作。
3. 触屏相邻三个按钮各自拥有 44px 命中区，点击不串行触发。

<a id="plink"></a>
## PLink

页内、站内或外部导航，保留浏览器原生链接操作。

### 接口

```ts
type Props = {
  href?: string; to?: string | { name: string; params?: Record<string, string> }
  external?: boolean // false
  newTab?: boolean // false
  current?: 'page' | 'step'
  underline?: 'hover' | 'always' // hover
}
type Events = { click: [event: MouseEvent] }
type Slots = { default: Slot; leading: Slot; trailing: Slot }
type Methods = FocusMethods
```

href 与 to 恰好一个。target/rel 等安全属性透传至 a，禁止不安全协议，复用原路由和 URL 校验。

### 视觉与状态

继承正文大小，brand 文字，独立行链接触控目标 44。段落内链接保留自然行高并以文字和下划线区分。

| 状态 | 规则 |
| --- | --- |
| default | 可辨识链接，长地址可断行。 |
| hover | 下划线和 brandHover，无跳动。 |
| focus-visible | 可见环，行内多行轮廓不裁切。 |
| pressed | 保留原生激活反馈。 |
| selected | current 设置 aria-current，导航额外标记位置。 |
| disabled | 不支持 disabled 链接，未开放目的地用普通文本与原因。 |
| readonly | 不适用。 |
| loading | 路由加载由页面负责，链接不阻断浏览器操作。 |
| invalid | 不适用，非法目的地不得生成可点击链接。 |

### 交互与可访问性

Enter 导航，Space 保留滚动。中键、修饰键和右键打开新页有效。newTab 显式开启且名称说明新窗口，设置安全 rel。不用 href="#" 模拟命令。

### 响应式与组合

工具栏链接与按钮基线对齐，正文链接随文字换行。当前路由由 Router 提供，不从 URL 子串猜测。

### 示例

```vue
<PLink to="/keys">管理 API 密钥</PLink>
```

### 兼容

规划组件。迁移保留原 target、query、hash 和返回行为，不把原外链改为客户端点击模拟。

### 验收

1. Ctrl/Cmd 点击和中键可打开新标签，普通 Enter 正常导航。
2. 无目的地或危险协议不生成链接，合法 query/hash 保留。
3. 320px 长中文与 URL 不扩大页面宽度，焦点标识清楚。

<a id="pcopybutton"></a>
## PCopyButton

用户主动复制已授权内容，不隐式揭示密钥。

### 接口

```ts
type Props = { text: string; label: string; disabled?: boolean; successLabel: string; errorLabel: string; size?: Size }
type Events = { copied: []; error: [error: Error] }
type Slots = Record<string, never>
type Methods = FocusMethods
```

### 视觉与状态

复用 PIconButton ghost，成功勾选保持 1600ms 后复原，宽高固定。失败文字在附近可见，不把 text 填入 title。

| 状态 | 规则 |
| --- | --- |
| default | 复制图标与明确 label。 |
| hover | 同图标按钮。 |
| focus-visible | 外环与复制说明。 |
| pressed | 仅激活一次剪贴板写入。 |
| selected | 不适用，成功勾选是结果反馈。 |
| disabled | 禁止写入，保留说明。 |
| readonly | 不适用，目标内容可为只读。 |
| loading | 剪贴板 Promise 在途时防重复，不隐藏原文。 |
| invalid | 不适用，复制错误就近展示。 |

### 交互与可访问性

只在用户点击或键盘激活后调用 Clipboard API。拒绝或非安全上下文时提供选择原文的入口，不静默声称成功。status 礼貌播报一次成功，错误事件不包含被复制内容。

### 响应式与组合

手机与长标识分开占位，复制按钮不挤压数据至不可读。与 PSecretText 组合须先由业务决定是否允许复制原值。

### 示例

```vue
<PCopyButton :text="requestId" label="复制请求 ID" success-label="已复制" error-label="复制失败，请选择文本复制" />
```

### 兼容

规划组件。保留旧复制入口权限与现有兼容回退，不记录复制的秘密。定时器在卸载时清理。

### 验收

1. 剪贴板授权成功只 emit copied 一次，1600ms 图标恢复。
2. 拒绝剪贴板时显示手动选择入口，不 emit copied。
3. 内容更新后复制最新值，卸载无延迟状态写入或敏感日志。

<a id="picon"></a>
## PIcon

对既有图标资源的语义适配，保持线宽与尺寸一致。

### 接口

```ts
type Props = { name: IconName; size?: 16 | 18 | 20 | 24; decorative?: boolean; label?: string }
type Events = Record<string, never>
type Slots = Record<string, never>
type Methods = Record<string, never>
```

size 默认 18，decorative 默认 true。有 label 时提供信息图形语义，decorative=false 必须有 label。

### 视觉与状态

固定方形 viewBox，flex-shrink=0，currentColor，线宽 1.5。同一工具组使用同尺寸，品牌图标使用已有授权入口。

| 状态 | 规则 |
| --- | --- |
| default | 继承语义颜色，不独立决定业务结果。 |
| hover | 不适用，继承父控件。 |
| focus-visible | 不适用，不进入 Tab。 |
| pressed | 不适用。 |
| selected | 不适用，父层提供颜色。 |
| disabled | 不适用，父层提供禁用语义。 |
| readonly | 不适用。 |
| loading | 不适用，使用 PSpinner。 |
| invalid | 不适用，未知 name 在开发环境告警并使用中性占位。 |

### 交互与可访问性

装饰图标 aria-hidden=true、focusable=false。信息图标 role=img 且有 label。不可在图标上直接绑定 click 代替按钮。

### 响应式与组合

随父容器保持固定图形尺寸，文字放大时不遮挡文字。独立图标不扩展命中区，操作由按钮负责。

### 示例

```vue
<PIcon name="check" :size="18" :decorative="false" label="已完成" />
```

### 兼容

已导出预览。沿用本仓库 IconName，不引入新图标库或手绘近似品牌标志。

### 验收

1. 装饰图标不重复朗读，信息图标可读 label。
2. 多个图标实例无重复 ID，不进入键盘焦点顺序。
3. 浅深色 currentColor 正确，无未知外部资源加载。
