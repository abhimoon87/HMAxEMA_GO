"""Data, scan, detail, news, research, and India-intelligence bridge routes."""

from __future__ import annotations

import threading
import urllib.parse
from typing import TYPE_CHECKING, Any

if TYPE_CHECKING:
    from .local_server import BridgeState


def _q1(query: dict[str, list[str]], key: str, default: str = "") -> str:
    vals = query.get(key)
    return vals[0] if vals else default


def handle_meta(query: dict[str, list[str]]) -> tuple[int, dict[str, Any]]:
    from scanner.backend.settings_store import STRATEGY_LABELS, load_settings
    from scanner.shared.constants import RESULT_COLS, TREND_FILTERS
    from scanner.shared.market import (
        MARKET_OPTIONS,
        get_market,
        normalize_market,
        profile,
    )
    from scanner.shared.universes import _INDIA_UNIVERSES, _US_UNIVERSES

    settings = dict(load_settings())
    req_market = _q1(query, "market")
    active_market = normalize_market(req_market) if req_market else get_market()
    p = profile(active_market)
    if req_market and settings.get("market") != active_market:
        settings["market"] = active_market
        settings["index_symbol"] = p.default_index_symbol
        settings["universe"] = p.default_universe
    universes = list(
        (_US_UNIVERSES if active_market == "US" else _INDIA_UNIVERSES).keys()
    )
    return 200, {
        "market": active_market,
        "markets": list(MARKET_OPTIONS),
        "profile": {
            "code": p.code,
            "label": p.label,
            "title": p.title,
            "currency": p.currency,
            "price_decimals": p.price_decimals,
            "default_universe": p.default_universe,
            "hero_symbol": p.hero_symbol,
            "hero_label": p.hero_label,
            "extra_indices": [
                {"symbol": sym, "label": lbl} for sym, lbl in p.extra_indices
            ],
            "backtest_universes": dict(p.backtest_universes),
        },
        "universes": universes,
        "strategies": [{"key": k, "label": v} for k, v in STRATEGY_LABELS.items()],
        "timeframes": [
            {"key": "D", "label": "Daily"},
            {"key": "W", "label": "Weekly"},
            {"key": "M", "label": "Monthly"},
        ],
        "periods": [
            {"key": "6mo", "label": "6 Months"},
            {"key": "1y", "label": "1 Year"},
            {"key": "2y", "label": "2 Years"},
        ],
        "trend_filters": list(TREND_FILTERS),
        "ratings": ["All", "Excellent", "Good", "Moderate", "Poor"],
        "result_cols": list(RESULT_COLS),
        "settings": settings,
    }


def _quote_index(symbol: str, label: str) -> dict[str, Any] | None:
    from scanner.api.data_fetcher import fetch_index_data

    df = fetch_index_data(symbol, period="1y")
    if df is None or df.empty or "close" not in df.columns or len(df) < 2:
        return None
    cur = float(df["close"].iloc[-1])
    prev = float(df["close"].iloc[-2])
    chg = cur - prev
    pct = (chg / prev * 100.0) if prev else 0.0
    return {
        "symbol": symbol,
        "label": label,
        "level": round(cur, 2),
        "change": round(chg, 2),
        "pct": round(pct, 2),
    }


def handle_market(query: dict[str, list[str]]) -> tuple[int, dict[str, Any]]:
    from scanner.shared.market import profile

    p = profile(_q1(query, "market") or None)
    hero = _quote_index(p.hero_symbol, p.hero_label)
    if hero is None:
        return 200, {"available": False, "market": p.code, "quotes": []}
    quotes = [
        q for sym, lbl in p.extra_indices if (q := _quote_index(sym, lbl)) is not None
    ]
    return 200, {
        "available": True,
        "market": p.code,
        **hero,
        "quotes": quotes,
    }


def handle_scans(query: dict[str, list[str]]) -> tuple[int, dict[str, Any]]:
    from scanner.backend.settings_store import list_scans

    try:
        limit = max(1, min(200, int(_q1(query, "limit", "30"))))
    except ValueError:
        limit = 30
    market = _q1(query, "market") or None
    return 200, {"scans": list_scans(limit=limit, market=market)}


def handle_results(
    query: dict[str, list[str]], state: BridgeState
) -> tuple[int, dict[str, Any]]:
    from scanner.backend.settings_store import list_scans, load_results

    scan_id_raw = _q1(query, "scan_id")
    market = _q1(query, "market") or None
    with state.lock:
        ver = state.version

    def _cache(rows: list[dict[str, Any]], mkt: str | None) -> None:
        with state.lock:
            if not state.running and state.version == ver:
                state.rows = list(rows)
                if mkt:
                    state.active_market = mkt

    if scan_id_raw:
        try:
            sid = int(scan_id_raw)
        except ValueError:
            return 400, {"error": "Invalid scan_id"}
        rows = load_results(scan_id=sid, market=market) or []
        if market is None:
            for sc in list_scans(limit=200) or []:
                if sc.get("id") == sid and sc.get("market"):
                    market = str(sc["market"])
                    break
        _cache(rows, market)
        return 200, {"scan_id": sid, "rows": rows, "source": "history"}

    with state.lock:
        if state.running or (
            state.rows and (market is None or state.active_market == market)
        ):
            return 200, {
                "rows": list(state.rows),
                "version": state.version,
                "running": state.running,
                "source": "live",
            }

    sid = None
    if market:
        scans = list_scans(limit=1, market=market)
        sid = scans[0]["id"] if scans else None
        rows = load_results(scan_id=sid, market=market) if sid is not None else []
    else:
        rows = load_results() or []
    _cache(rows, market)
    return 200, {"scan_id": sid, "rows": rows, "source": "db"}


def handle_start_scan(
    body: dict[str, Any], state: BridgeState
) -> tuple[int, dict[str, Any]]:
    from scanner.api.openbar_client import is_loopback_url
    from scanner.backend.settings_store import (
        _sanitize_settings,
        load_settings,
        save_results,
        save_settings,
    )
    from scanner.shared.market import normalize_market, profile, set_market

    with state.lock:
        if state.running:
            return 409, {"error": "A scan is already running"}
        settings = load_settings()
        if isinstance(body.get("settings"), dict):
            raw_ov = body["settings"]
            if "openbar_url" in raw_ov and not is_loopback_url(str(raw_ov["openbar_url"])):
                return 400, {"error": "openbar_url must be a local loopback http:// address"}
            settings.update(_sanitize_settings(raw_ov))
        market = normalize_market(body.get("market") or settings.get("market", "IN"))
        set_market(market)
        settings["market"] = market
        universe = str(body.get("universe") or profile(market).default_universe)
        period = str(body.get("period") or settings.get("data_period") or "1y")
        timeframe = str(body.get("timeframe") or settings.get("timeframe") or "D")
        trend_filter = str(
            body.get("trend_filter") or settings.get("trend_filter") or "All"
        )
        settings["data_period"] = period
        settings["timeframe"] = timeframe
        settings["trend_filter"] = trend_filter
        save_settings(settings)

        from scanner.backend.scanner_engine import ScannerEngine

        engine = ScannerEngine()
        state.running = True
        state.progress = 0.0
        state.message = f"Starting {universe} scan…"
        state.rows = []
        state.warnings = []
        state.error = None
        state.version += 1
        state.active_engine = engine
        state.active_market = market
        state.log(f"Scan started: {market} · {universe} · {timeframe} · {period}")

    def _on_progress(val: float, text: str = "") -> None:
        with state.lock:
            state.progress = max(0.0, min(1.0, float(val)))
            if text:
                state.message = text

    def _on_batch(batch: list[dict[str, Any]]) -> None:
        if not batch:
            return
        with state.lock:
            by_ticker = {
                str(r.get("ticker") or ""): i for i, r in enumerate(state.rows)
            }
            for item in batch:
                tk = str(item.get("ticker") or "")
                if tk in by_ticker:
                    state.rows[by_ticker[tk]] = item
                else:
                    by_ticker[tk] = len(state.rows)
                    state.rows.append(item)
            state.version += 1

    def _run() -> None:
        engine.set_progress_callback(_on_progress)
        engine.set_log_callback(state.log)
        try:
            res = engine.scan_stream(
                universe=universe,
                settings=settings,
                period=period,
                timeframe=timeframe,
                trend_filter=trend_filter,
                on_batch=_on_batch,
            )
            with state.lock:
                state.rows = list(res.results or state.rows)
                state.warnings = list(res.warnings or [])
                state.error = res.error
                state.version += 1
                if res.cancelled:
                    state.message = "Stopped"
                    state.log("Scan stopped")
                elif res.error:
                    state.message = f"Error: {res.error}"
                    state.log(f"Scan error: {res.error}")
                else:
                    state.message = f"Done ({len(state.rows)} stocks)"
                    state.progress = 1.0
                    state.log(f"Scan complete: {len(state.rows)} stocks")
                rows_to_save = list(state.rows)
            if not res.cancelled and not res.error:
                try:
                    save_results(rows_to_save)
                except Exception as save_ex:  # noqa: BLE001 - keep live results if save fails
                    with state.lock:
                        state.message = f"Done ({len(rows_to_save)} stocks, save failed: {save_ex})"
                    state.log(f"Result save failed: {save_ex}")
        except Exception as ex:  # noqa: BLE001 - worker records failure in status
            with state.lock:
                state.error = str(ex)
                state.message = f"Error: {ex}"
                state.version += 1
            state.log(f"Scan failed: {ex}")
        finally:
            with state.lock:
                state.running = False
                state.active_engine = None

    threading.Thread(target=_run, daemon=True).start()
    return 202, {"started": True, "market": market, "universe": universe}


def handle_stop_scan(state: BridgeState) -> tuple[int, dict[str, Any]]:
    with state.lock:
        engine = state.active_engine
    if engine is None:
        return 200, {"stopping": False, "message": "No active scan"}
    engine.cancel()
    state.log("Cancel requested")
    return 200, {"stopping": True}


def handle_detail(ticker: str, state: BridgeState) -> tuple[int, dict[str, Any]]:
    from scanner.shared.detail_specs import SCORE_CATS, signal_specs
    from scanner.shared.trade_reasons import build_trade_reasons

    row = state.find_row(ticker)
    if row is None:
        return 404, {"error": f"Ticker not found in results: {ticker}"}
    signals = [
        {"label": label, "value": value, "role": role}
        for label, value, role in signal_specs(row)
    ]
    breakdown = [
        {
            "name": name,
            "key": key,
            "score": float(row.get(key, 0) or 0),
            "max": max_score,
            "role": role,
        }
        for name, key, max_score, role, _css in SCORE_CATS
    ]
    with state.lock:
        mkt = state.active_market
    return 200, {
        "ticker": row.get("ticker", ticker.upper()),
        "row": row,
        "signals": signals,
        "score_breakdown": breakdown,
        "reasons": build_trade_reasons(row, market=mkt),
    }


def handle_news(ticker: str, state: BridgeState) -> tuple[int, dict[str, Any]]:
    from scanner.backend.report import fetch_news_for_ticker

    row = state.find_row(ticker)
    if row is not None and "_news_items" in row:
        return 200, {"ticker": ticker.upper(), "items": row["_news_items"] or []}
    items = fetch_news_for_ticker(ticker) or []
    return 200, {"ticker": ticker.upper(), "items": items}


def handle_article(query: dict[str, list[str]]) -> tuple[int, dict[str, Any]]:
    url = _q1(query, "url").strip()
    parsed = urllib.parse.urlparse(url)
    if parsed.scheme not in ("http", "https") or not parsed.netloc:
        return 400, {"error": "Invalid article URL"}
    from scanner.api.channels import fetch_article

    text = fetch_article(url)
    return 200, {"url": url, "text": text}


def handle_research(ticker: str) -> tuple[int, dict[str, Any]]:
    from scanner.api.channels import exa_search
    from scanner.shared.market import is_us

    hint = "US" if is_us() else "NSE"
    results = exa_search(f"{ticker} {hint} stock news catalyst", 5)
    return 200, {"ticker": ticker.upper(), "results": results}


def handle_india_institutional(
    ticker: str, state: BridgeState
) -> tuple[int, dict[str, Any]]:
    from scanner.shared.market import is_us

    if is_us():
        return 404, {"available": False, "error": "India-only endpoint"}
    from scanner.api.indian_fundamentals import fetch_shareholding_pattern
    from scanner.api.indian_market import fetch_fii_dii_history, flow_window_pcts

    flow = fetch_fii_dii_history(cache_only=False)
    shp = fetch_shareholding_pattern(ticker)
    row = state.find_row(ticker) or {}

    def _flow_map(key: str) -> dict[str, float] | None:
        if not flow:
            return None
        total, recent = flow_window_pcts(flow, key)
        out = {
            lbl: val
            for lbl, val in (("20d", total), ("5d", recent))
            if val is not None
        }
        return out or None

    return 200, {
        "available": True,
        "ticker": ticker.upper(),
        "shareholding": shp,
        "promoter_holding": row.get("_promoter_holding"),
        "fii_flow": _flow_map("fii"),
        "dii_flow": _flow_map("dii"),
        "fii_latest": flow[0] if flow else None,
    }


def handle_india_peers(ticker: str) -> tuple[int, dict[str, Any]]:
    from scanner.shared.market import is_us

    if is_us():
        return 404, {"available": False, "error": "India-only endpoint"}
    from scanner.api.market_lens import get_peers

    return 200, {
        "available": True,
        "ticker": ticker.upper(),
        "peers": get_peers(ticker),
    }


def handle_india_quarterly(ticker: str) -> tuple[int, dict[str, Any]]:
    from scanner.shared.market import is_us

    if is_us():
        return 404, {"available": False, "error": "India-only endpoint"}
    from scanner.api.market_lens import get_quarterly

    return 200, {
        "available": True,
        "ticker": ticker.upper(),
        "quarterly": get_quarterly(ticker),
    }
