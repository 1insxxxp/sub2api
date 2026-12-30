# 工作区与表单分区详细规范

布局组件没有业务 Store、接口、权限或账务依赖。断点、留白与滚动遵守 [布局规范](../layouts.md)。

<a id="pformsection"></a>
## PFormSection

组织有共同语义的一组字段，无外层卡片。

### 接口

```ts
type Props = { title: string; description?: string; semantic?: 'section' | 'fieldset'; id?: string } // section
type Events = Record<string, never>
type Slots = { default: Slot; actions: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

标题16/24字重600，说明14/22次级；标题到内容12、分区间24、字段间16。fieldset 原生边框重置，legend 保留语义。

| 状态 | 规则 |
| --- | --- |
| default | 标题、可选说明、字段和操作顺序明确。 |
| hover | 不适用。 |
| focus-visible | 不适用，子字段独立焦点。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不整体灰掉内容，字段逐项由业务控制。 |
| readonly | 字段自行表达只读，可复制仍保留。 |
| loading | 通过区域 busy 或字段占位，不更改语义。 |
| invalid | 保留全部字段错误，不只给分区加红框。 |

### 交互与可访问性

section 用标题关联，互斥/相关字段组选 fieldset/legend。分区不得创建嵌套 form。说明只保留决策所需信息，不写 UI 操作说明和装饰性文案。

### 响应式与组合

手机单列，桌面按字段关系双列，长地址/模型映射跨列。actions 放标题右侧时窄屏换行，不能压缩标题。

### 示例

```vue
<PFormSection title="默认缓存" semantic="fieldset">
  <PRadioGroup v-model="ttl" label="缓存时长" :options="ttlOptions" />
</PFormSection>
```

### 兼容

规划组件。拆分旧大表单时保留原提交边界、验证器和名称，不自动每段保存。

### 验收

1. 标题与字段组可读，DOM 中没有嵌套 form 或重复 legend。
2. 手机双列转单列顺序一致，错误展开不遮挡下一字段。
3. 分区样式变更没有修改保存范围、字段值或权限。

<a id="pappshell"></a>
## PAppShell

用户端、管理员和公开入口的结构外壳，负责布局及窄屏导航容器。

### 接口

```ts
type Props = {
  navigationLabel: string; closeLabel: string
  sidebar?: 'expanded' | 'collapsed' | 'none' // expanded
  contentWidth?: 'default' | 'wide' // default
  mobileOpen?: boolean // false
}
type Events = { 'update:mobileOpen': [open: boolean] }
type Slots = {
  navigation: Slot<{ close: () => void }>; header: Slot
  default: Slot; overlays: Slot
}
type Methods = { focusMain: () => void }
```

主题、密度和方向由外部 `.passion-ui` 根上下文提供，Shell 不读取全局 localStorage 或替换现有主题 Store。

### 视觉与状态

Header52，Sidebar248/64，1024起桌面，页面内容最大1600。手机边距16、平板20、桌面24。工作面实色，导航低强调，无层层外框。管理员与账户视图共用导航项13/20、图标16px、32–36px控件及同一滚动条 token；跨路由切换不改变这些尺寸。管理员的数据列表可显式扩至完整内容宽度，普通页面仍限制在内容最大宽度内。页面使用 `PPageHeader` 时，它是唯一可见的主标题，顶栏保留站点上下文和全局操作。没有内容页头的旧路由继续由顶栏显示路由标题。

| 状态 | 规则 |
| --- | --- |
| default | header、navigation、main 顺序稳定，有跳过导航链接。 |
| hover | 仅导航项反馈，不改变整体尺寸。 |
| focus-visible | 全局跳转入口与导航可见。 |
| pressed | 仅导航/开关按钮反馈。 |
| selected | 当前路由由消费者 aria-current 表达。 |
| disabled | 不适用，权限决定入口是否传入。 |
| readonly | 不适用。 |
| loading | 仅主内容加载，导航仍可用。 |
| invalid | 主区域错误保留导航和恢复路径。 |

### 交互与可访问性

唯一 main 与 navigation landmark。窄屏导航为有名称的模态，焦点循环、背景inert、Esc回焦，路由选择后 close。手机和平板的顶栏操作与侧栏入口至少44px。路由后的标题聚焦由路由层完成，浏览器返回滚动恢复。切换断点清理导航锁，不能残留透明遮罩。

### 响应式与组合

同一导航数据用于两端，不复制互相漂移的权限列表。手机保留站点上下文在顶栏，页面主标题留在正文页头，避免重复。公开状态可 sidebar=none，首页沉浸媒体保持独立。全站一个主纵滚，浮层与助手走overlays并遵守层级。

工作区滚动条按 `size.scrollbar`、`size.scrollbarCompact` 与主题 `scrollbarThumb`、`scrollbarThumbHover` token 绘制：桌面 8px、平板和手机 6px，轨道透明，滑块为圆角中性灰并在 hover/active 加深。侧栏、页面内滚动区、表格和传送浮层保持一致；显式 `.scrollbar-hide` 继续隐藏。触控设备保留原生滚动手势，不增加滚动捕获或改变滚动容器。

共享工作区导航项为 Passion Geist 13/20 常规字重，分组标签 11/18 中等偏粗，页头上下文 14/20 中等字重；默认使用次级文字色，hover 切换到正文色并使用 `color.hover` 中性底色。当前路由使用中性选中底与正文色，不使用品牌蓝，深色选中底为 `#1f1f1f`、文字为 `#ededed`，圆角 6px。用户与管理员共用 248px 侧栏和 52px 顶栏，深色工作区使用黑色画布及分层中性表面；品牌强调、业务状态和图表色仍由 Passion 色盘控制。

### 示例

```vue
<PAppShell navigation-label="管理员导航" close-label="关闭导航">
  <template #navigation="nav"><AdminNavigation @navigate="nav.close" /></template>
  <template #header><WorkspaceHeader /></template>
  <AdminPage />
</PAppShell>
```

### 兼容

预览已导出，受控移动开关和侧栏变体需按实现核对。现有 AppHeader/AppSidebar 的鉴权、全局状态与客服入口保留在应用层。

### 验收

1. 1023/1024切换无重复导航、遗留遮罩或滚动锁。
2. 手机抽屉关闭/切页回焦正确，返回不跳到无关位置。
3. 所有入口主题隔离，无全局CSS污染其他页面或业务鉴权变化。

<a id="ppageheader"></a>
## PPageHeader

页面唯一标题与主要动作，不重复同页概览。嵌入其他页面的子面板传 `embedded`，生成 h2 并省略 `data-page-heading`，避免隐藏上级路由标题。

### 接口

```ts
type Props = { title: string; description?: string; embedded?: boolean; keepMobileIntro?: boolean }
type Events = Record<string, never>
type Slots = { actions: Slot; breadcrumbs: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

H1为22/30字重600；说明14/22，间距6。标题到下一区域24，操作右对齐，同行间距8。无背景卡片、装饰图或超大英雄标题。

| 状态 | 规则 |
| --- | --- |
| default | 标题常显，description 非必填。 |
| hover | 不适用。 |
| focus-visible | 标题可供程序聚焦 tabindex=-1，按钮正常。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 不适用。 |
| readonly | 标题可选中。 |
| loading | 标题保留，动作按实际任务忙碌。 |
| invalid | 不把标题替换为原始错误。 |

### 交互与可访问性

默认一个h1，面包屑在其之前，动作区不能包含第二个h1。屏幕阅读器路由导航后能定位。文案使用真实页面名。

### 响应式与组合

用户工作区在 640px 以下只保留一个页名。无操作的静态介绍由顶栏接管，内容区直接从工具或数据开始，不留标题分隔线与空行。顶栏可用宽度不足时保留读屏标题。活动名称等不能省略的内容传 `keepMobileIntro`。带操作的页头保留 16/22、600 的紧凑标题与原操作；嵌入、访客、独立页和管理端不套用用户端的隐藏规则。

### 示例

```vue
<PPageHeader title="账号管理">
  <template #actions><PButton variant="primary" @click="create">新增账号</PButton></template>
</PPageHeader>
```

### 兼容

预览已导出，breadcrumbs插槽需核对。原Header已有页面标题时按明确职责只保留一处，不删除必要上下文。

### 验收

1. 每页只有一个H1，路由切换可正确聚焦。
2. 320px长中文/英文标题完整换行，按钮不遮挡。
3. 删除冗余说明不会删除必需的费用、权限或状态信息。

<a id="plisttoolbar"></a>
## PListToolbar

组织搜索、主要操作、筛选开关与次级操作，保持紧凑扫描。

### 接口

```ts
type Props = { filtersOpen: boolean; activeFilters?: number; filterLabel: string; density?: 'compact' | 'default' } // 0,default
type Events = { 'update:filtersOpen': [open: boolean] }
type Slots = { search: Slot; actions: Slot; filters: Slot; secondary: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

桌面搜索240–416，动作靠右，刷新最右；行间12、控件间8。无外层卡片。手机搜索独占一行，下一行筛选与主要操作。特殊已授权卡片工具栏在迁移记录中单独说明。

| 状态 | 规则 |
| --- | --- |
| default | 保留搜索、必要操作和筛选开关。 |
| hover | 仅内部控件。 |
| focus-visible | DOM顺序与视觉一致。 |
| pressed | 筛选开关请求切换一次。 |
| selected | activeFilters显示条件数量，不计默认全部值。 |
| disabled | 不整栏禁用，按动作控制。 |
| readonly | 不适用。 |
| loading | 搜索保留，刷新按钮独立忙碌。 |
| invalid | 具体字段附近显示错误。 |

### 交互与可访问性

筛选按钮aria-expanded/controls对应区域。收起时仍有已选数量和可达清除入口，不能把条件当丢弃。工具栏通常是普通分组，不盲目role=toolbar要求一套箭头导航。

### 响应式与组合

通用H5默认收起由页面初始值决定，签到审核等已要求默认展开的页面显式true。跨断点不重置用户展开意图，不清空条件。

### 示例

```vue
<PListToolbar v-model:filters-open="filtersOpen" :active-filters="filterCount" filter-label="筛选">
  <template #search><PSearchInput v-model="query" label="搜索用户" /></template>
  <template #actions><PIconButton icon="refresh" label="刷新" @click="reload" /></template>
  <template #filters><UserFilters v-model="filters" /></template>
</PListToolbar>
```

### 兼容

预览已导出。AdminListToolbar原默认值与批量操作保留，通过显式配置接入，不全站覆盖旧布局。

### 验收

1. 320/768/1024/1440搜索、筛选与刷新不重叠，刷新始终可达。
2. 收起再展开保留条件，activeFilters数量准确。
3. 默认展开业务面板仍展开，跨断点不意外触发查询。

<a id="pfilterpanel"></a>
## PFilterPanel

页内筛选呈现与展开，查询值与应用/重置语义归父层。

### 接口

```ts
type Props = { open: boolean; activeCount?: number; id?: string; label: string } // activeCount=0
type Events = Record<string, never>
type Slots = { default: Slot; actions: Slot }
type Methods = { focusFirst: () => void }
```

### 视觉与状态

无外框，区域间距16，字段最小列宽180，gap12，长字段跨列。展开不以高度弹簧动画推挤整页。

| 状态 | 规则 |
| --- | --- |
| default | open按受控值，关闭不显示交互节点。 |
| hover | 不适用。 |
| focus-visible | 字段正常聚焦。 |
| pressed | 不适用。 |
| selected | activeCount用于上下文，不持有选值。 |
| disabled | 不整区禁用有效字段。 |
| readonly | 仅有此业务需求时由字段呈现。 |
| loading | 字段选项加载独立说明。 |
| invalid | 就近字段错误，保留其他条件。 |

### 交互与可访问性

region有label。关闭前若焦点在内部，由触发器控制层恢复合理焦点，关闭后无隐藏可聚焦节点。自动查询与显式应用二选一，每页清晰一致，不偷偷同时触发两次。

### 响应式与组合

宽度不足单列，日期等宽控件跨列。移动端不把简单筛选变成全屏复杂表单；特殊复杂筛选可另行明确容器。

### 示例

```vue
<PFilterPanel :open="filtersOpen" :active-count="filterCount" label="用户筛选条件">
  <UserFilterFields v-model="filters" />
</PFilterPanel>
```

### 兼容

当前预览提供 `label`、`activeCount` 和 `layout='rail'|'bar'`，默认 rail；尚未实现目标接口的受控 `open`、自定义 `id` 与公开 `focusFirst`。1024px 起默认展开，窄屏默认收起，跨断点恢复默认展开状态，字段值由父层保留。bar 作为列表顶部的全宽筛选面板，`leading` 放页签，`actions` 直接放操作按钮，默认插槽放字段；未提供字段时隐藏展开按钮和内容区。窄屏页签独占一行，筛选按钮与工具动作在下一行对齐，字段单列。组件提供具名 section、唯一内容 ID、`aria-expanded` 和 `aria-controls`，跨断点收起时先把内部焦点移回触发按钮。和 PListToolbar 组合时只设一个展开区域，避免在 actions 中嵌套完整工具栏。

### 验收

1. 收起后Tab不进入字段，焦点不丢到body。
2. 条件值不随收起或断点改变，重置范围明确。
3. 长选项、日期、错误在320px不横溢，查询只按原策略触发。

<a id="pbatchbar"></a>
## PBatchBar

对当前明确选择范围执行批量动作，不能把选择数当总任务数。

### 接口

```ts
type Props = { selectedCount: number; scope: 'page' | 'filtered' | 'all'; scopeLabel: string; loading?: boolean; clearLabel: string } // loading=false
type Events = { clear: [] }
type Slots = { actions: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

最小高44、内边距8×12，surfaceRaised、边线1；文字和动作间距12。桌面在工具栏下吸顶，手机可底部固定并为内容预留同等空间和safe-area。

| 状态 | 规则 |
| --- | --- |
| default | selectedCount>0显示数量和scopeLabel，0不显示。 |
| hover | 仅动作反馈。 |
| focus-visible | 动作和清除独立焦点。 |
| pressed | 由具体按钮防重复。 |
| selected | 明确本页/当前筛选/全部范围。 |
| disabled | 权限或任务在途按动作控制。 |
| readonly | 不适用。 |
| loading | 显示执行中，不把清除选择解释为取消任务。 |
| invalid | 部分失败保留选中与可恢复范围。 |

### 交互与可访问性

出现时不抢焦点。清除发clear，由父层更新，消失后回到选择入口或列表标题。批量进度由任务服务提供，不自行顺序化或限制业务并发。

### 响应式与组合

少量动作常显，其余轻量菜单，不能横向挤出屏幕。避让蛋黄、客服、分页和最后一条记录。每个批量动作沿用权限和确认策略。

### 示例

```vue
<PBatchBar :selected-count="selectedIds.length" scope="page" scope-label="本页账号" clear-label="取消选择" @clear="clearSelection">
  <template #actions><PButton @click="probeSelected">批量探测</PButton></template>
</PBatchBar>
```

### 兼容

规划组件。保留现有全量同时探测要求，不因UI规范加4个并发上限或额外确认。

### 验收

1. 跨页/筛选后数量和真实范围一致，无已删除ID被误操作。
2. 手机底栏不挡末条、分页或助手，横屏仍能清除。
3. 在途清除选择不声称请求取消，部分失败有结果可查。

<a id="pdetailpanel"></a>
## PDetailPanel

与列表并排的选中对象详情，窄屏可转为模态容器。

### 接口

```ts
type Props = { open: boolean; title: string; closeLabel: string; modal?: boolean; loading?: boolean } // false,false
type Events = OverlayEvents
type Slots = { default: Slot; actions: Slot }
type Methods = { focusHeading: () => void }
```

### 视觉与状态

桌面宽360–480，左边线1，内边距24；列表可用宽不足时转单区详情，手机16内边距。无内部重复卡片。

| 状态 | 规则 |
| --- | --- |
| default | 对应选中对象标题与详情。 |
| hover | 不适用。 |
| focus-visible | 标题可程序聚焦，操作各自聚焦。 |
| pressed | 不适用。 |
| selected | 选中来源行保留标识，面板不控制选中值。 |
| disabled | 不适用。 |
| readonly | 默认可读可复制。 |
| loading | 新对象使用正确占位，不短暂展示旧对象敏感数据。 |
| invalid | 详情失败独立恢复，列表仍可用。 |

### 交互与可访问性

modal=false用有名称region，不锁背景。modal=true委托Dialog基础，处理全部焦点与锁滚。切换记录时先匹配对象ID，旧响应不能覆盖新对象。若编辑草稿未保存，是否切换由业务确认。

### 响应式与组合

共享同一详情组件，不能PC和H5请求两次。跨断点转换保留对象与草稿，明确焦点去向。普通并列面板不使用Dialog阴影。

### 示例

```vue
<PDetailPanel v-model:open="selectedOpen" :title="selectedName" close-label="关闭详情" :modal="isNarrow" :loading="detailLoading">
  <PDescriptionList :items="details" />
</PDetailPanel>
```

### 兼容

规划组件，与PDrawer共用模态基础，布局选择不创建第二套关闭协议。

### 验收

1. 快速点选A/B时不显示A的迟到数据，标题与内容ID一致。
2. 转窄屏模态后背景正确不可操作，返回宽屏无残留锁。
3. 关闭恢复合理列表位置，编辑保护和复制权限保留。

<a id="psettingssection"></a>
## PSettingsSection

设置页面中一个明确保存范围，展示未保存与正在保存状态。

### 接口

```ts
type Props = { title: string; description?: string; dirty?: boolean; saving?: boolean; id?: string; layout?: 'split' | 'panel' }
type Events = Record<string, never>
type Slots = { default?: Slot<{ controlAttrs: Record<string, string | undefined> }>; aside?: Slot; actions?: Slot }
type Methods = Record<string, never>
```

### 视觉与状态

默认 `split` 使用无外框分区，桌面左说明右表单，手机上下排列。`panel` 用于独立保存的设置项，单列宽度上限 928px，桌面内边距 20px，标题旁的 `aside` 可放开关或状态，`actions` 作为分隔页脚。没有字段时不预留空行。单字段用 `v-bind="controlAttrs"` 将标题与可选说明关联到控件，多字段各用 `PFormField` 提供名称。

| 状态 | 规则 |
| --- | --- |
| default | 保存范围与配置对象明确。 |
| hover | 不适用。 |
| focus-visible | 子字段和动作独立聚焦。 |
| pressed | 不适用。 |
| selected | 不适用。 |
| disabled | 权限决定可读/可改，不能只靠样式限制。 |
| readonly | 保留当前配置与说明，保存入口不提供。 |
| loading | saving标记busy，保留输入与dirty直至成功。 |
| invalid | 字段错误和分区提交错误就近表达。 |

### 交互与可访问性

dirty是父层基于服务端快照计算，不用DOM字符串推断。保存成功后父层更新快照；失败保留草稿。离页保护由页面统一管理，多个分区不能弹多个重复确认。超级管理员等权限检查留在原层。

### 响应式与组合

窄屏字段单列，保存按钮在分区尾部或既有底部保存区，保留所有分区含义。各区独立保存与整页保存必须选择清楚，不混用误导。

### 示例

```vue
<PSettingsSection title="注册设置" :dirty="dirty" :saving="saving">
  <RegistrationFields v-model="settings" />
  <template #actions><PButton variant="primary" :disabled="!dirty" :loading="saving" @click="save">保存</PButton></template>
</PSettingsSection>
```

### 兼容

预览已导出。现有SettingsView分区和超级管理员管理tab的权限/提交接口不变，不因新布局合并原本独立事务。

### 验收

1. 修改、撤销至原值、保存成功/失败时dirty正确。
2. 多分区离开只出现一次合理提示，失败不清空草稿。
3. PC和手机保存范围一致，低权限用户无隐藏提交通道。
