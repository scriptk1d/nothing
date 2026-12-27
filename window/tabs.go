// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TabColorPreset defines one semantic environment color tag for tab differentiation.
type TabColorPreset struct {
	Hex   string
	Label string
}

// BuiltInTabColorPresets lists the 6 semantic environment badge colors.
var BuiltInTabColorPresets = []TabColorPreset{
	{Hex: "#ef4444", Label: "Red"},
	{Hex: "#f59e0b", Label: "Amber"},
	{Hex: "#10b981", Label: "Emerald"},
	{Hex: "#3b82f6", Label: "Blue"},
	{Hex: "#a855f7", Label: "Violet"},
	{Hex: "#64748b", Label: "Slate"},
}

// TabItem describes one tab in a TabStrip.
type TabItem struct {
	ID       string
	Title    string
	BadgeHex string
	Pinned   bool
	Icon     *ui.SVG
}

// TabStripConfig configures RenderTabStrip callbacks and chrome.
type TabStripConfig struct {
	Tabs        []TabItem
	ActiveID    string
	OnSelect    func(id string)
	OnClose     func(id string)
	OnTogglePin func(id string)
	OnSetColor  func(id, hex string)
	OnNewTab    func()
	RenderRight func()
}

// ReorderPinnedFirst returns a copy of tabs with all pinned tabs grouped cleanly at the left.
func ReorderPinnedFirst(tabs []TabItem) []TabItem {
	pinned := make([]TabItem, 0, len(tabs))
	unpinned := make([]TabItem, 0, len(tabs))
	for _, t := range tabs {
		if t.Pinned {
			pinned = append(pinned, t)
		} else {
			unpinned = append(unpinned, t)
		}
	}
	return append(pinned, unpinned...)
}

// RenderTabStrip renders an ergonomic desktop tab strip with pinned-tab protection,
// semantic environment color dots, right-click context menu, and a new-tab button.
func RenderTabStrip(cfg TabStripConfig) ui.Element {
	ordered := ReorderPinnedFirst(cfg.Tabs)
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Height(32),
		s.Shrink(0),
		s.Padding(0, 6),
		s.Gap(2),
		s.Align(s.Center),
		s.Background(s.Palette.Background),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		for _, item := range ordered {
			t := item
			active := t.ID == cfg.ActiveID
			dotHex := t.BadgeHex
			if dotHex == "" {
				dotHex = "#3b82f6"
			}

			bg := s.Color{}
			textCol := s.Palette.TextMuted
			borderCol := s.Color{}
			if active {
				bg = s.Palette.Surface
				textCol = s.Palette.Text
				borderCol = s.Palette.Border
			}

			ui.Row().
				OnClick(func() {
					if cfg.OnSelect != nil {
						cfg.OnSelect(t.ID)
					}
				}).
				OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerRelease && ev.Button == 2 && !t.Pinned && cfg.OnClose != nil {
						cfg.OnClose(t.ID)
					}
				}).
				ContextMenu(func(m *ui.Menu) {
					if cfg.OnTogglePin != nil {
						lbl := "Pin Tab"
						if t.Pinned {
							lbl = "Unpin Tab"
						}
						m.Item(lbl).OnClick(func() { cfg.OnTogglePin(t.ID) })
					}
					if cfg.OnSetColor != nil {
						m.Submenu("Environment Color", func(sub *ui.Menu) {
							for _, preset := range BuiltInTabColorPresets {
								p := preset
								sub.Item(p.Label).OnClick(func() {
									cfg.OnSetColor(t.ID, p.Hex)
								})
							}
						})
					}
					if !t.Pinned && cfg.OnClose != nil {
						m.Separator()
						m.Item("Close Tab").OnClick(func() { cfg.OnClose(t.ID) })
					}
				}).
				Style(
					s.Height(26),
					s.Padding(0, 8),
					s.Gap(6),
					s.Radius(5),
					s.Align(s.Center),
					s.Background(bg),
					s.BorderWidth(1),
					s.BorderColor(borderCol),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
					s.Cursor(s.CursorPointer),
					s.Shrink(0),
				).
				Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(s.Hex(dotHex)), s.Shrink(0))
					if t.Pinned {
						ui.Icon(svgPin).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.Accent), s.Shrink(0))
					} else if t.Icon != nil {
						ui.Icon(t.Icon).Style(s.Width(11), s.Height(11), s.TextColor(textCol), s.Shrink(0))
					}
					ui.Text(t.Title).Style(
						s.FontSize(11),
						s.FontWeight(s.Medium),
						s.TextColor(textCol),
						s.SingleLine(true),
					)
					if !t.Pinned && cfg.OnClose != nil {
						ui.ButtonBase().
							Label("Close "+t.Title).
							OnClick(func() { cfg.OnClose(t.ID) }).
							Style(
								s.Width(16), s.Height(16), s.Radius(3),
								s.Align(s.Center), s.Justify(s.Center),
								s.TextColor(s.Palette.TextMuted),
								s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Icon(svgClose).Style(s.Width(9), s.Height(9))
							})
					}
				})
		}

		if cfg.OnNewTab != nil {
			ui.ButtonBase().
				Label("New Tab").
				Tooltip("New Tab").
				OnClick(cfg.OnNewTab).
				Style(
					s.Width(24), s.Height(24), s.Radius(4),
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(s.Palette.TextMuted),
					s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
					s.Cursor(s.CursorPointer),
					s.Shrink(0),
				).
				Children(func() {
					ui.Icon(svgPlus).Style(s.Width(11), s.Height(11))
				})
		}

		ui.Spacer()
		if cfg.RenderRight != nil {
			cfg.RenderRight()
		}
	})
}
