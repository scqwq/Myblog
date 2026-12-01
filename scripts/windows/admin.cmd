@echo off
setlocal
pushd "%~dp0..\.." || exit /b 1
go run ./services/blog-api/cmd/myblog-admin %*
set "result=%errorlevel%"
popd
exit /b %result%
