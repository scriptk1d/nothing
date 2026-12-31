// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package input provides atomic, zero-sibling-dependency ISO 9241-115 form controls
// built on MyGo's native headless behavioral bases: Escape-to-clear Search inputs,
// standard Text inputs, revealable Password inputs, SelectBase dropdown popovers,
// range Sliders, editable NumberSteppers, GPU-animated Toggle Switches, Checkboxes,
// roving-focus RadioGroups, Segmented controls, TagInputs, Dropzones, and Labeled fields.
package input

import (
	"fmt"
	"math"
	"path/filepath"
	"strconv"
	"strings"
	"time"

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

// Tone selects semantic active coloring for switches and checkboxes.
type Tone string

const (
	ToneAccent  Tone = "accent"
	ToneSuccess Tone = "success"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

func resolveToneColor(t *ui.Theme, tone Tone) s.Color {
	switch tone {
	case ToneSuccess:
		if t.Success.A > 0 {
			return t.Resolve(t.Success)
		}
		return s.Hex("#22c55e")
	case ToneWarning:
		if t.Warning.A > 0 {
			return t.Resolve(t.Warning)
		}
		return s.Hex("#f59e0b")
	case ToneDanger:
		if t.Danger.A > 0 {
			return t.Resolve(t.Danger)
		}
		return s.Hex("#ef4444")
	default:
		return t.Resolve(t.Accent)
	}
}

// smoothTween drives zero-layout GPU paint-clock easing (such as a switch knob sliding in 140 ms).
type smoothTween struct {
	from, to, shown float32
	start           time.Time
	turned          bool
}

func newSmoothTween(initial bool) *smoothTween {
	v := float32(0)
	if initial {
		v = 1
	}
	return &smoothTween{from: v, to: v, shown: v}
}

func (k *smoothTween) set(on bool) {
	to := float32(0)
	if on {
		to = 1
	}
	if to == k.to {
		return
	}
	k.from, k.to, k.turned = k.shown, to, true
}

func (k *smoothTween) at(p *ui.Painter, d time.Duration) float32 {
	if k.turned {
		k.turned, k.start = false, p.Now()
	}
	elapsed := p.Now().Sub(k.start)
	if k.from == k.to || elapsed >= d || p.ReduceMotion() {
		k.from, k.shown = k.to, k.to
		return k.to
	}
	f := float32(elapsed) / float32(d)
	if f < 0 {
		f = 0
	} else if f > 1 {
		f = 1
	}
	f = 1 - (1-f)*(1-f)*(1-f)
	p.AnimationFrame()
	k.shown = k.from + (k.to-k.from)*f
	return k.shown
}

// SearchOptions customizes Search behavior, icons, and labels.
type SearchOptions struct {
	Placeholder   func() string
	ClearTooltip  string
	SearchIcon    *ui.SVG
	ClearIcon     *ui.SVG
	Height        float32
	AutoFocus     bool
	Disabled      bool
	OnChange      func()
	OnSubmit      func()
	TrailingExtra func()
}

// Search renders a low-friction search/filter input built on ui.TextInputBase with ARIA
// searchbox semantics, leading search icon, outer click-to-focus, Escape-to-clear,
// Enter-to-submit, and a KeepFocus 1-click clear button.
func Search(querySig *ui.Signal[string], opts SearchOptions) ui.Element {
	if querySig == nil {
		querySig = ui.NewSignal("")
	}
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
	h := opts.Height
	if h <= 0 {
		h = 28
	}

	return ui.Row().Style(
		s.Gap(4),
		s.Align(s.Center),
		s.Width(s.Fill),
		s.MinWidth(0),
	).Children(func() {
		var inp *ui.TextInputElement
		box := ui.Row().
			OnClick(func() {
				if inp != nil && !opts.Disabled {
					inp.Focus()
				}
			}).
			Style(
				s.Grow(1),
				s.Basis(0),
				s.MinWidth(0),
				s.Height(h),
				s.Padding(0, 4, 0, 8),
				s.Gap(6),
				s.Align(s.Center),
				rad(5),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
				s.Hover(s.BorderColor(s.Palette.BorderStrong)),
				s.FocusWithin(s.BorderColor(s.Palette.Accent)),
				s.Cursor(s.CursorText),
			)
		if opts.Disabled {
			box.Disabled(true).Style(s.Opacity(0.5), s.Cursor(s.CursorDefault))
		}
		box.Children(func() {
			ui.Icon(leadIcon).KeepFocus().Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted), s.Shrink(0))

			clearField := func() {
				if querySig.Peek() == "" {
					return
				}
				if inp != nil {
					inp.ReplaceText(0, math.MaxInt, "")
				} else {
					querySig.Set("")
				}
				if opts.OnChange != nil {
					opts.OnChange()
				}
			}

			inp = ui.TextInputBase(querySig).
				Search().
				Placeholder(func() string {
					if opts.Placeholder == nil {
						return "Search..."
					}
					return opts.Placeholder()
				}).
				OnTextKey(func(tk ui.TextKey) bool {
					if tk.Key == ui.KeyEscape && tk.Mods == 0 && querySig.Peek() != "" {
						tk.SetText("")
						if opts.OnChange != nil {
							opts.OnChange()
						}
						return true
					}
					return false
				})
			if opts.Disabled {
				inp.Disabled(true)
			}
			if opts.OnChange != nil {
				inp.OnChange(opts.OnChange)
			}
			if opts.OnSubmit != nil {
				inp.OnSubmit(opts.OnSubmit)
			}
			if opts.AutoFocus {
				inp.AutoFocus()
			}
			inp.Style(
				s.Grow(1),
				s.Basis(0),
				s.MinWidth(0),
				s.MinHeight(0),
				s.Padding(2, 0),
				s.FontSize(11.5),
				s.TextColor(s.Palette.Text),
				s.Overflow(s.Clip),
			)
			inp.FocusRing(false)

			ui.Show(func() bool { return querySig.Get() != "" && !opts.Disabled }, func() {
				ui.ButtonBase().
					KeepFocus().
					Label(clearTip).
					Tooltip(clearTip).
					OnClick(clearField).
					Style(
						s.Width(20), s.Height(20), rad(4),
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
	Label       string
	LeadingIcon *ui.SVG
	Font        string
	FontSize    float32
	Height      float32
	Invalid     bool
	Clearable   bool
	ReadOnly    bool
	Disabled    bool
	AutoFocus   bool
	MaxLength   int
	OnChange    func()
	OnSubmit    func()
	OuterStyle  []s.Attr
}

// Text renders a clean single-line text input box backed by ui.TextInputBase with
// outer click-to-focus, focus-within border accent, validation error ring, and optional
// KeepFocus 1-click clear button.
func Text(sig *ui.Signal[string], opts TextOptions) ui.Element {
	if sig == nil {
		sig = ui.NewSignal("")
	}
	h := opts.Height
	if h <= 0 {
		h = 28
	}
	fs := opts.FontSize
	if fs <= 0 {
		fs = 11.5
	}
	borderCol := s.Palette.Border
	hoverCol := s.Palette.BorderStrong
	focusCol := s.Palette.Accent
	if opts.Invalid {
		borderCol = s.Palette.Danger
		hoverCol = s.Palette.Danger
		focusCol = s.Palette.Danger
	}

	var inp *ui.TextInputElement
	row := ui.Row().
		OnClick(func() {
			if inp != nil && !opts.Disabled {
				inp.Focus()
			}
		}).
		Style(
			s.Width(s.Fill),
			s.Height(h),
			s.Padding(0, 6, 0, 8),
			s.Gap(6),
			s.Align(s.Center),
			rad(5),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(borderCol),
			s.Hover(s.BorderColor(hoverCol)),
			s.FocusWithin(s.BorderColor(focusCol)),
			s.Cursor(s.CursorText),
			s.MinWidth(0),
		)
	if len(opts.OuterStyle) > 0 {
		row.Style(opts.OuterStyle...)
	}
	if opts.Disabled {
		row.Disabled(true).Style(s.Opacity(0.5), s.Cursor(s.CursorDefault))
	}

	return row.Children(func() {
		if opts.LeadingIcon != nil {
			ui.Icon(opts.LeadingIcon).KeepFocus().Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
		}
		inp = ui.TextInputBase(sig)
		if opts.Label != "" {
			inp.Label(opts.Label)
		}
		if opts.Placeholder != "" {
			inp.Placeholder(opts.Placeholder)
		}
		if opts.ReadOnly {
			inp.ReadOnly(true)
		}
		if opts.Disabled {
			inp.Disabled(true)
		}
		if opts.MaxLength > 0 {
			inp.MaxLength(opts.MaxLength)
		}
		if opts.AutoFocus {
			inp.AutoFocus()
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
			s.MinHeight(0),
			s.Padding(2, 0),
			s.FontSize(fs),
			s.TextColor(s.Palette.Text),
			s.Overflow(s.Clip),
		}
		if opts.Font != "" {
			inAttrs = append(inAttrs, s.Font(opts.Font))
		}
		inp.Style(inAttrs...)
		inp.FocusRing(false)

		if opts.Clearable {
			ui.Show(func() bool { return sig.Get() != "" && !opts.ReadOnly && !opts.Disabled }, func() {
				ui.ButtonBase().
					KeepFocus().
					Label("Clear").
					Tooltip("Clear").
					OnClick(func() {
						inp.ReplaceText(0, math.MaxInt, "")
						if opts.OnChange != nil {
							opts.OnChange()
						}
					}).
					Style(
						s.Width(24), s.Height(24), rad(4),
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
	Label         string
	ToggleTooltip string
	Font          string
	FontSize      float32
	Height        float32
	AutoFocus     bool
	Disabled      bool
	RevealSig     *ui.Signal[bool]
	OnChange      func()
	OnSubmit      func()
	OuterStyle    []s.Attr
}

// Password renders a password/token/PIN edit box backed by ui.TextInputBase with s.Width(s.Fill)
// and an inline KeepFocus eye reveal toggle button that preserves caret and focus.
func Password(sig *ui.Signal[string], opts PasswordOptions) ui.Element {
	if sig == nil {
		sig = ui.NewSignal("")
	}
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
		fs = 11.5
	}
	tip := opts.ToggleTooltip
	if tip == "" {
		tip = "Show / Hide Password"
	}

	var inp *ui.TextInputElement
	row := ui.Row().
		OnClick(func() {
			if inp != nil && !opts.Disabled {
				inp.Focus()
			}
		}).
		Style(
			s.Width(s.Fill),
			s.Height(h),
			s.Padding(0, 4, 0, 8),
			s.Gap(4),
			s.Align(s.Center),
			rad(5),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong)),
			s.FocusWithin(s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorText),
			s.MinWidth(0),
		)
	if len(opts.OuterStyle) > 0 {
		row.Style(opts.OuterStyle...)
	}
	if opts.Disabled {
		row.Disabled(true).Style(s.Opacity(0.5), s.Cursor(s.CursorDefault))
	}

	return row.Children(func() {
		inp = ui.TextInputBase(sig).Password(func() bool { return !revealSig.Get() })
		if opts.Label != "" {
			inp.Label(opts.Label)
		}
		if opts.Placeholder != "" {
			inp.Placeholder(opts.Placeholder)
		}
		if opts.Disabled {
			inp.Disabled(true)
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
			s.MinHeight(0),
			s.Padding(2, 0),
			s.FontSize(fs),
			s.TextColor(s.Palette.Text),
			s.Overflow(s.Clip),
		}
		if opts.Font != "" {
			inAttrs = append(inAttrs, s.Font(opts.Font))
		}
		inp.Style(inAttrs...)
		inp.FocusRing(false)
		if opts.AutoFocus {
			inp.AutoFocus()
		}

		ui.ButtonBase().
			KeepFocus().
			Label(tip).
			Tooltip(tip).
			OnClick(func() {
				revealSig.Update(func(v bool) bool { return !v })
			}).
			Style(
				s.Width(24),
				s.Height(max(24, h-4)),
				s.Align(s.Center),
				s.Justify(s.Center),
				rad(4),
				s.Background(s.Transparent),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
				s.Cursor(s.CursorPointer),
				s.Shrink(0),
			).
			Children(func() {
				ui.Dynamic(func() {
					ic := svgEyeOff
					if revealSig.Get() {
						ic = svgEye
					}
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
	Label       string
	Width       float32
	Height      float32
	Disabled    bool
	OnChange    func(key string)
}

// Select renders a keyboard-accessible dropdown built on MyGo's native ui.SelectBase
// (supporting click, press-drag-release, Enter/Space/Up/Down, type-ahead, Escape dismiss,
// and automatic trigger focus restoration).
func Select(options []SelectOption, selected *ui.Signal[string], opts SelectOptions) ui.Element {
	if selected == nil {
		selected = ui.NewSignal("")
	}
	h := opts.Height
	if h <= 0 {
		h = 28
	}
	placeholder := opts.Placeholder
	if placeholder == "" {
		placeholder = "Select..."
	}
	ariaLbl := opts.Label
	if ariaLbl == "" {
		ariaLbl = placeholder
	}

	wAttr := s.Width(s.Fill)
	if opts.Width > 0 {
		wAttr = s.Width(opts.Width)
	}

	findOption := func(key string) (SelectOption, bool) {
		for _, opt := range options {
			if opt.Key == key {
				return opt, true
			}
		}
		return SelectOption{Label: placeholder}, false
	}

	parts := ui.SelectBase(selected)
	trigger := parts.Trigger.
		Label(ariaLbl).
		Style(
			wAttr,
			s.Height(h),
			s.Padding(0, 8),
			s.Gap(6),
			rad(5),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(s.Palette.SurfaceHover)),
			s.Focused(s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorPointer),
			s.MinWidth(0),
		)
	if opts.Disabled {
		trigger.Disabled(true).Style(s.Opacity(0.5), s.Cursor(s.CursorDefault))
	}
	if opts.OnChange != nil {
		trigger.OnChange(func() {
			opts.OnChange(selected.Peek())
		})
	}

	trigger.Children(func() {
		ui.Dynamic(func() {
			opt, ok := findOption(selected.Get())
			fg := s.Palette.Text
			if !ok {
				fg = s.Palette.TextMuted
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0), s.Grow(1)).Children(func() {
				if opt.Icon != nil {
					ui.Icon(opt.Icon).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Accent), s.Shrink(0))
				}
				ui.Text(opt.Label).Style(s.FontSize(11.5), s.TextColor(fg), s.SingleLine(true))
			})
			ui.Icon(svgChevronDown).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
		})
	})

	parts.Popup(func(panel ui.Element) {
		menuW := opts.Width
		if menuW < 190 {
			menuW = 216
		}
		panel.Style(
			s.MinWidth(menuW),
			s.MaxHeight(268),
			s.Padding(4),
			rad(6),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
			s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.38)}),
			s.Overflow(s.Scroll),
		)
		ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
			for _, item := range options {
				opt := item
				parts.Item(opt.Key).
					Label(opt.Label).
					Style(
						s.Width(s.Fill),
						s.Padding(6, 8),
						s.Gap(8),
						rad(4),
						s.Align(s.Center),
						s.Justify(s.SpaceBetween),
						s.Dynamic(func() s.Attr {
							if selected.Get() == opt.Key {
								return s.Background(s.Palette.Accent.Alpha(0.14))
							}
							return s.Background(s.Transparent)
						}),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						s.Focused(s.Background(s.Palette.SurfaceHover)),
						s.Cursor(s.CursorPointer),
					).
					Children(func() {
						ui.Dynamic(func() {
							isSel := selected.Get() == opt.Key
							fg := s.Palette.Text
							if isSel {
								fg = s.Palette.Accent
							}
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
					})
			}
		})
	})

	return trigger
}

// SliderOptions customizes a Slider control.
type SliderOptions struct {
	Label    string
	Disabled bool
	// ShowInput adds a synchronized numeric text box beside the slider for exact value entry (UI6-6).
	ShowInput   bool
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
	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		if opts.Label != "" {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(opts.Label).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
				ui.Text(func() string { return fmtFn(val.Get()) }).Style(
					s.Font("monospace"), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent),
				)
			})
		}
		mountSlider := func(extra ...s.Attr) {
			var sl ui.Element
			if step > 0 {
				sl = ui.StepSlider(val, minVal, maxVal, step)
			} else {
				sl = ui.Slider(val, minVal, maxVal)
			}
			if opts.Label != "" {
				sl.Label(opts.Label)
			}
			if opts.Disabled {
				sl.Disabled(true)
			}
			if opts.OnChange != nil {
				sl.OnChange(func() {
					opts.OnChange(val.Peek())
				})
			}
			sl.Style(extra...)
		}
		if opts.ShowInput {
			numText := ui.NewSignal(fmtFn(val.Peek()))
			ui.Watch(val.Get, func(v, _ float64) {
				numText.Set(fmtFn(v))
			})
			commitNum := func() {
				if parsed, err := strconv.ParseFloat(strings.TrimSpace(numText.Peek()), 64); err == nil {
					if parsed < minVal {
						parsed = minVal
					}
					if parsed > maxVal {
						parsed = maxVal
					}
					val.Set(parsed)
					numText.Set(fmtFn(parsed))
					if opts.OnChange != nil {
						opts.OnChange(parsed)
					}
				} else {
					numText.Set(fmtFn(val.Peek()))
				}
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
				mountSlider(s.Grow(1), s.MinWidth(80))
				inp := ui.TextInputBase(numText).
					OnSubmit(commitNum)
				inp.Label(opts.Label + " exact value").Disabled(opts.Disabled)
				inp.OnFocus(func(in bool) {
					if !in {
						commitNum()
					}
				})
				inp.Style(
					s.Width(64), s.Height(24), s.Padding(0, 6), rad(4),
					s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.Text),
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Shrink(0),
				)
			})
		} else {
			mountSlider(s.Width(s.Fill))
		}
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

// NumberStepper renders an editable [-] value [+] integer stepper clamped to [minVal, maxVal],
// supporting direct keyboard typing, Up/Down arrow stepping, blur/Enter normalization, and
// KeepFocus increment/decrement buttons.
func NumberStepper(val *ui.Signal[int], minVal, maxVal, step int, onChange func(int)) ui.Element {
	if val == nil {
		val = ui.NewSignal(minVal)
	}
	if step <= 0 {
		step = 1
	}
	textSig := ui.NewSignal(strconv.Itoa(val.Peek()))
	shown := val.Peek()

	commitInt := func(next int) {
		next = ClampStepInt(next, 0, minVal, maxVal)
		shown = next
		textSig.Set(strconv.Itoa(next))
		if next != val.Peek() {
			val.Set(next)
			if onChange != nil {
				onChange(next)
			}
		}
	}

	var inp *ui.TextInputElement

	ui.Watch(val.Get, func(v, _ int) {
		if v != shown {
			shown = v
			textSig.Set(strconv.Itoa(v))
		}
	})

	stepBtn := func(tip string, ic *ui.SVG, delta int, atBound func() bool) {
		ui.ButtonBase().
			KeepFocus().
			Label(tip).
			Tooltip(tip).
			Disabled(atBound).
			OnClick(func() {
				commitInt(ClampStepInt(val.Peek(), delta, minVal, maxVal))
			}).
			Style(
				s.Width(24), s.Height(24), rad(4),
				s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
				s.Disabled(s.Opacity(0.35), s.Cursor(s.CursorDefault)),
				s.Cursor(s.CursorPointer), s.Shrink(0),
			).
			Children(func() {
				ui.Icon(ic).Style(s.Width(10), s.Height(10))
			})
	}

	return ui.Row().
		OnClick(func() {
			if inp != nil {
				inp.Focus()
			}
		}).
		Style(
			s.Height(28),
			s.Padding(0, 2),
			s.Gap(2),
			rad(5),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong)),
			s.FocusWithin(s.BorderColor(s.Palette.Accent)),
			s.Shrink(0),
		).
		Children(func() {
			stepBtn("Decrease", svgMinus, -step, func() bool { return val.Get() <= minVal })

			inp = ui.TextInputBase(textSig).
				OnChange(func() {
					raw := strings.TrimSpace(textSig.Peek())
					if parsed, err := strconv.Atoi(raw); err == nil && parsed >= minVal && parsed <= maxVal {
						shown = parsed
						if parsed != val.Peek() {
							val.Set(parsed)
							if onChange != nil {
								onChange(parsed)
							}
						}
					}
				}).
				OnSubmit(func() {
					if parsed, err := strconv.Atoi(strings.TrimSpace(textSig.Peek())); err == nil {
						commitInt(parsed)
					} else {
						textSig.Set(strconv.Itoa(val.Peek()))
					}
				}).
				OnTextKey(func(tk ui.TextKey) bool {
					if tk.Mods != 0 {
						return false
					}
					switch tk.Key {
					case ui.KeyUp:
						commitInt(ClampStepInt(val.Peek(), step, minVal, maxVal))
						return true
					case ui.KeyDown:
						commitInt(ClampStepInt(val.Peek(), -step, minVal, maxVal))
						return true
					}
					return false
				})
			inp.OnFocus(func(focused bool) {
				if !focused {
					if parsed, err := strconv.Atoi(strings.TrimSpace(textSig.Peek())); err == nil {
						commitInt(parsed)
					} else {
						textSig.Set(strconv.Itoa(val.Peek()))
					}
				}
			})
			inp.Style(
				s.MinWidth(42),
				s.Grow(1),
				s.MinHeight(0),
				s.Padding(2, 4),
				s.Font("monospace"),
				s.FontSize(11.5),
				s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.TextAlign(s.Center),
			)
			inp.FocusRing(false)

			stepBtn("Increase", svgPlus, step, func() bool { return val.Get() >= maxVal })
		})
}

// SwitchSize selects track dimensions for SwitchWithOptions.
type SwitchSize uint8

const (
	SwitchMD SwitchSize = iota // 36x20px default
	SwitchSM                   // 28x16px compact
	SwitchLG                   // 44x24px large
)

// SwitchOptions configures an encapsulated toggle Switch.
type SwitchOptions struct {
	Label       string
	Description string
	Size        SwitchSize
	Tone        Tone
	Disabled    bool
	OnChange    func(bool)
}

// Switch renders an accessible, GPU-animated toggle switch backed by ui.SwitchBase
// (supporting click, Space/Enter keyboard activation, Tab focus ring, and 140 ms cubic
// ease-out horizontal knob glide + OKLab track color transition).
func Switch(checked *ui.Signal[bool], label string, onChange func(bool)) ui.Element {
	return SwitchWithOptions(checked, SwitchOptions{
		Label:    label,
		OnChange: onChange,
	})
}

// SwitchWithOptions renders a customizable GPU-animated toggle switch with semantic Tone,
// Size tier (28x16 / 36x20 / 44x24), optional description caption, Disabled state, and
// automatic 0px sharp industrial rendering when Theme.Radius <= 0.
func SwitchWithOptions(checked *ui.Signal[bool], opts SwitchOptions) ui.Element {
	if checked == nil {
		checked = ui.NewSignal(false)
	}
	var trackW, trackH float32 = 36, 20
	switch opts.Size {
	case SwitchSM:
		trackW, trackH = 28, 16
	case SwitchLG:
		trackW, trackH = 44, 24
	}

	el := ui.SwitchBase(checked).
		Group().
		FocusRing(false).
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(8),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		)
	if opts.Label != "" {
		el.Label(opts.Label)
	}
	if opts.Disabled {
		el.Disabled(true).Style(s.Opacity(0.45), s.Cursor(s.CursorDefault))
	}
	if opts.OnChange != nil {
		el.OnChange(func() {
			opts.OnChange(checked.Peek())
		})
	}

	tw := newSmoothTween(checked.Peek())

	el.Children(func() {
		track := ui.Box().
			Style(
				s.Width(trackW),
				s.Height(trackH),
				s.Shrink(0),
			).
			Draw(func(p *ui.Painter, r ui.Rect) {
				t := p.Theme()
				pos := tw.at(p, 140*time.Millisecond)
				offCol := t.Resolve(t.BorderStrong)
				if offCol.A == 0 {
					offCol = t.Resolve(t.Border).Mix(t.Resolve(t.Text), 0.18)
				}
				onCol := resolveToneColor(t, opts.Tone)
				trackCol := offCol.Mix(onCol, pos)

				const inset = float32(2)
				d := r.H - inset*2
				radius := r.H * 0.5
				knobRad := d * 0.5
				ringRad := radius + 2
				if t.Radius <= 0 {
					radius = 0
					knobRad = 0
					ringRad = 0
				}

				p.Fill(r, trackCol, radius)
				if pos < 0.99 {
					borderAlpha := (1 - pos) * 0.55
					p.Border(r, t.Resolve(t.BorderStrong).Alpha(borderAlpha), 1, radius)
				}
				if el.FocusVisible() {
					ringRect := ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}
					p.Border(ringRect, onCol.Alpha(0.75), 1.8, ringRad)
				}

				travel := max(0, r.W-r.H)
				kx := r.X + inset + pos*travel
				ky := r.Y + inset
				knob := ui.Rect{X: kx, Y: ky, W: d, H: d}
				p.Shadow(knob, knobRad, 0, 1, 2.5, 0, s.RGBA(0, 0, 0, 0.28))
				p.Fill(knob, s.RGB(255, 255, 255), knobRad)
			})

		ui.Effect(func() {
			tw.set(checked.Get())
			_ = el.FocusVisible()
			if c := ui.Current(); c != nil {
				_ = c.Theme()
			}
			track.Repaint()
		})

		if opts.Label != "" || opts.Description != "" {
			if opts.Description == "" {
				ui.Text(opts.Label).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
			} else {
				ui.Column().Style(s.Gap(1), s.MinWidth(0)).Children(func() {
					if opts.Label != "" {
						ui.Text(opts.Label).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
					}
					ui.Text(opts.Description).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
			}
		}
	})
	return el
}

// CheckboxOptions configures an encapsulated Checkbox control.
type CheckboxOptions struct {
	Label         string
	Description   string
	Indeterminate bool
	Tone          Tone
	Disabled      bool
	OnChange      func(bool)
}

// Checkbox renders an accessible checkbox backed by ui.CheckboxBase (supporting click,
// Space/Enter keyboard toggle, GroupHover border highlight, and FocusVisible ring).
func Checkbox(checked *ui.Signal[bool], label string, onChange func(bool)) ui.Element {
	return CheckboxWithOptions(checked, CheckboxOptions{
		Label:    label,
		OnChange: onChange,
	})
}

// CheckboxWithOptions renders a customizable checkbox supporting indeterminate dash state,
// semantic Tone, description caption, and Disabled state.
func CheckboxWithOptions(checked *ui.Signal[bool], opts CheckboxOptions) ui.Element {
	if checked == nil {
		checked = ui.NewSignal(false)
	}
	el := ui.CheckboxBase(checked).
		Group().
		FocusRing(false).
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Gap(7),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		)
	if opts.Label != "" {
		el.Label(opts.Label)
	}
	if opts.Disabled {
		el.Disabled(true).Style(s.Opacity(0.45), s.Cursor(s.CursorDefault))
	}
	if opts.OnChange != nil {
		el.OnChange(func() {
			opts.OnChange(checked.Peek())
		})
	}

	el.Children(func() {
		box := ui.Box().
			Style(
				s.Width(16),
				s.Height(16),
				rad(4),
				s.Shrink(0),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.BorderStrong),
				s.Background(s.Palette.Background),
				s.GroupHover(s.BorderColor(s.Palette.Accent)),
				s.Dynamic(func() s.Attr {
					if checked.Get() || opts.Indeterminate {
						return s.Of(
							s.BorderColor(s.Transparent),
							s.GroupHover(s.BorderColor(s.Transparent)),
						)
					}
					return s.Of()
				}),
			).
			Draw(func(p *ui.Painter, r ui.Rect) {
				t := p.Theme()
				cr := float32(4)
				ringR := float32(6)
				if t.Radius <= 0 {
					cr = 0
					ringR = 0
				} else {
					cr = 4 * (t.Radius / 4.0)
					ringR = cr + 2
				}
				isOn := checked.Peek()
				if isOn || opts.Indeterminate {
					fill := resolveToneColor(t, opts.Tone)
					p.Fill(r, fill, cr)
					ink := s.RGB(255, 255, 255)
					if opts.Tone == "" || opts.Tone == ToneAccent {
						if t.AccentText.A > 0 {
							ink = t.Resolve(t.AccentText)
						}
					}
					if opts.Indeterminate && !isOn {
						p.Fill(ui.Rect{X: r.X + r.W*0.24, Y: r.Y + r.H*0.5 - 1, W: r.W * 0.52, H: 2}, ink, min(1, cr))
					} else {
						var path ui.Path
						path.MoveTo(r.X+r.W*0.22, r.Y+r.H*0.53).
							LineTo(r.X+r.W*0.43, r.Y+r.H*0.73).
							LineTo(r.X+r.W*0.78, r.Y+r.H*0.30)
						p.StrokePath(&path, 1.9, ink)
					}
				}
				if el.FocusVisible() {
					ring := ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}
					p.Border(ring, resolveToneColor(t, opts.Tone).Alpha(0.75), 1.8, ringR)
				}
			})

		ui.Effect(func() {
			_ = checked.Get()
			_ = el.FocusVisible()
			if c := ui.Current(); c != nil {
				_ = c.Theme()
			}
			box.Repaint()
		})

		if opts.Label != "" || opts.Description != "" {
			if opts.Description == "" {
				ui.Text(opts.Label).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
			} else {
				ui.Column().Style(s.Gap(1), s.MinWidth(0)).Children(func() {
					if opts.Label != "" {
						ui.Text(opts.Label).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
					}
					ui.Text(opts.Description).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
			}
		}
	})
	return el
}

// SegmentOption defines one item in a Segmented control.
type SegmentOption struct {
	Key   string
	Label string
}

// Segmented renders a compact segmented option bar bound to active with stable button
// nodes (preserving focus across keyboard/mouse selection).
func Segmented(options []SegmentOption, active *ui.Signal[string], onChange func(string)) ui.Element {
	if active == nil {
		active = ui.NewSignal("")
	}
	return ui.Row().
		Role(ui.RoleGroup).
		Style(
			s.Padding(2),
			s.Gap(2),
			rad(6),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Align(s.Center),
			s.Shrink(0),
		).
		Children(func() {
			for _, item := range options {
				opt := item
				ui.ButtonBase().
					Label(opt.Label).
					Checked(func() bool { return active.Get() == opt.Key }).
					OnClick(func() {
						if active.Peek() == opt.Key {
							return
						}
						active.Set(opt.Key)
						if onChange != nil {
							onChange(opt.Key)
						}
					}).
					Style(
						s.Height(22),
						s.Padding(0, 10),
						rad(4),
						s.Align(s.Center),
						s.Justify(s.Center),
						s.BorderWidth(1),
						s.Dynamic(func() s.Attr {
							if active.Get() == opt.Key {
								return s.Of(
									s.Background(s.Palette.Surface),
									s.BorderColor(s.Palette.BorderStrong),
									s.TextColor(s.Palette.Text),
								)
							}
							return s.Of(
								s.Background(s.Transparent),
								s.BorderColor(s.Transparent),
								s.TextColor(s.Palette.TextMuted),
							)
						}),
						s.Hover(s.TextColor(s.Palette.Text)),
						s.Cursor(s.CursorPointer),
					).
					Children(func() {
						ui.Text(opt.Label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.SingleLine(true))
					})
			}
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

// TagInput renders a multi-tag chip input box backed by ui.TextInputBase: pressing Enter or ','
// appends a deduplicated pill tag, clicking 'x' removes a tag without losing focus, clicking
// anywhere in the field focuses the input, and pressing Backspace on empty text pops the last tag.
func TagInput(tags *ui.Signal[[]string], opts TagInputOptions) ui.Element {
	if tags == nil {
		tags = NewTagList()
	}
	draft := ui.NewSignal("")
	ph := opts.Placeholder
	if ph == "" {
		ph = "Add tag (Enter)..."
	}

	var inp *ui.TextInputElement

	commitDraft := func() {
		raw := draft.Peek()
		parts := strings.Split(raw, ",")
		cur := tags.Peek()
		changed := false
		for _, p := range parts {
			if next, added := AppendUniqueTag(cur, p); added {
				cur = next
				changed = true
			}
		}
		if changed {
			tags.Set(cur)
			if opts.OnChange != nil {
				opts.OnChange(cur)
			}
		}
		if inp != nil {
			inp.ReplaceText(0, math.MaxInt, "")
		} else {
			draft.Set("")
		}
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

	return ui.Row().
		OnClick(func() {
			if inp != nil {
				inp.Focus()
			}
		}).
		Style(
			s.Width(s.Fill),
			s.MinHeight(30),
			s.Padding(3, 6),
			s.Gap(5),
			s.Wrap(true),
			s.Align(s.Center),
			rad(5),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong)),
			s.FocusWithin(s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorText),
		).
		Children(func() {
			ui.Dynamic(func() {
				list := tags.Get()
				for idx, item := range list {
					i := idx
					tg := item
					ui.Row().
						KeepFocus().
						Style(
							s.Height(21), s.Padding(0, 5, 0, 7), s.Gap(4), rad(4),
							s.Align(s.Center),
							s.Background(s.Palette.Accent.Alpha(0.15)),
							s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.4)),
						).
						Children(func() {
							ui.Text(tg).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Accent))
							ui.ButtonBase().
								KeepFocus().
								Label("Remove "+tg).
								OnClick(func() { removeAt(i) }).
								Style(
									s.Width(14), s.Height(14), rad(3),
									s.Align(s.Center), s.Justify(s.Center),
									s.Hover(s.Background(s.Palette.Accent.Alpha(0.2))),
									s.Cursor(s.CursorPointer),
								).
								Children(func() {
									ui.Icon(svgClose).Style(s.Width(8.5), s.Height(8.5), s.TextColor(s.Palette.Accent))
								})
						})
				}
			})

			inp = ui.TextInputBase(draft).
				Placeholder(ph).
				OnSubmit(commitDraft).
				OnChange(func() {
					if strings.Contains(draft.Peek(), ",") {
						commitDraft()
					}
				}).
				OnTextKey(func(tk ui.TextKey) bool {
					if tk.Key == ui.KeyBackspace && tk.Mods == 0 && draft.Peek() == "" {
						if cur := tags.Peek(); len(cur) > 0 {
							removeAt(len(cur) - 1)
							return true
						}
					}
					return false
				})
			inp.Style(
				s.Grow(1),
				s.MinWidth(90),
				s.MinHeight(20),
				s.Padding(2, 2),
				s.FontSize(11.5),
				s.TextColor(s.Palette.Text),
				s.Overflow(s.Clip),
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
	Label      string
	Horizontal bool
	Disabled   bool
	OnChange   func(key string)
}

// RadioGroup renders mutually exclusive radio buttons built on MyGo's native ui.RadioGroup
// and ui.RadioBase (single Tab stop with roving Left/Right/Up/Down/Home/End arrow selection).
func RadioGroup(options []RadioOption, selected *ui.Signal[string], opts RadioOptions) ui.Element {
	if selected == nil {
		selected = ui.NewSignal("")
	}
	grp := ui.RadioGroup(func() {
		for _, item := range options {
			opt := item
			rb := ui.RadioBase(selected, opt.Key).
				Group().
				Label(opt.Label).
				FocusRing(false).
				Style(
					s.Direction(s.Horizontal),
					s.Align(s.Center),
					s.Gap(7),
					s.Cursor(s.CursorPointer),
					s.Shrink(0),
				)
			if opts.Disabled {
				rb.Disabled(true).Style(s.Opacity(0.45), s.Cursor(s.CursorDefault))
			}
			if opts.OnChange != nil {
				rb.OnChange(func() {
					opts.OnChange(selected.Peek())
				})
			}
			rb.Children(func() {
				dot := ui.Box().
					Style(
						s.Width(16), s.Height(16),
						s.Dynamic(func() s.Attr {
							if radPx(8) <= 0 {
								return s.Radius(0)
							}
							return s.Radius(8)
						}),
						s.Background(s.Palette.Background),
						s.BorderWidth(1.5),
						s.Dynamic(func() s.Attr {
							if selected.Get() == opt.Key {
								return s.BorderColor(s.Palette.Accent)
							}
							return s.BorderColor(s.Palette.BorderStrong)
						}),
						s.GroupHover(s.BorderColor(s.Palette.Accent)),
						s.Shrink(0),
					).
					Draw(func(p *ui.Painter, r ui.Rect) {
						t := p.Theme()
						innerRad := float32(4)
						ringRad := float32(10)
						if t.Radius <= 0 {
							innerRad = 0
							ringRad = 0
						}
						if selected.Peek() == opt.Key {
							const d = float32(8)
							inner := ui.Rect{X: r.X + (r.W-d)*0.5, Y: r.Y + (r.H-d)*0.5, W: d, H: d}
							p.Fill(inner, t.Resolve(t.Accent), innerRad)
						}
						if rb.FocusVisible() {
							ring := ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}
							p.Border(ring, t.Resolve(t.Accent).Alpha(0.75), 1.8, ringRad)
						}
					})
				ui.Effect(func() {
					_ = selected.Get()
					_ = rb.FocusVisible()
					if c := ui.Current(); c != nil {
						_ = c.Theme()
					}
					dot.Repaint()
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
	if opts.Label != "" {
		grp.Label(opts.Label)
	}
	if opts.Horizontal {
		grp.Style(s.Direction(s.Horizontal), s.Gap(14), s.Wrap(true), s.Align(s.Center))
	} else {
		grp.Style(s.Direction(s.Vertical), s.Gap(6))
	}
	return grp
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
			trimmed := strings.TrimSpace(p)
			if trimmed == "" {
				continue
			}
			if next, ok := AppendUniqueTag(cur, trimmed); ok {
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
				rad(7),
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
			ui.Text(func() string {
				if dragOver.Get() {
					return "Release to add files"
				}
				return title
			}).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			ui.Text(hint).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			if opts.ActionLabel != "" && opts.OnBrowse != nil {
				ui.ButtonBase().
					Label(opts.ActionLabel).
					OnClick(opts.OnBrowse).
					Style(
						s.Height(24), s.Padding(0, 10), rad(4),
						s.Align(s.Center), s.Justify(s.Center),
						s.Background(s.Palette.Accent.Alpha(0.15)),
						s.BorderWidth(1), s.BorderColor(s.Palette.Accent.Alpha(0.45)),
						s.Hover(s.Background(s.Palette.Accent.Alpha(0.24))),
						s.Cursor(s.CursorPointer),
					).
					Children(func() {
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
						s.Height(22), s.Padding(0, 6, 0, 8), s.Gap(5), rad(4),
						s.Align(s.Center),
						s.Background(s.Palette.Surface),
						s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					).Children(func() {
						disp := filepath.Base(fn)
						if disp == "" || disp == "." {
							disp = fn
						}
						lbl := ui.Text(disp).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.Text))
						if disp != fn {
							lbl.Tooltip(fn)
						}
						ui.ButtonBase().
							Label("Remove "+disp).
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
