# 后端分层门禁与网关联调清单

## 门禁命令

### 单服务（日常）

在各服务目录：

```powershell
go test ./... -count=1
```

### 仓库批量（脚本）

在项目根目录：

```powershell
Set-Location d:\claudecode\feifanMES
.\deploy\scripts\run-all-go-tests.ps1
```

脚本会遍历 `services/*` 下含 `go.mod` 的目录并执行 `go test ./...`。

**go.work**：工作区文件为 [services/go.work](../../services/go.work)。未列入 `use` 的模块（如 `process-engine`）在脚本中会设置 `GOWORK=off` 再执行测试，避免 `directory prefix does not contain modules listed in go.work` 错误。

## 分层含义

| 层级 | 内容 | 本仓库现状 |
|------|------|------------|
| UT | 领域逻辑、状态机、校验 | 如 `order-center/internal/biz` |
| IT | 连 MySQL/Redis 的仓库测试 | 按需引入；未全局强制 |
| HTTP | `httptest` 或真实监听 | 按需 |

## 网关与用户中心（联调清单）

发布前或疑难排查时核对：

1. **api-gateway**：`/api/v1/dicts` 等路由已编入当前二进制（README「PC 端字典 404」节）。  
2. **user-center**：`GET /api/v1/dicts`、部门树等与 PC `departmentApi`/`dictApi` 一致。  
3. **order-center**：工单创建、池、抢单、质检接口与 H5/PC axios 路径一致。  

可选 HTTP 核对脚本：根 README 中的 `verify-dept-tree-api.ps1`、`rebuild-gateway-and-user-center.ps1`。
