@echo off
setlocal EnableExtensions
title CapsAnswer setup
cd /d "%~dp0"

if not exist "CapsAnswer.exe" (echo [x] Run build.bat first. & pause & exit /b 1)
if not exist "config.json" (
    if exist "config.example.json" (
        copy /Y "config.example.json" "config.json" >nul
        echo [+] Created config.json from config.example.json.
    ) else (
        echo [x] config.json and config.example.json are both missing. & pause & exit /b 1
    )
)

if "%CAPSANSWER_API_KEY%"=="" (
    findstr /R /C:"\"api_key\"[ ]*:[ ]*\"\"" config.json >nul 2>&1
    if not errorlevel 1 (
        echo [!] No API key set yet.
        echo     Set CAPSANSWER_API_KEY or copy your key and run set_key.bat.
        pause
    )
)

choice /c YN /n /m "Start CapsAnswer when you sign in? [Y/N] "
if errorlevel 2 goto :launch
reg add "HKCU\Software\Microsoft\Windows\CurrentVersion\Run" /v CapsAnswer /t REG_SZ /d "\"%~dp0CapsAnswer.exe\"" /f >nul
echo [+] Will start at sign-in.

:launch
start "" "%~dp0CapsAnswer.exe"
timeout /t 2 >nul
echo.
echo Running. Press Shift+Alt+C to capture and count the Caps Lock blinks.
echo Log: %~dp0capsanswer.log
echo Stop: stop_capsanswer_windows.bat
echo Uninstall startup: uninstall_capsanswer_windows.bat
pause
