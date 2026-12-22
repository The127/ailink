@echo off
rem Fetches ailink for this machine once, checks it and runs it. The program
rem runs from here and not from PowerShell, so that it gets stdin as it is.
setlocal
set /p AILINK_VERSION=<"%~dp0VERSION"
set "AILINK_ARCH=amd64"
if /i "%PROCESSOR_ARCHITECTURE%"=="ARM64" set "AILINK_ARCH=arm64"
set "AILINK_BINARY=%CLAUDE_PLUGIN_DATA%\%AILINK_VERSION%\ailink_windows_%AILINK_ARCH%.exe"
if not exist "%AILINK_BINARY%" powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0download.ps1" 1>&2 <nul
if not exist "%AILINK_BINARY%" exit /b 1
"%AILINK_BINARY%" %*
