// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package dialog provides atomic, zero-sibling-dependency modal dialog styling and
// declarative modal overlays built on MyGo's native ui.DialogBase (providing Escape
// dismiss, backdrop dismiss, modal focus trapping, and focus restoration).
package dialog

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func radPx(base float32) float32 {
	c := ui.Current()
	if c == nil {
		return base
	}
	th := c.Theme()
	if th == nil {
		return base
	}
	if th.Radius <= 0 {
		return 0
	}
	return max(0, base*(th.Radius/4.0))
}

func rad(base float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Radius(radPx(base))
	})
}

// BackdropAlpha is the standardized backdrop scrim opacity for modal dialogs.
const BackdropAlpha = 0.60

var svgClose = ui.MustParseSVG([]byte(
	`<svg viewBox="0 0 16 16"><path d="M4.28 3.22a.75.75 0 0 0-1.06 1.06L6.94 8l-3.72 3.72a.75.75 0 1 0 1.06 1.06L8 9.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L9.06 8l3.72-3.72a.75.75 0 0 0-1.06-1.06L8 6.94z"/></svg>`))

// BackdropColor returns the unified modal backdrop scrim color.
func BackdropColor() s.Color {
	return s.RGBA(0, 0, 0, BackdropAlpha)
}

// ApplyPanelStyle applies standardized chrome to compact alert or form modals.
func ApplyPanelStyle(panel ui.Element, preferredW float32) {
	w := preferredW
	if w <= 0 {
		w = 460
	}
	panel.Role(ui.RoleDialog).Style(
		s.Width(w),
		s.MinWidth(300),
		s.MaxWidth(s.Percent(95)),
		s.MaxHeight(s.Percent(92)),
		s.Padding(16, 20),
		rad(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.42)}),
		s.Overflow(s.Clip),
	)
}

// Config configures a declarative Modal dialog mounted via Render.
type Config struct {
	Open     *ui.Signal[bool]
	Title    string
	Subtitle string
	Width    float32
	Body     func()
	Footer   func()
}

// Render mounts a reactive modal overlay bound to cfg.Open using ui.DialogBase,
// handling Escape key dismiss, backdrop click dismiss, Tab focus trapping, and
// automatic trigger focus restoration.
func Render(cfg Config) {
	if cfg.Open == nil {
		return
	}
	ui.DialogBase(cfg.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Padding(16),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(BackdropColor()),
		)
		panel.Style(s.Gap(12))
		ApplyPanelStyle(panel, cfg.Width)

		if cfg.Title != "" || cfg.Subtitle != "" {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					if cfg.Title != "" {
						ui.Text(cfg.Title).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					}
					if cfg.Subtitle != "" {
						ui.Text(cfg.Subtitle).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					}
				})
				ui.ButtonBase().
					Label("Close dialog").
					Tooltip("Close (Esc)").
					OnClick(func() { cfg.Open.Set(false) }).
					Style(
						s.Width(24), s.Height(24), rad(4),
						s.Align(s.Center), s.Justify(s.Center),
						s.TextColor(s.Palette.TextMuted),
						s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
						s.Cursor(s.CursorPointer), s.Shrink(0),
					).
					Children(func() {
						ui.Icon(svgClose).Style(s.Width(12), s.Height(12))
					})
			})
		}
		if cfg.Body != nil {
			cfg.Body()
		}
		if cfg.Footer != nil {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8)).Children(cfg.Footer)
		}
	})
}
