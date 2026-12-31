# Vercel 参考采纳规范

**2026-12-25 · WorkspaceDateRange**：实际查看工作区 Usage 和 Logs 的快捷时间、日历和翻月。时间范围控件复用 `PDateRangePicker`，桌面采用单月、方向按钮、连续中性范围和反色端点；手机把字段和提交放在月历之前。现有接口按日期查询，保留原预设和确认流程，不照搬日志的时分输入和时区切换。详见[日期范围](../specs/selection.md#pdaterangepicker)。

**2026-12-28 · BrowserTextSelection**：Vercel Usage 深色截图中的文字拖选采用近白底、深色文字。Passion 将文字拖选与控件选中态分开：浅色主题使用浅灰底和深色字，深色主题使用近白底和深色字，均不使用品牌强调色；详见[选择规范](../specs/selection.md#浏览器文字拖选)。

## 成员记录与快捷命令

2026 年 12 月 25 日。实点 Activity 的事件详情和筛选，以及 Invoices 状态选择。记录行最小高 40px，正文 14/24，上下各 8px。展开样例高 132px，标题 14/20、500。详情操作高 32px，圆角 6px。事件筛选抽屉宽 360px。账单状态选择高 36px，正文 14/20。本站将记录应用到[成员弹窗](../specs/overlays.md#pdialog)，长内容自然增高。快捷命令采用 [PMenu](../specs/overlays.md#pmenu)，窄屏编辑保留独立底部弹窗。

## 目的

本文记录 PassionAPI 当前实际采用的 Vercel 参考细节，并把它们转换为 Passion UI 自有的规则、组件和页面模式。它是后续逐页重构的入口，不要求把 Vercel 的整站视觉复制到每个页面。

当前台账见 [reference-adoptions.json](../reference-adoptions.json)。每次从 Vercel 继续引入新的样式、组件或交互，必须先登记来源、观察结果、Passion 规则、组件映射、实现路径和验证证据，再进入页面改造。

## 采纳边界

可以采纳布局关系、信息层级、控件状态、尺寸关系、响应式方式、动效节奏和可访问性做法。PassionAPI 保留自己的品牌色盘、P 标识、中文文案、业务流程、数据口径和现有权限行为。

禁止复制 Vercel 标识、客户 Logo、客户数据、站点文案、专有源码、字体包、营销素材和任何会让用户误认为两站属于同一品牌的内容。参考页上的登录顺序只用于视觉层级。PassionAPI 继续使用已经确认的邮箱密码同屏直登与现有第三方认证流程。

## 当前已采用的模式

`AccountModelEditor` 复核 Geist Radio 的浅深主题与原生组选中行为。账号模型模式采用公共分段单选，映射行采用两项具名等宽字段、方向图标和 44px 删除，手机纵排。快捷预设复用公共按钮，领域计算与保存保持原流程。详见[账号模型配置](../account-model-selection.md#模式与逐行编辑)。

专用映射复核 Geist Input 的聚焦错误字段及 Select 的选项切换。Antigravity 的错误分别关联请求名和目标名，Compact 继续复用公开下拉框与映射行。保留本站即时校验及独立 Compact 凭据，未改变保存流程。详见[专用映射与校验](../account-model-selection.md#专用映射与校验)。

`AccessPolicyEditor` 参考团队设置 Key Issuers 的 24/32、600 主标题和 36px 主操作，以及 Security & Privacy 的 20/26、600 分区标题和 32px 次操作。按钮 14px、500、圆角 6px。本站密钥区内嵌于系统设置，采用分区层级；移动端操作目标至少 44px。参考站 Access Groups 创建及搜索不可用，本站的[权限选择网格](../specs/inputs.md#pcheckbox)和全权二次确认按自身业务设计。

`ResponsiveFormDialog` 参考 [Geist Modal](https://vercel.com/geist/modal) 的 Sticky 与 Mobile sheet with inputs。普通桌面表单 540px，窄屏全宽贴底，深色正文黑底，操作区采用相邻灰阶。保留 Passion 的关闭入口与 44px 触控目标，操作区可因触屏和安全区增高。尺寸和焦点规则见[普通表单](../specs/overlays.md#pdialog)。

`AccountConnectionTest` 沿用该弹窗框架，将公共参数控件、纯文本输出、中性进度和逐条结果组合。图片通过嵌套原生对话框预览，关闭回到原缩略图。模式与全部并发行为保持本站实现，详见[账号连接探测](../account-connection-test.md)。

`AccountWalletToken` 复用地址定义、三列统计、密码输入及中性操作区。保留无待填账号和失败重试分支，详见[钱包令牌批量填写](../account-wallet-token.md)。

`AccountScheduledTests` 实点 Geist Collapse 的 Question A，采用细分隔、展开箭头和半粗标题。计划开关与编辑删除独立于展开按钮，桌面双列表单在手机变为单列，响应和错误沿用纯文本代码块。详见[账号定时测试](../account-scheduled-tests.md)。

`AdminDataImport` 沿用已登记的 Modal 表单框架，文件字段采用原生选择器和 Passion 按钮，警告及结果分别使用公共反馈与代码块。多文件、校验和请求属于领域逻辑，未新增公共文件上传组件。详见[账号与代理数据导入](../data-import.md)。

`AccountPlatformPicker` 实点 Geist Combobox 的搜索与回车选择，长平台目录使用 `PFormField` 和 `PCombobox`。保留完整目录、厂商图标与原有平台切换函数，不从查询文字自动创建平台。手机继续使用现有可见视口定位和 44px 选项目标，详见[账号平台选择](../account-platform-picker.md)。

`AccountChoiceFields` 复核 Geist Radio 的点击、方向键与组选中状态。类别、接入模式和协议复用公共 `PRadioGroup`，保留名称下的说明、至少 44px 行目标和手机纵排。平台端点与账号类型继续由原表单管理，详见[账号选择字段](../account-choice-fields.md)。

`AccountGeminiOAuth` 继续采用 Geist Radio 的中性单选和键盘循环，复核 Collapse 的箭头展开及细分隔。使用公开控件组合授权类型、等级和高级项，保留本站能力限制。项目链接独立于选项标签，禁用原因常显，详见[Gemini 授权选择](../account-gemini-oauth.md)。

`AccountAuthorization` 参考 [Geist Textarea](https://vercel.com/geist/textarea) 的多行输入、中性焦点、说明关联及只读状态。本站授权步骤、批量输入、复制和反馈的组合见[账号授权流程](../account-authorization.md)。

`MemberActionForm` 参考团队设置 Members 的角色筛选和 Billing 的分区层级。实点菜单后按 Esc 返回原按钮；桌面菜单行 36px、文字 14px、横向内边距 8px、圆角 6px。账单分区标题 20/26、600。充值来源跨行和操作后余额固定展示是本站业务适配，不复制参考工作区的数据。

`ActionConfirmation` 参考 [Geist 危险操作确认](https://vercel.com/geist/destructive-action-modal)。使用 `PConfirmDialog` 的 480px 桌面布局和手机底部面板，标题、对象、影响说明与分隔操作栏按[浮层契约](../specs/overlays.md)组合。普通确认不代替业务已有的口令、权限或二次验证。

| 模式 | 参考来源 | Passion UI 标准 | 当前组件或页面 | 状态 |
| --- | --- | --- | --- | --- |
| `PublicHeader` | 首页 | 紧凑品牌入口、导航或菜单、右侧偏好和主要入口。桌面与手机保持同一信息顺序 | `PublicLogo`、`PublicPreferences`、`HomeView` | 已采用 |
| `PublicAnnouncement` | 首页 | 用 `PBadge` 和 `PLink` 组成单行公告，文字可换行，不能挤压主要操作 | `PBadge`、`PLink` | 已移除。首页通知按用户要求撤下，后续恢复时再复用此模式 |
| `PublicHero` | 首页 | 单一中心视觉、标题、说明和主次操作。视觉资产使用 PassionAPI 自有图形，桌面光照遵循首页动效规范 | `GatewayLight`、`PButton`、`HomeView` | 已采用 |
| `PublicProofRow` | 首页和注册页 | 信任或能力信息位于主要操作之后，窄屏可以横向滚动或转为纵向，不伪造真实客户数据 | `HomeView`、注册页预留 | 已采用 |
| `PublicFeatureSection` | 首页 | 交替内容与演示区域，首要信息靠近起始线，移动端保持内容顺序 | `HomeView` 及后续营销模块 | 已采用 |
| `AuthEntryShell` | 登录和注册 | 顶部品牌与入口、居中窄表单、右上偏好、底部协议。手机登录表单在页头与协议区之间居中，内容较高时自然扩展滚动。登录与注册保留各自业务流程 | `AuthLayout` | 已采用 |
| `AuthProviderStack` | 登录和注册 | 主操作优先，第三方方式按单列动作排列，其他方式可渐进展开，触控高度不低于 44px | `PButton`、`PInput`、`PMenu`、认证视图 | 已采用 |
| `AuthLegalFooter` | 登录和注册 | 协议链接集中放在表单后或页面底部，长文案自然换行，不能只用颜色表达链接 | `AuthLayout`、`PLink` | 已采用 |
| `EmailVerification` | 邮箱验证 | 品牌页头、无卡片居中验证内容、原生一次性验证码自动填入、六格视觉和轻量返回操作。PassionAPI 保留主题/语言偏好、可配置法律链接、重发和注册业务状态 | `AuthLayout`、`PFormField`、`PInput`、`PInlineAlert` | 已采用 |
| `ControlGroup` | Geist 与 Vercel 工作区 Usage | 同一操作组共享高度、圆角、文字基线和间距。工作区分段选择使用 raised 中性底与正文色，品牌色只强调主要操作和明确的品牌状态 | `PButton`、`PIconButton`、`PSegmentedControl` | 已采用 |
| `SurfaceField` | Geist、认证页 | 输入使用语义表面、边界、占位、悬停、聚焦和错误变量。认证页面的局部变体只能通过 `public-brand.css` 接入 | `PFormField`、`PInput` | 已采用 |
| `AccountApiCredentials` | Geist Input、Radio 与 Select | 地址和遮罩秘密使用独立标签及关联说明，自适应端点有组名，协议采用公共单选。沿用 Passion 中性边界聚焦和手机 44px 目标、16px 输入，保留端点草稿、空白秘密和原提交语义 | `PFormField`、`PInput`、`PRadioGroup`、`PSelect` | 已采用，真实写入与真机待验收 |
| `AccountProtocolRules` | Geist Select 与 Checkbox | 具名规则和独立字段、附加协议复选及关联说明。手机单列匹配字段，中性聚焦，保留协议集合、稳定键及原回退行为 | `PFormField`、`PInput`、`PSelect`、`PCheckbox`、`PButton`、`PIconButton`、`PIcon` | 已采用，真实写入、真机与跨浏览器待验收 |
| `OverlaySurface` | Geist | 菜单、气泡和弹窗负责升高层级，焦点、Esc、外部点击和主题继承由公共浮层契约处理 | `PMenu`、`PTooltip`、`PDialog` | 已采用或规划 |
| `WorkspaceList` | 工作区成员列表与自定义分组 | 页签、搜索和紧凑筛选按一条基线排列，记录身份与操作分开。非表格对象列表桌面使用横向记录行，手机复用 `PRecordCard` | `PDataTable`、`PRecordCard`、`PSearchInput`、`PSelect`、`PIconButton` | 已采用，公告、套餐和自定义分组为消费者 |
| `WorkspaceObjectEditor` | 工作区设置 | 中性字段、分区细线和清晰的底部操作。手机单列、桌面按内容两列，失败保留草稿，保存参数沿用业务层 | `PDialog`、`PFormField`、`PInput`、`PNumberInput`、`PSwitch`、`PButton` | 已采用，套餐编辑为消费者 |
| `WorkspaceSettings` | 账户及工作区设置 | 桌面主侧栏优先承载目录；未挂载侧栏目录时，1024px 以上使用 176px 左侧分区导航与右侧内容列，整体最大 1080px；窄屏横向滚动。目录只列可用分区，保持校验、权限和保存边界 | `PPageHeader`、`PSettingsSection`、`PTabs`、`SidebarSections` | 已采用，账户设置用锚点，系统设置用页签 |
| `WorkspaceShell` | Vercel 工作区 | 桌面侧栏 248px，品牌和范围入口在上，导航可独立滚动，账号入口固定在底部；顶栏 52px，24px 页面留白，紧凑 32/36px 控件和 14px 正文。语言、主题、公告图标统一 18px，桌面按钮 36px，触控按钮 44px。当前路由用中性选中底与正文色，不用品牌蓝；深色结构使用黑色画布和分层中性表面，选中项为 `#1f1f1f` 底、`#ededed` 字和 6px 圆角。品牌强调、业务状态和图表色保留 Passion 语义 token 与四套色盘。按用户提供的 Overview 截图，浅色侧栏、顶栏和主背景采用[中性画布](../themes.md) `#fafafa`，普通导航 `#4c4c4c`，当前项 `#ebeaeb` 底、`#171717` 字。输入框、表格和独立卡片使用白色，表格从第一行起交替使用画布色和白色。Team Settings 实测侧栏 `#fafafa`，链接外层 400、14/24，文字色 `#4d4d4d`，当前项 `#ebebeb` 底、`#171717` 字，桌面行高 36px。Usage 一级导航的 Deployments、Logs 和当前项 Usage 实测内层文字均为 500、14/20，本站标签使用零字距。移动端和平板以 44px 触控抽屉保留同一信息顺序 | `AppLayout`、`AppSidebar`、`SidebarSections`、`AppHeader`、`PPageHeader`、`workspace-shell.css` | 进行中 |
| `WorkspaceLogsFilters` | AI Gateway → Logs | 使用记录的桌面筛选在页签下方横向排列，随内容宽度切换一行或两行。手机默认收起，展开后长字段独占一行，短字段两列排列。详情和筛选共用整行宽度 | `PFilterPanel`、`PListToolbar`、`UsageView` | 已采用，用户使用记录消费者 |
| `SidebarSearch` | 用户提供的 Find 截图及 [Account Settings](https://vercel.com/account/settings) 点击对照 | 品牌下方 38px 入口，左右 8px，F 键帽。从原按钮连续展开至 388px 面板，50px 输入行带 Esc，48px 双行结果最多同时呈现六条，浅深主题使用渐显遮罩，结果独立淡入。仅展示已有导航，移动及桌面收起态隐藏 | `SidebarSearch`、`PSearchInput`、`PIcon` | 已采用 |
| `SidebarAccountPopover` | 用户提供的账户浮层截图 | 两行身份信息、右侧齿轮、统一文字起点和右侧图标列；保留站内实际操作，退出使用中性底部区域 | `AppSidebar`、`SidebarItemsPanel`、`Icon` | 已采用 |
| `WorkspaceObjectPicker` | 工作区 Projects 与 Usage | 同一批对象选择在桌面侧栏和手机面板使用相同的中性 active 表面、正文色与选中信息顺序；hover 使用中性反馈，键盘焦点单独可见，不把当前选择染成品牌状态 | `AvailableChannelCatalog`、`AvailableChannelPicker`、后续可复用 `PSelect` / `PCombobox` | 已采用于可用渠道目录 |
| `WorkspaceEmptyState` | Vercel 工作区 Usage | 结果区域使用中性表面、细边界与低强调线性图标；标题用正文色，说明用次级色。插画和品牌色不用于常规空结果 | `PEmptyState`、`PIcon`、`ModelRankingView` | 已采用 |
| `PublicUtilityEmptyState` | Vercel 工作区 Usage | 公开查询工具在首次输入前显示简洁的线性图标、动作说明和一行结果预告。保留公开页品牌与现有主要输入，不使用大插画 | `PEmptyState`、`KeyUsageView` | 已采用，公开密钥用量消费者 |
| `WorkspaceIdentity` | Vercel 工作区 Usage | 供应商图标和普通身份标签使用紧凑中性表面与次级字色；启用、警告、错误等真实状态继续使用语义色 | `PStatusBadge`、`PIcon`、个人资料身份绑定 | 已采用 |

## 组件映射

参考站的视觉行为不创建带有 Vercel 前缀的组件。对应关系固定为以下 Passion 入口。

| 参考职责 | Passion 组件 | 责任边界 |
| --- | --- | --- |
| 主次按钮 | `PButton` | 只处理视觉、原生按钮状态和加载，不发业务请求 |
| 图标工具动作 | `PIconButton` | 必须有可访问名称，触控命中区至少 44px |
| 字段和输入 | `PFormField` + `PInput` | 字段关联、错误与输入事件分层管理，不自动 trim 或转换值 |
| 选择和其他选项 | `PSelect`、`PCombobox`、规划中的 `PMenu` | 选择语义由父层提供，不能把业务权限写入基础组件 |
| 登录和注册外壳 | `AuthLayout`，目标模式 `AuthEntryShell` | 保留认证请求、验证码、OAuth、Passkey、二次验证和回跳行为 |
| 公开页头 | `PublicLogo`、`PublicPreferences` | 保留管理员自定义品牌、语言和主题切换 |
| 公告与标签 | `PBadge`、`PLink` | 状态和导航文字必须可读，不能只依赖颜色 |
| 工作区空结果 | `PEmptyState`、`PIcon` | 页面负责外层中性结果表面，组件提供低强调图标、标题和可选说明；有意义的操作状态仍保留语义颜色 |
| 工作区身份 | `PStatusBadge`、`PIcon` | 图标与角色信息用中性色，连接/启用/错误等状态按真实含义使用语义色 |
| 浮层 | `PTooltip`、`PDialog`、规划中的 `PMenu` | 遵循统一焦点和 Teleport 归属规则 |

## 使用记录布局

用户端 `/usage` 把日期、统计摘要和记录按阅读顺序排布，图表默认收起。筛选栏复用 `PFilterPanel` 的 bar 布局，展开和收起时结果区宽度不变。桌面表格先展示模型、密钥、分组、计费 Token、费用和时间，横向滚动仅发生在表格内部。小于 1024px 时改用记录卡，按需展开明细。Token 与费用沿用 `UsageBreakdownPanel`，手机从底部打开，缓存读取和写入分别展示。空记录只保留一个紧凑提示。

## 设计标准

### 尺寸和表面

- 控件从 `tokens.json` 取尺寸、圆角、间距、动效和中性黑白色阶。页面内不复制 Vercel 的直接色值。
- 桌面控件使用 32、36 或 40px 高度，触屏目标至少 44px。表面圆角使用 control 或 surface 变量，最大 8px。
- 静态表面以背景、边界和留白分层。阴影只用于菜单、气泡、弹窗等浮层。
- 输入和按钮使用同一列宽与文字基线。长中文和英文必须自然换行，不能通过缩小字号解决溢出。
- 工作区使用 `Passion Geist` 作为拉丁字形，中文回退到系统界面字体。导航标签、页标题和表格文字共享同一字体变量，不在页面内单独换字体。
- 应用壳的桌面侧栏固定为 248px，顶栏固定为 52px，正文桌面边距为 24px，内容最大宽度为 1600px。侧栏收缩态固定为 64px，手机使用宽度不超过视口减 32px 的抽屉。
- `HeaderToolbar` 的图标沿同一水平中线排列。沿用中性透明按钮与 6px 圆角悬停底，不增加阴影；三项操作均使用 Passion 的 `PIconButton` 和控件过渡时间。验证应比较图标与按钮的中心位置及实际悬停后的样式。
- 已有 `PPageHeader` 的页面只把站点名留在顶栏，主标题、说明和页面操作放在正文起始处。手机与平板继续沿用相同标题层级，顶栏操作不低于44px。滚动列表高度以 52px 顶栏 token 和动态视口计算，1023px 以下自然延展。

### 状态和动效

- 每个公共组件至少登记 default、hover、focus-visible、pressed、disabled、loading 或 invalid 中适用的状态。
- 2026-12-31 对照 Projects：点击 Search Projects，Tab 至 Filter and Sort Projects，再点击打开菜单。浅色边界按用户原图取样：输入 `#e8e8e8`，按钮约 `#ebebeb`；聚焦 `#959595`，贴边 3px 中性灰影。按本站要求，按钮键盘提示用中性色替代参考页蓝框，鼠标按下不描边。
- 动效使用现有 `tokens.json` 的短促过渡和统一缓动，不通过缩放控件造成布局抖动。
- `prefers-reduced-motion` 下直接显示最终状态。输入的 hover 和 focus 不改变尺寸，组合输入只由外壳绘制一次边界和灰影。
- 触屏不依赖 hover。需要展示详情时使用点按、键盘或显式入口，滚动期间不阻止页面惯性滚动。

### 响应式

- 公开页和认证页以 320、390、768、1024、1440px 验收。
- 桌面使用固定内容宽度和居中阅读列，手机使用 16px 页面边距与自然纵向滚动。
- 多个主次操作在窄屏允许纵向排列，协议、错误和长品牌名可以撑高页面。
- 不为追求视觉相似而删除必要的业务字段、错误信息、权限入口或认证步骤。

## 新参考的纳入流程

1. 先在 `reference-adoptions.json` 增加来源和观察结果，明确采纳与排除边界。
2. 在本文补充 Passion 规则和组件映射。若是可复用能力，再补 `components.md`、`specs/*.md`、`catalog.json` 和 `library.md`。
3. 更新页面迁移台账的 `sources`、`regions` 和 `evidence`，不把页面截图当作组件已完成的证据。
4. 补浅色、深色、移动端、键盘、减少动态和错误状态测试，再运行设计检查与页面专项验收。
5. 只有代码、文档、测试和证据都齐全，才能把条目标记为已采用。未实现的能力保持规划或待验收状态。
