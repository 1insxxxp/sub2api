# 表格与记录详细规范

同一数据源、格式化与权限处理同时服务 PC 表格和手机记录，详见 [内容与数据](../content-data.md)。

<a id="ptable"></a>
## PTable

只读表格语义与基础样式，不承担查询、排序、选择和卡片转换。

### 接口

```ts
type Props = { caption: string; density?: 'compact' | 'default'; stickyHeader?: boolean } // default,false
type Events = Record<string, never>
type Slots = { default: Slot }
type Methods = Record<string, never>
```

default 使用 thead/tbody/tfoot/tr/th/td，caption 由组件提供，不能再次嵌套 table。class 用于外部容器布局。

### 视觉与状态

表头40、行最小40/48，水平内边距12，边线1，无斑马大色块、无逐行阴影。文字14/22，表头13/20，数字和时间右对齐。

| 状态 | 规则 |
| --- | --- |
| default | caption 与正确表头关联。 |
| hover | 纯只读表默认无整行按钮式反馈。 |
| focus-visible | 内部交互或局部滚动区域可见焦点。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用。 |
| readonly | 默认只读，文字可复制。 |
| loading | 由父层骨架或 busy 区域表达。 |
| invalid | 不适用，错误行由领域内容说明。 |

### 交互与可访问性

保留原生 table，不加不完整 grid role。复杂多级表头使用 scope/headers 正确关联。横向滚动区域有名称，必要时 tabindex=0 使键盘可滚，不能让每个 cell 都入 Tab。

### 响应式与组合

二维比较允许局部横滚，普通业务列表使用 PDataTable。手机可通过外部记录布局呈现相同数据，但不能同时让读屏重复读两份可见表。

### 示例

```vue
<PTable caption="用量分项">
  <thead><tr><th scope="col">项目</th><th scope="col">Token</th></tr></thead>
  <tbody><tr><th scope="row">缓存写入</th><td>{{ cacheWrite }}</td></tr></tbody>
</PTable>
```

### 兼容

预览已导出。不能用 PTable 替换复杂 DataTable 后丢失选择、排序、展开或虚拟化。

### 验收

1. 读屏能关联行列标题，0与未知值保持不同。
2. 20列可局部滚动，整页不横溢，键盘能看到末列。
3. 字体放大后行自然增高，吸顶表头不遮住焦点。

<a id="pdatatable"></a>
## PDataTable

受控数据表与 H5 记录的统一呈现，不执行网络查询。

### 接口

```ts
type Column<Row> = {
  key: string; label: string; align?: 'start' | 'end' | 'center'
  width?: number; minWidth?: number; maxWidth?: number; sortable?: boolean
  mobileRole: 'identity' | 'status' | 'summary' | 'detail' | 'actions' | 'hidden'
  formatter?: (row: Row) => string
}
type Sort = { key: string; direction: 'asc' | 'desc' } | null
type Props<Row> = {
  rows: Row[]; columns: Column<Row>[]; rowKey: keyof Row | ((row: Row) => Key)
  caption: string; loading?: boolean; refreshing?: boolean
  selectedKeys?: Key[]; selectable?: boolean
  selectionScope?: 'page' | 'filtered' | 'all' // page
  sort?: Sort; sortMode?: 'local' | 'remote' // remote
  mobileLayout?: 'records' | 'scroll'; mobileDetailsOpen?: boolean
  mobileLeading?: string; mobileSubtitle?: string; mobileSelection?: string
  desktopFrom?: 768 | 1024 // records,1024
  density?: 'compact' | 'default'; resizableColumns?: boolean; emptyLabel: string
}
type Events<Row> = {
  'update:selectedKeys': [keys: Key[]]; 'update:sort': [sort: Sort]
  'row-activate': [row: Row]
}
type Slots<Row> = {
  cell: Slot<{ row: Row; column: Column<Row>; value: unknown }>
  empty: Slot; 'mobile-row': Slot<{ row: Row; selected: boolean }>
  'row-actions': Slot<{ row: Row }>
}
type Methods = { scrollToRow: (key: Key) => void }
```

`selectionScope` 只标记当前传入 `rows` 的范围，不会自行请求或扩展数据；全选操作始终只作用于当前传入的行。父层没有完整范围/API支持时不得用 `all` 暗示全库选择。排序按 asc→desc→null 循环，清除时发出 `update:sort(null)`。

### 视觉与状态

桌面同 PTable，选择列44、操作列按动作数固定最小宽，身份列可增长，列宽为最小要求非强制截字。手机同 PRecordCard。列 hidden 仅指业务/权限明确隐藏，非手机省略字段。

`resizableColumns` 默认关闭。调用方显式启用时，桌面列头显示 8px 分隔条，鼠标或触控笔拖动调整；方向键每次 16px，Shift+方向键每次 64px，Home 恢复定义宽度，双击也恢复定义宽度。最小宽和最大宽分别由列的 `minWidth`、`maxWidth` 限定。分隔条使用可聚焦的 vertical separator 语义，并通过名称、当前值和操作提示向辅助技术说明。移动 records 布局不显示分隔条，数据字段与展开行为保持不变。

| 状态 | 规则 |
| --- | --- |
| default | 稳定 rowKey，同一数据不同端保持格式与动作。 |
| hover | 可操作行轻变色，不自动弹出会遮挡的详情。 |
| focus-visible | 实际按钮/选择控件有环，非每格入 Tab。 |
| pressed | 行激活只在明确入口触发，文本选择不误开详情。 |
| selected | 选中背景 brandSoft 和 checkbox，表头支持 mixed。 |
| disabled | 单行动作权限在领域层，整表不灰掉有效数据。 |
| readonly | 不显示选择/修改入口，仍可复制、排序与查看。 |
| loading | 首次骨架，refreshing 保留旧行和选择、位置。 |
| invalid | 部分行错误逐行说明，整体失败不当空数据。 |

### 交互与可访问性

默认原生 table，排序按钮在 th 内，aria-sort 仅当前列。方向循环 asc→desc→null，远端只发意图，本地必须拥有完整待排序数据。相同值稳定排序，unknown 放末尾。checkbox 点击不触发行激活，操作区阻止错误冒泡，选中文字不打开详情。固定首列/操作列不得覆盖可读内容或焦点。

可调列宽由调用方显式开启，只用于确实需要横向比较的宽表。拖动与键盘调整受列边界约束，双击和 Home 可还原组件定义宽度；移动端记录视图保持不变。设置自定义列宽时必须同时提供合理的最小和最大范围，并以本地化标签描述调整方式。

### 响应式与组合

1024 起表格，特殊比较页显式768。records 按 mobileRole 组织，identity/status 常显，summary 核心指标常显，detail 在原生详情展开，actions/selection 常显。需要沿用已有业务卡片头部时，使用 mobileLeading、mobileSubtitle、mobileSelection 显式声明字段，不在业务模板中复制第二份数据。mobileDetailsOpen 只控制详情默认状态。保留后端分页、虚拟化、批量并发与查询策略。虚拟化应保证 key、焦点和展开态，不把渲染阈值当数据上限。

### 示例

```vue
<PDataTable :rows="accounts" :columns="columns" row-key="id" caption="上游账号" v-model:selected-keys="selectedIds" selectable :sort="sort" sort-mode="remote" empty-label="暂无账号" @update:sort="changeSort">
  <template #row-actions="cell"><AccountActions :account="cell.row" /></template>
</PDataTable>
```

### 兼容

预览适配组件。旧 DataTable 接口与插槽通过适配保留，逐页显式接入，不全站改默认 mobileLayout。列宽与对齐映射至桌面原生表格，手机记录字段按 mobileRole 分配。全部字段有移动去向，原有账户来源和上游余额不丢失。公告与套餐列表已接入；完整列表模式、键盘与读屏仍按页面逐项验收。只有调用方提供 mobile-row 时才转发该插槽，否则使用默认记录布局。emptyLabel 在两端使用 PEmptyState，自定义 empty 内容优先。

### 验收

1. 多页选择、筛选、排序与刷新后稳定ID不串行，范围文字与实际操作一致。
2. 100行×20列、长模型名、部分错误和未知值保持键盘与局部滚动可用。
3. PC和手机值/权限/操作一致，checkbox、复制和文字选择不误触行打开。
4. 远端排序只发一次意图，不对当前页排序后声称全量；旧请求不覆盖新顺序。

<a id="precordcard"></a>
## PRecordCard

移动端单条业务记录结构，不查询、不推断字段和权限。

### 接口

```ts
type Props = { labelledBy?: string; expanded?: boolean } // false
type Events = { 'update:expanded': [expanded: boolean] }
type Slots = { selection: Slot; identity: Slot; status: Slot; summary: Slot; details: Slot; actions: Slot }
type Methods = Record<string, never>
```

details 存在才提供详情展开，展开状态受控。没有 details 不生成空摘要行。

### 视觉与状态

surface、1px borderSubtle、圆角8、内边距16、卡片间距12，无阴影。身份和状态左右对齐，summary 最多四项常显核心读数，details 以分隔线展开，无内部卡片。

| 状态 | 规则 |
| --- | --- |
| default | 名称、状态、关键指标和操作常显。 |
| hover | 静态表面无浮起或整卡黑框。 |
| focus-visible | 展开/操作独立有环，不让整卡成为多义按钮。 |
| pressed | 仅明确命令有反馈。 |
| selected | 由 selection 插槽checkbox与浅选中面共同表达。 |
| disabled | 不整卡禁用，停用状态仍可查看。 |
| readonly | 隐藏修改动作，详情与复制保留。 |
| loading | 单卡相同几何占位，刷新保留数据。 |
| invalid | 行错误就近展示，其他指标不被遮挡。 |

### 交互与可访问性

使用 article 或列表项，身份标题提供 labelledBy。原生 details/summary 或等价展开按钮，键盘可展开，状态变化不折叠已读内容。selection 与整卡点击互不竞争，不添加 swipe-only 操作。

### 响应式与组合

320px 仍左右贴齐内容边界，身份 min-width=0，操作不压缩命中区。长名称两行后完整值可从详情访问，余额等关键字段不能藏入更多菜单。详情允许一列换行。

### 示例

```vue
<PRecordCard v-model:expanded="expanded">
  <template #identity><h2>{{ account.name }}</h2></template>
  <template #status><PStatusBadge :label="statusLabel" :tone="statusTone" /></template>
  <template #summary>{{ walletBalance }}</template>
  <template #details><PDescriptionList :items="details" /></template>
  <template #actions><AccountActions :account="account" /></template>
</PRecordCard>
```

### 兼容

预览已导出，展开受控能力需核对。KeyMobileCard 属领域消费者，不能为了抽取公共卡片丢失其限额和分组操作。

### 验收

1. 320px 长名称、状态、上游余额和44px操作不互相遮挡。
2. 刷新及其他记录展开不改变当前卡展开态，稳定key生效。
3. 与桌面同记录逐字段核对无缺项，复制/选择不触发详情打开。
