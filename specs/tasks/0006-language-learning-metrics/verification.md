# 验证记录

## 单元测试与集成测试

- `TestEnglishAndRussianTemplatesAndMetrics`（`server/internal/modules/language/service_test.go`）：通过。覆盖成人英语（`en_adult`）与俄语（`ru_foundation`）预设模板导入、词汇量计算（`base_vocab_size + mastered_vocab_count`）、俄语新词录入与连续 `known` 打卡晋升 `mastered`、俄语语法专题新增与平均掌握度计算。
- `TestFamilySharingPerspectiveAndCustomSubjectsAPI`（`server/internal/app/app_test.go`）：通过。覆盖家长账号导入英语+俄语、切换小孩视角（`X-Act-As-User`）导入少儿英语（`en_kid`）、以及只读家人视角（`viewer`）读取语言指标成功且禁止越权写入（403）。
- `TestUpDownRoundTrip`（`server/internal/migration/migration_test.go`）：通过。覆盖全部 4 个版本化迁移的 `up -> down -> up` 往返。

## 构建与真实服务验收（2026-11-30）

- `make test`、`go vet ./...`、`pnpm -C web build`：全部通过；新增的 `language` 页面被独立拆分为约 48.9 kB（gzip 17.5 kB）的懒加载 chunk。
- 含真实数据的 SQLite 数据库 `./data/test-4c52b9c.db` 执行 `./bin/alcor migrate up -> down -> up`：通过，`20261130_0004_language_learning` 状态依次为 `applied -> pending -> applied`。
- 单二进制（`v0.3.0-language`）在 `http://127.0.0.1:18137` 启动并完成真实 HTTP 验收：
  - 家长（“张爸爸”）开启 **英语 (English, B2 → C1，有效词汇量 4504 词，语法掌握度 76.3%)** 与 **俄语 (Русский язык, A1 → B1，有效词汇量 203 词，语法掌握度 57.9%，含西里尔字母弱化、名词六格 Падежи、动词第一/二变位与完成体/未完成体共 7 个专题)**。
  - 关联子用户（“乐乐”，9 岁）开启 **英语 (少儿 English, A1 → A2，有效词汇量 302 词，语法掌握度 73%)**。
