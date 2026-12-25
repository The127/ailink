@echo off
rem Fetches ailink for this machine once, checks it and runs it. The program
rem runs from here and not from PowerShell, so that it gets stdin as it is.
rem Without a verified signature it still runs, and passes a warning on in
rem AILINK_WARNING.
setlocal
set /p AILINK_VERSION=<"%~dp0VERSION"
set "AILINK_ARCH=amd64"
if /i "%PROCESSOR_ARCHITECTURE%"=="ARM64" set "AILINK_ARCH=arm64"
set "AILINK_BINARY=%CLAUDE_PLUGIN_DATA%\%AILINK_VERSION%\ailink_windows_%AILINK_ARCH%.exe"
if not exist "%AILINK_BINARY%" powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0download.ps1" program 1>&2 <nul
if not exist "%AILINK_BINARY%" exit /b 1

rem Checked again on every start until it verifies once.
if exist "%AILINK_BINARY%.verified" goto run
if not defined AILINK_COSIGN set "AILINK_COSIGN=cosign"
set "AILINK_FOLDER=%CLAUDE_PLUGIN_DATA%\%AILINK_VERSION%"
call "%AILINK_COSIGN%" version >nul 2>nul <nul
if errorlevel 1 goto missing
if exist "%AILINK_FOLDER%\SHA256SUMS" if exist "%AILINK_FOLDER%\SHA256SUMS.sigstore.json" goto verify
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0download.ps1" signature 1>&2 <nul
if not exist "%AILINK_FOLDER%\SHA256SUMS" goto unsigned
if not exist "%AILINK_FOLDER%\SHA256SUMS.sigstore.json" goto unsigned

:verify
call "%AILINK_COSIGN%" verify-blob "%AILINK_FOLDER%\SHA256SUMS" --bundle "%AILINK_FOLDER%\SHA256SUMS.sigstore.json" --certificate-identity https://github.com/The127/ailink/.github/workflows/release.yaml@refs/heads/main --certificate-oidc-issuer https://token.actions.githubusercontent.com 1>&2 <nul
if errorlevel 1 goto unverified
rem The signature only covers the checksums, and those may have been fetched
rem later than the program.
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0download.ps1" mark 1>&2 <nul
if not exist "%AILINK_BINARY%.verified" exit /b 1
goto run

:missing
set "AILINK_WARNING=ailink could not check the signature of its download, because cosign is not installed. Install cosign and restart the session."
goto warn
:unsigned
set "AILINK_WARNING=ailink could not download the signature of its release. The program may not come from ailink's releases. Restart the session to try again."
goto warn
:unverified
set "AILINK_WARNING=The signature of the ailink download did not verify. The program may not come from ailink's releases."
:warn
echo %AILINK_WARNING% 1>&2

:run
"%AILINK_BINARY%" %*
