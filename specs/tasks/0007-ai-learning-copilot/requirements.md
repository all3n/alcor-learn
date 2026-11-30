# 需求与验收

## 背景

系统已经具备个人扩展档案（年龄、阶段、年级/职业、学习目标、家庭子账号视角）、知识图谱与遗忘曲线掌握度、多语种学习指标（英语/俄语词汇量、语法掌握度）以及外部内容发现。现在需要引入 AI（LLM）模块，结合每个账户（包括大人或切换视角后的小孩）的完整个人 Profile 与真实学习数据，提供个人诊断报告、智能生成学习计划与专项分析建议。

## 用户故事

- **安全配置与密钥解析**：
  - 服务启动时默认自动查找 `~/.config/alcor-learn/config.yaml`（除非通过 `--config` 或 `ALCOR_CONFIG` 显式指定）。
  - 支持在 `config.yaml` 中使用 `'${env:DEEPSEEK_API_KEY}'` 语法引用敏感密钥。
  - 解析 `${env:KEY}` 时：**系统环境变量 `KEY` 优先**；若环境变量未定义，则从 `~/.config/alcor-learn/config.secret`（`KEY=VALUE` 格式）中读取对应 `KEY` 替换；**如果环境变量和 `config.secret` 中都未定义或为空，配置加载直接返回错误并退出程序**。
  - **严格安全保密**：Agent 与服务端日志绝不读取打印或向前端返回 `config.secret` 的任何明文值。
- **Provider / Model 层级与展示**：
  - `config.yaml` 的 `llm` 配置第一层为 `provider`（如 `deepseek`、`openai`、`siliconflow` 等），每个 provider 配置 `base_url`、`api_key` 和可用 `models`。
  - 前端界面显式展示当前使用的模型名称，格式固定为 `provider/model`（例如 `deepseek/deepseek-chat`、`deepseek/deepseek-reasoner`），支持在已配置的多个 `provider/model` 之间切换。
- **结合个人 Profile 的 AI 核心功能**：
  - AI 调用时自动组装当前视角用户（`activeUser`）的完整画像上下文：
    - **个人 Profile**：昵称、年龄、学习阶段（如小学三年级 vs 成人技术负责人）、近期学习目标、关注科目与主题；
    - **知识与掌握度**：已覆盖领域、平均掌握度、薄弱知识点、到期复习清单；
    - **语言学习指标**：在学语种（如英语/俄语）、CEFR 当前与目标等级、综合有效词汇量、待复习单词、语法薄弱专题；
    - **近期学习投入**：近 7/30 天学习时长、连续打卡天数、近期学习记录摘要。
  - 支持四类 AI 核心生成与分析场景：
    1. **个人学情诊断报告（`personal_report`）**：综合评估当前阶段达成度、优势领域、薄弱短板与遗忘风险。
    2. **智能学习计划生成（`study_plan`）**：结合用户年龄阶段（例如给 9 岁小学生的趣味每日 30 分钟语数英计划 vs 给成人工程师的架构+英语/俄语进阶周计划）生成可执行的每日/每周清单与行动项。
    3. **语言专项提升分析（`language_coach`）**：针对用户在学的英语/俄语词汇量差距、语法薄弱点（如俄语六格或英语从句）定制专项训练方案。
    4. **自定义问答与学习诊断（`custom_analysis`）**：用户可输入自定义关注重点或问题，结合自身 Profile 获得针对性解答与规划。
  - 生成的报告和学习计划持久化保存在数据库中，支持查看历史记录、标记计划执行进度或删除，并支持家庭视角切换（父母可为小孩生成少儿学习计划与报告）。

## 非目标

- Agent 绝不读取、打印或暴露用户机器上的 `~/.config/alcor-learn/config.secret` 明文内容。
- API 响应中仅返回 `provider/model` 标识，绝不返回 `api_key` 或内部凭据。

## 验收标准

- `~/.config/alcor-learn/config.yaml` 与 `~/.config/alcor-learn/config.secret` 解析逻辑符合规范：`${env:KEY}` 优先取环境变量，次取 `config.secret`，两者皆无时启动直接报错退出。
- `llm` 配置第一层为 `provider`，前端界面清晰显示 `provider/model` 并支持选择。
- AI 生成请求包含当前视角用户的 Profile（年龄、阶段、年级/职业、学习目标）及知识/语言指标，小孩视角与成人视角生成的报告和计划风格、内容与各自 Profile 匹配。
- 支持历史报告与学习计划的保存、列表查看、详情查看和删除。

## 已确认需求细节（2026-11-30）

1. **`llm` 配置 YAML 结构**：支持 `llm.<provider>` 作为第一层（包含 `base_url`、`api_key: '${env:DEEPSEEK_API_KEY}'`、`model` / `models`），前端统一显示为 `provider/model`（如 `deepseek/deepseek-chat`）。
2. **AI 模块功能扩展范围**：包含四大能力 + 行动闭环——**个人学情诊断报告**、**智能阶段学习计划（带可勾选任务项并可一键记入学习记录）**、**语言（英语/俄语）专项提升方案**与**自定义 AI 分析**，全部自动结合当前视角用户的年龄、学习阶段等 Profile 信息。
3. **严格安全红线**：服务与 Agent 严禁打印、泄露或读取暴露用户的真实 `~/.config/alcor-learn/config.secret`。
