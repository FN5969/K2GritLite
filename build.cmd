@echo off
setlocal
cd /d "%~dp0"
set "CGO_ENABLED=0"
set "GOOS=windows"
set "GOARCH=amd64"
go build -buildvcs=false -trimpath -ldflags="-s -w -H=windowsgui" -o K2Grit.exe .
if errorlevel 1 exit /b 1
echo K2Grit.exe is ready.
