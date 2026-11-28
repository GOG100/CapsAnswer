@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>&1 || (echo [!] Install Go from https://go.dev/dl/ then reopen this window. & pause & exit /b 1)
go build -trimpath -ldflags "-H windowsgui -s -w" -o CapsAnswer.exe .
if errorlevel 1 (echo [x] Build failed. & pause & exit /b 1)
echo [+] CapsAnswer.exe built.