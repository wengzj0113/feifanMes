import type { Page } from '@playwright/test';

/** Playwright 部分请求 URL 为相对路径，必须带 base 才能解析 pathname */
function pathnameOf(reqUrl: string): string {
  try {
    return new URL(reqUrl, 'http://playwright.route').pathname;
  } catch {
    return '';
  }
}

/** 拦截质检 POST …/api/v1/inspections/:id/inspect */
export async function mockInspectionSubmitOk(page: Page) {
  await page.route('**/api/v1/inspections/**', async (route) => {
    const req = route.request();
    if (req.method() !== 'POST') {
      await route.continue();
      return;
    }
    const path = pathnameOf(req.url());
    if (!/\/api\/v1\/inspections\/\d+\/inspect$/.test(path)) {
      await route.continue();
      return;
    }
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({ code: 0, message: 'ok', data: {} }),
    });
  });
}

/** 固定工单详情 GET …/api/v1/orders/:id（纯数字 id，不含 pool） */
export async function mockOrderDetailOk(page: Page) {
  await page.route('**/api/v1/orders/**', async (route) => {
    const req = route.request();
    if (req.method() !== 'GET') {
      await route.continue();
      return;
    }
    const path = pathnameOf(req.url());
    if (!/^\/api\/v1\/orders\/\d+$/.test(path)) {
      await route.continue();
      return;
    }
    await route.fulfill({
      status: 200,
      contentType: 'application/json',
      body: JSON.stringify({
        code: 0,
        data: {
          orderNo: 'WO-E2E-001',
          title: 'E2E 工单',
          priority: 7,
          requireInspection: true,
        },
      }),
    });
  });
}

/**
 * 工单池 GET …/pool + 抢单 POST …/:id/grab
 * 与其它对 orders API 的 page.route 并存时，请合并为单一路由或使用 mockH5OrdersExhaustive；
 * 勿依赖多个 handler 之间用 continue() 串联（Playwright 会继续发往网络）。
 */
export async function mockPoolListOk(page: Page) {
  await page.route('**/api/v1/orders/**', async (route) => {
    const req = route.request();
    const u = req.url();
    if (req.method() === 'GET' && /\/api\/v1\/orders\/pool(\?|\/|$)/.test(u)) {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          code: 0,
          data: [
            { id: 101, order_no: 'WO-2026-0101', title: '精密轴承装配', status: 2, priority: 10, plan_qty: 100 },
            { id: 102, order_no: 'WO-2026-0102', title: '外壳阳极氧化', status: 2, priority: 8, plan_qty: 50 },
            { id: 103, order_no: 'WO-2026-0103', title: '线束压接检验', status: 2, priority: 5, plan_qty: 200 },
          ],
          total: 3,
        }),
      });
      return;
    }
    if (req.method() === 'POST' && /\/api\/v1\/orders\/\d+\/grab(\?|$)/.test(u)) {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ code: 0, message: 'ok', data: {} }),
      });
      return;
    }
    await route.continue();
  });
}

/**
 * 单一路由处理工单池 + 详情 + 抢单，避免对 orders API 重复 register 时 continue() 跳过详情 Mock。
 */
export async function mockH5OrdersExhaustive(page: Page) {
  await page.route('**/api/v1/orders/**', async (route) => {
    const req = route.request();
    const u = req.url();
    const path = pathnameOf(u);
    if (req.method() === 'GET' && /\/api\/v1\/orders\/pool(\?|\/|$)/.test(u)) {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ code: 0, data: [], total: 0 }),
      });
      return;
    }
    if (req.method() === 'GET' && /^\/api\/v1\/orders\/\d+$/.test(path)) {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          code: 0,
          data: {
            orderNo: 'WO-E2E-001',
            title: 'E2E 工单',
            priority: 7,
            requireInspection: true,
          },
        }),
      });
      return;
    }
    if (req.method() === 'POST' && /\/api\/v1\/orders\/\d+\/grab(\?|$)/.test(u)) {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ code: 0, message: 'ok', data: {} }),
      });
      return;
    }
    await route.continue();
  });
}

/** GET 工单详情返回错误（用于加载失败 / 空态 Toast） */
export async function mockOrderDetailFailed(page: Page, status = 500) {
  await page.route('**/api/v1/orders/**', async (route) => {
    const req = route.request();
    if (req.method() !== 'GET') {
      await route.continue();
      return;
    }
    const path = pathnameOf(req.url());
    if (!/^\/api\/v1\/orders\/\d+$/.test(path)) {
      await route.continue();
      return;
    }
    await route.fulfill({
      status,
      contentType: 'application/json',
      body: JSON.stringify({ code: 1, message: 'mock load failure' }),
    });
  });
}

/** POST 质检提交返回错误 */
export async function mockInspectionSubmitFailed(page: Page, status = 500) {
  await page.route('**/api/v1/inspections/**', async (route) => {
    const req = route.request();
    if (req.method() !== 'POST') {
      await route.continue();
      return;
    }
    const path = pathnameOf(req.url());
    if (!/\/api\/v1\/inspections\/\d+\/inspect$/.test(path)) {
      await route.continue();
      return;
    }
    await route.fulfill({
      status,
      contentType: 'application/json',
      body: JSON.stringify({ code: 1, message: 'mock inspect failure' }),
    });
  });
}
