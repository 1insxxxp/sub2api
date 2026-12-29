# 浮层详细规范

定位、层级、主题、关闭原因与焦点共同遵守 [公共交互](../interaction.md)，尺寸见 [布局](../layouts.md)。所有组件保留逻辑父层所有权，不以更大的 z-index 解决跨模态问题。

<a id="ptooltip"></a>
## PTooltip

纯文字辅助解释，不容纳按钮、链接或唯一的重要业务信息。

### 接口

```ts
type Props = { content: string; placement?: Placement; disabled?: boolean; openDelay?: number; closeDelay?: number } // top,false,300,80
type Events = { 'update:open': [open: boolean] }
type Slots = { trigger: Slot<{ describedBy: string | undefined }> }
type Methods = { dismiss: () => void }
```

### 视觉与状态

最大宽 280、内边距 6×8、圆角 6，surfaceRaised/text 与 popover 阴影，字号 12/18。锚距 6、视口边距 8。深浅主题均不使用大黑框。

| 状态 | 规则 |
| --- | --- |
| default | 默认不显示。 |
| hover | 首次 300ms，同组连续移动立即切换，指针能进入内容。 |
| focus-visible | 聚焦立即显示，焦点离开且没有悬停时立即关闭，避免拦截下一个控件的 Esc。指针移入提示的宽限时间仅用于悬停。 |
| pressed | 不适用，不拦截触发器点击。 |
| selected | 不适用。 |
| disabled | 不挂关联说明，不监听显示。 |
| readonly | 纯文字可读，无交互内容。 |
| loading | 不适用。 |
| invalid | 空内容不生成无名称气泡。 |

### 交互与可访问性

触发器 aria-describedby 关联 role=tooltip，不能用 Tooltip 内容替代图标按钮 aria-label。普通页面按 Esc 收起且焦点不动，直到指针离开/重新进入或焦点离开后重新激活，避免马上弹回。触发器位于 `dialog[open]` 内时，Tooltip 收起但不取消/截断 Esc，让原生 dialog 处理 cancel 并关闭最上层弹窗。内容 hover 可保持，既不自动超时消失，也不阻断原操作。

### 响应式与组合

触屏说明通过字段帮助或显式帮助 Popover，Tooltip 作为增强。滚动时关闭或实时重定位，不能追逐旧锚点。禁用按钮的解释由可聚焦帮助入口承担。

### 示例

```vue
<PTooltip content="刷新保留当前筛选条件">
  <template #trigger="tip"><PIconButton icon="refresh" label="刷新" :tooltip="false" :aria-describedby="tip.describedBy" /></template>
</PTooltip>
```

### 兼容

已提供预览实现。trigger 插槽必须只有一个元素或单根组件，原有 ref、事件、属性与按钮布局保留；多个根节点不会注入提示。PIconButton 的 tooltip=false 关闭原生 title，由 PTooltip 提供说明。原 HelpTooltip 含交互内容时归 PPopover，不能只替换外壳。

自定义提示使用原生 Popover API 进入顶层并继承当前主题。缺少该 API 的浏览器回退原生 title，不渲染可能被裁切的固定浮层。回退下的外观、延迟与键盘提示取决于浏览器，尚未承诺相同体验。重要信息始终保留在正文或显式帮助入口中。

### 验收

1. 指针从触发器移进提示不消失，Esc 关闭后不立即重开。
2. focus 可读说明且不抢焦点，触屏仍有重要信息的替代入口。
3. 四角锚点、滚动容器和模态内均不被裁切或落在遮罩后。

<a id="ppopover"></a>
## PPopover

小范围读数或交互内容，默认非模态。复杂流程使用 Dialog。

### 接口

```ts
type Props = Overlay & {
  triggerMode?: 'click' | 'hover-focus' | 'manual' // click
  interactive?: boolean // false
  label?: string; closeOnOutside?: boolean // true
  openDelay?: number; closeDelay?: number // 0,80
}
type Events = OverlayEvents
type Slots = { trigger: Slot<{ open: boolean; controls: string; toggle: () => void; triggerProps: Record<string, unknown> }>; default: Slot<{ close: () => void }> }
type Methods = { reposition: () => void }
```

interactive=true 必须提供 label，triggerMode 必须为 click 或 manual。

### 视觉与状态

最小宽按内容，最大宽 360、视口减 16，内边距 12，圆角 6。状态桶紧凑气泡可以 8px 内边距，surfaceRaised 与 popover 阴影，立即出现，不做跟随缓动。

| 状态 | 规则 |
| --- | --- |
| default | open=false 不显示，不占布局。 |
| hover | hover-focus 的读数在指针进入时显示，进入面板保留。 |
| focus-visible | 焦点触发同一读数，交互面板焦点进入首个合理控件。 |
| pressed | click 再点触发器请求关闭。 |
| selected | open 通过 aria-expanded，不使用 selected。 |
| disabled | 不支持整层禁用，由触发器禁用控制。 |
| readonly | interactive=false 的读数可选择文字。 |
| loading | 内容区域可 busy，面板尺寸保持。 |
| invalid | 安全错误与重试在内容中，不能被普通气泡截断。 |

### 交互与可访问性

非模态不锁背景。交互面板 role=dialog、label 明确，Tab 正常离开关闭，Esc 回触发器。只读状态气泡不偷焦点，支持 hover、focus、轻触，滚动/pointercancel/拖动即收起。不在触摸移动中打开。内容不能仅凭 pointer 坐标关联错误时间桶。

### 响应式与组合

手机靠近目标定位并受动态视口限制，内容过复杂改用明示 Dialog，不能自动弹全屏遮罩。模型状态只展示时间范围、状态和对应 30 分钟成功率。

### 示例

```vue
<PPopover v-model:open="readoutOpen" trigger-mode="hover-focus">
  <template #trigger="p"><button type="button" :aria-expanded="p.open" :aria-controls="p.controls" aria-label="查看该时段状态" @click="p.toggle">12:00</button></template>
  <template #default>{{ safeBucketReadout }}</template>
</PPopover>
```

### 兼容

规划组件。保留状态页 0ms 展示与滚动关闭规则，不恢复成功/失败数量和全部使用记录查询。

### 验收

1. 在气泡上移动不消失，Esc、外部点击和触发器再次点击按模式关闭。
2. 手机连续下滑不会激活气泡、锁滚动或导致窗口抖动。
3. 模态内交互面板可 Tab，主题继承，四角长读数无越界。

<a id="pmenu"></a>
## PMenu

账号行的领域适配及公共键盘辅助参见[账号快捷操作菜单](../account-action-menu.md)。

少量快捷命令，导航项保留链接语义，复杂表单放其他容器。

### 接口

```ts
type MenuItem = { key: Key; label: string; icon?: IconName; disabled?: boolean; tone?: 'neutral' | 'danger'; href?: string; separatorBefore?: boolean }
type Props = { open?: boolean; items: readonly MenuItem[]; label: string }
type Events = { 'update:open': [open: boolean]; select: [key: Key] }
type Slots = { trigger: Slot<{ open: boolean; controls: string; toggle: () => void }> }
type Methods = { focusFirst: () => void }
```

### 视觉与状态

宽按内容 160–280，视口不足缩至可用宽，内边距 4，项高桌面 32/触控 44，左右 8，图文间距 8。无大标题、独立关闭按钮或全屏遮罩。

| 状态 | 规则 |
| --- | --- |
| default | open 受控，动作文字明确。 |
| hover | hover 项，危险项 dangerSoft，不缩放。 |
| focus-visible | 当前 menuitem 焦点可见。 |
| pressed | 一次选择一个动作，随后请求关闭。 |
| selected | 不适用，勾选项另建明确菜单项类型后扩展。 |
| disabled | aria-disabled，不可选择，保留原因。 |
| readonly | 不适用。 |
| loading | 触发器可 busy，菜单内不持有整个业务任务。 |
| invalid | 无权限动作由父层移除，不猜测。 |

### 交互与可访问性

触发器 aria-haspopup=menu。Enter/Space/ArrowDown 打开首项，ArrowUp 打开末项。菜单 roving focus，方向键循环，Home/End，字符前缀查找，Esc 回触发器。Tab 关闭并继续到触发器之后，Shift+Tab 回之前。禁用项可通过箭头读到但无法激活，普通 Tab 不进入禁用动作。

### 响应式与组合

锚定触发器，空间不足翻转。滚动锚点消失即关闭。手机每项 44，危险命令如需确认由 PConfirmDialog 接续，保留原流程。

### 示例

```vue
<PMenu v-model:open="menuOpen" :items="accountActions" label="账号操作" @select="runAction">
  <template #trigger="menu"><PIconButton icon="more" label="更多操作" v-bind="menu.triggerProps" /></template>
</PMenu>
```

### 兼容

已在用户管理接入。将 triggerProps 完整绑定到单个按钮或 PIconButton，保留锚点、点击、方向键和 aria 属性。用户用触控或鼠标打开时隐藏焦点框，键盘操作采用中性焦点描边。菜单可在可用空间内滚动。原菜单中的表单、选择和多级内容不能机械塞入 menuitem，需逐项选择合适模式。图标名按真实 IconName 校验。

### 验收

1. 从触发器键盘打开、遍历、Tab/Shift+Tab/Esc 都有正确焦点去向。
2. disabled 危险项无法执行，合法动作只发一次 select。
3. 表格末行与手机右边缘菜单可用，无裁切与遮罩。

<a id="pdialog"></a>
## PDialog

阻断背景的完整表单或详情任务，优先使用原生模态基础。

### 接口

```ts
type Props = {
  open: boolean; title: string; closeLabel: string; description?: string
  width?: 'narrow' | 'normal' | 'wide' | 'extra-wide' | 'full' // normal
  dismissible?: boolean; closeOnBackdrop?: boolean // true,false
  initialFocus?: () => HTMLElement | null; returnFocus?: () => HTMLElement | null
}
type Events = OverlayEvents
type Slots = { default: Slot; footer: Slot }
type Methods = Record<string, never>
```

dismissible=false 仅用于确需短暂阻止关闭的流程，必须提供最终退出路径。不在组件内写死提交期间策略。

### 视觉与状态

`ResponsiveFormDialog`：PC 五档宽 448/540/896/1152/1280px，最多占可视宽减 32px。普通表单最大高 80dvh，宽表和分析任务保留额外高度。圆角 12px，标题 20/26、字重 600，正文 14/20，内容内边距 20px；操作栏内边距 12px，桌面按钮高 32px，两项操作取消在左、提交在右。正文字段间距 16px。浅色白底、深色黑底，操作栏与正文以细线区分，不叠加第二层阴影。确认框和侧向抽屉使用独立布局。

| 状态 | 规则 |
| --- | --- |
| default | open=false 不可见，打开只生成一个模态实例。 |
| hover | 容器不变色，关闭按钮正常反馈。 |
| focus-visible | 焦点进入并约束于当前模态及子浮层。 |
| pressed | 遮罩按下开始和抬起都在遮罩才算 outside。 |
| selected | 不适用。 |
| disabled | 不适用，背景 inert 不代表弹窗禁用。 |
| readonly | 详情仍可复制、滚动、关闭。 |
| loading | 内容 busy，不全量清空，关闭策略由业务决定。 |
| invalid | 字段错误保留，标题和底部操作仍可见。 |

### 交互与可访问性

role=dialog/原生 dialog，aria-modal=true，标题关联。description 存在时作为标题下可见说明，并由 aria-describedby 关联。长详情初始聚焦标题，短表单聚焦合理字段，危险确认聚焦取消。Tab 首尾循环，Esc 仅最上层，关闭回焦，背景实际 inert。外部按钮控制 open，程序关闭不重复发事件。嵌套模态滚动锁引用计数，子层关闭父层继续锁定。

### 响应式与组合

小于 640px 时全宽贴底，仅上方两角保留圆角。触屏操作至少 44px，页脚留安全区。首尾固定、正文独立滚动，极短屏允许整面板滚动防止遮挡。打开后改变尺寸不重建表单。旧 `BaseDialog` 保留可视视口、传送、层级与关闭契约，和 `PDialog` 共享样式和 Tab 循环。新增页面优先选择原生 `PDialog`。平台限额一类的矩阵在窄屏转成带字段名的逐项编辑，同一字段只挂载一次。

`MemberActionForm`：在 `.p-fields` 内，带尾部按钮的字段用 `.p-form-row`，首项可收缩，动作间距 8px；两个关联字段用 `.p-form-pair`，容器不足 320px 自动单列。独立权限分区用 `.p-form-divider`，不嵌套卡片。下拉选项最小高 36px，触屏 44px，长来源允许换行。金额按 `dl.p-amount-lines` 的 `dt/dd` 成对排列，使用等宽数字、右边对齐，保留业务精度。提交前的结果金额放在页脚按钮上方，不随正文滚走，极短屏按整窗滚动处理。选择来源不能隐式提交或自动选第一条。

`MemberRecordList` 在 `.p-record-list` 中按 `.p-record-row` 分隔，行高至少 40px，上下各 8px，正文 14/24，`.p-record-title` 为 14/20 中等字重，`.p-record-meta` 用次要文字色。流水金额右对齐并使用等宽数字，备注自然换行。含长分组选择的行加 `data-stack`，宽度不足 640px 时转为单列。用户切换后忽略过期响应。展示脱敏密钥，分组目录失败时仅保留只读信息与重试。清空已有倍率写入 null。

### 示例

```vue
<PDialog v-model:open="editing" title="编辑账号" close-label="关闭编辑">
  <AccountForm />
  <template #footer><PButton @click="editing = false">取消</PButton><PButton variant="primary" :loading="saving" @click="save">保存</PButton></template>
</PDialog>
```

### 兼容

预览已导出，部分尺寸及 returnFocus 需核对。预览 `side` 为早期侧栏能力，目标侧栏入口是 PDrawer，迁移保留兼容并登记，不立即删除旧属性。保留 BaseDialog 原关闭/提交语义。

### 验收

1. 首尾 Tab、Shift+Tab、Esc、遮罩拖动、关闭回焦均正确，背景不能操作。
2. 弹窗内 Select、日期和二级确认不被 inert 或遮罩挡住，关闭子层不解锁父层。
3. 320px、横屏、200% 字体及软键盘下可关闭/提交，内容不被固定栏遮挡。

<a id="pconfirmdialog"></a>
## PConfirmDialog

需要明确确认的对象操作，继承 PDialog。message 同时作为 PDialog 的可见 description 和 aria-describedby 目标，不在正文重复呈现。

### 接口

```ts
type Props = {
  open: boolean; title: string; message: string
  confirmLabel: string; cancelLabel: string; closeLabel: string
  tone?: 'neutral' | 'danger'; loading?: boolean // neutral,false
  dismissible?: boolean // true
  closeOnBackdrop?: boolean // false
}
type Events = OverlayEvents & { confirm: []; cancel: [] }
type Slots = { details: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

确认框专用宽度 480px，圆角 12px，不修改普通 narrow 对话框。内容边距 20px，标题 20/26、600，说明 14/20、400。底栏分隔线和中性背景，内边距 12px，左右分别放取消和具体动作，桌面按钮 32px，危险按钮 danger。长内容滚动，操作栏保持可见。

| 状态 | 规则 |
| --- | --- |
| default | 动词明确，如“删除账号”，不用模糊“确定”。 |
| hover | 按钮反馈，无整体动画。 |
| focus-visible | 危险确认初始焦点在取消。 |
| pressed | confirm 每次激活一次。 |
| selected | 不适用。 |
| disabled | 不适用，由 loading 防重复。 |
| readonly | 不适用。 |
| loading | 按钮固定尺寸，防重复，等待父层结果。 |
| invalid | 失败保留对象和消息，通过 details 或附近提示说明。 |

### 交互与可访问性

默认 dialog，只有紧急且短小的打断才使用专门 alertdialog 扩展。确认发 confirm 不自动关闭，父层成功后关闭。取消按钮发 cancel 并请求 close(trigger)，Esc 是 escape，不重复 cancel。遮罩关闭按 `closeOnBackdrop` 配置；需要键入名称的特殊确认属于领域表单。

### 响应式与组合

小于 640px 时为全宽底部面板，仅顶部圆角，底边预留安全区。长按钮自然换行，手机和触屏至少 44px。批量确认显示范围和数量，不能仅列部分对象后暗示全部。

只需要一次决定的页面使用 `useActionConfirmation`，在所属页面或弹窗内挂载一次 `<ActionConfirmation />`。`await ask({ action, message, subject, tone })` 返回布尔值。默认危险态，重复调用、取消、离页或所属对象变化均不授权；可传入标识对象的 getter。提交参数在询问前固定，确认后再进入原有权限校验和业务流程。需要等待接口结果或显示失败详情时仍直接用受控组件。

### 示例

```vue
<PConfirmDialog v-model:open="deleting" title="删除账号" :message="deleteSummary" confirm-label="删除账号" cancel-label="取消" close-label="关闭确认" tone="danger" :loading="saving" @confirm="deleteAccount" />
```

### 兼容

已实现并从公共入口导出。无需确认的模型探测保持直接执行。备份删除在 details 显示目标文件，归档删除另给专属警告；恢复确认后以独立 PDialog 表单输入密码，取消或提交时清除输入，保留原有二次验证。

### 验收

1. 连续确认只执行一次，失败保持窗口与对象信息。
2. 危险操作初始焦点取消，Esc 不执行 confirm。
3. 批量范围与原选择一致，关闭不宣称第三方在途请求已取消。

<a id="pdrawer"></a>
## PDrawer

侧向任务容器，支持模态编辑与非模态辅助详情。

### 接口

```ts
type Props = {
  open: boolean; title: string; closeLabel: string
  side?: 'left' | 'right' | 'bottom'; modal?: boolean // right,true
  width?: 'normal' | 'wide'; dismissible?: boolean // normal,true
  initialFocus?: () => HTMLElement | null; returnFocus?: () => HTMLElement | null
}
type Events = OverlayEvents
type Slots = { default: Slot; footer: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

桌面宽 400/560，最大可视宽减 32，手机全可用宽。bottom 最大高动态视口 85%，不依赖下滑才能关闭。内边距 24/16，圆角 8，固定标题与底部。

| 状态 | 规则 |
| --- | --- |
| default | 按受控 open 展示。 |
| hover | 仅动作按钮反馈。 |
| focus-visible | 模态循环，非模态按正常文档顺序。 |
| pressed | 不提供未经实现的拖拽手势。 |
| selected | 不适用。 |
| disabled | 不适用。 |
| readonly | 详情可选择复制，关闭可用。 |
| loading | 保留内容区域与关闭入口。 |
| invalid | 内容内错误不覆盖退出。 |

### 交互与可访问性

modal=true 复用 PDialog 全部焦点、inert、锁滚和关闭契约。modal=false 不设 aria-modal、不锁背景，使用有名称的 complementary region，焦点进入由显式操作决定。不能仅因缩小屏幕切 modal 却未更新语义。

### 响应式与组合

同一记录详情共享内容，窄屏转模态时保留草稿并有退出。已打开 Select 等子层归属当前抽屉。助手和客服不覆盖底部按钮。

### 示例

```vue
<PDrawer v-model:open="detailsOpen" title="账号详情" close-label="关闭详情" :modal="isNarrow">
  <PDescriptionList :items="details" />
</PDrawer>
```

### 兼容

已从公共入口导出。非模态 PDetailPanel 优先承担固定并列详情，Drawer 负责浮动容器，不重复维护两套焦点逻辑。模态抽屉复用原生 `dialog` 和 `cycleDialogFocus`，非模态抽屉保持 complementary 语义并不锁背景；跨断点只切换外壳语义，槽内容保持挂载。

### 验收

1. 模态与非模态的背景交互、Tab 与 Esc 各符合自己的语义。
2. 开启后跨断点切换不丢草稿，不遗留滚动锁。
3. 手机横屏、软键盘与底部安全区域下操作可达，关闭恢复焦点。
