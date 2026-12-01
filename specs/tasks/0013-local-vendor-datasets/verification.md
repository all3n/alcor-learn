# 验证记录

- 当前状态：`draft`（待确认实施后记录验证证据）

## 计划执行的验证项

1. 验证 `data/vendor/lilinji/English` 与 `data/vendor/Badestrand/russian-dictionary` 浅克隆完整性（`git rev-list --count HEAD == 1`）及 `scripts/sync-vendor-datasets.sh` 幂等性。
2. 验证后端 `VendorStore` 对目录遍历、扩展名过滤、`..` 路径穿越和跨目录软链接逃逸的拦截（`-race`）。
3. 验证 `ImportVocabRemote` 在本地存在对应 `data/vendor` 文件时零外网请求直接完成导入。
4. 验证前端本地词库分类筛选、搜索与生产构建。
5. 使用真实 `data/vendor/` 下克隆的词书启动单二进制 `./bin/alcor` 进行真实大词书扫描与毫秒级导入验收。
