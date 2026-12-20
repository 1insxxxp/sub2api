# 源码清单

清单以 [快照元数据](baseline.json) 的源提交和文件哈希为准，覆盖 `frontend/src` 中全部 Vue 文件。`passion-ui` 下的组件标记为 `preview`，其余 `not-migrated` 表示尚未完成设计系统迁移验收。独立演示位于 `frontend/passion-preview`，不占生产路由。公共导出依据 [组件登记表](../catalog.json) 的 `preview` 字段核实。

进行中的后台公共框架、账号和密钥样板，以及其余路由状态，读取[页面迁移台账](../page-migrations.md)。本目录不以文件已改动代替整页验收。

## 文件

| 文件 | 内容 |
| --- | --- |
| [source-inventory.csv](source-inventory.csv) | 每个 Vue 文件的路径、角色、领域、行数、目标组件、迁移动作、复核风险、批次和 SHA-256 |
| [routes.csv](routes.csv) | 路由与组件绑定、别名、入口模式、领域和批次 |
| [baseline.json](baseline.json) | 源提交、前端树、路由哈希、清单计数与校验值 |

目录分类由路径和显式组件登记生成。超过 1000 行标记 `high-review`，涉及表单、认证、价格等标记 `behavior-review`，只是后续复核优先级，不能据此判定代码有缺陷或必须重写。

`targets` 为空时继续保留领域组件或原位迁移页面，不意味着遗漏或可以删除。明确的通用演进关系读取 [组件登记表](../catalog.json)，common 目录的全部去向见 [组件架构](../architecture.md)。

批次数字对应 [迁移治理](../migration.md)。依目录生成的批次是初步排程，业务依赖和样板子区可以细分。清单不改变原有生产权限、功能开关或页面是否实际开放。

## 路由口径

路由清单使用现有 TypeScript 编译器解析 `router/index.ts` 的对象与动态导入，并解析 `modelStatusRoute` 的展开引用。主域 `/model-status` 与独立状态域 `/` 共享组件但分别记录，故绑定数比去重组件数多一个。

仅重定向的入口不计为额外 UI 页面，别名记录在同一行。路由守卫中的条件跳转也不计为页面。`views` 下尚未直接绑定路由的文件仍进入源码清单，可能是子组件或配置切换入口，不能直接删除。

清单没有执行路由守卫、静态分析全部动态字符串引用，亦未证明各页面运行时健康。非 Vue 工具、HTML 探测界面、图像与字体资源属于迁移第 5 批补充审查，不能用这份 Vue 清单代表所有静态资源已审计。

## 更新与检查

日常先检查现有快照。在无源码变化时提交、合并文档不会导致快照失效，因为验证比较文件内容和 `frontend/src` 树。

```bash
node docs/design/tools/inventory.mjs --check --dependencies /Users/alien/Documents/sub2/frontend
```

源码变化后先审阅差异，再使用明确日期更新，不为消除检查失败而跳过复核。

```bash
node docs/design/tools/inventory.mjs --write --date 2026-12-15 --dependencies /Users/alien/Documents/sub2/frontend
git diff -- docs/design/inventory
```

上述日期是本版快照示例，后续使用实际更新日期。依赖参数指向已安装 TypeScript 的前端目录，本 worktree 已有依赖时可省略。生成器只写本目录的三个快照文件，不写应用代码。完成实际迁移后，应再增加独立验收记录，不把重新生成快照当作迁移通过。
