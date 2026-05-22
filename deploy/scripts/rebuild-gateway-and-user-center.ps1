# Rebuild binaries needed for dictionary APIs (gateway proxies + user-center implements /api/v1/dicts).
#
# Usage from repo root:
#   .\deploy\scripts\rebuild-gateway-and-user-center.ps1
#
# Then restart services on ports 8000 and 8001.

$here = Split-Path -Parent $MyInvocation.MyCommand.Path
& "$here\rebuild-api-gateway.ps1"
& "$here\rebuild-user-center.ps1"
Write-Host ">> Done. Restart api-gateway (:8000) and user-center (:8001)." -ForegroundColor Cyan
