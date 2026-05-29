<#
.SYNOPSIS
    Lint the PulseHub Client codebase.
#>
[CmdletBinding()]
param()

$ErrorActionPreference = 'Stop'

Write-Host "Running Go linters..." -ForegroundColor Cyan

$hasGolangci = $false
try {
    $null = Get-Command golangci-lint -ErrorAction Stop
    $hasGolangci = $true
} catch {}

if ($hasGolangci) {
    Write-Host "→ golangci-lint run ./src/..." -ForegroundColor DarkGray
    golangci-lint run ./src/...
    $lintExit = $LASTEXITCODE
} else {
    Write-Warning "golangci-lint not found in PATH."
    Write-Host "  Install: https://golangci-lint.run/welcome/install/" -ForegroundColor Yellow
    Write-Host "  Or: choco install golangci-lint -y" -ForegroundColor Yellow
    Write-Host ""
    Write-Host "Falling back to basic checks (go vet + fmt)..." -ForegroundColor Yellow

    Write-Host "→ go vet ./src/..." -ForegroundColor DarkGray
    go vet ./src/...
    $lintExit = $LASTEXITCODE

    Write-Host "→ Checking formatting..." -ForegroundColor DarkGray
    $badFiles = gofmt -l ./src
    if ($badFiles) {
        Write-Error "The following files are not gofmt'd:`n$badFiles"
        $lintExit = 1
    } else {
        Write-Host "  Formatting OK" -ForegroundColor Green
    }
}

if ($lintExit -ne 0) {
    Write-Host ""
    Write-Error "Linting failed."
    exit $lintExit
}

Write-Host ""
Write-Host "[OK] Linting passed." -ForegroundColor Green
