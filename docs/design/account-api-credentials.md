# 账号 API 凭据

`AccountApiCredentials` 复用公开 `PFormField`、`PInput`、`PRadioGroup` 与 `PSelect`，覆盖账号创建和编辑的基础地址、分协议端点、API Key、钱包访问令牌以及相关协议选择。它是领域表单组合，不新增公共基础组件导出。

## 结构和视觉

每个输入都有独立标签，说明通过 `aria-describedby` 关联。自适应端点使用具名 `fieldset` 和 `legend`，端点本身仍有独立标签，回退说明关联到整组。字段使用公共中性表面、细边界与焦点边界，不增加外扩光圈。

图像协议、供应商模式和 API 协议采用公共单选组。桌面横向可换行，小于 640px 纵向排列，选择目标至少 44px。Gemini 官方 API Key 的等级使用公共下拉框，继续根据原基础地址条件显示。

密码输入保持遮罩和等宽字形。手机输入字号至少 16px，长标签及说明自然换行。表单分隔使用语义边框与间距，浅深色沿用同一结构，不为平台设置彩色大底。

## 数据与交互边界

| 区域 | 保留行为 |
| --- | --- |
| 地址 | 字符串原样绑定，沿用平台预设、模式切换和自适应回退规则 |
| 创建密钥 | 原必填约束与凭据构建，UI 不发起账号创建 |
| 编辑秘密 | API Key 和钱包令牌初始化为空，空白保留已存值，继续屏蔽自动填充与密码管理器写入 |
| 图像协议 | 原值 `openai` 与 `novelai`，切换保留名称和密钥草稿 |
| 模式与协议 | 使用原 profile 和枚举，保留 watcher、定制端点、模型分流和提交校验 |
| Gemini 等级 | 原值、默认值、显示条件与提交参数保持不变 |

单选使用原生方向键和单一 Tab 入口。下拉框沿用公共浮层的定位、Esc 和回焦规则。选择控件不提交表单，取消和 Esc 沿用父弹窗的焦点恢复。

### Antigravity 凭据

`AntigravityCredentialFields.vue` 是创建、OAuth 编辑与历史 upstream 类型编辑共用的领域组件，复用公开 `PRadioGroup`、`PFormField`、`PInput` 与 `PSwitch`。创建类型使用中性单选，保留 `oauth` 与 `upstream` 原值及父层将 upstream 创建为 `apikey` 的规则。编辑不开放类型切换。现在的 `apikey` 编辑继续使用已有通用凭据区。

OAuth 的可选 Project ID 与上游地址、密码输入均有独立标签和关联说明。每个实例生成独立 ID。创建保留地址与密钥必填，编辑密钥为空、留空保留旧值。密码字段禁用自动填充和密码管理器接管。类型切换保留父层的独立原始草稿，清洗与凭据构建仍在原提交函数中进行。UI 不自行探测或保存。

自动探测开关位于说明右侧，标签与说明占剩余宽度，长文案自然换行。小于 640px 的类型组纵排。输入沿用公共单一中性边框，密码与项目标识使用等宽字形，不设置平台彩色面板。

### Vertex 凭据

`VertexCredentialFields.vue` 共用于 Gemini 与 Anthropic 的创建和编辑。Gemini 创建可选择 Service Account JSON 或 API Key，Anthropic 继续只接受 JSON，编辑不开放认证类型切换。认证单选、秘密、项目和地区使用公开字段组件，每个实例生成独立标签和说明 ID。

创建密钥必填，编辑密钥初始化为空且留空保留原值。JSON 的项目 ID 只读，由父层解析文件后填入。API Key 的项目 ID 可选，留空隐藏地区并沿用 Express mode。原地区顺序与值保留，公共 `PSelect` 通过 `Option.group` 展示 Common、United States、Europe 和 Asia Pacific 四组，标题不参与方向键导航。字段在 640px 以下纵排，以上分为等宽两列。

JSON 上传区使用中性虚线边界与具名选择按钮，继续使用原文件选择、拖放、解析和错误处理函数。加载后只显示可换行的项目 ID 与 Client Email，以状态区报告结果，不渲染私钥或原始 JSON。认证模式切换继续由父层清空原有字段，不改为保留秘密草稿。创建和编辑的地区校验、清洗及提交参数仍由原函数处理。

### Bedrock 凭据

`BedrockCredentialFields.vue` 共用于创建和编辑，复用公开单选、输入、分组选择与复选控件。创建保留 SigV4 和 API Key 两种认证，切换保留各自的原始草稿。编辑不开放认证切换，秘密初始化为空，留空仍由父层保留原值。

SigV4 创建要求 Access Key ID 和 Secret Access Key，Session Token 可选。API Key 创建要求密钥。秘密始终遮罩，关闭自动填充与密码管理器接管，组件不自行清洗输入。创建地区保留 US、Europe、Asia Pacific、Canada、South America 五组共 23 个原值。编辑地区继续自由输入，兼容自定义地区。Force Global 保留复选与原字符串序列化规则。原模型限制、校验和提交函数保持不变。

智谱组织与项目、Ollama 金额、模型映射和高级设置的实际范围分别见[账号高级设置](account-advanced-settings.md)及[账号模型选择](account-model-selection.md)。授权流程单独登记在[账号授权流程](account-authorization.md)。其余未登记区域仍需迁移，不得据此将整个账号编辑器标记为完成。

## 验收

创建与编辑单测覆盖字段关联、遮罩、空白保留、协议原值、草稿、定制端点和原提交参数。浏览器入口为 `frontend/passion-preview/check_account_credentials.py`，使用合成管理员与账号，拦截业务写入并阻断外部网络。

矩阵覆盖 320、390、768、1024、1280、1440px，浅深主题和中英文。检查标签与说明、焦点、触控尺寸、单选键盘、切换后端点保留、关闭回焦和横向溢出。Antigravity 合成预览场景为 `antigravity` 与 `antigravity-upstream`，Vertex 场景为 `vertex-gemini`、`vertex-apikey` 与 `vertex-anthropic`，Bedrock 场景为 `bedrock-sigv4` 与 `bedrock-apikey`。响应式预览通过 `scenario` 参数选择编辑夹具，创建仍由真实表单选择平台。真实保存、浏览器文件上传、真机软键盘、读屏与 Firefox/WebKit 仍需独立验收，迁移状态保持 `review`。执行证据见[验证记录](verification.md)。
