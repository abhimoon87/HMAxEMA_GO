# HMAxEMA_GO

Self-contained desktop swing-trading stock scanner for Indian (NSE/BSE) and US markets. Combines a Go/MyGo UI built on a vendored copy of [`OpenBar`](https://github.com/margbug01/OpenBar) (MIT license) with a loopback-only Python HTTP bridge (`engine_bridge/`) wrapping the Python scanner, backtester, and report engine (`scanner/`).

## Repository Layout

- `openbar/` — vendored `margbug01/OpenBar` (see [openbar/LICENSE](openbar/LICENSE) and `openbar/licenses/` for MIT attribution) with HMAxEMA integration in:
  - `openbar/work/internal/hmaxema/` — loopback HTTP client and sidecar manager.
  - `openbar/work/hmaxema_*.go` — dashboard, detail view, settings page, and dialogs.
  - `openbar/work/app.go`, `openbar/work/view.go` — shell wiring.
- `engine_bridge/` — stdlib-only loopback HTTP server (`127.0.0.1:19837`) exposing `scanner/` to the Go UI.
- `scanner/` — Python swing scanner, scoring, backtesters (`backtest.py`, `backtest_v2.py`), data providers, HTML/CSV reporter, SQLite store, and default `settings.json`.
- `HMA_EMA_Swing_Strategy_v2*.pine` — Pine v6 strategy scripts (standard + OpenBar-compatible).
- `run_bridge.bat` / `run_hmaxema_go.bat` — Windows launchers.

Runtime artifacts (`scanner/scanner.db`, `.venv/`, caches, `Reports/`, `scanner/api_config.json`, and compiled `.exe` binaries) are excluded from git. Download the prebuilt Windows binary from GitHub Releases or build it from source below.

## Quick Start (Windows)

### 1. Python environment

```powershell
python -m venv .venv
.\.venv\Scripts\pip install -r scanner\requirements.txt
```

Optional API keys can be configured with `.\.venv\Scripts\python.exe scanner\setup_api_keys.py` (writes `scanner/api_config.json`, which is gitignored).

### 2. Build the Go desktop app

```powershell
go -C openbar\work build -ldflags "-H=windowsgui" -o hmaxema-openbar.exe .
```

### 3. Run

Launch `.\run_hmaxema_go.bat` (the app auto-starts the local Python bridge on `http://127.0.0.1:19837`). To run the bridge standalone:

```powershell
.\run_bridge.bat
```

Check readiness: `http://127.0.0.1:19837/health`

## Tests & Lint

```powershell
.\.venv\Scripts\ruff.exe check engine_bridge
.\.venv\Scripts\python.exe -m pytest engine_bridge\test_local_server.py -q
go -C openbar\work test ./internal/hmaxema -v
go -C openbar\work test -run TestHx . -v
```

## License

- Vendored `openbar/` code remains under the MIT License — copyright (c) 2026 margbug01. See [openbar/LICENSE](openbar/LICENSE) and `openbar/licenses/`.
