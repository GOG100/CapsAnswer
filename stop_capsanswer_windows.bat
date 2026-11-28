@echo off
cd /d "%~dp0"
CapsAnswer.exe --stop
timeout /t 2 >nul