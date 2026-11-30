# Alcor Learn

个人学习档案、知识图谱与掌握度评估系统。后端使用 Go + Gin + GORM，前端使用 React + Ant Design + ECharts，默认 SQLite，也支持 MySQL 与 PostgreSQL。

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
- HTTP 契约：`api/openapi.yaml`

接口变更顺序为：更新规格和 OpenAPI -> 生成前端类型 -> 更新实现与测试。
