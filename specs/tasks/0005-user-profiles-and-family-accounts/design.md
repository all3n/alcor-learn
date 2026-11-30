# 架构设计

## 模块边界与数据模型

### 1. 用户档案扩展（`users` 表新增字段）

在新的版本化迁移 `m20261130_0003_user_profiles_family.go` 中扩展 `users` 表：

- `birth_date` (`string`, `YYYY-MM-DD`, 可选)：用于计算精确年龄，也可直接展示年龄。
- `age` (`int`, 可选)：直接填写的年龄（若填写了 `birth_date` 则优先按出生日期计算或同步）。
- `learner_stage` (`string`, `size:32`)：学习阶段/身份，如 `preschool`（学龄前）、`primary`（小学）、`middle`（中学）、`adult`（成人/职场）等。
- `grade_or_title` (`string`, `size:64`)：具体年级或职业头衔（如“三年级”、“后端工程师”）。
- `learning_goal` (`string`, `size:512`)：当前学习目标。
- `focus_domain_ids_json` (`text`)：用户勾选关注的知识领域 ID 列表（为空时展示该用户可见的全部领域）。
- `focus_topics_json` (`text`)：用户关注的内容发现主题列表（如 `["english", "math"]`）。
- `managed_by_user_id` (`*uint64`, `index`)：若为家长创建的子账号，记录主监护人 ID；免密子账号不可直接通过密码登录，直到设置密码。

### 2. 家庭/关联用户与分享链接（`user_relations` 与 `user_share_links`）

- `user_relations` 表（多对多授权关联）：
  - `id` (`uint64`, PK)
  - `child_user_id` (`uint64`, UniqueIndex `uk_rel_child_guardian`)：被关联的目标用户（如小孩）
  - `guardian_user_id` (`uint64`, UniqueIndex `uk_rel_child_guardian`)：获得授权的家人用户
  - `relation_label` (`string`, `size:32`)：关系称谓（如“爸爸”、“妈妈”、“外婆”、“自己关联”）
  - `permission` (`string`, `size:16`)：`guardian`（可读写管理）或 `viewer`（只读查看）
  - `created_by` (`uint64`)
  - `created_at` / `updated_at`

- `user_share_links` 表（分享授权链接）：
  - `id` (`uint64`, PK)
  - `token` (`string`, `size:64`, UniqueIndex)：高熵随机 Token（URL 安全）
  - `target_user_id` (`uint64`, Index)：被分享的小孩/子用户 ID
  - `created_by_user_id` (`uint64`)：创建分享的监护人或本人 ID
  - `permission` (`string`, `size:16`)：授予的权限（`viewer` 或 `guardian`）
  - `default_relation_label` (`string`, `size:32`)：默认关系标签（如“家人”）
  - `max_uses` (`int`)：最大可用次数（默认 5，0 表示不限）
  - `used_count` (`int`)：已使用次数
  - `expires_at` (`time.Time`, Index)：过期时间
  - `revoked_at` (`*time.Time`)：撤销时间
  - `created_at` (`time.Time`)

### 3. 用户视角切换与 `X-Act-As-User` 鉴权机制

为了支持家人在界面上一键切换到小孩视角，且不破坏现有模块（`dashboard`、`knowledge`、`learning`、`mastery`、`content`）的接口契约：

- 在 `authn.Principal` 中保留真实登录用户 `ActorID`（或 `UserID` 为当前生效的目标用户 ID，`ActorID` 为实际登录人 ID，`ActAsPermission` 为 `self | guardian | viewer | admin`）。
- 在 `middleware.Authenticate` 中：
  1. 解析 Bearer JWT 得到登录用户 `actor`。
  2. 检查请求头 `X-Act-As-User`（若存在且不等于 `actor.UserID`）：
     - 查询 `user.Service.CheckActAsPermission(ctx, actor, targetUserID)`。
     - 若无关联且非 `admin`，直接返回 `403 Forbidden`。
     - 若有关联，但权限为 `viewer` 且当前 HTTP 方法不是 `GET` / `HEAD` / `OPTIONS`，返回 `403 Forbidden（只读视角无法修改数据）`。
     - 校验通过后，将 `CurrentPrincipal(c).UserID` 设为 `targetUserID`，同时保留 `ActorID = actor.UserID`（`/admin/*` 路由始终校验真实登录人 `actor.Role == admin`，防止通过切换视角越权）。

### 4. 自定义学习领域与科目（`knowledge_domains` 归属与可见性）

- `knowledge_domains` 表新增 `owner_user_id`（`*uint64`，`nil` 或 `0` 表示全局公共领域，非空表示某用户自定义的专属领域/科目）。
- 移除全局 `name` 唯一索引对不同用户的冲突（或在业务层按 `(owner_user_id, name)` 判重），允许不同用户各自创建同名或专属领域（如小孩创建“语文”、“数学”、“英语”，大人创建“工作架构”、“专业英语”）。
- 普通用户在当前视角下既可以创建/管理归属于当前视角用户（`owner_user_id = currentUserID`）的自定义领域与知识点，也可以选用系统公共领域，并在个人档案中设置 `focus_domain_ids` 进行聚焦过滤。
- 提供预设模板接口 `POST /profile/apply-template`（如 `child_k12` 一键初始化小孩的“语文、数学、英语、科学”领域及示例知识点；`adult_career` 一键初始化成人的“工作业务、专业技术、职场英语”领域及示例知识点）。
