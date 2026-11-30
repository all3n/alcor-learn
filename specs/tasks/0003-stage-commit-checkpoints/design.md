# 流程设计

## 阶段检查点

每个计划阶段应是可验证、可独立描述的最小交付单元。检查点按以下顺序执行：

```text
完成实现 -> 聚焦验证 -> 更新 Spec -> 审查 diff -> 暂存相关文件 -> commit -> 记录 SHA
```

验证失败时继续修复，不提交已知失败状态。确需保存调查现场时，必须在计划中明确标记为非完成型诊断提交。

## 提交边界

- 使用 `git status` 和 `git diff --cached` 检查实际提交内容。
- 只暂存当前阶段文件；不使用会隐式纳入无关文件的做法。
- 工作区存在用户修改时与其共同演进，不回退或覆盖。
- 提交完成后检查工作区，确认剩余修改均有明确归属。

## 提交信息

标题使用 `type(scope): summary`，例如：

```text
feat(learning): add study log filters
docs(spec): define stage commit checkpoints
```

任务关联放在正文：

```text
Spec: 0003-stage-commit-checkpoints
```

## 历史基线

当前仓库没有任何 commit，已有初始化实现全部处于未跟踪状态。无法可靠恢复每个历史阶段的文件边界，因此以一个经过全量验证的初始基线 commit 保存现状；规则生效后的新任务再按计划阶段拆分提交。
