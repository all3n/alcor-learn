# 实施计划

## 阶段 1：数据库迁移与用户档案/家庭关联模型

- 新增 `server/internal/migration/m20261130_0003_user_profiles_family.go`，扩展 `users`、`knowledge_domains` 表并创建 `user_relations`、`user_share_links` 表。
- 扩展 `user` 模块的 Model、Repository 和 Service：支持完整 Profile 更新、子用户创建/管理、预设关联关系 CRUD、分享授权链接生成/预览/接受/撤销，以及 `Act-As` 权限校验。
- 完成条件：单元测试覆盖 Profile 字段校验、子账号创建（含免密代管与设密）、分享链接生成/接受/过期/撤销/次数限制、越权拒绝与迁移往返。
- Commit：`feat(user): add extended profiles, child accounts and share links`

## 阶段 2：视角切换中间件与自定义学习领域/科目

- 升级 `authn.Principal` 与 `middleware.Authenticate` 支持 `X-Act-As-User` 请求头，并 enforces `viewer` 只读与 `guardian` 读写隔离，同时保证 `/admin` 路由仅校验真实登录者权限。
- 扩展 `knowledge` 模块支持用户自定义专属领域与知识点（`owner_user_id`）、按当前视角用户及 `focus_domain_ids` 过滤领域/图谱，并提供少儿（语文/数学/英语）与成人（工作/技术/英语）学科预设模板。
- 完成条件：测试覆盖 `X-Act-As-User` 读写权限隔离、用户自定义领域/知识点隔离、学科模板初始化与图谱按用户关注领域展示。
- Commit：`feat(knowledge): support user-scoped custom domains and act-as perspective`

## 阶段 3：OpenAPI 契约与 HTTP 接口

- 更新 `api/openapi.yaml` 并重新生成 `web/src/api/schema.d.ts`。
- 新增/扩展接口：
  - `GET/PUT /auth/profile`（完整个人档案与关注领域配置）
  - `GET/POST /family/children`、`PUT /family/children/:id`（创建与管理关联子账号）
  - `GET /family/members`、`DELETE /family/members/:userId`（查看可切换的关联用户与解除关联）
  - `POST /family/shares`、`GET /family/shares`、`DELETE /family/shares/:id`、`GET /family/shares/preview/:token`、`POST /family/shares/accept`（分享链接全生命周期）
  - `GET/POST/PUT/DELETE /knowledge/custom-domains`、`POST /knowledge/custom-points`、`POST /knowledge/templates/apply`（用户自定义科目、知识点与一键模板）
  - 扩展 `/admin/users` 支持查看和编辑用户扩展 Profile 与家庭关联。
- 完成条件：API 集成测试覆盖完整家庭授权闭环、视角切换下的数据读写与自定义领域管理。
- Commit：`feat(api): expose profile, family sharing and custom subject endpoints`

## 阶段 4：前端个人中心、家庭分享、视角切换与自定义学科界面

- 顶栏增加**视角切换器**（可在“本人”与关联的“小孩/家庭成员”间一键切换）和醒目的视角状态条；`api/client.ts` 自动携带 `X-Act-As-User` 并在切换时刷新所有 React Query 缓存。
- 新增“个人与家庭”页面（`/profile`）：
  - 个人档案编辑（年龄/出生日期、阶段、年级/头衔、学习目标、关注学科领域、一键应用少儿/成人学科模板）。
  - 子用户管理（新建小孩账号、编辑小孩信息与学科配置、一键切换视角）。
  - 家人分享授权（生成分享链接/二维码链接、选择“仅查看”或“协同管理”、复制链接、查看已授权家人与撤销）。
  - 分享链接接受页/弹窗（`/family/accept?token=...`）。
- 升级“知识图谱”与“内容发现”：支持普通用户在当前视角下自定义专属科目/知识点，并按当前视角用户的关注科目过滤。
- 升级后台“用户管理”页面：展示年龄、阶段、关联子用户并支持编辑详细档案。
- 完成条件：`pnpm -C web typecheck` 与 `pnpm -C web build` 通过。
- Commit：`feat(web): add profile center, family perspective switcher and custom subjects`

## 阶段 5：文档与端到端验证

- 更新 `README.md`、本任务 `implementation.md` 与 `verification.md`。
- 执行全量测试、单二进制构建、SQLite 迁移 `up/down/up` 以及真实 HTTP 端到端场景验证（父母创建小孩账号 -> 配置小孩“英语/数学/语文”与大人“工作/英文” -> 生成分享链接 -> 另一家人账号接受链接 -> 切换小孩视角查看与记录学习）。
- Commit：`docs(user): record family accounts and custom subjects verification`

## 预计文件范围

- 新增 `server/internal/migration/m20261130_0003_user_profiles_family.go`
- 修改 `server/internal/migration/migration.go`
- 修改 `server/internal/pkg/authn/authn.go`、`server/internal/middleware/auth.go`
- 修改 `server/internal/modules/user/`（model、repository、service、handler 及测试）
- 修改 `server/internal/modules/auth/auth.go`
- 修改 `server/internal/modules/knowledge/`（model、repository、service、handler、graph 及测试）
- 修改 `server/internal/modules/dashboard/dashboard.go`
- 修改 `server/internal/app/app.go`、`server/internal/app/app_test.go`
- 修改 `api/openapi.yaml`、`web/src/api/schema.d.ts`、`web/src/api/client.ts`
- 修改 `web/src/auth.tsx`、`web/src/App.tsx`、`web/src/pages.tsx`、`web/src/styles.css`，新增 `web/src/profile.tsx`
- 修改 `README.md`、`specs/README.md` 及 `specs/tasks/0005-user-profiles-and-family-accounts/*.md`

## 回滚

- 数据库可通过 `./bin/alcor migrate down` 回滚 `20261130_0003_user_profiles_family`，恢复原有表结构。
- 未携带 `X-Act-As-User` 请求头时，所有认证与业务接口行为与旧版完全兼容。

## 用户确认

- 状态：confirmed
- 确认日期：2026-11-30
- 确认范围：实施用户扩展档案、子账号创建（免密代管与独立密码双模式）、家人分享链接授权（viewer 只读与 guardian 协同管理双权限及撤销）、顶栏视角切换（X-Act-As-User）以及公共领域+用户专属自定义领域+少儿/成人快捷学科模板。
- 依据：用户在需求澄清问答中全部确认推荐选项，并明确选择“确认同意该五阶段方案，请直接持续推进直到完成”。
- 范围变化：无
