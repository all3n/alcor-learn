# 验证记录

## 单元测试与集成测试

- `TestProfileChildAndShareLinks`（`server/internal/modules/user/service_test.go`）：通过。覆盖个人扩展档案（年龄、出生日期、阶段、年级/职业、学习目标、关注主题）、免密代管子账号创建与登录拦截、监护人设密后登录、分享授权链接生成/预览/接受、最大使用次数限制、防自我绑定、`viewer` 只读与 `guardian` 读写权限隔离、撤销分享链接与解除关联。
- `TestUserCustomDomainsAndTemplates`（`server/internal/modules/knowledge/service_test.go`）：通过。覆盖公共领域与用户私有自定义领域共存、少儿 `child_k12`（英语/数学/语文）与成人 `adult_career`（工作/算法/职场英语）预设模板一键初始化、不同用户同名自定义科目无冲突、非所有者修改/删除拒绝（403）及知识图谱按当前视角用户隔离。
- `TestFamilySharingPerspectiveAndCustomSubjectsAPI`（`server/internal/app/app_test.go`）：通过。覆盖完整 HTTP API 闭环（家长注册与成人领域配置 -> 创建小孩账号 -> `X-Act-As-User` 切换小孩视角初始化少儿学科并代记学习记录 -> 生成只读分享链接 -> 爷爷账号预览并接受链接 -> 爷爷切换小孩视角读取概览/图谱/记录成功、尝试越权写入被 403 拒绝）。
- `TestUpDownRoundTrip`（`server/internal/migration/migration_test.go`）：通过。覆盖全部 3 个版本化迁移的 `up -> down -> up` 往返。

## 构建与真实服务验收（2026-11-30）

- `make test`：通过（OpenAPI 类型生成 `pnpm -C web gen:api`、`go test ./...`、`pnpm -C web typecheck`）。
- `go vet ./...`：通过。
- `make build VERSION=v0.2.0-family`：通过；新增的 `profile` 页面被独立拆分为约 35.9 kB（gzip 11.7 kB）的懒加载 chunk，并嵌入单二进制 `./bin/alcor`。
- 含真实数据的 SQLite 数据库 `./data/test-4c52b9c.db` 执行 `./bin/alcor migrate up -> down -> up`：通过，`20261130_0003_user_profiles_family` 状态依次为 `applied -> pending -> applied`。
- 单二进制在 `http://127.0.0.1:18137` 启动并完成真实 HTTP 验收：
  - 更新家长档案（36 岁、技术负责人）并一键应用 `adult_career` 模板，生成“工作与专业领域”、“算法与前沿技术”、“职场与专业英语”专属领域与知识点。
  - 创建小孩账号“乐乐”（9 岁、小学三年级），通过 `X-Act-As-User: 2` 切换到小孩视角并一键应用 `child_k12` 模板，生成“英语 (少儿)”、“数学 (少儿)”、“语文 (少儿)”专属领域与知识点，与家长成人专属领域互不干扰。
  - 生成外婆只读分享链接并通过 `/api/v1/family/shares/preview/:token` 校验通过。
