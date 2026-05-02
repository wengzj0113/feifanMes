import { test, expect } from '@playwright/test';

test.describe('H5 质检判定页 E2E测试', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/inspection/123');
  });

  test('质检判定页 - 完整4M1E流程测试', async ({ page }) => {
    // 扫码动画测试
    await page.click('button:has-text("扫码")');
    await expect(page.locator('text=扫码成功')).toBeVisible();
    
    // 检验项目判定
    await page.click('button:has-text("合格")').first();
    await page.click('button:has-text("不合格")').nth(1);
    
    // 4M1E原因选择
    await page.click('text=操作失误');
    await page.click('text=设备故障');
    
    // 填写备注
    await page.fill('textarea', '测试备注：尺寸偏差');
    
    // 提交
    await page.click('button:has-text("提交质检结果")');
    
    // 验证成功提示和跳转
    await expect(page.locator('text=质检通过！工时已计入')).toBeVisible();
    await expect(page).toHaveURL(/\/orders/);
  });

  test('质检判定页 - 异常场景测试', async ({ page }) => {
    // 未完成项目提交应提示
    await page.click('button:has-text("提交质检结果")');
    await expect(page.locator('text=请完成所有检验项目')).toBeVisible();
    
    // 网络异常模拟
    await page.route('**/inspections/**/inspect', route => route.abort());
    await page.click('button:has-text("合格")').first();
    await page.click('button:has-text("提交质检结果")');
    await expect(page.locator('text=提交失败')).toBeVisible();
  });

  test('质检判定页 - 进度条预警颜色测试', async ({ page }) => {
    await page.click('button:has-text("合格")').first();
    await page.click('button:has-text("合格")').nth(1);
    
    const progressBar = page.locator('.adm-progress-bar');
    await expect(progressBar).toHaveAttribute('style', /--fill-color:.*green.*/); // 绿色预警
  });

  test('质检判定页 - 移动端适配测试', async ({ page }) => {
    await page.setViewportSize({ width: 375, height: 667 });
    await expect(page.locator('text=质检判定')).toBeVisible();
    // 检查移动端布局（按钮大小、间距）
    const buttons = page.locator('button');
    await expect(buttons.first()).toHaveCSS('padding', /12px/);
  });
});

test.describe('H5 工单池 E2E测试', () => {
  test('工单池 - 10级优先级显示与抢单', async ({ page }) => {
    await page.goto('/orders/pool');
    await expect(page.locator('text=最高').first()).toHaveCSS('background-color', /#EA4335/); // 红色
    await page.click('button:has-text("抢单")').first();
    await expect(page.locator('text=抢单成功')).toBeVisible();
  });
});
