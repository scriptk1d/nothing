// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/icons"
)

// InfoHelpPopover renders an unobtrusive 18x18 info icon button implementing ISO 9241-115:2024
// progressive disclosure: contextual help remains out of the primary visual field until hovered
// (tooltip) or clicked (bounded popover card).
func InfoHelpPopover(title string, helpTextFn func() string) ui.Element {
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
			ui.Icon(icons.Info).Style(s.Width(12), s.Height(12))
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
				GhostIconButton(icons.Close, "Close", false, func() {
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

// SearchInputOptions customizes SearchInput behavior and labels.
type SearchInputOptions struct {
	Placeholder   func() string
	ClearTooltip  string
	OnSubmit      func()
	TrailingExtra func()
}

// SearchInput renders a low-friction search/filter input with a leading search icon,
// Escape-to-clear and Enter-to-submit bindings, and an automatic 1-click clear button.
func SearchInput(querySig *ui.Signal[string], opts SearchInputOptions) ui.Element {
	clearTip := opts.ClearTooltip
	if clearTip == "" {
		clearTip = "Clear (Esc)"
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
		).Children(func() {
			ui.Icon(icons.Search).Style(s.Width(11.5), s.Height(11.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
			inp := ui.TextInput(querySig).
				Placeholder(func() string {
					if opts.Placeholder == nil {
						return ""
					}
					return opts.Placeholder()
				}).
				OnTextKey(func(tk ui.TextKey) bool {
					if tk.Key == ui.KeyEscape && querySig.Peek() != "" {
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
			ui.Show(func() bool { return querySig.Get() != "" }, func() {
				GhostIconButton(icons.Close, clearTip, false, func() {
					querySig.Set("")
				})
			})
		})

		if opts.TrailingExtra != nil {
			opts.TrailingExtra()
		}
	})
}

// PasswordInputOptions customizes a password/secret input field with an inline Show/Hide eye toggle.
type PasswordInputOptions struct {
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

// PasswordInput renders a password/token/PIN edit box with an inline eye reveal toggle button.
func PasswordInput(sig *ui.Signal[string], opts PasswordInputOptions) ui.Element {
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
			ic := icons.EyeOff
			if reveal {
				ic = icons.Eye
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
