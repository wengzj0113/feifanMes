import { test, expect } from '@playwright/test';
import { mockInspectionSubmitOk, mockOrderDetailOk } from './helpers';

test.describe('MES 全面E2E自动化测试 - 工单全生命周期', () => {
  test('工单池 -> 质检提交流程（H5）', { tag: '@full' }, async ({ page }) => {
    await mockInspectionSubmitOk(page);
    await mockOrderDetailOk(page);
    await page.goto('/inspection/123', { waitUntil: 'domcontentloaded' });
    await expect(page.getByText(/质检判定/)).toBeVisible({ timeout: 15000 });

    await page.getByRole('button', { name: /扫码/ }).click();
    await expect(page.getByText('扫码成功')).toBeVisible({ timeout: 10000 });

    await page.getByTestId('qc-pass-1').click();
    await page.getByTestId('qc-pass-2').click();
    await page.getByTestId('qc-pass-3').click();

    await page.fill('textarea', 'E2E 全流程');
    await page.getByRole('button', { name: '提交质检结果' }).click();
    await expect(page).toHaveURL(/\/orders/, { timeout: 15000 });
  });

  test('开发服务器可访问（KPI/健康检查占位）', { tag: '@smoke' }, async ({ request, baseURL }) => {
    const res = await request.get(baseURL ?? 'http://localhost:5174/');
    expect(res.ok()).toBeTruthy();
  });
});
