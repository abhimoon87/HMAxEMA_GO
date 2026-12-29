package main

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Native MyGo v1 ports of smallnest/uix primitives (MIT): kbd, badge, button, command filtering.

// hxKbd renders a compact keyboard shortcut chip (e.g. "⌘K", "Esc", "↵").
func hxKbd(label string) {
	ui.Box().Style(s.Padding(2, 6), s.Radius(4), s.Background(hxCard2BG), s.BorderWidth(1), s.BorderColor(hxBorderL), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(label).Style(s.FontSize(10), s.FontWeight(600), s.TextColor(hxTextDim), s.SingleLine(true))
	})
}

// hxBadge renders a compact pill label using a semantic color.
func hxBadge(label string, col s.Color) {
	ui.Box().Style(s.NoShrink(true), s.Padding(2, 7), s.Radius(999), s.Background(col.Alpha(0.16)), s.BorderWidth(1), s.BorderColor(col.Alpha(0.4)), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
		ui.Text(label).Style(s.FontSize(10), s.FontWeight(700), s.TextColor(col), s.SingleLine(true))
	})
}

type hxBtnVariant int

const (
	hxBtnPrimary hxBtnVariant = iota
	hxBtnSecondary
	hxBtnGhost
	hxBtnDestructive
)

// hxBtn renders a role-styled button matching the active theme palette.
func hxBtn(key, label string, v hxBtnVariant, fn func()) {
	bg, hov, fg, bc := hxGreen, hxGreen.Alpha(0.88), hxOnGreen, s.Transparent
	switch v {
	case hxBtnSecondary:
		bg, hov, fg, bc = hxCardBG, hxCard2BG, hxTextDim, hxBorderL
	case hxBtnGhost:
		bg, hov, fg, bc = s.Transparent, hxRowHov, hxTextDim, s.Transparent
	case hxBtnDestructive:
		bg, hov, fg, bc = hxRed.Alpha(0.16), hxRed.Alpha(0.28), hxRed, hxRed.Alpha(0.5)
	}
	ui.ButtonBase().Key(key).Style(s.Height(30), s.Padding(0, 12), s.Radius(7), s.Background(bg), s.Hover(s.Background(hov)), s.BorderWidth(1), s.BorderColor(bc), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).Children(func() {
		ui.Text(label).Style(s.FontSize(12), s.FontWeight(600), s.TextColor(fg), s.SingleLine(true))
	}).OnClick(fn)
}

// hxPalKindColor maps command palette kinds to badge colors.
func hxPalKindColor(kind string) s.Color {
	switch kind {
	case "CMD":
		return hxGreen
	case "VIEW":
		return hxPurple
	case "DLG":
		return hxCyan
	case "EXP":
		return hxOrange
	default:
		return hxTextDim
	}
}

// hxPaletteFilter filters palette items by label, kind, or keywords (case-insensitive).
func hxPaletteFilter(items []hxPalItem, query string, maxShown int) []hxPalItem {
	q := strings.ToLower(strings.TrimSpace(query))
	out := make([]hxPalItem, 0, min(len(items), maxShown))
	for _, it := range items {
		if q != "" {
			match := strings.Contains(strings.ToLower(it.label), q) || strings.Contains(strings.ToLower(it.kind), q)
			if !match {
				for _, kw := range it.keywords {
					if strings.Contains(strings.ToLower(kw), q) {
						match = true
						break
					}
				}
			}
			if !match {
				continue
			}
		}
		out = append(out, it)
		if maxShown > 0 && len(out) >= maxShown {
			break
		}
	}
	return out
}
