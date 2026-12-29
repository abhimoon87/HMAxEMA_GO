package main

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"candle/internal/hmaxema"
)

// hmaxemaDialogData holds transient dialog state for all Phase 3 workflows.
type hmaxemaDialogData struct {
	active string // "" | "settings" | "history" | "import" | "news" | "research" | "palette"
	rev    int

	// Settings (dynamic from /api/settings/schema)
	schema      *hmaxema.SettingsSchemaResponse
	settings    map[string]any
	settingSigs map[string]*ui.Signal[string]
	settingTab  string // "all" | "cache" | "audit" | "backtest"
	savingSet   bool

	// Cache
	cache     *hmaxema.CacheStatusResponse
	cacheBusy bool

	// Audit
	audit     map[string]any
	auditBusy bool

	// Backtest
	btStatus *hmaxema.BacktestStatusResponse
	btPoll   atomic.Bool

	// Scan history
	scans       []map[string]any
	historyBusy bool

	// WatchList import
	importSig  *ui.Signal[string]
	importBusy bool

	// News & Article
	newsTicker  string
	newsItems   []hmaxema.NewsItem
	newsBusy    bool
	articleURL  string
	articleText string
	articleBusy bool

	// Exa Research
	resTicker string
	resItems  []map[string]any
	resBusy   bool

	// Command Palette (Ctrl+K)
	palSig *ui.Signal[string]
	palQ   string
}

func (a *application) hxDlg() *hmaxemaDialogData {
	hx := a.hxState()
	if hx.dlg == nil {
		hx.dlg = &hmaxemaDialogData{
			settingTab:  "all",
			settingSigs: make(map[string]*ui.Signal[string]),
			importSig:   ui.NewSignal(""),
			palSig:      ui.NewSignal(""),
		}
	}
	return hx.dlg
}

func (a *application) hxOpenDialog(kind string) {
	d := a.hxDlg()
	d.active = kind
	d.rev++
	hx := a.hxState()
	switch kind {
	case "settings":
		a.hxLoadSettings()
		a.hxLoadCache()
	case "history":
		a.hxLoadHistory()
	case "news":
		if hx.selected != "" {
			a.hxLoadNews(hx.selected)
		}
	case "research":
		if hx.selected != "" {
			a.hxLoadResearch(hx.selected)
		}
	case "palette":
		d.palQ = ""
		d.palSig.Set("")
	}
	a.publishUI()
}

func (a *application) hxCloseDialog() {
	d := a.hxDlg()
	if d.active == "" {
		return
	}
	d.active = ""
	d.rev++
	a.publishUI()
}

func (a *application) hxLoadSettings() {
	d := a.hxDlg()
	hx := a.hxState()
	a.spawn(func() {
		ctx := context.Background()
		sc, scErr := hx.client.SettingsSchema(ctx)
		st, stErr := hx.client.GetSettings(ctx)
		a.post(func() {
			if scErr == nil {
				d.schema = &sc
			}
			if stErr == nil {
				d.settings = st
				for k, v := range st {
					txt := hxSettingStr(v)
					if sig, ok := d.settingSigs[k]; ok {
						sig.Set(txt)
					} else {
						d.settingSigs[k] = ui.NewSignal(txt)
					}
				}
			}
			d.rev++
			a.publishUI()
		})
	})
}

func (a *application) hxSaveSettings() {
	d := a.hxDlg()
	if d.settings == nil || d.savingSet {
		return
	}
	updates := make(map[string]any, len(d.settings))
	for k, orig := range d.settings {
		if sig, ok := d.settingSigs[k]; ok {
			raw := strings.TrimSpace(sig.Peek())
			switch orig.(type) {
			case float64:
				if f, err := strconv.ParseFloat(raw, 64); err == nil {
					updates[k] = f
				}
			case bool:
				updates[k] = strings.EqualFold(raw, "true") || raw == "1"
			default:
				updates[k] = raw
			}
		} else {
			updates[k] = orig
		}
	}
	d.savingSet = true
	d.rev++
	a.publishUI()
	hx := a.hxState()
	a.spawn(func() {
		saved, err := hx.client.SaveSettings(context.Background(), updates)
		a.post(func() {
			d.savingSet = false
			if err != nil {
				d.rev++
				a.hxToast("Settings save failed: "+err.Error(), "error")
			} else {
				d.settings = saved
				a.hxLoadUIPrefs(saved)
				hx.masEnsured = false // regenerate hmaxema_mas.pine with updated MA settings
				hx.settingsPage = false
				a.hxBumpSide()
				a.hxBumpData()
				d.rev++
				a.hxToast("Settings saved", "success")
			}
		})
	})
}

func (a *application) hxLoadCache() {
	d := a.hxDlg()
	hx := a.hxState()
	a.spawn(func() {
		cs, err := hx.client.CacheStatus(context.Background())
		a.post(func() {
			if err == nil {
				d.cache = &cs
			}
			d.rev++
			a.publishUI()
		})
	})
}

func (a *application) hxClearCache(kind string) {
	d := a.hxDlg()
	if d.cacheBusy {
		return
	}
	d.cacheBusy = true
	d.rev++
	a.publishUI()
	hx := a.hxState()
	a.spawn(func() {
		err := hx.client.CacheClear(context.Background(), kind)
		cs, csErr := hx.client.CacheStatus(context.Background())
		a.post(func() {
			d.cacheBusy = false
			if err != nil {
				a.notify("Cache clear failed: "+err.Error(), "")
			} else {
				a.notify("Cleared "+kind+" cache", "")
			}
			if csErr == nil {
				d.cache = &cs
			}
			d.rev++
			a.publishUI()
		})
	})
}

func (a *application) hxRunAudit() {
	d := a.hxDlg()
	if d.auditBusy {
		return
	}
	d.auditBusy = true
	d.rev++
	a.publishUI()
	hx := a.hxState()
	a.spawn(func() {
		res, err := hx.client.AuditRun(context.Background(), "3y")
		a.post(func() {
			d.auditBusy = false
			if err != nil {
				a.notify("Audit failed: "+err.Error(), "")
			} else {
				d.audit = res.Audit
				a.notify("Stale-member audit complete", "")
			}
			d.rev++
			a.publishUI()
		})
	})
}

func (a *application) hxApplyAudit() {
	d := a.hxDlg()
	if d.audit == nil || d.auditBusy {
		return
	}
	d.auditBusy = true
	d.rev++
	a.publishUI()
	hx := a.hxState()
	a.spawn(func() {
		_, err := hx.client.AuditApply(context.Background(), false)
		a.post(func() {
			d.auditBusy = false
			if err != nil {
				a.notify("Audit apply failed: "+err.Error(), "")
			} else {
				a.notify("Audit fixes applied", "")
			}
			d.rev++
			a.publishUI()
		})
	})
}

func (a *application) hxRunBacktest(strategy string) {
	d := a.hxDlg()
	hx := a.hxState()
	a.spawn(func() {
		if err := hx.client.StartBacktest(context.Background(), strategy); err != nil {
			a.post(func() {
				a.notify("Backtest failed: "+err.Error(), "")
			})
			return
		}
		a.post(func() {
			d.btStatus = &hmaxema.BacktestStatusResponse{Running: true, Message: "Running backtest…"}
			d.rev++
			a.publishUI()
		})
		if !d.btPoll.CompareAndSwap(false, true) {
			return
		}
		defer d.btPoll.Store(false)
		for {
			st, err := hx.client.BacktestStatus(context.Background())
			if err != nil {
				return
			}
			a.post(func() {
				d.btStatus = &st
				d.rev++
				a.publishUI()
				if !st.Running && st.Message != "" {
					a.notify(st.Message, "")
				}
			})
			if !st.Running {
				return
			}
			time.Sleep(1 * time.Second)
		}
	})
}

func (a *application) hxLoadHistory() {
	d := a.hxDlg()
	d.historyBusy = true
	d.rev++
	a.publishUI()
	hx := a.hxState()
	a.spawn(func() {
		res, err := hx.client.Scans(context.Background(), "", 40)
		a.post(func() {
			d.historyBusy = false
			if err != nil {
				a.notify("History load failed: "+err.Error(), "")
			} else {
				d.scans = res.Scans
			}
			d.rev++
			a.publishUI()
		})
	})
}

func (a *application) hxLoadScanByID(scanID int, mkt string) {
	hx := a.hxState()
	a.spawn(func() {
		res, err := hx.client.ResultsForScan(context.Background(), scanID, mkt)
		a.post(func() {
			if err != nil {
				a.notify("Scan load failed: "+err.Error(), "")
				return
			}
			if mkt != "" {
				hx.market = mkt
			}
			hx.rows = res.Rows
			hx.selected = ""
			hx.detail = nil
			hx.page = 0
			hx.statusMsg = fmt.Sprintf("Loaded scan #%d · %d results", scanID, len(res.Rows))
			a.hxBumpSide()
			a.hxBumpData()
			a.hxBumpStatus()
			a.hxCloseDialog()
			a.notify(hx.statusMsg, "")
		})
	})
}

func (a *application) hxImportWatchlist() {
	d := a.hxDlg()
	text := strings.TrimSpace(d.importSig.Peek())
	if text == "" || d.importBusy {
		return
	}
	d.importBusy = true
	d.rev++
	a.publishUI()
	hx := a.hxState()
	a.spawn(func() {
		res, err := hx.client.WatchlistImport(context.Background(), text, 1000)
		a.post(func() {
			d.importBusy = false
			if err != nil {
				a.notify("Import failed: "+err.Error(), "")
				d.rev++
				a.publishUI()
				return
			}
			added := 0
			for _, tk := range res.Tickers {
				sym := hmaxema.FormatSymbol(hx.market, tk)
				if !a.watched(sym) {
					a.watch(sym)
					added++
				}
			}
			d.importSig.Set("")
			a.hxBumpData()
			a.hxCloseDialog()
			a.notify(fmt.Sprintf("Imported %d new ticker(s) (%d parsed)", added, res.Count), "")
		})
	})
}

func (a *application) hxLoadNews(ticker string) {
	d := a.hxDlg()
	d.newsTicker = ticker
	d.newsItems = nil
	d.articleURL = ""
	d.articleText = ""
	d.newsBusy = true
	d.rev++
	a.publishUI()
	hx := a.hxState()
	a.spawn(func() {
		res, err := hx.client.News(context.Background(), ticker)
		a.post(func() {
			d.newsBusy = false
			if err != nil {
				a.notify("News load failed: "+err.Error(), "")
			} else {
				d.newsItems = res.Items
			}
			d.rev++
			a.publishUI()
		})
	})
}

func (a *application) hxLoadArticle(rawURL string) {
	if rawURL == "" {
		return
	}
	d := a.hxDlg()
	d.articleURL = rawURL
	d.articleText = ""
	d.articleBusy = true
	d.rev++
	a.publishUI()
	hx := a.hxState()
	a.spawn(func() {
		res, err := hx.client.Article(context.Background(), rawURL)
		a.post(func() {
			d.articleBusy = false
			if err != nil {
				d.articleText = "Could not fetch article: " + err.Error()
			} else {
				d.articleText = res.Text
			}
			d.rev++
			a.publishUI()
		})
	})
}

func (a *application) hxLoadResearch(ticker string) {
	d := a.hxDlg()
	d.resTicker = ticker
	d.resItems = nil
	d.resBusy = true
	d.rev++
	a.publishUI()
	hx := a.hxState()
	a.spawn(func() {
		res, err := hx.client.Research(context.Background(), ticker)
		a.post(func() {
			d.resBusy = false
			if err != nil {
				a.notify("Research failed: "+err.Error(), "")
			} else {
				d.resItems = res.Results
			}
			d.rev++
			a.publishUI()
		})
	})
}

func hxSettingStr(v any) string {
	switch x := v.(type) {
	case bool:
		if x {
			return "true"
		}
		return "false"
	case float64:
		if x == float64(int64(x)) {
			return strconv.FormatInt(int64(x), 10)
		}
		return strconv.FormatFloat(x, 'f', -1, 64)
	case string:
		return x
	default:
		if v == nil {
			return ""
		}
		return fmt.Sprint(v)
	}
}

// ── Modal overlay rendered inside hmaxemaWorkspace ───────────────────

func (a *application) hxDialogHost() {
	dlgKey := modelValue(a, func() string { return a.hxDlg().active })
	dlgRev := modelValue(a, func() int { return a.hxDlg().rev })
	ui.DynamicOn(dlgKey.Get, func(kind string) {
		if kind == "" {
			return
		}
		openSig := ui.NewSignal(true)
		ui.Watch(openSig.Get, func(v, was bool) {
			if was && !v {
				a.hxCloseDialog()
			}
		})
		ui.DialogBase(openSig, func(backdrop, panel ui.Element) {
			backdrop.Style(s.Background(s.RGBA(0, 0, 0, 0.62)))
			w, h := float32(760), float32(560)
			if kind == "palette" {
				w, h = 560, 420
			} else if kind == "import" {
				w, h = 500, 320
			}
			panel.Style(s.Width(w), s.Height(h), s.Background(hxPanelBG), s.BorderWidth(1), s.BorderColor(hxBorderL), s.Radius(10))
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(14, 16), s.Gap(10)).Children(func() {
				if kind == "palette" {
					a.hxPaletteBody(dlgRev)
					return
				}
				ui.DynamicOn(dlgRev.Get, func(_ int) {
					switch kind {
					case "settings":
						a.hxSettingsDialogBody()
					case "history":
						a.hxHistoryDialogBody()
					case "import":
						a.hxImportDialogBody()
					case "news":
						a.hxNewsDialogBody()
					case "research":
						a.hxResearchDialogBody()
					}
				})
			})
		})
	})
}

func (a *application) hxDlgHeader(title string) {
	ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Text(title).Style(s.FontSize(15), s.TextColor(hxText), s.Grow(1), s.SingleLine(true))
		hxTopIcon("hx-dlg-x", clearIcon, hxTextDim, "Close (Esc)", a.hxCloseDialog)
	})
	ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(hxBorder))
}

func (a *application) hxSettingsDialogBody() {
	d := a.hxDlg()
	a.hxDlgHeader("Settings, Cache, Audit & Backtest")
	ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		for _, t := range []struct{ key, lbl string }{
			{"all", "All Settings"},
			{"cache", "Cache"},
			{"audit", "Stale Audit"},
			{"backtest", "Backtest"},
		} {
			tk, tl := t.key, t.lbl
			bg, tc := hxCardBG, hxTextDim
			if d.settingTab == tk {
				bg, tc = hxGreen.Alpha(0.16), hxGreen
			}
			ui.ButtonBase().Key("hx-set-tab-"+tk).Style(s.Padding(5, 12), s.Radius(6), s.Background(bg), s.BorderWidth(1), s.BorderColor(hxBorder), s.Cursor(s.CursorPointer)).Children(func() {
				ui.Text(tl).Style(s.FontSize(12), s.TextColor(tc), s.SingleLine(true))
			}).OnClick(func() {
				d.settingTab = tk
				if tk == "cache" {
					a.hxLoadCache()
				}
				d.rev++
				a.publishUI()
			})
		}
		ui.Box().Style(s.Grow(1))
		if d.settingTab == "all" {
			ui.ButtonBase().Key("hx-set-reset").Style(s.Padding(5, 10), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Cursor(s.CursorPointer)).Children(func() {
				ui.Text("Restore Defaults").Style(s.FontSize(12), s.TextColor(hxOrange), s.SingleLine(true))
			}).OnClick(func() {
				if d.schema == nil {
					return
				}
				if d.settings == nil {
					d.settings = make(map[string]any, len(d.schema.Defaults))
				}
				for k, v := range d.schema.Defaults {
					txt := hxSettingStr(v)
					if sig, ok := d.settingSigs[k]; ok {
						sig.Set(txt)
					} else {
						d.settingSigs[k] = ui.NewSignal(txt)
					}
					d.settings[k] = v
				}
				d.rev++
				a.hxToast("Defaults restored — click Save Settings to persist", "warning")
			})
			lbl := "Save Settings (Ctrl+S)"
			if d.savingSet {
				lbl = "Saving…"
			}
			ui.ButtonBase().Key("hx-set-save").Style(s.Padding(5, 14), s.Radius(6), s.Background(hxGreen), s.Cursor(s.CursorPointer)).Children(func() {
				ui.Text(lbl).Style(s.FontSize(12), s.TextColor(hxOnGreen), s.SingleLine(true))
			}).OnClick(a.hxSaveSettings)
		}
	})

	ui.ScrollView().Key("hx-set-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
			switch d.settingTab {
			case "cache":
				a.hxCacheCards()
			case "audit":
				a.hxAuditTab()
			case "backtest":
				a.hxBacktestTab()
			default:
				a.hxSettingsFields()
			}
		})
	})
}

func hxSettingSection(key string) string {
	switch {
	case strings.Contains(key, "ma_type") || strings.Contains(key, "ma_len") || strings.Contains(key, "crossover"):
		return "Moving Averages & Crossover"
	case strings.HasPrefix(key, "ml_"):
		return "Market Lens Pre-Filters"
	case strings.HasPrefix(key, "use_"):
		return "Data Providers"
	case strings.Contains(key, "openbar") || strings.Contains(key, "cache") || strings.Contains(key, "stale"):
		return "OpenBar & Cache Hygiene"
	case strings.HasPrefix(key, "vp_"):
		return "Volume Profile"
	case strings.Contains(key, "adx") || strings.Contains(key, "chop") || strings.Contains(key, "slope") || strings.Contains(key, "flat") || strings.Contains(key, "sideways") || strings.Contains(key, "atr"):
		return "Trend, Slope & Chop"
	case strings.Contains(key, "rsi") || strings.Contains(key, "rs_") || strings.Contains(key, "vol"):
		return "Momentum & Volume"
	case strings.HasPrefix(key, "ui_") || key == "reduce_motion":
		return "Appearance & UI Prefs"
	default:
		return "Strategy & Scan"
	}
}

func (a *application) hxSettingOptions(key string) []string {
	d := a.hxDlg()
	switch key {
	case "fast_ma_type", "slow_ma_type", "slope_ma_type":
		if d.schema != nil && len(d.schema.MATypes) > 0 {
			return d.schema.MATypes
		}
		return []string{"HMA", "EMA", "SMA", "KAMA", "VWMA"}
	case "entry_mode":
		if d.schema != nil && len(d.schema.EntryModes) > 0 {
			return d.schema.EntryModes
		}
		return []string{"classic", "high_probability", "custom"}
	case "strategy":
		return []string{"daily_screener", "weekly_v4_swing"}
	case "timeframe":
		return []string{"D", "W", "M"}
	case "data_period":
		return []string{"6mo", "1y", "2y"}
	case "trend_filter":
		return []string{"All", "Bullish Only", "Bearish Only", "Bullish + Candle"}
	case "market":
		return []string{"IN", "US"}
	}
	return nil
}

func (a *application) hxSettingsFields() {
	d := a.hxDlg()
	if d.settings == nil {
		ui.Text("Loading settings schema…").Style(s.FontSize(12), s.TextColor(hxTextDim))
		return
	}
	sectionOrder := []string{
		"Strategy & Scan",
		"Moving Averages & Crossover",
		"Momentum & Volume",
		"Trend, Slope & Chop",
		"Volume Profile",
		"Market Lens Pre-Filters",
		"Data Providers",
		"OpenBar & Cache Hygiene",
		"Appearance & UI Prefs",
	}
	groups := make(map[string][]string)
	for k := range d.settings {
		sec := hxSettingSection(k)
		groups[sec] = append(groups[sec], k)
	}
	for _, sec := range sectionOrder {
		keys := groups[sec]
		if len(keys) == 0 {
			continue
		}
		sort.Strings(keys)
		hxMicroGap(strings.ToUpper(sec))
		for _, k := range keys {
			key := k
			val := d.settings[key]
			sig := d.settingSigs[key]
			if sig == nil {
				sig = ui.NewSignal(hxSettingStr(val))
				d.settingSigs[key] = sig
			}
			hint := ""
			if d.schema != nil {
				if b, ok := d.schema.Bounds[key]; ok {
					if b.Min != nil && b.Max != nil {
						hint = fmt.Sprintf("[%g – %g]", *b.Min, *b.Max)
					}
				}
			}
			opts := a.hxSettingOptions(key)
			ui.Row().Key("hx-sf-"+key).Style(s.Width(s.Fill), s.Padding(5, 8), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Column().Style(s.Width(250), s.Gap(1)).Children(func() {
					ui.Text(key).Style(s.FontSize(12), s.TextColor(hxText), s.SingleLine(true))
					if hint != "" {
						ui.Text(hint).Style(s.FontSize(11), s.TextColor(hxTextFnt), s.SingleLine(true))
					}
				})
				if _, isBool := val.(bool); isBool {
					on := strings.EqualFold(sig.Peek(), "true")
					lbl, col := "OFF", hxTextDim
					if on {
						lbl, col = "ON", hxGreen
					}
					ui.ButtonBase().Key("hx-sb-"+key).Style(s.Padding(3, 12), s.Radius(5), s.Background(col.Alpha(0.16)), s.BorderWidth(1), s.BorderColor(col.Alpha(0.5)), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Text(lbl).Style(s.FontSize(12), s.TextColor(col))
					}).OnClick(func() {
						if on {
							sig.Set("false")
						} else {
							sig.Set("true")
						}
						d.rev++
						a.publishUI()
					})
					return
				}
				if len(opts) > 0 {
					cur := sig.Peek()
					ui.Row().Style(s.Grow(1), s.Gap(4), s.Align(s.Center)).Children(func() {
						for _, o := range opts {
							ov := o
							bg, tc := hxCard2BG, hxTextDim
							if cur == ov {
								bg, tc = hxCyan.Alpha(0.18), hxCyan
							}
							ui.ButtonBase().Key("hx-so-"+key+"-"+ov).Style(s.Padding(3, 8), s.Radius(4), s.Background(bg), s.BorderWidth(1), s.BorderColor(hxBorder), s.Cursor(s.CursorPointer)).Children(func() {
								ui.Text(ov).Style(s.FontSize(12), s.TextColor(tc), s.SingleLine(true))
							}).OnClick(func() {
								sig.Set(ov)
								d.rev++
								a.publishUI()
							})
						}
					})
					return
				}
				ui.TextInput(sig).Key("hx-si-"+key).Style(s.Grow(1), s.Height(28), s.Padding(0, 8), s.Radius(5), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxBorder), s.FontSize(12), s.TextColor(hxText))
			})
		}
	}
}

func (a *application) hxCacheCards() {
	d := a.hxDlg()
	if d.cache == nil {
		ui.Text("Loading cache status…").Style(s.FontSize(12), s.TextColor(hxTextDim))
		return
	}
	cards := []struct {
		kind, title, desc string
		data              map[string]any
	}{
		{"neg", "Dead Symbols Cache", "Skips known delisted/empty tickers during scans.", d.cache.Negative},
		{"enrich", "Enrichment Cache", "Stores Phase-2 fundamentals, FII/DII, and sentiment.", d.cache.Enrichment},
		{"price", "Price Archive Cache", "Prunes stale OHLCV cache entries safely.", d.cache.Price},
	}
	for _, c := range cards {
		ck := c.kind
		raw, _ := json.Marshal(c.data)
		ui.Row().Style(s.Width(s.Fill), s.Padding(12, 14), s.Radius(8), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Gap(10), s.Align(s.Center)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Gap(3)).Children(func() {
				ui.Text(c.title).Style(s.FontSize(13), s.TextColor(hxText))
				ui.Text(c.desc).Style(s.FontSize(12), s.TextColor(hxTextDim))
				ui.Text(string(raw)).Style(s.FontSize(12), s.TextColor(hxCyan))
			})
			lbl := "Clear"
			if ck == "price" {
				lbl = "Prune"
			}
			ui.ButtonBase().Key("hx-cc-"+ck).Style(s.Padding(5, 12), s.Radius(6), s.Background(hxRed.Alpha(0.16)), s.BorderWidth(1), s.BorderColor(hxRed.Alpha(0.5)), s.Cursor(s.CursorPointer)).Children(func() {
				ui.Text(lbl).Style(s.FontSize(12), s.TextColor(hxRed))
			}).OnClick(func() { a.hxClearCache(ck) })
		})
	}
}

func (a *application) hxAuditTab() {
	d := a.hxDlg()
	ui.Row().Style(s.Gap(8)).Children(func() {
		lbl := "Run Stale-Member Audit"
		if d.auditBusy {
			lbl = "Running…"
		}
		ui.ButtonBase().Key("hx-aud-run").Style(s.Padding(6, 14), s.Radius(6), s.Background(hxCyan.Alpha(0.18)), s.BorderWidth(1), s.BorderColor(hxCyan), s.Cursor(s.CursorPointer)).Children(func() {
			ui.Text(lbl).Style(s.FontSize(12), s.TextColor(hxCyan))
		}).OnClick(a.hxRunAudit)
		if d.audit != nil {
			ui.ButtonBase().Key("hx-aud-apply").Style(s.Padding(6, 14), s.Radius(6), s.Background(hxGreen), s.Cursor(s.CursorPointer)).Children(func() {
				ui.Text("Apply Fixes").Style(s.FontSize(12), s.TextColor(hxOnGreen))
			}).OnClick(a.hxApplyAudit)
		}
	})
	if d.audit != nil {
		raw, _ := json.MarshalIndent(d.audit, "", "  ")
		ui.Box().Style(s.Width(s.Fill), s.Padding(10), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder)).Children(func() {
			ui.Text(string(raw)).Style(s.FontSize(12), s.TextColor(hxTextDim))
		})
	}
}

func (a *application) hxBacktestTab() {
	d := a.hxDlg()
	ui.Row().Style(s.Gap(8)).Children(func() {
		ui.ButtonBase().Key("hx-bt-v1").Style(s.Padding(6, 14), s.Radius(6), s.Background(hxGreen.Alpha(0.18)), s.BorderWidth(1), s.BorderColor(hxGreen), s.Cursor(s.CursorPointer)).Children(func() {
			ui.Text("Run Daily Screener Backtest (v1)").Style(s.FontSize(12), s.TextColor(hxGreen))
		}).OnClick(func() { a.hxRunBacktest("daily_screener") })
		ui.ButtonBase().Key("hx-bt-v2").Style(s.Padding(6, 14), s.Radius(6), s.Background(hxCyan.Alpha(0.18)), s.BorderWidth(1), s.BorderColor(hxCyan), s.Cursor(s.CursorPointer)).Children(func() {
			ui.Text("Run Weekly V4 Backtest (v2)").Style(s.FontSize(12), s.TextColor(hxCyan))
		}).OnClick(func() { a.hxRunBacktest("weekly_v4_swing") })
	})
	if d.btStatus != nil {
		ui.Column().Style(s.Width(s.Fill), s.Padding(10, 12), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Gap(4)).Children(func() {
			ui.Text(d.btStatus.Message).Style(s.FontSize(12), s.TextColor(hxText))
			if d.btStatus.HTMLPath != "" {
				ui.Text("HTML: "+d.btStatus.HTMLPath).Style(s.FontSize(12), s.TextColor(hxCyan))
			}
			if d.btStatus.CSVPath != "" {
				ui.Text("CSV: "+d.btStatus.CSVPath).Style(s.FontSize(12), s.TextColor(hxCyan))
			}
		})
	}
}

func (a *application) hxHistoryDialogBody() {
	d := a.hxDlg()
	a.hxDlgHeader("Scan History")
	if d.historyBusy {
		ui.Text("Loading past scans…").Style(s.FontSize(12), s.TextColor(hxTextDim))
		return
	}
	ui.ScrollView().Key("hx-hist-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			if len(d.scans) == 0 {
				ui.Text("No saved scans yet.").Style(s.FontSize(12), s.TextColor(hxTextDim))
				return
			}
			for _, sc := range d.scans {
				idF, _ := sc["id"].(float64)
				id := int(idF)
				mkt, _ := sc["market"].(string)
				ts, _ := sc["created_at"].(string)
				cntF, _ := sc["rows"].(float64)
				ui.Row().Key(fmt.Sprintf("hx-hs-%d", id)).Style(s.Width(s.Fill), s.Padding(8, 10), s.Radius(6), s.Background(hxCardBG), s.Hover(s.Background(hxRowHov)), s.BorderWidth(1), s.BorderColor(hxBorder), s.Gap(10), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Text(fmt.Sprintf("#%d", id)).Style(s.Width(42), s.FontSize(12), s.TextColor(hxCyan))
					ui.Text(mkt).Style(s.Width(32), s.FontSize(12), s.TextColor(hxGreen))
					ui.Text(ts).Style(s.Grow(1), s.FontSize(12), s.TextColor(hxText), s.SingleLine(true))
					ui.Text(fmt.Sprintf("%.0f rows", cntF)).Style(s.Width(64), s.FontSize(12), s.TextColor(hxLime))
				}).OnClick(func() { a.hxLoadScanByID(id, mkt) })
			}
		})
	})
}

func (a *application) hxImportDialogBody() {
	d := a.hxDlg()
	a.hxDlgHeader("Import Tickers to OpenBar WatchList")
	ui.Text("Paste comma, space, or newline separated tickers (duplicates are skipped automatically):").Style(s.FontSize(12), s.TextColor(hxTextDim))
	ui.TextInput(d.importSig).Key("hx-imp-in").Placeholder("INFY, TCS, RELIANCE or AAPL MSFT NVDA").Style(s.Width(s.Fill), s.Height(110), s.Padding(8, 10), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.FontSize(12), s.TextColor(hxText))
	ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
		if a.openTickers != nil {
			ui.ButtonBase().Key("hx-imp-file").Style(s.Padding(6, 12), s.Radius(6), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxCyan.Alpha(0.5)), s.Cursor(s.CursorPointer)).Children(func() {
				ui.Text("Choose CSV / TXT…").Style(s.FontSize(12), s.TextColor(hxCyan))
			}).OnClick(func() {
				a.spawn(func() {
					data, err := a.openTickers()
					if err != nil || len(data) == 0 {
						return
					}
					a.post(func() {
						d.importSig.Set(string(data))
						d.rev++
						a.publishUI()
					})
				})
			})
		}
		ui.Box().Style(s.Grow(1))
		ui.ButtonBase().Key("hx-imp-cancel").Style(s.Padding(6, 14), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Cursor(s.CursorPointer)).Children(func() {
			ui.Text("Cancel").Style(s.FontSize(12), s.TextColor(hxTextDim))
		}).OnClick(a.hxCloseDialog)
		lbl := "Import to WatchList"
		if d.importBusy {
			lbl = "Importing…"
		}
		ui.ButtonBase().Key("hx-imp-go").Style(s.Padding(6, 14), s.Radius(6), s.Background(hxGreen), s.Cursor(s.CursorPointer)).Children(func() {
			ui.Text(lbl).Style(s.FontSize(12), s.TextColor(hxOnGreen))
		}).OnClick(a.hxImportWatchlist)
	})
}

func (a *application) hxNewsDialogBody() {
	d := a.hxDlg()
	a.hxDlgHeader("News & Sentiment — " + d.newsTicker)
	if d.newsBusy {
		ui.Text("Loading headlines…").Style(s.FontSize(12), s.TextColor(hxTextDim))
		return
	}
	if d.articleURL != "" {
		ui.ButtonBase().Key("hx-news-back").Style(s.Padding(4, 8), s.Radius(5), s.Background(hxCardBG), s.Cursor(s.CursorPointer)).Children(func() {
			ui.Text("← Back to headlines").Style(s.FontSize(12), s.TextColor(hxCyan))
		}).OnClick(func() {
			d.articleURL = ""
			d.articleText = ""
			d.rev++
			a.publishUI()
		})
		ui.ScrollView().Key("hx-art-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			txt := d.articleText
			if d.articleBusy {
				txt = "Fetching article text…"
			}
			ui.Text(txt).Style(s.FontSize(12), s.TextColor(hxText))
		})
		return
	}
	ui.ScrollView().Key("hx-news-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			if len(d.newsItems) == 0 {
				ui.Text("No headlines available.").Style(s.FontSize(12), s.TextColor(hxTextDim))
				return
			}
			for i, it := range d.newsItems {
				link := it.URL
				if link == "" {
					link = it.Link
				}
				sentCol := hxTextDim
				if strings.Contains(strings.ToLower(it.Sentiment), "pos") || strings.Contains(strings.ToLower(it.Sentiment), "bull") {
					sentCol = hxGreen
				} else if strings.Contains(strings.ToLower(it.Sentiment), "neg") || strings.Contains(strings.ToLower(it.Sentiment), "bear") {
					sentCol = hxRed
				}
				ui.Column().Key(fmt.Sprintf("hx-nw-%d", i)).Style(s.Width(s.Fill), s.Padding(8, 10), s.Radius(6), s.Background(hxCardBG), s.Hover(s.Background(hxRowHov)), s.BorderWidth(1), s.BorderColor(hxBorder), s.Gap(3), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Text(it.Title).Style(s.FontSize(12), s.TextColor(hxText))
					ui.Row().Style(s.Gap(8)).Children(func() {
						ui.Text(it.Source).Style(s.FontSize(12), s.TextColor(hxCyan))
						ui.Text(it.Published).Style(s.FontSize(12), s.TextColor(hxTextFnt))
						if it.Sentiment != "" {
							ui.Text(it.Sentiment).Style(s.FontSize(12), s.TextColor(sentCol))
						}
					})
				}).OnClick(func() { a.hxLoadArticle(link) })
			}
		})
	})
}

func (a *application) hxResearchDialogBody() {
	d := a.hxDlg()
	a.hxDlgHeader("Web Research (Exa) — " + d.resTicker)
	if d.resBusy {
		ui.Text("Searching web catalysts…").Style(s.FontSize(12), s.TextColor(hxTextDim))
		return
	}
	ui.ScrollView().Key("hx-res-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
		ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			if len(d.resItems) == 0 {
				ui.Text("No research results returned (check EXA_API_KEY in api_config.json).").Style(s.FontSize(12), s.TextColor(hxTextDim))
				return
			}
			for i, it := range d.resItems {
				title, _ := it["title"].(string)
				urlStr, _ := it["url"].(string)
				snip, _ := it["snippet"].(string)
				if snip == "" {
					snip, _ = it["text"].(string)
				}
				ui.Column().Key(fmt.Sprintf("hx-rs-%d", i)).Style(s.Width(s.Fill), s.Padding(8, 10), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Gap(3)).Children(func() {
					ui.Text(title).Style(s.FontSize(12), s.TextColor(hxCyan))
					if snip != "" {
						ui.Text(snip).Style(s.FontSize(12), s.TextColor(hxTextDim))
					}
					if urlStr != "" {
						ui.Text(urlStr).Style(s.FontSize(11), s.TextColor(hxTextFnt))
					}
				})
			}
		})
	})
}

type hxPalItem struct {
	label string
	kind  string
	run   func()
}

func (a *application) hxPaletteBody(dlgRev *ui.Signal[int]) {
	d := a.hxDlg()
	hx := a.hxState()
	a.hxDlgHeader("Command Palette (Ctrl+K)")
	ui.TextInput(d.palSig).Key("hx-pal-in").Placeholder("Type a command or ticker…").Style(s.Width(s.Fill), s.Height(34), s.Padding(0, 10), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxCyan), s.FontSize(12), s.TextColor(hxText)).OnChange(func() {
		d.palQ = d.palSig.Peek()
		d.rev++
		a.publishUI()
	})
	ui.DynamicOn(dlgRev.Get, func(_ int) {
		q := strings.ToLower(strings.TrimSpace(d.palQ))
		actions := []hxPalItem{
			{"Run / Stop Scan", "CMD", func() { a.hxCloseDialog(); a.hxStartScan() }},
			{"Scanner Settings", "VIEW", func() { a.hxOpenSettingsPage() }},
			{"Backtest Runner (v1 / v2)", "DLG", func() {
				a.hxOpenDialog("settings")
				a.hxDlg().settingTab = "backtest"
				a.hxDlg().rev++
				a.publishUI()
			}},
			{"Scan History", "DLG", func() { a.hxOpenDialog("history") }},
			{"Import WatchList Tickers", "DLG", func() { a.hxOpenDialog("import") }},
			{"Export HTML Report", "EXP", func() { a.hxCloseDialog(); a.hxExport("html") }},
			{"Export CSV", "EXP", func() { a.hxCloseDialog(); a.hxExport("csv") }},
			{"Toggle Top Picks Drawer", "VIEW", func() { hx.topPicks = !hx.topPicks; hx.picksRev++; a.hxCloseDialog() }},
			{"Toggle OpenBar Chart View", "VIEW", func() { a.hxCloseDialog(); a.toggleHMAxEMA() }},
		}
		for _, r := range hx.rows {
			tk := r.Ticker
			actions = append(actions, hxPalItem{fmt.Sprintf("%s  (Score %.0f · %s)", tk, r.Total, r.CombinedRating), "SYM", func() {
				a.hxCloseDialog()
				a.hxSelectTicker(tk)
			}})
		}
		ui.ScrollView().Key("hx-pal-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				shown := 0
				for i, it := range actions {
					if q != "" && !strings.Contains(strings.ToLower(it.label), q) {
						continue
					}
					if shown >= 40 {
						break
					}
					shown++
					item := it
					ui.Row().Key(fmt.Sprintf("hx-pl-%d", i)).Style(s.Width(s.Fill), s.Height(30), s.Padding(0, 8), s.Radius(5), s.Hover(s.Background(hxRowHov)), s.Gap(8), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Text(item.kind).Style(s.Width(38), s.FontSize(11), s.TextColor(hxCyan))
						ui.Text(item.label).Style(s.Grow(1), s.FontSize(12), s.TextColor(hxText), s.SingleLine(true))
					}).OnClick(item.run)
				}
			})
		})
	})
}
