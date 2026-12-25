# Gemini 授权选择

`GeminiOAuthFields` 组合公开 `PRadioGroup`、`PSelect`、`PFormField`、`PBadge`、`PButton`、`PIcon` 与 `PInlineAlert`，用于创建账号的 Gemini OAuth 类型和等级。该领域组合登记为 `AccountGeminiOAuth`，不新增基础组件导出。

## 结构与外观

授权类型采用纵向单选列表，包含名称、说明和中性标签，行目标至少 44px。名称使用正文色，说明使用次要文字，所有间距和表面沿用 `--p-*` 变量。Code Assist 的项目链接放在单选组之外，避免交互链接嵌套在标签内。浅深主题采用同一语义颜色关系。

常规选项为 Google One 与 GCP Code Assist。高级按钮以公共 ghost 按钮和箭头展开自定义 OAuth，使用 `aria-expanded` 与 `aria-controls` 关联单选组。选择自定义 OAuth 后保持该行可见，不提供会隐藏当前选项的收起按钮；切回常规类型后可正常收起高级项。禁用原因以常显中性提示呈现，手机无需悬停。

等级采用公共下拉框，标签和说明分别关联真实触发按钮。选项层属于创建弹窗，Esc 先关闭选项层并回到触发按钮，再次 Esc 才关闭创建弹窗。手机保持自然纵排和换行，不以固定高度裁剪内容。

## 保留的业务

| 区域 | 边界 |
| --- | --- |
| 授权类型 | 原值 `google_one`、`code_assist`、`ai_studio`，继续调用父表单的选择函数，不触发账号创建或授权请求 |
| 可用性 | 继续由原 capabilities 接口决定自定义 OAuth 可用性，未配置时禁用，原回退 watcher 保持不变 |
| 等级 | Google One、Code Assist 与 AI Studio 分别保存原状态，切换不清空，原始枚举和默认值保持不变 |
| 授权 | 生成 URL、项目、代理、令牌交换与保存仍由原父表单处理，字段组件不请求接口 |
| 提示 | 官方 API Key 与 Vertex 提示改为公共中性反馈，保留原文案、可见条件与链接 |

此单元不包含授权第二步、API Key 自身的等级选择、Vertex 凭据、Antigravity 或编辑弹窗。共用授权步骤另见[账号授权流程](account-authorization.md)，API Key 等级及编辑端点另见[账号 API 凭据](account-api-credentials.md)。Vertex 与 Antigravity 凭据继续待迁移，其他平台及计费逻辑保持原样。

## 验收

定向测试位于 `CreateAccountModal.spec.ts`，覆盖默认选项、组语义、标签关联、禁用原因、独立等级、能力回退与授权参数。浏览器入口为 `frontend/passion-preview/check_account_gemini_oauth.py`，使用合成管理员、拦截业务写入和外部网络。

验收矩阵覆盖六种宽度、浅深色与中英文，并检查方向键、禁用项跳过、浮层 Esc、触控尺寸、长文本换行、草稿保留和无横向溢出。真实 OAuth、移动真机、读屏与 Firefox/WebKit 仍需独立验收，页面单元保持 `review`。
