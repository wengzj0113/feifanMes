# 可追溯矩阵（需求/路由 × 测试层级 × 优先级）

**对齐来源**：PRD、`doc/`、[`.cursor/tours/`](../../.cursor/tours/) 走读、各服务路由与 OpenAPI（若有）。

**图例**

- **UT**：Go 单元/领域测试  
- **IT**：HTTP 集成（单服务或连 DB）  
- **API**：经网关脚本/契约校验  
- **E2E**：Playwright（Mock 或真实环境）  
- **手工**：发布前检查单或探索性测试  

**优先级**：P0 发布阻断，P1 迭代补齐，P2 按需。

---

## PC（`frontend/pc`，入口 [App.tsx](../../frontend/pc/src/App.tsx)）

| 路由 | 功能概要 | P | UT | IT/API | E2E | 备注 |
|------|----------|---|-----|--------|-----|------|
| `/login` | 登录 | P0 | — | API | E2E 冒烟 | `login-submit` testid |
| `/dashboard` | 仪表盘 | P1 | — | API | 可选 | 需登录态 Mock 或种子账号 |
| `/work-orders` | 工单列表 | P0 | — | API | P1 | |
| `/work-orders/create` | 新建工单 | P0 | — | API | P1 | 表单/字典依赖后端 |
| `/work-orders/pool` | 工单池 | P0 | — | API | P1 | |
| `/work-orders/:id` | 工单详情 | P0 | 可选 | API | P1 | |
| `/quality` | 质检 | P0 | — | API | P1 | |
| `/report` | 报工 | P0 | — | API | P1 | |
| `/hours` | 工时 | P1 | — | API | P2 | |
| `/users` | 用户 | P1 | — | API | P2 | |
| `/users/roles` | 角色 | P1 | — | API | P2 | 与权限矩阵联动 |
| `/departments` | 部门树 | P1 | — | API | P2 | 已有 HTTP 核对脚本 |
| `/materials` | 物料 | P1 | — | API | P2 | |
| `/dicts` | 字典 | P0 | — | API | P2 | README 网关/用户中心对齐 |
| `/notifications` | 通知 | P2 | — | API | 手工 | |
| `/notifications/templates` | 通知模板 | P2 | — | API | 手工 | |
| `/settings` | 设置 | P2 | — | — | 手工 | |

**AuthGuard**：未登录访问受保护路由 → `/login`（E2E 冒烟已覆盖）。

---

## H5（`frontend/h5`，入口 [main.tsx](../../frontend/h5/src/main.tsx) → [routes.tsx](../../frontend/h5/src/routes.tsx)）

当前打包入口为 **简化路由**（工单池/质检）；完整 Tab 应用见 [App.tsx](../../frontend/h5/src/App.tsx)（HashRouter），矩阵两行并存。

### 简化路由（当前 E2E 默认）

| 路由 | 功能 | P | E2E | 备注 |
|------|------|---|-----|------|
| `/orders/pool`、`/orders` | 工单池 | P0 | 冒烟 @smoke | Mock 池列表+抢单 |
| `/inspection/:id` | 质检判定 | P0 | 全量 | Mock 详情+提交 |
| `/` | 重定向池 | P0 | — | |

### 完整 H5 App（Hash `#/…`，用于真机/后续 E2E）

| 路由 | 功能 | P | E2E |
|------|------|---|-----|
| `#/login` | 登录 | P0 | P1 + testid |
| `#/pool` | 池 | P0 | 与简化路由等价场景 |
| `#/task`、`#/task/:id` | 任务 | P0 | P1 |
| `#/report`、`#/scan` 等 | 报工/扫码 | P1 | P2 |

---

## 后端（`services/*`）

| 领域 | P | UT（示例） | IT/API |
|------|---|------------|--------|
| order-center 工单状态机 | P0 | `internal/biz` 生命周期测试 | 网关脚本 |
| user-center 登录/字典 | P0 | 按需 | `GET /api/v1/dicts` |
| api-gateway 路由 | P0 | — | 与 README 重建脚本一致 |

---

## 维护方式

1. 新增页面：在本表增一行，填默认 P1/P2，并在 PR 中注明测试类型。  
2. P0 无自动化时：标注「手工 + 原因」，并在 `regression-tiers.md` 检查单体现。  
