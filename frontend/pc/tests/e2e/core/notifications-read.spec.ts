import { test, expect } from '@playwright/test';
import { isPcCoreE2EConfigured, loginPcCore } from '../helpers/core-login';
import { navigateViaSiderMenu } from '../helpers/menu-nav';
import { readHeaderUnreadBadge } from '../helpers/notification-badge';

test.describe('PC 核心：通知已读与头部角标联动 @core', () => {
  test.beforeEach(() => {
    test.skip(!isPcCoreE2EConfigured(), '需配置 E2E_PC_USERNAME、E2E_PC_PASSWORD（可选 E2E_PC_TENANT）');
  });

  test('通知消息 → 标记已读 → 刷新后角标递减', async ({ page }) => {
    await loginPcCore(page);

    const before = await readHeaderUnreadBadge(page);
    test.skip(before === 0, '当前账号无未读通知，跳过角标递减断言（可制造一条未读后重跑）');

    await navigateViaSiderMenu(page, ['通知消息']);

    await page.getByRole('button', { name: '标记已读' }).first().click();

    await page.reload({ waitUntil: 'domcontentloaded' });
    await expect(page.locator('.ant-layout-sider')).toBeVisible({ timeout: 15000 });

    await expect
      .poll(async () => readHeaderUnreadBadge(page), { timeout: 30000 })
      .toBeLessThan(before);
  });
});
