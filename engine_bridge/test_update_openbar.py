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
    assert "a.closeScreener()\n\ta.stopHMAxEMA()\n" in patched_app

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
    assert "a.navShortcuts()\n\ta.hmaxemaShortcuts()\n" in patched_view
    assert "a.toolsButton(t, k)\n\tdivider(k)\n" in patched_view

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


def test_tag_validation_zip_slip_and_brace_strings(tmp_path):
    import io
    import zipfile

    assert uo._validate_tag("v0.20.17") == "v0.20.17"
    with pytest.raises(RuntimeError, match="Unexpected tag"):
        uo._validate_tag("../evil")

    buf = io.BytesIO()
    with zipfile.ZipFile(buf, "w") as zf:
        zf.writestr("../escape.txt", "boom")
    buf.seek(0)
    with zipfile.ZipFile(buf) as zf:
        with pytest.raises(RuntimeError, match="Unsafe zip path"):
            uo._safe_extract(zf, tmp_path / "out")

    # Brace inside comment/string must not break desktopShell wrapping.
    src = (
        "func (a *application) desktopShell(sk skin, chart func(), watchCol *ui.Signal[float32]) {\n"
        "\tpanelState := modelValue(a, func() int { return 0 })\n"
        "\t_ = \"}\" // }\n"
        "\t_ = panelState\n"
        "}\n"
    )
    wrapped = uo._wrap_desktop_shell(src)
    assert "a.hmaxemaWorkspace(sk, chart)" in wrapped
    assert wrapped.endswith("\t})\n}\n")
