import { test, expect } from '@playwright/test';
import { setupPcAuthenticatedExhaustivePage } from './pc-helpers';

/**
 * 一次性穷举：App 内全部业务路由可访问、主框架渲染、无白屏。
 * API 由 pc-helpers Mock；不替代业务断言深度的单测/集成测。
 */
const AUTHENTICATED_ROUTES: { path: string; titleFragment: string }[] = [
  { path: '/dashboard', titleFragment: '今日工单' },
  { path: '/work-orders', titleFragment: '工单列表' },
  { path: '/work-orders/create', titleFragment: '新建工单' },
  { path: '/work-orders/pool', titleFragment: '抢单池' },
  { path: '/work-orders/1', titleFragment: '工单信息' },
  { path: '/quality', titleFragment: '质检管理' },
  { path: '/report', titleFragment: '报工管理' },
  { path: '/hours', titleFragment: '工时管理' },
  { path: '/users', titleFragment: '用户管理' },
  { path: '/users/roles', titleFragment: '角色管理' },
  { path: '/departments', titleFragment: '部门管理' },
  { path: '/materials', titleFragment: '物料管理' },
  { path: '/dicts', titleFragment: '字典列表' },
  { path: '/notifications', titleFragment: '通知消息' },
  { path: '/notifications/templates', titleFragment: '通知模板管理' },
  { path: '/settings', titleFragment: '系统设置' },
];

test.describe('PC 穷举页面巡检', { tag: '@full' }, () => {
  test.beforeEach(async ({ page }) => {
    await setupPcAuthenticatedExhaustivePage(page);
  });

  for (const { path, titleFragment } of AUTHENTICATED_ROUTES) {
    test(`可访问 ${path}`, async ({ page }) => {
      await page.goto(path, { waitUntil: 'domcontentloaded' });
      await expect(page.locator('.ant-layout').first()).toBeVisible({ timeout: 20000 });
      await expect(page.getByText(titleFragment).first()).toBeVisible({ timeout: 10000 });
      await expect(page.locator('#root')).not.toBeEmpty();
      await expect(page.getByText(/Failed to resolve|does not provide an export/i)).toHaveCount(0);
    });
  }
});
