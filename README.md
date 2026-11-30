# Alcor Learn

个人与家庭学习档案、知识图谱、掌握度评估与外部内容发现系统。后端使用 Go + Gin + GORM，前端使用 React + Ant Design + ECharts，默认 SQLite，也支持 MySQL 与 PostgreSQL。

系统支持多用户扩展档案（年龄/阶段/年级/学习目标）、家庭子账号代管与分享链接授权（支持“陪伴只读”与“协同管理”两种权限并在顶栏一键切换小孩/关联用户视角）、用户专属自定义学习科目（如小孩的“英语、数学、语文”，大人的“工作业务、算法、职场英语”）、**多语种学习与六维语言能力衡量（支持英语 English、俄语 Русский 等语种的词汇量 SRS 统计、语法专题掌握度矩阵、听说读写评分与 CEFR 等级目标）**，以及内置内容来源和签名 WASM 动态插件。

## 本地开发

要求 Go 1.22、Node.js 24 和 pnpm 10。

```bash
pnpm -C web install
make test
make dev-server
# 另一个终端
make dev-web
```

开发地址为 `http://127.0.0.1:5173`。首次启动前设置管理员密码，例如：

```bash
export ALCOR_BOOTSTRAP_ADMIN_PASSWORD=admin-pass-123
```

默认 JWT 密钥仅用于 debug 模式，不能用于生产环境。

## 生产构建

```bash
make build VERSION=v0.1.0
./bin/alcor --config config.example.yaml migrate up
./bin/alcor --config config.example.yaml serve
```

`make build` 将 React 产物嵌入 Go 二进制。生产环境必须通过环境变量覆盖 `ALCOR_AUTH_JWT_SECRET` 和 `ALCOR_BOOTSTRAP_ADMIN_PASSWORD`。

## 内容来源

后台“内容渠道”可以配置：

- `builtin.feed`：公共 HTTPS RSS/Atom 地址，支持音频 enclosure。
- `builtin.arxiv`：一个或多个 arXiv 分类及可选关键词。
- 已启用且声明 `source/v1` 能力的动态插件。

每个渠道独立同步和记录失败，默认周期 60 分钟，可配置为 15 分钟至 24 小时。外部请求拒绝私网、loopback、link-local、非 HTTPS 和危险重定向，并限制超时与响应体大小。

## 动态插件

动态插件使用 `wazero` 沙箱，不加载 Go `.so`、原生库或浏览器 JavaScript。插件目录包含：

```text
manifest.json
plugin.wasm
plugin.wasm.sha256
signature.ed25519
```

`manifest.json` 声明插件 ID、语义版本、宿主兼容范围、`alcor-json-v1` ABI、能力、JSON Schema 配置、权限和资源预算。宿主使用配置的 Ed25519 公钥验证签名，插件默认没有文件系统、进程、环境变量或任意网络权限。

在 `config.example.yaml` 的 `plugins.trusted_keys` 配置发布者公钥，在 `plugins.registries` 配置受信任 HTTPS 仓库。自动更新默认是 `manual`；管理员可为单个插件选择 `patch` 或 `minor`，主版本不会自动升级，权限扩大时新版本不会自动激活。

常用 CLI：

```bash
./bin/alcor plugin list
./bin/alcor plugin install ./plugin-package --approve
./bin/alcor plugin install-registry official org.example.source 1.2.0 --approve
./bin/alcor plugin check-update org.example.source
./bin/alcor plugin rollback org.example.source
./bin/alcor content sync 1
```

## 一键部署

```bash
cp .env.example .env
# 编辑 .env，替换两个敏感值
make deploy
```

部署使用 Docker Compose，数据保存在命名卷 `alcor-data`。脚本不会接受示例密钥或过短密码。

## 规格与契约

- 任务规格索引：`specs/README.md`
- 本次项目初始化任务：`specs/tasks/0001-project-initialization/README.md`
- 动态插件与内容渠道任务：`specs/tasks/0004-pluggable-content-sources/README.md`
- 用户档案、家庭子账号与自定义领域视角任务：`specs/tasks/0005-user-profiles-and-family-accounts/README.md`
- 多语种学习与语言能力衡量指标任务：`specs/tasks/0006-language-learning-metrics/README.md`
- HTTP 契约：`api/openapi.yaml`

接口变更顺序为：更新规格和 OpenAPI -> 生成前端类型 -> 更新实现与测试。
