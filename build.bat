@echo off
cd /d "%~dp0"
go build -trimpath -ldflags "-s -w -H windowsgui" -o ShutDown.exe .
if errorlevel 1 (
  pause
  exit /b 1
)
echo Gata: ShutDown.exe
pause
