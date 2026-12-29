# Passion UI 组件库手册

## 账号模型选择

账号模型使用 `AccountModelSelection` 领域组合。`ModelWhitelistSelector` 复用公共复选框、搜索、字段与操作，采用具名非模态浮层承载多选和独立复制。`ModelMappingBulkActions` 复用公共字段与按钮，清洗预览采用可滚动语义列表。调用方继续处理账号保存、定价和权限。

后续账号模型入口复用此组合及其[完整契约](account-model-selection.md)。通用 `PMultiSelect` 仍为规划组件，不能由本领域组合的交付推断其已实现。

`AccountModelEditor` 继续复用 `AccountModelMode` 与 `ModelMappingRow`。前者封装公共单选分段，后者组合公共字段、等宽输入和具名删除。新增、编辑与批量编辑共八处采用同一布局，增删、预设、同步及保存仍归调用方。字段 ID 随映射对象保持稳定，手机纵排与桌面并排来自同一行组件。详见[模式与逐行编辑](account-model-selection.md#模式与逐行编辑)。

Antigravity 与 Compact 的五处专用映射也复用该行。校验通过可选的 `fromError`、`toError` 关联到对应字段，输入不自行改变或清洗模型名。Compact 模式使用公开 `PSelect`，批量开关使用公开 `PCheckbox`，关闭时禁用控件且保留草稿。详见[专用映射与校验](account-model-selection.md#专用映射与校验)。

## 操作确认

直接使用 `PConfirmDialog` 控制保存、失败与关闭。需要在既有异步流程中询问一次时，应用层提供 `useActionConfirmation`，无需全局对话框或覆盖浏览器方法。危险操作默认聚焦取消；批量操作在打开前固定 ID，标题和说明使用本地化动词、对象与后果。详见[确认组件](specs/overlays.md#pconfirmdialog)。

```vue
<script setup lang="ts">
import { useActionConfirmation } from '@/composables/useActionConfirmation'
const props = defineProps<{ id: number; name: string; action: string; message: string }>()
const emit = defineEmits<{ approved: [id: number] }>()
const { ask, ActionConfirmation } = useActionConfirmation(() => props.id)
async function request() {
  const { id, name, action, message } = props
  if (await ask({ action, subject: name, message })) emit('approved', id)
}
</script>
<template>
  <slot :request="request" />
  <ActionConfirmation />
</template>
```

## 版本与适用范围

本手册描述 `0.4.0 / preview` 的实际代码。`1.3.0 / specified` 的 [逐组件规范](specs/README.md) 描述目标接口，扩展差异在 [实现差异表](implementation-gaps.md) 逐项登记。当前公共入口提供 44 个组件，另有 `useToastQueue`、`usePassionTheme` 与 `themeColors` 辅助函数。规划中的 15 个组件仍需实现。

Vercel 参考的可复用关系已经登记为 Passion 模式，详见 [Vercel 参考采纳规范](references/vercel.md)。组件库只导出 Passion 命名的组件，不导出参考站命名或品牌资产。参考页新增的细节必须先进入 [参考采纳台账](reference-adoptions.json)，再补组件契约、样板和页面迁移证据。

## 接入方式

在已安排接入的区域根元素使用 `.passion-ui`，用 `data-theme="light"` 或 `data-theme="dark"` 传递应用当前主题。样板的主题开关仅在预览生效。业务组件从 [公共入口](../../frontend/src/components/passion/index.ts) 导入。公共层接收本地化文案与显示值，由调用方处理权限、请求、保存、路由和错误。

```vue
<script setup lang="ts">
import { ref } from 'vue'
import { PButton, PFormField, PInput } from '@/components/passion'

defineProps<{ theme: 'light' | 'dark'; label: string; error?: string; submitLabel: string; busy: boolean }>()
const emit = defineEmits<{ submit: [name: string] }>()
const name = ref('')
</script>

<template>
  <form class="passion-ui" :data-theme="theme" @submit.prevent="!busy && emit('submit', name)">
    <PFormField v-slot="field" :label="label" :error="error" required>
      <PInput :id="field.controlId" v-model="name" required :aria-invalid="field.invalid" :aria-describedby="field.describedBy" />
    </PFormField>
    <PButton variant="primary" type="submit" :loading="busy">{{ submitLabel }}</PButton>
  </form>
</template>
```

## 工作区统一适配层

所有登录后的用户页和管理员页都由 `AppLayout` 提供工作区壳层。壳层会在 `main.app-shell-content` 上设置 `data-workspace-page` 和 `data-workspace-route`，并通过 `workspace-shell.css`、`workspace-components.css` 统一处理旧页面仍在使用的页面头、工具栏、卡片、表单段、表格、分页、菜单、弹窗和操作按钮。

适配层只负责视觉、尺寸、焦点轮廓、触控区域和减少动态效果。它不改变接口、权限、计费、分页参数、业务事件或错误内容。新页面优先直接使用 `components/passion` 的公共组件。旧页面迁移期间可以保留原业务 class，由适配层提供过渡，完成迁移后再移除旧 class。

工作区默认几何为桌面侧栏 248px、收缩侧栏 64px、顶部导航 52px、桌面内容边距 24px、平板边距 20px、手机边距 16px，移动抽屉最大宽度 288px。手机上的输入、按钮、图标按钮、页签和筛选控件至少保持 44px 触控高度。页面内禁止制造整页横向滚动，表格等确需横向查看的区域必须使用局部滚动容器。

适配层的自动检查位于 `frontend/src/styles/__tests__/workspaceComponents.spec.ts`，壳层几何检查位于 `frontend/src/components/layout/__tests__/workspaceShell.spec.ts` 和 `AppLayout.spec.ts`。它们只验证公共契约，不能替代真实接口、权限和逐页浏览器验收。

后台列表的公共布局由 `TablePageLayout` 和 `AdminListToolbar` 继续承接：表格容器、表头、行高、局部横向滚动、移动记录切换、筛选按钮和触控尺寸统一使用 Passion token。页面不应在业务页重新定义表格阴影、原生色值或固定像素间距；需要特殊密度时通过 `passion`、`density`、`mobileLayout` 等已登记能力表达。

## 实际导出

下表为预览版的可用接口。完整目标及将来的扩展点在 [详细规范](specs/README.md)，未导出的组件继续使用现有兼容入口，随任务补齐实现。预览组件进入真实页面前须核对该页面需要的能力、[公共交互](interaction.md) 和 [测试矩阵](test-matrix.md)。

| 入口 | 当前用法与状态 |
| --- | --- |
| `PButton`、`PIconButton`、`PIcon` | primary、secondary、ghost、danger，compact、default、comfortable 三档。loading 保留宽度并禁用。图标按钮必传 `icon` 和 `label`，默认保留原生 title；传 tooltip=false 后由外部 PTooltip 提供说明。PIcon 有 label 才作为信息图形。 |
| `PMenu` | 从公共入口导入 `PMenu` 和 `MenuItem`。在单个按钮上绑定 `v-bind="menu.triggerProps"`，用 `@select` 接收命令键。见[菜单示例](specs/overlays.md#pmenu)。 |
| `PTooltip` | 必传纯文本 content，trigger 插槽放一个单根控件，保留 ref、事件和现有 aria-describedby。默认 top、300ms 首次悬停、80ms 离开，同文档连续切换立即显示，键盘聚焦立即显示。Esc、滚动、外部按下、隐藏页面或禁用时关闭；点击行为不受阻。公开 dismiss 和 update:open。原生 Popover API 缺失时回退 title。 |
| `PFormField`、`PInput`、`PPasswordInput`、`PTextarea` | `label`、`help`、`error`、`required` 放在字段层。插槽传递 `controlId`、`describedBy`、`invalid`，由调用方绑定至实际控件。单行输入提供前后插槽和 focus、select；密码输入统一使用 `PPasswordInput`。只读与禁用使用原生属性。 |
| `PCheckbox`、`PSwitch` | 布尔 v-model，必传 label。前者支持 indeterminate、hideLabel，后者支持 loading、disabled。切换只发出值，不写远端。旧 `Toggle` 通过兼容适配复用 `PSwitch`，保留原有 v-model 事件。 |
| `PSelect`、`PSegmentedControl` | `label`、`options`、v-model，选项为 `{ value, label, disabled? }`。`PSelect` 可空、可设置 placeholder，支持键盘、禁用项和带 `option`、`selected`、`active` 状态的选项插槽；短枚举使用 `PSegmentedControl`。暂未提供多选、搜索或清空按钮。 |
| `PRadioGroup` | 标量或 null、`label`、`RadioOption[]`、横向或纵向排列。原生同名单选、单一 Tab 入口、箭头循环跳过禁用项；支持帮助、错误、静态只读与 `focus()`。字符串和数字原样传递，拒绝更新时恢复 checked。见[账号基础表单](account-editor-basics.md)。 |
| `PThemePicker` | 受控主题色盘，必传 label 和 options，mode 默认 light。四个有名称的原生 radio 带勾选，可禁用并通过 focus 定位。只发选择，不写用户接口。根容器通过 data-palette 取色，详见[主题规则](themes.md)。 |
| `PCombobox` | 必传 v-model、v-model:query、label、options、emptyLabel、loadingLabel。本地按名称筛选；filterMode=remote 时向父层发送 search，父层负责去抖和请求顺序。queryError 配合 retryLabel 发出 retry。默认只接受已知选项；allowCustom 仅在 local 模式追加带 customLabel 的明确候选项，clearable 追加带 clearLabel 的独立清空按钮。Esc 恢复已选名称。只读、禁用和字段属性落在输入上，提供 focus、select 方法。 |
| `PDescriptionList` | `items` 或默认插槽、`columns=1|2`、`labelWidth=auto|fixed`。使用 dl/dt/dd 呈现关联字段，双列在 640px 以下自动单列，长值换行；0、空文本与缺失值分开处理。 |
| `PNumberInput` | 必传 number 或 null 的 v-model。默认无上下界、不限制小数位，显式 precision 校验但不舍入。编辑保留负号与小数点，合法值发 update，失焦或 Enter 发 change，无效值发 invalid。初始化和有效性变化发 validityChange，自定义保存流程需据此禁用提交。controls 还需传 incrementLabel、decrementLabel，按钮与方向键按 step 改值，滚轮不改值。支持 label 或外部字段、locale 小数记号、focus/select，原生表单拒绝非法数值。账务高精度字符串继续使用领域控件。 |
| `PTabs` | 可用 `toolbar` 插槽在页签和面板之间放置共享筛选。 受控字符串或数字 v-model，必传 items 和 label，panel 插槽接收 value、active。默认 manual、lazy、keepAlive。支持方向键、Home、End、Enter、Space、禁用跳过和 focusTab。可指定 count 和含数量的本地化 countLabel。移除条目会销毁对应面板，非法选中值不自动替换并呈现 invalid 插槽。只管理局部内容，路由跳转仍用链接。 |
| `PDialog` | 受控 `v-model:open`，必传 `title` 与 `closeLabel`，可选 `description` 会显示在标题下并通过 `aria-describedby` 关联。默认 Esc 或关闭按钮请求关闭，`closeOnBackdrop` 显式开启。`side` 供模态侧栏用。关闭原因由 close 事件给出。 |
| `PDrawer` | 受控 `v-model:open`，可选 `id`，必传 `title` 与 `closeLabel`。默认右侧、模态、400px 宽，支持 `left`/`right`/`bottom`、`normal`/`wide`。`modal=false` 使用 complementary 语义并保持背景可操作；模态模式循环焦点、锁滚动并在关闭后回焦。关闭原因通过 close 事件给出。 |
| `PBadge`、`PStatusBadge` | 前者包裹标签内容，后者必传 label，可传 icon。tone 使用 neutral、brand、success、warning、danger、info。 |
| `PStat`、`PChartFrame` | 数值由页面格式化。0 与未知分开，传入 loading 表示忙碌。按位滚动传数值、`formatValue` 与 `animated`，只在更新时滚动用 `animated="updates"`。图表框只提供标题、单位、时间范围、错误状态和插槽。图表实例与替代读数表由调用方提供。 |
| `PPagination` | 一基受控分页。传入 page、pageSize、total、label、previousLabel、nextLabel。总数未知时传 null 和 hasNext。提供 pageSizeOptions 时显示容量，sizeLabel 和 pageLabel 可提供本地化名称。只响应 update:page 或 update:pageSize，容量变化由调用方重设到第一页。 |
| `PTable`、`PRecordCard`、`PDataTable` | 静态表必传 caption，内容使用原生表格语义。记录按 selection、identity、status、summary、details、actions 组织。数据表使用稳定 rowKey、受控三态排序、可选选择与 records/scroll 两种移动布局；records 可通过 mobileLeading、mobileSubtitle、mobileSelection 复用业务头部字段，并用 mobileDetailsOpen 控制详情初始状态。选择只作用于传入 rows。旧表格通过适配保留虚拟化。`emptyLabel` 在两端显示公共空状态，自定义 empty 插槽优先；未提供 mobile-row 时保留默认记录布局。 |
| `PDescriptionList` | `items` 或默认插槽、`columns=1|2`、`labelWidth=auto|fixed`。使用 dl/dt/dd 呈现关联字段，双列在 640px 以下自动单列，长值换行；0、空文本与缺失值分开处理。 |
| `PCodeBlock` | 必传 code 与 label，默认文本语言、不换行和允许复制。显示复制入口时须传 copyLabel；可用 wrap、lineNumbers、maxHeight 控制布局。原文复制成功发 copied，失败发 error，由调用方显示反馈。无语法高亮或远端加载，所有内容按文本转义。selectAll 只选择代码原文。scrollToEnd 显式滚动到末尾，保留键盘焦点。 |
| `PSearchInput` | 字符串 v-model，必传 clearLabel。label 或外部标签提供名称，清空后回焦。search 事件区分 input、enter、clear，输入法合成期间暂停。去抖由业务层控制。 |
| `PAvatar` | name 必传，支持 src、fallback 和 20/24/32/40/48px。decorative 默认为 true，加载失败时发出 error。fallbackStyle 默认 initials；它是通用头像，不负责 Passion 账号缺省形象。账号无上传头像时用 `DefaultUserAvatar` 显示品牌 logo。 |
| `PIllustration` | scene 必传，三档尺寸，独立语义用 label，animated 默认为 true。场景见[图像和动效](assets-motion.md)。 |
| `PEmptyState`、`PErrorState` | 空状态有 title、description、icon、illustration、compact 和 action。工作区普通空结果优先小图标与中性表面，不显示大型插画。错误状态必传 title、message，传 retryable 与 retryLabel 后可监听 retry，retrying 防止重复操作。 |
| `PInlineAlert`、`PProgress` | 行内提示支持 tone、title、urgent、actions，传 dismissible 与 dismissLabel 后可监听 dismiss。进度必传 label，支持 tone，空值和非法值表示不可测。 |
| `PSkeleton`、`PSpinner` | 骨架默认静止，支持多行、矩形和圆形。旋转图形必传 label，announce 控制是否播报。文档隐藏暂停，减少动态时静止。 |
| `PToast` | 必传 id、message、dismissLabel，可选 title、tone、action 和 duration。全站通过 `common/Toast.vue` 渲染应用队列，独立宿主可使用 `useToastQueue`。最多挂载三条，挂载后计时，悬停、聚焦或文档隐藏时暂停。 |
| `SidebarAccountPopover` | `AppSidebar` 配合 `SidebarItemsPanel`。传入过滤后的 items 和 compact；面板发出 reorder、visibility、reset、close，账户层持久化。固定只限制隐藏，不限制排序。详见[导航规范](specs/navigation.md)。 |
| `PAppShell`、`PPageHeader` | 外壳必传 navigationLabel、closeLabel。navigation 插槽取得 close，在窄屏切换页面后调用。页面头必传 title，actions 只承载该页主操作。后台列表页通过 `TablePageLayout` 的 `header` 插槽将页头放在筛选和表格之前，页头不承载次要筛选。 |
| `PFilterPanel` | 必传 `label`，可传 `activeCount`、`layout=rail/bar`，默认 rail。bar 把页签等导航放入 `leading`，工具动作直接放入 `actions`，不再嵌套完整工具栏；字段使用默认插槽。1024px 起默认展开，手机和平板默认收起，跨断点恢复默认展开状态且不清空条件。没有字段时不显示展开按钮。按钮公开 `aria-expanded` 与唯一 `aria-controls`，隐藏聚焦字段前回焦触发按钮。 |
| `PListToolbar`、`PSettingsSection` | 列表工具栏支持 `v-model:filters-open`、`filterLabel`、`activeFilters` 和搜索、筛选、操作插槽。设置段支持 title、description、dirty、saving、layout、aside、actions，单字段绑定默认插槽的 controlAttrs。 |
| `WorkspaceSettings` | `PPageHeader` 的 embedded 用于子页面。`PTabs` 以 orientation 和 listTarget 将纵向目录放入 `SidebarSections`，无宿主时回到横向。账户长页使用锚点。详见[导航规范](specs/navigation.md)。 |

## Vercel 参考模式的复用入口

| 模式 | 复用入口 | 已接入页面 | 说明 |
| --- | --- | --- | --- |
| `PublicHeader` | `PublicLogo`、`PublicPreferences`、`PIconButton` | 首页、认证入口 | 继续保留站点自定义 Logo、语言和主题行为 |
| `PublicHero` | `PButton`、`PBadge`、`PLink`、`GatewayLight` | 首页 | 只复用内容层级和动作关系，不复用参考品牌图形 |
| `AuthEntryShell` | `AuthLayout`、`PFormField`、`PInput`、`PButton` | 登录、注册 | 邮箱密码同屏直登与现有认证流程保持不变 |
| `AuthProviderStack` | `PButton`、`PIcon`、`PMenu` | 登录、注册 | 第三方方式和其他选项使用统一动作高度与可访问状态 |
| `OverlaySurface` | `PTooltip`、`PDialog`、`PDrawer`、`PMenu` | 逐页迁移 | 只在浮层使用阴影和层级，背景页面保持平面 |
| `ResponsiveFormDialog` | `PDialog`、`PFormField`、`PInput`、`PNumberInput`、`PSelect`、`PSwitch`、`PButton` | 已接入 | 窄屏底部表单、分隔操作栏；既有 `BaseDialog` 复用同一布局和 `cycleDialogFocus`。样例见用户创建、批量限制和平台限额。 |
| `MemberActionForm` | `PFormField`、`PSelect`、`PCheckbox`、`PIconButton`、`PTextarea` | 已接入 | 用户编辑、独立授权与退款共用 [字段排布及金额行](specs/overlays.md#pdialog)，使用 `.p-form-row`、`.p-form-pair`、`.p-form-divider`、`.p-amount-lines`。 |
| `AccountActionMenu` | `PMenu`、`useMenuNavigation` | 账号管理 | [账号快捷操作菜单](account-action-menu.md)复用公共键盘行为与 `menu.css`，保留账号权限及可视视口定位。 |
| `AccountTestModal` | `PFormField`、`PSelect`、`PCodeBlock`、`PProgress`、`PDialog` | 账号管理 | [账号连接探测](account-connection-test.md)共用中性表单、批量记录和嵌套预览，保留全部并发与平台请求行为。 |
| `WalletTokenFillDialog` | `PFormField`、`PInput`、`PStat`、`PInlineAlert`、`PButton` | 账号管理 | [钱包令牌批量填写](account-wallet-token.md)采用地址、统计、秘密字段及固定操作区，保留仅填空值的提交规则。 |
| `ScheduledTestsPanel` | `ScheduledTestPlanForm`、`PCombobox`、`PSwitch`、`PCodeBlock`、`PInlineAlert` | 账号管理 | [定时测试](account-scheduled-tests.md)共用新增与编辑字段，计划和结果使用细分隔列表，保留自动恢复、失败重试及删除确认。 |
| `DataImportFileField` | `PButton`、`PIcon`、原生文件输入 | 账号与代理管理 | [数据导入](data-import.md)共用文件字段和响应式弹窗，保留各自解析、请求及部分结果，公共 `PFileUpload` 仍为规划。 |
| `AccountBasicFields`、`AnthropicCacheTTLField` | `PFormField`、`PInput`、`PTextarea`、`PRadioGroup` | 创建及编辑账号 | [账号基础表单](account-editor-basics.md)共享名称、备注和缓存选择；保留上游同步入口、Grok 可选名称及客户时长优先规则。其他平台配置继续逐项迁移。 |
| `AccountPlatformPicker` 模式 | `PFormField`、`PCombobox` | 创建账号 | [账号平台选择](account-platform-picker.md)收纳完整长目录，查询与选中分离。动态清单和切换后的业务默认值仍由账号表单管理。 |
| `AccountChoiceFields` 模式 | `PRadioGroup`、`PButton`、`PIcon`、`PInlineAlert` | 创建账号 | [账号选择字段](account-choice-fields.md)统一类别、供应商模式与 API 协议。保留原始值、说明、动态目录和默认端点，桌面换行、手机纵排。 |
| `GeminiOAuthFields` | `PRadioGroup`、`PSelect`、`PFormField`、`PBadge`、`PButton`、`PInlineAlert` | 创建 Gemini 账号 | [Gemini 授权选择](account-gemini-oauth.md)保留授权类型、独立等级与能力限制，项目链接位于单选标签之外，禁用原因支持触屏读取。 |
| `OAuthAuthorizationFlow`、`OAuthCredentialInput`、`AccountReauthorizationDialog` | `PRadioGroup`、`PFormField`、`PInput`、`PTextarea`、`PBadge`、`PButton`、`PIconButton`、`PIcon`、`PInlineAlert` | 新建和重新授权 | [账号授权流程](account-authorization.md)复用只读链接、标签、帮助和批量输入，授权参数由父组件处理。 |
| `MemberRecordList` | `PMenu`、`PCombobox`、`PSelect`、`PPagination` | 已接入 | [记录行与分组](specs/overlays.md#pdialog)统一使用 `.p-record-list` 与 `.p-record-row`。用户信息复用 `UserDialogIdentity`，分组说明复用 `UserKeyGroupOption`。 |
| `AccessPolicyEditor` | `PSettingsSection`、`PCheckbox`、`PSearchInput`、`PStatusBadge` | 已接入 | [权限选择网格](specs/inputs.md#pcheckbox)使用 `.p-choice-grid` 与 `description` 插槽。领域组件 `AccessKeyChoices` 只增删当前值，`AdminKeySecret` 只负责展示、复制和关闭，二者不持久化密钥。 |
| `WorkspaceObjectPicker` | `PSearchInput`、`PCombobox`、`PIconButton` | 可用渠道、模型目录 | 桌面列表与移动选择面板共享中性选中面；悬停、焦点和选中状态分开表达 |
| `WorkspaceEmptyState` | `PEmptyState`、`PIcon` | 模型排行、目录和统计空结果 | 使用小型线性图标和中性表面，不使用大插画或装饰背景 |
| `PublicUtilityEmptyState` | `PEmptyState`、`PIcon` | 公开查询页的初次访问和等待输入状态 | 保留公开页的品牌控件；用短标题说明下一步，并预告查询后会出现的结果，不增加额外主要操作 |
| `WorkspaceIdentity` | `PStatusBadge`、`PIcon` | 个人资料身份绑定 | 提供方图标和普通身份文案保持中性，真实状态保留语义色 |

## 领域适配控件

`SupportToolbar` 作为[蛋黄侧边工具栏](support-toolbar.md)领域模式复用 PIcon、PTooltip、PIconButton 和 PButton。`FloatingSupport` 管理固定位置、客服与试吃切换、可见视口及会话隔离，`SupportPanel` 保留请求和到账状态。新页面沿用 SessionOverlays 的挂载条件，不再各自添加游走或临时停靠规则。

`PDateRangePicker` 以 `{ start, end } | null` 为受控值，传入 `timezone`、`label`、本地化文案和可选 `presets`、`min`、`max`。日历可跨月反向选择，快捷范围和手填日期都需应用才提交。`open` 刷新日期边界，`apply` 同时提供范围和预设标识，`clear` 显式清空。两端仪表盘、使用记录与管理排行通过 `common/DateRangePicker.vue` 保持原事件，禁止清空。样板位于「表单与反馈 → 日期范围」。

`IpGeoCell` 与 `IpGeoBatchToolbar` 保留在原有 `common` 目录，属于带业务数据的适配控件，不增加公共基础组件数量。传入 `passion` 后使用公共按钮、图标按钮、加载状态与语义变量，未传时保留原外观。用量记录、用户错误列表和运维错误列表按当前页面的外观选择显式传入。

单条查询保留加载、失败重试、地区详情和数据来源，展开按钮通过 `aria-controls` 关联详情。地区文字允许换行，PC 限定单元格宽度，H5 保留至少 44px 操作目标。操作不会触发父记录的详情入口。批量查询对地址去重，查询中和没有待查地址时不再次派发，失败交给页面提示，卸载后不发出迟到的反馈。地址仍仅发往现有鉴权查询接口的请求体，不拼入外部链接或持久化到浏览器。

## 实例和验收

运行 `node frontend/passion-preview/build.mjs`，查看本地单文件。实现示例在 [样板](../../frontend/passion-preview/PreviewApp.vue) 与 [趋势图](../../frontend/passion-preview/TrafficTrend.vue)。桌面与移动端分别演示表格和记录卡片。导航按同一组入口切换。独立表单采用中文合成内容，接入真实页面时由调用方提供完整国际化文案。

| 验收路径 | 关注点 |
| --- | --- |
| 调用概览 → 时间段 → 逐时读数 | 时间与读数同步，主题变化重绘色板，图表有替代数据 |
| 渠道列表 → 筛选 → 限流 → 清空条件 | 条件数、键盘选项、无结果、恢复完整列表 |
| 渠道详情 → Esc / 完成 | 长模型名、上游余额、回焦与背景滚动 |
| 表单与反馈 → 清空名称 → 保存 → 修正 | 字段错误关联、校验、输入保留、按钮状态 |
| 表单与反馈 → 模型目录与页签 | 中文输入法、空结果、明确选择、取消恢复；键盘移焦、激活和面板草稿保留 |
| 表单与反馈 → 数值设置 | 空值、零、小数暂态、范围错误、命名步进按钮、只读与禁用、父层更新 |
| 表单与反馈 → 操作提示 | 悬停延迟、连续切换、焦点、Esc、边缘翻转、滚动关闭、纯文字与主题继承 |
| 颜色与排版 → 切主题 → 组件目录 | 色板和样式同源，搜索能区分已实现与规划 |
| [插画与动效](../../frontend/passion-preview/FeedbackGallery.vue) → 连接中断 → 重新连接 | 逐场景重播、静态缩略图、加载状态、单次重试、通知去重和回焦 |

在 `frontend` 运行 `pnpm exec vitest run src/components/passion`、`pnpm exec vue-tsc --noEmit -p passion-preview/tsconfig.json`、`pnpm typecheck`。根目录运行 `node docs/design/tools/check.mjs` 验证注册、样式生成、颜色、链接和组件契约。浏览器和真机验收须另行核对，尤其关注 iOS 软键盘、旧 WebView 的 dialog 与 Popover 支持、读屏、跨主题浮层及业务权限。

可复用的浏览器脚本为 `frontend/passion-preview/check.py`。使用本机已有 Python Playwright 与 Chrome，不自动安装依赖。先构建预览，再从根目录运行以下命令。`--chrome` 和 `--html` 可指定已安装浏览器与预览文件，缺少运行环境时记录未执行。

```bash
python3 frontend/passion-preview/check.py --screenshots /tmp/passion-ui-validation
```

检查 320、390、768、1024、1440px 下的浅深主题、图表像素、筛选、表单、弹窗焦点循环、目录展开及中文用途搜索。触摸使用浏览器仿真，不能代替真机。脚本只打开本地预览，并检查没有外部 HTTP 请求。[本版验收记录](verification.md) 说明实际执行范围。
