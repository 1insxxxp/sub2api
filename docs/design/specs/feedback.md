# 反馈与加载详细规范

反馈遵守 [公共契约](../interaction.md) 的状态、文案与播报规则。重要业务结果须能在原页面或既有记录查询。

<a id="pinlinealert"></a>
## PInlineAlert

任务附近的持续说明、警告或错误，避免用户错过下一步。

### 接口

```ts
type Props = { tone?: Tone; title?: string; dismissible?: boolean; dismissLabel?: string; urgent?: boolean } // info,false,false
type Events = { dismiss: [] }
type Slots = { default: Slot; actions: Slot }
type Methods = Record<string, never>
```

dismissible=true 必须有 dismissLabel，组件不自行删除状态，父层响应 dismiss。

### 视觉与状态

内边距 12，图文间距 8，圆角 6，语义 Soft 底色和对应文字，图标 18。整块无常驻阴影，说明自然换行。

| 状态 | 规则 |
| --- | --- |
| default | title 可选，正文与动作靠近。 |
| hover | 不适用，内部动作遵守按钮规则。 |
| focus-visible | 容器不进 Tab，内部操作独立聚焦。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用，不弱化关键错误。 |
| readonly | 不适用。 |
| loading | 不适用，过程信息使用明确文字。 |
| invalid | tone=danger 表达业务错误，仍保留完整说明。 |

### 交互与可访问性

普通动态通知 role=status，urgent=true 才用 alert。首屏静态帮助不强制播报。关闭后将焦点放到原任务合理位置，不删除仍必要的恢复入口。

### 响应式与组合

手机动作可换到下一行，正文占满剩余宽度。字段错误不只放此处，页面摘要可链接对应错误字段。

### 示例

```vue
<PInlineAlert tone="warning" title="微信支付提示无可用账户">
  请联系站长，或改用支付宝支付。
</PInlineAlert>
```

### 兼容

预览已导出，关闭由父层处理。既有支付提示和错误脱敏继续生效，不在 Alert 中再次清洗或改写金额。

### 验收

1. 正常状态只礼貌播报，urgent 错误只播报一次。
2. 长错误及两个动作在 320px 完整显示，颜色之外有文字。
3. dismiss 不改变业务状态，不隐藏仅有的恢复操作。

<a id="ptoast"></a>
## PToast

短暂的辅助结果提示，配套共享队列。字段错误和到账凭据不能仅依赖 Toast。

### 接口

```ts
type Props = {
  id: string; tone?: Tone; title?: string; message: string
  duration?: number // 中性/成功4000，带操作8000，danger默认0
  action?: { label: string }; dismissLabel: string
  urgent?: boolean // false，仅真实紧急安全错误可开启
}
type Events = { dismiss: [id: string]; action: [id: string] }
type Slots = Record<string, never>
type Methods = Record<string, never>
type ToastQueue = {
  visible: { readonly value: readonly Props[] }
  add: (notification: Props) => void
  update: (id: string, patch: Partial<Omit<Props, 'id'>>) => void
  dismiss: (id: string) => void
}
```

duration 单位 ms，0 表示持续。`useToastQueue()` 每次创建独立队列，同一宿主使用一个实例。add 按稳定 id 替换，update 合并字段，visible 按入队顺序给出前三条。宿主用 id 作 key，仅挂载 visible，监听 dismiss(id) 移除消息。每条 PToast 自挂载开始计时，卸载时释放计时器。

### 视觉与状态

中性 raised 表面、细边框、圆角 8、内边距和内容间距 12。语义色只用于状态图标，不叠加光晕、侧边色条、渐变或进度线。可选标题只显示一次，正文保留换行，长串折行，过长消息仅正文滚动，关闭按钮始终可见。

桌面最大宽 384，右下距边 16；小于 640px 时左右留 12，工作区在 52px 导航下留 8，其他页面距顶 12，兼容安全区域。最多同时三条，间距 8，其余排队。透明间隙不拦截页面操作。

| 状态 | 规则 |
| --- | --- |
| default | message、可选动作和关闭入口。 |
| hover | 暂停计时，移开恢复剩余时长。 |
| focus-visible | 内部动作有环，焦点在内时暂停计时。 |
| pressed | 仅动作按钮有反馈。 |
| selected | 不适用。 |
| disabled | 不适用。 |
| readonly | 不适用。 |
| loading | 不用 Toast 持有唯一任务进度。 |
| invalid | 错误默认持久并带恢复路径，仍受脱敏规则。 |

### 交互与可访问性

不抢焦点，队列默认 polite live region，urgent=true 的真实紧急安全错误才 alert，不能仅因tone=danger就打断。文档隐藏时暂停倒计时，恢复不一并闪退。关闭/卸载释放计时，Esc 归当前交互浮层处理，不能全局 Esc 清空通知。

### 响应式与组合

手机不覆盖支付、确认和底部批量操作。复杂内容进入原页面的 PInlineAlert，模态内结果优先在模态附近表达。

### 示例

```vue
<PToast id="saved-settings" tone="success" message="设置已保存" dismiss-label="关闭通知" @dismiss="dismissToast" />
```

### 兼容

应用全局宿主 `components/common/Toast.vue` 复用 `PToast`，保留原 store 调用和消息内容：成功、普通 3 秒，警告 4 秒，错误 5 秒，不传时长的 `showToast` 常驻。计时只由挂载的 `PToast` 管理，排队不消耗时长。组件库独立场景可使用 `useToastQueue`；不要为同一消息再启动一套定时器。

### 验收

1. 连续十条最多显示三条，同 id 更新不重建重复项。
2. hover、键盘焦点和后台标签暂停后保留剩余时间。
3. 关闭当前通知后焦点有合理去处，关键错误无倒计时丢失。

<a id="pprogress"></a>
## PProgress

表达真实任务进展，允许不可测进度。

### 接口

```ts
type Props = { value?: number | null; max?: number; label: string; valueText?: string; tone?: Tone } // max=100,tone=brand
type Events = Record<string, never>
type Slots = Record<string, never>
type Methods = Record<string, never>
```

value 未传代表不可测，0 为真实零进度。max 必须大于 0。

### 视觉与状态

轨道高 4、圆角 4，说明与数值放轨道上方，同一任务布局固定。动画不可用时文字继续表达运行中。

| 状态 | 规则 |
| --- | --- |
| default | 明确值显示真实比例，无值显示运行中。 |
| hover | 不适用。 |
| focus-visible | 不适用，不进入 Tab。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用，取消属于业务状态。 |
| readonly | 静态读数本身只读。 |
| loading | 不可测进度不设 aria-valuenow，不编造百分比。 |
| invalid | 非法值开发告警，显示未知进度，不向父层回写钳制结果。 |

### 交互与可访问性

role=progressbar，有 label、min=0、max 与合法 now。高频更新不逐次 live 播报，里程碑由父层节流描述。完成与失败由业务明确状态，100% 不自动代表账务成功。

### 响应式与组合

日志上方可显示完成样本/总样本，手机保持同一行，长标签换行。暂停与取消按钮独立。

### 示例

```vue
<PProgress :value="completed" :max="total" label="验收进度" :value-text="`${completed}/${total}`" />
```

### 兼容

预览已导出。保留后端进度口径，调度中、请求在途和已完成不能混为一个估算值。

### 验收

1. value=0 有零进度，undefined 没有假 now。
2. 完成、失败、取消显示各自任务文字，不自动改写成成功。
3. 频繁更新和减少动态下不刷屏播报，不挤动按钮。

<a id="pspinner"></a>
## PSpinner

局部无法量化的加载辅助图形。

### 接口

```ts
type Props = { size?: 16 | 18 | 20 | 24; label: string; announce?: boolean } // 18,false
type Events = Record<string, never>
type Slots = Record<string, never>
type Methods = Record<string, never>
```

### 视觉与状态

固定方形，继承 currentColor，旋转周期 800ms linear；不以旋转改变整体按钮占位。

| 状态 | 规则 |
| --- | --- |
| default | 仅任务确实在途时挂载。 |
| hover | 不适用。 |
| focus-visible | 不适用。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用。 |
| readonly | 不适用。 |
| loading | 旋转或减少动态下静态图形加文字。 |
| invalid | 不适用。 |

### 交互与可访问性

默认 aria-hidden，由父区域 aria-busy 和状态文字表达。announce=true 才提供 status，嵌入 loading button 时禁用重复播报。任务失败必须移除 spinner 并显示错误。

### 响应式与组合

不在每个单元格挂载重复动画，表格统一区域加载。页面隐藏或卸载停止动画。

### 示例

```vue
<PSpinner label="正在刷新" :size="18" />
```

### 兼容

预览已独立导出，按钮内作为装饰，加载说明由按钮提供。迁移 LoadingSpinner 保留 loading 文案。

### 验收

1. 减少动态时无旋转，仍能理解正在加载。
2. 按钮内不重复朗读，独立 announce 场景只播报一次。
3. 卸载与页面隐藏不保留活跃动画任务。

<a id="pskeleton"></a>
## PSkeleton

首次加载时保留目标内容的几何与密度。

### 接口

```ts
type Props = { width?: string; height?: string; shape?: 'line' | 'rect' | 'circle'; lines?: number; animated?: boolean } // 100%,16px,line,1,false
type Events = Record<string, never>
type Slots = Record<string, never>
type Methods = Record<string, never>
```

### 视觉与状态

surfaceMuted 实色，无渐变扫光。line/rect 圆角 4，circle 完整圆形，行间距 8。animated 显式开启仅 1200ms 透明度轻变，减少动态取消。

| 状态 | 规则 |
| --- | --- |
| default | 匹配真实内容宽高，不随机每帧变化。 |
| hover | 不适用。 |
| focus-visible | 不适用。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用。 |
| readonly | 不适用。 |
| loading | 随区域 loading 显示，数据就绪整体替换。 |
| invalid | 不适用。 |

### 交互与可访问性

aria-hidden，不生成可聚焦假控件。父区域一次 aria-busy 和加载说明。刷新已有内容时保留数据，不把整页替换回 skeleton。

### 响应式与组合

表格/卡片使用各自布局的骨架，文本与图形尺寸稳定，首屏只渲染合理占位数量，不模拟业务记录总数。

### 示例

```vue
<PSkeleton width="12rem" height="1.5rem" shape="rect" />
```

### 兼容

预览已导出。旧 Skeleton 变体通过映射保留，不能以固定高度裁掉真实多行错误。

### 验收

1. 加载替换后表头、按钮与主体不出现无关布局位移。
2. 骨架不进入 Tab 或读屏列表，父加载说明只有一次。
3. animated 默认关闭，减少动态时任何可选动画都停用。

<a id="pemptystate"></a>
## PEmptyState

真实无数据或筛选无结果的可恢复状态，不能用于接口错误。

### 接口

```ts
type Props = { title: string; description?: string; icon?: IconName; compact?: boolean; illustration?: 'empty' | 'search' } // compact=false
type Events = Record<string, never>
type Slots = { action: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

无外层卡片，默认垂直内边距 32，compact 16，图标 24，标题 14/22 字重 600。默认无插画，显式传入 illustration 时优先于图标。compact 跳过插画，保留指定的图标和操作。工作区的大型记录区域可由页面提供中性 surface、细边框和不超过 8px 的圆角，内部空状态仍保持简洁线性图标、正文色标题和次级说明色，不加品牌色插画或高饱和装饰。

手机浅色工作区的 compact 图标采用 32px 细线框、8px 圆角，内部线性图标 16px。使用记录空结果区高度至少 144px，图标和次级说明相距 8px，说明 14px/20px，允许换行。

| 状态 | 规则 |
| --- | --- |
| default | 说明无数据原因并提供可用动作。 |
| hover | 不适用，内部操作继承按钮。 |
| focus-visible | 容器不进 Tab。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用。 |
| readonly | 不适用。 |
| loading | 不显示，加载结束确认空后才出现。 |
| invalid | 不显示，使用 PErrorState。 |

### 交互与可访问性

筛选空保留条件与“清空筛选”，首次空给创建/配置入口。无权限使用权限说明，不能提示创建无权限资源。结果为空可由父区域礼貌播报，不抢焦点。

### 响应式与组合

位于表格/列表原结果区域，保留标题和工具栏。手机宽度内完整换行。

### 示例

```vue
<PEmptyState title="没有匹配账号" description="调整关键词或筛选条件后重试。">
  <template #action><PButton @click="resetFilters">清空筛选</PButton></template>
</PEmptyState>
```

### 兼容

预览已导出。保留旧 empty 与 filtered-empty 的区别，不用宽松判断把 undefined 当成空数组。

### 验收

1. 网络错误不会显示“暂无数据”，首次加载没有短暂空态闪现。
2. 清空筛选恢复原查询并保持焦点合理。
3. 无权限不出现创建入口，长文案在 320px 可读。

<a id="perrorstate"></a>
## PErrorState

区域级请求或资源失败，提供安全的恢复路径。

### 接口

```ts
type Props = {
  title: string; message: string; retryable?: boolean; retryLabel?: string; retrying?: boolean
  requestId?: string; illustration?: 'offline' | 'missing' | 'locked'
} // retryable=false, retrying=false
type Events = { retry: [] }
type Slots = { actions: Slot }
type Methods = Record<string, never>
```

retryable=true 必须有 retryLabel。requestId 为允许展示的安全追踪标识。

### 视觉与状态

与空状态同布局，danger 图标与标题，正文正常对比，保留原区域尺寸。错误不以巨型红色背景覆盖全页。

| 状态 | 规则 |
| --- | --- |
| default | 原因、影响范围与下一步可读。 |
| hover | 仅重试按钮反馈。 |
| focus-visible | 操作可聚焦，容器不自动抢焦点。 |
| pressed | 一次触发重试。 |
| selected | 不适用。 |
| disabled | 不适用，不能禁用整个错误区域。 |
| readonly | 不适用。 |
| loading | retrying 保留错误和输入，防重复重试。 |
| invalid | message 继承服务端脱敏，不显示堆栈或原始密钥。 |

### 交互与可访问性

重试发意图，父层决定幂等性与请求。支付等可能重复扣款流程不能直接重发创建动作，应查询状态。首次错误由父层控制一次播报，刷新失败优先就近 InlineAlert 保留旧数据。

### 响应式与组合

手机动作可换行，长 Request ID 局部断行或复制，不撑宽。全页错误仍保留返回和导航。

### 示例

```vue
<PErrorState title="账号列表加载失败" :message="safeMessage" retryable retry-label="重试" :retrying="loading" @retry="reload" />
```

### 兼容

预览已导出。插画仅替换错误图标，保留标题、说明和操作。不能通过客户端错误分支更改服务端状态码、余额或调度规则。

### 验收

1. 重试失败保留原输入与错误，成功恢复结果，不重复派发。
2. 不可重试场景无误导按钮，已付款任务不会重复创建订单。
3. 敏感响应测试只显示既有脱敏结果，读屏与键盘可执行恢复。

<a id="pillustration"></a>
## PIllustration

为单个结果区提供主题化状态插画，为工作区欢迎内容提供品牌插画。选图与颜色见[图像和动效](../assets-motion.md)。

### 接口

```ts
type Props = {
  scene: IllustrationScene; size?: 'small' | 'default' | 'large'; label?: string; animated?: boolean
} // size=default, animated=true
type Events = Record<string, never>
type Slots = Record<string, never>
type Methods = Record<string, never>
```

### 视觉与状态

状态图视图坐标 180 × 128，宽度 90、144、180，对应小、默认、大。品牌图 workspace 视图坐标 480 × 320，宽度 90、288、420。高度按比例确定，描边随图形缩放。

| 状态 | 规则 |
| --- | --- |
| default | scene 必传，按当前主题显示，正常尺寸首次进入播放一次。 |
| hover | 保持静止，不接管指针。 |
| focus-visible | 图本身跳过 Tab，选择按钮单独显示焦点。 |
| pressed | 不适用，操作由外部控件处理。 |
| selected | 不适用，选择状态由外层按钮 aria-pressed 表达。 |
| disabled | 不适用，关键结果保持可读。 |
| readonly | 图形仅展示，不修改数据。 |
| loading | 内联资源无需等待下载，请求未完成时用加载组件。 |
| invalid | 只接收场景枚举，调用方遇到未知状态时保留文字说明并省略插画。 |

### 交互与可访问性

默认装饰图 aria-hidden，已有标题时省略 label。独立传达信息时传入本地化 label，输出 role=img。缩略图、animated=false 和减少动态设置均静止。切主题和悬停不重播。重播由预览工具显式更换 key 实现。

### 响应式与组合

最大宽度为父容器的 100%，避免裁切。普通空结果用 PEmptyState，网络、权限和路径错误用 PErrorState。触屏操作在外层完成。列表多行不重复播放。

### 示例

```vue
<PIllustration scene="complete" size="large" label="导出已完成" />
```

### 兼容

预览已导出。六幅状态图和一幅品牌图均由本地矢量图形构成，保留应用原有图标、头像、品牌角色和媒体附件。

### 验收

1. 六个场景同屏无重复 id，浅深主题下轮廓、主体及识别标记可辨。
2. 默认图从辅助技术树隐藏，传 label 后有可访问名称，无额外焦点。
3. 小图与减少动态模式无动画，大图重播不改变布局，320px 下正文与按钮不重叠。
4. 离线切换所有场景不发出 HTTP 请求，关闭动画仍有完整的完成勾及断线标记。
5. workspace 按 3:2 等比缩放，两段信号依次播放。静态模式下线缆、端点和网关完整可辨。
