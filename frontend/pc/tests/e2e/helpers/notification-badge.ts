import type { Page } from '@playwright/test';

/**
 * 读取头部通知角标数字；无可见角标时视为 0（Ant Design Badge 在 count=0 时常不渲染数字节点）
 */
export async function readHeaderUnreadBadge(page: Page): Promise<number> {
  const badge = page.getByTestId('layout-notifications-wrap').locator('.ant-badge-count');
  if (!(await badge.isVisible().catch(() => false))) {
    return 0;
  }
  const raw = (await badge.innerText()).trim();
  if (raw.includes('+')) {
    const n = parseInt(raw.replace(/\D/g, ''), 10);
    return Number.isFinite(n) ? n : 0;
  }
  const n = parseInt(raw, 10);
  return Number.isFinite(n) ? n : 0;
}
