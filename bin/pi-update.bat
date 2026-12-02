@echo off
setlocal enabledelayedexpansion
set "SCRIPT_PATH=%~dp0"
for %%I in ("%SCRIPT_PATH%..") do set "ROOT_PATH=%%~fI"
set "NODE_DIR=%ROOT_PATH%\lib\nodejs"

if /i "%PROCESSOR_ARCHITECTURE%"=="ARM64" (set "ARCH=arm64") else (set "ARCH=x64")

rem Latest LTS version (the LTS column of index.tab is "-" for non-LTS releases)
set "VERSION="
for /f "tokens=1,10 skip=1 delims=	" %%A in ('curl -fsSL https://nodejs.org/dist/index.tab') do (
  if not defined VERSION if not "%%B"=="-" set "VERSION=%%A"
)
if not defined VERSION (
  echo Failed to determine latest Node.js LTS version 1>&2
  exit /b 1
)

rem Download first so a failed download doesn't leave us without Node.js
set "ARCHIVE=%TEMP%\node-%VERSION%-win-%ARCH%.zip"
echo Downloading Node.js %VERSION% (win-%ARCH%)
curl -fL "https://nodejs.org/download/release/%VERSION%/node-%VERSION%-win-%ARCH%.zip" -o "%ARCHIVE%" || exit /b 1

if exist "%ROOT_PATH%\lib\nodejs" rmdir /s /q "%ROOT_PATH%\lib\nodejs"
mkdir "%ROOT_PATH%\lib\nodejs"
tar -xf "%ARCHIVE%" --strip-components=1 -C "%ROOT_PATH%\lib\nodejs" || exit /b 1
del /f /q "%ARCHIVE%"

if exist "%ROOT_PATH%\lib\pi\node_modules" rmdir /s /q "%ROOT_PATH%\lib\pi\node_modules"
if exist "%ROOT_PATH%\lib\pi\package-lock.json" del /f /q "%ROOT_PATH%\lib\pi\package-lock.json"

cd /d "%ROOT_PATH%\lib\pi" || exit /b 1
set "PATH=%NODE_DIR%;%PATH%"
call "%NODE_DIR%\npm.cmd" install || exit /b 1
call "%SCRIPT_PATH%pi.bat" update --extensions
exit /b %ERRORLEVEL%
