# 账号选择字段

创建账号的账号类别、供应商接入模式和 API 协议复用公开 `PRadioGroup`。使用原生同名单选、中性圆框和紧凑说明，保留每个平台的业务选项。此模式登记为 `AccountChoiceFields`，不新增公共基础组件。

## 结构与响应式

短列表完整展示，由 fieldset 与 legend 提供总标签。每项包含名称及原有说明，选择圈为 16px，行目标至少 44px，项间距为 8px。文字与焦点使用 Passion 语义变量，hover 只改变当前行的中性背景。控件不使用厂商色卡片或彩色描边。

桌面使用横向可换行排列，小于 640px 转为纵向，顺序与可见说明保持一致。字段本身不设置固定高度，长中英文可以换行。平台长目录继续使用[账号平台选择](account-platform-picker.md)的可搜索控件。

## 交互

同一组只保留一个 Tab 入口，方向键循环选择，Space 选择当前项。点击任意标签或说明可选中对应项。选择仅更新原表单状态，不提交账号、不发起探测、不清空名称与备注草稿。平台切换仍按原业务逻辑重置特定凭据和默认端点。

保留 `account-form-type` 与 `account-form-mode` 引导锚点，协议组使用 `account-form-protocol`。原本只有一种模式且隐藏模式选择的动态供应商继续隐藏。DeepSeek 保留原界面的单一按量模式。

## 业务边界

| 字段 | 保留规则 |
| --- | --- |
| Anthropic 类别 | Claude Code、Claude Console、Bedrock 与 Vertex，保留原始枚举及 service account 提示 |
| OpenAI 与 Grok 类别 | OAuth 与 API Key，保留各自说明及原有默认端点 |
| Gemini 类别 | OAuth、API Key 与 Vertex，保留帮助入口、官方 API Key 说明和等级条件 |
| Vertex 认证 | Gemini 创建显示 JSON 与 API Key，Anthropic 只显示 JSON，编辑不开放类型切换；保留父层模式切换时清空凭据的原规则 |
| Antigravity 类别 | 共享凭据区使用 OAuth 与 API Key 单选，保留 `oauth`、`upstream` 原值及独立草稿，编辑不开放切换 |
| Bedrock 认证 | 创建使用 `sigv4` 与 `apikey`，切换保留独立草稿，编辑不开放认证切换；地区保留五组共 23 个值 |
| 国产供应商模式 | 按量与 Coding Plan，DeepSeek 继续仅按量 |
| OpenCode 模式 | Zen 与 Go，原 watcher 继续更新默认端点与默认分流规则 |
| Ollama 模式 | 滚动窗口与月度信用池，金额仍由原字符串输入及提交校验解析 |
| 动态供应商模式 | 从原 profile 读取完整模式列表和显示名，不在 UI 内补造枚举 |
| API 协议 | 自适应与当前 profile 提供的原生协议，保留顺序和端点更新规则 |

所有创建、凭据构建、模型映射、权限、计费、缓存和额度校验仍由原逻辑处理。此迁移没有重写 watcher 或提交函数。

## 验收边界

单测覆盖类别与模式枚举、组语义、单一 Tab 入口、方向键、草稿保留，以及原创建请求的回归。浏览器脚本为 `frontend/passion-preview/check_account_choices.py`，使用合成管理员、拦截业务写入并阻断外部网络。

本模式登记创建弹窗的类别、模式与协议字段。Gemini OAuth、共用授权步骤及编辑弹窗的模式与协议已分别登记在对应单元，后者见[账号 API 凭据](account-api-credentials.md)。模型与高级配置仍需迁移。真实保存、移动真机、读屏与跨浏览器验收仍待完成。检查结果登记在[验证记录](verification.md)。
