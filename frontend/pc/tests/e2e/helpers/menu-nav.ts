import type { Page } from '@playwright/test';
import { expect } from '@playwright/test';

/**
 * 侧栏最后一级菜单文案 → 期望 URL（与 MainLayout menuItems / App 路由一致）
 */
export const MENU_LAST_LABEL_PATH: Record<string, RegExp> = {
  工作台: /\/dashboard$/,
  工单列表: /\/work-orders$/,
  新建工单: /\/work-orders\/create$/,
  抢单池: /\/work-orders\/pool$/,
  质检管理: /\/quality$/,
  报工管理: /\/report$/,
  工时管理: /\/hours$/,
  通知消息: /\/notifications$/,
  用户管理: /\/users$/,
  角色管理: /\/users\/roles$/,
  部门管理: /\/departments$/,
  物料管理: /\/materials$/,
  字典管理: /\/dicts$/,
  系统设置: /\/settings$/,
};

/**
 * 按侧栏可见文案依次点击（含子菜单：先父后子），并等待最后一级对应路由。
 */
export async function navigateViaSiderMenu(page: Page, labels: string[]): Promise<void> {
  if (labels.length === 0) throw new Error('navigateViaSiderMenu: labels 不能为空');
  const last = labels[labels.length - 1];
  const urlRe = MENU_LAST_LABEL_PATH[last];
  if (!urlRe) {
    throw new Error(`未知菜单末项 "${last}"，请在 MENU_LAST_LABEL_PATH 中补充`);
  }

  const sider = page.locator('.ant-layout-sider');
  await expect(sider).toBeVisible({ timeout: 15000 });

  for (const label of labels) {
    await sider.getByText(label, { exact: true }).click();
  }

  await expect(page).toHaveURL(urlRe, { timeout: 25000 });
}
