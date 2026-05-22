# 非凡 MES（feifanMES）

多租户制造执行系统：工单、质检、工时、绩效、通知等微服务 + PC（Ant Design）与 H5（Ant Design Mobile）前端。设计文档见 `doc/` 与 `PRD-非凡qw小工单系统-v4.0-完整版.md`。

## 仓库结构

| 目录 | 说明 |
|------|------|
| `services/` | Go 微服务（api-gateway、order-center、data-center、user-center、notification-center、process-engine） |
| `frontend/pc` | 管理端 React + Vite |
| `frontend/h5` | 移动端 React + Vite + antd-mobile |
| `api/` | Protobuf 定义 |
| `deploy/` | Docker、K8s、SQL 迁移脚本 |
| `doc/` | 技术方案、评审与对齐报告（含 `doc/review/代码对齐审查报告-v3.0.md`） |
| `.cursor/tours/` | CodeTour：核心对齐走读（状态机、工时、暂停、KPI 等） |

## 环境要求

- Go 1.21+（将 `GOPATH/bin` 或本机 `go` 加入 PATH）
- Node.js 18+、npm
- MySQL、Redis（运行完整后端时）

## 后端（简要）

### PC 端字典接口 404（`/api/v1/dicts`）

字典由 **user-center** 提供（`/api/v1/dicts`、`/api/v1/dicts/items`），PC 端经 **api-gateway** 转发。若控制台里 `GET .../api/v1/dicts` 一直 404，通常是 **本机正在运行的 Go 可执行文件比仓库代码旧**，路由未编进进程：

| 现象 | 含义 |
|------|------|
| `GET .../api/v1/users` 为 **401**，`GET .../api/v1/dicts` 为 **404** | **api-gateway** 过旧，未注册字典代理 |
| 直连 `http://[::1]:8001/api/v1/dicts` 仍为 **404**（而 `/api/v1/depts/tree` 可 200） | **user-center** 过旧，未注册字典路由 |

（在部分 Windows 环境下 `127.0.0.1:8001` 可能被其他软件占用，排查用户中心请优先试 **IPv6 本机** `[::1]:8001`。）

一次性重新编译网关与用户中心，并各自重启监听 **:8000**、**:8001** 的进程（或 Docker 里对两个服务 `build` + `up`）：

```powershell
Set-Location d:\claudecode\feifanMES
.\deploy\scripts\rebuild-gateway-and-user-center.ps1
```

也可分别执行：`.\deploy\scripts\rebuild-api-gateway.ps1`、`.\deploy\scripts\rebuild-user-center.ps1`。

在仓库根目录或各服务目录下，使用 `go work` 与各服务 `go.mod` 构建/测试，例如：

```powershell
Set-Location d:\claudecode\feifanMES\services\order-center
$env:PATH = "C:\Go\bin;" + $env:PATH
go test ./... -cover
```

（PowerShell 中请用 `;` 连接命令，勿使用 `&&`。）

## PC 前端

```powershell
Set-Location d:\claudecode\feifanMES\frontend\pc
npm install
npm run dev
```

字典接口在开发模式下由 `vite.config.ts` 将 `/api/v1/dicts*` 直接代理至 **user-center :8001**（避免网关二进制过旧时 404）。若本机 `:8001` 在 IPv4 上被其它软件抢占，可在启动前设置：

`$env:VITE_PROXY_USER_CENTER = "http://[::1]:8001"`

## H5 前端

开发服务器固定端口 **5174**（`strictPort: true`，与 Playwright `baseURL` 一致）：

```powershell
Set-Location d:\claudecode\feifanMES\frontend\h5
npm install
npm run dev
```

- 首页：`http://localhost:5174/`
- 工单池/列表：`http://localhost:5174/orders`
- 质检判定：`http://localhost:5174/inspection/{工单ID}`

说明：当 `GET /api/v1/orders/:id` 不可用时，质检页会自动使用**演示工单数据**，便于本地与 E2E。连接 API 网关并配置 Vite 代理后，可切换为真实接口。

## 测试体系文档

端到端策略、可追溯矩阵、角色/租户用例、环境与种子数据、后端门禁及冒烟分层见 **[doc/testing/](doc/testing/README.md)**。

## H5 E2E（Playwright）

```powershell
Set-Location d:\claudecode\feifanMES\frontend\h5
npm install
npx playwright install
npm run test:e2e
npm run test:e2e:smoke
```

## PC E2E（Playwright）

PC 开发服务端口 **3000**（`frontend/pc/vite.config.ts`，与 Playwright `baseURL` 一致）。

```powershell
Set-Location d:\claudecode\feifanMES\frontend\pc
npm install
npx playwright install
npm run test:e2e              # 仅 Mock 工程（穷举 + 冒烟，默认不跑真实 API）
npm run test:e2e:smoke
npm run test:e2e:exhaustive
npm run test:e2e:core        # 真实 API 核心链路（需 E2E_PC_*，见 doc/testing/pc-core-e2e.md）
npm run test:e2e:all         # Mock + core
```

或使用 PowerShell 脚本（**必须在 `frontend/h5` 目录下执行**）：

```powershell
Set-Location d:\claudecode\feifanMES\frontend\h5
.\e2e-test-runner.ps1
```

测试说明：

- `tests/e2e/helpers.ts` 会 Mock `GET /api/v1/orders/*` 与 `POST .../inspections/*/inspect`。
- `tests/e2e/inspection-negative.spec.ts` 覆盖加载失败、提交失败与未完成检验项等负例（`@full`）。
- `npm run test:e2e:smoke` 仅运行带 `@smoke` 的用例（工单池抢单、DevServer 可达等）。
- 检验项按钮带有 `data-testid="qc-pass-{id}"` / `qc-fail-{id}"`，保证自动化稳定。
- 报告：`frontend/h5/playwright-report/index.html`。

## 锂电演示租户初始化（tenant_id = 1）

在已完成 `deploy/scripts/migrations` 全量迁移的数据库上，可单独执行 [deploy/scripts/migrations/V2.1__lithium_tenant1_fix_and_seed.sql](deploy/scripts/migrations/V2.1__lithium_tenant1_fix_and_seed.sql)，用于：

- 将默认租户展示名更新为「锂电化成分容设备有限公司」（`tenant_code` 仍为 `default`）；
- 按 `dept_code` 修正班组部门的父节点（挂到化成/分容/组装车间）；
- 写入车间与维护部、根公司的默认 `dept_role` 绑定；
- 插入一批与 `MATERIAL_CATEGORY` 字典对齐的示例物料。

示例（在项目根目录执行，密码与客户端路径按本机为准；PowerShell 可将密码紧跟在 `-p` 后）：

```powershell
Set-Location d:\claudecode\feifanMES
Get-Content .\deploy\scripts\migrations\V2.1__lithium_tenant1_fix_and_seed.sql | mysql -h 127.0.0.1 -u root -p feifan_mes
```

抽样校验：`department` 中 `TEAM_FORMATION` 的 `parent_id` 应等于 `WS_FORMATION` 对应行的 `id`；`SELECT COUNT(*) FROM material WHERE tenant_id=1` 应不少于脚本中的 SKU 数量。

执行 [deploy/scripts/migrations/V2.2__sync_root_dept_name_with_tenant.sql](deploy/scripts/migrations/V2.2__sync_root_dept_name_with_tenant.sql) 可将租户 1 根部门（`dept_code = FEIFAN`）的 `dept_name` 与 `tenant.tenant_name` 对齐（例如与 V2.1 后的「锂电化成分容设备有限公司」一致）。

### 部门种子与部门树 API 核对

1. **数据库**（确认 V1.6/V2.1 已作用到当前库）：

```powershell
Set-Location d:\claudecode\feifanMES
Get-Content .\deploy\scripts\verify-department-seed.sql | mysql -h 127.0.0.1 -u root -p feifan_mes
```

期望：`tenant_id=1` 的部门行数充足、`FEIFAN` 根节点存在、`TEAM_FORMATION` 的 `parent_id` 与 `WS_FORMATION` 的 `id` 一致（`OK`）。

2. **HTTP**（确认网关返回的 JSON 含 `tree` 数组，且 `tenant_id` 与登录租户一致）：登录 PC 后从浏览器复制 Bearer Token，执行：

```powershell
Set-Location d:\claudecode\feifanMES
$env:FEIFAN_API_TOKEN = '<粘贴 token，不要带 Bearer 前缀>'
.\deploy\scripts\verify-dept-tree-api.ps1
```

未设置 `FEIFAN_API_TOKEN` 时脚本仅打印示例 URL，不报错退出。

user-center 路由为 `GET /api/v1/depts/tree?tenant_id=`；经网关为 `GET /api/v1/departments/tree?tenant_id=`。PC 端 [`departmentApi.tree`](frontend/pc/src/services/api.ts) 使用查询参数 `tenant_id`（来自登录用户的 `tenantId`）并解析响应中的 `tree` 字段。

## 文档与走读

- **CodeTour**：在 VS Code / Cursor 中安装 CodeTour 插件，打开 `.cursor/tours/mes-core-alignment.tour`（含 v3.0 核心后端对齐与 H5/E2E 补充步骤）。
- **AGENTS / 协作约定**：若需为 AI/代理补充项目约定，可在仓库中新增 `AGENTS.md`（按需）。

## 许可证

以项目既有许可证为准；内部文档与脚本请勿外传敏感配置。
