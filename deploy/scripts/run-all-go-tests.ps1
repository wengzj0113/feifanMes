# Runs `go test ./...` for each directory under services/ that contains go.mod.
# Usage (from repo root): .\deploy\scripts\run-all-go-tests.ps1
$ErrorActionPreference = 'Stop'
$root = Resolve-Path (Join-Path $PSScriptRoot '..\..')
$services = Join-Path $root 'services'
if (-not (Test-Path $services)) {
  Write-Error "services directory not found: $services"
}
$failed = $false
$workFile = Join-Path $services 'go.work'
$inWork = @{}
if (Test-Path $workFile) {
  Get-Content $workFile | ForEach-Object {
    if ($_ -match '^\s*\./([\w-]+)\s*$') {
      $inWork[$Matches[1]] = $true
    }
  }
}

Get-ChildItem $services -Directory | ForEach-Object {
  $mod = Join-Path $_.FullName 'go.mod'
  if (-not (Test-Path $mod)) { return }
  $svcName = $_.Name
  Write-Host "=== go test $svcName ===" -ForegroundColor Cyan
  Push-Location $_.FullName
  try {
    if (-not $inWork.ContainsKey($svcName)) {
      $env:GOWORK = 'off'
    }
    go test ./... -count=1
    if ($LASTEXITCODE -ne 0) { $failed = $true }
  }
  finally {
    Remove-Item Env:\GOWORK -ErrorAction SilentlyContinue
    Pop-Location
  }
}
if ($failed) {
  exit 1
}
