# 验证记录

## 探索证据

- `web/src/pages.tsx` 的 GraphPage 使用 force 图并全量映射节点，无节点点击详情或展开状态。
- `server/internal/modules/knowledge/model.go` 有 parent_id、summary、content 及三种业务关系；graph.go 生成 contains 边，并按可见领域过滤。
- `server/internal/modules/knowledge/handler.go` 已有详情、关系和自定义知识维护接口。
- `server/internal/modules/ai/model.go` 的 GenerateInput 仅四类报告；现有 Artifact 没有练习或知识点专属内容模型。
- `web/src/ai-report.tsx` 已可安全显示 Markdown；外部图片默认仅显示 alt。

## 实施后验证清单

- 图谱转换测试：展开/收起、祖先路径、搜索定位、跨领域、断链、环及节点上限。
- 新增 study 服务及 API 测试：知识可见性、家庭只读、跨用户访问、模型配置/输出异常、超时、生成历史隔离。
- 练习测试：答案键隐藏、客观题评分、简答不误计自动分、错题集、多次作答、提交与记账幂等。
- 图文组件测试：禁止原始 HTML/SVG 执行、协议限制、图片按需加载、替代文字和图注。
- 新迁移在隔离数据库 up/down/up；已有数据库升级及原四类 AI 报告回归。
- `make test`、`make build VERSION=test-knowledge-studio`。
- 浏览器可用时：桌面与窄屏、键盘/触屏、层级与关系切换、详情导航、完整学习闭环、加载与错误状态。

## 阶段 1 结果

- `pnpm -C web test:knowledge`：3 项通过，覆盖逐级展开/收起、搜索路径、断链、循环、跨领域父关系与节点数量限制。
- `pnpm -C web build`：通过，包含 OpenAPI 生成、TypeScript 检查和 Vite 生产构建；原有大分块提示仍存在。
- 本阶段未完成浏览器交互与窄屏视觉验收，后续验证见以下阶段记录。

## 阶段 2 结果

- `go test ./internal/modules/study ./internal/modules/knowledge ./internal/modules/ai ./internal/migration ./internal/app`：通过。
- 覆盖模型解读格式/断链示意图拒绝、失败不保存、未知模型、超时、知识可见性、跨用户访问、家庭只读和图片字段保留/清空。
- `pnpm -C web test:knowledge`：5 项通过，包含图片默认不加载、危险协议拒绝、固定 SVG 文本转义和文字版替代；测试串行运行，避免 Vite 测试服务端口竞争。
- `pnpm -C web build`：通过，包含类型检查；已有大分块提示仍存在。
- fixture Provider 由 httptest 提供，未使用真实密钥或真实付费模型。浏览器视觉和实际点击仍待阶段 4 检查。

## 阶段 3 结果

- `go test ./internal/modules/study ./internal/app`：通过，覆盖练习生成输出校验、客观题评分、简答不误计自动分、答案/解析不提前泄露、错误答案与未知题号拒绝。
- 相同幂等键并发提交 5 次仅一条 attempt；相同键改变答案返回冲突，新键可独立重做。简答自评持久化，不能改客观题判分。
- 家庭视角完整 API 流程通过：生成→作答→错题自评→主动记账；重复交卷及记账只生成一条作答和一条学习记录，掌握度未自动写入。只读家庭成员的三类写操作均拒绝。
- 知识点迁到其他人的私有领域后，历史详情与列表均不可见；源知识删除后，已保存练习仍可阅读/作答并记账，不再绑定不存在的知识点。
- `pnpm -C web test:knowledge`：5 项通过；`pnpm -C web build`：通过。
- 浏览器库存查询仍返回连接宿主不可用，无实际点击或桌面/手机截图证据。

## 阶段 4 结果（2026-12-01）

- `make test`：通过，包含 Go 全套测试（部分使用缓存）、OpenAPI 生成、TypeScript 检查、4 项 Markdown 测试与 6 项图谱/图文测试。
- `make build VERSION=test-knowledge-studio COMMIT=97144ff-task0009-final`：通过，包含锁文件安装、生产前端构建、静态资源嵌入和 CGO 禁用的 Go 二进制；额外 commit 标识表示阶段 4 工作区代码，最终实例在本地提交后注入最终提交号。
- `go test ./internal/migration`：通过，新增旧版本数据库中已有知识正文的升级、回滚与再次升级数据保留测试。
- `go test -race ./internal/modules/study`：通过，包含并发重试用例。
- 安装时有现有 Node url.parse 弃用、esbuild 安装脚本被忽略提示；Vite 提示已有两个大分块，均未阻断构建。知识工作台独立路由分块约 35.73 kB，gzip 12.88 kB，另复用 Markdown/图文等共享分块。

### 本地运行验收

- 页面：`http://127.0.0.1:18142/graph`；测试账号 `admin`，密码 `admin-pass-123`。只绑定本机回环地址。
- 配置与数据库：`/tmp/alcor-study-acceptance.22nF2J/config.yaml`、`acceptance.db`；模拟模型脚本 `provider.mjs` 监听 18143。未读取真实 config.secret、未使用真实模型密钥、未改动其他测试服务。
- `/healthz` 返回 200；页面与知识工作台懒加载 JS 返回 200，并与本次 `web/dist` 文件逐字节一致。
- 示例知识包含“分数 → 分数的意义 → 二分之一”和“等值分数”，共有 4 个知识点、3 条层级连接、1 条前置和 1 条延伸关系。
- 四种模式生成解读并读取历史成功，生成结果均有 3 个示意节点与 2 条边；3/5/10 题均覆盖三种题型，生成响应无答案或解析字段。
- 3 题作答结果客观题 1/2，简答 correct=null；简答标记复习后共 2 题待巩固。重复交卷只保留一条 attempt，重复记账只保留一条学习记录；掌握度未自动写入。
- 真实模型出题的事实准确性与教学质量不属于这些 fixture 验证的证明范围。

### 浏览器限制

- 库存查询返回 `apps=[]`、`browsers=[]`，浏览器连接宿主不可用。
- 未执行页面点击、键盘导航、触屏或桌面/窄屏截图验收；已实现对应交互与响应式样式，当前证据仅包括自动化逻辑/SSR 测试及 HTTP 流程，不能替代视觉验收。
