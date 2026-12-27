// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package feedback provides atomic, zero-sibling-dependency status banners, progress bars,
// ISO 9241-115 progressive-disclosure info popovers, empty states, and loading skeletons
// for MyGo applications.
package feedback

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tone selects semantic accent coloring for alerts and progress indicators.
type Tone string

const (
	ToneNeutral Tone = "neutral"
	ToneAccent  Tone = "accent"
	ToneSuccess Tone = "success"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

var (
	svgInfo = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M8 1.4a6.6 6.6 0 1 0 0 13.2A6.6 6.6 0 0 0 8 1.4zM8 0a8 8 0 1 1 0 16A8 8 0 0 1 8 0zm-.75 6.8h1.5v5h-1.5v-5zm0-2.5h1.5v1.5h-1.5V4.3z"/></svg>`))
	svgClose = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M4.28 3.22a.75.75 0 0 0-1.06 1.06L6.94 8l-3.72 3.72a.75.75 0 1 0 1.06 1.06L8 9.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L9.06 8l3.72-3.72a.75.75 0 0 0-1.06-1.06L8 6.94z"/></svg>`))
)

func toneColor(tone Tone) s.Color {
	switch tone {
	case ToneSuccess:
		return s.Hex("#34d399")
	case ToneWarning:
		return s.Hex("#fbbf24")
	case ToneDanger:
		return s.Hex("#f87171")
	case ToneAccent:
		return s.Palette.Accent
	default:
		return s.Hex("#94a3b8")
	}
}

func closeIconButton(tip string, onClick func()) ui.Element {
	return ui.ButtonBase().
		Label(tip).
		Tooltip(tip).
		OnClick(onClick).
		Style(
			s.Width(22), s.Height(22), s.Radius(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer), s.Shrink(0),
		).
		Children(func() {
			ui.Icon(svgClose).Style(s.Width(12), s.Height(12))
		})
}

// Alert renders a contextual banner with a semantic left accent stripe and optional dismiss button.
func Alert(title, message string, tone Tone, onDismiss func()) ui.Element {
	accent := toneColor(tone)
	return ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(10, 12),
		s.Gap(10),
		s.Radius(6),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(accent.Alpha(0.10)),
		s.BorderWidth(1, 1, 1, 3),
		s.BorderColor(accent.Alpha(0.45)),
	).Children(func() {
		ui.Column().Style(s.Gap(2), s.MinWidth(0), s.Grow(1)).Children(func() {
			if title != "" {
				ui.Text(title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(accent))
			}
			if message != "" {
				ui.Text(message).Style(s.FontSize(11), s.TextColor(s.Palette.Text))
			}
		})
		if onDismiss != nil {
			closeIconButton("Dismiss", onDismiss)
		}
	})
}

// Progress renders a horizontal progress track clamped to [0, 100] with optional label.
func Progress(percent float32, tone Tone, label string) ui.Element {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	accent := toneColor(tone)
	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		if label != "" {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
				ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				ui.Text(fmt.Sprintf("%.0f%%", percent)).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
			})
		}
		ui.Box().Style(
			s.Width(s.Fill),
			s.Height(6),
			s.Radius(3),
			s.Background(s.Palette.Border),
			s.Overflow(s.Clip),
		).Children(func() {
			ui.Box().Style(
				s.Width(s.Percent(percent)),
				s.Height(s.Fill),
				s.Radius(3),
				s.Background(accent),
			)
		})
	})
}

// InfoPopover renders an unobtrusive 18x18 info icon button implementing ISO 9241-115:2024
// progressive disclosure: contextual help stays out of the primary visual field until hovered or clicked.
func InfoPopover(title string, helpTextFn func() string) ui.Element {
	if title == "" {
		title = "More Info"
	}
	openSig := ui.NewSignal(false)
	btn := ui.ButtonBase().
		Label(title).
		Tooltip(func() string {
			if helpTextFn == nil {
				return ""
			}
			return helpTextFn()
		}).
		OnClick(func() {
			openSig.Update(func(v bool) bool { return !v })
		}).
		Style(
			s.Width(18),
			s.Height(18),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(9),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Accent)),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		).
		Children(func() {
			ui.Icon(svgInfo).Style(s.Width(12), s.Height(12))
		})

	ui.Popover(btn, openSig, func(panel ui.Element) {
		panel.Style(
			s.MaxWidth(320),
			s.Padding(10, 12),
			s.Radius(6),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
			s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.35)}),
		)
		ui.Column().Style(s.Gap(6), s.Width(s.Fill), s.MinWidth(0)).Children(func() {
			ui.Row().Style(s.Justify(s.SpaceBetween), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Text(title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
				closeIconButton("Close", func() {
					openSig.Set(false)
				})
			})
			ui.Text(func() string {
				if helpTextFn == nil {
					return ""
				}
				return helpTextFn()
			}).Style(s.FontSize(11), s.TextColor(s.Palette.Text), s.Width(s.Fill))
		})
	})
	return btn
}

// EmptyState renders a centered empty-state placeholder with optional icon, title, hint, and CTA slot.
func EmptyState(icon *ui.SVG, title, hint string, action func()) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12, 16),
		s.Gap(6),
		s.Align(s.Center),
		s.Justify(s.Center),
	).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(22), s.Height(22), s.TextColor(s.Palette.TextMuted), s.Opacity(0.7))
		}
		if title != "" {
			ui.Text(title).Style(
				s.FontSize(12),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
			)
		}
		if hint != "" {
			ui.Text(hint).Style(
				s.FontSize(11),
				s.TextColor(s.Palette.TextMuted),
			)
		}
		if action != nil {
			ui.Row().Style(s.Padding(4, 0, 0, 0)).Children(action)
		}
	})
}

// Skeleton renders a subtle rounded placeholder block for pending/loading content.
func Skeleton(width, height, radius float32) ui.Element {
	if height <= 0 {
		height = 14
	}
	if radius <= 0 {
		radius = 4
	}
	wAttr := s.Width(s.Fill)
	if width > 0 {
		wAttr = s.Width(width)
	}
	return ui.Box().Style(
		wAttr,
		s.Height(height),
		s.Radius(radius),
		s.Background(s.Palette.SurfaceHover),
	)
}
