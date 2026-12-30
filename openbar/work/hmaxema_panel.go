package main

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"candle/internal/hmaxema"
)

type hxThemePreset struct {
	Key, Label                                                     string
	RailBG, Canvas, PanelBG, CardBG, Card2BG, RowAlt, RowHov       s.Color
	Border, BorderL, Text, TextDim, TextFnt                        s.Color
	Purple, Indigo, BarMuted, Green, Lime, Orange, Red, Cyan, Track, OnGreen s.Color
}

var hxThemes = []hxThemePreset{
	{
		Key: "charcoal", Label: "Charcoal",
		RailBG: s.Hex("#262729"), Canvas: s.Hex("#212224"), PanelBG: s.Hex("#28292b"),
		CardBG: s.Hex("#353639"), Card2BG: s.Hex("#434448"), RowAlt: s.Hex("#2a2b2e"), RowHov: s.Hex("#3e3f44"),
		Border: s.Hex("#3d3e42"), BorderL: s.Hex("#525358"),
		Text: s.Hex("#f4f4f6"), TextDim: s.Hex("#c9cacf"), TextFnt: s.Hex("#b2b4bc"),
		Purple: s.Hex("#b594ff"), Indigo: s.Hex("#4653f0"), BarMuted: s.Hex("#67686d"),
		Green: s.Hex("#2ad18e"), Lime: s.Hex("#a3e635"), Orange: s.Hex("#f5b841"), Red: s.Hex("#f87c7c"), Cyan: s.Hex("#1ecbff"),
		Track: s.Hex("#4b4c52"), OnGreen: s.Hex("#0b1a14"),
	},
	{
		Key: "obsidian", Label: "Obsidian",
		RailBG: s.Hex("#09090b"), Canvas: s.Hex("#0c0e12"), PanelBG: s.Hex("#0f1116"),
		CardBG: s.Hex("#13161c"), Card2BG: s.Hex("#191d25"), RowAlt: s.Hex("#0f1217"), RowHov: s.Hex("#1b2029"),
		Border: s.Hex("#222631"), BorderL: s.Hex("#2f3544"),
		Text: s.Hex("#f8fafc"), TextDim: s.Hex("#cbd5e1"), TextFnt: s.Hex("#94a3b8"),
		Purple: s.Hex("#a78bfa"), Indigo: s.Hex("#6366f1"), BarMuted: s.Hex("#475569"),
		Green: s.Hex("#10b981"), Lime: s.Hex("#84cc16"), Orange: s.Hex("#f59e0b"), Red: s.Hex("#ef4444"), Cyan: s.Hex("#38bdf8"),
		Track: s.Hex("#1f242e"), OnGreen: s.Hex("#052e16"),
	},
	{
		Key: "midnight", Label: "Midnight",
		RailBG: s.Hex("#0b1120"), Canvas: s.Hex("#0f172a"), PanelBG: s.Hex("#111b31"),
		CardBG: s.Hex("#1a2540"), Card2BG: s.Hex("#243254"), RowAlt: s.Hex("#131d35"), RowHov: s.Hex("#223052"),
		Border: s.Hex("#263554"), BorderL: s.Hex("#384c75"),
		Text: s.Hex("#f1f5f9"), TextDim: s.Hex("#cbd5e1"), TextFnt: s.Hex("#8ca0c2"),
		Purple: s.Hex("#818cf8"), Indigo: s.Hex("#4f46e5"), BarMuted: s.Hex("#475b82"),
		Green: s.Hex("#2dd4bf"), Lime: s.Hex("#a3e635"), Orange: s.Hex("#fbbf24"), Red: s.Hex("#fb7185"), Cyan: s.Hex("#38bdf8"),
		Track: s.Hex("#243456"), OnGreen: s.Hex("#06202b"),
	},
	{
		Key: "forest", Label: "Forest",
		RailBG: s.Hex("#111715"), Canvas: s.Hex("#151c19"), PanelBG: s.Hex("#19211e"),
		CardBG: s.Hex("#212b27"), Card2BG: s.Hex("#2b3833"), RowAlt: s.Hex("#18201d"), RowHov: s.Hex("#28352f"),
		Border: s.Hex("#2b3832"), BorderL: s.Hex("#3d4f47"),
		Text: s.Hex("#eef4f1"), TextDim: s.Hex("#c0cec7"), TextFnt: s.Hex("#94aba1"),
		Purple: s.Hex("#7fd4b3"), Indigo: s.Hex("#3f9c88"), BarMuted: s.Hex("#4d6259"),
		Green: s.Hex("#34d399"), Lime: s.Hex("#a3e635"), Orange: s.Hex("#eab308"), Red: s.Hex("#f87171"), Cyan: s.Hex("#5eead4"),
		Track: s.Hex("#2c3b34"), OnGreen: s.Hex("#072219"),
	},
	{
		Key: "emerald", Label: "Emerald",
		RailBG: s.Hex("#061410"), Canvas: s.Hex("#081b15"), PanelBG: s.Hex("#0b221b"),
		CardBG: s.Hex("#102e24"), Card2BG: s.Hex("#174032"), RowAlt: s.Hex("#0a1e18"), RowHov: s.Hex("#163a2e"),
		Border: s.Hex("#1c4a3a"), BorderL: s.Hex("#296952"),
		Text: s.Hex("#ecfdf5"), TextDim: s.Hex("#a7f3d0"), TextFnt: s.Hex("#7ab9a2"),
		Purple: s.Hex("#10b981"), Indigo: s.Hex("#059669"), BarMuted: s.Hex("#2d5e4d"),
		Green: s.Hex("#34d399"), Lime: s.Hex("#84cc16"), Orange: s.Hex("#fbbf24"), Red: s.Hex("#fb7185"), Cyan: s.Hex("#2dd4bf"),
		Track: s.Hex("#184235"), OnGreen: s.Hex("#042319"),
	},
}

func hxThemeByKey(key string) hxThemePreset {
	for _, t := range hxThemes {
		if t.Key == key {
			return t
		}
	}
	return hxThemes[0]
}

func hxApplyTheme(key string) string {
	t := hxThemeByKey(key)
	hxRailBG, hxCanvas, hxPanelBG = t.RailBG, t.Canvas, t.PanelBG
	hxCardBG, hxCard2BG, hxRowAlt, hxRowHov = t.CardBG, t.Card2BG, t.RowAlt, t.RowHov
	hxBorder, hxBorderL = t.Border, t.BorderL
	hxText, hxTextDim, hxTextFnt = t.Text, t.TextDim, t.TextFnt
	hxPurple, hxIndigo, hxBarMuted = t.Purple, t.Indigo, t.BarMuted
	hxGreen, hxLime, hxOrange, hxRed, hxCyan = t.Green, t.Lime, t.Orange, t.Red, t.Cyan
	hxTrack, hxOnGreen = t.Track, t.OnGreen
	return t.Key
}

// Active palette vars — mutated together by hxApplyTheme (default: Charcoal).
var (
	hxRailBG   = hxThemes[0].RailBG
	hxCanvas   = hxThemes[0].Canvas
	hxPanelBG  = hxThemes[0].PanelBG
	hxCardBG   = hxThemes[0].CardBG
	hxCard2BG  = hxThemes[0].Card2BG
	hxRowAlt   = hxThemes[0].RowAlt
	hxRowHov   = hxThemes[0].RowHov
	hxBorder   = hxThemes[0].Border
	hxBorderL  = hxThemes[0].BorderL
	hxText     = hxThemes[0].Text
	hxTextDim  = hxThemes[0].TextDim
	hxTextFnt  = hxThemes[0].TextFnt
	hxPurple   = hxThemes[0].Purple
	hxIndigo   = hxThemes[0].Indigo
	hxBarMuted = hxThemes[0].BarMuted
	hxGreen    = hxThemes[0].Green
	hxLime     = hxThemes[0].Lime
	hxOrange   = hxThemes[0].Orange
	hxRed      = hxThemes[0].Red
	hxCyan     = hxThemes[0].Cyan
	hxTrack    = hxThemes[0].Track
	hxOnGreen  = hxThemes[0].OnGreen
)

type hmaxemaState struct {
	open      bool
	topPicks  bool
	logOpen   bool
	client    *hmaxema.Client
	rev         int
	sideRev     int // market/universes structure changed
	sideValRev  int // dropdown label, minScore, or scan progress changed
	mktRev      int // India/US index LTP banner changed
	warnRev     int // scan warnings banner changed
	dashRev     int // rows/filter/sort/watchlist changed
	detRev      int // selected ticker or detail payload changed
	statusRev   int // status text or activity log changed
	picksRev    int // top picks open state or rows changed
	themeRev    int // active color theme changed
	theme       string
	market      string
	universe    string
	strategy    string
	timeframe   string
	period      string
	trend       string
	rating      string
	minScore    float64
	minScoreSig *ui.Signal[float64]
	search      string
	searchSig   *ui.Signal[string]

	hideBelow100 bool
	hideZeroFund bool
	fiiOnly      bool
	dirFilter    string // "" | "Bull" | "Bear" (toggled from KPI cards)
	signalTab    string // "" (All) | "buy" | "armed" | "fresh" | "watch"
	compactRows  bool
	hiddenCols   map[string]bool
	sortCol      string
	sortDesc     bool
	page         int
	pageSize     int // 0 = All
	kbRow        int // active row index for j/k/Space/Enter navigation

	// Bulk WatchList staging (matches original Flet app: select -> Open WatchList -> Clear)
	wlSelected map[string]bool

	// Popover open flags (used with OpenBar's a.popup/a.setPopup)
	univMenu   bool
	stratMenu  bool
	tfMenu     bool
	perMenu    bool
	trendMenu  bool
	ratingMenu bool
	colsMenu   bool

	universes  []string
	rows       []hmaxema.ResultRow
	warnings   []string
	mktIN      *hmaxema.MarketResponse
	mktUS      *hmaxema.MarketResponse
	settingsPage bool
	settingsErr  string
	selected     string
	detail     *hmaxema.DetailResponse
	detailErr  string
	indiaInst  *hmaxema.IndiaInstitutionalResponse
	indiaPeers *hmaxema.IndiaPeersResponse
	indiaQtr   *hmaxema.IndiaQuarterlyResponse
	dlg        *hmaxemaDialogData
	running    bool
	scanStart  time.Time
	progress   float64
	statusMsg  string
	logs       []string
	logCleared int // count of bridge logs skipped after user clicks Clear
	toastMsg   string
	toastKind  string // info | success | warning | error
	toastSeq   int
	lastVer    atomic.Int64
	bootSeq    atomic.Int64
	errMsg     string
	booted     bool
	polling    atomic.Bool
	masEnsured bool
	settings   map[string]any // latest loaded settings snapshot
}

func (a *application) hxState() *hmaxemaState {
	if a.hx == nil {
		a.hx = &hmaxemaState{
			open:        true, // launch directly into the familiar HMAxEMA Dashboard
			topPicks:    true,
			theme:       "charcoal",
			client:      hmaxema.NewClient(""),
			market:      "IN",
			universe:    "NIFTY 50",
			strategy:    "daily_screener",
			timeframe:   "W",
			period:      "2y",
			trend:       "Bullish Only",
			rating:      "All",
			minScore:    50,
			minScoreSig: ui.NewSignal(float64(50)),
			hiddenCols:  map[string]bool{"vol": true, "dir": true, "adx": true, "volat": true, "chop": true},
			wlSelected:  make(map[string]bool),
			sortCol:     "price",
			sortDesc:    true,
			pageSize:    100,
			searchSig:   ui.NewSignal(""),
			statusMsg:   "Ready",
		}
	}
	if a.hx.searchSig == nil {
		a.hx.searchSig = ui.NewSignal(a.hx.search)
	}
	if a.hx.minScoreSig == nil {
		a.hx.minScoreSig = ui.NewSignal(a.hx.minScore)
	}
	if a.hx.hiddenCols == nil {
		a.hx.hiddenCols = make(map[string]bool)
	}
	if a.hx.wlSelected == nil {
		a.hx.wlSelected = make(map[string]bool)
	}
	return a.hx
}

func (a *application) hxToast(msg, kind string) {
	hx := a.hxState()
	hx.toastMsg = msg
	hx.toastKind = kind
	hx.toastSeq++
	seq := hx.toastSeq
	a.notify(msg, "")
	hx.rev++
	a.publishUI()
	a.spawn(func() {
		time.Sleep(3500 * time.Millisecond)
		a.post(func() {
			if hx.toastSeq == seq {
				hx.toastMsg = ""
				hx.rev++
				a.publishUI()
			}
		})
	})
}

func (a *application) hxSaveUIPrefs() {
	hx := a.hxState()
	hidden := make([]string, 0, len(hx.hiddenCols))
	for k, v := range hx.hiddenCols {
		if v {
			hidden = append(hidden, k)
		}
	}
	sort.Strings(hidden)
	density := "comfort"
	if hx.compactRows {
		density = "compact"
	}
	updates := map[string]any{
		"ui_hidden_cols": strings.Join(hidden, ","),
		"ui_density":     density,
	}
	// settings_store.py accepts ui_page_size only when 0 < val <= 500.
	if hx.pageSize > 0 && hx.pageSize <= 500 {
		updates["ui_page_size"] = hx.pageSize
	}
	a.spawn(func() {
		_, _ = hx.client.SaveSettings(context.Background(), updates)
	})
}

func (a *application) hxLoadUIPrefs(settings map[string]any) {
	if settings == nil {
		return
	}
	hx := a.hxState()
	hx.settings = settings
	if raw, ok := settings["ui_hidden_cols"].(string); ok {
		m := make(map[string]bool)
		for _, part := range strings.Split(raw, ",") {
			if ks := strings.TrimSpace(part); ks != "" {
				m[ks] = true
			}
		}
		hx.hiddenCols = m
	}
	if d, ok := settings["ui_density"].(string); ok {
		hx.compactRows = d == "compact"
	}
	if th, ok := settings["ui_theme"].(string); ok && th != "" {
		a.hxSetTheme(th)
	}
	if ps, ok := settings["ui_page_size"].(float64); ok {
		hx.pageSize = int(ps)
	}
	if ms, ok := settings["min_score"].(float64); ok && ms >= 0 && ms <= 100 {
		hx.minScore = ms
		hx.minScoreSig.Set(ms)
	}
	if tf, ok := settings["timeframe"].(string); ok && tf != "" {
		hx.timeframe = tf
	}
	if dp, ok := settings["data_period"].(string); ok && dp != "" {
		hx.period = dp
	}
	if tr, ok := settings["trend_filter"].(string); ok && tr != "" {
		hx.trend = tr
	}
	if st, ok := settings["strategy"].(string); ok && st != "" {
		hx.strategy = st
	}
}

func (a *application) hxSetTheme(key string) {
	hx := a.hxState()
	applied := hxApplyTheme(key)
	if hx.theme == applied {
		return
	}
	hx.theme = applied
	hx.themeRev++
	hx.sideRev++
	hx.sideValRev++
	hx.mktRev++
	hx.warnRev++
	hx.dashRev++
	hx.detRev++
	hx.statusRev++
	hx.picksRev++
	hx.rev++
}

func (a *application) hxBumpSide() {
	hx := a.hxState()
	hx.sideRev++
	hx.sideValRev++
	hx.rev++
}

func (a *application) hxBumpData() {
	hx := a.hxState()
	hx.dashRev++
	hx.detRev++
	hx.picksRev++
	hx.rev++
}

func (a *application) hxBumpStatus() {
	hx := a.hxState()
	hx.statusRev++
	hx.sideValRev++
	hx.rev++
}

func (a *application) hxEnsureBoot() {
	hx := a.hxState()
	if !hx.booted {
		hx.booted = true
		hx.statusMsg = "Connecting engine…"
		a.spawn(func() { a.bootHMAxEMA("") })
	}
}

func (a *application) toggleHMAxEMA() {
	hx := a.hxState()
	hx.open = !hx.open
	hx.rev++
	if hx.open {
		a.hxEnsureBoot()
	}
	a.publishUI()
}

func (a *application) stopHMAxEMA() {
	if a.hx != nil && a.hx.client != nil {
		a.hx.client.Stop()
	}
}

func (a *application) bootHMAxEMA(marketCode string) {
	hx := a.hxState()
	seq := hx.bootSeq.Add(1)
	ctx := context.Background()
	if err := hx.client.EnsureSidecar(ctx, ""); err != nil {
		a.post(func() {
			if hx.bootSeq.Load() != seq {
				return
			}
			hx.errMsg = err.Error()
			hx.statusMsg = "Engine unavailable"
			a.hxBumpStatus()
			a.hxBumpData()
			a.publishUI()
		})
		return
	}
	meta, err := hx.client.Meta(ctx, marketCode)
	if err != nil {
		a.post(func() {
			if hx.bootSeq.Load() != seq {
				return
			}
			hx.errMsg = err.Error()
			hx.statusMsg = "Meta load failed"
			a.hxBumpStatus()
			a.hxBumpData()
			a.publishUI()
		})
		return
	}
	res, resErr := hx.client.Results(ctx, meta.Market)
	a.post(func() {
		if hx.bootSeq.Load() != seq {
			return
		}
		hx.errMsg = ""
		hx.market = meta.Market
		hx.universes = meta.Universes
		a.hxLoadUIPrefs(meta.Settings)
		if len(meta.Universes) > 0 && !containsStr(meta.Universes, hx.universe) {
			hx.universe = meta.Universes[0]
		}
		if resErr == nil {
			hx.rows = res.Rows
			hx.lastVer.Store(int64(res.Version))
			hx.page = 0
			hx.kbRow = 0
			hx.statusMsg = fmt.Sprintf("Ready · %d results", len(res.Rows))
		} else {
			hx.errMsg = "Results load failed: " + resErr.Error()
			hx.statusMsg = "Results error"
		}
		a.hxBumpSide()
		a.hxBumpStatus()
		a.hxBumpData()
		a.publishUI()
	})
	// Fetch top indices for both India and US without blocking the results grid.
	for _, mc := range []string{"IN", "US"} {
		code := mc
		a.spawn(func() {
			qRes, qErr := hx.client.Market(context.Background(), code)
			if qErr != nil || !qRes.Available {
				return
			}
			a.post(func() {
				if code == "IN" {
					hx.mktIN = &qRes
				} else {
					hx.mktUS = &qRes
				}
				hx.mktRev++
				a.publishUI()
			})
		})
	}
}

func (a *application) hxStartScan() {
	hx := a.hxState()
	if hx.running {
		a.spawn(func() { _ = hx.client.StopScan(context.Background()) })
		return
	}
	req := hmaxema.ScanRequest{
		Market:      hx.market,
		Universe:    hx.universe,
		Period:      hx.period,
		Timeframe:   hx.timeframe,
		TrendFilter: hx.trend,
		Settings: map[string]any{
			"strategy":  hx.strategy,
			"min_score": hx.minScore,
		},
	}
	hx.running = true
	hx.scanStart = time.Now()
	hx.progress = 0
	hx.statusMsg = "Starting scan…"
	a.hxBumpStatus()
	a.publishUI()
	a.spawn(func() {
		if err := hx.client.StartScan(context.Background(), req); err != nil {
			a.post(func() {
				hx.running = false
				hx.errMsg = err.Error()
				hx.statusMsg = "Scan failed"
				a.hxBumpStatus()
				a.hxBumpData()
				a.publishUI()
			})
			return
		}
		a.hxPollLoop()
	})
}

func (a *application) hxPollLoop() {
	hx := a.hxState()
	if !hx.polling.CompareAndSwap(false, true) {
		return
	}
	defer hx.polling.Store(false)
	ctx := context.Background()
	for {
		st, err := hx.client.Status(ctx)
		if err != nil {
			a.post(func() {
				hx.running = false
				hx.errMsg = err.Error()
				hx.statusMsg = "Lost bridge connection"
				a.hxBumpStatus()
				a.publishUI()
			})
			return
		}
		var rows []hmaxema.ResultRow
		gotRows := false
		var resErrMsg string
		curVer := int(hx.lastVer.Load())
		if st.Version != curVer {
			if res, rErr := hx.client.Results(ctx, st.Market); rErr == nil {
				rows = res.Rows
				gotRows = true
			} else {
				resErrMsg = rErr.Error()
			}
		}
		a.post(func() {
			hx.running = st.Running
			hx.progress = st.Progress
			hx.statusMsg = st.Message
			warnChanged := len(st.Warnings) != len(hx.warnings)
			if !warnChanged {
				for i := range st.Warnings {
					if st.Warnings[i] != hx.warnings[i] {
						warnChanged = true
						break
					}
				}
			}
			hx.warnings = st.Warnings
			if warnChanged {
				hx.warnRev++
			}
			if len(st.Logs) < hx.logCleared {
				hx.logCleared = 0
			}
			hx.logs = st.Logs[hx.logCleared:]
			if resErrMsg != "" {
				hx.errMsg = "Results decode error: " + resErrMsg
				a.hxBumpData()
			} else if gotRows {
				hx.errMsg = ""
				hx.rows = rows
				hx.lastVer.Store(int64(st.Version))
				a.hxBumpData()
			}
			a.hxBumpStatus()
			a.publishUI()
		})
		if !st.Running {
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func hxSafePineMA(maType string) string {
	switch strings.ToLower(strings.TrimSpace(maType)) {
	case "hma", "ema", "sma", "wma", "vwma":
		return strings.ToLower(strings.TrimSpace(maType))
	default:
		return "ema"
	}
}

func (a *application) hxEnsureMAs() {
	hx := a.hxState()
	if hx.masEnsured {
		return
	}
	dir := a.indicatorsDir()
	if dir == "" {
		return
	}
	fastLen, slowLen := 18, 44
	fastType, slowType := "hma", "ema"
	if hx.settings != nil {
		if v, ok := hx.settings["fast_ma_len"].(float64); ok && v > 0 {
			fastLen = int(v)
		}
		if v, ok := hx.settings["slow_ma_len"].(float64); ok && v > 0 {
			slowLen = int(v)
		}
		if s, ok := hx.settings["fast_ma_type"].(string); ok && s != "" {
			fastType = s
		}
		if s, ok := hx.settings["slow_ma_type"].(string); ok && s != "" {
			slowType = s
		}
	}
	safeFast := hxSafePineMA(fastType)
	safeSlow := hxSafePineMA(slowType)
	if strings.ToLower(fastType) != safeFast || strings.ToLower(slowType) != safeSlow {
		a.hxToast("Chart overlay uses EMA fallback for unsupported Pine MA type", "warning")
	}
	src := fmt.Sprintf(`//@version=5
indicator("HMAxEMA MAs", overlay=true)
fast = ta.%s(close, %d)
slow = ta.%s(close, %d)
plot(fast, "Fast MA", color=#38bdf8, linewidth=2)
plot(slow, "Slow MA", color=#f59e0b, linewidth=2)
`, safeFast, fastLen, safeSlow, slowLen)
	_ = os.MkdirAll(dir, 0o755)
	key, err := a.writeScript(filepath.Join(dir, "hmaxema_mas.pine"), src)
	if err != nil {
		return
	}
	hx.masEnsured = true
	for _, ind := range a.indicators {
		if ind.Kind == key {
			return
		}
	}
	if k := customKind(key); k != nil && k.broken == "" {
		a.addIndicator(k)
	}
}

func (a *application) hxSelectTicker(ticker string) {
	hx := a.hxState()
	hx.selected = ticker
	hx.detail = nil
	hx.detailErr = ""
	hx.indiaInst = nil
	hx.indiaPeers = nil
	hx.indiaQtr = nil
	a.hxEnsureMAs()
	sym := hmaxema.FormatSymbol(hx.market, ticker)
	iv := hmaxema.MapTimeframe(hx.timeframe)
	a.open(sym, iv)
	hx.detRev++
	hx.rev++
	a.publishUI()
	mkt := hx.market
	a.spawn(func() {
		ctx := context.Background()
		det, err := hx.client.Detail(ctx, ticker)
		a.post(func() {
			if hx.selected == ticker {
				if err == nil {
					hx.detail = &det
					hx.detailErr = ""
				} else {
					hx.detailErr = err.Error()
				}
				hx.detRev++
				hx.rev++
				a.publishUI()
			}
		})
		if mkt == "IN" {
			inst, iErr := hx.client.IndiaInstitutional(ctx, ticker)
			peers, pErr := hx.client.IndiaPeers(ctx, ticker)
			qtr, qErr := hx.client.IndiaQuarterly(ctx, ticker)
			a.post(func() {
				if hx.selected == ticker {
					if iErr == nil && inst.Available {
						hx.indiaInst = &inst
					}
					if pErr == nil && peers.Available {
						hx.indiaPeers = &peers
					}
					if qErr == nil && qtr.Available {
						hx.indiaQtr = &qtr
					}
					hx.detRev++
					a.publishUI()
				}
			})
		}
	})
}

func (a *application) hxToggleWatch(ticker string) {
	hx := a.hxState()
	key := strings.ToUpper(strings.TrimSpace(ticker))
	sym := hmaxema.FormatSymbol(hx.market, key)
	if hx.wlSelected[key] {
		delete(hx.wlSelected, key)
	} else if a.watched(sym) {
		a.unwatch(sym)
	} else {
		hx.wlSelected[key] = true
	}
	hx.dashRev++
	hx.detRev++
	hx.rev++
	a.publishUI()
}

func (a *application) hxOpenStagedWatchList() {
	hx := a.hxState()
	added := 0
	for tk := range hx.wlSelected {
		sym := hmaxema.FormatSymbol(hx.market, tk)
		if !a.watched(sym) {
			a.watch(sym)
			added++
		}
	}
	clear(hx.wlSelected)
	if added > 0 {
		a.hxToast(fmt.Sprintf("Added %d stock(s) to OpenBar WatchList", added), "success")
	}
	a.toggleHMAxEMA()
}

func (a *application) hxSortBy(col string) {
	hx := a.hxState()
	if hx.sortCol == col {
		hx.sortDesc = !hx.sortDesc
	} else {
		hx.sortCol = col
		hx.sortDesc = col != "ticker"
	}
	hx.dashRev++
	hx.rev++
	a.publishUI()
}

func hxOverlayChartPalette(k palette, themeKey string) palette {
	t := hxThemeByKey(themeKey)
	k.bg, k.sel, k.strip = t.Canvas, t.CardBG, t.RailBG
	k.field, k.chip, k.line = t.CardBG, t.Card2BG, t.Border
	k.grid = t.Text.Alpha(0.055)
	k.hover = t.RowHov.Alpha(0.75)
	k.chosen = t.Purple.Alpha(0.22)
	k.text, k.muted, k.accent = t.Text, t.TextFnt, t.Purple
	k.up, k.down, k.amber = t.Green, t.Red, t.Orange
	k.bodyUp, k.bodyDown = t.Green, t.Red
	k.cross, k.label = t.TextDim, t.Card2BG
	return k
}

func hxFreshCross(r hmaxema.ResultRow) bool {
	return bool(r.MACrossedAbove) && r.CrossoverBarsAgo != nil && *r.CrossoverBarsAgo <= 3
}

func hxRowInSignalTab(r hmaxema.ResultRow, tab string, isWatched bool) bool {
	switch tab {
	case "buy":
		return bool(r.EntrySignal)
	case "armed":
		return r.State == "ARMED"
	case "fresh":
		return hxFreshCross(r)
	case "watch":
		return isWatched
	default:
		return true
	}
}

func hxSignalTabCounts(rows []hmaxema.ResultRow, isWatched func(string) bool) (all, buy, armed, fresh, watch int) {
	all = len(rows)
	for _, r := range rows {
		if r.EntrySignal {
			buy++
		}
		if r.State == "ARMED" {
			armed++
		}
		if hxFreshCross(r) {
			fresh++
		}
		if isWatched != nil && isWatched(r.Ticker) {
			watch++
		}
	}
	return
}

func hxSplitReasons(reasons []string) (strengths, risks []string) {
	for _, rsn := range reasons {
		if strings.HasPrefix(rsn, "Risk:") {
			risks = append(risks, strings.TrimSpace(strings.TrimPrefix(rsn, "Risk:")))
		} else {
			strengths = append(strengths, rsn)
		}
	}
	return
}

func (a *application) hxIsRowWatched(ticker string) bool {
	hx := a.hxState()
	return hx.wlSelected[strings.ToUpper(strings.TrimSpace(ticker))] || a.watched(hmaxema.FormatSymbol(hx.market, ticker))
}

func (a *application) hxBaseFilteredRows() []hmaxema.ResultRow {
	hx := a.hxState()
	q := strings.ToUpper(strings.TrimSpace(hx.search))
	out := make([]hmaxema.ResultRow, 0, len(hx.rows))
	for _, r := range hx.rows {
		if r.Total < hx.minScore {
			continue
		}
		if hx.rating != "All" && !strings.EqualFold(r.CombinedRating, hx.rating) {
			continue
		}
		if hx.hideBelow100 && r.Close < 100 {
			continue
		}
		if hx.hideZeroFund && r.Fundamentals <= 0 {
			continue
		}
		if hx.market == "IN" && hx.fiiOnly && !r.HasFIIDII() {
			continue
		}
		if hx.dirFilter != "" && !strings.EqualFold(r.TrendDir, hx.dirFilter) {
			continue
		}
		if q != "" && !strings.Contains(strings.ToUpper(r.Ticker), q) {
			continue
		}
		out = append(out, r)
	}
	return out
}

func (a *application) hxShowTopPicks() bool {
	hx := a.hxState()
	return hx.topPicks && hx.selected == "" && !hx.settingsPage
}

func (a *application) hxFilterAndSortTab(base []hmaxema.ResultRow) []hmaxema.ResultRow {
	hx := a.hxState()
	out := make([]hmaxema.ResultRow, 0, len(base))
	for _, r := range base {
		if !hxRowInSignalTab(r, hx.signalTab, a.hxIsRowWatched(r.Ticker)) {
			continue
		}
		out = append(out, r)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if hx.sortDesc {
			return hxRowLess(hx.sortCol, out[j], out[i])
		}
		return hxRowLess(hx.sortCol, out[i], out[j])
	})
	return out
}

func (a *application) hxFilteredRows() []hmaxema.ResultRow {
	return a.hxFilterAndSortTab(a.hxBaseFilteredRows())
}

// hxRowLess implements strict weak ordering for every sortable grid column.
func hxRowLess(col string, a1, b1 hmaxema.ResultRow) bool {
	switch col {
	case "ticker":
		return a1.Ticker < b1.Ticker
	case "score":
		return a1.Total < b1.Total
	case "rating":
		return a1.CombinedRating < b1.CombinedRating
	case "entry":
		return bool(!a1.EntrySignal && b1.EntrySignal)
	case "ma":
		return hxMARank(a1) < hxMARank(b1)
	case "poc":
		return bool(!a1.AbovePOC && b1.AbovePOC)
	case "both":
		return bool(!a1.CloseAboveBoth && b1.CloseAboveBoth)
	case "volat":
		return a1.VolatStat < b1.VolatStat
	case "chop":
		return bool(!a1.IsSideways && b1.IsSideways)
	case "rs":
		return a1.RelStr < b1.RelStr
	case "vol":
		return a1.VolumeScore < b1.VolumeScore
	case "fund":
		return a1.Fundamentals < b1.Fundamentals
	case "adx":
		return a1.ADXVal < b1.ADXVal
	case "dir":
		return a1.TrendDir < b1.TrendDir
	case "rsi":
		av, bv := 0.0, 0.0
		if a1.RSIVal != nil {
			av = *a1.RSIVal
		}
		if b1.RSIVal != nil {
			bv = *b1.RSIVal
		}
		return av < bv
	case "pc1m":
		return a1.PC1M < b1.PC1M
	default:
		return a1.Close < b1.Close
	}
}

func (a *application) hxStats() (avg, high float64, bull, bear int) {
	hx := a.hxState()
	if len(hx.rows) == 0 {
		return 0, 0, 0, 0
	}
	sum := 0.0
	for _, r := range hx.rows {
		sum += r.Total
		if r.Total > high {
			high = r.Total
		}
		if r.TrendDir == "Bull" {
			bull++
		} else if r.TrendDir == "Bear" {
			bear++
		}
	}
	return sum / float64(len(hx.rows)), high, bull, bear
}

func (a *application) hxExport(kind string) {
	hx := a.hxState()
	if len(hx.rows) == 0 {
		a.hxToast("No results to export", "warning")
		return
	}
	var htmlReq hmaxema.ExportHTMLRequest
	if kind != "csv" {
		vis := a.hxFilteredRows()
		tickers := make([]string, 0, len(vis))
		for _, r := range vis {
			tickers = append(tickers, r.Ticker)
		}
		filters := map[string]any{
			"search":   hx.search,
			"rating":   strings.ToUpper(hx.rating),
			"score":    hx.minScore,
			"price100": hx.hideBelow100,
			"fund0":    hx.hideZeroFund,
		}
		if hx.market == "IN" {
			filters["fii_dii"] = hx.fiiOnly
		}
		htmlReq = hmaxema.ExportHTMLRequest{
			Market:      hx.market,
			Universe:    hx.universe,
			Timeframe:   hx.timeframe,
			Threshold:   hx.minScore,
			FetchNews:   true,
			Filters:     filters,
			NewsTickers: tickers,
		}
	}
	a.spawn(func() {
		ctx := context.Background()
		var res hmaxema.ExportResponse
		var err error
		if kind == "csv" {
			res, err = hx.client.ExportCSV(ctx, hx.market)
		} else {
			res, err = hx.client.ExportHTML(ctx, htmlReq)
		}
		a.post(func() {
			if err != nil {
				a.hxToast("Export failed: "+err.Error(), "error")
				return
			}
			a.hxToast("Report saved: "+res.Filename, "success")
			if kind != "csv" && res.Path != "" && a.openBrowser != nil {
				p := filepath.ToSlash(res.Path)
				if !strings.HasPrefix(p, "/") {
					p = "/" + p
				}
				_ = a.openBrowser("file://" + p)
			}
		})
	})
}

func (a *application) hxCurrency() string {
	if a.hxState().market == "US" {
		return "$"
	}
	return "₹"
}

func (a *application) hxPrice(v float64) string {
	if a.hxState().market == "US" {
		return fmt.Sprintf("$%.2f", v)
	}
	return fmt.Sprintf("₹%.0f", v)
}

func hxMARank(r hmaxema.ResultRow) int {
	if r.MABullish {
		if r.MACrossedAbove {
			return 3
		}
		return 2
	}
	if r.MACrossedBelow {
		return 0
	}
	return 1
}

func hxEntryTooltip(r hmaxema.ResultRow) string {
	var parts []string
	if r.V4Signal != "" {
		parts = append(parts, "V4: "+r.V4Signal)
	}
	if r.V4Reason != "" {
		parts = append(parts, r.V4Reason)
	}
	if r.State != "" {
		parts = append(parts, "State: "+r.State)
	}
	if len(r.EntryMissing) > 0 {
		parts = append(parts, "Entry missing: "+strings.Join(r.EntryMissing, ", "))
	}
	if len(r.SellMissing) > 0 {
		parts = append(parts, "Sell missing: "+strings.Join(r.SellMissing, ", "))
	}
	return strings.Join(parts, " · ")
}

func hxMAText(r hmaxema.ResultRow) string {
	if r.MABullish {
		if r.MACrossedAbove && r.CrossoverBarsAgo != nil {
			return fmt.Sprintf("^ Bull · X%d", *r.CrossoverBarsAgo)
		}
		return "^ Bull"
	}
	if r.MACrossedBelow && r.BearCrossoverBarsAgo != nil {
		return fmt.Sprintf("v Bear · X%d", *r.BearCrossoverBarsAgo)
	}
	return "v Bear"
}

func containsStr(list []string, target string) bool {
	for _, x := range list {
		if x == target {
			return true
		}
	}
	return false
}

func hxScoreColor(score float64) s.Color {
	switch {
	case score >= 65:
		return hxGreen
	case score >= 50:
		return hxLime
	case score >= 35:
		return hxOrange
	default:
		return hxRed
	}
}

func hxRatingColor(rating string) s.Color {
	switch strings.ToUpper(rating) {
	case "EXCELLENT":
		return hxGreen
	case "GOOD":
		return hxLime
	case "MODERATE":
		return hxOrange
	default:
		return hxRed
	}
}

func hxRoleColor(role string) s.Color {
	switch role {
	case "green":
		return hxGreen
	case "lime":
		return hxLime
	case "orange":
		return hxOrange
	case "red":
		return hxRed
	case "cyan", "blue":
		return hxCyan
	default:
		return hxTextDim
	}
}

func hxStrategyLabel(key string) string {
	if key == "weekly_v4_swing" {
		return "Weekly V4 Swing"
	}
	return "Daily Screener"
}

func hxTFLabel(key string) string {
	switch key {
	case "W":
		return "Weekly"
	case "M":
		return "Monthly"
	default:
		return "Daily"
	}
}

func hxPeriodLabel(key string) string {
	switch key {
	case "6mo":
		return "6 Months"
	case "2y":
		return "2 Years"
	default:
		return "1 Year"
	}
}

// ── Top-level shell (1:1 parity with original Flet app) ─────────────

func (a *application) hmaxemaToolbarButton(t *ui.Theme, k palette) {
	hx := a.hxState()
	b := ui.ButtonBase().Key("hmaxema-toggle").
		Style(s.Height(28), s.Padding(0, 10), s.NoShrink(true), s.Align(s.Center), s.Justify(s.Center), s.Radius(6), s.Cursor(s.CursorPointer)).
		Label("HMAxEMA Scanner").Tooltip("Return to HMAxEMA Scanner Dashboard")
	if hx.open {
		b.Style(s.Background(hxGreen.Alpha(0.18)), s.BorderWidth(1), s.BorderColor(hxGreen.Alpha(0.65)))
	} else {
		b.Style(s.Hover(s.Background(k.hover)), s.BorderWidth(1), s.BorderColor(k.line))
	}
	b.Children(func() {
		col := t.Text
		if hx.open {
			col = hxGreen
		}
		ui.Text("HMAxEMA").Style(s.FontSize(12), s.TextColor(col), s.SingleLine(true))
	}).OnClick(a.toggleHMAxEMA)
}

// hmaxemaWorkspace renders the exact Obsidian Terminal shell:
//   - When hx.selected == "" -> full-width Scan Results Dashboard (matches screenshot 1:1)
//   - When hx.selected != "" -> Stock Details with OpenBar's live 60fps GPU chart in center
func (a *application) hmaxemaWorkspace(sk skin, chart func()) {
	a.hxEnsureBoot()
	themeRev := modelValue(a, func() int { return a.hxState().themeRev })
	ui.DynamicOn(themeRev.Get, func(_ int) {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Background(hxCanvas)).Children(func() {
			a.hxRail()
			a.hxSidebar()
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Background(hxCanvas)).Children(func() {
				a.hxTopbar()
				viewMode := modelValue(a, func() string {
					hx := a.hxState()
					if hx.settingsPage {
						return "settings"
					}
					if hx.selected != "" {
						return "detail"
					}
					return "dash"
				})
				ui.DynamicOn(viewMode.Get, func(mode string) {
					switch mode {
					case "settings":
						a.hxSettingsPageView()
					case "detail":
						a.hxDetailBody(chart)
					default:
						a.hxDashboardBody()
					}
				})
				a.hxToastHost()
				a.hxStatusBar()
			})
			picksOpen := modelValue(a, a.hxShowTopPicks)
			ui.DynamicOn(picksOpen.Get, func(show bool) {
				if show {
					a.hxTopPicksDrawer()
				}
			})
		})
		a.hxDialogHost()
	})
	_ = sk
}

func (a *application) hxToastHost() {
	toastSig := modelValue(a, func() [2]string {
		hx := a.hxState()
		return [2]string{hx.toastMsg, hx.toastKind}
	})
	ui.DynamicOn(toastSig.Get, func(tv [2]string) {
		if tv[0] == "" {
			return
		}
		col := hxCyan
		switch tv[1] {
		case "success":
			col = hxGreen
		case "warning":
			col = hxOrange
		case "error":
			col = hxRed
		}
		ui.Row().Style(s.Width(s.Fill), s.Height(34), s.NoShrink(true), s.Padding(0, 14), s.Background(col.Alpha(0.14)), s.BorderWidth(1, 0, 0, 0), s.BorderColor(col.Alpha(0.65)), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Box().Style(s.Width(3), s.Height(16), s.Radius(2), s.Background(col))
			ui.Text(tv[0]).Style(s.FontSize(12), s.TextColor(hxText), s.Grow(1), s.SingleLine(true))
		})
	})
}

func (a *application) hmaxemaShortcuts() {
	w := a.chartWindow
	active := modelValue(a, func() [5]bool {
		hx := a.hxState()
		dlgOpen := hx.dlg != nil && hx.dlg.active != ""
		return [5]bool{hx.open, dlgOpen, hx.selected != "", a.typing(), hx.settingsPage}
	})
	ui.DynamicOn(active.Get, func(st [5]bool) {
		if !st[0] {
			return
		}
		a.in(w, func() {
			ui.Shortcut(ui.Cmd, ui.KeyK, func() { a.hxOpenDialog("palette") })
			ui.Shortcut(ui.Cmd, ui.KeyR, a.hxStartScan)
			ui.Shortcut(ui.Cmd, ui.KeyE, func() { a.hxExport("html") })
			ui.Shortcut(ui.Cmd, ui.Key1, func() {
				a.hxCloseDialog()
				hx := a.hxState()
				hx.settingsPage = false
				hx.selected = ""
				hx.dashRev++
				a.publishUI()
			})
			ui.Shortcut(ui.Cmd, ui.Key2, a.hxOpenSettingsPage)
			if st[1] {
				ui.Shortcut(0, ui.KeyEscape, a.hxCloseDialog)
				if hx := a.hxState(); hx.dlg != nil && hx.dlg.active == "palette" {
					ui.Shortcut(0, ui.KeyDown, func() { a.hxPaletteMove(1) })
					ui.Shortcut(0, ui.KeyUp, func() { a.hxPaletteMove(-1) })
					ui.Shortcut(0, ui.KeyEnter, a.hxPaletteSubmit)
				}
				return
			}
			if st[4] {
				ui.Shortcut(ui.Cmd, ui.KeyS, a.hxValidateAndSaveSettings)
				ui.Shortcut(0, ui.KeyEscape, a.hxCloseSettingsPage)
				return
			}
			if st[2] {
				ui.Shortcut(0, ui.KeyEscape, func() {
					hx := a.hxState()
					hx.selected = ""
					hx.dashRev++
					a.publishUI()
				})
			}
			if st[3] {
				return
			}
			moveRow := func(delta int) {
				hx := a.hxState()
				rows := a.hxFilteredRows()
				if len(rows) == 0 {
					return
				}
				hx.kbRow = max(0, min(len(rows)-1, hx.kbRow+delta))
				if st[2] {
					a.hxSelectTicker(rows[hx.kbRow].Ticker)
				} else {
					hx.dashRev++
					a.publishUI()
				}
			}
			ui.Shortcut(0, ui.KeyJ, func() { moveRow(1) })
			ui.Shortcut(0, ui.KeyDown, func() { moveRow(1) })
			ui.Shortcut(0, ui.KeyK, func() { moveRow(-1) })
			ui.Shortcut(0, ui.KeyUp, func() { moveRow(-1) })
			ui.Shortcut(0, ui.KeySpace, func() {
				hx := a.hxState()
				if st[2] && hx.selected != "" {
					a.hxToggleWatch(hx.selected)
					return
				}
				rows := a.hxFilteredRows()
				if hx.kbRow >= 0 && hx.kbRow < len(rows) {
					a.hxToggleWatch(rows[hx.kbRow].Ticker)
				}
			})
			ui.Shortcut(0, ui.KeyEnter, func() {
				hx := a.hxState()
				if st[2] && hx.selected != "" {
					a.hxEnsureMAs()
					a.open(hmaxema.FormatSymbol(hx.market, hx.selected), hmaxema.MapTimeframe(hx.timeframe))
					hx.open = false
					a.publishUI()
					return
				}
				rows := a.hxFilteredRows()
				if hx.kbRow >= 0 && hx.kbRow < len(rows) {
					a.hxSelectTicker(rows[hx.kbRow].Ticker)
				}
			})
		})
	})
}

func (a *application) hxRail() {
	hx := a.hxState()
	onDash := modelValue(a, func() bool {
		hx := a.hxState()
		return hx.selected == "" && !hx.settingsPage
	})
	onSet := modelValue(a, func() bool { return a.hxState().settingsPage })
	ui.Column().Style(s.Width(52), s.Height(s.Fill), s.NoShrink(true), s.Background(hxRailBG), s.BorderWidth(0, 1, 0, 0), s.BorderColor(hxBorder), s.Padding(12, 0), s.Align(s.Center), s.Gap(10)).Children(func() {
		ui.Box().Style(s.Width(38), s.Height(38), s.Radius(19), s.Background(hxPurple.Alpha(0.18)), s.BorderWidth(1.5), s.BorderColor(hxPurple.Alpha(0.85)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
			ui.Text("ABHI").Style(s.FontSize(10), s.FontWeight(700), s.TextColor(hxPurple), s.SingleLine(true))
		})
		ui.DynamicOn(onDash.Get, func(active bool) {
			b := ui.ButtonBase().Key("hx-nav-dash").Tooltip("Scan Results Dashboard").Style(s.Width(38), s.Height(38), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
			if active {
				b.Style(s.Background(hxCard2BG), s.BorderWidth(0, 0, 0, 3), s.BorderColor(hxPurple))
			} else {
				b.Style(s.Hover(s.Background(hxCardBG)))
			}
			col := hxTextFnt
			if active {
				col = hxText
			}
			b.Children(func() {
				ui.Icon(marketMapIcon).Style(s.Width(20), s.Height(20), s.TextColor(col))
			}).OnClick(func() {
				hx.settingsPage = false
				hx.selected = ""
				hx.dashRev++
				a.publishUI()
			})
		})
		ui.DynamicOn(onSet.Get, func(active bool) {
			b := ui.ButtonBase().Key("hx-nav-set").Tooltip("Scanner Settings (Ctrl+2)").Style(s.Width(38), s.Height(38), s.Radius(10), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer))
			if active {
				b.Style(s.Background(hxCard2BG), s.BorderWidth(0, 0, 0, 3), s.BorderColor(hxPurple))
			} else {
				b.Style(s.Hover(s.Background(hxCardBG)))
			}
			col := hxTextFnt
			if active {
				col = hxText
			}
			b.Children(func() {
				ui.Icon(gearIcon).Style(s.Width(20), s.Height(20), s.TextColor(col))
			}).OnClick(a.hxOpenSettingsPage)
		})
		hxRailBtn("hx-nav-hist", alarmIcon, hxTextDim, "Scan History", func() { a.hxOpenDialog("history") })
		hxRailBtn("hx-nav-ob", windowIcon, hxCyan, "Switch to OpenBar View", a.toggleHMAxEMA)
		hxRailBtn("hx-nav-run", playIcon, hxGreen, "Run / Stop Scan (Ctrl+R)", a.hxStartScan)
	})
}

func (a *application) hxSidebar() {
	sideRev := modelValue(a, func() int { return a.hxState().sideRev })
	ui.Column().Style(s.Width(228), s.Height(s.Fill), s.NoShrink(true), s.Background(hxPanelBG), s.BorderWidth(0, 1, 0, 0), s.BorderColor(hxBorder)).Children(func() {
		ui.DynamicOn(sideRev.Get, func(_ int) {
			hx := a.hxState()
			mktSub := "Indian Market Screener"
			if hx.market == "US" {
				mktSub = "US Market Screener"
			}
			ui.ScrollView().Key("hx-side-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(14, 14), s.Gap(6)).Children(func() {
					ui.Text("Filters").Style(s.FontSize(16), s.FontWeight(700), s.TextColor(hxText), s.SingleLine(true))
					ui.Text(mktSub).Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
					ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(6, 0), s.Background(hxBorder))

					hxMicro("MARKET")
					ui.Row().Style(s.Width(160), s.Height(34), s.Radius(17), s.BorderWidth(1), s.BorderColor(hxBorderL), s.Background(hxCardBG)).Children(func() {
						for i, m := range []string{"IN", "US"} {
							mc, lbl := m, "India"
							if m == "US" {
								lbl = "US"
							}
							active := hx.market == mc
							bg := s.Transparent
							tc := hxTextDim
							if active {
								bg = hxCard2BG
								tc = hxText
							}
							rad := s.Radius(16, 0, 0, 16)
							if i == 1 {
								rad = s.Radius(0, 16, 16, 0)
							}
							ui.ButtonBase().Key("hx-mkt-"+mc).Style(s.Grow(1), s.Height(32), rad, s.Background(bg), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
								ui.Text(lbl).Style(s.FontSize(12), s.TextColor(tc), s.SingleLine(true))
							}).OnClick(func() {
								if hx.market != mc {
									hx.market = mc
									hx.selected = ""
									hx.rows = nil
									hx.detail = nil
									a.hxBumpSide()
									a.hxBumpData()
									a.publishUI()
									a.spawn(func() { a.bootHMAxEMA(mc) })
								}
							})
						}
					})

					hxMicroGap("STOCK UNIVERSE")
					a.hxDropdown("hx-univ-dd", &hx.univMenu, func() string { return hx.universe }, hx.universes, func(v string) {
						hx.universe = v
						hx.sideValRev++
						a.publishUI()
					})

					hxMicroGap("STRATEGY")
					a.hxDropdown("hx-strat-dd", &hx.stratMenu, func() string { return hxStrategyLabel(hx.strategy) }, []string{"Daily Screener", "Weekly V4 Swing"}, func(v string) {
						if v == "Weekly V4 Swing" {
							hx.strategy = "weekly_v4_swing"
						} else {
							hx.strategy = "daily_screener"
						}
						hx.sideValRev++
						a.publishUI()
					})

					hxMicroGap("TIMEFRAME")
					a.hxDropdown("hx-tf-dd", &hx.tfMenu, func() string { return hxTFLabel(hx.timeframe) }, []string{"Daily", "Weekly", "Monthly"}, func(v string) {
						switch v {
						case "Weekly":
							hx.timeframe = "W"
						case "Monthly":
							hx.timeframe = "M"
						default:
							hx.timeframe = "D"
						}
						hx.sideValRev++
						a.publishUI()
					})

					hxMicroGap("DATA PERIOD")
					a.hxDropdown("hx-per-dd", &hx.perMenu, func() string { return hxPeriodLabel(hx.period) }, []string{"6 Months", "1 Year", "2 Years"}, func(v string) {
						switch v {
						case "6 Months":
							hx.period = "6mo"
						case "2 Years":
							hx.period = "2y"
						default:
							hx.period = "1y"
						}
						hx.sideValRev++
						a.publishUI()
					})

					hxMicroGap("TREND FILTER")
					a.hxDropdown("hx-trend-dd", &hx.trendMenu, func() string { return hx.trend }, []string{"All", "Bullish Only", "Bearish Only", "Bullish + Candle"}, func(v string) {
						hx.trend = v
						hx.sideValRev++
						a.publishUI()
					})

					hxMicroGap("RATING FILTER")
					a.hxDropdown("hx-rating-dd", &hx.ratingMenu, func() string { return hx.rating }, []string{"All", "Excellent", "Good", "Moderate", "Poor"}, func(v string) {
						hx.rating = v
						hx.sideValRev++
						a.hxBumpData()
						a.publishUI()
					})

					hxMicroGap("MIN SCORE")
					ui.Watch(hx.minScoreSig.Get, func(v, prev float64) {
						if v != prev && v != hx.minScore {
							hx.minScore = v
							hx.sideValRev++
							a.hxBumpData()
							a.publishUI()
						}
					})
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.StepSlider(hx.minScoreSig, 0, 95, 5).Key("hx-min-slider").Label("Minimum score").Style(s.Grow(1))
						minLbl := modelValue(a, func() string { return fmt.Sprintf("%.0f+", a.hxState().minScore) })
						ui.DynamicOn(minLbl.Get, func(txt string) {
							ui.Box().Style(s.Padding(3, 8), s.Radius(5), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxBorder)).Children(func() {
								ui.Text(txt).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxGreen), s.SingleLine(true))
							})
						})
					})
				})
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(hxBorder))
		runRev := modelValue(a, func() int { return a.hxState().sideValRev })
		ui.DynamicOn(runRev.Get, func(_ int) {
			hx := a.hxState()
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 12), s.Gap(6)).Children(func() {
				runIcon, runLabel, runBG, runFG := playIcon, "Run Scan", hxGreen, hxOnGreen
				if hx.running {
					runIcon, runLabel, runBG, runFG = pauseIcon, "Stop Scan", hxRed, hxText
				}
				ui.ButtonBase().Key("hx-run-btn").Tooltip("Run / Stop Scan (Ctrl+R)").Style(s.Width(s.Fill), s.Height(40), s.Radius(8), s.Background(runBG), s.Hover(s.Background(runBG.Alpha(0.86))), s.BorderWidth(1), s.BorderColor(runBG), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Row().Style(s.Gap(8), s.Align(s.Center)).Children(func() {
						ui.Icon(runIcon).Style(s.Width(16), s.Height(16), s.TextColor(runFG))
						ui.Text(runLabel).Style(s.FontSize(13), s.FontWeight(700), s.TextColor(runFG), s.SingleLine(true))
					})
				}).OnClick(a.hxStartScan)
				ui.Row().Style(s.Width(s.Fill), s.Height(4), s.Radius(2), s.Background(hxTrack)).Children(func() {
					p := float32(hx.progress)
					if p > 0 {
						ui.Box().Style(s.Grow(p), s.Height(4), s.Radius(2), s.Background(hxGreen))
					}
					if p < 1 {
						ui.Box().Style(s.Grow(1 - p), s.Height(4))
					}
				})
				txt := fmt.Sprintf("Ready · %s · %s", hx.universe, hx.timeframe)
				if hx.running {
					txt = fmt.Sprintf("Scanning… %.0f%%", hx.progress*100)
				}
				ui.Text(txt).Style(s.FontSize(11), s.TextColor(hxTextDim), s.SingleLine(true))
			})
		})
	})
}

func (a *application) hxDropdown(key string, flag *bool, getCurrent func() string, opts []string, onPick func(string)) {
	open := a.popup(flag)
	curSig := modelValue(a, getCurrent)
	b := ui.ButtonBase().Key(key).Style(s.Width(s.Fill), s.Height(36), s.Padding(0, 10), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Hover(s.BorderColor(hxBorderL)), s.Align(s.Center), s.Cursor(s.CursorPointer))
	b.Children(func() {
		ui.DynamicOn(curSig.Get, func(txt string) {
			ui.Text(txt).Style(s.FontSize(12), s.TextColor(hxText), s.Grow(1), s.SingleLine(true))
		})
		ui.Icon(chevronIcon).Style(s.Width(13), s.Height(13), s.TextColor(hxTextDim), s.Rotate(90))
	}).OnClick(func() {
		a.setPopup(flag, !*flag)
	})
	ui.Popover(b, open, func(_ ui.Element) {
		cur := getCurrent()
		ui.ScrollView().Style(s.Width(200), s.MaxHeight(260), s.Background(hxCard2BG), s.Radius(6), s.BorderWidth(1), s.BorderColor(hxBorderL), s.Padding(4)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Align(s.Start), s.Gap(2)).Children(func() {
				for _, o := range opts {
					ov := o
					chosen := ov == cur
					rowBG := s.Transparent
					tc := hxText
					if chosen {
						rowBG = hxGreen.Alpha(0.16)
						tc = hxGreen
					}
					ui.ButtonBase().Key(key+"-"+ov).Style(s.Width(s.Fill), s.Height(28), s.Padding(0, 8), s.Radius(4), s.Background(rowBG), s.Hover(s.Background(hxRowHov)), s.Justify(s.Start), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Text(ov).Style(s.FontSize(12), s.TextColor(tc), s.Grow(1), s.SingleLine(true))
					}).OnClick(func() {
						a.setPopup(flag, false)
						onPick(ov)
					})
				}
			})
		})
	})
}

func (a *application) hxTopbar() {
	hx := a.hxState()
	bar := ui.Current().TitleBar()
	ui.Row().Direction(ui.LeftToRight).Style(s.Width(s.Fill), s.Height(48), s.NoShrink(true), s.Background(hxPanelBG), s.BorderWidth(0, 0, 1, 0), s.BorderColor(hxBorder), s.Padding(0, 14), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Text("Scanner").Style(s.FontSize(15), s.FontWeight(700), s.TextColor(hxText), s.SingleLine(true))
		ctxSig := modelValue(a, func() string {
			h := a.hxState()
			return fmt.Sprintf("%s · %s · %s", h.market, h.universe, h.timeframe)
		})
		ui.DynamicOn(ctxSig.Get, func(lbl string) {
			hxBadge(lbl, hxPurple)
		})
		ui.Row().Style(s.Width(280), s.Height(34), s.Padding(0, 10), s.Radius(17), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Hover(s.BorderColor(hxBorderL)), s.Align(s.Center), s.Gap(6)).Children(func() {
			ui.Icon(searchIcon).Style(s.Width(16), s.Height(16), s.TextColor(hxTextDim))
			ui.TextInput(hx.searchSig).Key("hx-search").Placeholder("Filter by ticker…").
				Style(s.Grow(1), s.MinWidth(0), s.BorderWidth(0), s.Background(s.Transparent), s.FontSize(12), s.TextColor(hxText)).
				OnChange(func() {
					hx.search = hx.searchSig.Peek()
					a.hxBumpData()
					a.publishUI()
				})
			clearVis := modelValue(a, func() bool { return a.hxState().search != "" })
			ui.DynamicOn(clearVis.Get, func(show bool) {
				if !show {
					return
				}
				ui.ButtonBase().Key("hx-search-clear").Tooltip("Clear search").Style(s.Width(18), s.Height(18), s.Radius(9), s.Background(hxCard2BG), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Icon(clearIcon).Style(s.Width(11), s.Height(11), s.TextColor(hxTextDim))
				}).OnClick(func() {
					hx.search = ""
					hx.searchSig.Set("")
					a.hxBumpData()
					a.publishUI()
				})
			})
		})
		ui.Box().Style(s.Grow(1), s.Height(s.Fill)).DragWindow()
		ui.ButtonBase().Key("hx-pal-btn").Tooltip("Command Palette (Ctrl+K)").Style(s.Height(28), s.Radius(6), s.Hover(s.Background(hxCard2BG)), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
			hxKbd("⌘K")
		}).OnClick(func() { a.hxOpenDialog("palette") })
		hxTopIcon("hx-imp-btn", plusIcon, hxCyan, "Import Tickers to WatchList", func() { a.hxOpenDialog("import") })
		hxTopIcon("hx-picks-btn", watchRightIcon, hxTextDim, "Toggle Top Picks", func() {
			hx.topPicks = !hx.topPicks
			hx.picksRev++
			hx.rev++
			a.publishUI()
		})
		hxTopIcon("hx-exp-html", saveIcon, hxCyan, "Export HTML Report", func() { a.hxExport("html") })
		hxTopIcon("hx-exp-csv", csvIcon, hxCyan, "Export CSV", func() { a.hxExport("csv") })
		hxTopIcon("hx-clear", clearIcon, hxRed, "Clear Results", func() {
			hx.rows = nil
			hx.selected = ""
			hx.detail = nil
			a.hxBumpData()
			a.publishUI()
		})
		hxBtn("hx-openbar-mode", "OpenBar View", hxBtnSecondary, a.toggleHMAxEMA)
		// Reserve space for native frameless window controls only when Top 5 right pane isn't covering that corner.
		topPicksShown := modelValue(a, a.hxShowTopPicks)
		ui.Box().Style(s.Width(func() float32 {
			if topPicksShown.Get() {
				return 0
			}
			return max(0, bar.Get().Right)
		}), s.Height(s.Fill), s.NoShrink(true)).DragWindow()
	})
}

func hxTopIcon(key string, icon *ui.SVG, col s.Color, tip string, fn func()) {
	ui.ButtonBase().Key(key).Tooltip(tip).Style(s.Width(34), s.Height(34), s.Radius(7), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(hxRowHov)), s.Cursor(s.CursorPointer)).Children(func() {
		ui.Icon(icon).Style(s.Width(18), s.Height(18), s.TextColor(col))
	}).OnClick(fn)
}

func (a *application) hxColVisible(key string) bool {
	return !a.hxState().hiddenCols[key]
}

var hxOptionalCols = []struct{ key, label string }{
	{"poc", "POC"},
	{"both", "Both MA"},
	{"vol", "Vol/10"},
	{"rs", "RS/10"},
	{"fund", "F/20"},
	{"rsi", "RSI Val"},
	{"pc1m", "1M%"},
	{"dir", "Dir"},
	{"adx", "ADX"},
	{"volat", "Volatility"},
	{"chop", "Chop"},
	{"spark", "1M"},
}

func (a *application) hxColumnsButton() {
	hx := a.hxState()
	open := a.popup(&hx.colsMenu)
	b := ui.ButtonBase().Key("hx-cols-btn").Style(s.Padding(3, 8), s.Radius(5), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Hover(s.BorderColor(hxBorderL)), s.Cursor(s.CursorPointer)).Children(func() {
		ui.Text("Columns").Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
	}).OnClick(func() {
		a.setPopup(&hx.colsMenu, !hx.colsMenu)
	})
	ui.Popover(b, open, func(_ ui.Element) {
		ui.Column().Style(s.Width(156), s.Background(hxCard2BG), s.Radius(8), s.BorderWidth(1), s.BorderColor(hxBorderL), s.Padding(6), s.Gap(2), s.Align(s.Start)).Children(func() {
			for _, col := range hxOptionalCols {
				ck, lbl := col.key, col.label
				on := !hx.hiddenCols[ck]
				ui.ButtonBase().Key("hx-col-"+ck).Style(s.Width(s.Fill), s.Height(26), s.Padding(0, 8), s.Radius(5), s.Hover(s.Background(hxRowHov)), s.Justify(s.Start), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
						hxCheckboxBox(on, hxGreen)
						ui.Text(lbl).Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
					})
				}).OnClick(func() {
					if hx.hiddenCols[ck] {
						delete(hx.hiddenCols, ck)
					} else {
						hx.hiddenCols[ck] = true
					}
					hx.dashRev++
					a.hxSaveUIPrefs()
					a.publishUI()
				})
			}
		})
	})
}

func (a *application) hxDashboardBody() {
	mktRev := modelValue(a, func() int { return a.hxState().mktRev })
	warnRev := modelValue(a, func() int { return a.hxState().warnRev })
	dashRev := modelValue(a, func() int { return a.hxState().dashRev })
	statusRev := modelValue(a, func() int { return a.hxState().statusRev })
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(10, 12), s.Gap(8)).Children(func() {
		// ── Live Top 3 Indices Banner (isolated so LTP updates never rebuild the grid) ──
		ui.DynamicOn(mktRev.Get, func(_ int) {
			hx := a.hxState()
			if (hx.mktIN == nil || !hx.mktIN.Available) && (hx.mktUS == nil || !hx.mktUS.Available) {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Wrap(true), s.Background(hxPanelBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Radius(8), s.Padding(6, 12), s.Gap(10), s.Align(s.Center)).Children(func() {
				if inTop := hxTop3Indices(hx.mktIN); len(inTop) > 0 {
					hxIndexGroup("IN", hx.market == "IN", inTop)
				}
				if hx.mktIN != nil && hx.mktIN.Available && hx.mktUS != nil && hx.mktUS.Available {
					ui.Box().Style(s.Width(1), s.Height(18), s.Background(hxBorderL))
				}
				if usTop := hxTop3Indices(hx.mktUS); len(usTop) > 0 {
					hxIndexGroup("US", hx.market == "US", usTop)
				}
			})
		})

		// ── Scan Warnings Banner (isolated from grid rebuilds) ──────────────────────────
		ui.DynamicOn(warnRev.Get, func(_ int) {
			hx := a.hxState()
			if len(hx.warnings) == 0 {
				return
			}
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Background(hxOrange.Alpha(0.12)), s.BorderWidth(1), s.BorderColor(hxOrange.Alpha(0.5)), s.Radius(6), s.Padding(6, 12), s.Gap(2)).Children(func() {
				for _, wmsg := range hx.warnings {
					ui.Text("⚠ "+wmsg).Style(s.FontSize(12), s.TextColor(hxOrange))
				}
			})
		})

		// ── Live Scan Progress Strip (shown only while scanning) ───────────────────────
		ui.DynamicOn(statusRev.Get, func(_ int) {
			hx := a.hxState()
			if !hx.running {
				return
			}
			elapsed := ""
			if !hx.scanStart.IsZero() {
				d := time.Since(hx.scanStart).Round(time.Second)
				elapsed = fmt.Sprintf("%02d:%02d", int(d.Minutes()), int(d.Seconds())%60)
			}
			p := float32(max(0, min(1, hx.progress)))
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxCyan.Alpha(0.45)), s.Radius(10), s.Padding(8, 12), s.Gap(12), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(hxCyan))
				ui.Column().Style(s.Grow(1), s.Gap(5)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
						ui.Text(hx.statusMsg).Style(s.Grow(1), s.FontSize(12), s.FontWeight(600), s.TextColor(hxText), s.SingleLine(true))
						if elapsed != "" {
							ui.Text(elapsed).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxTextDim), s.SingleLine(true))
						}
						ui.Text(fmt.Sprintf("%d found", len(hx.rows))).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxCyan), s.SingleLine(true))
						ui.Text(fmt.Sprintf("%.0f%%", p*100)).Style(s.FontSize(12), s.FontWeight(700), s.FontFeatures("tnum"), s.TextColor(hxGreen), s.SingleLine(true))
					})
					ui.Row().Style(s.Width(s.Fill), s.Height(6), s.Radius(3), s.Background(hxTrack)).Children(func() {
						if p > 0 {
							ui.Box().Style(s.Grow(p), s.Height(6), s.Radius(3), s.Background(hxCyan))
						}
						if p < 1 {
							ui.Box().Style(s.Grow(1 - p), s.Height(6))
						}
					})
				})
				hxBtn("hx-live-stop", "Stop Scan", hxBtnDestructive, a.hxStartScan)
			})
		})

		// ── KPI + Signal Tabs + Histogram + Unified Grid ────────────────────────────────
		ui.DynamicOn(dashRev.Get, func(_ int) {
			hx := a.hxState()
			baseRows := a.hxBaseFilteredRows()
			allC, buyC, armedC, freshC, watchC := hxSignalTabCounts(baseRows, a.hxIsRowWatched)
			rows := a.hxFilterAndSortTab(baseRows)
			avg, high, bull, bear := a.hxStats()
			cur := a.hxCurrency()
			aboveCount := 0
			var bestTicker string
			var bestScore float64
			for i, r := range hx.rows {
				if r.Total >= hx.minScore {
					aboveCount++
				}
				if i == 0 || r.Total > bestScore {
					bestScore = r.Total
					bestTicker = r.Ticker
				}
			}

			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(8)).Children(func() {
			// ── Interactive KPI Cards + Score Histogram Strip ───────
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Wrap(true), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Radius(14), s.Padding(10, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
				hasRows := len(hx.rows) > 0
				topTk := "top setup"
				if hasRows {
					topTk = bestTicker
				}
				bullSub, bearSub := "no data", "no data"
				var bullRatio, bearRatio float64
				if hasRows {
					if bull+bear == 0 {
						bullSub, bearSub = "neutral", "neutral"
					} else {
						denom := float64(bull + bear)
						bullRatio = float64(bull) / denom
						bearRatio = float64(bear) / denom
						bullSub = fmt.Sprintf("%.0f%% breadth", bullRatio*100)
						bearSub = fmt.Sprintf("%.0f%% breadth", bearRatio*100)
					}
				}
				hxKPIPill("hx-kpi-avg", "AVG", fmt.Sprintf("%.1f", avg), "mean score", avg/100, hxPurple, hasRows, false, "Click to filter score ≥ average", func() {
					if !hasRows {
						return
					}
					v := math.Floor(avg/5) * 5
					hx.minScore = max(0, min(95, v))
					hx.minScoreSig.Set(hx.minScore)
					hx.page = 0
					hx.sideValRev++
					a.hxBumpData()
					a.publishUI()
				})
				hxKPIPill("hx-kpi-high", "HIGH", fmt.Sprintf("%.0f", high), topTk, high/100, hxIndigo, hasRows, false, "Click to open top-scoring stock", func() {
					if hasRows && bestTicker != "" {
						a.hxSelectTicker(bestTicker)
					}
				})
				hxKPIPill("hx-kpi-bull", "BULL", strconv.Itoa(bull), bullSub, bullRatio, hxCyan, hasRows, hx.dirFilter == "Bull", "Click to filter Bullish rows", func() {
					if hx.dirFilter == "Bull" {
						hx.dirFilter = ""
					} else {
						hx.dirFilter = "Bull"
					}
					hx.page = 0
					a.hxBumpData()
					a.publishUI()
				})
				hxKPIPill("hx-kpi-bear", "BEAR", strconv.Itoa(bear), bearSub, bearRatio, hxRed, hasRows, hx.dirFilter == "Bear", "Click to filter Bearish rows", func() {
					if hx.dirFilter == "Bear" {
						hx.dirFilter = ""
					} else {
						hx.dirFilter = "Bear"
					}
					hx.page = 0
					a.hxBumpData()
					a.publishUI()
				})
				ui.Box().Style(s.Grow(1))
				a.hxHistogram()
			})

			// ── Scan Results Header + Filters ───────────────────────
			ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(4)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
					ui.Text("Scan Results").Style(s.FontSize(17), s.FontWeight(700), s.TextColor(hxText), s.SingleLine(true))
					ui.Box().Style(s.Grow(1))
					countTxt := "no scan yet"
					if len(hx.rows) > 0 {
						countTxt = fmt.Sprintf("%d scanned  |  %d shown  |  %d above %.0f+  |  filter: score ≥ %.0f", len(hx.rows), len(rows), aboveCount, hx.minScore, hx.minScore)
					}
					ui.Text(countTxt).Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
					ui.ButtonBase().Key("hx-density").Style(s.Padding(3, 8), s.Radius(5), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Cursor(s.CursorPointer)).Children(func() {
						lbl := "Density"
						if hx.compactRows {
							lbl = "Compact"
						}
						ui.Text(lbl).Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
					}).OnClick(func() {
						hx.compactRows = !hx.compactRows
						hx.dashRev++
						a.hxSaveUIPrefs()
						a.publishUI()
					})
					a.hxColumnsButton()
					wlCount := len(hx.wlSelected)
					wlLbl := fmt.Sprintf("▤ Open WatchList (%d)", len(a.watchedSymbols()))
					if wlCount > 0 {
						wlLbl = fmt.Sprintf("▤ Open WatchList (+%d)", wlCount)
					}
					ui.ButtonBase().Key("hx-open-wl").Style(s.Padding(4, 10), s.Radius(5), s.Hover(s.Background(hxRowHov)), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
							ui.Icon(watchRightIcon).Style(s.Width(16), s.Height(16), s.TextColor(hxCyan))
							ui.Text(wlLbl).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(hxCyan), s.SingleLine(true))
						})
					}).OnClick(a.hxOpenStagedWatchList)
				})
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(12), s.Align(s.Center)).Children(func() {
					hxCheck("hx-f-p100", fmt.Sprintf("Hide stocks below %s100", cur), hx.hideBelow100, func() {
						hx.hideBelow100 = !hx.hideBelow100
						a.hxBumpData()
						a.publishUI()
					})
					hxCheck("hx-f-fund", "Hide zero fundamental score", hx.hideZeroFund, func() {
						hx.hideZeroFund = !hx.hideZeroFund
						hx.page = 0
						a.hxBumpData()
						a.publishUI()
					})
					if hx.market == "IN" {
						hxCheck("hx-f-fii", "FII/DII data only", hx.fiiOnly, func() {
							hx.fiiOnly = !hx.fiiOnly
							hx.page = 0
							a.hxBumpData()
							a.publishUI()
						})
					}
					if hx.search != "" {
						hxFilterChip("hx-ch-q", fmt.Sprintf("search: %s ×", hx.search), func() {
							hx.search = ""
							hx.searchSig.Set("")
							hx.page = 0
							a.hxBumpData()
							a.publishUI()
						})
					}
					if hx.rating != "All" {
						hxFilterChip("hx-ch-rat", fmt.Sprintf("rating: %s ×", hx.rating), func() {
							hx.rating = "All"
							hx.sideValRev++
							hx.page = 0
							a.hxBumpData()
							a.publishUI()
						})
					}
					if hx.minScore != 50 {
						hxFilterChip("hx-ch-min", fmt.Sprintf("score ≥ %.0f ×", hx.minScore), func() {
							hx.minScore = 50
							hx.minScoreSig.Set(50)
							hx.sideValRev++
							hx.page = 0
							a.hxBumpData()
							a.publishUI()
						})
					} else {
						ui.Box().Style(s.Padding(2, 6), s.Radius(4), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxBorder)).Children(func() {
							ui.Text(fmt.Sprintf("score ≥ %.0f", hx.minScore)).Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
						})
					}
					if hx.dirFilter != "" {
						hxFilterChip("hx-ch-dir", fmt.Sprintf("dir: %s ×", hx.dirFilter), func() {
							hx.dirFilter = ""
							hx.page = 0
							a.hxBumpData()
							a.publishUI()
						})
					}
					if hx.signalTab != "" {
						hxFilterChip("hx-ch-tab", fmt.Sprintf("tab: %s ×", hx.signalTab), func() {
							hx.signalTab = ""
							hx.page = 0
							a.hxBumpData()
							a.publishUI()
						})
					}
					if hx.hideBelow100 || hx.hideZeroFund || hx.fiiOnly || hx.dirFilter != "" || hx.signalTab != "" || hx.rating != "All" || hx.search != "" || hx.minScore != 50 {
						ui.ButtonBase().Key("hx-f-reset").Style(s.Padding(2, 8), s.Radius(4), s.Background(hxRed.Alpha(0.14)), s.Cursor(s.CursorPointer)).Children(func() {
							ui.Text("Reset all").Style(s.FontSize(12), s.TextColor(hxRed), s.SingleLine(true))
						}).OnClick(func() {
							hx.hideBelow100 = false
							hx.hideZeroFund = false
							hx.fiiOnly = false
							hx.dirFilter = ""
							hx.signalTab = ""
							hx.rating = "All"
							hx.search = ""
							hx.searchSig.Set("")
							hx.minScore = 50
							hx.minScoreSig.Set(50)
							hx.page = 0
							a.hxBumpSide()
							a.hxBumpData()
							a.publishUI()
						})
					}
				})
				// ── Signal Tabs with live counts ────────────────────────
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Padding(2, 0, 0, 0), s.Gap(6), s.Align(s.Center)).Children(func() {
					tabs := []struct {
						key, lbl string
						cnt      int
						col      s.Color
					}{
						{"", "All", allC, hxPurple},
						{"buy", "Buy Signals", buyC, hxGreen},
						{"armed", "Armed", armedC, hxOrange},
						{"fresh", "Fresh Cross ≤3b", freshC, hxCyan},
						{"watch", "WatchList", watchC, hxLime},
					}
					for _, tb := range tabs {
						tk := tb.key
						active := hx.signalTab == tk
						bg, bc, tc := hxCardBG, hxBorder, hxTextDim
						if active {
							bg, bc, tc = tb.col.Alpha(0.18), tb.col.Alpha(0.65), tb.col
						}
						ui.ButtonBase().Key("hx-tab-"+tb.lbl).Style(s.Height(28), s.Padding(0, 10), s.Radius(999), s.Background(bg), s.BorderWidth(1), s.BorderColor(bc), s.Hover(s.BorderColor(tb.col.Alpha(0.55))), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
							ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
								ui.Text(tb.lbl).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(tc), s.SingleLine(true))
								ui.Box().Style(s.Padding(1, 6), s.Radius(999), s.Background(hxPanelBG)).Children(func() {
									ui.Text(strconv.Itoa(tb.cnt)).Style(s.FontSize(10), s.FontWeight(700), s.FontFeatures("tnum"), s.TextColor(tc), s.SingleLine(true))
								})
							})
						}).OnClick(func() {
							hx.signalTab = tk
							hx.page = 0
							a.hxBumpData()
							a.publishUI()
						})
					}
				})
			})

			// ── Pagination slice ────────────────────────────────────
			totalRows := len(rows)
			pageRows := rows
			totalPages := 1
			if hx.pageSize > 0 && totalRows > 0 {
				totalPages = (totalRows + hx.pageSize - 1) / hx.pageSize
				if hx.page >= totalPages {
					hx.page = totalPages - 1
				}
				if hx.page < 0 {
					hx.page = 0
				}
				lo := hx.page * hx.pageSize
				hi := min(totalRows, lo+hx.pageSize)
				pageRows = rows[lo:hi]
			}

			// ── Unified Rounded Table Card (header + rows) ──────────
			rowH := float32(36)
			if hx.compactRows {
				rowH = 28
			}
			ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Radius(12), s.BorderWidth(1), s.BorderColor(hxBorder), s.Background(hxPanelBG), s.Overflow(s.Clip)).Children(func() {
				// Pinned Table Header
				ui.Row().Style(s.Width(s.Fill), s.Height(32), s.NoShrink(true), s.Background(hxCardBG), s.BorderWidth(0, 0, 1, 0), s.BorderColor(hxBorder), s.Padding(0, 6), s.Gap(2), s.Align(s.Center)).Children(func() {
					hxHdr(a, "#", "", 50)
					hxHdr(a, "Ticker", "ticker", 142)
					hxHdr(a, "Score", "score", 56)
					hxHdr(a, "Rating", "rating", 92)
					hxHdr(a, "ENTRY", "entry", 64)
					hxHdr(a, "Price", "price", 78)
					hxHdr(a, "MA", "ma", 88)
					if a.hxColVisible("poc") {
						hxHdr(a, "POC", "poc", 58)
					}
					if a.hxColVisible("both") {
						hxHdr(a, "Both MA", "both", 78)
					}
					if a.hxColVisible("vol") {
						hxHdr(a, "Vol/10", "vol", 58)
					}
					if a.hxColVisible("rs") {
						hxHdr(a, "RS/10", "rs", 56)
					}
					if a.hxColVisible("fund") {
						hxHdr(a, "F/20", "fund", 54)
					}
					if a.hxColVisible("rsi") {
						hxHdr(a, "RSI Val", "rsi", 72)
					}
					if a.hxColVisible("pc1m") {
						hxHdr(a, "1M%", "pc1m", 76)
					}
					if a.hxColVisible("dir") {
						hxHdr(a, "Dir", "dir", 50)
					}
					if a.hxColVisible("adx") {
						hxHdr(a, "ADX", "adx", 52)
					}
					if a.hxColVisible("volat") {
						hxHdr(a, "Volatility", "volat", 78)
					}
					if a.hxColVisible("chop") {
						hxHdr(a, "Chop", "chop", 60)
					}
					if a.hxColVisible("spark") {
						ui.Text("1M").Style(s.FontSize(12), s.TextColor(hxCyan), s.Grow(1), s.MinWidth(60), s.SingleLine(true))
					}
				})

				// Scrollable Data Rows
				ui.ScrollView().Key("hx-grid-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill)).Children(func() {
						if len(pageRows) == 0 {
							ui.Column().Style(s.Width(s.Fill), s.Padding(56, 24), s.Align(s.Center), s.Gap(10)).Children(func() {
								ui.Box().Style(s.Width(48), s.Height(48), s.Radius(24), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorderL), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
									ui.Icon(searchIcon).Style(s.Width(22), s.Height(22), s.TextColor(hxPurple))
								})
								title := "No scan results yet"
								sub := "Run a scan on the selected universe or load a saved run from history."
								if hx.errMsg != "" {
									title = "Scan error"
									sub = hx.errMsg
								} else if len(hx.rows) > 0 {
									title = "No matching setups"
									sub = "Try clearing a filter, switching signal tabs, or lowering min score."
								}
								ui.Text(title).Style(s.FontSize(15), s.FontWeight(700), s.TextColor(hxText))
								ui.Text(sub).Style(s.FontSize(12), s.TextColor(hxTextDim))
								ui.Row().Style(s.Gap(8), s.Padding(6, 0, 0, 0)).Children(func() {
									hxBtn("hx-empty-run", "Run Scan", hxBtnPrimary, a.hxStartScan)
									hxBtn("hx-empty-hist", "Scan History", hxBtnSecondary, func() { a.hxOpenDialog("history") })
								})
							})
							return
						}
						for idx, r := range pageRows {
							rank := idx + 1
							if hx.pageSize > 0 {
								rank = hx.page*hx.pageSize + idx + 1
							}
							rk := r
							rowBG := hxCanvas
							if idx%2 == 1 {
								rowBG = hxRowAlt
							}
							sym := hmaxema.FormatSymbol(hx.market, rk.Ticker)
							isW := a.hxIsRowWatched(rk.Ticker)
							isKb := rank-1 == hx.kbRow
							if isKb {
								rowBG = hxRowHov
							}
							rCol := hxRatingColor(rk.CombinedRating)
							sCol := hxScoreColor(rk.Total)
							eTxt, eCol := "--", hxTextDim
							if rk.EntrySignal {
								eTxt, eCol = "YES", hxGreen
							} else if rk.SellSignal {
								eTxt, eCol = "SELL", hxRed
							} else if rk.State == "ARMED" {
								eTxt, eCol = "ARMED", hxOrange
							}
							rowStyle := ui.Row().Key("hx-grid-row-"+rk.Ticker).Style(s.Width(s.Fill), s.Height(rowH), s.Background(rowBG), s.Hover(s.Background(hxRowHov)), s.BorderWidth(0, 0, 1, 0), s.BorderColor(hxBorder), s.Padding(0, 6), s.Gap(2), s.Align(s.Center), s.Cursor(s.CursorPointer))
							if isKb {
								rowStyle.Style(s.BorderWidth(0, 0, 1, 2), s.BorderColor(hxCyan))
							}
							rowStyle.Children(func() {
								// # Rank + accent bar + WatchList checkbox
								ui.Row().Style(s.Width(50), s.Gap(4), s.Align(s.Center)).Children(func() {
									ui.Box().Style(s.Width(3), s.Height(18), s.Radius(1.5), s.Background(rCol))
									ui.ButtonBase().Key("hx-cb-"+rk.Ticker).Style(s.Width(18), s.Height(18), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
										hxCheckboxBox(isW, hxCyan)
									}).OnClick(func() { a.hxToggleWatch(rk.Ticker) })
									rkCol := hxTextDim
									switch rank {
									case 1:
										rkCol = hxCyan
									case 2:
										rkCol = hxPurple
									case 3:
										rkCol = hxOrange
									}
									ui.Text(strconv.Itoa(rank)).Style(s.FontSize(12), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(rkCol), s.SingleLine(true))
								})
								// Ticker + sentiment dot + bars-ago + copy icon
								ui.Row().Style(s.Width(142), s.Gap(2), s.Align(s.Center)).Children(func() {
									ui.Text(rk.Ticker).Style(s.Grow(1), s.FontSize(13), s.FontWeight(600), s.TextColor(hxGreen), s.SingleLine(true))
									if rk.NewsSentiment != "" || len(rk.NewsItems) > 0 {
										sDot := hxTextDim
										sl := strings.ToLower(rk.NewsSentiment)
										if strings.Contains(sl, "pos") || strings.Contains(sl, "bull") {
											sDot = hxGreen
										} else if strings.Contains(sl, "neg") || strings.Contains(sl, "bear") {
											sDot = hxRed
										}
										ui.ButtonBase().Key("hx-ns-"+rk.Ticker).Tooltip("News & Sentiment").Style(s.Width(14), s.Height(14), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
											ui.Text("●").Style(s.FontSize(10), s.TextColor(sDot))
										}).OnClick(func() {
											hx.selected = rk.Ticker
											a.hxOpenDialog("news")
										})
									}
									if rk.CrossoverBarsAgo != nil {
										ui.Text(fmt.Sprintf("-%d", *rk.CrossoverBarsAgo)).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxTextFnt), s.SingleLine(true))
									} else if rk.BearCrossoverBarsAgo != nil {
										ui.Text(fmt.Sprintf("-%d", *rk.BearCrossoverBarsAgo)).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxTextFnt), s.SingleLine(true))
									}
									// Open directly in full OpenBar chart
									ui.ButtonBase().Key("hx-ob-"+rk.Ticker).Tooltip("Open "+rk.Ticker+" in OpenBar chart").Style(s.Width(22), s.Height(22), s.Radius(4), s.Hover(s.Background(hxCard2BG)), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
										ui.Icon(candleIcon).Style(s.Width(16), s.Height(16), s.TextColor(hxCyan))
									}).OnClick(func() {
										a.hxEnsureMAs()
										a.open(sym, hmaxema.MapTimeframe(hx.timeframe))
										hx.open = false
										a.publishUI()
									})
									ui.ButtonBase().Key("hx-cp-"+rk.Ticker).Tooltip("Copy "+rk.Ticker).Style(s.Width(22), s.Height(22), s.Radius(4), s.Hover(s.Background(hxCard2BG)), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
										ui.Icon(copyIcon).Style(s.Width(15), s.Height(15), s.TextColor(hxTextDim))
									}).OnClick(func() {
										a.copyText(rk.Ticker)
										a.notify("Copied "+rk.Ticker, "")
									})
								})
								hxMeterCell(rk.Total, 100, fmt.Sprintf("%.0f", rk.Total), sCol, 56)
								ui.Box().Style(s.Width(92), s.Height(rowH-8), s.Radius(4), s.Background(rCol.Alpha(0.11)), s.Padding(0, 5), s.Align(s.Center)).Children(func() {
									ui.Text(rk.CombinedRating).Style(s.FontSize(11), s.TextColor(rCol), s.SingleLine(true))
								})
								eTip := hxEntryTooltip(rk)
								eBC := s.Transparent
								if rk.EntrySignal {
									eBC = hxGreen.Alpha(0.45)
									eTxt = "● YES"
								} else if rk.SellSignal {
									eBC = hxRed.Alpha(0.4)
								} else if rk.State == "ARMED" {
									eBC = hxOrange.Alpha(0.4)
								}
								eBox := ui.Box().Style(s.Width(64), s.Height(rowH-8), s.Radius(4), s.Background(eCol.Alpha(0.13)), s.BorderWidth(1), s.BorderColor(eBC), s.Padding(0, 5), s.Align(s.Center))
								if eTip != "" {
									eBox.Tooltip(eTip)
								}
								eBox.Children(func() {
									ui.Text(eTxt).Style(s.FontSize(11), s.FontWeight(600), s.TextColor(eCol), s.SingleLine(true))
								})
								ui.Text(a.hxPrice(rk.Close)).Style(s.Width(78), s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxText), s.SingleLine(true))
								maCol := hxGreen
								if !rk.MABullish {
									maCol = hxRed
								}
								ui.Box().Style(s.Width(88), s.Align(s.Start)).Children(func() {
									hxBadge(hxMAText(rk), maCol)
								})
								if a.hxColVisible("poc") {
									pocTxt, pocCol := "Below", hxRed
									if rk.AbovePOC {
										pocTxt, pocCol = "Above", hxGreen
									}
									ui.Text(pocTxt).Style(s.Width(58), s.FontSize(12), s.TextColor(pocCol), s.SingleLine(true))
								}
								if a.hxColVisible("both") {
									bothTxt, bothCol := "NO", hxTextDim
									if rk.CloseAboveBoth {
										bothTxt, bothCol = "YES", hxGreen
									}
									ui.Text(bothTxt).Style(s.Width(78), s.FontSize(12), s.TextColor(bothCol), s.SingleLine(true))
								}
								if a.hxColVisible("vol") {
									hxMeterCell(rk.VolumeScore, 10, fmt.Sprintf("%.0f", rk.VolumeScore), hxCyan, 58)
								}
								if a.hxColVisible("rs") {
									hxMeterCell(rk.RelStr, 10, fmt.Sprintf("%.0f", rk.RelStr), hxLime, 56)
								}
								if a.hxColVisible("fund") {
									if rk.Fundamentals > 0 {
										hxMeterCell(rk.Fundamentals, 20, fmt.Sprintf("%.0f", rk.Fundamentals), hxOrange, 54)
									} else {
										ui.Text("N/A").Style(s.Width(54), s.FontSize(12), s.TextColor(hxTextFnt), s.SingleLine(true))
									}
								}
								if a.hxColVisible("rsi") {
									rsiTxt, rsiCol := "—", hxTextDim
									if rk.RSIVal != nil {
										rsiTxt = fmt.Sprintf("%.1f", *rk.RSIVal)
										rsiCol = hxOrange
										if *rk.RSIVal >= 40 && *rk.RSIVal <= 70 {
											rsiCol = hxGreen
										}
									}
									ui.Text(rsiTxt).Style(s.Width(72), s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(rsiCol), s.SingleLine(true))
								}
								if a.hxColVisible("pc1m") {
									pcCol, pcArrow := hxRed, "▼ "
									if rk.PC1M >= 0 {
										pcCol, pcArrow = hxGreen, "▲ "
									}
									ui.Box().Style(s.Width(76), s.Align(s.Start)).Children(func() {
										hxBadge(fmt.Sprintf("%s%+.1f%%", pcArrow, rk.PC1M), pcCol)
									})
								}
								if a.hxColVisible("dir") {
									dCol := hxGreen
									if rk.TrendDir != "Bull" {
										dCol = hxRed
									}
									ui.Text(rk.TrendDir).Style(s.Width(50), s.FontSize(12), s.TextColor(dCol), s.SingleLine(true))
								}
								if a.hxColVisible("adx") {
									ui.Text(fmt.Sprintf("%.1f", rk.ADXVal)).Style(s.Width(52), s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxTextDim), s.SingleLine(true))
								}
								if a.hxColVisible("volat") {
									ui.Text(rk.VolatStat).Style(s.Width(78), s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
								}
								if a.hxColVisible("chop") {
									cTxt, cCol := "Trend", hxGreen
									if rk.IsSideways {
										cTxt, cCol = "Chop", hxOrange
									}
									ui.Text(cTxt).Style(s.Width(60), s.FontSize(12), s.TextColor(cCol), s.SingleLine(true))
								}
								if a.hxColVisible("spark") {
									hxSparkline(rk.PxTail, rowH-8)
								}
							}).OnClick(func() { a.hxSelectTicker(rk.Ticker) })
						}
					})
				})
			})
			// ── Pagination bar ──────────────────────────────────────
			if totalRows > 50 {
				ui.Row().Style(s.Width(s.Fill), s.Height(28), s.NoShrink(true), s.Padding(0, 8), s.Gap(8), s.Align(s.Center)).Children(func() {
					ui.Text(fmt.Sprintf("Page %d / %d (%d rows)", hx.page+1, totalPages, totalRows)).Style(s.FontSize(12), s.TextColor(hxTextDim))
					ui.Box().Style(s.Grow(1))
					for _, ps := range []int{50, 100, 200, 500, 0} {
						pv := ps
						lbl := strconv.Itoa(pv)
						if pv == 0 {
							lbl = "All"
						}
						bg, bc, tc := hxCardBG, hxBorder, hxTextDim
						if hx.pageSize == pv {
							bg, bc, tc = hxCyan.Alpha(0.16), hxCyan.Alpha(0.5), hxCyan
						}
						ui.ButtonBase().Key("hx-ps-"+lbl).Style(s.Height(24), s.Padding(0, 7), s.Radius(5), s.Background(bg), s.BorderWidth(1), s.BorderColor(bc), s.Hover(s.Background(hxRowHov)), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
							ui.Text(lbl).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(tc))
						}).OnClick(func() {
							hx.pageSize = pv
							hx.page = 0
							hx.dashRev++
							a.hxSaveUIPrefs()
							a.publishUI()
						})
					}
					ui.ButtonBase().Key("hx-pg-prev").Style(s.Height(24), s.Padding(0, 8), s.Radius(5), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Hover(s.Background(hxRowHov)), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Text("‹ Prev").Style(s.FontSize(11), s.TextColor(hxTextDim))
					}).OnClick(func() {
						if hx.page > 0 {
							hx.page--
							hx.dashRev++
							a.publishUI()
						}
					})
					ui.ButtonBase().Key("hx-pg-next").Style(s.Height(24), s.Padding(0, 8), s.Radius(5), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Hover(s.Background(hxRowHov)), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Text("Next ›").Style(s.FontSize(11), s.TextColor(hxTextDim))
					}).OnClick(func() {
						if hx.page < totalPages-1 {
							hx.page++
							hx.dashRev++
							a.publishUI()
						}
					})
				})
			}
			// ── Floating Bulk WatchList Bar ─────────────────────────
			if len(hx.wlSelected) > 0 {
				ui.Row().Style(s.Width(s.Fill), s.Height(36), s.NoShrink(true), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxCyan.Alpha(0.6)), s.Radius(8), s.Padding(0, 14), s.Gap(10), s.Align(s.Center)).Children(func() {
					ui.Text(fmt.Sprintf("%d stock(s) staged for OpenBar WatchList", len(hx.wlSelected))).Style(s.FontSize(12), s.TextColor(hxCyan), s.Grow(1), s.SingleLine(true))
					hxBtn("hx-bulk-clear", "Clear", hxBtnSecondary, func() {
						clear(hx.wlSelected)
						hx.dashRev++
						hx.detRev++
						a.publishUI()
					})
					hxBtn("hx-bulk-open", "Open WatchList", hxBtnPrimary, a.hxOpenStagedWatchList)
					})
				}
			})
		})
	})
}

func hxFilterChip(key, label string, onClear func()) {
	ui.ButtonBase().Key(key).Style(s.Padding(2, 8), s.Radius(4), s.Background(hxCyan.Alpha(0.14)), s.BorderWidth(1), s.BorderColor(hxCyan.Alpha(0.45)), s.Cursor(s.CursorPointer)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.TextColor(hxCyan), s.SingleLine(true))
	}).OnClick(onClear)
}

func (a *application) hxHistogram() {
	hx := a.hxState()
	buckets := make([]int, 10)
	maxC := 1
	for _, r := range hx.rows {
		i := int(r.Total / 10)
		if i < 0 {
			i = 0
		}
		if i > 9 {
			i = 9
		}
		buckets[i]++
		if buckets[i] > maxC {
			maxC = buckets[i]
		}
	}
	cutIdx := int(hx.minScore / 10)
	if cutIdx < 0 {
		cutIdx = 0
	}
	if cutIdx > 9 {
		cutIdx = 9
	}
	ui.Column().Style(s.Width(390), s.NoShrink(true), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
			ui.Text("SCORE DISTRIBUTION").Style(s.FontSize(10), s.FontWeight(700), s.TextColor(hxTextFnt), s.SingleLine(true))
			hxBadge(fmt.Sprintf("≥ %.0f", hx.minScore), hxCyan)
			ui.Box().Style(s.Grow(1))
			ui.Text("click bar = min score").Style(s.FontSize(11), s.TextColor(hxTextFnt), s.SingleLine(true))
		})
		ui.Box().Style(s.Width(390), s.Height(58)).Draw(func(p *ui.Painter, r ui.Rect) {
			slotW := r.W / 10
			x := r.X + float32(cutIdx)*slotW
			var dash ui.Path
			dash.MoveTo(x, r.Y+2).LineTo(x, r.Y+r.H-16)
			p.StrokePath(dash.Dash(0, 3, 2), 1.2, hxCyan.Alpha(0.8))
		}).Children(func() {
			ui.Row().Style(s.Width(390), s.Height(58), s.Gap(4), s.Align(s.End)).Children(func() {
				for i, cnt := range buckets {
					bi := i
					ratio := float32(cnt) / float32(maxC)
					barH := float32(0)
					if cnt > 0 {
						barH = max(5, ratio*28)
					}
					col := hxBarMuted
					isCut := i == cutIdx
					if isCut {
						col = hxCyan
					} else if cnt > 0 && cnt == maxC {
						col = hxIndigo
					}
					tip := fmt.Sprintf("Score %d–%d: %d stock(s) — click to filter ≥%d", i*10, i*10+9, cnt, i*10)
					ui.ButtonBase().Key(fmt.Sprintf("hx-hb-%d", i)).Tooltip(tip).Style(s.Grow(1), s.Height(58), s.Hover(s.Background(hxCard2BG)), s.Radius(4), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Height(58), s.Justify(s.End), s.Align(s.Center), s.Gap(2)).Children(func() {
							if cnt > 0 {
								ui.Text(strconv.Itoa(cnt)).Style(s.FontSize(10), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(col), s.SingleLine(true))
								ui.Box().Style(s.Width(s.Fill), s.Height(barH), s.Radius(3, 3, 0, 0), s.Background(col))
							} else {
								ui.Box().Style(s.Width(s.Fill), s.Height(2), s.Radius(1), s.Background(hxBorderL.Alpha(0.55)))
							}
							lCol := hxTextFnt
							if isCut {
								lCol = hxCyan
							}
							ui.Text(strconv.Itoa(i*10)).Style(s.FontSize(10), s.FontFeatures("tnum"), s.TextColor(lCol), s.SingleLine(true))
						})
					}).OnClick(func() {
						hx.minScore = float64(bi * 10)
						hx.minScoreSig.Set(hx.minScore)
						hx.sideValRev++
						a.hxBumpData()
						a.publishUI()
					})
				}
			})
		})
	})
}

func hxSparkline(px []float64, h float32) {
	ui.Box().Style(s.Grow(1), s.MinWidth(70), s.Height(h)).Draw(func(p *ui.Painter, r ui.Rect) {
		if len(px) < 2 {
			return
		}
		lo, hi := px[0], px[0]
		for _, v := range px[1:] {
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
		span := hi - lo
		if span <= 0 {
			span = 1
		}
		pts := make([][2]float32, len(px))
		pad := float32(2)
		uw := max(1, r.W-2*pad)
		uh := max(1, r.H-2*pad)
		var area ui.Path
		for i, v := range px {
			x := r.X + pad + (float32(i)/float32(len(px)-1))*uw
			y := r.Y + pad + float32(1-(v-lo)/span)*uh
			if math.IsNaN(float64(y)) {
				y = r.Y + r.H/2
			}
			pts[i] = [2]float32{x, y}
			if i == 0 {
				area.MoveTo(x, y)
			} else {
				area.LineTo(x, y)
			}
		}
		baseY := r.Y + r.H - pad
		area.LineTo(pts[len(pts)-1][0], baseY).LineTo(pts[0][0], baseY).Close()
		col := hxGreen
		if px[len(px)-1] < px[0] {
			col = hxRed
		}
		p.Fill(r, col.Alpha(0.06), 3)
		p.FillPath(&area, col.Alpha(0.16))
		p.StrokePolyline(pts, 1.4, col)
	})
}

func hxMeterCell(val, maxVal float64, label string, col s.Color, w float32) {
	ratio := float32(0)
	if maxVal > 0 {
		ratio = float32(max(0, min(1, val/maxVal)))
	}
	ui.Column().Style(s.Width(w), s.Gap(2), s.Padding(0, 4, 0, 0), s.Justify(s.Center)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(700), s.FontFeatures("tnum"), s.TextColor(col), s.SingleLine(true))
		ui.Row().Style(s.Width(s.Fill), s.Height(3), s.Radius(2), s.Background(hxTrack)).Children(func() {
			if ratio > 0 {
				ui.Box().Style(s.Grow(ratio), s.Height(3), s.Radius(2), s.Background(col))
			}
			if ratio < 1 {
				ui.Box().Style(s.Grow(1 - ratio), s.Height(3))
			}
		})
	})
}

func hxScoreGauge(score float64, size, stroke float32, showSub bool) {
	if math.IsNaN(score) || math.IsInf(score, 0) {
		score = 0
	}
	clamped := max(0, min(100, score))
	col := hxScoreColor(clamped)
	ui.Box().Style(s.Width(size), s.Height(size), s.NoShrink(true)).Draw(func(p *ui.Painter, r ui.Rect) {
		cx := r.X + r.W/2
		cy := r.Y + r.H/2
		rad := min(r.W, r.H)/2 - stroke/2 - 1
		if rad < 4 {
			return
		}
		var track ui.Path
		track.Circle(cx, cy, rad)
		p.StrokePath(&track, stroke, hxTrack)
		const segs = 40
		steps := max(2, int(float64(segs)*clamped/100))
		if clamped > 0 {
			pts := make([][2]float32, 0, steps+1)
			start := -math.Pi / 2
			sweep := (clamped / 100) * 2 * math.Pi
			for i := 0; i <= steps; i++ {
				ang := start + sweep*(float64(i)/float64(steps))
				pts = append(pts, [2]float32{
					cx + float32(math.Cos(ang))*rad,
					cy + float32(math.Sin(ang))*rad,
				})
			}
			p.StrokePolyline(pts, stroke, col)
		}
	}).Children(func() {
		ui.Column().Style(s.Width(size), s.Height(size), s.Align(s.Center), s.Justify(s.Center), s.Gap(0)).Children(func() {
			fs := float32(13)
			if size >= 64 {
				fs = 20
			}
			ui.Text(fmt.Sprintf("%.0f", clamped)).Style(s.FontSize(fs), s.FontWeight(700), s.FontFeatures("tnum"), s.TextColor(col), s.SingleLine(true))
			if showSub {
				ui.Text("/ 100").Style(s.FontSize(10), s.TextColor(hxTextFnt), s.SingleLine(true))
			}
		})
	})
}

func (a *application) hxDetailBody(chart func()) {
	detRev := modelValue(a, func() int { return a.hxState().detRev })
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(8, 10), s.Gap(8)).Children(func() {
		// Header bar (updates dynamically without remounting chart)
		ui.DynamicOn(detRev.Get, func(_ int) {
			hx := a.hxState()
			sym := hmaxema.FormatSymbol(hx.market, hx.selected)
			isW := hx.wlSelected[strings.ToUpper(strings.TrimSpace(hx.selected))] || a.watched(sym)
			ui.Row().Style(s.Width(s.Fill), s.MinHeight(48), s.NoShrink(true), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Radius(8), s.Padding(6, 12), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.ButtonBase().Key("hx-back").Style(s.Width(32), s.Height(32), s.Radius(6), s.Hover(s.Background(hxRowHov)), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Icon(chevronLeftIcon).Style(s.Width(19), s.Height(19), s.TextColor(hxCyan))
				}).OnClick(func() {
					hx.selected = ""
					hx.dashRev++
					hx.rev++
					a.publishUI()
				})
				ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
					ui.Text(hx.selected).Style(s.FontSize(18), s.TextColor(hxText), s.SingleLine(true))
					if hx.detail != nil && hx.detail.Row.Sector != "" {
						ui.Text(hx.detail.Row.Sector).Style(s.FontSize(12), s.TextColor(hxTextFnt), s.SingleLine(true))
					}
				})
				if hx.detail != nil {
					hxBadge(fmt.Sprintf("SCORE %.0f", hx.detail.Row.Total), hxScoreColor(hx.detail.Row.Total))
					hxBadge(hx.detail.Row.CombinedRating, hxRatingColor(hx.detail.Row.CombinedRating))
				}
				wLbl, wVar := "Add to WatchList", hxBtnSecondary
				if isW {
					wLbl, wVar = "✓ In WatchList", hxBtnPrimary
				}
				hxBtn("hx-det-news", "News", hxBtnSecondary, func() { a.hxOpenDialog("news") })
				hxBtn("hx-det-res", "Research", hxBtnSecondary, func() { a.hxOpenDialog("research") })
				hxBtn("hx-det-wl", wLbl, wVar, func() { a.hxToggleWatch(hx.selected) })
			})
		})

		// Body: RESULTS rail | LIVE OpenBar GPU Chart (stays mounted!) + KEY SIGNALS | Breakdown + Reasons
		ui.Row().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Gap(8)).Children(func() {
			// RESULTS rail
			ui.DynamicOn(detRev.Get, func(_ int) {
				hx := a.hxState()
				rows := a.hxFilteredRows()
				ui.Column().Style(s.Width(164), s.Height(s.Fill), s.NoShrink(true), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Radius(10), s.Padding(8, 8), s.Gap(4)).Children(func() {
					hxMicro("RESULTS")
					ui.ScrollView().Key("hx-det-rail").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
							for _, r := range rows {
								tk := r.Ticker
								sel := tk == hx.selected
								bg, bc := s.Transparent, s.Transparent
								if sel {
									bg, bc = hxCyan.Alpha(0.14), hxCyan
								}
								ui.Row().Key("hx-rail-"+tk).Style(s.Width(s.Fill), s.Height(26), s.Padding(0, 6), s.Gap(4), s.Radius(5), s.Background(bg), s.BorderWidth(1), s.BorderColor(bc), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
									ui.Text(tk).Style(s.FontSize(12), s.TextColor(hxText), s.Grow(1), s.SingleLine(true))
									if r.EntrySignal {
										ui.Text("BUY").Style(s.FontSize(11), s.TextColor(hxGreen))
									}
									ui.Text(fmt.Sprintf("%.0f", r.Total)).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxScoreColor(r.Total)))
								}).OnClick(func() { a.hxSelectTicker(tk) })
							}
						})
					})
				})
			})
			// Center: REAL 60fps OpenBar GPU chart (never torn down on detail fetch!) + KEY SIGNALS
			ui.Column().Style(s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.Gap(8)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Radius(10), s.BorderWidth(1), s.BorderColor(hxBorder)).Children(func() {
					chart()
				})
				ui.DynamicOn(detRev.Get, func(_ int) {
					hx := a.hxState()
					ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Radius(8), s.Padding(8, 12), s.Gap(6)).Children(func() {
						hxMicro("KEY SIGNALS")
						if hx.detail == nil {
							ui.Text("Loading…").Style(s.FontSize(12), s.TextColor(hxTextFnt))
							return
						}
						ui.Row().Style(s.Width(s.Fill), s.MinWidth(0), s.Wrap(true), s.Gap(6), s.Align(s.Center)).Children(func() {
							for _, sig := range hx.detail.Signals {
								rc := hxRoleColor(sig.Role)
								ui.Column().Style(s.Grow(1), s.MinWidth(92), s.Padding(6, 9), s.Radius(8), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Gap(2)).Children(func() {
									ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
										ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.NoShrink(true), s.Background(rc))
										ui.Text(sig.Label).Style(s.FontSize(11), s.TextColor(hxTextFnt), s.SingleLine(true))
									})
									ui.Text(sig.Value).Style(s.FontSize(12), s.FontWeight(600), s.FontFeatures("tnum"), s.TextColor(rc), s.SingleLine(true))
								})
							}
						})
					})
				})
			})
			// Right: Score Breakdown + Why This Trade (one scroll view so cards never crush each other)
			ui.DynamicOn(detRev.Get, func(_ int) {
				hx := a.hxState()
				ui.ScrollView().Key("hx-det-rhs").Style(s.Width(292), s.Height(s.Fill), s.NoShrink(true), s.MinHeight(0)).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Padding(1, 2, 4, 0), s.Gap(8)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Radius(10), s.Padding(12, 12), s.Gap(7)).Children(func() {
							if hx.detail == nil {
								hxMicro("SCORE BREAKDOWN")
								if hx.detailErr != "" {
									ui.Text("Could not load details: "+hx.detailErr).Style(s.FontSize(12), s.TextColor(hxRed))
								} else {
									ui.Text("Loading…").Style(s.FontSize(12), s.TextColor(hxTextFnt))
								}
								return
							}
							ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Center)).Children(func() {
								hxScoreGauge(hx.detail.Row.Total, 64, 5.5, true)
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Align(s.Start), s.Gap(4)).Children(func() {
									hxMicro("COMPOSITE SCORE")
									hxBadge(hx.detail.Row.CombinedRating, hxRatingColor(hx.detail.Row.CombinedRating))
									if hx.detail.Row.EntrySignal {
										hxBadge("BUY ENTRY", hxGreen)
									} else if hx.detail.Row.State == "ARMED" {
										hxBadge("ARMED", hxOrange)
									}
								})
							})
							if hx.detail.Row.VPPoc > 0 {
								pocPct := (hx.detail.Row.Close - hx.detail.Row.VPPoc) / hx.detail.Row.VPPoc * 100
								pocCol, pocArrow := hxRed, "▼ "
								if pocPct >= 0 {
									pocCol, pocArrow = hxGreen, "▲ "
								}
								ui.Row().Style(s.Width(s.Fill), s.Padding(6, 9), s.Radius(7), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Gap(6), s.Align(s.Center)).Children(func() {
									ui.Column().Style(s.Grow(1), s.Gap(1)).Children(func() {
										ui.Text("PRICE / POC").Style(s.FontSize(9), s.FontWeight(700), s.TextColor(hxTextFnt), s.SingleLine(true))
										ui.Text(fmt.Sprintf("%s  ·  %s", a.hxPrice(hx.detail.Row.Close), a.hxPrice(hx.detail.Row.VPPoc))).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(hxText), s.SingleLine(true))
									})
									hxBadge(fmt.Sprintf("%s%+.1f%%", pocArrow, pocPct), pocCol)
								})
							}
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(hxBorder))
							for _, cat := range hx.detail.ScoreBreakdown {
								ratio := float32(0)
								if cat.Max > 0 {
									ratio = float32(cat.Score / cat.Max)
								}
								if ratio > 1 {
									ratio = 1
								}
								col := hxRoleColor(cat.Role)
								ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
									ui.Text(cat.Name).Style(s.FontSize(12), s.TextColor(hxTextDim), s.Width(82), s.SingleLine(true))
									ui.Row().Style(s.Grow(1), s.Height(6), s.Radius(3), s.Background(hxTrack)).Children(func() {
										if ratio > 0 {
											ui.Box().Style(s.Grow(ratio), s.Height(6), s.Radius(3), s.Background(col))
										}
										if ratio < 1 {
											ui.Box().Style(s.Grow(1 - ratio), s.Height(6))
										}
									})
									ui.Text(fmt.Sprintf("%.0f/%.0f", cat.Score, cat.Max)).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(col), s.Width(42), s.SingleLine(true))
								})
							}
						})
						ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Radius(10), s.Padding(12, 12), s.Gap(6)).Children(func() {
							hxMicro("WHY THIS TRADE")
							if hx.detail != nil {
								strengths, risks := hxSplitReasons(hx.detail.Reasons)
								if len(strengths) > 0 {
									ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10), s.Radius(8), s.Background(hxGreen.Alpha(0.08)), s.BorderWidth(1), s.BorderColor(hxGreen.Alpha(0.28)), s.Gap(4)).Children(func() {
										ui.Text("STRENGTHS").Style(s.FontSize(10), s.FontWeight(700), s.TextColor(hxGreen), s.SingleLine(true))
										for _, rsn := range strengths {
											ui.Text("✓  "+rsn).Style(s.FontSize(12), s.TextColor(hxTextDim))
										}
									})
								}
								if len(risks) > 0 {
									ui.Column().Style(s.Width(s.Fill), s.Padding(8, 10), s.Radius(8), s.Background(hxOrange.Alpha(0.09)), s.BorderWidth(1), s.BorderColor(hxOrange.Alpha(0.32)), s.Gap(4)).Children(func() {
										ui.Text("RISKS").Style(s.FontSize(10), s.FontWeight(700), s.TextColor(hxOrange), s.SingleLine(true))
										for _, rsn := range risks {
											ui.Text("⚠  "+rsn).Style(s.FontSize(12), s.TextColor(hxOrange))
										}
									})
								}
							}
							// India-only Intelligence cards (hidden in US mode)
							if hx.market == "IN" {
								a.hxIndiaCards()
							}
						})
					})
				})
			})
		})
	})
}

func (a *application) hxTopPicksDrawer() {
	picksRev := modelValue(a, func() int { return a.hxState().picksRev })
	ui.DynamicOn(picksRev.Get, func(_ int) {
		hx := a.hxState()
		allRows := a.hxFilteredRows()
		rows := append([]hmaxema.ResultRow(nil), allRows...)
		sort.SliceStable(rows, func(i, j int) bool { return rows[i].Total > rows[j].Total })
		if len(rows) > 5 {
			rows = rows[:5]
		}
		bar := ui.Current().TitleBar()
		ui.Column().Style(s.Width(264), s.Height(s.Fill), s.NoShrink(true), s.Background(hxPanelBG), s.BorderWidth(0, 0, 0, 1), s.BorderColor(hxBorder), s.Padding(12, 10), s.Gap(8)).Children(func() {
			ui.Box().Style(s.Height(func() float32 {
				if r := bar.Get().Right; r > 0 {
					return max(0, bar.Get().Height-4)
				}
				return 0
			}), s.NoShrink(true))
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
				hxMicro("TOP 5 SETUPS")
				if len(allRows) > 0 {
					hxBadge(fmt.Sprintf("of %d", len(allRows)), hxPurple)
				}
				ui.Box().Style(s.Grow(1))
				hxTopIcon("hx-close-picks", clearIcon, hxTextDim, "Hide Top 5 Setups", func() {
					hx.topPicks = false
					hx.picksRev++
					hx.rev++
					a.publishUI()
				})
			})
			if len(rows) == 0 {
				ui.Column().Style(s.Width(s.Fill), s.Padding(16, 12), s.Radius(10), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Align(s.Center), s.Gap(4)).Children(func() {
					ui.Text("No setups yet").Style(s.FontSize(12), s.FontWeight(600), s.TextColor(hxTextDim))
					ui.Text("Run a scan to populate top 5.").Style(s.FontSize(11), s.TextColor(hxTextFnt))
				})
				return
			}
			ui.ScrollView().Key("hx-tp-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Padding(1, 2, 4, 1), s.Gap(8)).Children(func() {
					for i, r := range rows {
						tk := r.Ticker
						pcCol, pcArrow := hxRed, "▼ "
						if r.PC1M >= 0 {
							pcCol, pcArrow = hxGreen, "▲ "
						}
						cardBG, cardBC, rankCol := hxCard2BG, hxBorderL, hxTextFnt
						if i == 0 {
							cardBG, cardBC, rankCol = hxCyan.Alpha(0.10), hxCyan.Alpha(0.45), hxCyan
						}
						ui.Column().Key("hx-tp-"+tk).Style(s.Width(s.Fill), s.Padding(9, 10), s.Radius(12), s.Background(cardBG), s.Hover(s.Background(hxRowHov)), s.BorderWidth(1), s.BorderColor(cardBC), s.Gap(6), s.Cursor(s.CursorPointer)).Children(func() {
							ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
								ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(3)).Children(func() {
									ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
										ui.Text(fmt.Sprintf("#%d", i+1)).Style(s.FontSize(10), s.FontWeight(700), s.FontFeatures("tnum"), s.TextColor(rankCol), s.SingleLine(true))
										ui.Text(tk).Style(s.FontSize(12), s.FontWeight(700), s.TextColor(hxText), s.SingleLine(true))
									})
									ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
										ui.Text(a.hxPrice(r.Close)).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(hxTextDim), s.SingleLine(true))
										ui.Text(fmt.Sprintf("%s%+.1f%%", pcArrow, r.PC1M)).Style(s.FontSize(11), s.FontFeatures("tnum"), s.TextColor(pcCol), s.SingleLine(true))
									})
									ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
										hxBadge(r.CombinedRating, hxRatingColor(r.CombinedRating))
										if r.EntrySignal {
											hxBadge("ENTRY", hxGreen)
										} else if r.State == "ARMED" {
											hxBadge("ARMED", hxOrange)
										}
									})
								})
								hxScoreGauge(r.Total, 40, 3.5, false)
							})
							if len(r.PxTail) >= 2 {
								hxSparkline(r.PxTail, 20)
							}
						}).OnClick(func() { a.hxSelectTicker(tk) })
					}
				})
			})
		})
	})
}

func (a *application) hxStatusBar() {
	statusRev := modelValue(a, func() int { return a.hxState().statusRev })
	ui.DynamicOn(statusRev.Get, func(_ int) {
		hx := a.hxState()
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true)).Children(func() {
			if hx.logOpen {
				ui.Column().Style(s.Width(s.Fill), s.Height(128), s.Background(hxRailBG), s.BorderWidth(1, 0, 0, 0), s.BorderColor(hxBorder)).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Height(22), s.Padding(0, 12), s.Align(s.Center), s.BorderWidth(0, 0, 1, 0), s.BorderColor(hxBorder)).Children(func() {
						hxMicro("ACTIVITY LOG")
						ui.Box().Style(s.Grow(1))
						hxBtn("hx-log-clear", "Clear", hxBtnGhost, func() {
							hx.logCleared += len(hx.logs)
							hx.logs = nil
							a.hxBumpStatus()
							a.publishUI()
						})
					})
					ui.ScrollView().Key("hx-log-scroll").Style(s.Grow(1), s.Width(s.Fill), s.Padding(4, 12)).Children(func() {
						ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
							for _, line := range hx.logs {
								lCol := hxTextDim
								ll := strings.ToLower(line)
								switch {
								case strings.Contains(ll, "error") || strings.Contains(ll, "fail"):
									lCol = hxRed
								case strings.Contains(ll, "warn") || strings.Contains(ll, "stop"):
									lCol = hxOrange
								case strings.Contains(ll, "complete") || strings.Contains(ll, "done"):
									lCol = hxGreen
								}
								ui.Text(line).Style(s.FontSize(12), s.TextColor(lCol))
							}
						})
					})
				})
			}
			ui.Row().Style(s.Width(s.Fill), s.Height(26), s.Background(hxRailBG), s.BorderWidth(1, 0, 0, 0), s.BorderColor(hxBorder), s.Padding(0, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
				dot := hxGreen
				if hx.running {
					dot = hxOrange
				}
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dot))
				ui.Text("Status: "+hx.statusMsg).Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
				ui.Box().Style(s.Grow(1))
				ui.ButtonBase().Key("hx-log-btn").Style(s.Height(22), s.Padding(0, 6), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
						ui.Icon(layersIcon).Style(s.Width(14), s.Height(14), s.TextColor(hxTextDim))
						ui.Text("Activity Log").Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
					})
				}).OnClick(func() {
					hx.logOpen = !hx.logOpen
					a.hxBumpStatus()
					a.publishUI()
				})
			})
		})
	})
}

func hxMicro(text string) {
	ui.Text(text).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(hxTextFnt), s.SingleLine(true))
}

func hxMicroGap(text string) {
	ui.Box().Style(s.Height(4))
	hxMicro(text)
}

func hxRailBtn(key string, icon *ui.SVG, col s.Color, tip string, fn func()) {
	ui.ButtonBase().Key(key).Tooltip(tip).Style(s.Width(38), s.Height(38), s.Radius(8), s.Align(s.Center), s.Justify(s.Center), s.Hover(s.Background(hxCard2BG)), s.Cursor(s.CursorPointer)).Children(func() {
		ui.Icon(icon).Style(s.Width(20), s.Height(20), s.TextColor(col))
	}).OnClick(fn)
}

func hxTop3Indices(m *hmaxema.MarketResponse) []hmaxema.IndexQuote {
	if m == nil || !m.Available {
		return nil
	}
	out := make([]hmaxema.IndexQuote, 0, 3)
	out = append(out, hmaxema.IndexQuote{
		Symbol: m.Symbol,
		Label:  m.Label,
		Level:  m.Level,
		Change: m.Change,
		Pct:    m.Pct,
	})
	for _, q := range m.Quotes {
		if len(out) >= 3 {
			break
		}
		out = append(out, q)
	}
	return out
}

func hxIndexGroup(badge string, active bool, quotes []hmaxema.IndexQuote) {
	ui.Row().Style(s.Wrap(true), s.Gap(8), s.Align(s.Center)).Children(func() {
		col, bc := hxTextDim, hxBorder
		if active {
			col, bc = hxGreen, hxGreen.Alpha(0.55)
		}
		ui.Box().Style(s.Padding(2, 6), s.Radius(4), s.Background(col.Alpha(0.14)), s.BorderWidth(1), s.BorderColor(bc)).Children(func() {
			ui.Text(badge).Style(s.FontSize(11), s.FontWeight(700), s.TextColor(col), s.SingleLine(true))
		})
		for _, q := range quotes {
			hxIndexChip(q.Label, q.Level, q.Pct)
		}
	})
}

func hxIndexChip(label string, level, pct float64) {
	col, arrow := hxRed, "▼ "
	if pct >= 0 {
		col, arrow = hxGreen, "▲ "
	}
	ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.TextColor(hxTextFnt), s.SingleLine(true))
		ui.Text(fmt.Sprintf("%.1f", level)).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxText), s.SingleLine(true))
		ui.Text(fmt.Sprintf("%s%+.2f%%", arrow, pct)).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(col), s.SingleLine(true))
	})
}

func (a *application) hxIndiaCards() {
	hx := a.hxState()
	if hx.indiaInst == nil && hx.indiaPeers == nil && hx.indiaQtr == nil {
		return
	}
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(4, 0), s.Background(hxBorder))
	if hx.indiaInst != nil {
		hxMicro("INSTITUTIONAL POSITIONING")
		if hx.indiaInst.PromoterHolding != nil {
			hxKVRow("Promoters", fmt.Sprintf("%.2f%%", *hx.indiaInst.PromoterHolding), hxCyan)
		}
		if hx.indiaInst.FIIFlow != nil {
			hxFlowMap("FII", hx.indiaInst.FIIFlow)
		}
		if hx.indiaInst.DIIFlow != nil {
			hxFlowMap("DII", hx.indiaInst.DIIFlow)
		}
	}
	if hx.indiaPeers != nil && len(hx.indiaPeers.Peers) > 0 {
		hxMicroGap("SECTOR PEERS")
		for i, p := range hx.indiaPeers.Peers {
			if i >= 6 {
				break
			}
			nm, _ := p["name"].(string)
			if nm == "" {
				nm, _ = p["symbol"].(string)
			}
			pe := ""
			if v, ok := p["pe"].(float64); ok && v > 0 {
				pe = fmt.Sprintf("P/E %.1f", v)
			}
			if v, ok := p["price"].(float64); ok && v > 0 {
				if pe != "" {
					pe = fmt.Sprintf("₹%.0f · %s", v, pe)
				} else {
					pe = fmt.Sprintf("₹%.0f", v)
				}
			}
			hxKVRow(nm, pe, hxTextDim)
		}
	}
	if hx.indiaQtr != nil && hx.indiaQtr.Quarterly != nil {
		hxMicroGap("QUARTERLY FINANCIALS")
		switch qv := hx.indiaQtr.Quarterly.(type) {
		case map[string]any:
			keys := make([]string, 0, len(qv))
			for k := range qv {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for i, k := range keys {
				if i >= 8 {
					break
				}
				hxKVRow(k, fmt.Sprint(qv[k]), hxTextDim)
			}
		case []any:
			for i, row := range qv {
				if i >= 4 {
					break
				}
				if rm, ok := row.(map[string]any); ok {
					lbl, _ := rm["date"].(string)
					if lbl == "" {
						lbl, _ = rm["period"].(string)
					}
					val := ""
					for _, vk := range []string{"netProfitLoss", "totalIncome", "profitBeforeTax", "eps"} {
						if vv, exists := rm[vk]; exists && vv != nil {
							val = fmt.Sprintf("%s %v", vk, vv)
							break
						}
					}
					hxKVRow(lbl, val, hxTextDim)
				}
			}
		default:
			ui.Text(fmt.Sprint(qv)).Style(s.FontSize(11), s.TextColor(hxTextFnt))
		}
	}
}

func hxKVRow(k, v string, col s.Color) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
		ui.Text(k).Style(s.Grow(1), s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
		if v != "" {
			ui.Text(v).Style(s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(col), s.SingleLine(true))
		}
	})
}

func hxFlowMap(prefix string, m map[string]any) {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	col := hxTextDim
	for _, k := range keys {
		if f, ok := m[k].(float64); ok {
			parts = append(parts, fmt.Sprintf("%s %+.1f%%", k, f))
			if k == "1w" || k == "5d" || len(parts) == 1 {
				if f >= 0 {
					col = hxGreen
				} else {
					col = hxRed
				}
			}
		}
	}
	if len(parts) > 0 {
		hxKVRow(prefix+" Flow", strings.Join(parts, " · "), col)
	}
}

func hxKPIPill(key, lbl, val, sub string, ratio float64, col s.Color, hasData, active bool, tip string, onClick func()) {
	if !hasData {
		val = "—"
		ratio = 0
	}
	bar := float32(max(0, min(1, ratio)))
	bc := hxBorderL
	bg := hxCard2BG
	if active {
		bc = col
		bg = col.Alpha(0.16)
	}
	ui.ButtonBase().Key(key).Tooltip(tip).Style(s.Width(114), s.Padding(8, 11), s.Radius(12), s.Background(bg), s.BorderWidth(1), s.BorderColor(bc), s.Hover(s.BorderColor(col)), s.Cursor(s.CursorPointer)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				ui.Box().Style(s.Width(16), s.Height(16), s.Radius(8), s.Background(col.Alpha(0.18)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
					ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(col))
				})
				ui.Text(lbl).Style(s.FontSize(10), s.FontWeight(700), s.TextColor(hxTextDim), s.SingleLine(true))
			})
			ui.Text(val).Style(s.FontSize(20), s.FontWeight(700), s.FontFeatures("tnum"), s.TextColor(hxText), s.SingleLine(true))
			ui.Text(sub).Style(s.FontSize(10), s.TextColor(hxTextFnt), s.SingleLine(true))
			ui.Row().Style(s.Width(s.Fill), s.Height(3), s.Radius(2), s.Background(hxTrack)).Children(func() {
				if bar > 0 {
					ui.Box().Style(s.Grow(bar), s.Height(3), s.Radius(2), s.Background(col))
				}
				if bar < 1 {
					ui.Box().Style(s.Grow(1 - bar), s.Height(3))
				}
			})
		})
	}).OnClick(onClick)
}

func hxCheckboxBox(on bool, col s.Color) {
	bg, bc := s.Transparent, hxTextFnt
	if on {
		bg, bc = col.Alpha(0.22), col
	}
	ui.Box().Style(s.Width(16), s.Height(16), s.NoShrink(true), s.Radius(4), s.Background(bg), s.BorderWidth(1.5), s.BorderColor(bc), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		if on {
			ui.Icon(checkIcon).Style(s.Width(12), s.Height(12), s.TextColor(col))
		}
	})
}

func hxCheck(key, label string, on bool, fn func()) {
	ui.ButtonBase().Key(key).Style(s.Gap(6), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
		ui.Row().Style(s.Gap(7), s.Align(s.Center)).Children(func() {
			hxCheckboxBox(on, hxGreen)
			ui.Text(label).Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
		})
	}).OnClick(fn)
}

func hxHdr(a *application, label, sortKey string, w float32) {
	hx := a.hxState()
	col := hxCyan
	arrow := " ▲▼"
	if sortKey != "" && hx.sortCol == sortKey {
		col = hxGreen
		if hx.sortDesc {
			arrow = " ▼"
		} else {
			arrow = " ▲"
		}
	}
	if sortKey == "" {
		arrow = ""
	}
	ui.ButtonBase().Key("hx-hdr-"+label).Style(s.Width(w), s.Height(30), s.Radius(4), s.Hover(s.Background(hxRowHov)), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
		ui.Text(label+arrow).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(col), s.SingleLine(true))
	}).OnClick(func() {
		if sortKey != "" {
			a.hxSortBy(sortKey)
		}
	})
}
