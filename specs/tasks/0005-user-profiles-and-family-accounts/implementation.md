# 实现记录

## 当前状态

任务进入 `in_progress` 阶段，正在按五阶段计划推进。

## 阶段状态

| 阶段 | 状态 | Commit |
| --- | --- | --- |
| 探索、需求澄清与方案确认 | 完成 | 待记录 |
| 阶段 1：数据库迁移与用户档案/家庭关联模型 | 完成 | 待记录 |
| 阶段 2：视角切换中间件与自定义学习领域/科目 | 进行中 | - |
| 阶段 3：OpenAPI 契约与 HTTP 接口 | 待开始 | - |
| 阶段 4：前端个人中心、家庭分享、视角切换与自定义学科界面 | 待开始 | - |
| 阶段 5：文档与端到端验证 | 待开始 | - |

## 阶段 1 变更记录

- 新增 `server/internal/migration/m20261130_0003_user_profiles_family.go` 并注册至 `migration.go`，扩展 `users` 表（`birth_date`、`age`、`learner_stage`、`grade_or_title`、`learning_goal`、`focus_domain_ids_json`、`focus_topics_json`、`managed_by_user_id`）和 `knowledge_domains` 表（`owner_user_id`），新建 `user_relations` 与 `user_share_links` 表。
- 扩展 `server/internal/modules/user/` 模型、仓储与服务：支持扩展 Profile 读写、免密/设密双模式子账号创建与管理、家人分享授权链接（生成、预览、接受、过期/次数校验、撤销）以及 `ResolveActAs` 视角权限解析。
- 新增 `server/internal/modules/user/service_test.go` 并更新 `migration_test.go`、`authn_test.go`，全部通过。
