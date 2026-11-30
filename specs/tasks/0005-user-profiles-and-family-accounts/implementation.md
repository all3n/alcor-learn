# 实现记录

## 当前状态

全部五个计划阶段已完成实现并验证通过，任务状态更新为 `verified`。

## 阶段状态

| 阶段 | 状态 | Commit |
| --- | --- | --- |
| 探索、需求澄清与方案确认 | 完成 | `919ea21` |
| 阶段 1：数据库迁移与用户档案/家庭关联模型 | 完成 | `919ea21` |
| 阶段 2：视角切换中间件与自定义学习领域/科目 | 完成 | `400c306` |
| 阶段 3：OpenAPI 契约与 HTTP 接口 | 完成 | `e2e3003` |
| 阶段 4：前端个人中心、家庭分享、视角切换与自定义学科界面 | 完成 | `0d74ab0` |
| 阶段 5：文档与端到端验证 | 完成 | `e7d7b12` |

## 阶段 1 变更记录

- 新增 `server/internal/migration/m20261130_0003_user_profiles_family.go` 并注册至 `migration.go`，扩展 `users` 表（`birth_date`、`age`、`learner_stage`、`grade_or_title`、`learning_goal`、`focus_domain_ids_json`、`focus_topics_json`、`managed_by_user_id`）和 `knowledge_domains` 表（`owner_user_id`），新建 `user_relations` 与 `user_share_links` 表。
- 扩展 `server/internal/modules/user/` 模型、仓储与服务：支持扩展 Profile 读写、免密/设密双模式子账号创建与管理、家人分享授权链接（生成、预览、接受、过期/次数校验、撤销）以及 `ResolveActAs` 视角权限解析。
- 新增 `server/internal/modules/user/service_test.go` 并更新 `migration_test.go`、`authn_test.go`，全部通过。

## 阶段 2 变更记录

- 升级 `server/internal/middleware/auth.go` 支持 `X-Act-As-User` 请求头：校验登录用户对目标用户的关联权限（`viewer` 仅允许读取，`guardian` 允许读写），并保证 `/admin` 路由仅校验实际登录者身份。
- 扩展 `server/internal/modules/knowledge/` 支持用户专属领域与知识点（`owner_user_id`）、少儿（`child_k12`：英语/数学/语文）与成人（`adult_career`：工作/算法/职场英语）快捷学科模板，以及按当前视角用户过滤知识图谱与学习概览。

## 阶段 3 变更记录

- 更新 `api/openapi.yaml` 并生成 `web/src/api/schema.d.ts`。
- 扩展 `server/internal/modules/user/handler.go` 暴露 `/family/accounts`、`/family/children`、`/family/relations/:id`、`/family/shares`、`/family/shares/preview/:token`、`/family/shares/accept` 等接口。
- 扩展 `server/internal/modules/knowledge/handler.go` 暴露 `/knowledge/custom/domains`、`/knowledge/custom/points` 与 `/knowledge/templates/apply` 接口，并按当前视角用户过滤领域与知识点选项。
- 在 `server/internal/app/app_test.go` 新增 `TestFamilySharingPerspectiveAndCustomSubjectsAPI` 端到端集成测试。

## 阶段 4 变更记录

- 升级 `web/src/api/client.ts` 与 `web/src/auth.tsx`：支持 `X-Act-As-User` 请求头、当前有效视角 `activeUser`、读写权限判断 `canWrite` 以及切换视角时的全局 React Query 缓存刷新。
- 新增独立懒加载模块 `web/src/profile.tsx`：实现“个人档案与偏好”、“自定义科目与知识点”（含一键少儿“英语/数学/语文”与成人“工作/算法/职场英语”快捷模板）、“家庭子账号与分享授权”（创建/编辑小孩账号、生成分享链接、复制与撤销、接受家人分享码）以及 `/family/accept` 授权确认页面。
- 升级 `web/src/App.tsx`、`web/src/pages.tsx` 与 `web/src/extensions.tsx`：在顶部导航栏提供视角切换器与子视角提示横幅，概览、图谱、学习记录、掌握度和内容发现全面支持多用户视角与关注主题过滤，后台用户管理支持查看与编辑扩展档案。

## 阶段 5 变更记录

- 修复 SQLite 下带有外键引用的 `knowledge_domains` / `users` 表在回滚 `m20261130_0003_user_profiles_family` 时的列删除方式（使用原生 `ALTER TABLE DROP COLUMN` 代替 GORM 重建表），确保已有业务数据的数据库执行 `migrate up -> down -> up` 完全无损。
- 更新 `README.md`、`specs/README.md` 与 `verification.md`，并使用单二进制真实服务完成父母档案、少儿账号、学科模板与分享链接端到端验证。
