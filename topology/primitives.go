// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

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

// Self-contained vector icons and toolbar primitives so package topology can be
// imported atomically with zero sibling dependencies on any other nothing/* package.
var (
	svgGlobe = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M8 1.5a6.5 6.5 0 1 1 0 13 6.5 6.5 0 0 1 0-13zm-.75 1.6A5.02 5.02 0 0 0 3.1 7.25h4.15V3.1zm1.5 0v4.15h4.15A5.02 5.02 0 0 0 8.75 3.1zM3.1 8.75a5.02 5.02 0 0 0 4.15 4.15V8.75H3.1zm5.65 0v4.15a5.02 5.02 0 0 0 4.15-4.15H8.75z"/></svg>`))
	svgArrowLeft = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M7.25 3.25 2.5 8l4.75 4.75 1.06-1.06-2.94-2.94H13.5v-1.5H5.37l2.94-2.94z"/></svg>`))
	svgArrowRight = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M8.75 3.25 7.69 4.31l2.94 2.94H2.5v1.5h8.13l-2.94 2.94 1.06 1.06L13.5 8z"/></svg>`))
	svgRefresh = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M8 2.5a5.5 5.5 0 0 1 4.66 2.58V3h1.5v4.5H9.66V6h2.06A4 4 0 1 0 12 8.5h1.5A5.5 5.5 0 1 1 8 2.5z"/></svg>`))
	svgClose = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M4.28 3.22a.75.75 0 0 0-1.06 1.06L6.94 8l-3.72 3.72a.75.75 0 1 0 1.06 1.06L8 9.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L9.06 8l3.72-3.72a.75.75 0 0 0-1.06-1.06L8 6.94z"/></svg>`))
	svgCheck = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5L6.5 11.5L12.5 4.5"/></svg>`))
	svgSearch = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M6.75 2a4.75 4.75 0 1 0 2.97 8.46l3.16 3.16a.75.75 0 1 0 1.06-1.06l-3.16-3.16A4.75 4.75 0 0 0 6.75 2zm-3.25 4.75a3.25 3.25 0 1 1 6.5 0 3.25 3.25 0 0 1-6.5 0z"/></svg>`))
)

func topoPrimaryBtnSM(label string, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(24), s.Padding(0, 9), rad(4),
		s.FontSize(11), s.FontWeight(s.Semibold),
		s.Background(s.Palette.Accent),
		s.BorderWidth(1), s.BorderColor(s.Palette.Accent),
		s.TextColor(s.Palette.AccentText),
		s.Hover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover)),
		s.Cursor(s.CursorPointer), s.Shrink(0),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

func topoSecondaryBtnSM(label string, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(24), s.Padding(0, 9), rad(4),
		s.FontSize(11), s.FontWeight(s.Medium),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.TextColor(s.Palette.Text),
		s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
		s.Cursor(s.CursorPointer), s.Shrink(0),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

func topoDangerBtnSM(label string, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(24), s.Padding(0, 9), rad(4),
		s.FontSize(11), s.FontWeight(s.Semibold),
		s.Background(s.Hex("#DC2626")),
		s.BorderWidth(1), s.BorderColor(s.Hex("#DC2626")),
		s.TextColor(s.Hex("#FFFFFF")),
		s.Hover(s.Opacity(0.88)),
		s.Cursor(s.CursorPointer), s.Shrink(0),
	)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn
}

func topoChipBtn(text, tip string, active bool, onClick func()) ui.Element {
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
			s.Height(24), s.Padding(0, 8), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorPointer), s.Shrink(0),
		)
	if onClick != nil {
		btn = btn.OnClick(onClick)
	}
	return btn.Children(func() {
		ui.Text(text).Style(s.FontSize(11), s.FontWeight(weight), s.TextColor(fg), s.SingleLine(true))
	})
}

func topoGhostIconBtn(icon *ui.SVG, labelAndTip string, active bool, onClick func()) ui.Element {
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
			s.Width(24), s.Height(24), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.TextColor(fg),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer), s.Shrink(0),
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

func topoSearchInput(querySig *ui.Signal[string], placeholder string) ui.Element {
	return ui.Row().Style(
		s.Width(s.Fill), s.MinWidth(0), s.Height(26),
		s.Padding(0, 4, 0, 7), s.Gap(5), s.Align(s.Center), rad(5),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
	).Children(func() {
		ui.Icon(svgSearch).Style(s.Width(11.5), s.Height(11.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
		inp := ui.TextInputBase(querySig).
			Placeholder(placeholder).
			OnTextKey(func(tk ui.TextKey) bool {
				if tk.Key == ui.KeyEscape && querySig != nil && querySig.Peek() != "" {
					tk.SetText("")
					querySig.Set("")
					return true
				}
				return false
			})
		inp.Style(
			s.Grow(1), s.Basis(0), s.MinWidth(0), s.FontSize(11),
			s.BorderWidth(0), s.Background(s.Transparent), s.Padding(0),
		)
		inp.FocusRing(false)
		ui.Show(func() bool { return querySig != nil && querySig.Get() != "" }, func() {
			topoGhostIconBtn(svgClose, "Clear (Esc)", false, func() {
				if querySig != nil {
					querySig.Set("")
				}
			})
		})
	})
}

func topoEmptyState(icon *ui.SVG, title, hint string, action func()) {
	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.Padding(20, 16), s.Gap(8),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		if icon != nil {
			ui.Icon(icon).Style(s.Width(24), s.Height(24), s.TextColor(s.Palette.TextMuted), s.Opacity(0.75))
		}
		if title != "" {
			ui.Text(title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		}
		if hint != "" {
			ui.Text(hint).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		}
		if action != nil {
			topoPrimaryBtnSM("+ Node", action)
		}
	})
}
