# 0018 实现记录

## 进度总览

- [x] Checkpoint 1：规格建立、后端周岁精度修正与单测、前端生日自动计算周岁与置灰联动
- [x] Checkpoint 2：验证证据归档与规格状态更新

## 检查点日志

### Checkpoint 1 (`f0a57c8`)
- 创建 `specs/tasks/0018-profile-birthdate-auto-age/` 规格文档。
- 更新 `server/internal/modules/user/model.go`：拆出 `effectiveAgeAt`，以精确 `(Month, Day)` 比较替代 `YearDay()`，修复闰年跨年边界 1 天偏移，并在 `model_test.go` 补充 8 组边界单测。
- 新增 `web/src/profile-age.ts` 与 `web/scripts/test-profile-age.mjs`（并在 `web/package.json`、`Makefile` 注册 `test:profile-age`）。
- 更新 `web/src/profile.tsx`：主档案表单 `profileForm` 与子用户弹窗 `childForm` 均升级为 `DatePicker`（`YYYY-MM-DD`，禁选未来日期，可清空），通过 `Form.useWatch` 实时计算周岁自动更新「年龄」并将输入框置灰锁定；清空生日恢复可填写并在提交时显式传 `birth_date: ""`。
- 验证通过：`make test`、`pnpm -C web build` 与 `go test -v ./internal/modules/user/... -run TestEffectiveAgeAt`。

### Checkpoint 2
- 写入 `verification.md`，将 `README.md` 状态置为 `verified`，并更新 `specs/README.md`。
