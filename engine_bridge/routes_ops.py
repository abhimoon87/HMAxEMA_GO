"""Settings, watchlist import, export, backtest, cache, and audit bridge routes."""

from __future__ import annotations

import csv
import os
import subprocess
import sys
import threading
from datetime import datetime
from pathlib import Path
from typing import TYPE_CHECKING, Any

if TYPE_CHECKING:
    from .local_server import BridgeState


def handle_get_settings() -> tuple[int, dict[str, Any]]:
    from scanner.backend.settings_store import load_settings

    return 200, {"settings": load_settings()}


def handle_save_settings(
    body: dict[str, Any], state: BridgeState | None = None
) -> tuple[int, dict[str, Any]]:
    from scanner.api.openbar_client import is_loopback_url
    from scanner.backend.settings_store import (
        _sanitize_settings,
        load_settings,
        save_settings,
    )
    from scanner.shared.market import set_market

    updates = body.get("settings") if isinstance(body.get("settings"), dict) else body
    if "openbar_url" in updates and not is_loopback_url(str(updates["openbar_url"])):
        return 400, {"error": "openbar_url must be a local loopback http:// address"}
    clean_updates = _sanitize_settings(updates)

    def _apply() -> dict[str, Any]:
        merged = load_settings()
        merged.update(clean_updates)
        if "market" in merged:
            set_market(merged["market"])
        save_settings(merged)
        return load_settings()

    if state is not None:
        with state.lock:
            return 200, {"settings": _apply()}
    return 200, {"settings": _apply()}


def handle_settings_schema() -> tuple[int, dict[str, Any]]:
    from scanner.backend.settings_store import (
        DEFAULT_SETTINGS,
        SETTING_BOUNDS,
        STRATEGY_LABELS,
    )

    bounds = {
        k: {"type": kind, "min": lo, "max": hi}
        for k, (kind, lo, hi) in SETTING_BOUNDS.items()
    }
    return 200, {
        "defaults": DEFAULT_SETTINGS,
        "bounds": bounds,
        "strategies": dict(STRATEGY_LABELS),
        "ma_types": ["HMA", "EMA", "SMA", "KAMA", "VWMA"],
        "entry_modes": ["classic", "high_probability", "custom"],
    }


def handle_watchlist_import(body: dict[str, Any]) -> tuple[int, dict[str, Any]]:
    from scanner.shared.constants import parse_watchlist_text

    text = str(body.get("text") or "")
    try:
        limit = int(body.get("limit") if body.get("limit") is not None else 1000)
    except (TypeError, ValueError):
        return 400, {"error": "limit must be an integer"}
    tickers = parse_watchlist_text(text, limit=max(1, min(5000, limit)))
    return 200, {"tickers": tickers, "count": len(tickers)}


def _export_rows(
    body: dict[str, Any], state: BridgeState
) -> tuple[list[dict[str, Any]], str]:
    from scanner.backend.settings_store import load_results

    with state.lock:
        rows = list(state.rows)
        mkt = str(body.get("market") or "").strip() or state.active_market
    if not rows:
        rows = load_results(market=mkt) or []
    return rows, mkt


def handle_export_html(
    body: dict[str, Any], state: BridgeState
) -> tuple[int, dict[str, Any]]:
    from scanner.backend.report import generate_html_report, save_report
    from scanner.backend.settings_store import load_settings
    from scanner.shared.constants import REPORTS_DIR, score_of
    from scanner.shared.market import profile

    rows, mkt = _export_rows(body, state)
    if not rows:
        return 400, {"error": "No scan results to export"}
    settings = load_settings()
    try:
        threshold = float(
            body.get("threshold")
            if body.get("threshold") is not None
            else settings.get("min_score", 50)
        )
    except (TypeError, ValueError):
        return 400, {"error": "threshold must be a number"}
    tf_raw = str(body.get("timeframe") or settings.get("timeframe", "D"))
    tf_label = {"D": "Daily", "W": "Weekly", "M": "Monthly"}.get(tf_raw, "Daily")
    universe = str(body.get("universe") or profile(mkt).default_universe)
    extra_filters = body.get("filters") if isinstance(body.get("filters"), dict) else {}
    filters = {
        **extra_filters,
        "scanned": len(rows),
        "above": sum(1 for r in rows if score_of(r) >= threshold),
    }
    news_tickers = body.get("news_tickers")
    if isinstance(news_tickers, list) and news_tickers:
        wanted = {str(t).strip().upper() for t in news_tickers if t}
        news_targets = [r for r in rows if str(r.get("ticker") or "").strip().upper() in wanted]
    else:
        news_targets = rows
    os.makedirs(REPORTS_DIR, exist_ok=True)
    html = generate_html_report(
        rows,
        title="HMAxEMA Scanner",
        threshold=threshold,
        fetch_news=bool(body.get("fetch_news", True)),
        meta=[f"🌐 {universe}", f"📊 {tf_label}"],
        filters=filters,
        news_targets=news_targets,
    )
    filename = f"scanner_report_{datetime.now().strftime('%Y%m%d_%H%M%S')}.html"
    filepath = os.path.join(REPORTS_DIR, filename)
    save_report(html, filepath)
    return 200, {"filename": filename, "path": filepath}


def handle_export_csv(
    body: dict[str, Any], state: BridgeState
) -> tuple[int, dict[str, Any]]:
    from scanner.backend.report import prune_old
    from scanner.shared.constants import REPORTS_DIR

    rows, _mkt = _export_rows(body, state)
    if not rows:
        return 400, {"error": "No scan results to export"}
    os.makedirs(REPORTS_DIR, exist_ok=True)
    filename = f"scanner_results_{datetime.now().strftime('%Y%m%d_%H%M%S')}.csv"
    filepath = os.path.join(REPORTS_DIR, filename)
    with open(filepath, "w", newline="", encoding="utf-8") as fh:
        writer = csv.writer(fh)
        writer.writerow(
            [
                "Rank",
                "Ticker",
                "Score",
                "Rating",
                "Price",
                "MA_Signal",
                "POC",
                "Both_MA",
                "Trend",
                "Momentum",
                "RSI",
                "MACD",
                "Volume",
                "RelStrength",
                "Fundamentals",
                "Direction",
                "RSI_Val",
                "ADX",
                "1M_Change",
                "Volatility_Stat",
                "Sideways",
            ]
        )
        for i, r in enumerate(rows, 1):
            ma_signal = "Bull" if r.get("ma_bullish") else "Bear"
            if r.get("ma_bullish") and r.get("ma_crossed_above"):
                bars = r.get("crossover_bars_ago")
                ma_signal += f" (x{bars}b)" if bars is not None else " (x)"
            elif not r.get("ma_bullish") and r.get("ma_crossed_below"):
                b_bars = r.get("bear_crossover_bars_ago")
                ma_signal += f" (x{b_bars}b)" if b_bars is not None else " (x)"
            poc = (
                f"Above ({r.get('vp_poc', '—')})"
                if r.get("above_poc")
                else f"Below ({r.get('vp_poc', '—')})"
            )
            writer.writerow(
                [
                    i,
                    r.get("ticker", ""),
                    r.get("total", 0) or 0,
                    r.get("combined_rating", "POOR"),
                    r.get("close"),
                    ma_signal,
                    poc,
                    "Yes" if r.get("close_above_both_ma") else "No",
                    r.get("trend"),
                    r.get("momentum"),
                    r.get("rsi"),
                    r.get("macd"),
                    r.get("volume"),
                    r.get("rel_str"),
                    r.get("fundamentals", 0),
                    r.get("trend_dir", ""),
                    r.get("rsi_val"),
                    r.get("adx_val"),
                    r.get("pc1m"),
                    r.get("volat_stat", ""),
                    "Yes" if r.get("is_sideways") else "No",
                ]
            )
    prune_old(REPORTS_DIR, "scanner_results_*.csv", keep=4)
    return 200, {"filename": filename, "path": filepath, "rows": len(rows)}


def handle_backtest_status(state: BridgeState) -> tuple[int, dict[str, Any]]:
    with state.lock:
        return 200, dict(state.backtest_status)


def handle_start_backtest(
    body: dict[str, Any], state: BridgeState
) -> tuple[int, dict[str, Any]]:
    from scanner.backend.settings_store import load_settings, save_settings
    from scanner.shared.constants import REPORTS_DIR

    with state.lock:
        if state.backtest_running:
            return 409, {"error": "Backtest already running"}
        state.backtest_running = True
        state.backtest_status = {"running": True, "message": "Running backtest…"}

    settings = load_settings()
    save_settings(settings)
    strategy = str(body.get("strategy") or settings.get("strategy", "daily_screener"))
    mod = (
        "scanner.backend.backtest_v2"
        if strategy == "weekly_v4_swing"
        else "scanner.backend.backtest"
    )
    html_path = os.path.join(REPORTS_DIR, "backtest_report.html")
    csv_path = os.path.join(REPORTS_DIR, "backtest_trades.csv")

    cmd = (
        [sys.executable, "--run-backtest", strategy]
        if getattr(sys, "frozen", False)
        else [sys.executable, "-m", mod]
    )

    def _run() -> None:
        try:
            proc = subprocess.run(
                cmd,
                cwd=str(Path(__file__).resolve().parents[1]),
                capture_output=True,
                text=True,
                check=False,
            )
            ok = proc.returncode == 0
            msg = "Backtest finished" if ok else f"Backtest exited {proc.returncode}"
            if not ok and proc.stderr:
                tail = [ln.strip() for ln in proc.stderr.splitlines() if ln.strip()]
                if tail:
                    msg = f"{msg}: {tail[-1][:240]}"
            with state.lock:
                state.backtest_status = {
                    "running": False,
                    "ok": ok,
                    "message": msg,
                    "html_path": html_path if os.path.isfile(html_path) else None,
                    "csv_path": csv_path if os.path.isfile(csv_path) else None,
                }
        except Exception as ex:  # noqa: BLE001 - worker records failure in status
            with state.lock:
                state.backtest_status = {
                    "running": False,
                    "ok": False,
                    "message": str(ex),
                }
        finally:
            with state.lock:
                state.backtest_running = False

    threading.Thread(target=_run, daemon=True).start()
    return 202, {"started": True, "module": mod}


def handle_cache_status() -> tuple[int, dict[str, Any]]:
    from scanner.api import cache_manager

    return 200, {
        "negative": {
            "count": len(cache_manager.negative_load()),
            "ttl_hours": cache_manager.negative_ttl_hours(),
        },
        "enrichment": {
            "count": cache_manager.enrichment_size(),
            "stats": cache_manager.enrichment_stats(),
            "ttl_hours": cache_manager.enrichment_ttl_hours(),
        },
        "price": cache_manager.cache_health(),
    }


def handle_cache_clear(
    query: dict[str, list[str]], body: dict[str, Any]
) -> tuple[int, dict[str, Any]]:
    from scanner.api import cache_manager

    kind = str((query.get("kind") or [body.get("kind") or ""])[0]).strip().lower()
    if kind == "neg":
        cache_manager.negative_update(clears=list(cache_manager.negative_load().keys()))
        return 200, {"cleared": "neg"}
    if kind == "enrich":
        cache_manager.enrichment_clear()
        return 200, {"cleared": "enrich"}
    if kind == "price":
        removed = cache_manager.prune_stale_cache(force=True)
        return 200, {"cleared": "price", "removed": removed}
    return 400, {"error": "kind must be one of: neg, enrich, price"}


def handle_audit_run(
    body: dict[str, Any], state: BridgeState
) -> tuple[int, dict[str, Any]]:
    from scanner.backend.audit_stale_members import audit_all_universes

    period = str(body.get("period") or "3y")
    res = audit_all_universes(period=period)
    with state.lock:
        state.last_audit = res
    return 200, {"audit": res}


def handle_audit_apply(
    body: dict[str, Any], state: BridgeState
) -> tuple[int, dict[str, Any]]:
    if getattr(sys, "frozen", False):
        return 400, {"error": "Cannot modify bundled universes.py in a frozen build"}
    from scanner.backend.audit_stale_members import apply_fixes

    with state.lock:
        res = state.last_audit
    if res is None:
        return 400, {"error": "Run /api/audit/run first"}
    dry_run = bool(body.get("dry_run", False))
    applied = apply_fixes(res, dry_run=dry_run)
    return 200, {"applied": applied, "dry_run": dry_run}
