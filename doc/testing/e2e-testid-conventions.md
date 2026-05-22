# E2E：`data-testid` 与可访问名约定

## 原则

1. **优先** `data-testid` 定位关键交互（按钮、提交、列表行操作），避免依赖 Ant Design 内部 class。  
2. **同时** 保留可见标签文案，便于 `getByRole('button', { name: /…/ })` 与无障碍抽检一致。  
3. **命名**：`{页面或域}-{组件}-{动作或序号}`，全小写短横线，例如 `login-submit`、`qc-pass-1`。  

## PC 登录页（已实现）

| testid | 元素 |
|--------|------|
| `login-form` | 外层表单区域 |
| `login-input-tenant` | 租户编码 |
| `login-input-username` | 用户名 |
| `login-input-password` | 密码 |
| `login-submit` | 提交按钮 |

## PC 布局 / 核心 E2E（已实现）

| testid | 元素 |
|--------|------|
| `layout-notifications-wrap` | 头部通知角标外层 |
| `layout-btn-notifications` | 铃铛按钮 |
| `wo-create-input-title` | 新建工单标题输入框 |
| `wo-create-submit` | 新建工单提交按钮 |

## H5 登录页（完整 App 模式）

| testid | 元素 |
|--------|------|
| `h5-login-submit` | 登录按钮 |
| `h5-login-demo` | 体验登录 |

## H5 质检页（已有）

| testid | 元素 |
|--------|------|
| `qc-pass-{id}` / `qc-fail-{id}` | 检验项按钮 |

## Ant Design Select（PC）

E2E 打开下拉后，在 `.ant-select-dropdown` 内 `getByText` 选择项；勿依赖选项 DOM 层级细节。

## 扩展

新增 P0 页面时在本文件追加一行表格，并在 PR 中附带对应 Playwright 断言。  
