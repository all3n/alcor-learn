# 验证计划

## 插件运行时与包管理

- 使用测试信任根验证 SHA-256、Ed25519、插件 ID/版本不可变性和宿主兼容范围。
- 验证未签名、签名错误、hash 错误、不兼容 ABI、未知能力和权限未批准均不能激活。
- 验证超时、取消、内存超限、超大输出、非法宿主函数和插件 trap 被隔离并记录。
- 验证安装、禁用、启用、补丁/次版本更新、主版本阻止、原子激活、失败回滚和卸载引用保护。
- 验证插件默认不能访问文件系统、进程、环境变量、任意网络或其他插件存储。

## Source

- 使用本地固定 fixture 验证 RSS 2.0、Atom、enclosure 音频和 arXiv 数据。
- 验证非法配置、超时、超大响应、错误内容类型和格式错误。
- 验证私网、loopback、link-local、保留地址和危险重定向均被拒绝。
- 使用相同 fixture 验证内置 Source 和 WASM Source 返回一致的规范化结果。

## 同步

- 验证首次同步、重复同步、条目更新、游标更新和运行记录。
- 验证并发实例只能有一个获得渠道租约。
- 验证一个渠道失败不影响其他渠道。
- 验证服务关闭会取消正在进行的同步。

## 接口与权限

- 学习者只能读取启用渠道和内容。
- 管理员可以管理渠道、触发同步和读取运行历史。
- 从内容创建学习记录时复用现有用户归属和知识点校验。

## 完整验证

- `go test ./...`
- `pnpm -C web gen:api`
- `pnpm -C web typecheck`
- `pnpm -C web build`
- SQLite 迁移 up/down/up。
- 本地签名仓库的 install/upgrade/rollback/uninstall 完整流程。
- 单二进制真实服务与浏览器桌面/移动端流程。
- 至少一个真实 RSS/Atom 来源和一个真实 arXiv 查询；失败时记录外部原因，不以 fixture 替代真实源结论。

## 实际结果（2026-11-30）

### 自动化与构建

- `make test`：通过；包含 OpenAPI 类型生成、全部 Go 测试和 TypeScript 类型检查。
- `go vet ./...`：通过。
- `make build VERSION=test-plugin-final`：通过；生成包含扩展页面的 CGO-disabled 单二进制。
- Vite 报告既有主页面 chunk 超过 500 kB；新增扩展页面已独立为约 27 kB chunk，不阻塞交付。

### 插件与同步覆盖

- `TestVerifierAndRuntime`：签名包加载和真实 WASM JSON ABI 调用通过。
- `TestVerifierRejectsTamperingAndUntrustedPublisher`：WASM 篡改和未知发布者均被拒绝。
- `TestRuntimeRejectsImportsAndHonorsTimeout`：未授权导入和超时执行均被终止。
- `TestServiceInstallUpgradeRollbackAndUninstall`：安装、权限批准、升级、回滚、引用保护和卸载通过。
- `TestSelectUpdateRespectsPolicy`、`TestPermissionsExpanded`：补丁/次版本策略和权限扩大闸门通过；`plugins.enabled=false` 阻止动态安装与执行。
- `TestSyncDeduplicatesAndRecordsFailure`、`TestSyncLeaseAndRunnerCancellation`：去重、失败隔离、租约竞争和优雅取消通过。
- `TestPluginsAndContentAPI`：插件 RBAC、渠道 CRUD、内容分页、转学习记录、异步同步和运行记录通过。

### 迁移与真实服务

- 独立 SQLite 数据库完成 `migrate up -> down -> up`；`20261130_0002_plugins_content` 状态依次为 `applied -> pending -> applied`。
- 单二进制在 `127.0.0.1:18139` 启动，登录、插件列表、渠道管理、内容列表和静态扩展资源均返回成功。
- BBC 6 Minute English 官方 RSS 同步成功：读取并新增 200 条内容。
- arXiv `cs.LG` 查询同步成功：读取并新增最新论文 1 条。
- 较宽的 arXiv `cs.LG OR cs.AI` 查询两次在上游响应头阶段超时；单渠道失败被记录，BBC 和主 HTTP 服务不受影响。缩小查询后成功，未以 fixture 冒充真实源结果。

### 残余限制

- 本会话浏览器控制服务两次返回“browser access host unavailable”，无法完成受控桌面/移动截图和像素级重叠检查。真实服务日志确认浏览器曾成功加载主页面、扩展 chunk、插件管理、渠道管理和内容发现 API，但这不能替代视觉截图验收。
- BBC 当前返回的前 200 条未包含可识别的音频 enclosure；音频解析与展示由 RSS/Atom fixture 测试覆盖，真实音频源仍需后续业务验收。
