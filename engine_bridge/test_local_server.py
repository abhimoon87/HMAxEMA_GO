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


def test_results_caches_rows_for_detail_lookup(bridge, monkeypatch):
    import scanner.backend.settings_store as ss

    port, state = bridge
    state.rows = []
    us_row = {
        "ticker": "HII",
        "total": 61.3,
        "combined_rating": "EXCELLENT",
        "close": 320.35,
        "entry_signal": True,
        "ma_bullish": True,
        "above_poc": True,
        "vp_poc": 306.39,
        "rsi_val": 56.7,
        "adx_val": 20.7,
    }
    monkeypatch.setattr(
        ss,
        "list_scans",
        lambda limit=1, market=None: [{"id": 233, "market": "US"}]
        if market in (None, "US")
        else [],
    )
    monkeypatch.setattr(
        ss,
        "load_results",
        lambda scan_id=None, market=None: [us_row] if scan_id == 233 else [],
    )
    code, res = _req(port, "GET", "/api/results?market=US")
    assert code == 200
    assert res["source"] == "db"
    assert state.active_market == "US"
    code, detail = _req(port, "GET", "/api/detail/HII")
    assert code == 200
    assert detail["ticker"] == "HII"
    assert len(detail["score_breakdown"]) == 10
    assert any("$306.39" in r for r in detail["reasons"])
    assert not any("₹" in r for r in detail["reasons"])

    # History branch without ?market= still resolves market & caches rows.
    state.rows = []
    state.active_market = "IN"
    code, hres = _req(port, "GET", "/api/results?scan_id=233")
    assert code == 200
    assert hres["source"] == "history"
    assert state.active_market == "US"
    code, hdet = _req(port, "GET", "/api/detail/HII")
    assert code == 200
    assert any("$306.39" in r for r in hdet["reasons"])


def test_audit_regressions(bridge, monkeypatch, tmp_path):
    import scanner.backend.settings_store as ss
    from scanner.shared import db
    from scanner.shared.detail_specs import ma_chip
    from scanner.shared.market import get_market, set_market

    port, state = bridge
    orig_market = get_market()
    db.set_db_path(str(tmp_path / "test_audit.db"))
    monkeypatch.setattr(ss, "RESULTS_FILE", str(tmp_path / "last_results.json"))
    try:
        # 1. ma_chip handles explicit None crossover bar counts without TypeError.
        txt, _role = ma_chip({"ma_bullish": True, "ma_crossed_above": True, "crossover_bars_ago": None})
        assert "Bull" in txt
        btxt, _brole = ma_chip({"ma_bullish": False, "ma_crossed_below": True, "bear_crossover_bars_ago": None})
        assert "Bear" in btxt

        # 2. /api/scan rejects non-loopback openbar_url inside nested settings.
        code, bad_scan = _req(
            port, "POST", "/api/scan", {"settings": {"openbar_url": "https://evil.example"}}
        )
        assert code == 400
        assert "loopback" in bad_scan["error"]

        # 3. /api/export/html returns 400 (not 500) on invalid threshold.
        state.rows = [{"ticker": "HII", "total": 70.0, "combined_rating": "EXCELLENT"}]
        code, bad_exp = _req(port, "POST", "/api/export/html", {"threshold": "not-a-number"})
        assert code == 400
        assert "threshold" in bad_exp["error"]

        # 4. save_results keeps separate history caps per market (isolated temp DB).
        monkeypatch.setattr(ss, "SCAN_HISTORY_LIMIT", 2)
        set_market("IN")
        ss.save_results([{"ticker": "INFY", "total": 60}])
        set_market("US")
        ss.save_results([{"ticker": "AAPL", "total": 70}])
        ss.save_results([{"ticker": "MSFT", "total": 75}])
        assert len(ss.list_scans(market="IN")) == 1
        assert len(ss.list_scans(market="US")) == 2
    finally:
        set_market(orig_market)
        db.set_db_path(None)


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


def test_settings_sanitize_limit_400_and_smoke_routes(bridge, monkeypatch, tmp_path):
    port, state = bridge
    # Invalid limit returns 400 instead of 500
    code, _ = _req(port, "POST", "/api/watchlist/import", {"text": "INFY", "limit": "abc"})
    assert code == 400

    # Settings save sanitizes out-of-range / wrong-type updates
    saved = {}
    monkeypatch.setattr("scanner.backend.settings_store.load_settings", lambda: {"market": "IN", "fast_ma_len": 40, "min_score": 50.0})
    monkeypatch.setattr("scanner.backend.settings_store.save_settings", lambda s: saved.update(s))
    code, _ = _req(port, "POST", "/api/settings", {"fast_ma_len": -5, "min_score": "bad", "ui_theme": "midnight"})
    assert code == 200
    assert saved["fast_ma_len"] == 40
    assert saved["min_score"] == 50.0
    assert saved["ui_theme"] == "midnight"
    code, _ = _req(port, "POST", "/api/settings", {"ui_theme": "emerald"})
    assert code == 200 and saved["ui_theme"] == "emerald"
    code, _ = _req(port, "POST", "/api/settings", {"ui_theme": "aqua"})
    assert code == 200 and saved["ui_theme"] == "emerald"
    code, _ = _req(port, "POST", "/api/settings", {"ui_theme": "frost"})
    assert code == 200 and saved["ui_theme"] == "emerald"
    code, _ = _req(port, "POST", "/api/settings", {"ui_theme": "neon-banana"})
    assert code == 200 and saved["ui_theme"] == "emerald"

    # GET /api/meta?market=... does not persist market change
    code, meta_us = _req(port, "GET", "/api/meta?market=US")
    assert code == 200 and meta_us["market"] == "US"
    assert saved["market"] == "IN"

    # Smoke tests for scans, news, and HTML export
    monkeypatch.setattr("scanner.backend.settings_store.list_scans", lambda limit=30, market=None: [{"id": 1, "created_at": "2026-12-29T10:00:00", "market": "IN", "rows": 5}])
    code, scans = _req(port, "GET", "/api/scans")
    assert code == 200 and scans["scans"][0]["rows"] == 5

    monkeypatch.setattr("scanner.backend.report.fetch_news_for_ticker", lambda ticker: [{"title": "Hi", "provider": "Reuters", "date": "2026-12-29"}])
    code, news = _req(port, "GET", "/api/news/INFY")
    assert code == 200 and news["items"][0]["provider"] == "Reuters"

    monkeypatch.setattr("scanner.shared.constants.REPORTS_DIR", str(tmp_path))
    monkeypatch.setattr("scanner.backend.report.generate_html_report", lambda *a, **k: "<html>ok</html>")
    state.rows = [{"ticker": "INFY", "total": 72.0}]
    code, exp = _req(port, "POST", "/api/export/html", {"fetch_news": False})
    assert code == 200 and (tmp_path / exp["filename"]).read_text() == "<html>ok</html>"


def test_indicators_backtest_position_and_weekly_cache():
    import pandas as pd

    from scanner.backend.backtest_models import Position
    from scanner.backend.backtest_position import update_position
    from scanner.backend.scoring import _WEEKLY_CACHE, to_weekly
    from scanner.shared.indicators import adx, rsi

    flat = pd.Series([100.0] * 30)
    assert rsi(flat).iloc[-1] == 50.0
    assert adx(flat, flat, flat).iloc[-1] == 0.0

    # Target hit and wide low on the same bar must NOT stop out on that bar
    pos = Position(
        ticker="TEST",
        entry_date=pd.Timestamp("2026-01-01"),
        entry_price=100.0,
        entry_score=70.0,
        stop_loss=90.0,
        target_price=110.0,
        shares=10,
        sector="IT",
    )
    bar = pd.Series({"open": 100.0, "high": 115.0, "low": 95.0, "close": 112.0}, name=pd.Timestamp("2026-01-02"))
    res = update_position(pos, bar, 1, {"trail_pct": 5.0})
    assert res is None and pos.hit_target is True

    # Weekly cache stores only the resampled DataFrame (not the input df)
    _WEEKLY_CACHE.clear()
    idx = pd.date_range("2026-01-01", periods=10, freq="D")
    df = pd.DataFrame({"open": 100.0, "high": 101.0, "low": 99.0, "close": 100.0, "volume": 1000.0}, index=idx)
    out = to_weekly(df)
    assert out is not None and not isinstance(next(iter(_WEEKLY_CACHE.values())), tuple)


def test_us_cap_universes_and_wiki_normalization(bridge, monkeypatch):
    import scanner.api.symbol_fetcher as sf
    import scanner.shared.universes as u
    from scanner.shared.market import get_market, set_market

    port, _ = bridge
    code, meta = _req(port, "GET", "/api/meta?market=US")
    assert code == 200
    for name in ("US LARGE CAP", "US MID CAP", "US SMALL CAP"):
        assert name in meta["universes"]

    orig_mkt = get_market()
    orig_mid = u._US_UNIVERSES["US MID CAP"]
    orig_small = u._US_UNIVERSES["US SMALL CAP"]
    try:
        set_market("US")
        assert u.get_universe("US LARGE CAP") == u.SP_500

        fake_mid = [f"M{i}" for i in range(300)]
        fake_small = [f"S{i}" for i in range(450)]
        monkeypatch.setattr(sf, "fetch_us_midcap", lambda: fake_mid)
        monkeypatch.setattr(sf, "fetch_us_smallcap", lambda: fake_small)
        assert u.get_universe("US MID CAP") == fake_mid
        assert u.get_universe("sp600") == fake_small

        # Offline / error leaves cached list intact without raising
        def _boom():
            raise RuntimeError("offline")

        monkeypatch.setattr(sf, "fetch_us_midcap", _boom)
        u._US_UNIVERSES["US MID CAP"] = []
        assert u.get_universe("US MID CAP") == []

        # Symbol normalization: dot -> dash, reject truncated tables
        html = "<table><tr><th>Symbol</th></tr><tr><td>BRK.B</td></tr><tr><td>AA</td></tr></table>"
        monkeypatch.setattr(
            "requests.get",
            lambda *a, **k: SimpleNamespace(text=html, raise_for_status=lambda: None),
        )
        assert sf._fetch_us_wiki_index("https://example.invalid", 2) == ["AA", "BRK-B"]
        with pytest.raises(ValueError):
            sf._fetch_us_wiki_index("https://example.invalid", 10)
    finally:
        u._US_UNIVERSES["US MID CAP"] = orig_mid
        u._US_UNIVERSES["US SMALL CAP"] = orig_small
        set_market(orig_mkt)
