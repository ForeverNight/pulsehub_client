<#
.SYNOPSIS
    Build script for PulseHub Client (Windows PowerShell)

.DESCRIPTION
    Builds the client with support for debug vs release builds,
    cross-compilation, and clean output to bin/.

.EXAMPLE
    .\scripts\build.ps1
    # Release build for current platform

.EXAMPLE
    .\scripts\build.ps1 -Configuration Debug
    # Debug build (symbols + no optimizations, good for Delve)

.EXAMPLE
    .\scripts\build.ps1 linux amd64
    # Cross-compile release build for Linux
#>

[CmdletBinding()]
param(
    [Parameter(Position=0)]
    [string]$GOOS,

    [Parameter(Position=1)]
    [string]$GOARCH,

    [ValidateSet('Release', 'Debug')]
    [string]$Configuration = 'Release',

    [string]$OutputDir = 'bin',

    [switch]$Clean
)

$ErrorActionPreference = 'Stop'

$AppName = 'pulse'
$SrcPkg  = './src/cmd/pulsehub-client'

# Support calling style: build.ps1 [debug|release] [GOOS] [GOARCH]
# or: build.ps1 [GOOS] [GOARCH]
if ($GOOS -match '^(?i)(debug|release)$') {
    $Configuration = $GOOS.Substring(0,1).ToUpper() + $GOOS.Substring(1).ToLower()
    $GOOS = $GOARCH
    $GOARCH = $null
}

# Default to current platform if not specified
if (-not $GOOS)   { $GOOS   = if ($IsWindows -or $env:OS -like '*Windows*') { 'windows' } else { 'linux' } }
if (-not $GOARCH) { $GOARCH = 'amd64' }

$IsWindowsTarget = $GOOS -eq 'windows'
$Ext = if ($IsWindowsTarget) { '.exe' } else { '' }

# Determine output binary name
if ($Configuration -eq 'Debug') {
    $Suffix = if ($GOOS -eq 'windows' -and $GOARCH -eq 'amd64') { '' } else { "-$GOOS-$GOARCH" }
    $OutName = "$AppName$Suffix-debug$Ext"
} else {
    if ($GOOS -eq 'windows' -and $GOARCH -eq 'amd64') {
        $OutName = "$AppName$Ext"
    } else {
        $OutName = "$AppName-$GOOS-$GOARCH$Ext"
    }
}

$OutPath = Join-Path $OutputDir $OutName

# Ensure output directory
if (-not (Test-Path $OutputDir)) {
    New-Item -ItemType Directory -Path $OutputDir | Out-Null
}

if ($Clean) {
    Write-Host "Cleaning $OutputDir..." -ForegroundColor Yellow
    Remove-Item -Recurse -Force -ErrorAction SilentlyContinue $OutputDir\*
}

Write-Host "Building $AppName ($Configuration) for ${GOOS}/${GOARCH}..." -ForegroundColor Cyan
Write-Host "Output: $OutPath" -ForegroundColor DarkGray

$env:GO111MODULE = 'on'
$env:CGO_ENABLED = '0'
$env:GOOS = $GOOS
$env:GOARCH = $GOARCH

$BuildArgs = @()

if ($Configuration -eq 'Release') {
    $BuildArgs += '-trimpath'
    $BuildArgs += '-ldflags', '-s -w'
} else {
    # Debug build - keep symbols and disable optimizations/inlining for better debugging with Delve
    $BuildArgs += '-gcflags', 'all=-N -l'
    Write-Host "  (debug build: symbols retained, optimizations disabled)" -ForegroundColor DarkYellow
}

$BuildArgs += '-o', $OutPath, $SrcPkg

Write-Host "go build $BuildArgs" -ForegroundColor DarkGray

& go build @BuildArgs

if ($LASTEXITCODE -ne 0) {
    Write-Error "Build failed."
    exit 1
}

Write-Host ""
Write-Host "[OK] Build complete: $OutPath" -ForegroundColor Green
Write-Host ""
Get-ChildItem $OutputDir | Select-Object Name, Length, LastWriteTime | Format-Table -AutoSize
