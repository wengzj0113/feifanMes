import type { Page } from '@playwright/test';

/** 与 zustand persist `auth-storage` 一致，供受保护路由 E2E */
export async function seedPcE2EAuth(page: Page) {
  await page.addInitScript(() => {
    window.localStorage.setItem(
      'auth-storage',
      JSON.stringify({
        state: {
          token: 'e2e-bearer-token',
          refreshToken: 'e2e-refresh',
          isAuthenticated: true,
          user: {
            id: 1,
            username: 'e2e',
            nickname: 'E2E User',
            tenantId: 1,
            tenantCode: 'default',
            roles: ['admin'],
            permissions: [],
          },
        },
        version: 0,
      }),
    );
  });
}

const WO = {
  id: 1,
  order_no: 'WO-E2E-001',
  orderNo: 'WO-E2E-001',
  order_type: 1,
  orderType: 1,
  title: 'E2E 工单',
  status: 2,
  priority: 5,
  tenant_id: 1,
  tenantId: 1,
  quantity: 1,
  unit: 'pcs',
  rework_count: 0,
  reworkCount: 0,
  version: 1,
  created_at: '2026-01-01T00:00:00Z',
  createdAt: '2026-01-01T00:00:00Z',
  updated_at: '2026-01-01T00:00:00Z',
  updatedAt: '2026-01-01T00:00:00Z',
};

function fulfillJson(data: unknown) {
  return {
    status: 200,
    contentType: 'application/json',
    body: JSON.stringify(data),
  };
}

/**
 * 覆盖 PC 端各页访问时触发的 GET/POST，避免联调真实网关。
 * 路径需与 frontend/pc/src/services/api.ts 中前缀 /api/v1 一致。
 */
export async function installPcExhaustiveApiMocks(page: Page) {
  await page.route(/\/api\/v1\//, async (route) => {
    const req = route.request();
    const url = new URL(req.url());
    const p = url.pathname;
    const method = req.method();

    if (p.includes('/notifications/unread-count') && method === 'GET') {
      await route.fulfill(fulfillJson({ unread_count: 0 }));
      return;
    }

    if (method !== 'GET') {
      await route.fulfill(fulfillJson({ code: 0, message: 'ok', data: {} }));
      return;
    }

    if (p.endsWith('/dashboard/summary')) {
      await route.fulfill(fulfillJson({ code: 0, data: {} }));
      return;
    }
    if (p.endsWith('/dashboard/recent-orders')) {
      await route.fulfill(fulfillJson({ code: 0, data: [] }));
      return;
    }

    if (/\/work-orders\/\d+\/status-logs$/.test(p)) {
      await route.fulfill(fulfillJson({ code: 0, data: [] }));
      return;
    }
    if (/\/inspections\/order\/\d+$/.test(p)) {
      await route.fulfill(fulfillJson({ code: 0, data: [] }));
      return;
    }

    if (/\/work-orders\/\d+$/.test(p) && !p.includes('/pool')) {
      const id = Number(p.split('/').pop());
      await route.fulfill(fulfillJson({ code: 0, data: { ...WO, id, order_no: `WO-${id}`, orderNo: `WO-${id}` } }));
      return;
    }

    if (p.endsWith('/departments/tree') || p === '/api/v1/departments') {
      await route.fulfill(fulfillJson({ code: 0, data: [] }));
      return;
    }

    if (p.includes('/dicts/items/batch')) {
      await route.fulfill(fulfillJson({ code: 0, data: {} }));
      return;
    }
    if (p.includes('/dicts/items') && !p.includes('/batch')) {
      // listItems / dict 页期望 data 为条目数组；useDict 同样依赖该形状（见 hooks/useDict.ts）
      await route.fulfill(fulfillJson({ code: 0, data: [] }));
      return;
    }
    if (p.endsWith('/dicts')) {
      await route.fulfill(fulfillJson({ code: 0, data: [] }));
      return;
    }

    if (p.endsWith('/roles')) {
      await route.fulfill(fulfillJson({ code: 0, data: [] }));
      return;
    }

    if (p.includes('/materials')) {
      await route.fulfill(fulfillJson({ code: 0, data: { data: [], total: 0 } }));
      return;
    }

    if (p.endsWith('/inspections') || (p.includes('/inspections') && method === 'GET')) {
      await route.fulfill(fulfillJson({ code: 0, data: { data: [], total: 0 } }));
      return;
    }

    if (p.includes('/notifications/templates')) {
      await route.fulfill(fulfillJson({ code: 0, data: [] }));
      return;
    }
    if (p.includes('/notifications/list')) {
      await route.fulfill(fulfillJson({ code: 0, data: { data: [], total: 0 } }));
      return;
    }

    if (p.includes('/work-hours') || p.includes('/work_hours')) {
      await route.fulfill(fulfillJson({ code: 0, data: { data: [], total: 0 } }));
      return;
    }

    if (p.endsWith('/users') || (p.includes('/users') && !/\/users\/\d+/.test(p))) {
      await route.fulfill(fulfillJson({ code: 0, data: { data: [], total: 0 } }));
      return;
    }

    if (p.includes('/report/my-orders')) {
      await route.fulfill(fulfillJson({ code: 0, data: [] }));
      return;
    }

    if (p.includes('/settings/tenant')) {
      await route.fulfill(fulfillJson({ code: 0, data: { tenant_name: 'E2E' } }));
      return;
    }

    if (p.includes('/work-orders/pool') || p.endsWith('/pool')) {
      await route.fulfill(fulfillJson({ code: 0, data: { data: [], total: 0 } }));
      return;
    }

    if (p.endsWith('/work-orders')) {
      await route.fulfill(fulfillJson({ code: 0, data: { data: [], total: 0 } }));
      return;
    }

    await route.fulfill(fulfillJson({ code: 0, data: {}, message: 'ok' }));
  });
}

export async function setupPcAuthenticatedExhaustivePage(page: Page) {
  await seedPcE2EAuth(page);
  await installPcExhaustiveApiMocks(page);
}
