@echo off
chcp 65001 >nul
echo ================================================================
echo   Open Android Radar v14.2 - One-Click Setup
echo ================================================================
echo.

where python >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    python scripts\apply_v14.py
) else (
    where py >nul 2>&1
    if %ERRORLEVEL% EQU 0 (
        py -3 scripts\apply_v14.py
    ) else (
        powershell -NoProfile -ExecutionPolicy Bypass -File scripts\apply_v14.ps1
    )
)

where gofmt >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    gofmt -w .
)

echo.
echo ================================================================
echo   DONE! Open GitHub Desktop -> Commit -> Push origin!
echo ================================================================
pause
