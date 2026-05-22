# PRD 工单主路径 HTTP 演练：直连 order-center（默认 :8002），无需 api-gateway。
# 前置：MySQL/Redis 已配置且 order-center 已启动（例如 docker-compose 或本地 go run）。
#
# 等价 REST（网关路径不同：/api/v1/orders → rewrite；/api/v1/inspections → /api/v1/order/inspections）。
#
# 用法:
#   .\deploy\scripts\e2e-order-lifecycle-http-order-center.ps1
#   .\deploy\scripts\e2e-order-lifecycle-http-order-center.ps1 -BaseUrl "http://127.0.0.1:8002"

param(
    [string] $BaseUrl = "http://127.0.0.1:8002"
)

$ErrorActionPreference = "Stop"

$tenantId = 1
$plannerId = 10
$employeeId = 100
$inspectorId = 200

function Invoke-JsonPost([string] $Uri, [hashtable] $Body) {
    $json = $Body | ConvertTo-Json -Depth 6 -Compress
    return Invoke-RestMethod -Uri $Uri -Method POST -ContentType "application/json; charset=utf-8" -Body $json
}

Write-Host "BaseUrl=$BaseUrl"

# 1) 创建草稿
$createBody = @{
    tenant_id           = $tenantId
    order_type          = 1
    title               = "E2E PRD lifecycle $(Get-Date -Format 'yyyyMMdd-HHmmss')"
    description         = "HTTP script full path"
    priority            = 5
    approved_hours      = 8
    plan_start          = "2026-05-01"
    plan_end            = "2026-05-10"
    plan_qty            = 10
    require_inspection  = $true
    created_by          = $plannerId
}
$created = Invoke-JsonPost "$BaseUrl/api/v1/order/orders" $createBody
if (-not $created.data -or -not $created.data.id) {
    throw "Create failed or unexpected response: $($created | ConvertTo-Json -Depth 5)"
}
$orderId = [int64]$created.data.id
Write-Host "Created order id=$orderId status=$($created.data.status)"

# 2) 发布到工单池
Invoke-JsonPost "$BaseUrl/api/v1/order/orders/$orderId/transition" @{
    operator_id    = $plannerId
    tenant_id      = $tenantId
    target_status  = 2
    remark         = "publish"
} | Out-Null
Write-Host "Published (status 2)"

# 3) 抢单
Invoke-JsonPost "$BaseUrl/api/v1/order/orders/$orderId/grab" @{
    employee_id = $employeeId
    tenant_id   = $tenantId
} | Out-Null
Write-Host "Grabbed (status 3)"

# 4) 开工
Invoke-JsonPost "$BaseUrl/api/v1/order/orders/$orderId/start" @{
    operator_id = $employeeId
    tenant_id   = $tenantId
} | Out-Null
Write-Host "Started (status 4)"

# 5) 报工
Invoke-JsonPost "$BaseUrl/api/v1/order/orders/$orderId/report" @{
    operator_id     = $employeeId
    tenant_id       = $tenantId
    completed_qty   = 10
} | Out-Null
Write-Host "Reported (status 5)"

# 6) 质检通过
Invoke-JsonPost "$BaseUrl/api/v1/order/inspections/$orderId/qc-pass" @{
    inspector_id = $inspectorId
    remark       = "HTTP E2E QC pass"
} | Out-Null
Write-Host "QC pass -> closed (status 7)"

$detail = Invoke-RestMethod -Uri "$BaseUrl/api/v1/order/orders/$orderId" -Method GET
if ([int]$detail.data.status -ne 7) {
    throw "Expected final status 7 (closed), got $($detail.data.status)"
}

Write-Host "OK: work order $orderId reached closed(7)."
