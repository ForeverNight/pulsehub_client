@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0scripts\lint.ps1" %*
exit /b %ERRORLEVEL%
