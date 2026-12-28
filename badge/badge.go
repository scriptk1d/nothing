// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package badge provides atomic, zero-sibling-dependency status badges, tinted count
// pills, and initials avatars for MyGo applications.
package badge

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

// Tone selects semantic foreground and border colors for badges and avatars.
type Tone string

const (
	ToneNeutral Tone = "neutral"
	ToneAccent  Tone = "accent"
	ToneSuccess Tone = "success"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

// ToneColor maps a semantic Tone to its s.Color token.
func ToneColor(tone Tone) s.Color {
	switch tone {
	case ToneAccent:
		return s.Palette.Accent
	case ToneSuccess:
		return s.Hex("#34d399")
	case ToneWarning:
		return s.Hex("#fbbf24")
	case ToneDanger:
		return s.Hex("#f87171")
	default:
		return s.Hex("#94a3b8")
	}
}

// Status renders a compact 20px semantic pill tag with a leading indicator dot.
func Status(label string, tone Tone) ui.Element {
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
		rad(10),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(border),
		s.Shrink(0),
	).Children(func() {
		ui.Box().Style(s.Width(6), s.Height(6), rad(3), s.Background(dot), s.Shrink(0))
		ui.Text(label).Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(fg), s.SingleLine(true))
	})
}

// Pill renders a compact tinted label/count badge without an indicator dot.
func Pill(label string, tone Tone) ui.Element {
	col := ToneColor(tone)
	return ui.Box().Style(
		s.Height(18),
		s.Padding(0, 6),
		rad(4),
		s.Background(col.Alpha(0.16)),
		s.BorderWidth(1),
		s.BorderColor(col.Alpha(0.45)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Shrink(0),
	).Children(func() {
		ui.Text(label).Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(col), s.SingleLine(true))
	})
}

// Avatar renders a circular initials badge (or sharp square when Theme.Radius <= 0) with semantic tinting.
func Avatar(initials string, tone Tone, size float32) ui.Element {
	if size <= 0 {
		size = 28
	}
	accent := ToneColor(tone)
	return ui.Box().Style(
		s.Width(size),
		s.Height(size),
		s.Dynamic(func() s.Attr {
			if radPx(4) <= 0 {
				return s.Radius(0)
			}
			return s.Radius(size * 0.5)
		}),
		s.Background(accent.Alpha(0.18)),
		s.BorderWidth(1),
		s.BorderColor(accent.Alpha(0.55)),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Shrink(0),
	).Children(func() {
		ui.Text(initials).Style(s.FontSize(size*0.38), s.FontWeight(s.Semibold), s.TextColor(accent), s.SingleLine(true))
	})
}
