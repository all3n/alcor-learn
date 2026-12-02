# 0015 验证记录

## Checkpoint 1 验证

- **命令**：`cd server && go test -v -race ./internal/migration/... ./internal/modules/english1000h/... ./internal/app/...`
- **结果**：全部通过（`migration` 7 项、`english1000h` 3 项、`app` 15 项，含 `TestEnglish1000hMigration` 与 `TestEnglish1000hHTTPAndFamilyPermissions`）。

## Checkpoint 2 验证

- **命令**：`make gen && pnpm -C web typecheck && pnpm -C web test:english-1000h && pnpm -C web build`
- **结果**：全部通过（`tsc --noEmit` 零错误、`test-english-1000h.mjs` 2/2 通过、`vite build` 正常构建）。

## Checkpoint 3 全量回归、稀疏同步与实机 E2E 验证

1. **全量回归与构建**：
   - `make test && make build VERSION=test-english-1000h` 退出码 `0`：Go 全部包、OpenAPI 代码生成、`tsc --noEmit`、前端 7 项 Node 测试与嵌入式单二进制 `./bin/alcor` 构建均通过。
2. **稀疏同步检查（`./scripts/sync-vendor-datasets.sh`）**：
   - 稀疏检出 `data/vendor/ZuodaoTech/everyone-can-use-english/`（326 MB，仅包含 `1000-hours/`、`book/`、`new-edition-drafts/`，已跳过 `enjoy/` 源码）；
   - 保留 `lilinji/English`（1.1 GB）、`Badestrand/russian-dictionary`（27 MB）与 `TapXWorld/ChinaTextbook`（260 KB）完整无损。
3. **单二进制对接真实 `data/vendor` 端到端实测**：
   - `GET /api/v1/language/1000h/overview`：`installed: true`，共收录 **124 篇**章节（`1000h` 39 篇、`sounds` 48 课、`book` 13 篇、`drafts` 24 篇）。
   - `GET /api/v1/language/1000h/lesson?path=1000-hours/sounds-of-american-english/3.1.1-ə.md`：准确提取 **118 条原声 MP3** 与 **3 张口型 SVG** 并转换为安全 Markdown。
   - `GET /api/v1/language/1000h/asset`：`Range: bytes=0-15` 返回 `206 Partial Content`（`audio/mpeg`），SVG 返回 `200 OK`（`image/svg+xml`）。
   - 章节打卡、`1000h` 训练卡打卡（累计 60 分钟 = 1 小时）与快速收词 `retroflex`（自动打标 `"1000小时"`、生成 2 条学习记录）全链路实测通过。
