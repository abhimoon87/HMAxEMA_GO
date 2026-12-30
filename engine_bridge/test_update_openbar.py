"""Unit tests for the stdlib-only OpenBar updater hooks."""

from __future__ import annotations

import sys
from pathlib import Path

import pytest

_ROOT = str(Path(__file__).resolve().parents[1])
if _ROOT not in sys.path:
    sys.path.insert(0, _ROOT)

import update_openbar as uo


def test_version_compare_and_local_version():
    assert uo.version_newer("v0.20.15", "v0.20.14")
    assert not uo.version_newer("v0.20.14", "v0.20.14")
    assert not uo.version_newer("v0.20.13", "v0.20.14")
    assert uo.local_openbar_version().startswith("v0.")


def test_patch_app_and_view_hooks_and_abort():
    app_src = "\tsecRev int // rev\nfunc shutdown() {\n\ta.closeScreener()\n}\n"
    patched_app = uo.patch_app_go(app_src)
    assert "*hmaxemaState" in patched_app
    assert "a.stopHMAxEMA()" in patched_app

    view_src = (
        "func (a *application) desktopShell(sk skin, chart func(), watchCol *ui.Signal[float32]) {\n"
        "\tc := ui.Current()\n"
        "\tpanelState := modelValue(a, func() int { return 0 })\n"
        "\t_ = panelState\n"
        "}\n"
        "func (a *application) skin() {\n"
        "\tmakePalette := func(dark bool) palette {\n"
        "\t\tst := styleSignal.Get()\n"
        "\t\treturn chartPalette(dark, &st)\n"
        "\t}\n"
        "}\n"
        "func (a *application) shortcuts() {\n"
        "\ta.navShortcuts()\n"
        "}\n"
        "func (a *application) toolbar() {\n"
        "\ta.toolsButton(t, k)\n"
        "}\n"
    )
    patched_view = uo.patch_view_go(view_src)
    assert "a.hmaxemaWorkspace(sk, chart)" in patched_view
    assert "hxOverlayChartPalette(k, a.hx.theme)" in patched_view
    assert "a.hmaxemaShortcuts()" in patched_view
    assert "a.hmaxemaToolbarButton(t, k)" in patched_view

    with pytest.raises(RuntimeError, match="anchor not found"):
        uo.patch_app_go("package main\n")
    with pytest.raises(RuntimeError, match="anchor not found"):
        uo.patch_view_go("package main\n")


def test_preserved_paths():
    assert uo._is_preserved(Path("work/go.mod"))
    assert uo._is_preserved(Path("work/hmaxema_panel.go"))
    assert uo._is_preserved(Path("work/internal/hmaxema/client.go"))
    assert not uo._is_preserved(Path("work/tabs.go"))
    assert not uo._is_preserved(Path("README.md"))
