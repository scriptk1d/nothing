// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package loading

import (
	"fmt"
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

// BarOptions configures a linear indeterminate or determinate shimmer loading bar.
type BarOptions struct {
	// Indeterminate renders an endless gliding shuttle animation when true (or when Percent < 0).
	Indeterminate bool
	// Percent specifies determinate completion in [0, 100] when Indeterminate is false.
	Percent float32
	// Shimmer animates a specular highlight sweep across a determinate progress fill.
	Shimmer bool
	// Height sets the bar track thickness in DIPs (defaults to 6).
	Height float32
	// Color overrides the fill color; otherwise Tone (default ToneAccent) is used.
	Color s.Color
	// Tone selects semantic palette coloring when Color is unset.
	Tone Tone
	// Label renders a header row above the track when non-empty.
	Label string
	// ShowValue prints the numeric percentage on the right of Label for determinate bars.
	ShowValue bool
	// Duration overrides one shuttle/shimmer cycle duration (defaults to 1400ms).
	Duration time.Duration
	// Paused freezes shuttle/shimmer motion while returning true.
	Paused func() bool
}

// Bar renders an indeterminate comet progress track or a determinate progress bar
// with an optional animated specular shimmer sweep.
func Bar(opts ...BarOptions) ui.Element {
	var o BarOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	indeterminate := o.Indeterminate || o.Percent < 0
	pct := o.Percent
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	h := o.Height
	if h <= 0 {
		h = 6
	}
	baseRad := h * 0.5
	cycle := o.Duration
	if cycle <= 0 {
		cycle = 1400 * time.Millisecond
	}
	accent := resolveColor(o.Color, o.Tone)

	buildTrack := func() ui.Element {
		track := ui.Box().
			Role(ui.RoleProgress).
			Label(func() string {
				if o.Label != "" {
					return o.Label
				}
				return "Loading progress"
			}()).
			Style(
				s.Width(s.Fill),
				s.Height(h),
				rad(baseRad),
				s.Shrink(0),
			)

		clk := &animClock{}
		pausedNow := false
		if o.Paused != nil {
			ui.Effect(func() {
				pausedNow = o.Paused()
				track.Repaint()
			})
		}

		track.Draw(func(p *ui.Painter, r ui.Rect) {
			if r.W < 4 || r.H < 1 {
				return
			}
			now := p.Now()
			if !clk.started {
				clk.start = now
				clk.started = true
			}
			if pausedNow && !clk.paused {
				clk.held = now.Sub(clk.start)
				clk.paused = true
			} else if !pausedNow && clk.paused {
				clk.start = now.Add(-clk.held)
				clk.paused = false
			}

			still := p.ReduceMotion()
			animating := indeterminate || o.Shimmer
			var cycles float64
			if animating && !still {
				elapsed := clk.held
				if !clk.paused {
					elapsed = now.Sub(clk.start)
					p.AnimationFrame()
				}
				cycles = float64(elapsed) / float64(cycle)
			}

			barRad := baseRad
			if th := p.Theme(); th != nil && th.Radius <= 0 {
				barRad = 0
			}
			p.Clip(r, barRad, func() {
				p.Fill(r, s.Palette.Border, barRad)

				if indeterminate {
					u := math.Mod(cycles+0.26, 1.0)
					if u < 0 {
						u += 1.0
					}
					// Primary elastic shuttle + secondary trailing pulse
					eased := float32(0.5 - 0.5*math.Cos(u*math.Pi))
					segW := r.W * float32(0.24+0.20*math.Sin(u*math.Pi))
					segX := r.X - segW + eased*(r.W+segW*1.65)
					segRect := ui.Rect{X: segX, Y: r.Y, W: segW, H: r.H}
					p.FillGradient(segRect, ui.LinearGradient{
						Angle: 90,
						Oklab: true,
						Stops: []ui.GradientStop{
							{Color: accent.Alpha(0.18), At: 0.0},
							{Color: accent, At: 0.55},
							{Color: accent.Alpha(0.85), At: 1.0},
						},
					}, barRad)
					return
				}

				fillW := r.W * (pct / 100.0)
				if fillW <= 0.5 {
					return
				}
				fillRect := ui.Rect{X: r.X, Y: r.Y, W: fillW, H: r.H}
				p.Fill(fillRect, accent, barRad)

				if o.Shimmer && !still {
					u := float32(math.Mod(cycles+0.32, 1.0))
					bandW := max(28, fillW*0.38)
					bandX := fillRect.X - bandW + u*(fillW+bandW*2)
					p.Clip(fillRect, barRad, func() {
						p.FillGradient(ui.Rect{X: bandX, Y: r.Y, W: bandW, H: r.H}, ui.LinearGradient{
							Angle: 90,
							Stops: []ui.GradientStop{
								{Color: s.RGBA(255, 255, 255, 0.0), At: 0.0},
								{Color: s.RGBA(255, 255, 255, 0.34), At: 0.5},
								{Color: s.RGBA(255, 255, 255, 0.0), At: 1.0},
							},
						}, 0)
					})
				}
			})
		})

		return track
	}
	if o.Label == "" && !o.ShowValue {
		return buildTrack()
	}
	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
			if o.Label != "" {
				ui.Text(o.Label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			}
			if !indeterminate && o.ShowValue {
				ui.Text(fmt.Sprintf("%.0f%%", pct)).Style(
					s.Font("monospace"),
					s.FontSize(10.5),
					s.TextColor(s.Palette.TextMuted),
				)
			}
		})
		buildTrack()
	})
}

// SkeletonOptions configures an animated shimmer skeleton placeholder block.
type SkeletonOptions struct {
	// Width in DIPs (0 fills available width).
	Width float32
	// Height in DIPs (defaults to 14).
	Height float32
	// Radius sets corner rounding in DIPs (defaults to 4; set Circle: true for avatar pills).
	Radius float32
	// Circle forces a circular Height x Height avatar placeholder.
	Circle bool
	// Duration overrides the shimmer sweep period (defaults to 1500ms).
	Duration time.Duration
	// Static disables the animated shimmer wave when true.
	Static bool
	// Paused freezes the shimmer sweep at its current position while returning true.
	Paused func() bool
}

// Skeleton renders a placeholder surface block with an animated GPU shimmer sweep.
func Skeleton(opts ...SkeletonOptions) ui.Element {
	var o SkeletonOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	h := o.Height
	if h <= 0 {
		h = 14
	}
	skelBaseRad := o.Radius
	if skelBaseRad <= 0 {
		skelBaseRad = 4
	}
	wAttr := s.Width(s.Fill)
	if o.Circle {
		wAttr = s.Width(h)
		skelBaseRad = h * 0.5
	} else if o.Width > 0 {
		wAttr = s.Width(o.Width)
	}
	cycle := o.Duration
	if cycle <= 0 {
		cycle = 1500 * time.Millisecond
	}

	el := ui.Box().Style(
		wAttr,
		s.Height(h),
		s.Dynamic(func() s.Attr {
			if radPx(4) <= 0 {
				return s.Radius(0)
			}
			if o.Circle {
				return s.Radius(skelBaseRad)
			}
			return s.Radius(radPx(skelBaseRad))
		}),
		s.Shrink(0),
	)

	clk := &animClock{}
	pausedNow := false
	if o.Paused != nil {
		ui.Effect(func() {
			pausedNow = o.Paused()
			el.Repaint()
		})
	}

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W < 2 || r.H < 2 {
			return
		}
		now := p.Now()
		if !clk.started {
			clk.start = now
			clk.started = true
		}
		if pausedNow && !clk.paused {
			clk.held = now.Sub(clk.start)
			clk.paused = true
		} else if !pausedNow && clk.paused {
			clk.start = now.Add(-clk.held)
			clk.paused = false
		}

		still := o.Static || p.ReduceMotion()
		var cycles float64
		if !still {
			elapsed := clk.held
			if !clk.paused {
				elapsed = now.Sub(clk.start)
				p.AnimationFrame()
			}
			cycles = float64(elapsed) / float64(cycle)
		}

		skelRad := skelBaseRad
		if th := p.Theme(); th != nil {
			if th.Radius <= 0 {
				skelRad = 0
			} else if !o.Circle {
				skelRad = skelBaseRad * (th.Radius / 4.0)
			}
		}
		p.Clip(r, skelRad, func() {
			p.Fill(r, s.Palette.SurfaceHover, skelRad)
			if !still {
				u := float32(math.Mod(cycles+0.35, 1.0))
				bandW := max(48, r.W*0.46)
				bandX := r.X - bandW + u*(r.W+bandW*2)
				hi := s.Palette.BorderStrong.Alpha(0.52)
				p.FillGradient(ui.Rect{X: bandX, Y: r.Y, W: bandW, H: r.H}, ui.LinearGradient{
					Angle: 100,
					Oklab: true,
					Stops: []ui.GradientStop{
						{Color: hi.Alpha(0.0), At: 0.0},
						{Color: hi, At: 0.5},
						{Color: hi.Alpha(0.0), At: 1.0},
					},
				}, 0)
			}
		})
	})
	return el
}

// SkeletonCard renders a composite avatar-and-lines shimmer skeleton placeholder
// suitable for pending cards, inspector rows, or feed entries.
func SkeletonCard(lines int, paused ...func() bool) ui.Element {
	if lines <= 0 {
		lines = 3
	}
	var pauseFn func() bool
	if len(paused) > 0 {
		pauseFn = paused[0]
	}
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(10, 12),
		s.Gap(8),
		rad(6),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Center)).Children(func() {
			Skeleton(SkeletonOptions{Height: 28, Circle: true, Paused: pauseFn})
			ui.Column().Style(s.Grow(1), s.Gap(5), s.MinWidth(0)).Children(func() {
				Skeleton(SkeletonOptions{Width: 132, Height: 11, Radius: 3, Paused: pauseFn})
				Skeleton(SkeletonOptions{Width: 86, Height: 9, Radius: 3, Paused: pauseFn})
			})
		})
		for i := 0; i < lines; i++ {
			w := float32(0)
			if i == lines-1 {
				w = 180
			}
			Skeleton(SkeletonOptions{Width: w, Height: 10, Radius: 3, Paused: pauseFn})
		}
	})
}

// Inline renders a compact horizontal loading indicator paired with a reactive or static text label.
func Inline[T ui.StringValue](label T, opts ...Options) ui.Element {
	o := firstOpt(opts)
	if o.Size <= 0 {
		o.Size = 14
	}
	variant := VariantRing
	return InlineVariant(variant, label, o)
}

// InlineVariant renders a compact horizontal loading indicator of the chosen Variant paired with a label.
func InlineVariant[T ui.StringValue](variant Variant, label T, opts ...Options) ui.Element {
	o := firstOpt(opts)
	if o.Size <= 0 {
		o.Size = 14
	}
	return ui.Row().Style(
		s.Align(s.Center),
		s.Gap(7),
		s.Shrink(0),
	).Children(func() {
		Render(variant, o)
		ui.Text(label).Style(
			s.FontSize(11),
			s.FontWeight(s.Medium),
			s.TextColor(s.Palette.Text),
			s.SingleLine(true),
		)
	})
}

// OverlayOptions customizes a container-scoped loading scrim and centered status card.
type OverlayOptions struct {
	// Variant chooses which vector spinner renders inside the overlay (defaults to VariantConic).
	Variant Variant
	// Tone selects semantic palette coloring (defaults to ToneAccent).
	Tone Tone
	// Size sets the spinner size in DIPs (defaults to 28).
	Size float32
	// Subtitle displays an optional secondary hint below the primary title.
	Subtitle string
	// ScrimAlpha adjusts backdrop opacity over underlying content (defaults to 0.72).
	ScrimAlpha float32
	// CancelLabel renders an optional Cancel action button when OnCancel is also set.
	CancelLabel string
	// OnCancel is invoked when the user clicks the optional Cancel button.
	OnCancel func()
	// Paused freezes the overlay's spinner while returning true.
	Paused func() bool
}

// Overlay mounts an absolute full-bleed loading scrim over its enclosing Relative
// container whenever active() returns true, blocking pointer events to underlying widgets.
func Overlay(active func() bool, title string, opts ...OverlayOptions) {
	if active == nil {
		return
	}
	var o OverlayOptions
	if len(opts) > 0 {
		o = opts[0]
	}
	variant := o.Variant
	if variant == "" {
		variant = VariantConic
	}
	size := o.Size
	if size <= 0 {
		size = 28
	}
	scrimAlpha := o.ScrimAlpha
	if scrimAlpha <= 0 || scrimAlpha > 1 {
		scrimAlpha = 0.72
	}
	cancelText := o.CancelLabel
	if cancelText == "" {
		cancelText = "Cancel"
	}

	ui.Dynamic(func() {
		if !active() {
			return
		}
		ui.Box().
			PassThrough(false).
			OnClick(func() {}).
			Label("Loading overlay").
			Style(
				s.Position(s.Absolute),
				s.Top(0),
				s.Right(0),
				s.Bottom(0),
				s.Left(0),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(s.Palette.Background.Alpha(scrimAlpha)),
			).
			Children(func() {
				ui.Column().Style(
					s.Padding(14, 20),
					s.Gap(8),
					rad(8),
					s.Align(s.Center),
					s.Background(s.Palette.Surface),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.BorderStrong),
					s.Shadow(s.BoxShadow{Y: 8, Blur: 24, Color: s.RGBA(0, 0, 0, 0.34)}),
				).Children(func() {
					Render(variant, Options{
						Size:   size,
						Tone:   o.Tone,
						Label:  title,
						Paused: o.Paused,
					})
					if title != "" {
						ui.Text(title).Style(
							s.FontSize(11.5),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Text),
						)
					}
					if o.Subtitle != "" {
						ui.Text(o.Subtitle).Style(
							s.FontSize(10.5),
							s.TextColor(s.Palette.TextMuted),
						)
					}
					if o.OnCancel != nil {
						ui.ButtonBase().
							Label(cancelText).
							OnClick(o.OnCancel).
							Style(
								s.Height(22),
								s.Padding(0, 10),
								rad(4),
								s.Align(s.Center),
								s.Justify(s.Center),
								s.Background(s.Palette.SurfaceHover),
								s.BorderWidth(1),
								s.BorderColor(s.Palette.BorderStrong),
								s.TextColor(s.Palette.Text),
								s.Hover(s.BorderColor(s.Palette.Accent)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Text(cancelText).Style(s.FontSize(10.5), s.FontWeight(s.Medium))
							})
					}
				})
			})
	})
}
