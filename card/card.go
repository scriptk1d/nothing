// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package card provides atomic, zero-sibling-dependency surface containers, section
// headers, KPI metric tiles, and labeled dividers for MyGo applications.
package card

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

// Card renders a standardized surface container with subtle border, theme-scaled radius, and 12px padding.
func Card(children func(), extraStyle ...s.Attr) ui.Element {
	el := ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12),
		s.Gap(8),
		rad(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	)
	if len(extraStyle) > 0 {
		el.Style(extraStyle...)
	}
	return el.Children(children)
}

// Header renders an aligned section header row with an optional icon, title, subtitle, and trailing actions.
func Header(icon *ui.SVG, title, subtitle string, trailing func()) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Gap(8),
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Grow(1), s.MinWidth(0)).Children(func() {
			if icon != nil {
				ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent), s.Shrink(0))
			}
			ui.Column().Style(s.Gap(1), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Text(title).Style(
					s.FontSize(12.5),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Text),
					s.SingleLine(true),
				)
				if subtitle != "" {
					ui.Text(subtitle).Style(
						s.FontSize(10.5),
						s.TextColor(s.Palette.TextMuted),
						s.SingleLine(true),
					)
				}
			})
		})
		if trailing != nil {
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Shrink(0)).Children(trailing)
		}
	})
}

// Divider renders a subtle horizontal rule with an optional centered label.
func Divider(label string) ui.Element {
	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
		if label != "" {
			ui.Text(label).Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
		}
	})
}

// Metric renders a compact KPI dashboard tile displaying a label, primary value, and hint line.
func Metric(label, value, hint string, accent s.Color) ui.Element {
	if !accent.IsSet() {
		accent = s.Palette.Accent
	}
	return Card(func() {
		ui.Text(label).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		ui.Text(value).Style(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(accent), s.SingleLine(true))
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
	}, s.Gap(4))
}
