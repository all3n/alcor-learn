# Spec 任务目录

本项目使用“一项任务一个目录”的方式管理规格。所有需求、设计、实现记录和验证证据都以 Markdown 保存在对应任务目录中。

## 目录规则

任务目录路径：

```text
specs/tasks/<四位序号>-<任务短名>/
```

每个任务目录至少包含：

```text
README.md          # 任务入口、状态、负责人、时间与文档索引
requirements.md    # 背景、目标、范围、非目标和验收标准
design.md          # 模块设计、数据影响、兼容性、失败与安全考虑
plan.md            # 分阶段实施计划、文件范围、验证方法和确认记录
implementation.md  # 文件变更、实施进度、偏差和后续工作
verification.md    # 测试命令、结果、验收证据和残余风险
```

涉及独立前端交互、迁移方案或重要决策时，可在任务目录内增加 `frontend.md`、`migration.md`、`decisions.md` 等文件。

## 状态约定

- `draft`：需求尚在整理。
- `agreed`：方案已经确认，可以实施。
- `in_progress`：正在实现。
- `verified`：实现完成并通过约定检查。
- `closed`：任务已交付，后续变化应新建任务目录。

## 当前任务

| 任务 | 状态 | 入口 |
| --- | --- | --- |
| 项目初始化 | verified | [0001-project-initialization](tasks/0001-project-initialization/README.md) |
| Spec 确认与持续执行工作流 | verified | [0002-spec-execution-workflow](tasks/0002-spec-execution-workflow/README.md) |
| 阶段性本地提交规则 | verified | [0003-stage-commit-checkpoints](tasks/0003-stage-commit-checkpoints/README.md) |
| 可插拔内容渠道 | verified | [0004-pluggable-content-sources](tasks/0004-pluggable-content-sources/README.md) |
| 用户档案、家庭子账号与自定义领域视角 | verified | [0005-user-profiles-and-family-accounts](tasks/0005-user-profiles-and-family-accounts/README.md) |
| 多语种学习与语言能力衡量指标 | verified | [0006-language-learning-metrics](tasks/0006-language-learning-metrics/README.md) |
| AI 导师、个人诊断报告与智能学习计划 | verified | [0007-ai-learning-copilot](tasks/0007-ai-learning-copilot/README.md) |
| AI 工作台可读性与状态同步优化 | verified | [0008-ai-workspace-usability](tasks/0008-ai-workspace-usability/README.md) |
| 知识学习工作台、分层图谱与 AI 巩固练习 | verified | [0009-knowledge-learning-studio](tasks/0009-knowledge-learning-studio/README.md) |
| AI 定向学习计划 | verified | [0010-targeted-ai-study-plans](tasks/0010-targeted-ai-study-plans/README.md) |
| 多语言、多渠道发音 | verified | [0011-multilingual-pronunciation](tasks/0011-multilingual-pronunciation/README.md) |
| 语言学习单词本、开源词库直导与自定义标签体系 | verified | [0012-vocabulary-books-and-tags](tasks/0012-vocabulary-books-and-tags/README.md) |
| 本地 data/vendor 外部开源词库浅克隆管理与离线直连浏览导入 | verified | [0013-local-vendor-datasets](tasks/0013-local-vendor-datasets/README.md) |
| 中国教材库（TapXWorld/ChinaTextbook 按需导入与本地阅读） | verified | [0014-china-textbook-library](tasks/0014-china-textbook-library/README.md) |
| ZuodaoTech/everyone-can-use-english 深度整合（《一千小时》《人人都能用英语》与跟读训练工作台） | verified | [0015-everyone-can-use-english](tasks/0015-everyone-can-use-english/README.md) |
| 知识点关联按需展开、聚焦子图与个人关系维护 | verified | [0016-knowledge-relation-expansion](tasks/0016-knowledge-relation-expansion/README.md) |
| 学习概览全量可点击跳转详情与目标页筛选联动 | verified | [0017-dashboard-click-navigation](tasks/0017-dashboard-click-navigation/README.md) |
| 个人档案出生日期自动计算周岁并锁定年龄输入 | verified | [0018-profile-birthdate-auto-age](tasks/0018-profile-birthdate-auto-age/README.md) |
| Go 工具链与依赖升级、CI 门禁补齐 | verified | [0019-toolchain-deps-ci-gates](tasks/0019-toolchain-deps-ci-gates/README.md) |
| 用 ./manager 管理脚本替换 Makefile | in_progress | [0020-manager-script](tasks/0020-manager-script/README.md) |

## 待排期改进

以下各项来自 2026-12-05 的全项目评审，尚未建立任务目录。新建任务时从本表移除对应行，并在任务 `requirements.md` 的背景中引用对应证据。涉及后端代码的项应在 0019 完成后进行，避免与依赖升级冲突；“建议归入”只是分组建议，任务名和序号在建立时确定。

| 优先级 | 改进项 | 现状证据 | 建议归入 |
| --- | --- | --- | --- |
| 高 | 镜像内置配置使用占位密钥，且能通过 release 模式校验 | `Dockerfile:23` 烤入 `config.example.yaml`；`config.go:615` 在 release 模式下只拒绝开发默认密钥 | 交付加固 |
| 高 | 登录接口与 AI、TTS 等高成本接口没有限流 | 全仓没有限流实现；`app.go:315` 的中间件链只有 RequestID、Recovery、AccessLog、CORS | 后端安全加固 |
| 高 | JSON 接口没有全局请求体大小上限 | 只有 `textbook/handler.go:137`、`language/handler.go:315` 两个上传端点使用 `MaxBytesReader` | 后端安全加固 |
| 高 | 令牌无法吊销，改密后旧令牌继续有效 | 无状态 HS256，没有 jti 或黑名单；`user/service.go:422` 的 `ChangePassword` 只更新哈希 | 后端安全加固 |
| 中 | 没有全局安全响应头；`server.mode` 默认 `debug`；`/healthz` 向未认证调用方返回原始错误 | `config.go:236`；`app.go:351` | 后端安全加固 |
| 中 | 插件 registry 的 HTTP 客户端没有整体超时；LIKE 关键字未转义 `%`、`_` | `plugins/registry.go:157`；6 个仓库各有 1 处 | 后端安全加固 |
| 高 | 前端没有 ErrorBoundary；401 只清除 token，不退出登录 | `web/src/App.tsx:126`；`web/src/api/client.ts:124` | 前端健壮性 |
| 中 | 概览、学习记录、掌握度页没有错误态；AI 生成没有超时与取消；闪卡复习失败没有提示 | `web/src/pages.tsx:72`；`web/src/api/client.ts:111`；`web/src/vocab-flashcard.tsx:74` | 前端健壮性 |
| 中 | 生产构建输出 source map；ECharts 全量引入 | `web/vite.config.ts:10`；`web/dist` 中 `.map` 共 15.4MB | 前端健壮性 |
| 中 | 没有 `.dockerignore`；健康检查使用 `alcor version`；部署脚本没有等待与回滚 | `compose.yaml:20`；`scripts/deploy.sh:27` | 交付加固 |
| 中 | 版本号来源不一致；密钥与密码长度阈值不一致 | `manager:10`（`dev`）对 `web/package.json`（0.1.0）；`config.go:612`（16/8）对 `scripts/deploy.sh:16`（32/12） | 交付加固 |
| 中 | 除 `actions/setup-go` 外的 GitHub Actions 未升级到最新大版本，也未按提交哈希固定；CI 不验证 Docker 镜像构建；compose 没有资源限制与备份指引；`web/package.json` 没有 `packageManager` 与 `engines` | `.github/workflows/ci.yml`；`compose.yaml`；`web/package.json` | 交付加固 |
| 中 | `textbook`、`english1000h` 仓库绕过 `database.Conn`；跨模块写入错误被吞；手动同步的 goroutine 脱离生命周期管理 | `textbook/repository.go:32`；`english1000h/service.go:334`；`content/handler.go:169` | 后端可维护性 |
| 中 | N+1 查询与全量加载；交卷使用进程级全局锁；speech 模块直接依赖 language 仓库 | `language/service.go:379`；`study/practice.go:135`；`app.go:135` | 后端可维护性 |
| 中 | 超大函数职责混杂；GORM 日志走独立的 stderr 管道；app 集成测试脚手架重复 | `language/wordbooks.go:753`；`database/database.go:106` | 后端可维护性 |
| 低 | 36 处 `Close` 与打印调用的未检查错误被 0019 的 lint 预设排除，其中写入侧的 `Close` 没有逐处审计 | golangci-lint v2.15.0 不启用预设时的 errcheck 结果，见 [0019 设计](tasks/0019-toolchain-deps-ci-gates/design.md) | 后端可维护性 |
| 中 | 巨型组件与重复的 helper；请求体类型大量使用 `Record<string, unknown>` | `web/src/textbooks.tsx`（45 个 `useState`）；`web/src/api/client.ts`（44 处） | 前端可维护性 |
| 中 | 缺 eslint、prettier；缺组件与 hooks 测试 | `web/` 没有 lint 配置；测试只覆盖纯逻辑模块 | 前端可维护性 |
| 低 | 切换视角后 `pages.tsx`、`profile.tsx` 没有按用户重挂载；登录表单预填 `admin` | `web/src/App.tsx` 的路由里只有 4 个页面带 `key={activeUser?.id}`；`web/src/pages.tsx:53` | 前端可维护性 |
| 低 | README「规格与契约」只列出 6/18 个任务；没有 LICENSE、CHANGELOG、SECURITY.md | `README.md:201` | 仓库卫生 |
| 低 | `./manager test` 依赖会改动被跟踪文件的 `gen`；`config.example.yaml` 缺 `cors_origins` | `manager:179` | 仓库卫生 |

## 新任务流程

### 1. 建立任务

创建新的连续序号目录，填写 `README.md`，将状态设为 `draft`。先检查现有实现、测试、参考项目和适用规格，再记录用户可见目标、约束、依赖与风险。

完成条件：任务入口已建立，背景和当前实现已经查清。

### 2. 澄清需求

把影响行为、兼容性、数据、安全、交付范围或验收方式的不确定项集中向用户确认。将用户回答写入 `requirements.md`；可以可靠从现有约定推断的细节直接记录为假设，不为低影响实现细节反复打断用户。

完成条件：需求、非目标、验收标准和仍存在的假设清晰可执行。

### 3. 设计与计划

在 `design.md` 中记录行为、模块边界、数据与兼容性影响、失败场景、安全考虑和技术取舍。在 `plan.md` 中记录：

- 最小可交付切片和实施顺序。
- 明确会新增、修改或删除的文件范围。
- 测试、构建、迁移和人工验收步骤。
- 每个阶段的完成条件、验证命令和 commit 检查点。
- 回滚方式、已知限制和不在本次范围内的工作。

完成条件：另一位工程师仅阅读任务目录即可按计划实施和验收。

### 4. 用户确认闸门

向用户汇报探索结论、需要确认的细节和具体实施计划。获得用户明确同意后，在 `plan.md` 写入确认日期、确认范围和必要备注，并将任务状态更新为 `agreed`。

用户在原始请求中已经明确授权按具体方案实施时，该授权可以作为确认，但仍需先完成并记录方案。需求尚未澄清或方案尚未确认时，不修改业务实现文件。

完成条件：`plan.md` 中存在明确确认记录。

### 5. 持续实施

确认后的方案视为对完整执行周期的授权。将状态更新为 `in_progress`，持续完成代码、测试、文档和必要的本地验证，不在每个小步骤重复请求确认，也不在只完成分析或部分实现时停止。

只有以下情况需要暂停并再次询问用户：

- 实际需要的范围相对已确认方案发生实质变化。
- 出现方案未覆盖的破坏性操作、真实部署、外部写入或其他高风险动作。
- 必须由业务方选择且无法从现有约定安全推断。

普通编译错误、测试失败和可诊断的实现问题由执行者持续排查解决，并同步更新 `implementation.md`。

每个计划阶段完成时执行一次提交检查点：

1. 运行该阶段约定的聚焦验证。
2. 更新 `implementation.md` 和必要的规格状态。
3. 检查工作区与暂存区，只纳入该阶段相关文件，保留用户或其他任务的无关修改。
4. 创建一个可独立理解和回退的本地 commit，再开始下一阶段。
5. 把 commit SHA 和验证结果记录到 `implementation.md`。

默认 commit 格式为 `type(scope): summary`，正文可补充 `Spec: <任务目录名>`。阶段提交只保存本地代码，不代表允许 push、tag、部署或发布；这些操作仍需用户另行明确要求。

完成条件：确认范围内的文件变更全部完成，没有已知的必做实现项遗留。

### 6. 验证与交付

执行 `plan.md` 中约定的检查，将命令、结果、环境、人工验收证据、限制和残余风险写入 `verification.md`。验证通过后将状态更新为 `verified`；用户完成业务验收或明确结束后可更新为 `closed`。

完成条件：实现、规格、状态和验证证据一致，并向用户报告完成内容与剩余限制。

## 计划确认记录格式

每个 `plan.md` 使用以下字段：

```markdown
## 用户确认

- 状态：pending | confirmed | superseded
- 确认日期：YYYY-MM-DD
- 确认范围：一句话描述用户同意实施的边界
- 依据：用户明确回复或原始请求中的直接授权
- 范围变化：无，或链接到后续确认记录
```
