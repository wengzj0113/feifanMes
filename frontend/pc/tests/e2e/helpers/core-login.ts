import type { Page } from '@playwright/test';
import { expect } from '@playwright/test';

/** 是否已配置 PC 核心 E2E 账号（否则 @core 用例应 skip） */
export function isPcCoreE2EConfigured(): boolean {
  return Boolean(process.env.E2E_PC_USERNAME?.trim() && process.env.E2E_PC_PASSWORD?.trim());
}

/** 使用真实 /api/v1（Vite proxy）登录，依赖环境变量 */
export async function loginPcCore(page: Page): Promise<void> {
  const tenant = process.env.E2E_PC_TENANT?.trim() || 'default';
  const username = process.env.E2E_PC_USERNAME!.trim();
  const password = process.env.E2E_PC_PASSWORD!.trim();

  await page.goto('/login', { waitUntil: 'domcontentloaded' });
  await page.getByTestId('login-input-tenant').fill(tenant);
  await page.getByTestId('login-input-username').fill(username);
  await page.getByTestId('login-input-password').fill(password);
  await page.getByTestId('login-submit').click();
  await expect(page).toHaveURL(/\/dashboard/, { timeout: 30000 });
}
