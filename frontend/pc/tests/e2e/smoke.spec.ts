import { test, expect } from '@playwright/test';

test.describe('PC 冒烟 @smoke', () => {
  test('登录页渲染且表单控件可用', { tag: '@smoke' }, async ({ page }) => {
    await page.goto('/login', { waitUntil: 'domcontentloaded' });
    await expect(page.getByText('非凡MES')).toBeVisible();
    await expect(page.getByTestId('login-form')).toBeVisible();
    await expect(page.getByTestId('login-input-tenant')).toBeVisible();
    await expect(page.getByTestId('login-input-username')).toBeVisible();
    await expect(page.getByTestId('login-input-password')).toBeVisible();
    await expect(page.getByTestId('login-submit')).toBeEnabled();

    await page.getByTestId('login-input-tenant').fill('default');
    await page.getByTestId('login-input-username').fill('e2e-user');
    await expect(page.getByTestId('login-input-username')).toHaveValue('e2e-user');
  });

  test('未登录访问业务路由重定向到登录页', { tag: '@smoke' }, async ({ page }) => {
    await page.goto('/dashboard', { waitUntil: 'domcontentloaded' });
    await expect(page).toHaveURL(/\/login$/);
  });
});
