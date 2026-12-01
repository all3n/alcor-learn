# 阶段计划

## 用户确认

- 状态：confirmed。
- 确认日期：2026-12-01。
- 确认范围：浏览器/网易有道/Google 三种发音渠道，按语言保存选择，单词与例句播放，三个本地提交检查点。
- 依据：展示具体方案后用户回复“好的 确认”。
- 范围变化：无。

## 检查点 1：服务端和渠道协议

- 新增 `server/internal/modules/speech/{model,provider,google,youdao,service,repository,handler}.go` 及对应 provider/service 测试。
- 新增 `server/internal/migration/m20261201_0008_language_speech.go`，修改 migration.go、migration_test.go。
- 修改 `server/internal/config/config.go`、config_test.go、`config.example.yaml`、`server/internal/app/app.go`；新增 `server/internal/app/speech_test.go`。
- 修改 `api/openapi.yaml`，生成 `web/src/api/schema.d.ts`。
- 交付渠道能力与配置、官方请求/签名、受限音频响应、按语言保存偏好、短时缓存和权限。
- 验证签名 Unicode/长文本、音色/语种校验、超时/错误/MIME/超大响应、凭据隐藏、缓存隔离、用户/家庭权限和迁移 up/down/up。
- 同步本任务 Markdown、审查暂存差异，提交 `feat(speech): add multilingual pronunciation providers`。

## 检查点 2：播放与设置界面

- 新增 `web/src/pronunciation.ts`、`pronunciation-controls.tsx`、`web/scripts/test-pronunciation.mjs`。UI 文件使用不同 basename，避免 TypeScript 对同名 .ts/.tsx 的模块解析歧义。
- 修改 `web/src/language.tsx`、`api/client.ts`、`styles.css`、`web/package.json`、`Makefile`。
- 交付按语言设置、真实音色选择、单词/例句/短文本播放、停止重播和失败切换；只读和无云配置降级。
- 验证播放控制器取消与过期结果、Object URL 释放、匹配音色、视角隔离及 SSR 控件状态，执行类型检查与前端构建。
- 同步任务 Markdown、审查暂存差异，提交 `feat(language): add pronunciation playback and preferences`。

## 检查点 3：完整验证与使用说明

- 修改 `README.md`、`specs/README.md`、本任务所有 Markdown；前述实现与测试文件仅修复本范围验收问题。
- 执行 `make test`、`make build VERSION=test-multilingual-speech`、speech race 和独立临时库 + Google/有道 fixture 全流程验证；不读取真实密钥，不调用真实付费服务。
- 浏览器可用时验收播放、停止、切换语言/学习者、手机布局、音色异步加载和只读视角；若连接不可用，明确留下音频听感/点击/视觉验收限制。
- 同步结果、审查暂存差异，提交 `docs(speech): document pronunciation setup and verification`。

## 边界

确认后连续执行三个阶段，每阶段验证和 commit 后再进入下一阶段。不推送、部署或开通云服务；真实厂商效果依赖管理员凭据、额度、支持语种和网络条件。接入 WASM 发音能力、自动下载发音插件、录音评分属于新范围，另行确认。

## 检查点结果

- 检查点 1：完成，`04d6db4`，聚焦 Go 测试与 OpenAPI 类型生成通过。
- 检查点 2：完成，`d4b7cdf`，8 个前端发音回归、类型检查和生产前端构建通过。
- 检查点 3：完成，全量测试、嵌入式构建、speech 与 HTTP race、独立文件库重启和双渠道本地 HTTP fixture 通过。最终提交使用既定 `docs(speech): document pronunciation setup and verification` 标题，SHA 以本目录 Git 历史为准。
- 浏览器步骤按条件执行：本轮确认连接不可用，已在验证记录中保留实际播放、点击及视觉验收限制。
