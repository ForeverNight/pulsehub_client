<#
.SYNOPSIS
    Run tests for PulseHub Client.
#>
[CmdletBinding()]
param(
    [Alias('v')]
    [switch]$VerboseOutput,
    [switch]$Cover,
    [switch]$Race
)

$ErrorActionPreference = 'Stop'

Write-Host "Running tests..." -ForegroundColor Cyan

$args = @('./src/...')

if ($VerboseOutput) { $args += '-v' }
if ($Cover)   { $args += '-cover', '-coverprofile=coverage.out' }
if ($Race)    { $args += '-race' }

Write-Host "→ go test $args" -ForegroundColor DarkGray

go test @args

if ($LASTEXITCODE -ne 0) {
    Write-Error "Tests failed."
    exit 1
}

if ($Cover -and (Test-Path coverage.out)) {
    Write-Host ""
    Write-Host "Coverage report written to coverage.out" -ForegroundColor Green
    Write-Host "View with: go tool cover -html=coverage.out" -ForegroundColor DarkGray
}

Write-Host ""
Write-Host "[OK] All tests passed." -ForegroundColor Green
