# PC 核心链路 E2E（混合模式 · 真实 API）

与 **Mock 穷举/冒烟**（`chromium-mock` 工程）分离，`chromium-core` 工程通过 Vite 代理调用真实网关（默认 `vite.config.ts` 将 `/api` 转发至 `http://localhost:8000`，可按环境修改）。

## 命令

在 [`frontend/pc`](../../frontend/pc) 目录：

| 脚本 | 说明 |
|------|------|
| `npm run test:e2e` | 仅 **`chromium-mock`**（穷举 + 冒烟，不依赖后端账号） |
| `npm run test:e2e:core` | 仅 **`chromium-core`**（需账号与环境） |
| `npm run test:e2e:all` | 依次跑 mock + core 两个 project |

单个文件示例：

```powershell
Set-Location d:\claudecode\feifanMES\frontend\pc
$env:E2E_PC_USERNAME='your_user'
$env:E2E_PC_PASSWORD='your_secret'
$env:E2E_PC_TENANT='default'   # 可选，默认 default
npm run test:e2e:core
```

未设置 `E2E_PC_USERNAME` / `E2E_PC_PASSWORD` 时，核心用例会 **skipped**，便于在无后端仓库的 CI 中默认绿灯。

## 环境变量

| 变量 | 必填 | 说明 |
|------|------|------|
| `E2E_PC_USERNAME` | 是 | 登录用户名 |
| `E2E_PC_PASSWORD` | 是 | 登录密码 |
| `E2E_PC_TENANT` | 否 | 租户编码，默认 `default` |

可参考仓库内 [`frontend/pc/.env.e2e.example`](../../frontend/pc/.env.e2e.example)；本地可复制为 `.env.e2e` 后由 shell 导入（Playwright 不会自动读取 `.env`，需自行 `dotenv` 或导出变量）。

## 用例与断言

| 文件 | 行为 |
|------|------|
| `tests/e2e/core/create-work-order.spec.ts` | 侧栏 **工单管理 → 新建工单**，填写标题提交；断言成功提示与 **工单列表** 出现该标题 |
| `tests/e2e/core/notifications-read.spec.ts` | 若头部 **未读角标 > 0**：进入 **通知消息**，对一条未读点 **标记已读**，刷新后期望角标递减；若无未读则 skip |

辅助函数：`tests/e2e/helpers/menu-nav.ts`（按侧栏文案导航）、`core-login.ts`、`notification-badge.ts`。

## 前置条件

1. **后端**：网关/API 可达且与 Vite 代理一致（默认本机 `8000`）。
2. **数据**：新建工单依赖租户下部门树、物料等接口可用（若后端校验必填字段失败，用例会失败而非跳过）。
3. **通知用例**：至少存在一条未读通知；否则该条用例 skip。

更通用的租户、种子与隔离策略见 [environment-and-data.md](environment-and-data.md)。

## CI 建议

- **MR / main**：只跑 `npm run test:e2e`（mock），避免缺少密钥或后端时阻塞。
- **Nightly / 手动**：在有密钥与预发环境的 job 中跑 `npm run test:e2e:core` 或 `test:e2e:all`。

详见 [regression-tiers.md](regression-tiers.md)。
