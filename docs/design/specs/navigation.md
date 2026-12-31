# 导航与分页详细规范

路由导航采用真实链接。局部面板切换采用 tabs/radio 模式，二者的语义与历史行为分别保留。

## 工作区侧栏与顶部导航

- 主导航外层链接和侧栏内的分区目录共用 `--workspace-nav-font`（常规 400，14px/24px）。一级菜单实际文字 `.sidebar-label` 为 500、14px/20px，字距 0，悬停和选中都不改变字重。拉丁字形用 Passion Geist，中文用系统字体。桌面单行高 36px，移动抽屉点击区至少 44px，图标 16px，图文间距 8px，圆角 6px。分组标题使用 500、12px/16px。
- 浅色顶栏、桌面侧栏、移动抽屉与账户区共用[工作区中性画布](../themes.md) `#fafafa`。分隔线 `#e9e9e9`，普通导航文字、图标与分组标题 `#4c4c4c`。悬停底 `#f2f2f2`，当前项底 `#ebeaeb`，两者文字 `#171717`。当前项悬停时保留选中底色。深色沿用原次级字色、`#1f1f1f` 选中底和 `#ededed` 选中字色。
- 桌面侧栏的收起/展开只由顶部导航最左侧图标控制；分组内部的折叠按钮只负责展开对应的子导航。
- 侧栏顶部显示品牌图标、站点名称与版本徽标。站点名称在窄侧栏中允许省略，不挤压版本徽标。
- 顶部导航不重复显示站点品牌名称。最左侧放侧栏控制和必要的页面上下文，右侧从左至右为只读余额、语言、浅深主题、公告。余额与三个等距操作之间用 1px × 16px 的中性细线分隔，宽度小于 390px 或余额未挂载时不显示分隔线。页面标题仍按页面头规则处理，内容区已提供页面头时避免重复展示。
- 工作区页面的路由标题由顶部导航承载时，正文不要再放同名标题、描述或仅用于标题的分隔线。需要页面专属操作时保留正文工具栏，内容列从导航或第一组内容开始，并与其余页面列对齐。
- 顶栏语言、主题和公告统一用 `PIconButton`。图标（桌面 18px，宽度小于 768px 时 16px）在按钮内水平、垂直居中，三个图标的中心与工具栏中线重合；桌面按钮为 36px，触控按钮至少 44px。默认透明、次级文字色，悬停使用 `--p-color-hover`、正文色和 6px 圆角，不增加描边或阴影，键盘聚焦保留轮廓。未读点独立定位，不参与布局或拦截点击。
- 语言入口和首页 `PublicPreferences` 共同使用 `globe` 图标。工作区保留语言菜单、当前语言勾选和切换后刷新，按钮名称显示可选的另一种语言。
- 公告入口打开右侧抽屉，桌面贴近视口右边缘，窄屏铺满宽度。列表和详情共用一个 `h2`，分别显示“公告”和具体公告标题，抽屉通过 `aria-labelledby` 引用它，不加重复眉题。保留未读摘要、详情日期及已读状态。Esc 从详情返回原列表项，再按一次关闭抽屉并回焦铃铛，支持外部点击关闭和减少动态效果。
- 顶栏 `HeaderBalance` 复用钱包入口的 `creditCard` 线性图标和 [PStat](data.md#pstat)，不使用按钮底色、边框、阴影或点击事件。余额标签供悬停及读屏使用。金额自动更新，不放今日用量和手动刷新，侧栏和账户浮层不重复展示。宽度小于 768px 时标题靠左，优先为右侧金额和操作留出空间。
- 用户身份不占用顶部导航。账户触发器固定在侧栏底部，一级浮层组合资料和常用链接，侧栏入口配置使用独立二级面板。
- 仅桌面（宽度 ≥ 1024px）展开的侧栏在品牌下方提供 [SidebarSearch](../components.md)。点击或按单键 F 打开原位浮层，输入时、组合键、输入法组合期间和其他模态打开时不触发。按当前语言菜单名或路径筛选用户可见的入口，不从全量路由补项；结果保留菜单图标和所属分组，父项命中展示子项，纯展开项不跳转。上下键切换，Enter 打开，Esc 或点击外部关闭。侧栏收起、移动抽屉不挂载入口或快捷键，不占位。
- 搜索打开时以触发器当前边界为起点，保持输入行中心稳定，向右、向下展开。键盘和鼠标走同一过渡，首帧可输入；筛选不重播，Esc 直接释放焦点。见[搜索动效](../assets-motion.md)。
- 用户导航按工作台、模型服务、资金账户和账户服务分组，空分组自动隐藏。设置页通过 `provideWorkspaceSections` 注册专属目录，桌面展开时由 `SidebarSections` 承载，返回键切回主菜单；侧栏收起和移动端改用内容区的横向导航，保留表单草稿。
- 业务页可以隐藏侧栏入口而保留原路由、权限校验和业务行为。移除“余额兑换码”侧栏项不代表删除 `/balance-transfer` 页面。
- 移动端菜单按钮仍打开侧栏抽屉，抽屉遮罩和关闭行为不变。

## 工作区账户浮层

- 侧栏底部用户触发器打开账户浮层。顶部整行跳转个人资料（`/settings`），首行姓名（14px、中等字重）及角色（12px、次要色），次行邮箱（13px），右侧齿轮。长姓名、邮箱截断，不挤压角色或图标。
- 两层均使用具名 `dialog`。一级宽度上限 288px，移动端限制在抽屉内容宽度内。左右文字起点 14px，桌面行高 36px、触控至少 44px，图标统一 18px 右对齐。退出使用中性色，独立于常用操作。点击“侧边栏入口”或按右方向键打开 `SidebarItemsPanel`，桌面向右相隔 10px、底部对齐，列表独立滚动；小于 640px 原位覆盖，保留返回按钮。
- 入口面板按侧栏相同分类展示。右侧眼睛按钮公开 `aria-pressed`，固定项使用文字与锁图标。面板只控制显隐，不提供拖拽或顺序按钮。恢复默认只清除当前账号的显隐偏好，不修改站点配置。
- 先执行权限和功能过滤，再应用站点管理员配置的入口顺序，最后应用当前账号的本地 `passion-sidebar-visibility` 显隐偏好。用户不能在入口面板中重排项目；新入口按站点配置顺序出现，不从本地配置补造路由。
- 触发器公开 `aria-haspopup="dialog"` 和 `aria-expanded`。打开时焦点移到浮层容器，Esc 关闭并恢复到触发器。外部点击和导航操作关闭浮层，不抢夺新目标的焦点。
- 桌面浮层锚定在侧栏底部，窄侧栏时向内侧展开。移动抽屉中仍锚定底部，受视口高度限制并在浮层内部滚动，不遮断抽屉关闭路径。
- 两层共用中性 raised 表面、细边框、12px 浮层圆角和轻量阴影；内部操作使用 6px 圆角。动效短促并遵守减少动态设置。

### 侧栏底部账户行

- 桌面内容行高 44px，外层上下各留 6px，保持与侧栏同色。窄屏保持至少 44px 行高，并尊重底部安全区。
- 账户行头像 20px，浮层内不重复头像。有自定义头像时使用 `PAvatar`，未设置时用 `DefaultUserAvatar` 展示与品牌位一致的单色标志。
- 头像和用户名间隔 8px。用户名 14px、常规字重、20px 行高，单行省略，完整姓名通过按钮名称提供。邮箱与角色在账户浮层显示。
- 更多和公告的圆形轮廓均为 24px，桌面间距 8px。头像、用户名和更多合用一个按钮，悬停时只突出更多图标。铃铛独立打开公告抽屉，关闭后回到实际触发按钮。收起侧栏仅保留可操作头像。

<a id="ptabs"></a>
## PTabs

同一上下文内的内容面板切换，不直接承担路由导航。

### 接口

```ts
type Tab = { value: Value; label: string; disabled?: boolean; count?: number; countLabel?: string }
type Props = { modelValue: Value; items: Tab[]; label: string; activation?: 'manual' | 'automatic'; lazy?: boolean; keepAlive?: boolean; orientation?: 'horizontal' | 'vertical'; listTarget?: HTMLElement | null }
type Events = { 'update:modelValue': [value: Value] }
type Slots = { panel: Slot<{ value: Value; active: boolean }>; toolbar?: Slot; invalid?: Slot }
type Methods = { focusTab: (value: Value) => void }
```

automatic 仅允许面板立即可用，不引入明显加载延迟。计数缺失时不显示假 0，接口输入的未知计数先由领域适配为 undefined。业务可用 countLabel 提供含数量的本地化说明，读屏时替代裸数字，避免重复朗读。

### 视觉与状态

标签 14/22 字重 500，行高最小 40/触控44，项间距 20，选中下线 2。默认无整条胶囊背景，底部一条细分隔。

| 状态 | 规则 |
| --- | --- |
| default | 当前选中面板可见，其他隐藏。 |
| hover | 文字加强，无面板自动切换。 |
| focus-visible | 当前焦点 tab 外环，与选中下线不同。 |
| pressed | manual 时 Enter/Space 激活。 |
| selected | aria-selected=true，与面板 ID 关联。 |
| disabled | 不激活，方向键跳过。 |
| readonly | 不适用。 |
| loading | 面板区域加载，不锁整个 tablist。 |
| invalid | 当前值不存在时显式告警，由父层选择回退，不偷偷切换。 |

### 交互与可访问性

toolbar 插槽用于多个页签共享的筛选栏，位于 tablist 与内容面板之间，不属于任一 tabpanel；页签切换不会重挂共享筛选栏。

tablist/tab/tabpanel 成对关联，roving tabindex。默认 horizontal 用左右键，vertical 用上下键，两种方向均支持 Home/End。默认 manual 不随焦点发 update。激活后焦点仍在 tab。默认 lazy 首次激活挂载，keepAlive=true 保留已访问状态，关闭 keepAlive 必须说明会失去草稿。

### 响应式与组合

`listTarget` 只移动 tablist，面板与工具栏留在原位。桌面（≥1024px）目录可用时传入宿主并设 vertical，采用侧栏选中底色；无宿主时恢复 horizontal。窄屏单行局部横向滚动，当前 tab 滚入可见，页面本身不横溢。路由型页签使用 PLink 和 aria-current，不套 role=tab。

### 示例

```vue
<PTabs v-model="activeTab" :items="tabs" label="设置分类">
  <template #panel="tab"><SettingsPanel :section="tab.value" /></template>
</PTabs>
```

### 兼容

0.4.0 预览已导出。原紧凑管理页签保留名称和权限，移除条目会卸载对应面板。未知或禁用值不自动选择其他项，根节点与 tablist 标注 invalid，由调用方在 invalid 插槽给出本地化说明。keepAlive=false 时仅挂载当前面板，优先于 lazy=false。隐藏页签不留下可激活的私有面板。

### 验收

1. manual 模式方向键不发查询，Enter 才切换一次。
2. 回到已访问面板草稿保留，懒加载不会重复挂同一面板。
3. 手机长标签和键盘可定位当前项，禁用项不被激活。

<a id="psegmentedcontrol"></a>
## PSegmentedControl

用户工作区的短分区导航可显式使用 `p-mobile-section-nav`。768px 以下由 `PSegmentedControl` 的原生单选项或设置页的锚点占满一行，各项等宽，长文本可换行，最小触控目标 44px，文字 13/20、500。选中项用 2px 正文色下划线，底部为细分隔线，不使用滚动容器、负外边距或选中底色。该样式仅用于能完整排下的短标签；普通筛选维持下方默认规则。

少量互斥模式，如时段或视图，不承担多级导航。

### 接口

```ts
type Props = { modelValue: Value; options: Choice[]; label: string; disabled?: boolean; size?: Size } // false,default
type Events = { 'update:modelValue': [value: Value] }
type Slots = Record<string, never>
type Methods = FocusMethods
```

### 视觉与状态

组圆角 6，内边距 2，单项高 32/36/40，触控44。底色 surfaceMuted，选中 surface raised，无阴影滑块或滑动动画。工作区模式切换使用中性正文色；公开页等其他上下文保留其既有品牌语义。工作区页面内的同类分段页签使用同一中性字色和表面层级，选中项不使用品牌蓝底、蓝色文字或加粗字重。

手机工作区采用 32px 细框、4px 内边距和 22px 中性选中底，浅色用 surface、深色用 surfaceMuted，标签 13px/20px、字重 500。触控高度至少 44px，上下预留 6px；长标签换行时整组等高增长。互斥值使用 PSegmentedControl；已有按钮组可通过 p-segment-buttons 复用外观，按钮保留 aria-pressed，文字用 span 承载选中底。

| 状态 | 规则 |
| --- | --- |
| default | 当前模式可见，不隐含第一项默认。 |
| hover | 未选项 hover 反馈。 |
| focus-visible | 当前 radio 外环。 |
| pressed | 不挤压整组宽度。 |
| selected | radio checked 与选中表面。 |
| disabled | 组或单项禁用。 |
| readonly | 不适用，使用静态当前模式。 |
| loading | 不适用，结果区域忙碌。 |
| invalid | 值不在 options 中由父层处理，不能自动替换。 |

### 交互与可访问性

radiogroup，原生同名 radio 或完整单选模式。方向键移动并选中，Space 激活，Tab 只进入一个可用项。只发值，不自行改时间范围或请求。

### 响应式与组合

以实际文案宽度决定能否并排，空间不足换为单选列表或选择器，使用同一个 model。不能省略文案只留“1/2/3”。

### 示例

```vue
<PSegmentedControl v-model="hours" :options="hourOptions" label="统计时段" />
```

### 兼容

预览已导出。保持原值类型，当前尚无公开 size 属性，三档尺寸属于目标扩展，接入前补实现与测试。

### 验收

1. 两项时段切换图表与明细同源，不重复触发选择。
2. disabled 不激活，当前项重按不发无意义更新。
3. 英文膨胀和 320px 保持完整文字与44px触控，无滑块遮字。

<a id="pthemepicker"></a>
## PThemePicker

从有名称的预设中选择主题色，浅深模式由外部独立控制。

### 接口

```ts
type Props = { modelValue: ThemePalette; options: readonly { value: ThemePalette; label: string }[]; label: string; mode?: ThemeMode; disabled?: boolean } // light,false
type Events = { 'update:modelValue': [value: ThemePalette] }
type Slots = Record<string, never>
type Methods = FocusMethods
```

### 视觉与状态

原生 fieldset 和 legend，四列色盘，每项至少44宽、64高。24px圆色色样，当前项带勾选与文字下划线，色样根据 mode 取对应强调与反色文字。没有可见图标抖动或滑块。

| 状态 | 规则 |
| --- | --- |
| default | 明确展示传入的当前值，不在控件内读取偏好。 |
| hover | 只有目标项出现轻微中性底色。 |
| focus-visible | 色样外显示2px焦点环，与勾选区分。 |
| pressed | 选中目标，只发一次update。 |
| selected | 原生radio checked、勾选、文字同时表示。 |
| disabled | fieldset禁用，方向键与指针均不更改值。 |
| readonly | 不适用，展示当前主题文字。 |
| loading | 不适用，主题切换不需要网络。 |
| invalid | 无效值不伪造选中项，由父层规范化偏好。 |

### 交互与可访问性

同一实例的radio共享useId生成的name，同一应用内不同实例不串组。Tab进入当前项，方向键移动并选择，Space选择。legend为组名，每个选项有完整可访问名称。focus定位当前可用项，没有当前值则定位首个可用项。重复选中不再发事件。

### 响应式与组合

可放在PC侧栏或H5导航抽屉，容器至少182px。320px页面保持44px触控和完整名称，不压缩文字。只控制palette，配合usePassionTheme及根容器两项属性，不改业务请求和表单状态。相关存储边界见[主题规则](../themes.md)。

### 示例

```vue
<PThemePicker v-model="palette" :mode="mode" :options="palettes" label="主题色" />
```

### 兼容

0.4.0预览已导出。当前四个合法值固定为blue、teal、coral、graphite。标签由调用方本地化。现有全局主题入口尚未替换，没有自定义HEX输入或云端同步。

### 验收

1. 逐个点击和键盘选择四套色盘，当前项、事件与根变量一致，焦点稳定。
2. 同应用两实例不串组，disabled不发update，重复激活当前值不发update。
3. light和dark的色样跟随各自值，320px无溢出，所有选项都有44px触控宽度。

<a id="pbreadcrumbs"></a>
## PBreadcrumbs

展示当前对象的层级与返回路径，避免重复主导航。

### 接口

```ts
type Crumb = { key: Key; label: string; to?: string; href?: string }
type Props = { items: Crumb[]; label: string; collapseMiddle?: boolean } // true
type Events = Record<string, never>
type Slots = Record<string, never>
type Methods = Record<string, never>
```

### 视觉与状态

字号13/20，项间隔8，分隔图形16；当前项 text，祖先 textSecondary，hover brand。置于 H1 上方，间距8。

| 状态 | 规则 |
| --- | --- |
| default | 有序层级，最后一项为当前。 |
| hover | 链接下划线，不改变当前项。 |
| focus-visible | 每个链接可聚焦。 |
| pressed | 原生导航。 |
| selected | 最后一项 aria-current=page。 |
| disabled | 不支持假禁用链接，无权限路径不传。 |
| readonly | 当前项普通文本。 |
| loading | 不适用，已知上层路径保留。 |
| invalid | 空 items 不渲染无意义导航。 |

### 交互与可访问性

nav 有 label，ol/li，分隔符 aria-hidden。中间折叠使用明确命名 PMenu，不丢路径。当前项默认不可点击，不添加重复标签名。

### 响应式与组合

手机保留首层和当前层，其余折叠菜单；当前长名最多两行并有完整详情入口。普通一级列表无需硬加面包屑。

### 示例

```vue
<PBreadcrumbs :items="accountPath" label="当前位置" />
```

### 兼容

规划组件。保留 URL、返回条件与权限，不能通过面包屑暴露无权访问对象名称。

### 验收

1. 路径顺序和当前位置可读，中键打开祖先链接正常。
2. 手机折叠项可键盘/触摸访问，长名称无整页溢出。
3. 空路径不占空间，无权限名称不会进入 DOM。

<a id="ppagination"></a>
## PPagination

受控服务端/本地分页状态，不负责抓取数据。

### 接口

```ts
type Props = {
  page: number; pageSize: number; total: number | null
  pageSizeOptions?: number[]; loading?: boolean
  hasNext?: boolean; label: string; previousLabel: string; nextLabel: string
  sizeLabel?: string; mobileSummary?: string; pageLabel?: (page: number) => string
}
type Events = { 'update:page': [page: number]; 'update:pageSize': [size: number] }
type Slots = Record<string, never>
type Methods = Record<string, never>
```

一基页码，pageSize>0。total=null 表示未知总数，需要明确 hasNext，不能推断最后页。pageSizeOptions 不传不显示切换器。

### 视觉与状态

桌面左范围/总数、右翻页和页容量，最小高44。手机上下页图标与“第N页”常显，其余按宽度换行，不压成微小数字。

已知总数的列表可传入本地化的 `mobileSummary` 启用紧凑手机布局。小于 768px 时，左侧显示总条数，右侧为无框容量选择与前后翻页，当前页 / 总页数为只读文本。容器不超过 310px 时收起容量前缀，保留无障碍名称、范围播报和 44px 触控区。兼容入口 `Pagination` 在 `passion` 模式下默认启用，可用 `:compact-mobile="false"` 关闭。跳页和仅有总数下界的列表保留原行为。

| 状态 | 规则 |
| --- | --- |
| default | 当前范围、页码和总数不互相矛盾。 |
| hover | 页按钮 hover。 |
| focus-visible | 翻页与容量选择独立焦点。 |
| pressed | 一次请求一个页码。 |
| selected | 当前页 aria-current=page。 |
| disabled | 首/末页对应按钮原生禁用。 |
| readonly | 不适用。 |
| loading | 保留当前读数，阻止重复同页切换。 |
| invalid | 非法 page/size 由父层修正，不隐式发网络请求。 |

### 交互与可访问性

nav 有 label，按钮含目标页名称。改容量仅发 update:pageSize，父层同步把 page 重设1并发一次请求。删除最后一行后父层决定合法回退页。页变化后保留合理焦点，不无条件 scrollTo 顶部。

### 响应式与组合

局部分页不固定盖住最后行。保留原服务端容量选项，无新增全量加载。用户已明确要求不分页的分组统计不添加分页。

### 示例

```vue
<PPagination v-model:page="page" v-model:page-size="pageSize" :total="total" :page-size-options="allowedSizes" label="账号分页" previous-label="上一页" next-label="下一页" />
```

### 兼容

预览已实现。旧 Pagination 传 passion 时接入，保留每页条数偏好。开启 showJump 仍使用旧界面。容量变化只向上发送一次，父层负责重置页码。

### 验收

1. total=0、恰好一页和删除末行后的页码均正确。
2. 容量变更只请求一次，未知总数不显示编造的末页。
3. 手机44px目标、键盘当前位置和加载防重复都通过。
