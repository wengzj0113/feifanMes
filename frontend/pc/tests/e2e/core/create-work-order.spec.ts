import { test, expect } from '@playwright/test';
import { isPcCoreE2EConfigured, loginPcCore } from '../helpers/core-login';
import { navigateViaSiderMenu } from '../helpers/menu-nav';

test.describe('PC 核心：菜单进入新建工单并联动列表 @core', () => {
  test.beforeEach(() => {
    test.skip(!isPcCoreE2EConfigured(), '需配置 E2E_PC_USERNAME、E2E_PC_PASSWORD（可选 E2E_PC_TENANT）');
  });

  test('工单管理 → 新建工单 → 提交后在工单列表可见', async ({ page }) => {
    const uniqueTitle = `CoreE2E-${Date.now()}`;

    await loginPcCore(page);
    await navigateViaSiderMenu(page, ['工单管理', '新建工单']);

    await page.getByTestId('wo-create-input-title').fill(uniqueTitle);
    await page.getByTestId('wo-create-submit').click();

    await expect(page.getByText('创建成功')).toBeVisible({ timeout: 20000 });
    await expect(page).toHaveURL(/\/work-orders$/);

    await expect(page.getByText(uniqueTitle).first()).toBeVisible({ timeout: 20000 });
    await expect(page.locator('.ant-layout-content').getByText(/工单列表/, { exact: false }).first()).toBeVisible();
  });
});
