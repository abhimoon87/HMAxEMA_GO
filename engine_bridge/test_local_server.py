"""Tests for HMAxEMA_GO loopback Python engine bridge."""

from __future__ import annotations

import json
import sys
import threading
import time
import urllib.error
import urllib.request
from pathlib import Path
from types import SimpleNamespace
from typing import Any

import pytest

_BRIDGE_DIR = str(Path(__file__).resolve().parent)
if _BRIDGE_DIR not in sys.path:
    sys.path.insert(0, _BRIDGE_DIR)

from local_server import BridgeState, create_server


def _req(
    port: int,
    method: str,
    path: str,
    body: dict[str, Any] | None = None,
    headers: dict[str, str] | None = None,
) -> tuple[int, dict[str, Any]]:
    data = json.dumps(body).encode("utf-8") if body is not None else None
    req = urllib.request.Request(
        f"http://127.0.0.1:{port}{path}",
        data=data,
        method=method,
        headers={
            "Content-Type": "application/json",
            **(headers or {}),
        },
    )
    try:
        with urllib.request.urlopen(req, timeout=3.0) as resp:
            return resp.status, json.loads(resp.read().decode("utf-8"))
    except urllib.error.HTTPError as ex:
        return ex.code, json.loads(ex.read().decode("utf-8"))


@pytest.fixture
def bridge():
    state = BridgeState()
    srv = create_server("127.0.0.1", 0, state=state)
    port = srv.server_address[1]
    t = threading.Thread(target=srv.serve_forever, daemon=True)
    t.start()
    yield port, state
    srv.shutdown()
    srv.server_close()


def test_refuses_non_loopback_bind():
    with pytest.raises(ValueError):
        create_server("0.0.0.0", 0)


def test_security_rejects_external_host_and_origin(bridge):
    port, _ = bridge
    code, body = _req(port, "GET", "/health", headers={"Host": "evil.example"})
    assert code == 403
    assert "Host" in body["error"]

    code, body = _req(
        port, "GET", "/health", headers={"Origin": "https://evil.example"}
    )
    assert code == 403
    assert "Origin" in body["error"] or "Cross-origin" in body["error"]


def test_health_and_meta_and_schema(bridge):
    port, _ = bridge
    code, health = _req(port, "GET", "/health")
    assert code == 200 and health["ok"] is True

    code, meta = _req(port, "GET", "/api/meta?market=US")
    assert code == 200
    assert meta["market"] == "US"
    assert "S&P 500" in meta["universes"]

    code, schema = _req(port, "GET", "/api/settings/schema")
    assert code == 200
    assert "fast_ma_len" in schema["bounds"]


def test_india_endpoints_blocked_in_us_mode(bridge):
    port, _ = bridge
    from scanner.shared.market import set_market

    set_market("US")
    code, _ = _req(port, "GET", "/api/india/peers/AAPL")
    assert code == 404
    code, _ = _req(port, "GET", "/api/india/quarterly/AAPL")
    assert code == 404
    code, _ = _req(port, "GET", "/api/india/institutional/AAPL")
    assert code == 404


def test_meta_switches_market_cleanly(bridge):
    port, _state = bridge
    code, orig = _req(port, "GET", "/api/meta")
    assert code == 200
    orig_mkt = orig["market"]
    try:
        code, in_meta = _req(port, "GET", "/api/meta?market=IN")
        assert code == 200
        assert in_meta["market"] == "IN"
        assert "NIFTY 50" in in_meta["universes"]

        code, us_meta = _req(port, "GET", "/api/meta?market=US")
        assert code == 200
        assert us_meta["market"] == "US"
        assert "S&P 500" in us_meta["universes"]
    finally:
        _req(port, "GET", f"/api/meta?market={orig_mkt}")


def test_detail_watchlist_import_and_settings_validation(bridge):
    port, state = bridge
    state.rows = [
        {
            "ticker": "TCX",
            "total": 62.0,
            "combined_rating": "GOOD",
            "close": 18.12,
            "entry_signal": True,
            "ma_bullish": True,
            "above_poc": True,
            "vp_poc": 14.51,
            "rsi_val": 58.0,
            "adx_val": 25.0,
        }
    ]
    code, detail = _req(port, "GET", "/api/detail/TCX")
    assert code == 200
    assert detail["ticker"] == "TCX"
    assert len(detail["score_breakdown"]) == 10
    assert detail["signals"]

    code, imp = _req(
        port, "POST", "/api/watchlist/import", {"text": "AAPL\nMSFT,note\nAAPL\nTicker"}
    )
    assert code == 200
    assert imp["tickers"] == ["AAPL", "MSFT"]

    code, bad = _req(
        port, "POST", "/api/settings", {"openbar_url": "https://evil.example"}
    )
    assert code == 400
    assert "loopback" in bad["error"]


def test_scan_lifecycle_double_start_guard_and_cancel(bridge, monkeypatch):
    port, _state = bridge
    gate = threading.Event()

    class _FakeEngine:
        def __init__(self):
            self._cancel = threading.Event()

        def set_progress_callback(self, _cb):
            pass

        def set_log_callback(self, _cb):
            pass

        def cancel(self):
            self._cancel.set()
            gate.set()

        def scan_stream(self, **kwargs):
            cb = kwargs.get("on_batch")
            if cb:
                cb([{"ticker": "ROTO", "total": 74.0}])
            gate.wait(timeout=2.0)

            return SimpleNamespace(
                results=[{"ticker": "ROTO", "total": 74.0}],
                warnings=[],
                error=None,
                cancelled=self._cancel.is_set(),
            )

    monkeypatch.setattr("scanner.backend.scanner_engine.ScannerEngine", _FakeEngine)
    monkeypatch.setattr("scanner.backend.settings_store.save_settings", lambda _s: None)
    monkeypatch.setattr("scanner.backend.settings_store.save_results", lambda _r: None)

    code, started = _req(
        port,
        "POST",
        "/api/scan",
        {"market": "IN", "universe": "NIFTY 50", "period": "2y", "timeframe": "W"},
    )
    assert code == 202 and started["started"] is True

    # Double start rejected with 409
    code, _ = _req(port, "POST", "/api/scan", {"market": "IN"})
    assert code == 409

    time.sleep(0.1)
    code, res = _req(port, "GET", "/api/results?market=IN")
    assert code == 200 and res["rows"][0]["ticker"] == "ROTO"

    code, stopped = _req(port, "POST", "/api/scan/stop", {})
    assert code == 200 and stopped["stopping"] is True
    for _ in range(20):
        _, st = _req(port, "GET", "/api/scan/status")
        if not st["running"]:
            break
        time.sleep(0.05)
    assert st["running"] is False


def test_cache_clear_rejects_invalid_kind(bridge):
    port, _ = bridge
    code, _ = _req(port, "POST", "/api/cache/clear?kind=bogus", {})
    assert code == 400


def test_csv_export_audit_and_india_flow_shapes(bridge, monkeypatch, tmp_path):
    port, state = bridge
    monkeypatch.setattr("scanner.shared.constants.REPORTS_DIR", str(tmp_path))
    state.rows = [{"ticker": "INFY", "total": 72.0, "combined_rating": "EXCELLENT", "close": 1500.0}]
    code, exp = _req(port, "POST", "/api/export/csv", {})
    assert code == 200 and exp["rows"] == 1
    assert (tmp_path / exp["filename"]).is_file()

    called = {}

    def _fake_audit(period="3y"):
        called["period"] = period
        return {"period": period, "unannotated_stale": []}

    monkeypatch.setattr("scanner.backend.audit_stale_members.audit_all_universes", _fake_audit)
    code, aud = _req(port, "POST", "/api/audit/run", {"period": "1y"})
    assert code == 200 and called["period"] == "1y" and aud["audit"]["period"] == "1y"

    from scanner.shared.market import set_market

    set_market("IN")
    monkeypatch.setattr(
        "scanner.api.indian_market.fetch_fii_dii_history",
        lambda cache_only=False: [{"fii": 100.0, "dii": -50.0}],
    )
    monkeypatch.setattr(
        "scanner.api.indian_market.flow_window_pcts",
        lambda history, key: (12.5, -3.2) if key == "fii" else (None, 4.1),
    )
    monkeypatch.setattr(
        "scanner.api.indian_fundamentals.fetch_shareholding_pattern",
        lambda ticker: {"series": {}},
    )
    code, inst = _req(port, "GET", "/api/india/institutional/INFY")
    assert code == 200
    assert inst["fii_flow"] == {"20d": 12.5, "5d": -3.2}
    assert inst["dii_flow"] == {"5d": 4.1}
