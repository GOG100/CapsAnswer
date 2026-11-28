@echo off
cd /d "%~dp0"
if not exist "config.json" (
    if exist "config.example.json" (
        copy /Y "config.example.json" "config.json" >nul
    )
)
echo Copy your API key (single line, no spaces) first, then press any key.
pause
CapsAnswer.exe --set-key
pause
