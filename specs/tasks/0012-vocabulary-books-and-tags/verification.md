# 验证记录

- 当前状态：`draft`（待方案确认并进入实施后执行验证）

## 计划执行的验证项

1. **数据库迁移往返测试**：验证 `20261201_0009_vocab_books_and_tags` 在 SQLite 下 `up -> down -> up` 无损执行。
2. **开源词库解析与安全回归（含 `-race`）**：
   - `lilinji/English` 标准 `.xlsx`（`单词 / 英音 / 美音 / 释义` 共享字符串与稀疏列）与 `.txt`（`word pos.meaning`）解析准确性，以及旧版 `.xls` 友好拦截。
   - `Badestrand/russian-dictionary` 的 `nouns.csv`、`verbs.csv`、`adjectives.csv`、`others.csv` 解析准确性（`'` 转组合重音符 `\u0301`、变格/体配对/人称变位摘要生成、空释义过滤、`offset/limit` 词频截取）。
   - 远程导入白名单校验（仅允许上述两 GitHub 仓库 HTTPS 源，拦截非白名单域名、路径穿越与内网地址；自动化测试使用本地 Mock Fetcher，不依赖外部网络稳定性）。
3. **单词本、标签与闪卡业务逻辑测试**：数千词 `CreateInBatches` 批量合并幂等性、多词书共享熟练度、`mastered` 斩词、批量打标签、学习队列选词优先级及家庭 `guardian` / `viewer` 权限边界。
4. **前端逻辑与生产构建检查**：`pnpm -C web test:vocab-books`、`pnpm -C web typecheck`、`pnpm -C web build`。
5. **单二进制真实服务 E2E 验证**：独立临时 SQLite 库启动 `./bin/alcor` 全链路验收。
