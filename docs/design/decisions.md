# 依据与决策

## 本地依据

本版从本地 dev 的 `ebcda9bfd2370d2dcc797312a7f88d336b14108e` 建立独立文档 worktree。精确清单以 [快照元数据](inventory/baseline.json) 为准。应用源码在文档提交前后保持相同，源提交更新时保留新旧范围说明。

| 依据 | 用途 |
| --- | --- |
| [AGENTS.md](../../AGENTS.md) | 已确认视觉、主题隔离、移动 H5、并行开发与收尾要求 |
| [KeysView.vue](../../frontend/src/views/user/KeysView.vue) | 用户页密度、菜单与操作参照 |
| [KeyMobileCard.vue](../../frontend/src/components/keys/KeyMobileCard.vue) | 手机记录层级与材质 |
| [GroupOptionItem.vue](../../frontend/src/components/common/GroupOptionItem.vue) | 中性表面、边框与高光 |
| [AppHeader.vue](../../frontend/src/components/layout/AppHeader.vue) | 工作区导航与现有布局 |
| [workspace-tokens.css](../../frontend/src/styles/workspace-tokens.css) | 当前浅深主题变量 |
| [user-workspace.css](../../frontend/src/styles/user-workspace.css) | 用户页显式接入边界 |
| [admin-workspace.css](../../frontend/src/styles/admin-workspace.css) | 管理路由与浮层样式边界 |
| [App.vue](../../frontend/src/App.vue) | 管理员主题标识与全局入口 |
| [AdminListToolbar.vue](../../frontend/src/components/admin/AdminListToolbar.vue) | 搜索、操作、筛选与1024px 断点 |
| [DataTable.vue](../../frontend/src/components/common/DataTable.vue) | 列、选择、手机插槽与现有虚拟化 |
| [BaseDialog.vue](../../frontend/src/components/common/BaseDialog.vue) | 视口、滚动锁、焦点和待补足部分 |
| [Input.vue](../../frontend/src/components/common/Input.vue) | 字段 ID 与错误关联的扩展起点 |
| [package.json](../../frontend/package.json) | 现有工具链，当前不添加依赖 |
| [vite.config.ts](../../frontend/vite.config.ts) | 图表／3D 分块、每个 worktree 独立缓存 |

此前技术审计位于本机 `.local-dev/reports/ui-audit-20261215-c4a0f04f281/`，不提交其中潜在的本机信息。本版将当前路径、组件与路由重新生成到可维护清单，未把旧审计计数直接当作当前结果。

## 外部参考

以下仅引用原作者公开资料。2026 年 12 月 15 日本轮读取了 Linear 文章、Geist 材质、Supabase 表格、W3C Quick Reference 和 APG 模态文档正文。未对这些产品进行完整登录后、手机或双主题实测，不能据此承诺它们的所有模式都适用于本项目。

| 来源 | 借鉴范围 | PassionAPI 的选择 |
| --- | --- | --- |
| [Linear UI 重设计](https://linear.app/now/how-we-redesigned-the-linear-ui) | 导航密度、减少噪声、对齐与分批验证 | 保留已有路由和业务路径，形成统一页面骨架 |
| [Geist Materials](https://vercel.com/geist/materials) | 按表面与浮层职责组织材质 | 沿用自有中性材质，圆角控制在 8px 内，不照搬其大圆角 |
| [Supabase Tables](https://supabase.com/design-system/docs/ui-patterns/tables) | 静态表格、数据列表、交互网格的职责划分 | 继续演进现有 Vue DataTable，按需求选择能力，不引入 React 表格栈 |
| [WCAG 2.2 Quick Reference](https://www.w3.org/WAI/WCAG22/quickref/) | 适用的文字对比、重排、键盘、名称及状态要求 | 以 AA 为目标，另设本产品触控与焦点规则 |
| [WAI-ARIA APG Dialog](https://www.w3.org/WAI/ARIA/apg/patterns/dialog-modal/) | 模态焦点、键盘、名称与背景不可操作 | 补齐现有弹窗行为，并覆盖子浮层与手机视口 |

参考链接用于追溯本版依据，外站后续变化不自动修改本规范。使用开源实现前仍核对许可、Vue 适配与依赖体积，本轮只借鉴规则与组织方法，没有复制第三方组件代码。

## 决策记录

| 编号 | 选择 | 原因与影响 |
| --- | --- | --- |
| DS-01 | 建立内部 PassionAPI 组件库 | 当前应用具备大量可复用基础，不需要更换框架 |
| DS-02 | 规则先行，本轮不改界面 | 用户明确要求先完整制定，避免不同对话各自改样式 |
| DS-03 | 继承 API 密钥页基准 | 延续已确认的密度、材质、图标与工作区习惯 |
| DS-04 | 通用组件 P 前缀，业务目录保留 | 明确公共边界，避免一次性搬迁近三百个业务组件 |
| DS-05 | 1024px 作为完整桌面起点 | 对齐工具栏与表格，给平板明确的布局规则，按页渐进接入 |
| DS-06 | 文档数值集中到 tokens.json | 组件、规范和检查共享同一份数值，未来再接入样式构建 |
| DS-07 | 标准圆角不超过 8px | 延续紧凑 H5 与后台风格 |
| DS-08 | 触控目标 44px，PC 可紧凑 | 兼顾手机可操作性和桌面密度，不按物理屏幕宽度缩小字体 |
| DS-09 | 控件边界与装饰边框分离 | 淡分隔线不能充当必须清晰可辨的输入边界 |
| DS-10 | 浅色次级文字改为 #5d6878 | 原 #677282 在部分浅灰组合低于本规范的 4.5∶1 目标，当前仅修改文档变量 |
| DS-11 | z-index 按语义和模态归属管理 | 降低菜单、助手、弹窗相互遮挡风险，暂不改现有实现 |
| DS-12 | 每页保留功能与字段 | 减少视觉噪声通过优先级、详情和合适容器完成 |
| DS-13 | 不默认使用 3D | 已明确要求的收益、首页场景可用，其余工作区以读数与操作为先 |
| DS-14 | 保留上游组件兼容入口 | 降低合并与业务回归风险，消费者全部迁移后再删除 |
| DS-15 | 新建浏览器验收需后续实施 | 当前主站单测不能证明布局、真实触控和焦点已正确 |

本版是规则基线，具体数值没有冒充用户逐项确认的结果。样板实施可依据证据调整，涉及业务能力、权限或流程的变化须另行按用户要求处理。

## 验证边界

- 本轮检查覆盖文档链接、规则变量、规定色彩组合、组件登记与完整 Vue／路由快照。
- 语义色检查只计算不透明颜色对比，不证明真实透明背景、图像、焦点裁切和渐变的可访问性。
- 清单是静态源码证据，不能证明路由守卫、隐藏配置和业务运行全部正确。
- 本轮没有修改应用源码、运行全量前后端测试、生产构建或登录后的浏览器验收。未重启服务、未访问生产、未修改数据。
- 规范完成不等于页面完成，后续需按质量矩阵逐项实施和验证。
