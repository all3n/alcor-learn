# 架构设计

## 1. 配置文件与 `config.secret` 解析（严格保密）

### 路径规则
- 当 CLI 未显式传入 `--config` 且环境变量 `ALCOR_CONFIG` 为空时，自动检查 `~/.config/alcor-learn/config.yaml`；若该文件存在则加载它。
- Secret 文件默认路径为 `~/.config/alcor-learn/config.secret`（若指定了自定义 `config.yaml`，优先查找同目录下的 `config.secret`，再回退到 `~/.config/alcor-learn/config.secret`）。

### `KEY=VALUE` 与 `${env:KEY}` 解析规则
1. 解析 `config.secret`：按行读取，忽略空行和 `#` 注释行，支持可选的 `export ` 前缀以及单/双引号包裹的值，解析为内存中的 `map[string]string`（绝不写入日志，错误信息只报告缺失的 `KEY` 名称，绝不打印任何 value）。
2. 在读取 `config.yaml` 文本后，扫描所有 `${env:VAR_NAME}` 占位符：
   - 若 `os.LookupEnv(VAR_NAME)` 存在且非空，使用环境变量值替换；
   - 否则，若 `secrets[VAR_NAME]` 存在且非空，使用 `config.secret` 中的值替换；
   - **否则，立即返回明确错误 `missing required secret or environment variable: VAR_NAME`，使程序直接非零退出**。

## 2. LLM 多 Provider 配置结构

支持 `llm` 下第一层直接是 provider 名称（同时也兼容 `default` / `timeout` 等元字段或 `providers` 子键）：

```yaml
llm:
  default: "deepseek/deepseek-chat"
  timeout: 90s
  deepseek:
    base_url: "https://api.deepseek.com/v1"
    api_key: "${env:DEEPSEEK_API_KEY}"
    model: "deepseek-chat"
    models:
      - "deepseek-chat"
      - "deepseek-reasoner"
  openai:
    base_url: "https://api.openai.com/v1"
    api_key: "${env:OPENAI_API_KEY}"
    models:
      - "gpt-4o-mini"
```

- 统一模型标识：`provider/model`（如 `deepseek/deepseek-chat`）。
- 协议支持：OpenAI 兼容的 `/chat/completions` 接口（DeepSeek、OpenAI、SiliconFlow、Moonshot、通义千问兼容端等均原生支持）。
- 前端接口 `GET /api/v1/ai/models` 仅返回：
  ```json
  {
    "enabled": true,
    "default_model": "deepseek/deepseek-chat",
    "models": [
      { "id": "deepseek/deepseek-chat", "provider": "deepseek", "model": "deepseek-chat" }
    ]
  }
  ```
  绝不包含 `api_key` 或 `base_url` 中的敏感信息。

## 3. 个人 Profile 与全量学习上下文构建（Context Builder）

`ai.Service` 通过窄接口（Ports）读取当前视角用户（`userID`）的画像与学习数据：
- **User Profile**：`display_name`、`age`、`birth_date`、`learner_stage`（学龄前/小学/中学/大学/成人）、`grade_or_title`、`learning_goal`、`focus_topics`、`bio`。
- **Dashboard & Knowledge**：平均掌握度、已跟踪知识点/总知识点、待复习知识点名称、各知识领域的掌握率与薄弱知识点。
- **Language Metrics**：用户在学的所有语种（如英语 `en`、俄语 `ru`）、CEFR 当前与目标等级、综合有效词汇量 vs 目标词汇量、待复习单词、平均语法掌握度及薄弱语法专题名称。
- **Learning Activity**：近 7 天学习分钟数、近 30 天活跃天数、连续学习天数、最近学习记录标题与时长。

Prompt 组装器会根据用户的 `learner_stage` 和 `age` 自动调整沟通语气与规划粒度（例如：对小学生/儿童采用鼓励性、游戏化、短时高频的语数英任务拆解；对成人专业人士采用结构化、工程/学术导向的深度计划）。

## 4. 数据模型（迁移 `m20261130_0005_ai_artifacts.go`）

`ai_artifacts` 表保存生成的个人报告、学习计划与专项分析：
- `id` (`uint64`, PK)
- `user_id` (`uint64`, Index)：归属的视角用户 ID
- `kind` (`string`, `size:32`, Index)：`personal_report`（个人诊断报告）、`study_plan`（智能学习计划）、`language_coach`（语言专项提升）、`custom_analysis`（自定义分析）
- `title` (`string`, `size:256`)
- `provider` (`string`, `size:64`)：如 `deepseek`
- `model` (`string`, `size:128`)：如 `deepseek-chat`
- `model_full_name` (`string`, `size:192`)：如 `deepseek/deepseek-chat`
- `prompt_focus` (`string`, `size:512`)：用户附加的目标或关注点（如“未来两周重点突击俄语六格与英语听力”）
- `profile_snapshot_json` (`type:text`)：生成时的用户 Profile 与关键指标快照（便于对比历史进步）
- `content_markdown` (`type:text`)：AI 生成的结构化报告/计划正文
- `plan_items_json` (`type:text`)：当类型为 `study_plan` 时解析出的可执行任务清单 JSON（支持勾选完成状态并一键记入学习记录）
- `created_at` / `updated_at`

## 5. HTTP 接口

挂载在 `/api/v1/ai`（继承 `Authenticate` 与 `X-Act-As-User` 家庭视角切换）：
- `GET /ai/models`：列出可用 `provider/model` 及默认模型
- `GET /ai/context-preview`：预览当前视角用户将被注入给 AI 的个人 Profile 与学情摘要
- `GET /ai/artifacts`：查询当前视角用户的历史个人报告与学习计划（支持按 `kind` 过滤）
- `GET /ai/artifacts/:id`：查看单篇报告或学习计划详情
- `POST /ai/generate`：调用指定 `provider/model` 生成个人报告、学习计划、语言专项方案或自定义分析
- `PUT /ai/artifacts/:id/plan-items`：更新学习计划中具体任务项的完成状态
- `DELETE /ai/artifacts/:id`：删除报告或学习计划
