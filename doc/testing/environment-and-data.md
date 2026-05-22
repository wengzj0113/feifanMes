# CI Mock、预发真实 API、种子数据与隔离

## 双轨策略

| 轨道 | 用途 | 前端 | 后端 |
|------|------|------|------|
| **A：CI + Mock** | MR 快速门禁 | Playwright `page.route` 拦截 API（见 `frontend/h5/tests/e2e/helpers.ts`） | `go test ./...`（不依赖真实 DB 亦可跑 UT） |
| **B：预发 + 真实 API** | 下拉有选项、字典、网关路由 | `baseURL` 指向预发；**关闭 route Mock** 或通过 env 切换 | 网关 `:8000`、user-center、order-center 可用 |

## 环境变量约定（建议）

在 CI 或本地 `.env.local`（勿提交密钥）中可使用：

| 变量 | 含义 |
|------|------|
| `CI` | 为 `true` 时 Playwright 强制拉起 webServer、固定 workers（已有） |
| `FEIFAN_E2E_REAL_API` | 非空时 E2E **不注册** Mock，走真实代理（需在脚本分支实现） |
| `FEIFAN_E2E_BASE_URL` | 覆盖默认 `http://localhost:5174` / PC `3000` |
| `FEIFAN_E2E_USER` / `FEIFAN_E2E_PASSWORD` / `FEIFAN_E2E_TENANT` | 预发登录账号（仅 nightly，勿写入仓库） |
| `E2E_PC_USERNAME` / `E2E_PC_PASSWORD` / `E2E_PC_TENANT` | PC **`test:e2e:core`** 专用（与 Playwright `chromium-core` 工程配套，见 [pc-core-e2e.md](pc-core-e2e.md)） |

PC 开发代理默认 `vite` → `http://localhost:8000`（[vite.config.ts](../../frontend/pc/vite.config.ts)）；用户中心 IPv6 说明见根 README。

## 种子数据

- **SQL 迁移**：`deploy/scripts/migrations/`（含锂电租户示例脚本）。  
- **原则**：幂等、可重复执行；预发库定期从模板恢复或按 `test_run_id` 软隔离。  
- **并行 Job**：不同流水线使用不同租户后缀或专用测试租户，避免争夺「池里最后一条工单」。

## 清理

- E2E 创建的数据：命名前缀 `e2e_` + 时间戳，便于批次删除。  
- 抢单类：优先使用专用测试工单 ID 段，避免污染演示租户生产数据。  
