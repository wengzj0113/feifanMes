# Rebuild user-center (HTTP :8001). Required when GET /api/v1/dicts 404 hits user-center directly
# (listen on [::1]:8001 and routes exist in repo but not in the running exe).
#
# Usage:
#   .\deploy\scripts\rebuild-user-center.ps1
# Then restart the process on :8001 (same cwd as config.yaml, or Docker rebuild user-center).

$ErrorActionPreference = 'Stop'
$RepoRoot = Resolve-Path (Join-Path $PSScriptRoot '..\..')
$SvcDir = Join-Path $RepoRoot 'services\user-center'
$OutDir = Join-Path $RepoRoot 'deploy\docker\bin'
New-Item -ItemType Directory -Force -Path $OutDir | Out-Null

$go = Get-Command go -ErrorAction SilentlyContinue
if (-not $go) {
    foreach ($c in @('C:\Go\bin\go.exe', 'C:\Program Files\Go\bin\go.exe')) {
        if (Test-Path $c) { $go = @{ Source = $c }; break }
    }
}
if (-not $go) { throw 'go not found in PATH; install Go or add C:\Go\bin to PATH (see README).' }

$outExe = Join-Path $OutDir 'user-center.exe'
Push-Location $SvcDir
try {
    Write-Host ">> Building user-center -> $outExe"
    & $go.Source build -ldflags='-s -w' -o $outExe .\cmd\user-center
    Write-Host ">> OK. Restart the process that listens on :8001 (keep working directory next to services/user-center/config.yaml)."
}
finally {
    Pop-Location
}
