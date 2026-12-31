// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package button provides atomic, zero-sibling-dependency desktop button primitives
// for MyGo enforcing a strict 3-tier height hierarchy:
//   - SizeMD (28px): dialog footers and primary form CTAs
//   - SizeSM (24px): toolbars, filter chips, and icon actions
//   - SizeXS (21px): dense status bars and inline metadata pills
package button

import (
	"math"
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

// Variant selects the semantic visual treatment of a button.
type Variant string

const (
	VariantPrimary   Variant = "primary"
	VariantSecondary Variant = "secondary"
	VariantDanger    Variant = "danger"
	VariantChip      Variant = "chip"
	VariantGhost     Variant = "ghost"
)

// Size selects one of the standardized desktop button height tiers.
type Size string

const (
	SizeMD Size = "md" // 28px modal/form CTA height
	SizeSM Size = "sm" // 24px toolbar height
	SizeXS Size = "xs" // 21px compact status pill height
)

// Options configures a general-purpose atomic button via Render.
type Options struct {
	Label          string
	LoadingLabel   string
	LoadingTooltip string
	Tooltip        string
	DisabledReason string
	Icon           *ui.SVG
	Variant        Variant
	Size           Size
	Active         bool
	Loading        bool
	Disabled       bool
	KeepFocus      bool
	OnClick        func()
}

func inlineButtonSpinner(size float32, fg s.Color) ui.Element {
	var (
		started bool
		start   time.Time
		path    ui.Path
	)
	const cycle = 950 * time.Millisecond
	return ui.Box().
		Style(s.Width(size), s.Height(size), s.Shrink(0)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W < 2 || r.H < 2 {
				return
			}
			now := p.Now()
			if !started {
				start = now
				started = true
			}
			var cycles float64
			if !p.ReduceMotion() {
				cycles = float64(now.Sub(start)) / float64(cycle)
				p.AnimationFrame()
			}
			dim := min(r.W, r.H)
			sw := max(1.4, dim*0.13)
			cx, cy := r.X+r.W*0.5, r.Y+r.H*0.5
			radius := max(1.5, (dim-sw)*0.5-0.4)

			path.Reset().Circle(cx, cy, radius)
			p.StrokePath(&path, sw, fg.Alpha(0.24))

			sweep := float32(0.28 + 0.42*(0.5-0.5*math.Cos(cycles*2*math.Pi)))
			rotDeg := float32(math.Mod(cycles*360.0*1.35+295.0, 360.0))
			p.Transform(ui.Rotation(rotDeg).Around(cx, cy), func() {
				path.Reset().Circle(cx, cy, radius).Trim(0, sweep).Cap(ui.RoundCap)
				p.StrokePath(&path, sw, fg)
			})
		})
}

// Render builds a configurable button adhering to the 3-tier desktop height system.
func Render(opts Options) ui.Element {
	h := float32(28)
	padX := float32(12)
	baseRad := float32(5)
	spinSize := float32(12)
	switch opts.Size {
	case SizeSM:
		h, padX, baseRad, spinSize = 24, 9, 4, 11.5
	case SizeXS:
		h, padX, baseRad, spinSize = 21, 7, 4, 10.5
	}

	bg := s.Palette.Surface
	border := s.Palette.BorderStrong
	fg := s.Palette.Text
	bw := float32(1)
	weight := s.Medium
	hoverAttr := s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent))

	switch opts.Variant {
	case VariantPrimary:
		bg = s.Palette.Accent
		border = s.Palette.Accent
		fg = s.Palette.AccentText
		weight = s.Semibold
		hoverAttr = s.Hover(s.Background(s.Palette.AccentHover), s.BorderColor(s.Palette.AccentHover))
	case VariantDanger:
		bg = s.Hex("#DC2626")
		border = s.Hex("#DC2626")
		fg = s.Hex("#FFFFFF")
		weight = s.Semibold
		hoverAttr = s.Hover(s.Opacity(0.88))
	case VariantChip:
		bg = s.Palette.Background
		border = s.Palette.Border
		weight = s.Regular
		if opts.Active {
			fg = s.Palette.Accent
			bg = s.Palette.SurfaceHover
			border = s.Palette.Accent
			weight = s.Semibold
		}
	case VariantGhost:
		bg = s.Transparent
		bw = 0
		fg = s.Palette.TextMuted
		weight = s.Regular
		if opts.Active {
			fg = s.Palette.Accent
			bg = s.Palette.SurfaceHover
			weight = s.Semibold
		}
		hoverAttr = s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text))
	}

	inactive := opts.Disabled || opts.Loading
	cursor := s.CursorPointer
	opacity := float32(1.0)
	if opts.Disabled {
		cursor = s.CursorDefault
		opacity = 0.48
		hoverAttr = s.Of()
	} else if opts.Loading {
		cursor = s.CursorDefault
		opacity = 0.84
		hoverAttr = s.Of()
	}

	displayLabel := opts.Label
	if opts.Loading && opts.LoadingLabel != "" {
		displayLabel = opts.LoadingLabel
	}

	tip := opts.Tooltip
	if opts.Disabled && opts.DisabledReason != "" {
		if tip != "" && tip != opts.DisabledReason {
			tip = tip + " — " + opts.DisabledReason
		} else {
			tip = opts.DisabledReason
		}
	} else if opts.Loading {
		if opts.LoadingTooltip != "" {
			tip = opts.LoadingTooltip
		} else if tip == "" {
			if opts.LoadingLabel != "" {
				tip = opts.LoadingLabel
			} else {
				tip = "Working..."
			}
		}
	}

	btn := ui.ButtonBase().
		Label(displayLabel).
		Tooltip(tip).
		Disabled(inactive).
		Style(
			s.Height(h),
			s.Padding(0, padX),
			s.Gap(5),
			s.Align(s.Center),
			s.Justify(s.Center),
			rad(baseRad),
			s.Background(bg),
			s.BorderWidth(bw),
			s.BorderColor(border),
			s.TextColor(fg),
			s.Opacity(opacity),
			hoverAttr,
			s.Cursor(cursor),
			s.Shrink(0),
		)
	if opts.KeepFocus {
		btn.KeepFocus()
	}
	if opts.OnClick != nil && !inactive {
		btn = btn.OnClick(opts.OnClick)
	}
	return btn.Children(func() {
		if opts.Loading {
			inlineButtonSpinner(spinSize, fg)
		} else if opts.Icon != nil {
			ui.Icon(opts.Icon).Style(s.Width(12), s.Height(12), s.TextColor(fg), s.Shrink(0))
		}
		if displayLabel != "" {
			ui.Text(displayLabel).Style(
				s.FontSize(11),
				s.FontWeight(weight),
				s.TextColor(fg),
				s.SingleLine(true),
			)
		}
	})
}

// Loading renders an active busy/loading button with an inline animated spinner and disabled click handling.
func Loading(label string, variant Variant, size Size) ui.Element {
	return Render(Options{
		Label:   label,
		Variant: variant,
		Size:    size,
		Loading: true,
	})
}

// Primary renders a standardized solid accent CTA button (28px modal footer height).
func Primary[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(28),
		s.Padding(0, 12),
		rad(5),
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

// PrimarySM renders a compact solid accent button (24px toolbar height).
func PrimarySM[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(24),
		s.Padding(0, 9),
		rad(4),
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

// Secondary renders a standardized neutral-outlined secondary button (28px modal footer height).
func Secondary[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(28),
		s.Padding(0, 12),
		rad(5),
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

// SecondarySM renders a compact neutral-outlined button (24px toolbar height).
func SecondarySM[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(24),
		s.Padding(0, 9),
		rad(4),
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

// Danger renders a solid semantic-danger CTA button (28px modal footer height).
func Danger[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(28),
		s.Padding(0, 12),
		rad(5),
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

// DangerSM renders a compact semantic-danger button (24px toolbar height).
func DangerSM[T ui.StringValue](label T, onClick func()) ui.Element {
	btn := ui.Button(label).Style(
		s.Height(24),
		s.Padding(0, 9),
		rad(4),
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

// Chip renders a compact 24px clickable pill chip with an explicit border.
func Chip(text, tip string, active bool, onClick func()) ui.Element {
	return Render(Options{
		Label:   text,
		Tooltip: tip,
		Variant: VariantChip,
		Size:    SizeSM,
		Active:  active,
		OnClick: onClick,
	})
}

// GhostIcon renders a borderless 24x24 icon action button with tooltip.
func GhostIcon(icon *ui.SVG, labelAndTip string, active bool, onClick func()) ui.Element {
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
			rad(4),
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

// GhostPill renders a compact 21px borderless text/status pill.
func GhostPill(text, tip string, active bool, onClick func()) ui.Element {
	return Render(Options{
		Label:   text,
		Tooltip: tip,
		Variant: VariantGhost,
		Size:    SizeXS,
		Active:  active,
		OnClick: onClick,
	})
}

// GhostIconTextPill renders a compact 21px borderless toolbar pill combining a vector icon and text.
func GhostIconTextPill(icon *ui.SVG, text, tip string, active bool, onClick func()) ui.Element {
	return Render(Options{
		Label:   text,
		Tooltip: tip,
		Icon:    icon,
		Variant: VariantGhost,
		Size:    SizeXS,
		Active:  active,
		OnClick: onClick,
	})
}
