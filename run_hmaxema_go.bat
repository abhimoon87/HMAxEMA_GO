@echo off
cd /d "%~dp0"
set "HMAXEMA_GO_ROOT=%~dp0"
if exist "%~dp0.venv\Scripts\python.exe" (
    "%~dp0.venv\Scripts\python.exe" "%~dp0update_openbar.py" --check
    if errorlevel 10 (
        choice /C UL /N /T 8 /D L /M "Press U to update OpenBar now, or L to launch (auto-launch in 8s): "
        if errorlevel 2 goto launch
        "%~dp0.venv\Scripts\python.exe" "%~dp0update_openbar.py"
        if errorlevel 1 (
            echo OpenBar update failed. Press any key to launch current version...
            pause >nul
        )
    )
)
:launch
start "" "%~dp0openbar\work\hmaxema-openbar.exe"
