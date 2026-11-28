@echo off
setlocal
cd /d "%~dp0"
if exist "CapsAnswer.exe" (
    CapsAnswer.exe --stop
)
reg delete "HKCU\Software\Microsoft\Windows\CurrentVersion\Run" /v CapsAnswer /f >nul 2>&1
echo [+] CapsAnswer stopped and startup entry removed (if present).
pause
