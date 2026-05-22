# MES 全面 E2E（PowerShell）
# 用法：在 frontend/h5 目录执行 .\e2e-test-runner.ps1（不要在仓库根目录执行）
Write-Host "=== 非凡MES 全面E2E自动化测试启动 ===" -ForegroundColor Green

# 安装依赖（如果未安装）
if (-Not (Test-Path "node_modules/@playwright/test")) {
    Write-Host "安装Playwright测试依赖..." -ForegroundColor Yellow
    npm install --save-dev @playwright/test
    npx playwright install --with-deps
}

Write-Host "`n运行H5质检页 + 工单全生命周期E2E测试..." -ForegroundColor Cyan
npx playwright test --project=chromium

Write-Host "`n✅ 测试完成！报告位于: playwright-report/index.html" -ForegroundColor Green
Write-Host "打开报告: start playwright-report/index.html" -ForegroundColor Yellow
