# 0018 实施计划与确认

## 用户确认

- 状态：confirmed
- 确认日期：2026-12-04
- 确认范围：完成个人档案与家庭子用户弹窗的生日选择联动自动计算周岁并置灰年龄输入框、清空恢复可填，以及后端 `effectiveAge` 跨闰年精度修正与对应单测。
- 依据：用户明确回复“确认”。
- 范围变化：无。

## 实施阶段与提交检查点

1. **Checkpoint 1 — 规格建立、后端周岁修正与单测、前端联动与测试**
   - 文件：`specs/tasks/0018-profile-birthdate-auto-age/*`、`server/internal/modules/user/{model,model_test}.go`、`web/src/{profile-age.ts,profile.tsx}`、`web/scripts/test-profile-age.mjs`、`web/package.json`、`Makefile`。
   - 验证：`make test && pnpm -C web build`。
   - 提交：`feat(profile): auto-calculate and lock age when birth date is set`。
2. **Checkpoint 2 — 验证归档与规格索引更新**
   - 文件：`specs/tasks/0018-profile-birthdate-auto-age/{README,implementation,verification}.md`、`specs/README.md`。
   - 验证：`git status --short` 干净。
   - 提交：`docs(profile): document birthdate auto-age spec and verification`。
