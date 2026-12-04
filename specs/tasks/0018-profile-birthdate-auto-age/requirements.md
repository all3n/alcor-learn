# 0018 需求与验收标准

## 背景

此前「个人与家庭」页面中「年龄」与「出生日期」两个字段各自独立：填写出生日期后，表单里的年龄不会实时联动变化，且依然允许用户手动输入互相矛盾的数值；同时后端 `effectiveAge` 使用 `YearDay()` 判断生日是否已过，在闰年（2 月 29 日多一天）后对比平年生日时可能出现 1 天偏移。

## 目标

1. **填写生日自动计算周岁并置灰锁定年龄**：
   - 在个人档案表单（`profileForm`）与家庭子账号弹窗（`childForm`）中均将「出生日期」放在「年龄」之前，使用 Ant Design `DatePicker`（格式 `YYYY-MM-DD`，支持清空，禁止选择未来日期）。
   - 当存在有效出生日期时，前端实时计算周岁并更新「年龄」输入框，同时将「年龄」输入框设为 `disabled`（灰色不可输入），并将标签或提示标明“由生日自动计算”。
   - 当清空出生日期时，「年龄」恢复可手动填写（主表单仍受只读视角 `!canWrite` 限制），保存时向后端提交 `birth_date: ""` 以清除库中已存生日。
2. **前后端周岁口径一致**：
   - 修正 `server/internal/modules/user/model.go` 中 `effectiveAge`，采用标准 `(Month, Day)` 比较替代 `YearDay()`，确保跨闰年边界（如 `2020-03-01` 在平年 `2026-03-01`）结果精确为 `6` 岁。

## 非目标

- 不修改数据库表结构与 OpenAPI 字段定义。

## 验收标准

1. `server/internal/modules/user/model_test.go` 覆盖闰年/平年/未到生日/未来日期/空日期等用例，且 `go test ./...` 全部通过。
2. `web/src/profile-age.ts` 单测（`pnpm -C web test:profile-age`）覆盖各类真实/非法/闰年生日与清空场景并全部通过。
3. `pnpm -C web build` 与 `make test` 全部通过。
