# 0018 模块与接口设计

## 周岁计算规则（前后端统一）

设有效出生日期为 `(birthYear, birthMonth, birthDay)`，参考日期（本地/系统当天）为 `(nowYear, nowMonth, nowDay)`：
- 初始 `years = nowYear - birthYear`；
- 若 `nowMonth < birthMonth` 或 `(nowMonth == birthMonth && nowDay < birthDay)`，则 `years -= 1`；
- 仅当 `0 <= years <= 130` 时采用该周岁值，否则忽略或回退。

该规则天然规避闰年 2 月 29 日导致 `YearDay()` 在 3 月及以后差 1 天的问题（例如 `2020-03-01` 在 `2020` 闰年的第 61 天，而在 `2026` 平年的 `03-01` 是第 60 天，旧算法会误判未过生日）。

## 前端表单与权限交互

- **纯函数模块 (`web/src/profile-age.ts`)**：
  - `parseBirthDateString`：严格校验 `YYYY-MM-DD` 与真实公历日期（通过 UTC 日历往返防 `2025-02-29` 之类无效日期）。
  - `calculateAgeFromBirthDate`：精确月日差计算 `0..130` 周岁。
  - `formatBirthDateInput` & `resolveProfileAgeState`：兼容 `dayjs` 实例、字符串与空值，统一输出 `{ birthDate, hasBirthDate, computedAge }`。
- **表单组件 (`web/src/profile.tsx`)**：
  - 使用 `Form.useWatch('birth_date', form)` + `useEffect` 实时同步 `age`；
  - `profileForm` 中的「年龄」`InputNumber` 显式传入 `disabled={!canWrite || profileAgeState.hasBirthDate}`，避免在无 `birth_date` 时覆盖父级 `<Form disabled={!canWrite}>` 的只读保护；
  - 提交 `onFinish` 时显式序列化 `birth_date: state.birthDate`（清空时传 `""` 使后端指针字段非空，从而真正清空数据库中的旧生日），存在有效生日时同步提交 `age: state.computedAge`。
