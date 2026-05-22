# 测试体系文档索引

本目录落实「PC + H5 + 后端」测试到位策略：可追溯矩阵、角色与数据、分层回归与非功能抽检。

| 文档 | 说明 |
|------|------|
| [traceability-matrix.md](traceability-matrix.md) | 路由/功能 × 测试层级 × 优先级 |
| [roles-and-tenants.md](roles-and-tenants.md) | 角色、租户、权限与深链用例清单 |
| [environment-and-data.md](environment-and-data.md) | CI Mock / 预发真实 API、种子与隔离 |
| [backend-integration-gate.md](backend-integration-gate.md) | Go 分层门禁与网关联调清单 |
| [regression-tiers.md](regression-tiers.md) | 冒烟、nightly、发布检查单 |
| [nfr-spot-checks.md](nfr-spot-checks.md) | 性能/安全/兼容抽检门槛 |
| [e2e-testid-conventions.md](e2e-testid-conventions.md) | `data-testid` 与可访问名约定 |
| [pc-core-e2e.md](pc-core-e2e.md) | PC 真实 API 核心链路（`test:e2e:core`、环境变量与 CI） |

根目录 [README.md](../../README.md) 中的 H5 / PC E2E 段落可与 `npm run test:e2e`、`test:e2e:smoke`、`test:e2e:core` 一并使用。
