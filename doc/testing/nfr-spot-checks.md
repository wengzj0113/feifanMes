# 非功能抽检（性能 / 安全 / 兼容）

不要求首日全覆盖；每项 **设门槛 + 工单跟踪**，失败则阻断发布或记技术债。

## 性能（Spot）

| 场景 | 门槛示例 | 工具 |
|------|----------|------|
| 工单列表首屏 | LCP 或接口 P95 小于团队约定阈值 | Lighthouse CLI / 后端 pprof |
| 大量导出（若有） | 超时小于 N 秒，内存不明显飙升 | 手工 + 监控 |

## 安全（Spot）

| 场景 | 期望 |
|------|------|
| 改 URL 中工单 ID | 返回 403/404，前端无敏感详情 |
| 无 Token 调 API | 401 |
| 登录暴力尝试 | 后端限流或锁定（若有） |

## 兼容（Spot）

| 周期 | 内容 |
|------|------|
| 发布候选 | 除 CI Chromium 外，抽跑 WebKit 或 Firefox（Playwright project） |
| H5 | 真机 Safari/Chrome 各一条冒烟 |

## 无障碍（与 E2E 共用）

登录页与 P0 表单：`getByRole` 可定位即具备基础键盘路径；详见 [e2e-testid-conventions.md](e2e-testid-conventions.md)。
