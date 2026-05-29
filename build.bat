@echo off
setlocal

:: Convenience wrapper - prefers PowerShell build script when available.
:: Falls back to basic behavior if PowerShell is not present.

set SCRIPT_DIR=%~dp0scripts

where powershell >nul 2>&1
if %ERRORLEVEL% equ 0 (
    powershell -NoProfile -ExecutionPolicy Bypass -File "%SCRIPT_DIR%\build.ps1" %*
    exit /b %ERRORLEVEL%
)

echo [WARN] PowerShell not found. Using basic batch build...
echo.

:: Very basic fallback (no debug/release support)
set APP_NAME=pulse
set SRC_PKG=.\src\cmd\pulsehub-client
set BIN_DIR=bin

if not exist "%BIN_DIR%" mkdir "%BIN_DIR%"

set GOOS_TARGET=%1
set GOARCH_TARGET=%2
if "%GOOS_TARGET%"=="" set GOOS_TARGET=windows
if "%GOARCH_TARGET%"=="" set GOARCH_TARGET=amd64

set EXT=
if "%GOOS_TARGET%"=="windows" set EXT=.exe

set OUT_NAME=%APP_NAME%.exe
if not "%GOOS_TARGET%"=="windows" (
    set OUT_NAME=%APP_NAME%-%GOOS_TARGET%-%GOARCH_TARGET%%EXT%
)

echo Building %APP_NAME% for %GOOS_TARGET%/%GOARCH_TARGET% ...
set CGO_ENABLED=0
set GOOS=%GOOS_TARGET%
set GOARCH=%GOARCH_TARGET%

go build -trimpath -ldflags="-s -w" -o "%BIN_DIR%\%OUT_NAME%" %SRC_PKG%

if %ERRORLEVEL% neq 0 exit /b 1

echo [OK] %BIN_DIR%\%OUT_NAME%
dir /b "%BIN_DIR%"
