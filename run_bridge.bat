@echo off
cd /d "%~dp0"
"%~dp0.venv\Scripts\python.exe" "%~dp0engine_bridge\local_server.py"
