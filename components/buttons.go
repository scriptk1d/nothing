// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PrimaryButton renders a standardized solid accent CTA button (28px modal footer height).
func PrimaryButton[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(28),
		s.Padding(0, 12),
		s.Radius(5),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.Background(s.Palette.Accent),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover)),
		s.Cursor(s.CursorPointer),
		s.Shrink(0),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

// PrimaryButtonSM renders a compact solid accent button (24px toolbar height).
func PrimaryButtonSM[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(24),
		s.Padding(0, 9),
		s.Radius(4),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.Background(s.Palette.Accent),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover)),
		s.Cursor(s.CursorPointer),
		s.Shrink(0),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

// SecondaryButton renders a standardized neutral-outlined secondary button (28px modal footer height).
func SecondaryButton[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(28),
		s.Padding(0, 12),
		s.Radius(5),
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.BorderStrong),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
		s.Cursor(s.CursorPointer),
		s.Shrink(0),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

// SecondaryButtonSM renders a compact neutral-outlined button (24px toolbar height).
func SecondaryButtonSM[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(24),
		s.Padding(0, 9),
		s.Radius(4),
		s.FontSize(11),
		s.FontWeight(s.Medium),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.BorderStrong),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
		s.Cursor(s.CursorPointer),
		s.Shrink(0),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

// DangerButton renders a solid semantic-danger CTA button (28px modal footer height)
// with high-contrast white text on the danger fill.
func DangerButton[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(28),
		s.Padding(0, 12),
		s.Radius(5),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.Background(s.Hex("#DC2626")),
		s.BorderWidth(1),
		s.BorderColor(s.Hex("#DC2626")),
		s.TextColor(s.Hex("#FFFFFF")),
		s.Hover(s.Opacity(0.88)),
		s.Cursor(s.CursorPointer),
		s.Shrink(0),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

// DangerButtonSM renders a compact semantic-danger button (24px toolbar height).
func DangerButtonSM[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(24),
		s.Padding(0, 9),
		s.Radius(4),
		s.FontSize(11),
		s.FontWeight(s.Semibold),
		s.Background(s.Hex("#DC2626")),
		s.BorderWidth(1),
		s.BorderColor(s.Hex("#DC2626")),
		s.TextColor(s.Hex("#FFFFFF")),
		s.Hover(s.Opacity(0.88)),
		s.Cursor(s.CursorPointer),
		s.Shrink(0),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

// ChipButton renders a compact clickable pill chip with an explicit border so presets,
// scope filters, and toggles are clearly distinguishable from static labels.
func ChipButton(text, tip string, active bool, onClick func()) ui.Element {
	fg := s.Palette.Text
	bg := s.Palette.Background
	border := s.Palette.Border
	weight := s.Regular
	if active {
		fg = s.Palette.Accent
		bg = s.Palette.SurfaceHover
		border = s.Palette.Accent
		weight = s.Semibold
	}
	btn := ui.ButtonBase().
		Label(text).
		Tooltip(tip).
		Style(
			s.Height(24),
			s.Padding(0, 8),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(4),
			s.Background(bg),
			s.BorderWidth(1),
			s.BorderColor(border),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn.Children(func() {
		ui.Text(text).Style(
			s.FontSize(11),
			s.FontWeight(weight),
			s.TextColor(fg),
			s.SingleLine(true),
		)
	})
}

// GhostIconButton renders a borderless 24x24 icon action button with tooltip.
func GhostIconButton(icon *ui.SVG, labelAndTip string, active bool, onClick func()) ui.Element {
	fg := s.Palette.TextMuted
	bg := s.Transparent
	if active {
		fg = s.Palette.Accent
		bg = s.Palette.SurfaceHover
	}
	btn := ui.ButtonBase().
		Label(labelAndTip).
		Tooltip(labelAndTip).
		Style(
			s.Width(24),
			s.Height(24),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(4),
			s.Background(bg),
			s.TextColor(fg),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(13.5), s.Height(13.5))
		}
	})
}

// GhostPillButton renders a compact borderless text/status pill.
func GhostPillButton(text, tip string, active bool, onClick func()) ui.Element {
	fg := s.Palette.TextMuted
	bg := s.Transparent
	weight := s.Regular
	if active {
		fg = s.Palette.Accent
		bg = s.Palette.SurfaceHover
		weight = s.Semibold
	}
	btn := ui.ButtonBase().
		Label(text).
		Tooltip(tip).
		Style(
			s.Height(21),
			s.Padding(0, 7),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(4),
			s.Background(bg),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn.Children(func() {
		ui.Text(text).Style(
			s.FontSize(11),
			s.FontWeight(weight),
			s.TextColor(fg),
			s.SingleLine(true),
		)
	})
}

// GhostIconTextPillButton renders a compact borderless toolbar pill combining a vector icon and text.
func GhostIconTextPillButton(icon *ui.SVG, text, tip string, active bool, onClick func()) ui.Element {
	fg := s.Palette.TextMuted
	bg := s.Transparent
	weight := s.Regular
	if active {
		fg = s.Palette.Accent
		bg = s.Palette.SurfaceHover
		weight = s.Semibold
	}
	btn := ui.ButtonBase().
		Label(text).
		Tooltip(tip).
		Style(
			s.Height(21),
			s.Padding(0, 7),
			s.Gap(4),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(4),
			s.Background(bg),
			s.TextColor(fg),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn.Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(11.5), s.Height(11.5), s.TextColor(fg), s.Shrink(0))
		}
		ui.Text(text).Style(
			s.FontSize(11),
			s.FontWeight(weight),
			s.TextColor(fg),
			s.SingleLine(true),
		)
	})
}
