"""Loopback-only HTTP bridge wrapping the existing ``scanner/`` engine.

Run from workspace root:
    .\\.venv\\Scripts\\python.exe HMAxEMA_GO\\engine_bridge\\local_server.py
"""

from __future__ import annotations

import json
import math
import os
import sys
import threading
import time
import urllib.parse
from collections import deque
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from typing import Any

# Self-contained root: imports the local scanner/ package relative to this repo.
_BRIDGE_DIR = str(Path(__file__).resolve().parent)
if _BRIDGE_DIR not in sys.path:
    sys.path.insert(0, _BRIDGE_DIR)
_REPO_ROOT = os.environ.get(
    "HMAXEMA_SCANNER_ROOT",
    str(Path(__file__).resolve().parents[1]),
)
if _REPO_ROOT not in sys.path:
    sys.path.insert(0, _REPO_ROOT)

DEFAULT_HOST = "127.0.0.1"
DEFAULT_PORT = 19837
_LOOPBACK_HOSTS = frozenset({"127.0.0.1", "localhost", "::1"})
_MAX_BODY_BYTES = 2 * 1024 * 1024
_LOG_MAX_LINES = 200


def is_loopback_host(header_value: str) -> bool:
    """Return True iff an HTTP Host header points to local loopback."""
    raw = str(header_value or "").strip()
    if not raw:
        return True
    parsed = urllib.parse.urlparse(f"http://{raw}")
    host = (parsed.hostname or "").lower()
    return host in _LOOPBACK_HOSTS


def is_allowed_origin(origin_value: str) -> bool:
    """Reject browser cross-origin requests; allow empty or loopback Origin."""
    raw = str(origin_value or "").strip()
    if not raw:
        return True
    parsed = urllib.parse.urlparse(raw)
    if parsed.scheme not in ("http", "https"):
        return False
    return (parsed.hostname or "").lower() in _LOOPBACK_HOSTS


class BridgeState:
    """Thread-safe shared state for active scans, logs, backtest, and audit."""

    def __init__(self) -> None:
        self.lock = threading.RLock()
        self.running = False
        self.progress = 0.0
        self.message = "Ready"
        self.rows: list[dict[str, Any]] = []
        self.warnings: list[str] = []
        self.error: str | None = None
        self.version = 0
        self.active_engine: Any = None
        self.active_market: str | None = None
        self.logs: deque[str] = deque(maxlen=_LOG_MAX_LINES)
        self.backtest_running = False
        self.backtest_status: dict[str, Any] = {"running": False, "message": "Idle"}
        self.last_audit: dict[str, Any] | None = None

    def log(self, msg: str) -> None:
        ts = time.strftime("%H:%M:%S")
        with self.lock:
            self.logs.append(f"[{ts}] {msg}")

    def snapshot_status(self) -> dict[str, Any]:
        with self.lock:
            return {
                "running": self.running,
                "progress": self.progress,
                "message": self.message,
                "rows_count": len(self.rows),
                "version": self.version,
                "warnings": list(self.warnings),
                "error": self.error,
                "logs": list(self.logs),
                "market": self.active_market,
            }

    def find_row(self, ticker: str) -> dict[str, Any] | None:
        needle = str(ticker or "").strip().upper()
        if not needle:
            return None
        with self.lock:
            pool = list(self.rows)
        for row in pool:
            if str(row.get("ticker") or "").strip().upper() == needle:
                return row
        from scanner.backend.settings_store import load_results

        for row in load_results() or []:
            if str(row.get("ticker") or "").strip().upper() == needle:
                return row
        return None


def _json_safe(value: Any) -> Any:
    """Convert non-JSON values (numpy scalars, NaN/Inf, sets, tuples) cleanly."""
    if value is None or isinstance(value, (bool, int, str)):
        return value
    if isinstance(value, float):
        if not math.isfinite(value):
            return None
        return value
    if hasattr(value, "item") and callable(value.item):
        try:
            return _json_safe(value.item())
        except (TypeError, ValueError):
            pass
    if isinstance(value, dict):
        return {str(k): _json_safe(v) for k, v in value.items()}
    if isinstance(value, (list, tuple, set, frozenset)):
        return [_json_safe(v) for v in value]
    return str(value)


def _dispatch_get(
    path: str, query: dict[str, list[str]], state: BridgeState
) -> tuple[int, dict[str, Any]]:
    import routes_data
    import routes_ops

    if path == "/health":
        with state.lock:
            scanning = state.running
        return 200, {"ok": True, "scanning": scanning, "api_version": "1"}
    if path == "/api/meta":
        return routes_data.handle_meta(query)
    if path == "/api/market":
        return routes_data.handle_market(query)
    if path == "/api/settings":
        return routes_ops.handle_get_settings()
    if path == "/api/settings/schema":
        return routes_ops.handle_settings_schema()
    if path == "/api/scans":
        return routes_data.handle_scans(query)
    if path == "/api/results":
        return routes_data.handle_results(query, state)
    if path == "/api/scan/status":
        return 200, state.snapshot_status()
    if path == "/api/backtest/status":
        return routes_ops.handle_backtest_status(state)
    if path == "/api/cache/status":
        return routes_ops.handle_cache_status()
    if path == "/api/article":
        return routes_data.handle_article(query)
    if path.startswith("/api/detail/"):
        ticker = urllib.parse.unquote(path[len("/api/detail/") :])
        return routes_data.handle_detail(ticker, state)
    if path.startswith("/api/news/"):
        ticker = urllib.parse.unquote(path[len("/api/news/") :])
        return routes_data.handle_news(ticker, state)
    if path.startswith("/api/research/"):
        ticker = urllib.parse.unquote(path[len("/api/research/") :])
        return routes_data.handle_research(ticker)
    if path.startswith("/api/india/institutional/"):
        ticker = urllib.parse.unquote(path[len("/api/india/institutional/") :])
        return routes_data.handle_india_institutional(ticker, state)
    if path.startswith("/api/india/peers/"):
        ticker = urllib.parse.unquote(path[len("/api/india/peers/") :])
        return routes_data.handle_india_peers(ticker)
    if path.startswith("/api/india/quarterly/"):
        ticker = urllib.parse.unquote(path[len("/api/india/quarterly/") :])
        return routes_data.handle_india_quarterly(ticker)
    return 404, {"error": f"Unknown endpoint: {path}"}


def _dispatch_post(
    path: str,
    query: dict[str, list[str]],
    body: dict[str, Any],
    state: BridgeState,
) -> tuple[int, dict[str, Any]]:
    import routes_data
    import routes_ops

    if path == "/api/settings":
        return routes_ops.handle_save_settings(body, state)
    if path == "/api/scan":
        return routes_data.handle_start_scan(body, state)
    if path == "/api/scan/stop":
        return routes_data.handle_stop_scan(state)
    if path == "/api/watchlist/import":
        return routes_ops.handle_watchlist_import(body)
    if path == "/api/export/html":
        return routes_ops.handle_export_html(body, state)
    if path == "/api/export/csv":
        return routes_ops.handle_export_csv(body, state)
    if path == "/api/backtest":
        return routes_ops.handle_start_backtest(body, state)
    if path == "/api/cache/clear":
        return routes_ops.handle_cache_clear(query, body)
    if path == "/api/audit/run":
        return routes_ops.handle_audit_run(body, state)
    if path == "/api/audit/apply":
        return routes_ops.handle_audit_apply(body, state)
    return 404, {"error": f"Unknown endpoint: {path}"}


def make_handler(state: BridgeState) -> type[BaseHTTPRequestHandler]:
    """Build an HTTP handler class closed over ``state``."""

    class BridgeHandler(BaseHTTPRequestHandler):
        def log_message(self, format: str, *args: Any) -> None:
            return

        def _send_json(self, code: int, payload: dict[str, Any]) -> None:
            raw = json.dumps(_json_safe(payload)).encode("utf-8")
            self.send_response(code)
            self.send_header("Content-Type", "application/json; charset=utf-8")
            self.send_header("Content-Length", str(len(raw)))
            self.send_header("Cache-Control", "no-store")
            self.end_headers()
            self.wfile.write(raw)

        def _check_loopback(self) -> bool:
            if not is_loopback_host(self.headers.get("Host", "")):
                self._send_json(403, {"error": "Non-loopback Host rejected"})
                return False
            if not is_allowed_origin(self.headers.get("Origin", "")):
                self._send_json(403, {"error": "Cross-origin request rejected"})
                return False
            return True

        def do_GET(self) -> None:
            if not self._check_loopback():
                return
            parsed = urllib.parse.urlparse(self.path)
            query = urllib.parse.parse_qs(parsed.query)
            try:
                code, payload = _dispatch_get(parsed.path, query, state)
            except Exception as ex:  # noqa: BLE001 - HTTP boundary returns JSON 500
                self._send_json(500, {"error": str(ex)})
                return
            self._send_json(code, payload)

        def do_POST(self) -> None:
            if not self._check_loopback():
                return
            parsed = urllib.parse.urlparse(self.path)
            query = urllib.parse.parse_qs(parsed.query)
            length_raw = self.headers.get("Content-Length", "0") or "0"
            try:
                length = int(length_raw)
            except ValueError:
                self._send_json(400, {"error": "Invalid Content-Length"})
                return
            if length < 0 or length > _MAX_BODY_BYTES:
                self._send_json(413, {"error": "Request body too large"})
                return
            body: dict[str, Any] = {}
            if length > 0:
                raw = self.rfile.read(length)
                try:
                    loaded = json.loads(raw.decode("utf-8"))
                except (UnicodeDecodeError, ValueError):
                    self._send_json(400, {"error": "Invalid JSON body"})
                    return
                if not isinstance(loaded, dict):
                    self._send_json(400, {"error": "JSON body must be an object"})
                    return
                body = loaded
            try:
                code, payload = _dispatch_post(parsed.path, query, body, state)
            except Exception as ex:  # noqa: BLE001 - HTTP boundary returns JSON 500
                self._send_json(500, {"error": str(ex)})
                return
            self._send_json(code, payload)

    return BridgeHandler


def create_server(
    host: str = DEFAULT_HOST,
    port: int = DEFAULT_PORT,
    state: BridgeState | None = None,
) -> ThreadingHTTPServer:
    """Create a loopback-only ``ThreadingHTTPServer``."""
    if host not in _LOOPBACK_HOSTS:
        raise ValueError(f"Bridge must bind to a loopback address, got {host!r}")
    st = state if state is not None else BridgeState()
    return ThreadingHTTPServer((host, port), make_handler(st))


def main() -> None:
    import multiprocessing

    multiprocessing.freeze_support()
    if len(sys.argv) >= 3 and sys.argv[1] == "--run-backtest":
        if sys.argv[2] == "weekly_v4_swing":
            from scanner.backend.backtest_v2 import main as bt_main
        else:
            from scanner.backend.backtest import main as bt_main
        bt_main()
        return
    port = int(os.environ.get("HMAXEMA_BRIDGE_PORT", DEFAULT_PORT))
    srv = create_server(DEFAULT_HOST, port)
    print(f"HMAxEMA engine bridge listening on http://{DEFAULT_HOST}:{port}")
    try:
        srv.serve_forever()
    except KeyboardInterrupt:
        pass
    finally:
        srv.server_close()


if __name__ == "__main__":
    main()
