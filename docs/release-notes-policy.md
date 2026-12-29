# 更新日志生成与审核规则

本项目的更新日志以实际部署为触发点，版本号为聚合单位。

## 生成规则

- 普通 `git commit` 和普通 `git push` 不直接生成更新日志。
- 每次部署构建都携带实际部署 commit。
- 部署工作流根据上一次部署 commit 到当前部署 commit 的提交摘要生成待审核内容。
- 同一个 `版本号 + commit` 只会写入一次。服务重启、部署重试不会重复追加。
- 同一个版本号的多次部署会追加到同一条版本日志中，并保留每次部署的原始 commit 记录。

## 审核规则

- 管理员审核页面按版本号展示，一个版本只显示一条合并后的草稿。
- 超级管理员可以继续编辑合并后的富文本内容。
- 只有审核通过后，用户端才会展示该版本更新日志。
- 同版本的新部署会把版本重新置为待审核，避免新内容未经审核直接公开。

## 实现位置

- 部署提交摘要在 `.github/workflows/deployment-image.yml` 和 `.github/workflows/release.yml` 生成。
- 版本聚合数据保存在 `release_note_versions`。
- 每次部署的原始记录保存在 `release_notes`。
- 版本聚合逻辑位于 `backend/internal/repository/release_notes_repository.go`。

后续新增部署流程时，必须传入实际部署 commit，并遵循本规则生成或追加待审核更新日志。
