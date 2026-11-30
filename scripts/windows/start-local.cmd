@echo off
setlocal
pushd "%~dp0..\..\.." || exit /b 1

"scqwq.github.io\hugo.exe" --source "Myblog\web\hugo" --minify --cleanDestinationDir --baseURL http://127.0.0.1:25959/
if errorlevel 1 goto :failed

call start-nginx.cmd
if errorlevel 1 goto :failed

start "Myblog Comment RPC" "%ComSpec%" /d /c call "%~dp0start-rpc.cmd"
if errorlevel 1 goto :failed
start "Myblog HTTP API" "%ComSpec%" /d /c call "%CD%\start-api.cmd"
if errorlevel 1 goto :failed

echo Blog: http://127.0.0.1:25959/
echo Check the RPC and API windows for startup results.
popd
exit /b 0

:failed
popd
exit /b 1
