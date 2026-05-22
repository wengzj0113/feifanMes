# Rebuild api-gateway from repo root (fixes missing routes such as /api/v1/dicts on stale binaries).
# Usage (PowerShell):
#   Set-Location d:\claudecode\feifanMES
#   .\deploy\scripts\rebuild-api-gateway.ps1
# Then restart whatever launches api-gateway (docker-compose, Task Scheduler, or manual run).

$ErrorActionPreference = 'Stop'
$RepoRoot = Resolve-Path (Join-Path $PSScriptRoot '..\..')
$GatewayDir = Join-Path $RepoRoot 'services\api-gateway'
$OutDir = Join-Path $RepoRoot 'deploy\docker\bin'
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

$go = Get-Command go -ErrorAction SilentlyContinue
if (-not $go) {
    foreach ($c in @('C:\Go\bin\go.exe', 'C:\Program Files\Go\bin\go.exe')) {
        if (Test-Path $c) { $go = @{ Source = $c }; break }
    }
}
if (-not $go) { throw 'go not found in PATH; install Go or add C:\Go\bin to PATH (see README).' }

$outExe = Join-Path $OutDir 'api-gateway.exe'
Push-Location $GatewayDir
try {
    Write-Host ">> Building api-gateway -> $outExe"
    & $go.Source build -ldflags='-s -w' -o $outExe .\cmd\api-gateway
    Write-Host ">> OK. Restart the process that listens on :8000 (replace binary or docker-compose up --build api-gateway)."
}
finally {
    Pop-Location
}
