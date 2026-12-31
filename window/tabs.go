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

type draggedTabPayload struct {
	TabID string
}

// TabItem describes one tab in a TabStrip.
type TabItem struct {
	ID       string
	Title    string
	BadgeHex string
	Pinned   bool
	Dirty    bool
	Icon     *ui.SVG
}

// TabStripConfig configures RenderTabStrip callbacks and chrome.
type TabStripConfig struct {
	Tabs          []TabItem
	ActiveID      string
	OnSelect      func(id string)
	OnClose       func(id string)
	OnCloseOthers func(keepID string)
	OnCloseRight  func(fromID string)
	OnDuplicate   func(id string)
	OnDetachTab   func(id string)
	OnMove        func(fromID, toID string)
	OnTogglePin   func(id string)
	OnSetColor    func(id, hex string)
	OnNewTab      func()
	RenderRight   func()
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

// MoveTab reorders fromID to the position of toID while preserving the pinned-first invariant.
// Moving across the pinned/unpinned boundary is a safe no-op unless both share Pinned state.
func MoveTab(tabs []TabItem, fromID, toID string) []TabItem {
	ordered := ReorderPinnedFirst(tabs)
	if fromID == "" || toID == "" || fromID == toID {
		return ordered
	}
	fromIdx, toIdx := -1, -1
	for i, t := range ordered {
		if t.ID == fromID {
			fromIdx = i
		}
		if t.ID == toID {
			toIdx = i
		}
	}
	if fromIdx < 0 || toIdx < 0 {
		return ordered
	}
	if ordered[fromIdx].Pinned != ordered[toIdx].Pinned {
		return ordered
	}
	moved := ordered[fromIdx]
	without := make([]TabItem, 0, len(ordered)-1)
	for i, t := range ordered {
		if i != fromIdx {
			without = append(without, t)
		}
	}
	out := make([]TabItem, 0, len(ordered))
	out = append(out, without[:toIdx]...)
	out = append(out, moved)
	out = append(out, without[toIdx:]...)
	return out
}

// CloseOtherTabs returns a slice keeping keepID and all pinned tabs, closing other unpinned tabs.
func CloseOtherTabs(tabs []TabItem, keepID string) []TabItem {
	ordered := ReorderPinnedFirst(tabs)
	out := make([]TabItem, 0, len(ordered))
	for _, t := range ordered {
		if t.Pinned || t.ID == keepID {
			out = append(out, t)
		}
	}
	return out
}

// CloseTabsToRight closes all unpinned tabs positioned strictly to the right of fromID.
func CloseTabsToRight(tabs []TabItem, fromID string) []TabItem {
	ordered := ReorderPinnedFirst(tabs)
	seen := false
	out := make([]TabItem, 0, len(ordered))
	for _, t := range ordered {
		if !seen {
			out = append(out, t)
			if t.ID == fromID {
				seen = true
			}
			continue
		}
		if t.Pinned {
			out = append(out, t)
		}
	}
	return out
}

// RenderTabStrip renders an ergonomic desktop tab strip with pinned-tab protection,
// semantic environment color dots, left/right arrow step-reordering, vertical drag tear-off
// to floating/OS windows, rich right-click context menu, and a new-tab button.
func RenderTabStrip(cfg TabStripConfig) ui.Element {
	ordered := ReorderPinnedFirst(cfg.Tabs)
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Height(32),
		s.Shrink(0),
		s.Padding(0, 6),
		s.Gap(4),
		s.Align(s.Center),
		s.Overflow(s.Clip),
		s.Background(s.Palette.Background),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Height(s.Fill),
			s.Gap(3),
			s.Align(s.Center),
			s.Overflow(s.Clip),
		).Children(func() {
			for idx, item := range ordered {
				i := idx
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
					borderCol = s.Palette.Accent.Alpha(0.55)
				}

				var tearArmed bool
				var tearTriggered bool
				var pressWinX, pressWinY float32

				tabRow := ui.Row()
				if cfg.OnMove != nil || (cfg.OnDetachTab != nil && !t.Pinned) {
					tabRow.Drag(draggedTabPayload{TabID: t.ID})
					if cfg.OnMove != nil {
						tabRow.OnDrop(func(d draggedTabPayload, _ ui.Point) {
							if d.TabID != "" && d.TabID != t.ID {
								cfg.OnMove(d.TabID, t.ID)
							}
						})
					}
					if cfg.OnDetachTab != nil && !t.Pinned {
						tabRow.OnDragMissed(func(at ui.Point) {
							if !tearTriggered && absF32(at.Y-pressWinY) > 26 {
								tearTriggered = true
								tearArmed = false
								cfg.OnDetachTab(t.ID)
							}
						})
					}
				}
				tabRow.
					Focusable().
					OnKey(func(ev ui.KeyEvent) bool {
						if (ev.Mods&(ui.Ctrl|ui.Shift)) == (ui.Ctrl|ui.Shift) && cfg.OnMove != nil {
							if ev.Key == ui.KeyLeft && i-1 >= 0 && ordered[i-1].Pinned == t.Pinned {
								cfg.OnMove(t.ID, ordered[i-1].ID)
								return true
							}
							if ev.Key == ui.KeyRight && i+1 < len(ordered) && ordered[i+1].Pinned == t.Pinned {
								cfg.OnMove(t.ID, ordered[i+1].ID)
								return true
							}
						}
						if ev.Mods&ui.Ctrl != 0 && ev.Key == ui.KeyW && !t.Pinned && cfg.OnClose != nil {
							cfg.OnClose(t.ID)
							return true
						}
						if (ev.Key == ui.KeyEnter || ev.Key == ui.KeySpace) && cfg.OnSelect != nil {
							cfg.OnSelect(t.ID)
							return true
						}
						return false
					}).
					OnClick(func() {
						if cfg.OnSelect != nil {
							cfg.OnSelect(t.ID)
						}
					}).
					OnPointer(func(ev ui.PointerEvent) {
						switch ev.Kind {
						case ui.PointerPress:
							if ev.Button == 0 {
								tearArmed = true
								tearTriggered = false
								pressWinX = ev.Window.X
								pressWinY = ev.Window.Y
							}
						case ui.PointerMove:
							if tearArmed && !tearTriggered {
								dy := ev.Window.Y - pressWinY
								dx := ev.Window.X - pressWinX
								if cfg.OnDetachTab != nil && !t.Pinned && (dy > 34 || dy < -30) {
									tearTriggered = true
									tearArmed = false
									cfg.OnDetachTab(t.ID)
									return
								}
								if cfg.OnMove != nil {
									if dx > 72 && i+1 < len(ordered) && ordered[i+1].Pinned == t.Pinned {
										pressWinX = ev.Window.X
										cfg.OnMove(t.ID, ordered[i+1].ID)
									} else if dx < -72 && i-1 >= 0 && ordered[i-1].Pinned == t.Pinned {
										pressWinX = ev.Window.X
										cfg.OnMove(t.ID, ordered[i-1].ID)
									}
								}
							}
						case ui.PointerRelease:
							tearArmed = false
							if ev.Button == 2 && !t.Pinned && cfg.OnClose != nil {
								cfg.OnClose(t.ID)
							}
						case ui.PointerCancel:
							tearArmed = false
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
						if cfg.OnDuplicate != nil {
							m.Item("Duplicate Tab").OnClick(func() { cfg.OnDuplicate(t.ID) })
						}
						if cfg.OnDetachTab != nil && !t.Pinned {
							m.Item("Pop Out Tab to Window").OnClick(func() { cfg.OnDetachTab(t.ID) })
						}
						if cfg.OnMove != nil {
							if i > 0 && ordered[i-1].Pinned == t.Pinned {
								prevID := ordered[i-1].ID
								m.Item("Move Tab Left").OnClick(func() { cfg.OnMove(t.ID, prevID) })
							}
							if i+1 < len(ordered) && ordered[i+1].Pinned == t.Pinned {
								nextID := ordered[i+1].ID
								m.Item("Move Tab Right").OnClick(func() { cfg.OnMove(t.ID, nextID) })
							}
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
						hasCloseActions := (!t.Pinned && cfg.OnClose != nil) || cfg.OnCloseOthers != nil || cfg.OnCloseRight != nil
						if hasCloseActions {
							m.Separator()
						}
						if !t.Pinned && cfg.OnClose != nil {
							m.Item("Close Tab").OnClick(func() { cfg.OnClose(t.ID) })
						}
						if cfg.OnCloseOthers != nil {
							m.Item("Close Other Tabs").OnClick(func() { cfg.OnCloseOthers(t.ID) })
						}
						if cfg.OnCloseRight != nil {
							m.Item("Close Tabs to the Right").OnClick(func() { cfg.OnCloseRight(t.ID) })
						}
					}).
					Style(
						s.Height(26),
						s.Padding(0, 8),
						s.Gap(6),
						rad(5),
						s.Align(s.Center),
						s.Background(bg),
						s.BorderWidth(1),
						s.BorderColor(borderCol),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						s.Cursor(s.CursorPointer),
						s.Shrink(0),
					).
					Children(func() {
						ui.Box().Style(s.Width(7), s.Height(7), rad(4), s.Background(s.Hex(dotHex)), s.Shrink(0))
						if t.Pinned {
							ui.Icon(svgPin).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.Accent), s.Shrink(0))
						} else if t.Icon != nil {
							ui.Icon(t.Icon).Style(s.Width(11), s.Height(11), s.TextColor(textCol), s.Shrink(0))
						}
						label := t.Title
						if t.Dirty {
							label += " *"
						}
						ui.Text(label).Style(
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
									s.Width(16), s.Height(16), rad(3),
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
		})

		if cfg.OnNewTab != nil {
			ui.ButtonBase().
				Label("New Tab").
				Tooltip("New Tab").
				OnClick(cfg.OnNewTab).
				Style(
					s.Width(24), s.Height(24), rad(4),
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
