package main

import (
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"candle/internal/hmaxema"
)

// Exact 1:1 port of scanner/ui/views_settings.py _SETTINGS_SPEC.
type hxSettingField struct {
	key, label, kind string // kind: bool | int | float | str | ma_type | entry_mode | strategy
}

type hxSettingGroup struct {
	title  string
	fields []hxSettingField
}

var hxSettingsSpec = []hxSettingGroup{
	{
		title: "Appearance",
		fields: []hxSettingField{
			{"ui_theme", "Color theme", "theme"},
			{"reduce_motion", "Reduce motion (no transitions/animations)", "bool"},
		},
	},
	{
		title: "Strategy",
		fields: []hxSettingField{
			{"strategy", "Strategy", "strategy"},
		},
	},
	{
		title: "Entry mode",
		fields: []hxSettingField{
			{"entry_mode", "Entry mode", "entry_mode"},
			{"index_regime_filter", "Index regime gate (close > EMA)", "bool"},
			{"index_regime_ema_len", "Regime EMA length", "int"},
			{"hp_freshness_max_bars", "Custom max signal age (bars, 0 = off)", "int"},
			{"hp_volume_confirmation", "Custom volume confirmation (80% MA)", "bool"},
			{"hp_counter_signal_penalty", "Custom counter-signal penalty", "bool"},
		},
	},
	{
		title: "Signal — HMA×EMA crossover",
		fields: []hxSettingField{
			{"fast_ma_type", "Fast MA type", "ma_type"},
			{"fast_ma_len", "Fast MA length", "int"},
			{"slow_ma_type", "Slow MA type", "ma_type"},
			{"slow_ma_len", "Slow MA length", "int"},
			{"crossover_lookback", "Crossover lookback (bars)", "int"},
		},
	},
	{
		title: "Momentum & volume",
		fields: []hxSettingField{
			{"rsi_len", "RSI length", "int"},
			{"vol_ma_len", "Volume MA length", "int"},
			{"volume_participation_len", "Volume participation window (bars)", "int"},
			{"rs_length", "Relative-strength length", "int"},
		},
	},
	{
		title: "Trend strength & slope",
		fields: []hxSettingField{
			{"adx_len", "ADX length", "int"},
			{"adx_threshold", "ADX threshold", "float"},
			{"min_adx_entry", "Min ADX for entry signal", "float"},
			{"slope_ma_type", "Slope MA type", "ma_type"},
			{"slope_ma_len", "Slope MA length", "int"},
			{"slope_lookback", "Slope lookback (bars)", "int"},
			{"flat_threshold", "Flat-slope threshold", "float"},
		},
	},
	{
		title: "Range / chop & ATR",
		fields: []hxSettingField{
			{"atr_len", "ATR length", "int"},
			{"chop_len", "Chop length", "int"},
			{"chop_threshold", "Chop threshold", "float"},
			{"sideways_strong_move_pct", "Strong-move sideways guard (% 1M move)", "float"},
		},
	},
	{
		title: "Volume profile",
		fields: []hxSettingField{
			{"vp_weekly_lookback", "VP lookback (weeks)", "int"},
		},
	},
	{
		title: "Output & cache",
		fields: []hxSettingField{
			{"negative_cache_ttl_hours", "Dead-cache TTL (hours, 0 = off)", "float"},
			{"stale_member_max_age_days", "Stale-member age (days)", "float"},
		},
	},
	{
		title: "Market Lens universe filter (off when blank/0)",
		fields: []hxSettingField{
			{"ml_filter_sectors", "Sectors (comma-separated, e.g. Banks, IT)", "str"},
			{"ml_filter_pe_max", "Max P/E (0 = off)", "float"},
			{"ml_filter_mcap_min_cr", "Min market cap (₹ Cr, 0 = off)", "float"},
		},
	},
	{
		title: "OpenBar (external chart)",
		fields: []hxSettingField{
			{"openbar_enabled", "Show 'Open in OpenBar' button in Stock Details", "bool"},
			{"openbar_url", "OpenBar local API URL (enable in Settings › Data source)", "str"},
		},
	},
}

func (a *application) hxOpenSettingsPage() {
	hx := a.hxState()
	a.hxCloseDialog()
	hx.settingsPage = true
	hx.settingsErr = ""
	a.hxLoadSettings()
	a.hxLoadCache()
	a.publishUI()
}

func (a *application) hxCloseSettingsPage() {
	hx := a.hxState()
	if !hx.settingsPage {
		return
	}
	if saved, ok := hx.settings["ui_theme"].(string); ok && saved != "" {
		a.hxSetTheme(saved)
	} else {
		a.hxSetTheme("charcoal")
	}
	hx.settingsPage = false
	hx.settingsErr = ""
	hx.dashRev++
	a.publishUI()
}

func hxCacheCountText(m map[string]any, fallback string) string {
	if m == nil {
		return fallback
	}
	if cnt, ok := m["count"].(float64); ok {
		if ttl, okT := m["ttl_hours"].(float64); okT {
			return fmt.Sprintf("%.0f entries (TTL %.0fh)", cnt, ttl)
		}
		return fmt.Sprintf("%.0f entries", cnt)
	}
	if files, ok := m["files"].(float64); ok {
		if mb, okM := m["size_mb"].(float64); okM {
			return fmt.Sprintf("%.0f files (%.1f MB)", files, mb)
		}
		return fmt.Sprintf("%.0f files", files)
	}
	return fallback
}

func hxAuditSummary(audit map[string]any) string {
	if audit == nil {
		return ""
	}
	for _, k := range []string{"summary", "message"} {
		if txt, ok := audit[k].(string); ok && txt != "" {
			return txt
		}
	}
	total := 0
	for _, k := range []string{"stale", "renamed", "missing", "dead"} {
		if arr, ok := audit[k].([]any); ok {
			total += len(arr)
		}
	}
	if total == 0 {
		return "Audit complete — no stale members found."
	}
	return fmt.Sprintf("Audit found %d issue(s) — click Apply fixes to update universes.", total)
}

func (a *application) hxValidateAndSaveSettings() {
	d := a.hxDlg()
	hx := a.hxState()
	if d.settings == nil {
		return
	}
	var bad []string
	updates := make(map[string]any)
	for _, grp := range hxSettingsSpec {
		if hx.market == "US" && strings.HasPrefix(grp.title, "Market Lens") {
			continue
		}
		for _, f := range grp.fields {
			sig := d.settingSigs[f.key]
			if sig == nil {
				continue
			}
			raw := strings.TrimSpace(sig.Peek())
			switch f.kind {
			case "bool":
				updates[f.key] = strings.EqualFold(raw, "true") || raw == "1"
			case "strategy":
				if raw != "daily_screener" && raw != "weekly_v4_swing" {
					bad = append(bad, f.label)
				} else {
					updates[f.key] = raw
				}
			case "ma_type":
				opts := []string{"HMA", "EMA", "SMA", "KAMA", "VWMA"}
				if !containsStr(opts, raw) {
					bad = append(bad, f.label)
				} else {
					updates[f.key] = raw
				}
			case "entry_mode":
				opts := []string{"classic", "high_probability", "custom"}
				if !containsStr(opts, raw) {
					bad = append(bad, f.label)
				} else {
					updates[f.key] = raw
				}
			case "theme":
				updates[f.key] = hxThemeByKey(raw).Key
			case "str":
				if f.key == "openbar_url" {
					raw = strings.TrimRight(raw, "/")
					if raw != "" && !hmaxema.IsLoopbackURL(raw) {
						bad = append(bad, f.label)
						continue
					}
				}
				updates[f.key] = raw
			default:
				val, err := strconv.ParseFloat(raw, 64)
				if err != nil {
					bad = append(bad, f.label)
					continue
				}
				if f.kind == "int" {
					val = float64(int(val))
				}
				if d.schema != nil {
					if b, ok := d.schema.Bounds[f.key]; ok {
						if (b.Min != nil && val < *b.Min) || (b.Max != nil && val > *b.Max) {
							bad = append(bad, f.label)
							continue
						}
					}
				}
				updates[f.key] = val
			}
		}
	}
	if len(bad) > 0 {
		hx.settingsErr = "Invalid value(s): " + strings.Join(bad, ", ")
		d.rev++
		a.publishUI()
		return
	}
	hx.settingsErr = ""
	for k, v := range updates {
		d.settings[k] = v
		if sig, ok := d.settingSigs[k]; ok {
			sig.Set(hxSettingStr(v))
		}
	}
	a.hxSaveSettings()
}

func (a *application) hxSettingsPageView() {
	d := a.hxDlg()
	dlgRev := modelValue(a, func() int { return a.hxDlg().rev })
	ui.Column().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0), s.Padding(12, 16), s.Gap(10)).Children(func() {
		// ── Header (exact match with views_settings.py) ─────────
		ui.Column().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(2)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Icon(gearIcon).Style(s.Width(20), s.Height(20), s.TextColor(hxCyan))
				ui.Text("Scanner Settings").Style(s.FontSize(18), s.FontWeight(700), s.TextColor(hxText), s.SingleLine(true))
			})
			ui.Text("Indicator parameters consumed by the HMA×EMA engine — applied on Save.").Style(s.FontSize(12), s.TextColor(hxTextDim))
		})

		// ── Scrollable grouped parameter cards ──────────────────
		ui.DynamicOn(dlgRev.Get, func(_ int) {
			hx := a.hxState()
			hero := "NIFTY 50"
			if hx.market == "US" {
				hero = "S&P 500"
			}
			ui.ScrollView().Key("hx-set-page-scroll").Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Column().Style(s.Width(s.Fill), s.Gap(12), s.Padding(0, 4, 8, 0)).Children(func() {
					if d.settings == nil {
						ui.Text("Loading settings…").Style(s.FontSize(13), s.TextColor(hxTextDim))
						return
					}
					for _, grp := range hxSettingsSpec {
						if hx.market == "US" && strings.HasPrefix(grp.title, "Market Lens") {
							continue
						}
						ui.Column().Style(s.Width(s.Fill), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Radius(12), s.Padding(16, 18), s.Gap(10)).Children(func() {
							ui.Text(grp.title).Style(s.FontSize(13), s.FontWeight(700), s.TextColor(hxCyan), s.SingleLine(true))
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(hxBorder))
							for _, f := range grp.fields {
								lbl := f.label
								if f.key == "index_regime_filter" {
									lbl = fmt.Sprintf("Index regime gate (%s close > EMA)", hero)
								}
								a.hxSettingsPageRow(f.key, lbl, f.kind)
							}
						})
					}
					if hx.settingsErr != "" {
						ui.Text(hx.settingsErr).Style(s.FontSize(12), s.TextColor(hxRed))
					}
				})
			})

			// ── Storage / Cache row (3 side-by-side cards) ──────
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(10)).Children(func() {
				var neg, enr, pr map[string]any
				if d.cache != nil {
					neg, enr, pr = d.cache.Negative, d.cache.Enrichment, d.cache.Price
				}
				a.hxStorageCard("Dead symbols", hxCacheCountText(neg, "Loading…"), "Clear", "neg")
				a.hxStorageCard("Enrichment", hxCacheCountText(enr, "Loading…"), "Clear", "enrich")
				a.hxStorageCard("Price data", hxCacheCountText(pr, "Loading…"), "Prune", "price")
			})

			// ── Maintenance row ─────────────────────────────────
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Gap(8), s.Align(s.Center)).Children(func() {
				ui.Text("Maintenance").Style(s.FontSize(12), s.FontWeight(700), s.TextColor(hxTextFnt))
				ui.Box().Style(s.Grow(1))
				checkLbl := "Check stale members"
				if d.auditBusy {
					checkLbl = "Checking…"
				}
				ui.ButtonBase().Key("hx-st-audit").Style(s.Padding(5, 12), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorderL), s.Hover(s.Background(hxRowHov)), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Text(checkLbl).Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
				}).OnClick(a.hxRunAudit)
				hasFix := d.audit != nil
				fixCol := hxTextFnt
				if hasFix {
					fixCol = hxTextDim
				}
				ui.ButtonBase().Key("hx-st-fix").Style(s.Padding(5, 12), s.Radius(6), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorderL), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Text("Apply fixes").Style(s.FontSize(12), s.TextColor(fixCol), s.SingleLine(true))
				}).OnClick(func() {
					if hasFix {
						a.hxApplyAudit()
					}
				})
			})
			if sum := hxAuditSummary(d.audit); sum != "" {
				ui.Text(sum).Style(s.FontSize(12), s.TextColor(hxTextDim))
			}

			// ── Footer (About | Cancel | Save Settings) ─────────
			ui.Row().Style(s.Width(s.Fill), s.NoShrink(true), s.Padding(4, 0, 2, 0), s.Gap(10), s.Align(s.Center)).Children(func() {
				ui.Text("HMAxEMA Scanner · Go + MyGo + OpenBar").Style(s.FontSize(12), s.TextColor(hxTextFnt))
				ui.Box().Style(s.Grow(1))
				ui.ButtonBase().Key("hx-st-cancel").Style(s.Padding(7, 14), s.Radius(6), s.Hover(s.Background(hxRowHov)), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Text("Cancel").Style(s.FontSize(13), s.TextColor(hxCyan))
				}).OnClick(a.hxCloseSettingsPage)
				saveLbl := "Save Settings"
				if d.savingSet {
					saveLbl = "Saving…"
				}
				ui.ButtonBase().Key("hx-st-save").Style(s.Padding(7, 18), s.Radius(6), s.Background(hxGreen), s.Cursor(s.CursorPointer)).Children(func() {
					ui.Text(saveLbl).Style(s.FontSize(13), s.FontWeight(700), s.TextColor(hxOnGreen))
				}).OnClick(a.hxValidateAndSaveSettings)
			})
		})
	})
}

func (a *application) hxSettingsPageRow(key, label, kind string) {
	d := a.hxDlg()
	sig := d.settingSigs[key]
	if sig == nil {
		sig = ui.NewSignal(hxSettingStr(d.settings[key]))
		d.settingSigs[key] = sig
	}
	ui.Row().Key("hx-sp-"+key).Style(s.Width(s.Fill), s.MinHeight(34), s.Gap(12), s.Align(s.Center)).Children(func() {
		ui.Text(label).Style(s.Grow(1), s.FontSize(13), s.TextColor(hxText))
		switch kind {
		case "bool":
			on := strings.EqualFold(sig.Peek(), "true") || sig.Peek() == "1"
			trackBG := hxTrack
			align := s.Start
			if on {
				trackBG = hxGreen.Alpha(0.45)
				align = s.End
			}
			knobBG := hxTextFnt
			if on {
				knobBG = hxGreen
			}
			ui.ButtonBase().Key("hx-sw-"+key).Style(s.Width(44), s.Height(24), s.Radius(12), s.Padding(0, 3), s.Background(trackBG), s.Align(s.Center), s.Justify(align), s.Cursor(s.CursorPointer)).Children(func() {
				ui.Box().Style(s.Width(18), s.Height(18), s.Radius(9), s.Background(knobBG))
			}).OnClick(func() {
				if on {
					sig.Set("false")
				} else {
					sig.Set("true")
				}
				d.rev++
				a.publishUI()
			})
		case "theme":
			if sig.Peek() == "" {
				sig.Set(hxThemeByKey(a.hxState().theme).Key)
			}
			keys := make([]string, len(hxThemes))
			labels := make(map[string]string, len(hxThemes))
			for i, t := range hxThemes {
				keys[i] = t.Key
				labels[t.Key] = t.Label
			}
			a.hxSettingInlinePick(key, sig, keys, labels)
		case "ma_type":
			a.hxSettingInlinePick(key, sig, []string{"HMA", "EMA", "SMA", "KAMA", "VWMA"}, nil)
		case "entry_mode":
			a.hxSettingInlinePick(key, sig, []string{"classic", "high_probability", "custom"}, nil)
		case "strategy":
			a.hxSettingInlinePick(key, sig, []string{"daily_screener", "weekly_v4_swing"}, map[string]string{
				"daily_screener":  "Daily Screener",
				"weekly_v4_swing": "Weekly V4 Swing",
			})
		default:
			w := float32(160)
			if key == "ml_filter_sectors" || key == "openbar_url" {
				w = 240
			}
			ui.TextInput(sig).Key("hx-in-"+key).Style(s.Width(w), s.Height(36), s.Padding(0, 10), s.Radius(6), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxBorder), s.FontSize(13), s.TextColor(hxText))
		}
	})
}

func (a *application) hxSettingInlinePick(key string, sig *ui.Signal[string], opts []string, labels map[string]string) {
	d := a.hxDlg()
	cur := sig.Peek()
	ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
		for _, o := range opts {
			ov := o
			txt := ov
			if labels != nil {
				if l, ok := labels[ov]; ok {
					txt = l
				}
			}
			bg, bc, tc := hxCard2BG, hxBorder, hxTextDim
			if cur == ov {
				bg, bc, tc = hxGreen.Alpha(0.18), hxGreen.Alpha(0.6), hxGreen
			}
			ui.ButtonBase().Key("hx-pick-"+key+"-"+ov).Style(s.Height(32), s.Padding(0, 10), s.Radius(6), s.Background(bg), s.BorderWidth(1), s.BorderColor(bc), s.Align(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
				ui.Text(txt).Style(s.FontSize(12), s.TextColor(tc), s.SingleLine(true))
			}).OnClick(func() {
				sig.Set(ov)
				if key == "ui_theme" {
					a.hxSetTheme(ov)
				}
				d.rev++
				a.publishUI()
			})
		}
	})
}

func (a *application) hxStorageCard(title, status, btnLabel, kind string) {
	d := a.hxDlg()
	ui.Row().Style(s.Grow(1), s.Background(hxCardBG), s.BorderWidth(1), s.BorderColor(hxBorder), s.Radius(8), s.Padding(10, 12), s.Gap(8), s.Align(s.Center)).Children(func() {
		ui.Column().Style(s.Grow(1), s.Gap(2)).Children(func() {
			ui.Text(title).Style(s.FontSize(12), s.FontWeight(700), s.TextColor(hxText), s.SingleLine(true))
			ui.Text(status).Style(s.FontSize(12), s.TextColor(hxTextDim), s.SingleLine(true))
		})
		lbl := btnLabel
		if d.cacheBusy {
			lbl = "…"
		}
		ui.ButtonBase().Key("hx-sc-"+kind).Style(s.Padding(4, 10), s.Radius(5), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxBorderL), s.Cursor(s.CursorPointer)).Children(func() {
			ui.Text(lbl).Style(s.FontSize(12), s.TextColor(hxRed), s.SingleLine(true))
		}).OnClick(func() { a.hxClearCache(kind) })
	})
}
