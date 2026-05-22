import { test, expect } from '@playwright/test';
import {
  mockH5OrdersExhaustive,
  mockInspectionSubmitOk,
} from './helpers';

/**
 * 一次性穷举：H5 当前路由表下全部 path 可访问、#root 有内容、无白屏。
 * 与业务深度断言并存；API 由 helpers Mock。
 */
const H5_ROUTES: { path: string; urlPattern: RegExp; heading: RegExp }[] = [
  { path: '/', urlPattern: /\/orders\/pool$/, heading: /暂无待领取|加载中/ },
  { path: '/orders/pool', urlPattern: /\/orders\/pool$/, heading: /暂无待领取|加载中/ },
  { path: '/orders', urlPattern: /\/orders$/, heading: /暂无待领取|加载中/ },
  { path: '/inspection/123', urlPattern: /\/inspection\/123/, heading: /质检判定/ },
];

test.describe('H5 穷举路由巡检', { tag: '@full' }, () => {
  test.beforeEach(async ({ page }) => {
    await mockH5OrdersExhaustive(page);
    await mockInspectionSubmitOk(page);
  });

  for (const { path, urlPattern, heading } of H5_ROUTES) {
    test(`可访问 ${path === '/' ? '/' : path}`, async ({ page }) => {
      await page.goto(path, { waitUntil: 'domcontentloaded' });
      await expect(page).toHaveURL(urlPattern);
      await expect(page.getByText(heading).first()).toBeVisible({ timeout: 15000 });
      await expect(page.locator('#root')).not.toBeEmpty();
      await expect(page.getByText(/Failed to resolve|does not provide an export/i)).toHaveCount(0);
    });
  }
});
