package main

import (
	"context"
	"fmt"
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
	active string // "" | "backtest" | "history" | "import" | "news" | "research" | "palette"
	rev    int

	// Settings state (used by hmaxema_settings.go)
	schema      *hmaxema.SettingsSchemaResponse
	settings    map[string]any
	settingSigs map[string]*ui.Signal[string]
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

	// Command Palette (Ctrl+K) — keyboard-navigable (ported from smallnest/uix command)
	palSig  *ui.Signal[string]
	palQ    string
	palIdx  int
	palPrev string
	palList []hxPalItem
}

func (a *application) hxDlg() *hmaxemaDialogData {
	hx := a.hxState()
	if hx.dlg == nil {
		hx.dlg = &hmaxemaDialogData{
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
		d.palPrev = ""
		d.palIdx = 0
		d.palList = nil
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
				a.hxToast("Cache clear failed: "+err.Error(), "error")
			} else {
				a.hxToast("Cleared "+kind+" cache", "success")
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
				a.hxToast("Audit failed: "+err.Error(), "error")
			} else {
				d.audit = res.Audit
				a.hxToast("Stale-member audit complete", "success")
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
				a.hxToast("Audit apply failed: "+err.Error(), "error")
			} else {
				a.hxToast("Audit fixes applied", "success")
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
				a.hxToast("Backtest failed: "+err.Error(), "error")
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
		errs := 0
		for {
			st, err := hx.client.BacktestStatus(context.Background())
			if err != nil {
				errs++
				if errs < 3 {
					time.Sleep(1 * time.Second)
					continue
				}
				msg := "Backtest status lost: " + err.Error()
				a.post(func() {
					d.btStatus = &hmaxema.BacktestStatusResponse{Running: false, Message: msg}
					d.rev++
					a.hxToast(msg, "error")
				})
				return
			}
			errs = 0
			a.post(func() {
				d.btStatus = &st
				d.rev++
				a.publishUI()
				if !st.Running && st.Message != "" {
					kind := "success"
					if st.OK != nil && !*st.OK {
						kind = "error"
					}
					a.hxToast(st.Message, kind)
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
				a.hxToast("History load failed: "+err.Error(), "error")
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
				a.hxToast("Scan load failed: "+err.Error(), "error")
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
			a.hxToast(hx.statusMsg, "info")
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
				a.hxToast("Import failed: "+err.Error(), "error")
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
			a.hxToast(fmt.Sprintf("Imported %d new ticker(s) (%d parsed)", added, res.Count), "success")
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
				a.hxToast("News load failed: "+err.Error(), "error")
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
				a.hxToast("Research failed: "+err.Error(), "error")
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
			} else if kind == "import" || kind == "backtest" {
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
					case "backtest":
						a.hxDlgHeader("Backtest Runner (v1 / v2)")
						a.hxBacktestTab()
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

func (a *application) hxBacktestTab() {
	d := a.hxDlg()
	ui.Row().Style(s.Gap(8)).Children(func() {
		hxBtn("hx-bt-v1", "Run Daily Screener Backtest (v1)", hxBtnPrimary, func() { a.hxRunBacktest("daily_screener") })
		hxBtn("hx-bt-v2", "Run Weekly V4 Backtest (v2)", hxBtnSecondary, func() { a.hxRunBacktest("weekly_v4_swing") })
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
		ui.Column().Style(s.Width(s.Fill), s.Padding(1, 4, 4, 1), s.Gap(4)).Children(func() {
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
					ui.Text(fmt.Sprintf("#%d", id)).Style(s.Width(42), s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxCyan))
					hxBadge(mkt, hxGreen)
					ui.Text(ts).Style(s.Grow(1), s.FontSize(12), s.TextColor(hxText), s.SingleLine(true))
					ui.Text(fmt.Sprintf("%.0f rows", cntF)).Style(s.Width(64), s.FontSize(12), s.FontFeatures("tnum"), s.TextColor(hxLime))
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
			hxBtn("hx-imp-file", "Choose CSV / TXT…", hxBtnSecondary, func() {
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
		hxBtn("hx-imp-cancel", "Cancel", hxBtnSecondary, a.hxCloseDialog)
		lbl := "Import to WatchList"
		if d.importBusy {
			lbl = "Importing…"
		}
		hxBtn("hx-imp-go", lbl, hxBtnPrimary, a.hxImportWatchlist)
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
		hxBtn("hx-news-back", "← Back to headlines", hxBtnGhost, func() {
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
		ui.Column().Style(s.Width(s.Fill), s.Padding(1, 4, 4, 1), s.Gap(6)).Children(func() {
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
		ui.Column().Style(s.Width(s.Fill), s.Padding(1, 4, 4, 1), s.Gap(6)).Children(func() {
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
	label    string
	kind     string
	keywords []string
	run      func()
}

func (a *application) hxPaletteItems() []hxPalItem {
	hx := a.hxState()
	actions := []hxPalItem{
		{"Run / Stop Scan", "CMD", []string{"start", "refresh", "fetch"}, func() { a.hxCloseDialog(); a.hxStartScan() }},
		{"Scanner Settings", "VIEW", []string{"theme", "ma", "config", "preferences"}, func() { a.hxOpenSettingsPage() }},
		{"Backtest Runner (v1 / v2)", "DLG", []string{"strategy", "simulate", "v4"}, func() { a.hxOpenDialog("backtest") }},
		{"Scan History", "DLG", []string{"past", "previous", "saved"}, func() { a.hxOpenDialog("history") }},
		{"Import WatchList Tickers", "DLG", []string{"csv", "paste", "add"}, func() { a.hxOpenDialog("import") }},
		{"Export HTML Report", "EXP", []string{"save", "report", "share"}, func() { a.hxCloseDialog(); a.hxExport("html") }},
		{"Export CSV", "EXP", []string{"spreadsheet", "excel", "download"}, func() { a.hxCloseDialog(); a.hxExport("csv") }},
		{"Toggle Top Picks Drawer", "VIEW", []string{"best", "leaders", "top"}, func() { hx.topPicks = !hx.topPicks; hx.picksRev++; a.hxCloseDialog() }},
		{"Toggle OpenBar Chart View", "VIEW", []string{"chart", "candles", "exit"}, func() { a.hxCloseDialog(); a.toggleHMAxEMA() }},
	}
	for _, r := range hx.rows {
		tk := r.Ticker
		actions = append(actions, hxPalItem{fmt.Sprintf("%s  (Score %.0f · %s)", tk, r.Total, r.CombinedRating), "SYM", []string{tk, r.CombinedRating, r.Sector}, func() {
			a.hxCloseDialog()
			a.hxSelectTicker(tk)
		}})
	}
	return actions
}

func (a *application) hxPaletteMove(delta int) {
	d := a.hxDlg()
	if len(d.palList) == 0 {
		return
	}
	d.palIdx = max(0, min(len(d.palList)-1, d.palIdx+delta))
	d.rev++
	a.publishUI()
}

func (a *application) hxPaletteSubmit() {
	d := a.hxDlg()
	if d.palIdx >= 0 && d.palIdx < len(d.palList) && d.palList[d.palIdx].run != nil {
		d.palList[d.palIdx].run()
	}
}

func (a *application) hxPaletteBody(dlgRev *ui.Signal[int]) {
	d := a.hxDlg()
	a.hxDlgHeader("Command Palette")
	ui.Row().Style(s.Width(s.Fill), s.Height(36), s.Padding(0, 10), s.Radius(8), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxPurple.Alpha(0.75)), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Icon(searchIcon).Style(s.Width(15), s.Height(15), s.TextColor(hxPurple))
		ui.TextInput(d.palSig).Key("hx-pal-in").Placeholder("Type a command, keyword, or ticker…").Style(s.Grow(1), s.MinWidth(0), s.BorderWidth(0), s.Background(s.Transparent), s.FontSize(13), s.TextColor(hxText)).OnChange(func() {
			d.palQ = d.palSig.Peek()
			d.rev++
			a.publishUI()
		})
		hxKbd("Esc")
	})
	ui.DynamicOn(dlgRev.Get, func(_ int) {
		shown := hxPaletteFilter(a.hxPaletteItems(), d.palQ, 40)
		if d.palQ != d.palPrev {
			d.palPrev = d.palQ
			d.palIdx = 0
		}
		if d.palIdx >= len(shown) {
			d.palIdx = len(shown) - 1
		}
		d.palList = shown
		ui.ScrollView().Key("hx-pal-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(1, 4, 4, 1), s.Gap(2)).Children(func() {
				if len(shown) == 0 {
					ui.Text("No matching commands or tickers.").Style(s.FontSize(12), s.TextColor(hxTextFnt))
					return
				}
				for i, it := range shown {
					item := it
					sel := i == d.palIdx
					bg, bc := s.Transparent, s.Transparent
					if sel {
						bg, bc = hxCard2BG, hxPurple
					}
					ui.Row().Key(fmt.Sprintf("hx-pl-%d", i)).Style(s.Width(s.Fill), s.Height(34), s.Padding(0, 10), s.Radius(6), s.Background(bg), s.Hover(s.Background(hxRowHov)), s.BorderWidth(0, 0, 0, 2), s.BorderColor(bc), s.Gap(10), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
						ui.Box().Style(s.Width(44), s.Align(s.Center)).Children(func() {
							hxBadge(item.kind, hxPalKindColor(item.kind))
						})
						ui.Text(item.label).Style(s.Grow(1), s.FontSize(12), s.TextColor(hxText), s.SingleLine(true))
						if sel {
							hxKbd("↵")
						}
					}).OnClick(item.run)
				}
			})
		})
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(hxBorder))
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			hxKbd("↑↓")
			ui.Text("Move").Style(s.FontSize(11), s.TextColor(hxTextFnt))
			hxKbd("↵")
			ui.Text("Run").Style(s.FontSize(11), s.TextColor(hxTextFnt))
			hxKbd("Esc")
			ui.Text("Close").Style(s.FontSize(11), s.TextColor(hxTextFnt))
			ui.Box().Style(s.Grow(1))
			ui.Text(fmt.Sprintf("%d match(es)", len(shown))).Style(s.FontSize(11), s.TextColor(hxTextFnt))
		})
	})
}
