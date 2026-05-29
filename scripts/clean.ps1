<#
.SYNOPSIS
    Clean build artifacts for PulseHub Client.
#>
[CmdletBinding()]
param(
    [string]$OutputDir = 'bin'
)

$ErrorActionPreference = 'Stop'

Write-Host "Cleaning $OutputDir..." -ForegroundColor Yellow

if (Test-Path $OutputDir) {
    Remove-Item -Recurse -Force "$OutputDir/*" -ErrorAction SilentlyContinue
    Write-Host "[OK] Cleaned $OutputDir" -ForegroundColor Green
} else {
    Write-Host "[OK] $OutputDir did not exist." -ForegroundColor DarkGray
}

# Also clean any stray root-level binaries from old builds
Get-ChildItem -Path . -Include 'pulse*','pulsehub-client*','*.exe' -File -ErrorAction SilentlyContinue |
    Where-Object { $_.Name -notlike '*.*' -or $_.Name -like 'pulse*' -or $_.Name -like 'pulsehub-client*' } |
    Remove-Item -Force -ErrorAction SilentlyContinue
