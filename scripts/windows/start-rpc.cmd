@echo off
setlocal
title Myblog Comment RPC
pushd "%~dp0..\.." || goto :failed

go run ./services/interaction-rpc -f ./services/interaction-rpc/etc/blog.comments.v1.yaml
set "result=%errorlevel%"
popd
if "%result%"=="0" exit /b 0

:failed
echo The RPC service did not start or exited with an error. Check the messages above.
pause
exit /b 1
