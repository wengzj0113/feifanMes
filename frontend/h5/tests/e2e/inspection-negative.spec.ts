import { test, expect } from '@playwright/test';
import {
  mockInspectionSubmitFailed,
  mockInspectionSubmitOk,
  mockOrderDetailFailed,
  mockOrderDetailOk,
} from './helpers';

test.describe('H5 质检页 异常与负例', () => {
  test('工单详情加载失败时提示 Toast', { tag: '@full' }, async ({ page }) => {
    await mockOrderDetailFailed(page, 500);
    await page.goto('/inspection/404', { waitUntil: 'domcontentloaded' });
    await expect(page.getByText('加载工单失败')).toBeVisible({ timeout: 10000 });
    await expect(page.getByText('加载中...')).toBeVisible();
  });

  test('质检提交接口失败时提示提交失败', { tag: '@full' }, async ({ page }) => {
    await mockOrderDetailOk(page);
    await mockInspectionSubmitFailed(page, 500);
    await page.goto('/inspection/123', { waitUntil: 'domcontentloaded' });
    await expect(page.getByText(/质检判定/)).toBeVisible({ timeout: 15000 });

    await page.getByRole('button', { name: /扫码/ }).click();
    await expect(page.getByText('扫码成功')).toBeVisible({ timeout: 8000 });

    await page.getByTestId('qc-pass-1').click();
    await page.getByTestId('qc-pass-2').click();
    await page.getByTestId('qc-pass-3').click();

    await page.locator('textarea').fill('负例备注');
    await page.getByRole('button', { name: '提交质检结果' }).click();

    await expect(page.getByText(/提交失败/)).toBeVisible({ timeout: 8000 });
    await expect(page).toHaveURL(/\/inspection\/123/);
  });

  test('未完成全部检验项时提交按钮禁用（与 handleSubmit 前置条件一致）', { tag: '@full' }, async ({
    page,
  }) => {
    await mockOrderDetailOk(page);
    await mockInspectionSubmitOk(page);
    await page.goto('/inspection/123', { waitUntil: 'domcontentloaded' });
    await expect(page.getByText(/质检判定/)).toBeVisible({ timeout: 15000 });

    await page.getByTestId('qc-pass-1').click();
    await expect(page.getByRole('button', { name: '提交质检结果' })).toBeDisabled();
    await expect(page).toHaveURL(/\/inspection\/123/);
  });
});
