import { test, expect } from '@playwright/test';
import {
  mockInspectionSubmitOk,
  mockOrderDetailOk,
  mockPoolListOk,
} from './helpers';

test.describe.configure({ mode: 'serial' });

test.describe('H5 质检判定页 E2E', () => {
  test.beforeEach(async ({ page }) => {
    await mockOrderDetailOk(page);
    await mockInspectionSubmitOk(page);
    await page.goto('/inspection/123', { waitUntil: 'domcontentloaded' });
  });

  test('扫码 → 三项合格 → 提交 → 提示成功并跳转工单列表', async ({ page }) => {
    await expect(page.getByText(/质检判定/)).toBeVisible({ timeout: 15000 });

    await page.getByRole('button', { name: /扫码/ }).click();
    await expect(page.getByText('扫码成功')).toBeVisible({ timeout: 8000 });

    await page.getByTestId('qc-pass-1').click();
    await page.getByTestId('qc-pass-2').click();
    await page.getByTestId('qc-pass-3').click();

    await page.locator('textarea').fill('E2E 全流程备注');
    await page.getByRole('button', { name: '提交质检结果' }).click();

    await expect(page.getByText('质检通过！工时已计入')).toBeVisible({ timeout: 8000 });
    await expect(page).toHaveURL(/\/orders/, { timeout: 15000 });
  });

  test('未完成全部检验项时提交按钮不可用', async ({ page }) => {
    await expect(page.getByText(/质检判定/)).toBeVisible({ timeout: 15000 });
    await page.getByTestId('qc-pass-1').click();
    await expect(page.getByRole('button', { name: '提交质检结果' })).toBeDisabled();
  });

  test('进度条在扫码后可见', async ({ page }) => {
    await expect(page.getByText(/质检判定/)).toBeVisible({ timeout: 15000 });
    await expect(page.locator('.adm-progress-bar')).toBeVisible();
    await page.getByRole('button', { name: /扫码/ }).click();
    await expect(page.getByText('扫码成功')).toBeVisible({ timeout: 8000 });
    await expect(page.locator('.adm-progress-bar')).toBeVisible();
  });

  test('小屏下质检页标题可见', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 667 });
    await expect(page.getByText(/质检判定/)).toBeVisible({ timeout: 15000 });
  });
});

test.describe('H5 工单池 E2E', () => {
  test('高优先级（紧急）展示与抢单', { tag: '@smoke' }, async ({ page }) => {
    await mockPoolListOk(page);
    await page.goto('/orders/pool', { waitUntil: 'domcontentloaded' });

    await expect(page.getByText('紧急')).toBeVisible({ timeout: 15000 });
    await page.getByRole('button', { name: /抢\s*单/ }).first().click();
    await expect(page.getByText('抢单成功！')).toBeVisible({ timeout: 8000 });
  });
});
