@echo off
setlocal
set "SCRIPT_PATH=%~dp0"
for %%I in ("%SCRIPT_PATH%..") do set "ROOT_PATH=%%~fI"
set "NODE_DIR=%ROOT_PATH%\lib\nodejs"

"%NODE_DIR%\node.exe" "%ROOT_PATH%\lib\pi\node_modules\@earendil-works\pi-coding-agent\dist\bundle\cli.js" %*
exit /b %ERRORLEVEL%
