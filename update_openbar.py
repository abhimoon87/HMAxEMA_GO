"""Safe updater for the vendored margbug01/OpenBar copy in HMAxEMA_GO.

Stdlib only. Checks the latest GitHub release, downloads the tag zip, applies
the HMAxEMA hooks to upstream app.go/view.go in memory first (aborting before
writing anything if an anchor moved), updates upstream files while preserving
HMAxEMA files and go.mod/go.sum, and rebuilds openbar/work/hmaxema-openbar.exe.

Exit codes:
  0  up to date, updated successfully, or offline during --check
  10 update available (--check mode only)
  1  error during update or build
"""

from __future__ import annotations

import argparse
import io
import json
import os
import re
import shutil
import subprocess
import sys
import tempfile
import urllib.error
import urllib.request
import zipfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
OPENBAR_DIR = ROOT / "openbar"
WORK_DIR = OPENBAR_DIR / "work"
API_LATEST = "https://api.github.com/repos/margbug01/OpenBar/releases/latest"
ARCHIVE_URL = "https://github.com/margbug01/OpenBar/archive/refs/tags/{tag}.zip"
EXIT_UPDATE_AVAILABLE = 10

_PRESERVED_WORK = {
    "go.mod",
    "go.sum",
    "app.go",
    "view.go",
    "hmaxema-openbar.exe",
    "hmaxema-openbar.exe~",
}


def parse_version(tag: str) -> tuple[int, ...]:
    nums = re.findall(r"\d+", tag or "")
    return tuple(int(n) for n in nums[:4]) if nums else (0,)


def version_newer(latest: str, current: str) -> bool:
    return parse_version(latest) > parse_version(current)


def local_openbar_version(openbar_dir: Path = OPENBAR_DIR) -> str:
    readme = openbar_dir / "README.md"
    if not readme.is_file():
        return "v0.0.0"
    text = readme.read_text(encoding="utf-8", errors="replace")
    m = re.search(r"OpenBar\s*\((v\d+\.\d+\.\d+)\)", text)
    return m.group(1) if m else "v0.0.0"


def _validate_tag(tag: str) -> str:
    t = str(tag or "").strip()
    if not t or not re.fullmatch(r"v?\d+\.\d+\.\d+(?:[-.\w]+)?", t):
        raise RuntimeError(f"Unexpected tag format: {t!r}")
    return t


def fetch_latest_tag(timeout: float = 2.5) -> str:
    req = urllib.request.Request(
        API_LATEST,
        headers={
            "Accept": "application/vnd.github+json",
            "User-Agent": "HMAxEMA_GO-updater",
        },
    )
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        data = json.loads(resp.read().decode("utf-8"))
    return _validate_tag(data.get("tag_name") or "")


def _replace_once(src: str, pattern: str, replacement: str, label: str) -> str:
    out, count = re.subn(pattern, replacement, src, count=1, flags=re.MULTILINE)
    if count != 1:
        raise RuntimeError(f"OpenBar hook anchor not found: {label}")
    return out


def patch_app_go(src: str) -> str:
    if "*hmaxemaState" in src and "stopHMAxEMA()" in src:
        return src
    src = _replace_once(
        src,
        r"^(\tsecRev\s+int.*)$",
        r"\1\n\thx                               *hmaxemaState                // embedded HMAxEMA Scanner workspace",
        "app.go secRev field",
    )
    src = _replace_once(
        src,
        r"^(\ta\.closeScreener\(\)[ \t]*\r?\n)",
        r"\1\ta.stopHMAxEMA()\n",
        "app.go shutdown closeScreener",
    )
    return src


def _wrap_desktop_shell(src: str) -> str:
    start_m = re.search(
        r"^func \(a \*application\) desktopShell\(.*?\) \{",
        src,
        flags=re.MULTILINE,
    )
    if not start_m:
        raise RuntimeError("OpenBar hook anchor not found: view.go desktopShell")
    open_brace = src.index("{", start_m.start())
    depth = 0
    end_brace = -1
    i = open_brace
    n = len(src)
    while i < n:
        ch = src[i]
        nxt = src[i + 1] if i + 1 < n else ""
        if ch == "/" and nxt == "/":
            nl = src.find("\n", i + 2)
            i = n if nl == -1 else nl + 1
            continue
        if ch == "/" and nxt == "*":
            end = src.find("*/", i + 2)
            i = n if end == -1 else end + 2
            continue
        if ch == '"':
            i += 1
            while i < n:
                if src[i] == "\\":
                    i += 2
                    continue
                if src[i] == '"':
                    i += 1
                    break
                i += 1
            continue
        if ch == "`":
            end = src.find("`", i + 1)
            i = n if end == -1 else end + 1
            continue
        if ch == "{":
            depth += 1
        elif ch == "}":
            depth -= 1
            if depth == 0:
                end_brace = i
                break
        i += 1
    if end_brace == -1:
        raise RuntimeError("OpenBar hook anchor failed: unmatched brace in desktopShell")
    body = src[open_brace + 1 : end_brace]
    marker = "\tpanelState := modelValue("
    idx = body.find(marker)
    if idx == -1:
        raise RuntimeError("OpenBar hook anchor not found: view.go desktopShell panelState")
    head = body[:idx]
    rest = body[idx:].rstrip("\r\n")
    indented = "\n".join(("\t" + ln if ln.strip() else ln) for ln in rest.splitlines())
    wrapped = (
        f"{head}"
        "\thxMode := modelValue(a, func() bool { return a.hxState().open })\n"
        "\tui.DynamicOn(hxMode.Get, func(open bool) {\n"
        "\t\tif open {\n"
        "\t\t\ta.hmaxemaWorkspace(sk, chart)\n"
        "\t\t\treturn\n"
        "\t\t}\n"
        f"{indented}\n"
        "\t})\n"
    )
    return src[: open_brace + 1] + wrapped + src[end_brace:]


def patch_view_go(src: str) -> str:
    if "hmaxemaWorkspace(" in src:
        return src
    src = _wrap_desktop_shell(src)
    src = _replace_once(
        src,
        r"^\tmakePalette := func\(dark bool\) palette \{\r?\n\t\tst := styleSignal\.Get\(\)\r?\n\t\treturn chartPalette\(dark, &st\)\r?\n\t\}",
        (
            "\thxThemeRev := modelValue(a, func() int {\n"
            "\t\tif a.hx == nil {\n"
            "\t\t\treturn 0\n"
            "\t\t}\n"
            "\t\treturn a.hx.themeRev\n"
            "\t})\n"
            "\tmakePalette := func(dark bool) palette {\n"
            "\t\tst := styleSignal.Get()\n"
            "\t\t_ = hxThemeRev.Get()\n"
            "\t\tk := chartPalette(dark, &st)\n"
            '\t\tif a.hx != nil && dark && st.Theme != "light" && st.Theme != "black" && !st.Background.set() {\n'
            "\t\t\tk = hxOverlayChartPalette(k, a.hx.theme)\n"
            "\t\t}\n"
            "\t\treturn k\n"
            "\t}"
        ),
        "view.go skin makePalette",
    )
    src = _replace_once(
        src,
        r"^(\ta\.navShortcuts\(\)[ \t]*\r?\n)",
        r"\1\ta.hmaxemaShortcuts()\n",
        "view.go shortcuts navShortcuts",
    )
    src = _replace_once(
        src,
        r"^(\ta\.toolsButton\(t, k\)[ \t]*\r?\n)",
        r"\1\tdivider(k)\n\tui.DynamicOn(modelValue(a, func() bool { return a.hxState().open }).Get, func(bool) { a.hmaxemaToolbarButton(t, k) })\n",
        "view.go toolbar toolsButton",
    )
    return src


def _is_preserved(rel: Path) -> bool:
    parts = rel.parts
    if not parts or parts[0] != "work":
        return False
    if len(parts) == 2 and (parts[1] in _PRESERVED_WORK or parts[1].startswith("hmaxema_")):
        return True
    if len(parts) >= 3 and parts[1] == "internal" and parts[2] == "hmaxema":
        return True
    return False


def _find_go() -> str:
    found = shutil.which("go")
    if found:
        return found
    for cand in (r"C:\Program Files\Go\bin\go.exe", "/usr/local/go/bin/go"):
        if os.path.isfile(cand):
            return cand
    raise RuntimeError("Go compiler not found on PATH")


def download_release_zip(tag: str, timeout: float = 30.0) -> bytes:
    url = ARCHIVE_URL.format(tag=tag)
    req = urllib.request.Request(url, headers={"User-Agent": "HMAxEMA_GO-updater"})
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return resp.read()


def _safe_extract(zf: zipfile.ZipFile, dest: Path) -> None:
    base = dest.resolve()
    for info in zf.infolist():
        target = (base / info.filename).resolve()
        try:
            target.relative_to(base)
        except ValueError as ex:
            raise RuntimeError(f"Unsafe zip path rejected: {info.filename!r}") from ex
    zf.extractall(base)


def apply_update(tag: str, dry_run: bool = False) -> None:
    tag = _validate_tag(tag)
    print(f"Downloading OpenBar {tag}…")
    raw = download_release_zip(tag)
    with tempfile.TemporaryDirectory(prefix="openbar_upd_") as tmp:
        tmp_path = Path(tmp)
        with zipfile.ZipFile(io.BytesIO(raw)) as zf:
            _safe_extract(zf, tmp_path)
        roots = [p for p in tmp_path.iterdir() if p.is_dir()]
        if len(roots) != 1:
            raise RuntimeError("Unexpected archive layout in OpenBar release zip")
        src_root = roots[0]

        new_app = patch_app_go((src_root / "work" / "app.go").read_text(encoding="utf-8"))
        new_view = patch_view_go((src_root / "work" / "view.go").read_text(encoding="utf-8"))

        up_gomod = src_root / "work" / "go.mod"
        loc_gomod = WORK_DIR / "go.mod"
        if up_gomod.is_file() and loc_gomod.is_file():
            if up_gomod.read_bytes().replace(b"\r\n", b"\n") != loc_gomod.read_bytes().replace(b"\r\n", b"\n"):
                print("NOTE: upstream openbar/work/go.mod differs from local (kept local go.mod/go.sum).")

        if dry_run:
            print(f"Dry run OK: OpenBar {tag} hooks apply cleanly.")
            return

        backups: dict[Path, bytes | None] = {}

        def _write_tracked(dst: Path, data: bytes) -> None:
            if dst not in backups:
                backups[dst] = dst.read_bytes() if dst.is_file() else None
            dst.parent.mkdir(parents=True, exist_ok=True)
            dst.write_bytes(data)

        copied = 0
        for p in sorted(src_root.rglob("*")):
            if p.is_dir():
                continue
            rel = p.relative_to(src_root)
            if _is_preserved(rel):
                continue
            dst = OPENBAR_DIR / rel
            data = p.read_bytes()
            if not dst.is_file() or dst.read_bytes() != data:
                _write_tracked(dst, data)
                copied += 1

        _write_tracked(WORK_DIR / "app.go", new_app.replace("\r\n", "\n").encode("utf-8"))
        _write_tracked(WORK_DIR / "view.go", new_view.replace("\r\n", "\n").encode("utf-8"))
        print(f"Updated {copied} upstream file(s) and re-applied HMAxEMA hooks.")

        go_bin = _find_go()
        print("Rebuilding openbar/work/hmaxema-openbar.exe…")
        res = subprocess.run(
            [go_bin, "-C", str(WORK_DIR), "build", "-ldflags", "-H=windowsgui", "-o", "hmaxema-openbar.exe", "."],
            check=False,
        )
        if res.returncode != 0:
            for dst, prev in backups.items():
                if prev is None:
                    dst.unlink(missing_ok=True)
                else:
                    dst.write_bytes(prev)
            raise RuntimeError(
                f"go build failed (exit {res.returncode}); rolled back all {len(backups)} modified file(s). "
                "Check if upstream bumped go.mod or changed an API."
            )
        print(f"OpenBar updated to {tag} and rebuilt successfully.")


def main(argv: list[str] | None = None) -> int:
    ap = argparse.ArgumentParser(description="Update vendored OpenBar safely.")
    ap.add_argument("--check", action="store_true", help="Check only (exit 10 if update available).")
    ap.add_argument("--dry-run", action="store_true", help="Verify hooks against release without writing files.")
    ap.add_argument("--tag", default="", help="Update to a specific tag (default: latest release).")
    args = ap.parse_args(argv)

    cur = local_openbar_version()
    try:
        tag = _validate_tag(args.tag) if args.tag.strip() else fetch_latest_tag(timeout=2.5 if args.check else 10.0)
    except (urllib.error.URLError, TimeoutError, RuntimeError, ValueError, OSError) as ex:
        if args.check:
            return 0
        print(f"Could not check latest OpenBar release: {ex}", file=sys.stderr)
        return 1

    if args.check:
        if version_newer(tag, cur):
            print(f"OpenBar update available: {cur} -> {tag}")
            return EXIT_UPDATE_AVAILABLE
        return 0

    if not args.dry_run and not args.tag and not version_newer(tag, cur):
        print(f"OpenBar is already up to date ({cur}).")
        return 0

    try:
        apply_update(tag, dry_run=args.dry_run)
        return 0
    except Exception as ex:  # noqa: BLE001 - CLI prints concise failure
        print(f"OpenBar update failed: {ex}", file=sys.stderr)
        return 1


if __name__ == "__main__":
    raise SystemExit(main())
