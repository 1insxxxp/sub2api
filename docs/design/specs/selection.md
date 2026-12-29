# 选择、日期与文件详细规范

共享类型见 [公共契约](../interaction.md)。选择数据、查询、已删除项和权限由父层负责。所有选项值保持原类型，不按 label 反查 value。

### 浏览器文字拖选

文字拖选与下方控件的 `selected` 状态是两套视觉语义。文字拖选使用 Vercel 工作区截图中的中性高对比处理：浅色主题为浅灰底配深色字，深色主题为近白底配深色字；不使用 Passion 蓝或荧光绿。控件选中仍由各组件的 `aria-selected`、`aria-pressed` 或 checked 状态和中性表面表达。

<a id="pselect"></a>
## PSelect

已知选项的单选，不承载自由输入。长目录搜索采用 PCombobox。

在 PDialog 内选择订阅分组时，使用 PSelect 的 selected 插槽显示分组徽标，option 插槽展示分组名称和倍率。未命中选项时 selected 接收 undefined，调用方提供占位内容。弹层保留在对话框的 DOM 内，选中或按 Esc 后焦点回到触发器。

公开 `Option<T>` 支持可选 `group?: string`。连续同组的选项在具名 `role="group"` 中展示，中性标题通过 `aria-labelledby` 关联。标题不改变原选项的值、顺序和索引，不进入方向键导航。Home、End 和方向键仍跨组跳过禁用项。平铺列表可省略 group，原用法不变。Vertex 与 Bedrock 创建地区选择复用此能力。Bedrock 编辑保留自由输入地区的原行为。

### 接口

```ts
type Props = Field & Control & {
  modelValue: Value | null; options: Choice[]
  placeholder?: string; clearable?: boolean // false
  emptyLabel: string; clearLabel?: string
}
type Events = { 'update:modelValue': [value: Value | null]; 'update:open': [open: boolean] }
type Slots = {
  selected: Slot<{ option: Choice | undefined }>
  option: Slot<{ option: Choice; selected: boolean; active: boolean }>
}
type Methods = FocusMethods
```

内部 open 默认为 false，仅事件用于观测，不与受控浮层 open 混用。clearable=true 时必须提供 clearLabel。

### 视觉与状态

触发器同 PInput，尾部 chevron 固定 18。浮层宽至少等于触发器，选项最小 36 高，触控 44，左右内边距 12。最多八项可视，超过内部滚动，视口不够时进一步缩短。

选中状态采用中性 active 表面和正文色，以勾号、字重表达已选；不使用主题品牌色填充选中项。品牌色仅可作为不抢占阅读的微小图标或状态点缀。

| 状态 | 规则 |
| --- | --- |
| default | null 显示 placeholder，已选显示 label。 |
| hover | 触发器与活动项使用 hover。 |
| focus-visible | 焦点留在 combobox 触发器，外环可见。 |
| pressed | 按下触发器无位移，打开后 aria-expanded=true。 |
| selected | aria-selected 与勾号，活动项和已选项分别表达。 |
| disabled | 不打开，不清空，disabled 选项跳过。 |
| readonly | 仅展示当前值，可复制文字，不打开。 |
| loading | 保留已选标签，列表忙碌，无假空结果。 |
| invalid | danger 边界与字段错误，不能由缺失选项自动清空。 |

### 交互与可访问性

采用 select-only combobox+listbox，DOM 焦点留在触发器，通过 aria-activedescendant 移动活动项。Enter/Space/Alt+Down 打开，方向键移动，Home/End 首尾，键入前缀定位。Enter/Space 提交，Esc 关闭不改值，Tab 关闭并继续顺序。打开滚入已选或首个可用项，不自动提交。

### 响应式与组合

窄屏保留锚定列表，视口不够可使用共享模态选择容器，保持同一值和语义。未知已选值显示原值与“当前不可用”，由父层决定是否允许保存，不静默替换。clear 按钮为触发器兄弟，禁止 button 嵌套。

### 示例

```vue
<PSelect v-model="groupId" label="分组" :options="groups" placeholder="请选择" empty-label="暂无可选分组" />
```

### 兼容

预览已导出，当前没有清空和全部目标扩展。旧裸 select 的空字符串语义通过适配转换，不能全站统一改成数字。在 Passion 表面复用兼容 `Select` 时必须传入 `passion`，使触发器和传送的弹层继承同一主题、边框与焦点规则；未启用适配的旧表单维持原样。

### 验收

1. 键盘跳过禁用项，打开和 Esc 不改变值，选择只发一次 update。
2. 选项更新导致当前项消失时仍保留值与说明。
3. 模态内列表不在遮罩后面，320px 长选项可读且不扩大页面。

<a id="pcombobox"></a>
## PCombobox

大目录或远端选项搜索，查询文字与已选值分别受控。

账号平台目录的领域组合见[账号平台选择](../account-platform-picker.md)。字段只筛选已登记平台，选项提交后由原业务切换函数设置默认值，不能把筛选文字当作有效平台。

### 接口

```ts
type Props = Field & Control & {
  modelValue: Value | null; query: string; options: Choice[]
  closeOnWidthChange?: boolean // 默认 false。开启时宽度变化关闭，软键盘仅改变高度时重新定位。
  allowCustom?: boolean // false
  customLabel?: string
  filterMode?: 'local' | 'remote' // local
  placeholder?: string; emptyLabel: string; loadingLabel: string; queryError?: string
  clearable?: boolean // false
  clearLabel?: string
}
type Events = {
  'update:modelValue': [value: Value | null]; 'update:query': [query: string]
  search: [query: string]; retry: []; 'update:open': [open: boolean]
}
type Slots = { option: Slot<{ option: Choice; active: boolean; selected: boolean; custom: boolean }>; empty: Slot }
type Methods = FocusMethods
```

Field.error 表示已选值/字段校验错误，queryError 表示目录查询失败，二者可以同时存在。filterMode=local 时不发送网络请求，queryError 由父层显式清理。Option 可提供 `displayLabel` 作为关闭态已选展示；搜索、候选文案和匹配仍使用 `label`。clearable 和 allowCustom 默认关闭；启用时调用方提供本地化 clearLabel/customLabel。自定义值只适用于本地筛选，并作为独立选项出现，不因输入或失焦自动保存。

### 视觉与状态

输入同 PInput，选项同 PSelect。搜索和当前选中不能在同一时刻显示互相矛盾标签。错误/加载/无结果区域至少一行选项高度，防止弹层抖动。

| 状态 | 规则 |
| --- | --- |
| default | 已选 label 与查询分离，空查询可列已知选项。 |
| hover | 活动项 hover，选择不随鼠标移动改变。 |
| focus-visible | 输入焦点环，aria-activedescendant 指向活动项。 |
| pressed | 点击选项提交，不与 blur 竞争丢失点击。 |
| selected | 勾号与 aria-selected。 |
| custom | allowCustom 开启且查询不匹配已知选项时，作为独立候选项显示查询值和 customLabel。 |
| clear | clearable 开启且已选值非空时显示具名清空按钮；它是输入触发器的兄弟，不嵌套在输入按钮内。 |
| disabled | 禁止输入、打开和清空。 |
| readonly | 当前值可复制，不搜索或选择。 |
| loading | 保留旧可用选项和 busy 状态，不能当成无结果。 |
| invalid | 字段错误与查询失败分开，查询失败提供重试。 |

### 交互与可访问性

输入聚焦不自动选择。ArrowDown 打开并移动，Enter 提交活动项，Esc 关闭恢复已选显示但不更改 modelValue。IME 不搜索/提交。远端查询父层去抖并处理请求顺序，local 仅对传入选项筛选。allowCustom=true 时只在本地模式显示明确的“使用此值”选项，Enter 提交的是当前活动行，不能绕过活动项悄悄接受未知值。clearable=true 时清空值并将输入焦点还给 combobox；已禁用、只读或空值时不显示清空按钮。

### 响应式与组合

手机软键盘后按 visual viewport 调整，必要时单一模态选择面板，输入不被固定底栏覆盖。千条目录按性能测量虚拟化，不能静默只显示前若干项冒充全量。

### 示例

```vue
<PCombobox v-model="model" v-model:query="modelQuery" label="模型" :options="models" filter-mode="remote" :loading="searching" empty-label="没有匹配模型" loading-label="正在查询" @search="searchModels" />
```

### 兼容

预览已导出。从旧 Select 搜索能力归并时保留 value 类型、远端查询和未知值策略。query 更新本身不保存模型。默认采用明确选项提交，不接受自由值；需要自由值时必须启用 allowCustom 并显式选择候选项。搜索提示与重试文案可通过 searchPlaceholder、retryLabel 分别提供；clearable 和 allowCustom 的按钮/候选文案由调用方本地化。字段错误交由 PFormField，远端查询的先后顺序由业务处理。

### 验收

1. 查询 A 慢于查询 B 返回时仅展示 B，选中值不被旧响应覆盖。
2. IME Enter 不选中，allowCustom=false 时任意输入不能当作有效值。
3. 1000 项、禁用项、无结果、请求失败和软键盘均保持可操作；显式自定义行、具名清空按钮不抢占输入的键盘语义。

<a id="pmultiselect"></a>
## PMultiSelect

多项可选目录，明确选中范围和不可用项处理。

### 接口

```ts
type Props = Field & Control & {
  modelValue: Value[]; options: Choice[]; searchable?: boolean // false
  query?: string; selectAll?: boolean // false
  selectAllScope?: 'filtered' | 'available' // filtered
  clearable?: boolean // false
  emptyLabel: string; selectedLabel: string; selectAllLabel?: string
}
type Events = { 'update:modelValue': [values: Value[]]; 'update:query': [query: string]; 'update:open': [open: boolean] }
type Slots = { option: Slot<{ option: Choice; selected: boolean }> }
type Methods = FocusMethods
```

远端“全量选择”只有现有 API 提供完整范围语义时由父层专门实现，available 仅表示传入的全部可用 options。

### 视觉与状态

触发器同 PSelect，默认一行显示“已选 N 项”，可最多显示两项短标签，剩余计数，不无限撑高工具栏。列表项 44 高，范围全选与选项用分隔线。

| 状态 | 规则 |
| --- | --- |
| default | 空集合占位，非空显示选中摘要。 |
| hover | 当前项 hover，不隐式勾选。 |
| focus-visible | 活动项可辨，焦点策略在搜索框或 listbox 中保持一致。 |
| pressed | 点击一次只切换当前项。 |
| selected | aria-selected，范围全选有 mixed。 |
| disabled | 全体/单项均不可切换，已有选中保留。 |
| readonly | 只读摘要与可展开完整文本，无修改动作。 |
| loading | 保留已选值，加载中的范围全选禁用。 |
| invalid | 组错误就近显示，未知已选项单独标记。 |

### 交互与可访问性

多选 listbox 设置 aria-multiselectable，Space 切换活动项，方向键移动，Home/End 定位，Esc 关闭。搜索时焦点留输入并用 active descendant，不在 option 内嵌可聚焦 checkbox。每次变更发完整新数组，顺序保持原选中顺序，新项追加。删除不在当前结果中的选中项需要明确动作。

### 响应式与组合

手机长目录使用共享选择抽屉，关闭即保留已完成勾选。全选文案必须包含“当前结果”或“全部可选”，禁用项不计入可选分母。不新增选择数量上限。

### 示例

```vue
<PMultiSelect v-model="modelNames" label="模型" :options="models" searchable select-all select-all-scope="filtered" select-all-label="全选当前结果" empty-label="没有匹配模型" selected-label="已选模型" />
```

### 兼容

规划组件。用户已要求的模型全选与检测项全选保留，不把 UI DOM 性能策略转为业务并发或选择上限。

### 验收

1. 全选当前结果不勾选筛选外项目，禁用项不改变，mixed 计算正确。
2. 列表刷新/筛选不丢失未知已选值，去除需要明确用户动作。
3. 1000 项键盘与触控可用，触发器高度不随选中一千项增长。

<a id="pdaterangepicker"></a>
## PDateRangePicker

日期或日期时间范围，编辑草稿与查询生效值分开。

### 接口

```ts
type Range = { start: string; end: string }
type Props = Field & {
  modelValue: Range | null; timezone: string
  mode?: 'date' | 'datetime' // date
  presets?: Array<{ key: string; label: string; value: Range }>
  min?: string; max?: string; clearable?: boolean // true
  applyLabel: string; cancelLabel: string; clearLabel: string
}
type Events = { 'update:modelValue': [value: Range | null]; apply: [value: Range]; clear: [] }
type Slots = Record<string, never>
type Methods = FocusMethods
```

date 使用 YYYY-MM-DD，datetime 使用带偏移的 ISO 8601。timezone 必填。查询结束包含/排他转换继续由现有业务适配层处理。

### 视觉与状态

WorkspaceDateRange 使用相邻快捷和日历按钮，外侧圆角 6px。单月浮层桌面宽 280px、内距 12px，月份与应用为 14/21、500 字重，日期高 32px。触控行高 44px，七列等分，320px 窄屏允许格宽按可用宽度压缩。日期格圆角 4px，端点用 primary/on-primary 反色，中间为连续 active 中性底，不使用品牌蓝或渐变。中文周一开始、英文周日开始，时区可见。

| 状态 | 规则 |
| --- | --- |
| default | 空范围占位，已应用范围完整可读。 |
| hover | 预览候选范围，不更新已应用值。 |
| focus-visible | 单个日期活动环，与选中范围共存。 |
| pressed | 点击选择草稿端点。 |
| selected | 端点与范围有形状/文字辅助。 |
| disabled | 触发器禁用，越界日期不可提交。 |
| readonly | 显示已应用范围，不打开。 |
| loading | 不适用。 |
| invalid | start>end、非法时间或越界时保留草稿并说明。 |

### 交互与可访问性

选择面板使用有名称的 dialog，日历 grid 单一 Tab 日期。左右一天、上下七天、Home/End 本周边界、PageUp/Down 月份、Shift+PageUp/Down 年份。Esc/取消丢弃草稿并回焦，应用才发 update 与 apply。先选较晚日期再较早日期时重新排序两个端点供确认，不立即查询。键入日期有明确格式校验和月份播报。

### 响应式与组合

桌面优先向下，再向上或侧向避让，保持视口边距 8px。小于 640px 使用贴底模态抽屉，起止日期、全宽应用和时区在上，月历或快捷范围在下，适配动态视口和安全区，短屏内部滚动。没有业务需求的页面不得为了统一添加时间选择器，已移除的收益范围控件不恢复。

### 示例

```vue
<PDateRangePicker v-model="range" label="记录时间" timezone="Asia/Shanghai" apply-label="应用" cancel-label="取消" clear-label="清空范围" />
```

### 兼容

预览实现支持 date，不支持 datetime。`PDateRangePicker` 通过 `open` 允许业务刷新预设，`apply(range, presetKey)` 第二参数为快捷标识或 null。`startLabel/endLabel/previousLabel/nextLabel/calendarLabel/invalidLabel` 和 `locale` 由业务传入。原 `DateRangePicker` 仍发两个日期更新和一次 change，禁用清空，保留本地明天上限和八个预设。近 24 小时按实际经过时长推算，其余预设使用日历日；不改变结算月、查询边界或时区。无有效默认范围时不擅自请求全部历史。

### 验收

1. 修改后取消不发查询，应用一次只提交一次范围。
2. 月末、闰日、跨年、夏令时与不同时区保持正确绝对边界。
3. 日历键盘、手动输入、禁用日期和手机软键盘均可完成与取消。

<a id="pfileupload"></a>
## PFileUpload

文件选择、拖入与预览的公共入口，上传网络和业务文件限制由领域层提供。

### 接口

```ts
type FileItem = { id: string; name: string; size: number; status: 'selected' | 'uploading' | 'ready' | 'error'; progress?: number; previewUrl?: string; error?: string }
type Props = {
  files: FileItem[]; label: string; accept?: string; multiple?: boolean // false
  disabled?: boolean; maxFiles?: number; maxBytes?: number
  help?: string; error?: string; uploading?: boolean // false
}
type Events = { select: [files: File[]]; remove: [id: string]; retry: [id: string]; error: [detail: { name: string; reason: string }] }
type Slots = { item: Slot<{ file: FileItem }> }
type Methods = { openPicker: () => void }
```

### 视觉与状态

选择按钮 44 触控，拖入区可选、最小高 120、边框 1 虚线、圆角 8。预览图保持 aspect-ratio，名称换行，大小有单位，单文件操作独立。

| 状态 | 规则 |
| --- | --- |
| default | 可读 accept 与来自业务的大小/数量说明。 |
| hover | 拖入区域 hover，合法 dragover 用 brand 边界。 |
| focus-visible | 原生 file 入口或关联按钮有环。 |
| pressed | 打开选择器，无重复弹窗。 |
| selected | 文件条目可见，不能把“已选择”等同上传成功。 |
| disabled | 不接受点击或拖入，不误拦页面文件行为。 |
| readonly | 使用文件只读列表，无选择/移除。 |
| loading | 每文件进度，未知进度不伪造百分比。 |
| invalid | 单文件说明失败，其他有效文件保留。 |

### 交互与可访问性

点击和拖入使用相同校验路径。accept 是选择提示，服务端必须验证真实文件。重复文件是否允许由父层决定，不凭文件名静默去重。重新选择同一文件可发 select。删除请求不自动终止已提交第三方任务。预览 object URL 所有权明确，创建者在移除/替换/卸载时释放。

### 响应式与组合

手机选择入口常显，拖放为可选增强。图片工具工作区保持原 CSP、安全校验和缩略图能力，失败时有文件名替代。

### 示例

```vue
<PFileUpload :files="files" label="参考图片" accept="image/*" :max-bytes="uploadPolicy.maxBytes" @select="addFiles" @remove="removeFile" />
```

### 兼容

规划组件。沿用 ImageUpload 的业务限制和压缩策略，UI 不自行压缩或更改媒体内容，不新增权限或读取客户文件。

### 验收

1. 点击和拖入对同一非法文件产生相同说明，合法文件不被一并丢弃。
2. 选择、移除、重选相同文件各触发正确事件，object URL 无泄漏。
3. 图片失败、超长文件名、触屏、键盘和上传部分失败都能恢复。
