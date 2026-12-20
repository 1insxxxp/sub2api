# Passion UI 详细规范补全计划

本计划在现有独立 worktree 执行，完成后合入主工作副本的本地 dev。用户要求完整的具体规则，现有业务页面保持不变。规范覆盖与组件实现、浏览器验收分别记录。

## 目标

为全部 56 个公共组件提供可执行的 API、视觉尺寸、状态、交互、响应式、示例、兼容和验收规则，并补齐全局组合模式与交付流程。

## 架构

保留当前基础视觉、语义变量及预览实现。详细组件规范放在 `docs/design/specs/`，共享契约放在 `docs/design/interaction.md`。新增结构化规范索引与只读检查器，与现有导出和目录交叉验证。规范版本与预览组件库版本独立，不把目标 API 宣称为现有导出。

## 技术范围

Markdown、JSON、Node.js 内置测试，现有 Vue 3 预览仅用于回归。无运行时依赖变更，无后端、权限、计费、数据或业务页改动。

## 执行步骤

1. 核对当前 dev、文档、组件目录与外部标准，保留其他对话修改。
2. 建立规范索引、完整性检查及其失败测试，缺少任一组件章节必须报错。
3. 补全共享属性、事件、状态优先级、焦点、浮层、异步与移动交互。
4. 逐项填写 56 个组件详细规范与可验证用例，索引对应唯一文档锚点。
5. 补全页面流程、国际化、内容、设计交付、质量追踪与版本治理。
6. 执行文档、索引、链接、状态、变量、示例及无业务变更检查，修复矛盾。
7. 更新验收记录，提交本分支，保留主副本改动并合入本地 dev，再运行检查。

## 验证命令

```bash
node --test docs/design/tools/contracts.test.mjs docs/design/tools/examples.test.mjs
node docs/design/tools/check.mjs
node docs/design/tools/contracts.mjs
node docs/design/tools/examples.mjs --dependencies /Users/alien/Documents/sub2/frontend
node docs/design/tools/inventory.mjs --check --dependencies /Users/alien/Documents/sub2/frontend
git diff --check
```

合并最新 dev 后若源码清单变化，使用既有 inventory 工具重新生成并记录来源。文档检查不证明组件已经实现或符合所有无障碍标准。本轮不推送或部署。

## 执行记录

已完成 56 项逐组件规范、共享交互、13 种页面流程、14 组测试夹具、交付治理与 24 个预览实现的差异登记。规范版本为 `1.0.0 / specified`，预览版本保持 `0.2.0 / preview`。

已执行文档和索引检查、20 项检查器测试、56 组目标 API 与 Vue 示例编译、源码清单检查，以及现有组件 9 项单测、隔离类型检查和构建。浏览器覆盖五档宽度与浅深主题，共 10 组。具体证据和未覆盖项统一登记在 [验收记录](../design/verification.md)。提交与合入本地 dev 后再核对整合结果，保留其他对话的数据与修改。
