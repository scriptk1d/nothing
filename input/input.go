// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package input provides atomic, zero-sibling-dependency ISO 9241-115 form controls
// for MyGo: Escape-to-clear Search inputs, revealable Password inputs, Toggle switches,
// Checkboxes, Segmented controls, and Labeled fields.
package input

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	svgSearch = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M6.75 2a4.75 4.75 0 1 0 2.97 8.46l3.16 3.16a.75.75 0 1 0 1.06-1.06l-3.16-3.16A4.75 4.75 0 0 0 6.75 2zm-3.25 4.75a3.25 3.25 0 1 1 6.5 0 3.25 3.25 0 0 1-6.5 0z"/></svg>`))
	svgClose = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M4.28 3.22a.75.75 0 0 0-1.06 1.06L6.94 8l-3.72 3.72a.75.75 0 1 0 1.06 1.06L8 9.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L9.06 8l3.72-3.72a.75.75 0 0 0-1.06-1.06L8 6.94z"/></svg>`))
	svgCheck = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5L6.5 11.5L12.5 4.5"/></svg>`))
	svgEye = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M8 3C4.36 3 1.58 5.46.6 8c.98 2.54 3.76 5 7.4 5s6.42-2.46 7.4-5c-.98-2.54-3.76-5-7.4-5zm0 8.2A3.2 3.2 0 1 1 8 4.8a3.2 3.2 0 0 1 0 6.4zm0-5A1.8 1.8 0 1 0 8 9.8 1.8 1.8 0 0 0 8 6.2z"/></svg>`))
	svgEyeOff = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M2.22 1.72a.75.75 0 0 0-1.06 1.06l2.03 2.03C1.96 5.72 1.05 6.84.6 8c.98 2.54 3.76 5 7.4 5 1.48 0 2.83-.41 3.99-1.08l1.79 1.79a.75.75 0 1 0 1.06-1.06zM8 11.2A3.2 3.2 0 0 1 4.8 8c0-.53.13-1.03.36-1.47l1.15 1.15a1.8 1.8 0 0 0 2.01 2.01l1.15 1.15c-.44.23-.94.36-1.47.36zM8 3c-1.15 0-2.22.25-3.18.68l1.23 1.23A3.2 3.2 0 0 1 11.2 8c0 .69-.22 1.33-.59 1.85l1.88 1.88C13.79 10.74 14.82 9.45 15.4 8c-.98-2.54-3.76-5-7.4-5z"/></svg>`))
)

// SearchOptions customizes Search behavior, icons, and labels.
type SearchOptions struct {
	Placeholder   func() string
	ClearTooltip  string
	SearchIcon    *ui.SVG
	ClearIcon     *ui.SVG
	OnSubmit      func()
	TrailingExtra func()
}

// Search renders a low-friction search/filter input with a leading search icon,
// Escape-to-clear and Enter-to-submit bindings, and an automatic 1-click clear button.
func Search(querySig *ui.Signal[string], opts SearchOptions) ui.Element {
	clearTip := opts.ClearTooltip
	if clearTip == "" {
		clearTip = "Clear (Esc)"
	}
	leadIcon := opts.SearchIcon
	if leadIcon == nil {
		leadIcon = svgSearch
	}
	clearIcon := opts.ClearIcon
	if clearIcon == nil {
		clearIcon = svgClose
	}
	return ui.Row().Style(
		s.Gap(4),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.MinWidth(0),
	).Children(func() {
		ui.Row().Style(
			s.Grow(1),
			s.Basis(0),
			s.MinWidth(0),
			s.Height(26),
			s.Padding(0, 4, 0, 7),
			s.Gap(5),
			s.Align(s.Center),
			s.Radius(5),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		).Children(func() {
			ui.Icon(leadIcon).Style(s.Width(11.5), s.Height(11.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
			inp := ui.TextInput(querySig).
				Placeholder(func() string {
					if opts.Placeholder == nil {
						return ""
					}
					return opts.Placeholder()
				}).
				OnTextKey(func(tk ui.TextKey) bool {
					if tk.Key == ui.KeyEscape && querySig != nil && querySig.Peek() != "" {
						tk.SetText("")
						querySig.Set("")
						return true
					}
					return false
				})
			if opts.OnSubmit != nil {
				inp.OnSubmit(opts.OnSubmit)
			}
			inp.Style(
				s.Grow(1),
				s.Basis(0),
				s.MinWidth(0),
				s.FontSize(11),
				s.BorderWidth(0),
				s.Background(s.Transparent),
				s.Padding(0),
			)
			inp.FocusRing(false)
			ui.Show(func() bool { return querySig != nil && querySig.Get() != "" }, func() {
				ui.ButtonBase().
					Label(clearTip).
					Tooltip(clearTip).
					OnClick(func() {
						if querySig != nil {
							querySig.Set("")
						}
					}).
					Style(
						s.Width(20), s.Height(20), s.Radius(4),
						s.Align(s.Center), s.Justify(s.Center),
						s.TextColor(s.Palette.TextMuted),
						s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
						s.Cursor(s.CursorPointer), s.Shrink(0),
					).
					Children(func() {
						ui.Icon(clearIcon).Style(s.Width(11), s.Height(11))
					})
			})
		})

		if opts.TrailingExtra != nil {
			opts.TrailingExtra()
		}
	})
}

// PasswordOptions customizes a password/secret input field with an inline Show/Hide eye toggle.
type PasswordOptions struct {
	Placeholder   string
	ToggleTooltip string
	Font          string
	FontSize      float32
	Height        float32
	AutoFocus     bool
	RevealSig     *ui.Signal[bool]
	OnChange      func()
	OnSubmit      func()
	OuterStyle    []s.Attr
}

// Password renders a password/token/PIN edit box with an inline eye reveal toggle button.
func Password(sig *ui.Signal[string], opts PasswordOptions) ui.Element {
	revealSig := opts.RevealSig
	if revealSig == nil {
		revealSig = ui.NewSignal(false)
	}
	h := opts.Height
	if h <= 0 {
		h = 28
	}
	fs := opts.FontSize
	if fs <= 0 {
		fs = 11
	}
	tip := opts.ToggleTooltip
	if tip == "" {
		tip = "Show / Hide Password"
	}

	boxAttrs := []s.Attr{
		s.Height(h),
		s.Padding(0, 3, 0, 8),
		s.Gap(3),
		s.Align(s.Center),
		s.Radius(4),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		s.MinWidth(0),
	}
	boxAttrs = append(boxAttrs, opts.OuterStyle...)

	return ui.Row().Style(boxAttrs...).Children(func() {
		inp := ui.TextInput(sig).Password(func() bool { return !revealSig.Get() })
		if opts.Placeholder != "" {
			inp.Placeholder(opts.Placeholder)
		}
		if opts.OnChange != nil {
			inp.OnChange(opts.OnChange)
		}
		if opts.OnSubmit != nil {
			inp.OnSubmit(opts.OnSubmit)
		}
		inAttrs := []s.Attr{
			s.Grow(1),
			s.Basis(0),
			s.MinWidth(0),
			s.FontSize(fs),
			s.BorderWidth(0),
			s.Background(s.Transparent),
			s.Padding(0),
		}
		if opts.Font != "" {
			inAttrs = append(inAttrs, s.Font(opts.Font))
		}
		inp.Style(inAttrs...)
		inp.FocusRing(false)
		if opts.AutoFocus {
			inp.Focus()
		}

		ui.Dynamic(func() {
			reveal := revealSig.Get()
			ic := svgEyeOff
			if reveal {
				ic = svgEye
			}
			ui.ButtonBase().
				Label(tip).
				Tooltip(tip).
				OnClick(func() {
					revealSig.Update(func(v bool) bool { return !v })
				}).
				Style(
					s.Width(21),
					s.Height(max(18, h-6)),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Radius(3),
					s.Background(s.Transparent),
					s.TextColor(s.Palette.TextMuted),
					s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
					s.Cursor(s.CursorPointer),
					s.Shrink(0),
				).
				Children(func() {
					ui.Icon(ic).Style(s.Width(13), s.Height(13))
				})
		})
	})
}

// Switch renders a pill toggle switch bound to a reactive boolean signal.
func Switch(checked *ui.Signal[bool], label string, onChange func(bool)) ui.Element {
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
					ui.Icon(svgCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Hex("#ffffff")))
				})
			})
			if label != "" {
				ui.Text(label).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
			}
		})
}

// SegmentOption defines one item in a Segmented control.
type SegmentOption struct {
	Key   string
	Label string
}

// Segmented renders a compact segmented option bar bound to active.
func Segmented(options []SegmentOption, active *ui.Signal[string], onChange func(string)) ui.Element {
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

// Field wraps any form control with a consistent vertical label and optional hint or validation error.
func Field(label, hint, errMsg string, control func()) ui.Element {
	return ui.Column().Style(s.Width(s.Fill), s.Gap(4), s.MinWidth(0)).Children(func() {
		if label != "" {
			ui.Text(label).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		}
		if control != nil {
			control()
		}
		if errMsg != "" {
			ui.Text(errMsg).Style(s.FontSize(10), s.TextColor(s.Palette.Danger))
		} else if hint != "" {
			ui.Text(hint).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
		}
	})
}
