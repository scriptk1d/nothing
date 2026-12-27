// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Card renders a standardized surface container with subtle border, 8px radius, and 12px padding.
func Card(children func(), extraStyle ...s.Attr) ui.Element {
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Padding(12),
		s.Gap(8),
		s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	}
	attrs = append(attrs, extraStyle...)
	return ui.Column().Style(attrs...).Children(children)
}

// SectionHeader renders an aligned header row with an optional icon, title, subtitle, and trailing actions.
func SectionHeader(icon *ui.SVG, title, subtitle string, trailing func()) ui.Element {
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

// BadgeTone selects semantic foreground/background accents for StatusBadge.
type BadgeTone string

const (
	ToneNeutral BadgeTone = "neutral"
	ToneAccent  BadgeTone = "accent"
	ToneSuccess BadgeTone = "success"
	ToneWarning BadgeTone = "warning"
	ToneDanger  BadgeTone = "danger"
)

// StatusBadge renders a compact semantic pill tag with a leading indicator dot.
func StatusBadge(label string, tone BadgeTone) ui.Element {
	dot := s.Palette.TextMuted
	fg := s.Palette.Text
	border := s.Palette.Border
	switch tone {
	case ToneAccent:
		dot = s.Palette.Accent
		fg = s.Palette.Accent
		border = s.Palette.Accent.Alpha(0.55)
	case ToneSuccess:
		dot = s.Palette.Success
		fg = s.Palette.Success
		border = s.Palette.Success.Alpha(0.55)
	case ToneWarning:
		dot = s.Palette.Warning
		fg = s.Palette.Warning
		border = s.Palette.Warning.Alpha(0.55)
	case ToneDanger:
		dot = s.Palette.Danger
		fg = s.Palette.Danger
		border = s.Palette.Danger.Alpha(0.55)
	}
	return ui.Row().Style(
		s.Height(20),
		s.Padding(0, 7),
		s.Gap(5),
		s.Align(s.Center),
		s.Radius(10),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Shrink(0),
	).Children(func() {
		ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dot), s.Shrink(0))
		ui.Text(label).Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(fg), s.SingleLine(true))
	})
}
