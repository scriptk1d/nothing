// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package input provides atomic, zero-sibling-dependency ISO 9241-115 form controls
// for MyGo: Escape-to-clear Search inputs, standard Text inputs, revealable Password
// inputs, Select dropdown popovers, range Sliders, NumberSteppers, Toggle switches,
// Checkboxes, Segmented controls, and Labeled fields.
package input

import (
	"fmt"
	"path/filepath"
	"strings"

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
	svgChevronDown = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6l4 4 4-4"/></svg>`))
	svgMinus = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M3.25 7.25h9.5v1.5h-9.5z"/></svg>`))
	svgPlus = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M7.25 2.5h1.5v4.75h4.75v1.5H8.75v4.75h-1.5V8.75H2.5v-1.5h4.75z"/></svg>`))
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

// TextOptions customizes a single-line Text input field.
type TextOptions struct {
	Placeholder string
	LeadingIcon *ui.SVG
	Font        string
	FontSize    float32
	Height      float32
	Invalid     bool
	Clearable   bool
	OnChange    func()
	OnSubmit    func()
	OuterStyle  []s.Attr
}

// Text renders a clean single-line text input box with focus-within border accent,
// optional leading icon, validation error ring, and optional 1-click clear button.
func Text(sig *ui.Signal[string], opts TextOptions) ui.Element {
	h := opts.Height
	if h <= 0 {
		h = 28
	}
	fs := opts.FontSize
	if fs <= 0 {
		fs = 11.5
	}
	borderCol := s.Palette.Border
	focusCol := s.Palette.Accent
	if opts.Invalid {
		borderCol = s.Palette.Danger
		focusCol = s.Palette.Danger
	}
	attrs := []s.Attr{
		s.Width(s.Fill),
		s.Height(h),
		s.Padding(0, 6, 0, 8),
		s.Gap(6),
		s.Align(s.Center),
		s.Radius(5),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(borderCol),
		s.FocusWithin(s.BorderColor(focusCol)),
		s.MinWidth(0),
	}
	attrs = append(attrs, opts.OuterStyle...)

	return ui.Row().Style(attrs...).Children(func() {
		if opts.LeadingIcon != nil {
			ui.Icon(opts.LeadingIcon).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
		}
		inp := ui.TextInput(sig)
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

		if opts.Clearable {
			ui.Show(func() bool { return sig != nil && sig.Get() != "" }, func() {
				ui.ButtonBase().
					Label("Clear").
					Tooltip("Clear").
					OnClick(func() {
						if sig != nil {
							sig.Set("")
						}
						if opts.OnChange != nil {
							opts.OnChange()
						}
					}).
					Style(
						s.Width(18), s.Height(18), s.Radius(4),
						s.Align(s.Center), s.Justify(s.Center),
						s.TextColor(s.Palette.TextMuted),
						s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
						s.Cursor(s.CursorPointer), s.Shrink(0),
					).
					Children(func() {
						ui.Icon(svgClose).Style(s.Width(10), s.Height(10))
					})
			})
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

// SelectOption defines one choice in a Select popover dropdown.
type SelectOption struct {
	Key    string
	Label  string
	Detail string
	Icon   *ui.SVG
}

// SelectOptions customizes a Select dropdown control.
type SelectOptions struct {
	Placeholder string
	Width       float32
	Height      float32
	OnChange    func(key string)
}

// Select renders a themed popover dropdown choosing one SelectOption by Key.
func Select(options []SelectOption, selected *ui.Signal[string], opts SelectOptions) ui.Element {
	openSig := ui.NewSignal(false)
	h := opts.Height
	if h <= 0 {
		h = 28
	}
	placeholder := opts.Placeholder
	if placeholder == "" {
		placeholder = "Select..."
	}

	wAttr := s.Width(s.Fill)
	if opts.Width > 0 {
		wAttr = s.Width(opts.Width)
	}

	findLabel := func(key string) (string, *ui.SVG, bool) {
		for _, opt := range options {
			if opt.Key == key {
				return opt.Label, opt.Icon, true
			}
		}
		return placeholder, nil, false
	}

	anchor := ui.ButtonBase().
		Label(placeholder).
		OnClick(func() {
			openSig.Update(func(v bool) bool { return !v })
		}).
		Style(
			wAttr,
			s.Height(h),
			s.Padding(0, 8),
			s.Gap(6),
			s.Radius(5),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(s.Palette.SurfaceHover)),
			s.Cursor(s.CursorPointer),
			s.MinWidth(0),
		).
		Children(func() {
			ui.Dynamic(func() {
				cur := ""
				if selected != nil {
					cur = selected.Get()
				}
				lbl, ic, ok := findLabel(cur)
				fg := s.Palette.Text
				if !ok {
					fg = s.Palette.TextMuted
				}
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0), s.Grow(1)).Children(func() {
					if ic != nil {
						ui.Icon(ic).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Accent), s.Shrink(0))
					}
					ui.Text(lbl).Style(s.FontSize(11.5), s.TextColor(fg), s.SingleLine(true))
				})
				ui.Icon(svgChevronDown).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
			})
		})

	ui.Popover(anchor, openSig, func(panel ui.Element) {
		menuW := opts.Width
		if menuW < 180 {
			menuW = 210
		}
		panel.Style(
			s.MinWidth(menuW),
			s.MaxHeight(260),
			s.Padding(4),
			s.Radius(6),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
			s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.38)}),
			s.Overflow(s.Scroll),
		)
		cur := ""
		if selected != nil {
			cur = selected.Peek()
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for _, item := range options {
				opt := item
				isSel := opt.Key == cur
				bg := s.Color{}
				fg := s.Palette.Text
				if isSel {
					bg = s.Palette.Accent.Alpha(0.14)
					fg = s.Palette.Accent
				}
				ui.ButtonBase().
					Label(opt.Label).
					OnClick(func() {
						openSig.Set(false)
						if selected != nil {
							selected.Set(opt.Key)
						}
						if opts.OnChange != nil {
							opts.OnChange(opt.Key)
						}
					}).
					Style(
						s.Width(s.Fill),
						s.Padding(6, 8),
						s.Gap(8),
						s.Radius(4),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Background(bg),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						s.Cursor(s.CursorPointer),
					).
					Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0), s.Grow(1)).Children(func() {
							if opt.Icon != nil {
								ui.Icon(opt.Icon).Style(s.Width(12), s.Height(12), s.TextColor(fg), s.Shrink(0))
							}
							ui.Column().Style(s.Gap(1), s.MinWidth(0)).Children(func() {
								ui.Text(opt.Label).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(fg), s.SingleLine(true))
								if opt.Detail != "" {
									ui.Text(opt.Detail).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
								}
							})
						})
						if isSel {
							ui.Icon(svgCheck).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Accent), s.Shrink(0))
						}
					})
			}
		})
	})
	return anchor
}

// SliderOptions customizes a Slider control.
type SliderOptions struct {
	Label       string
	FormatValue func(v float64) string
	OnChange    func(v float64)
}

// Slider renders a continuous or stepped range slider with an optional header label and live monospace readout.
func Slider(val *ui.Signal[float64], minVal, maxVal, step float64, opts SliderOptions) ui.Element {
	if val == nil {
		val = ui.NewSignal(minVal)
	}
	fmtFn := opts.FormatValue
	if fmtFn == nil {
		if step >= 1 {
			fmtFn = func(v float64) string { return fmt.Sprintf("%.0f", v) }
		} else {
			fmtFn = func(v float64) string { return fmt.Sprintf("%.2f", v) }
		}
	}
	if opts.OnChange != nil {
		last := val.Peek()
		ui.Effect(func() {
			cur := val.Get()
			if cur != last {
				last = cur
				opts.OnChange(cur)
			}
		})
	}
	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		if opts.Label != "" {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(opts.Label).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
				ui.Text(func() string { return fmtFn(val.Get()) }).Style(
					s.Font("monospace"), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent),
				)
			})
		}
		var sl ui.Element
		if step > 0 {
			sl = ui.StepSlider(val, minVal, maxVal, step)
		} else {
			sl = ui.Slider(val, minVal, maxVal)
		}
		if opts.Label != "" {
			sl.Label(opts.Label)
		}
		sl.Style(s.Width(s.Fill))
	})
}

// ClampStepInt clamps v + delta into [minVal, maxVal].
func ClampStepInt(v, delta, minVal, maxVal int) int {
	next := v + delta
	if next < minVal {
		return minVal
	}
	if next > maxVal {
		return maxVal
	}
	return next
}

// NumberStepper renders a compact [-] value [+] integer stepper clamped to [minVal, maxVal].
func NumberStepper(val *ui.Signal[int], minVal, maxVal, step int, onChange func(int)) ui.Element {
	if val == nil {
		val = ui.NewSignal(minVal)
	}
	if step <= 0 {
		step = 1
	}
	stepBtn := func(tip string, ic *ui.SVG, delta int) {
		ui.ButtonBase().
			Label(tip).
			Tooltip(tip).
			OnClick(func() {
				next := ClampStepInt(val.Peek(), delta, minVal, maxVal)
				if next != val.Peek() {
					val.Set(next)
					if onChange != nil {
						onChange(next)
					}
				}
			}).
			Style(
				s.Width(24), s.Height(24), s.Radius(4),
				s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
				s.Cursor(s.CursorPointer), s.Shrink(0),
			).
			Children(func() {
				ui.Icon(ic).Style(s.Width(10), s.Height(10))
			})
	}

	return ui.Row().Style(
		s.Height(28),
		s.Padding(0, 2),
		s.Gap(2),
		s.Radius(5),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shrink(0),
	).Children(func() {
		stepBtn("Decrease", svgMinus, -step)
		ui.Row().Style(s.MinWidth(42), s.Grow(1), s.Padding(0, 6), s.Justify(s.Center), s.Align(s.Center)).Children(func() {
			ui.Text(func() string { return fmt.Sprintf("%d", val.Get()) }).Style(
				s.Font("monospace"), s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
			)
		})
		stepBtn("Increase", svgPlus, step)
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

// NewTagList creates a non-comparable reactive string slice signal for TagInput or Dropzone.
func NewTagList(initial ...string) *ui.Signal[[]string] {
	cp := make([]string, 0, len(initial))
	for _, t := range initial {
		if trimmed := strings.TrimSpace(t); trimmed != "" {
			cp = append(cp, trimmed)
		}
	}
	return ui.NewSignalFunc(cp, nil)
}

// AppendUniqueTag adds rawTag (trimmed) to cur if non-empty and not already present.
func AppendUniqueTag(cur []string, rawTag string) ([]string, bool) {
	tag := strings.TrimSpace(strings.TrimSuffix(rawTag, ","))
	if tag == "" {
		return cur, false
	}
	for _, existing := range cur {
		if strings.EqualFold(existing, tag) {
			return cur, false
		}
	}
	out := make([]string, len(cur)+1)
	copy(out, cur)
	out[len(cur)] = tag
	return out, true
}

// TagInputOptions customizes a multi-tag pill composer.
type TagInputOptions struct {
	Placeholder string
	OnChange    func(tags []string)
}

// TagInput renders a multi-tag chip input box: pressing Enter or ',' appends a deduplicated
// pill tag, clicking 'x' removes a tag, and pressing Backspace on empty text pops the last tag.
func TagInput(tags *ui.Signal[[]string], opts TagInputOptions) ui.Element {
	if tags == nil {
		tags = NewTagList()
	}
	draft := ui.NewSignal("")
	ph := opts.Placeholder
	if ph == "" {
		ph = "Add tag (Enter)..."
	}

	commitDraft := func() {
		if next, added := AppendUniqueTag(tags.Peek(), draft.Peek()); added {
			tags.Set(next)
			if opts.OnChange != nil {
				opts.OnChange(next)
			}
		}
		draft.Set("")
	}

	removeAt := func(idx int) {
		cur := tags.Peek()
		if idx < 0 || idx >= len(cur) {
			return
		}
		next := make([]string, 0, len(cur)-1)
		next = append(next, cur[:idx]...)
		next = append(next, cur[idx+1:]...)
		tags.Set(next)
		if opts.OnChange != nil {
			opts.OnChange(next)
		}
	}

	return ui.Row().Style(
		s.Width(s.Fill),
		s.MinHeight(30),
		s.Padding(3, 6),
		s.Gap(5),
		s.Wrap(true),
		s.Align(s.Center),
		s.Radius(5),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
	).Children(func() {
		ui.Dynamic(func() {
			list := tags.Get()
			for idx, item := range list {
				i := idx
				tg := item
				ui.Row().Style(
					s.Height(21), s.Padding(0, 5, 0, 7), s.Gap(4), s.Radius(4),
					s.Align(s.Center),
					s.Background(s.Palette.Accent.Alpha(0.15)),
					s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.4)),
				).Children(func() {
					ui.Text(tg).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent))
					ui.ButtonBase().
						Label("Remove "+tg).
						OnClick(func() { removeAt(i) }).
						Style(s.Width(14), s.Height(14), s.Radius(3), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
						Children(func() {
							ui.Icon(svgClose).Style(s.Width(8.5), s.Height(8.5), s.TextColor(s.Palette.Accent))
						})
				})
			}
		})

		inp := ui.TextInput(draft).
			Placeholder(ph).
			OnSubmit(commitDraft).
			OnChange(func() {
				if strings.HasSuffix(draft.Peek(), ",") {
					commitDraft()
				}
			}).
			OnTextKey(func(tk ui.TextKey) bool {
				if tk.Key == ui.KeyBackspace && draft.Peek() == "" {
					if cur := tags.Peek(); len(cur) > 0 {
						removeAt(len(cur) - 1)
						return true
					}
				}
				return false
			})
		inp.Style(
			s.Grow(1), s.MinWidth(90), s.FontSize(11),
			s.BorderWidth(0), s.Background(s.Transparent), s.Padding(0),
		)
		inp.FocusRing(false)
	})
}

// RadioOption defines one mutually exclusive option in a RadioGroup.
type RadioOption struct {
	Key    string
	Label  string
	Detail string
}

// RadioOptions customizes a RadioGroup layout and callback.
type RadioOptions struct {
	Horizontal bool
	OnChange   func(key string)
}

// RadioGroup renders mutually exclusive radio buttons bound to selected.
func RadioGroup(options []RadioOption, selected *ui.Signal[string], opts RadioOptions) ui.Element {
	container := ui.Column().Style(s.Gap(6))
	if opts.Horizontal {
		container = ui.Row().Style(s.Gap(14), s.Wrap(true), s.Align(s.Center))
	}
	return container.Children(func() {
		ui.Dynamic(func() {
			cur := ""
			if selected != nil {
				cur = selected.Get()
			}
			for _, item := range options {
				opt := item
				isSel := opt.Key == cur
				borderCol := s.Palette.BorderStrong
				if isSel {
					borderCol = s.Palette.Accent
				}
				ui.Row().
					OnClick(func() {
						if selected != nil {
							selected.Set(opt.Key)
						}
						if opts.OnChange != nil {
							opts.OnChange(opt.Key)
						}
					}).
					Style(s.Align(s.Center), s.Gap(7), s.Cursor(s.CursorPointer)).
					Children(func() {
						ui.Box().Style(
							s.Width(16), s.Height(16), s.Radius(8),
							s.Align(s.Center), s.Justify(s.Center),
							s.Background(s.Palette.Background),
							s.BorderWidth(1.5), s.BorderColor(borderCol),
							s.Shrink(0),
						).Children(func() {
							if isSel {
								ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(s.Palette.Accent))
							}
						})
						ui.Column().Style(s.Gap(1)).Children(func() {
							ui.Text(opt.Label).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
							if opt.Detail != "" {
								ui.Text(opt.Detail).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
							}
						})
					})
			}
		})
	})
}

// DropzoneOptions customizes a native OS file drag-and-drop upload area.
type DropzoneOptions struct {
	Title       string
	Hint        string
	ActionLabel string
	OnBrowse    func()
	OnDrop      func(paths []string)
}

// Dropzone renders an interactive file drop target wired to MyGo's native OS OnFileDragOver
// and OnFileDrop events, displaying dropped file pills below the zone.
func Dropzone(files *ui.Signal[[]string], opts DropzoneOptions) ui.Element {
	if files == nil {
		files = NewTagList()
	}
	dragOver := ui.NewSignal(false)
	title := opts.Title
	if title == "" {
		title = "Drop files here from your desktop"
	}
	hint := opts.Hint
	if hint == "" {
		hint = "Supports native OS drag-and-drop across Linux, macOS & Windows"
	}

	addPaths := func(incoming []string) {
		cur := files.Peek()
		changed := false
		for _, p := range incoming {
			base := filepath.Base(strings.TrimSpace(p))
			if next, ok := AppendUniqueTag(cur, base); ok {
				cur = next
				changed = true
			}
		}
		if changed {
			files.Set(cur)
		}
		if opts.OnDrop != nil {
			opts.OnDrop(incoming)
		}
	}

	return ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		zone := ui.Column().
			OnFileDragOver(func(over bool) {
				dragOver.Set(over)
			}).
			OnFileDrop(func(dropped []string) {
				dragOver.Set(false)
				addPaths(dropped)
			}).
			Style(
				s.Width(s.Fill),
				s.Padding(12),
				s.Gap(4),
				s.Radius(7),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderWidth(1.5),
				s.Dynamic(func() s.Attr {
					if dragOver.Get() {
						return s.Of(
							s.Background(s.Palette.Accent.Alpha(0.14)),
							s.BorderColor(s.Palette.Accent),
						)
					}
					return s.Of(
						s.Background(s.Palette.Background),
						s.BorderColor(s.Palette.BorderStrong),
					)
				}),
			)
		if opts.OnBrowse != nil {
			zone.Style(s.Cursor(s.CursorPointer)).OnClick(opts.OnBrowse)
		}
		zone.Children(func() {
			ui.Text(title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			ui.Text(hint).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			if opts.ActionLabel != "" && opts.OnBrowse != nil {
				ui.Box().Style(
					s.Padding(3, 9), s.Radius(4),
					s.Background(s.Palette.Accent.Alpha(0.15)),
					s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.45)),
				).Children(func() {
					ui.Text(opts.ActionLabel).Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
				})
			}
		})

		ui.Dynamic(func() {
			list := files.Get()
			if len(list) == 0 {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Wrap(true)).Children(func() {
				for idx, name := range list {
					i := idx
					fn := name
					ui.Row().Style(
						s.Height(22), s.Padding(0, 6, 0, 8), s.Gap(5), s.Radius(4),
						s.Align(s.Center),
						s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					).Children(func() {
						ui.Text(fn).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.Text))
						ui.ButtonBase().
							Label("Remove "+fn).
							OnClick(func() {
								cur := files.Peek()
								if i < len(cur) {
									next := append(append([]string{}, cur[:i]...), cur[i+1:]...)
									files.Set(next)
								}
							}).
							Style(s.Width(14), s.Height(14), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
							Children(func() {
								ui.Icon(svgClose).Style(s.Width(8.5), s.Height(8.5), s.TextColor(s.Palette.TextMuted))
							})
					})
				}
			})
		})
	})
}
