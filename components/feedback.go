// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package components

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/icons"
)

// SegmentOption defines one item in a SegmentedControl.
type SegmentOption struct {
	Key   string
	Label string
}

// Alert renders a contextual banner with a semantic left accent stripe and optional dismiss button.
func Alert(title, message string, tone BadgeTone, onDismiss func()) ui.Element {
	accent := toneAccentColor(tone)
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
			GhostIconButton(icons.Close, "Dismiss", false, onDismiss)
		}
	})
}

// ProgressBar renders a horizontal progress track clamped to [0, 100] with optional label.
func ProgressBar(percent float32, tone BadgeTone, label string) ui.Element {
	if percent < 0 {
		percent = 0
	}
	if percent > 100 {
		percent = 100
	}
	accent := toneAccentColor(tone)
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

// ToggleSwitch renders a pill toggle switch bound to a reactive boolean signal.
func ToggleSwitch(checked *ui.Signal[bool], label string, onChange func(bool)) ui.Element {
	return ui.Row().
		OnClick(func() {
			if checked == nil {
				return
			}
			next := !checked.Peek()
			checked.Set(next)
			if onChange != nil {
				onChange(next)
			}
		}).
		Style(s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorPointer), s.Shrink(0)).
		Children(func() {
			ui.Box().Style(
				s.Width(34),
				s.Height(18),
				s.Radius(9),
				s.Padding(2),
				s.Align(s.Center),
				s.Dynamic(func() s.Attr {
					if checked != nil && checked.Get() {
						return s.Of(s.Background(s.Palette.Accent), s.Justify(s.End))
					}
					return s.Of(s.Background(s.Palette.BorderStrong), s.Justify(s.Start))
				}),
			).Children(func() {
				ui.Box().Style(
					s.Width(14),
					s.Height(14),
					s.Radius(7),
					s.Background(s.Hex("#ffffff")),
				)
			})
			if label != "" {
				ui.Text(label).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
			}
		})
}

// Checkbox renders a crisp checkbox bound to a reactive boolean signal.
func Checkbox(checked *ui.Signal[bool], label string, onChange func(bool)) ui.Element {
	return ui.Row().
		OnClick(func() {
			if checked == nil {
				return
			}
			next := !checked.Peek()
			checked.Set(next)
			if onChange != nil {
				onChange(next)
			}
		}).
		Style(s.Align(s.Center), s.Gap(7), s.Cursor(s.CursorPointer), s.Shrink(0)).
		Children(func() {
			ui.Box().Style(
				s.Width(16),
				s.Height(16),
				s.Radius(4),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderWidth(1),
				s.Dynamic(func() s.Attr {
					if checked != nil && checked.Get() {
						return s.Of(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))
					}
					return s.Of(s.Background(s.Palette.Background), s.BorderColor(s.Palette.BorderStrong))
				}),
			).Children(func() {
				ui.Show(func() bool { return checked != nil && checked.Get() }, func() {
					ui.Icon(icons.Check).Style(s.Width(10), s.Height(10), s.TextColor(s.Hex("#ffffff")))
				})
			})
			if label != "" {
				ui.Text(label).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
			}
		})
}

// SegmentedControl renders a compact segmented option bar bound to active.
func SegmentedControl(options []SegmentOption, active *ui.Signal[string], onChange func(string)) ui.Element {
	return ui.Row().Style(
		s.Padding(2),
		s.Gap(2),
		s.Radius(6),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Align(s.Center),
		s.Shrink(0),
	).Children(func() {
		ui.Dynamic(func() {
			cur := ""
			if active != nil {
				cur = active.Get()
			}
			for _, item := range options {
				opt := item
				isActive := cur == opt.Key
				bg := s.Color{}
				fg := s.Palette.TextMuted
				if isActive {
					bg = s.Palette.Surface
					fg = s.Palette.Text
				}
				ui.ButtonBase().
					Label(opt.Label).
					OnClick(func() {
						if active != nil {
							active.Set(opt.Key)
						}
						if onChange != nil {
							onChange(opt.Key)
						}
					}).
					Style(
						s.Height(22),
						s.Padding(0, 10),
						s.Radius(4),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.Background(bg),
						s.TextColor(fg),
						s.Cursor(s.CursorPointer),
					).
					Children(func() {
						ui.Text(opt.Label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.SingleLine(true))
					})
			}
		})
	})
}

// Avatar renders a circular initials badge with semantic tinting.
func Avatar(initials string, tone BadgeTone, size float32) ui.Element {
	if size <= 0 {
		size = 28
	}
	accent := toneAccentColor(tone)
	return ui.Box().Style(
		s.Width(size),
		s.Height(size),
		s.Radius(size*0.5),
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

func toneAccentColor(tone BadgeTone) s.Color {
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
