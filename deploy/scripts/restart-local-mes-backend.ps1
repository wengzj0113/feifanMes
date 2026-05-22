# One-shot: build api-gateway + user-center, free :8000 / :8001, start both with correct config dirs and logs.
# Does NOT start MySQL/Redis — they must already be running (see services/*/config.yaml).
#
# Usage (from anywhere):
#   powershell -ExecutionPolicy Bypass -File "D:\claudecode\feifanMES\deploy\scripts\restart-local-mes-backend.ps1"
#
# Optional:
#   -SkipBuild        Skip go build (only restart binaries in deploy\docker\bin)
#   -GatewayOnly      Only api-gateway (:8000)
#   -UserCenterOnly   Only user-center (:8001)

[CmdletBinding()]
param(
    [switch] $SkipBuild,
    [switch] $GatewayOnly,
    [switch] $UserCenterOnly
)

$ErrorActionPreference = 'Stop'

$RepoRoot = Resolve-Path (Join-Path $PSScriptRoot '..\..')
$BinDir = Join-Path $RepoRoot 'deploy\docker\bin'
$LogDir = Join-Path $RepoRoot 'deploy\logs'
New-Item -ItemType Directory -Force -Path $BinDir | Out-Null
New-Item -ItemType Directory -Force -Path $LogDir | Out-Null

# Prefer common Windows Go install locations when PATH was not propagated (e.g. Cursor terminal).
foreach ($gp in @('C:\Go\bin', 'C:\GO\bin')) {
    if (Test-Path (Join-Path $gp 'go.exe')) {
        if ($env:PATH -notlike "*$gp*") { $env:PATH = "$gp;$env:PATH" }
        break
    }
}

function Stop-KnownMESInstances {
    # Only stops our binaries by process name — never kills unrelated apps sharing a port via different bindings.
    param([string[]] $Names)
    foreach ($name in $Names) {
        $procs = @(Get-Process -Name $name -ErrorAction SilentlyContinue)
        foreach ($p in $procs) {
            try {
                Write-Host ">> Stopping $($p.ProcessName) PID $($p.Id)" -ForegroundColor Yellow
                Stop-Process -Id $p.Id -Force -ErrorAction Stop
            } catch {
                Write-Warning "Could not stop $($p.ProcessName) PID $($p.Id): $_"
            }
        }
    }
    Start-Sleep -Milliseconds 400
}

function Wait-PortOpen {
    param([int] $Port, [int] $Seconds = 15)
    $deadline = (Get-Date).AddSeconds($Seconds)
    while ((Get-Date) -lt $deadline) {
        $ok = @(Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue)
        if ($ok) { return $true }
        Start-Sleep -Milliseconds 250
    }
    return $false
}

Write-Host ">> RepoRoot: $RepoRoot" -ForegroundColor Cyan

if (-not $SkipBuild) {
    if (-not $UserCenterOnly) {
        & (Join-Path $PSScriptRoot 'rebuild-api-gateway.ps1')
    }
    if (-not $GatewayOnly) {
        & (Join-Path $PSScriptRoot 'rebuild-user-center.ps1')
    }
}

$gwExe = Join-Path $BinDir 'api-gateway.exe'
$ucExe = Join-Path $BinDir 'user-center.exe'
$gwDir = Join-Path $RepoRoot 'services\api-gateway'
$ucDir = Join-Path $RepoRoot 'services\user-center'

if (-not $UserCenterOnly) {
    if (-not (Test-Path $gwExe)) { throw "Missing $gwExe — build failed or path wrong." }
}
if (-not $GatewayOnly) {
    if (-not (Test-Path $ucExe)) { throw "Missing $ucExe — build failed or path wrong." }
}

# MySQL quick hint (non-fatal)
if (-not (Test-NetConnection -ComputerName 127.0.0.1 -Port 3306 -WarningAction SilentlyContinue | Select-Object -ExpandProperty TcpTestSucceeded)) {
    Write-Warning "MySQL does not appear open on 127.0.0.1:3306 — services may exit immediately. Start MySQL first."
}

$namesToStop = @()
if (-not $UserCenterOnly -and -not $GatewayOnly) {
    $namesToStop = @('api-gateway', 'user-center')
}
elseif (-not $UserCenterOnly) {
    $namesToStop = @('api-gateway')
}
elseif (-not $GatewayOnly) {
    $namesToStop = @('user-center')
}
Stop-KnownMESInstances -Names $namesToStop

function Ensure-PortOrThrow {
    param([int] $Port, [string] $Purpose)
    $conns = @(Get-NetTCPConnection -LocalPort $Port -State Listen -ErrorAction SilentlyContinue)
    foreach ($procId in ($conns | Select-Object -ExpandProperty OwningProcess -Unique)) {
        $p = Get-Process -Id $procId -ErrorAction SilentlyContinue
        if (-not $p) { continue }
        if ($Purpose -eq 'user-center' -and $p.ProcessName -ieq 'user-center') {
            Stop-Process -Id $procId -Force -ErrorAction SilentlyContinue
            Start-Sleep -Milliseconds 200
            continue
        }
        if ($Purpose -eq 'api-gateway' -and $p.ProcessName -ieq 'api-gateway') {
            Stop-Process -Id $procId -Force -ErrorAction SilentlyContinue
            Start-Sleep -Milliseconds 200
            continue
        }
        throw "Port $Port is required for $Purpose, but $($p.ProcessName) (PID $procId) is listening. Stop that program or edit the service HTTP port in config.yaml."
    }
}

if (-not $GatewayOnly) { Ensure-PortOrThrow -Port 8001 -Purpose 'user-center' }
if (-not $UserCenterOnly) { Ensure-PortOrThrow -Port 8000 -Purpose 'api-gateway' }

if (-not $GatewayOnly) {
    $ucOut = Join-Path $LogDir 'user-center.stdout.log'
    $ucErr = Join-Path $LogDir 'user-center.stderr.log'
    Write-Host ">> Starting user-center -> $ucExe (cwd $ucDir)" -ForegroundColor Green
    Start-Process -FilePath $ucExe -WorkingDirectory $ucDir -WindowStyle Hidden `
        -RedirectStandardOutput $ucOut -RedirectStandardError $ucErr
    if (-not (Wait-PortOpen -Port 8001)) {
        Write-Warning "user-center did not open :8001 within timeout. Check $ucErr"
    } else {
        Write-Host ">> user-center listening on :8001" -ForegroundColor Green
    }
}

if (-not $UserCenterOnly) {
    $gwOut = Join-Path $LogDir 'api-gateway.stdout.log'
    $gwErr = Join-Path $LogDir 'api-gateway.stderr.log'
    Write-Host ">> Starting api-gateway -> $gwExe (cwd $gwDir)" -ForegroundColor Green
    Start-Process -FilePath $gwExe -WorkingDirectory $gwDir -WindowStyle Hidden `
        -RedirectStandardOutput $gwOut -RedirectStandardError $gwErr
    if (-not (Wait-PortOpen -Port 8000)) {
        Write-Warning "api-gateway did not open :8000 within timeout. Check $gwErr"
    } else {
        Write-Host ">> api-gateway listening on :8000" -ForegroundColor Green
    }
}

Write-Host "`nDone. Logs under: $LogDir" -ForegroundColor Cyan
Write-Host "PC dev: frontend proxies /api/v1 -> gateway :8000; ensure Vite proxy matches your setup." -ForegroundColor DarkGray
