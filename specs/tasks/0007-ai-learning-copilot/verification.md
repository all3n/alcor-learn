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
