# Verify department tree HTTP contract (api-gateway -> user-center).
# Requires a JWT with embedded tenant_id matching ?tenant_id= (usually same as login tenant).
#
# Usage:
#   $env:FEIFAN_API_TOKEN = '<Bearer token from PC login or /auth/login>'
#   .\deploy\scripts\verify-dept-tree-api.ps1
# Optional:
#   $env:FEIFAN_GATEWAY = 'http://localhost:8000'
#   $env:FEIFAN_TENANT_ID = '1'

$ErrorActionPreference = 'Stop'
$base = if ($env:FEIFAN_GATEWAY) { $env:FEIFAN_GATEWAY.TrimEnd('/') } else { 'http://localhost:8000' }
$tid = if ($env:FEIFAN_TENANT_ID) { $env:FEIFAN_TENANT_ID } else { '1' }
$url = "$base/api/v1/departments/tree?tenant_id=$tid"

if (-not $env:FEIFAN_API_TOKEN) {
    Write-Host 'Skip HTTP check: set FEIFAN_API_TOKEN to a Bearer token (without the word Bearer).' -ForegroundColor Yellow
    Write-Host "Example URL (manual): $url"
    exit 0
}

$headers = @{ Authorization = "Bearer $($env:FEIFAN_API_TOKEN)" }
try {
    $r = Invoke-WebRequest -Uri $url -Headers $headers -UseBasicParsing
    $j = $r.Content | ConvertFrom-Json
    $tree = $j.tree
    if (-not $tree) {
        Write-Host 'FAIL: response has no .tree array key. Top-level keys:' ($j.PSObject.Properties.Name -join ', ')
        exit 1
    }
    $n = @($tree).Count
    Write-Host "OK: HTTP $($r.StatusCode) tree length=$n"
    if ($n -eq 0) { exit 1 }
    exit 0
}
catch {
    Write-Host "FAIL: $($_.Exception.Message)"
    exit 1
}
