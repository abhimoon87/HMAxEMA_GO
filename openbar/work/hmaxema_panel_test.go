package main

import (
	"testing"

	"candle/internal/hmaxema"
)

func TestHxRowLessStrictWeakOrdering(t *testing.T) {
	tieA := hmaxema.ResultRow{Ticker: "AAA", Total: 60, EntrySignal: true, AbovePOC: true, CloseAboveBoth: true, IsSideways: false, Close: 100}
	tieB := hmaxema.ResultRow{Ticker: "BBB", Total: 60, EntrySignal: true, AbovePOC: true, CloseAboveBoth: true, IsSideways: false, Close: 100}
	for _, col := range []string{"score", "entry", "ma", "poc", "both", "volat", "chop", "price"} {
		if hxRowLess(col, tieA, tieB) || hxRowLess(col, tieB, tieA) {
			t.Errorf("column %q comparator violated strict weak ordering on equal rows", col)
		}
	}
	hi := hmaxema.ResultRow{Ticker: "HIGH", Total: 80, EntrySignal: true, MABullish: true, MACrossedAbove: true}
	lo := hmaxema.ResultRow{Ticker: "LOW", Total: 40, EntrySignal: false, MABullish: false, MACrossedBelow: true}
	if !hxRowLess("score", lo, hi) || hxRowLess("score", hi, lo) {
		t.Fatal("unexpected score sort ordering")
	}
	if !hxRowLess("ma", lo, hi) || hxRowLess("ma", hi, lo) {
		t.Fatal("unexpected MA rank ordering")
	}
	if !hxRowLess("entry", lo, hi) || hxRowLess("entry", hi, lo) {
		t.Fatal("unexpected ENTRY sort ordering")
	}
}

func TestHxLoadUIPrefsCommaString(t *testing.T) {
	a := &application{}
	a.hxLoadUIPrefs(map[string]any{
		"ui_hidden_cols": "vol, dir, adx",
		"ui_density":     "compact",
		"ui_page_size":   float64(200),
		"min_score":      float64(65),
	})
	hx := a.hxState()
	if !hx.hiddenCols["vol"] || !hx.hiddenCols["dir"] || !hx.hiddenCols["adx"] {
		t.Fatalf("expected hidden cols from comma string, got %+v", hx.hiddenCols)
	}
	if !hx.compactRows || hx.pageSize != 200 || hx.minScore != 65 {
		t.Fatalf("unexpected loaded prefs: compact=%v pageSize=%d minScore=%v", hx.compactRows, hx.pageSize, hx.minScore)
	}
}

func TestHxSafePineMAAndEntryTooltip(t *testing.T) {
	if hxSafePineMA("HMA") != "hma" || hxSafePineMA("KAMA") != "ema" || hxSafePineMA("VWMA") != "vwma" {
		t.Fatal("unexpected Pine MA fallback mapping")
	}
	tip := hxEntryTooltip(hmaxema.ResultRow{
		V4Signal:     "ARMED",
		State:        "ARMED",
		EntryMissing: []string{"below POC"},
		SellMissing:  []string{"bear MAs"},
	})
	if tip == "" {
		t.Fatal("expected non-empty ENTRY tooltip")
	}
}

func TestHxTop3Indices(t *testing.T) {
	if got := hxTop3Indices(nil); got != nil {
		t.Fatalf("expected nil for nil market, got %+v", got)
	}
	m := &hmaxema.MarketResponse{
		Available: true,
		Label:     "NIFTY 50",
		Level:     25313,
		Quotes: []hmaxema.IndexQuote{
			{Label: "BANK NIFTY", Level: 63121},
			{Label: "SENSEX", Level: 82381},
			{Label: "NIFTY IT", Level: 31713},
		},
	}
	got := hxTop3Indices(m)
	if len(got) != 3 || got[0].Label != "NIFTY 50" || got[1].Label != "BANK NIFTY" || got[2].Label != "SENSEX" {
		t.Fatalf("unexpected top 3 indices: %+v", got)
	}
}

func TestHxApplyThemeAndLoadPrefs(t *testing.T) {
	defer hxApplyTheme("charcoal")
	a := &application{}
	a.hxLoadUIPrefs(map[string]any{"ui_theme": "emerald"})
	if a.hxState().theme != "emerald" {
		t.Fatalf("expected emerald theme, got %q", a.hxState().theme)
	}
	a.hxLoadUIPrefs(map[string]any{"ui_theme": "midnight"})
	if a.hxState().theme != "midnight" {
		t.Fatalf("expected midnight theme, got %q", a.hxState().theme)
	}
	midnightCanvas := hxCanvas
	a.hxSetTheme("unknown-theme")
	if a.hxState().theme != "charcoal" {
		t.Fatalf("expected fallback to charcoal, got %q", a.hxState().theme)
	}
	if hxCanvas == midnightCanvas {
		t.Fatal("expected palette canvas color to change when switching themes")
	}
}

func TestHxToggleWatchUnwatchesExisting(t *testing.T) {
	a := savedApp(t)
	a.hxState().market = "IN"
	// Stage -> unstage
	a.hxToggleWatch("INFY")
	if !a.hxState().wlSelected["INFY"] {
		t.Fatal("expected INFY to be staged")
	}
	a.hxToggleWatch("INFY")
	if a.hxState().wlSelected["INFY"] {
		t.Fatal("expected INFY to be unstaged")
	}
	// Already in WatchList -> unchecking removes it from WatchList
	a.set.Watch = []string{"NSE:INFY"}
	a.hxToggleWatch("INFY")
	if a.watched("NSE:INFY") {
		t.Fatal("expected NSE:INFY to be removed from WatchList")
	}
	if a.hxState().wlSelected["INFY"] {
		t.Fatal("expected INFY not to be staged when unwatching")
	}
}

func TestHxPaletteFilterKeywordsAndLimit(t *testing.T) {
	items := []hxPalItem{
		{label: "Scanner Settings", kind: "VIEW", keywords: []string{"theme", "ma"}},
		{label: "Export CSV", kind: "EXP", keywords: []string{"excel", "download"}},
		{label: "INFY", kind: "SYM", keywords: []string{"IT"}},
	}
	if got := hxPaletteFilter(items, "theme", 10); len(got) != 1 || got[0].label != "Scanner Settings" {
		t.Fatalf("expected keyword match for theme, got %+v", got)
	}
	if got := hxPaletteFilter(items, "EXP", 10); len(got) != 1 || got[0].label != "Export CSV" {
		t.Fatalf("expected kind match for EXP, got %+v", got)
	}
	if got := hxPaletteFilter(items, "", 2); len(got) != 2 {
		t.Fatalf("expected limit 2, got %d", len(got))
	}
}

func TestHxSignalTabsAndFreshCross(t *testing.T) {
	b2, b5 := 2, 5
	rows := []hmaxema.ResultRow{
		{Ticker: "BUY1", EntrySignal: true, MACrossedAbove: true, CrossoverBarsAgo: &b2},
		{Ticker: "ARM1", State: "ARMED"},
		{Ticker: "OLD1", MACrossedAbove: true, CrossoverBarsAgo: &b5},
		{Ticker: "WL1"},
	}
	isW := func(tk string) bool { return tk == "WL1" || tk == "BUY1" }
	all, buy, armed, fresh, watch := hxSignalTabCounts(rows, isW)
	if all != 4 || buy != 1 || armed != 1 || fresh != 1 || watch != 2 {
		t.Fatalf("unexpected tab counts: all=%d buy=%d armed=%d fresh=%d watch=%d", all, buy, armed, fresh, watch)
	}
	if !hxRowInSignalTab(rows[0], "fresh", false) || hxRowInSignalTab(rows[2], "fresh", false) {
		t.Fatal("expected only <=3 bar crossover in fresh tab")
	}
	if !hxRowInSignalTab(rows[1], "armed", false) || hxRowInSignalTab(rows[0], "armed", false) {
		t.Fatal("unexpected armed tab filter behavior")
	}
	if !hxRowInSignalTab(rows[3], "watch", true) || hxRowInSignalTab(rows[3], "watch", false) {
		t.Fatal("unexpected watch tab filter behavior")
	}
}

func TestHxSplitReasonsAndChartPaletteSync(t *testing.T) {
	str, rsk := hxSplitReasons([]string{"Strong RS", "Risk: High ATR", "Above POC", "Risk: Extended"})
	if len(str) != 2 || len(rsk) != 2 || rsk[0] != "High ATR" || rsk[1] != "Extended" {
		t.Fatalf("unexpected split: strengths=%+v risks=%+v", str, rsk)
	}
	base := themePalette(true)
	em := hxOverlayChartPalette(base, "emerald")
	if em.bg != hxThemeByKey("emerald").Canvas || em.bg == base.bg {
		t.Fatalf("expected emerald chart bg sync, got %+v", em.bg)
	}
}
