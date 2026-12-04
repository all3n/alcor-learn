# 0018 验证记录

## 自动化验证命令与结果

1. **后端周岁精度单元测试**：
   - `cd server && go test -v ./internal/modules/user/... -run TestEffectiveAgeAt`：8/8 子用例全部 `PASS`（0.015s），覆盖跨闰年 3 月 1 日、2 月 29 日在平年 2 月 28 日/3 月 1 日、生日前一天、未来日期与空/非法日期回退。
2. **全量前后端回归（`make test`）**：
   - `cd server && go test ./...`：全部测试包通过（`app` 4.971s，`modules/user` 0.479s）。
   - `pnpm -C web typecheck`：0 错误通过。
   - `pnpm -C web test:profile-age`：3/3 用例通过（0.194s）。
   - `pnpm -C web test:dashboard`（4/4）、`test:ai-report`（4/4）、`test:knowledge`（7/7）、`test:study-plan`（4/4）、`test:pronunciation`（8/8）、`test:vocab-books`（8/8）、`test:textbooks`（2/2）、`test:english-1000h`（2/2）：全部通过。
3. **前端生产打包（`pnpm -C web build`）**：
   - 4090 modules transformed，5.23s 完成构建。

## 残余风险与说明

- 本次任务未自动重编或重启运行在 `127.0.0.1:18137` 的服务（`PID 40838`）；如需在线体验该改动，可按需运行 `make build` 并重启服务。
