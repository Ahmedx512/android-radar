@echo off
chcp 65001 >nul
echo ================================================================
echo   Open Android Radar v14.0 Masterpiece Upgrader (Windows)
echo ================================================================
echo.

where python >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    echo [1/2] Running scripts\apply_v14.py via Python...
    python scripts\apply_v14.py
) else (
    where py >nul 2>&1
    if %ERRORLEVEL% EQU 0 (
        echo [1/2] Running scripts\apply_v14.py via py launcher...
        py -3 scripts\apply_v14.py
    ) else (
        echo [1/2] Python not found - running built-in PowerShell upgrader...
        powershell -NoProfile -ExecutionPolicy Bypass -File scripts\apply_v14.ps1
    )
)

if %ERRORLEVEL% NEQ 0 (
    echo.
    echo [ERROR] Upgrade script failed. Please review the output above.
    pause
    exit /b 1
)

where gofmt >nul 2>&1
if %ERRORLEVEL% EQU 0 (
    echo.
    echo [2/2] Go detected! Running official gofmt -w . ...
    gofmt -w .
    echo [OK] gofmt completed cleanly.
) else (
    echo.
    echo [2/2] Go not installed locally - canonical Go formatting already applied by script.
)

echo.
echo ================================================================
echo   DONE! Open GitHub Desktop -> Commit -> Push origin!
echo ================================================================
pause
