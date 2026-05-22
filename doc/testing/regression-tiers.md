# 回归分层：冒烟 / nightly / 发布

## 冒烟（Smoking，目标约 10 分钟内）

**触发**：每次 MR 或 main push（可按团队调整为定时）。

**命令**

```powershell
# H5
Set-Location d:\claudecode\feifanMES\frontend\h5
npm run test:e2e:smoke

# PC
Set-Location d:\claudecode\feifanMES\frontend\pc
npm run test:e2e:smoke
```

**内容**：仅运行带注解 **`@smoke`** 的用例（DevServer 可达、登录页渲染、Auth 重定向、H5 工单池抢单等）。

## PC 核心链路（真实 API，可选）

**触发**：Nightly、预发或手动 workflow（需密钥与可达后端）。

**命令**

```powershell
Set-Location d:\claudecode\feifanMES\frontend\pc
$env:E2E_PC_USERNAME='...'
$env:E2E_PC_PASSWORD='...'
npm run test:e2e:core
```

**说明**：菜单导航 + 表单提交 + 列表/角标联动；详见 [pc-core-e2e.md](pc-core-e2e.md)。

## Nightly 全量 E2E

**触发**：每日定时或每周。

**命令**

- **PC Mock 侧**：`frontend/pc` 下 `npm run test:e2e` 等价于 `--project=chromium-mock`（穷举 `@full` + 冒烟 `@smoke`，不传 grep 即全跑 mock 目录）。
- **PC + 核心**：`npm run test:e2e:all`（mock 后再跑 core；core 无账号时为 skipped）。
- **H5**：`frontend/h5` 下 `npm run test:e2e`（仍含 `@full` / `@smoke` 等）。

**环境**：优先在 **预发真实 API** 跑 core 子集（配置见 [environment-and-data.md](environment-and-data.md)）。

## 发布前检查单（手工 + 探索性）

自动化全绿后仍建议：

1. **双端登录**：各用一个真实账号走一条主路径（池 → 详情 → 报工/质检）。  
2. **字典/下拉**：随机打开 1～2 个 PC 表单，确认选项非空。  
3. **多角色**：若本期改权限，按 [roles-and-tenants.md](roles-and-tenants.md) 抽一条验证。  
4. **探索性测试**：30～60 分钟，不设脚本，专注「别扭」交互与边界。  
