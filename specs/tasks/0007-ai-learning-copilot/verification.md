# 验证计划

## 单元测试与集成测试

- 配置与密钥替换测试（使用 `t.TempDir()` 中的模拟文件，绝不读取真实 `~/.config/alcor-learn/config.secret`）：
  - `${env:DEEPSEEK_API_KEY}` 在环境变量存在时优先使用环境变量值。
  - 环境变量未定义时，从 `config.secret`（`KEY=VALUE`）中读取对应 key 替换。
  - 环境变量与 `config.secret` 均未定义时，`config.Load` 直接返回错误（仅含变量名，不含任何敏感值），使进程退出。
  - `llm` 下按 `provider` 第一层解析出 `provider/model` 列表（如 `deepseek/deepseek-chat`）。
- AI 模块与个人 Profile 上下文测试：
  - 验证生成请求自动携带当前视角用户的年龄、学习阶段（如小学生 vs 成人）、学习目标、知识掌握度及英语/俄语词汇量与语法得分。
  - 验证个人报告（`personal_report`）、智能学习计划（`study_plan` 含可执行任务项）、语言专项辅导（`language_coach`）与自定义分析（`custom_analysis`）生成、持久化与列表查询。
  - 验证家庭视角切换（`X-Act-As-User`）下的报告/计划归属隔离与只读权限保护。

## 实际执行证据（2026-12-01）

| 检查 | 结果与证据 |
| --- | --- |
| 配置与密钥 | `go test ./internal/config` 通过：默认用户配置发现、环境优先、空环境回退、同目录优先、默认目录回退、缺失值失败、引号/换行字面值、类型错误不回显及拒绝在配置键中插入密钥。所有密钥均为测试目录中的模拟数据。 |
| AI 核心 | `go test ./internal/modules/ai` 通过：四类生成、完整计划天数校验、清除模型伪造完成状态及记录 ID、按用户隔离、重复记账、上游错误脱敏、取消、响应大小和截断检测。 |
| HTTP 与家庭权限 | `TestAIFamilyPerspectiveAndPlanActions` 通过：少儿画像、成人英语/俄语指标注入，报告所属身份隔离，陪伴只读账号禁止生成、修改、删除，计划项转记录幂等。 |
| 全量回归 | `make test` 通过，包含全部 Go 包、OpenAPI 生成与 TypeScript 检查。 |
| 静态检查 | `cd server && go vet ./...` 通过。 |
| 前端与单二进制 | `pnpm -C web build`、`make build VERSION=test-ai-copilot` 通过。AI 页面独立 chunk 约 7 kB。 |
| 数据库迁移 | 对独立 SQLite 验收库执行二进制 `migrate up → down → status → up → status`，V5 从 applied 回退为 pending 再恢复 applied；既有四个迁移保持 applied。 |

## 真实进程接口验收

- 应用：`bin/alcor --config /tmp/alcor-ai-acceptance/config.yaml serve`，地址 `http://127.0.0.1:18140`。
- 模拟模型：本地 `http://127.0.0.1:18141/v1/chat/completions`，模型标识 `fixture/acceptance-model`；仅使用人工构造的测试画像与模拟 Key。
- 独立数据库：`/tmp/alcor-ai-acceptance/acceptance.db`，不会修改用户现有数据库。
- 健康检查返回 `ok`，`/ai` 返回嵌入的 SPA，模型列表包含完整标识且不含 Key 或服务地址。
- 保存成人画像，应用英语和俄语模板，预览包含两个语种。
- 四类报告均通过真实应用进程调用本地模拟模型生成、保存；列表查询返回四条报告。
- 同一个计划任务重复执行“完成并记入学习记录”，学习记录总数仍为一条；报告删除返回 204。
- 优雅停止并重启新构建进程后，历史报告保留；7、14、30 天计划分别生成 7、14、30 条任务。
- 当前验收实例保留运行，账号为测试管理员 `admin`，密码为 `admin-pass-123`。这是本地模拟模型验收实例。

## 验收边界

- 未读取、打印或暴露用户真实 `config.secret`；未向真实模型服务发送个人数据。实际 Provider 的凭据、可用性及生成质量需要在用户配置后使用时确认。
- 浏览器工具返回连接宿主不可用，未完成桌面或手机截图、可视交互验收。构建、类型检查及 HTTP 流程不能替代视觉验收；此限制保留在交付记录。
- 构建仍有既存的主包大于 500 kB 提示；无构建错误。
- 没有推送、部署、发布或打标签。
