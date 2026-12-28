// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package loading provides atomic, zero-sibling-dependency GPU vector loading
// animations, indeterminate/shimmer progress bars, animated shimmer skeletons,
// inline status indicators, and container loading overlays for MyGo applications.
//
// All animations run directly on MyGo's paint clock (ui.Painter.Now and
// ui.Painter.AnimationFrame / AnimationFrameRate) without triggering reactive
// signal bindings or layout passes, pause automatically when off-screen, and
// honor desktop reduced-motion preferences (ui.Painter.ReduceMotion).
package loading

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Tone selects semantic palette coloring for loading indicators and bars.
type Tone string

const (
	ToneAccent  Tone = "accent"
	ToneNeutral Tone = "neutral"
	ToneSuccess Tone = "success"
	ToneWarning Tone = "warning"
	ToneDanger  Tone = "danger"
)

// ToneColor resolves a semantic Tone to its theme-aware style.Color.
func ToneColor(tone Tone) s.Color {
	switch tone {
	case ToneSuccess:
		return s.Hex("#34d399")
	case ToneWarning:
		return s.Hex("#fbbf24")
	case ToneDanger:
		return s.Hex("#f87171")
	case ToneNeutral:
		return s.Palette.TextMuted
	default:
		return s.Palette.Accent
	}
}

// Variant identifies one of the built-in GPU vector loading indicator styles.
type Variant string

const (
	VariantRing       Variant = "ring"
	VariantConic      Variant = "conic"
	VariantSpokes     Variant = "spokes"
	VariantDualOrbit  Variant = "dual_orbit"
	VariantDotsBounce Variant = "dots_bounce"
	VariantDotsPulse  Variant = "dots_pulse"
	VariantBarsWave   Variant = "bars_wave"
	VariantRipple     Variant = "ripple"
	VariantOrbit      Variant = "orbit"
	VariantGrid       Variant = "grid"
	VariantRadar      Variant = "radar"
	VariantMorph      Variant = "morph"
)

// DefaultSize is the default height in DIPs when Options.Size is unset (<= 0).
const DefaultSize float32 = 20

// Options configures a vector loading animation element.
type Options struct {
	// Size sets the indicator height in DIPs (defaults to 20). Width equals Size
	// multiplied by the variant's natural aspect ratio.
	Size float32
	// Color overrides the indicator ink color. When unset, Tone (defaulting to
	// ToneAccent) determines the color.
	Color s.Color
	// Tone selects a semantic color when Color is left unset.
	Tone Tone
	// Duration overrides the time of one full animation cycle.
	Duration time.Duration
	// FrameRate caps repaint frequency via ui.Painter.AnimationFrameRate when > 0
	// (0 uses the display's native refresh rate).
	FrameRate float32
	// StrokeWidth overrides stroke thickness in DIPs for stroke-based variants.
	StrokeWidth float32
	// Label sets the accessible name exposed on ui.RoleProgress (defaults to "Loading").
	Label string
	// Paused freezes the animation at its current phase while returning true and
	// resumes smoothly from that exact phase when false again. Evaluated inside
	// a reactive ui.Effect so signal reads are tracked automatically.
	Paused func() bool
}

// Spec describes a registered loading indicator variant for galleries and pickers.
type Spec struct {
	Variant     Variant
	Name        string
	Description string
	New         func(opts ...Options) ui.Element
}

// All returns the complete catalog of 12 GPU vector loading indicator variants.
func All() []Spec {
	return []Spec{
		{Variant: VariantRing, Name: "Elastic Ring", Description: "Variable-sweep arc over a subtle circular track", New: Ring},
		{Variant: VariantConic, Name: "Conic Comet", Description: "360-deg OKLab conic gradient ring with glowing head cap", New: Conic},
		{Variant: VariantSpokes, Name: "Radial Spokes", Description: "12-spoke desktop activity wheel with stepped decay", New: Spokes},
		{Variant: VariantDualOrbit, Name: "Dual Orbit", Description: "Counter-rotating concentric outer and inner arcs", New: DualOrbit},
		{Variant: VariantDotsBounce, Name: "Bouncing Dots", Description: "Three staggered dots with harmonic vertical bounce", New: DotsBounce},
		{Variant: VariantDotsPulse, Name: "Pulsing Dots", Description: "Three horizontal dots pulsing in scale and opacity", New: DotsPulse},
		{Variant: VariantBarsWave, Name: "Wave Bars", Description: "Five symmetric equalizer bars oscillating in phase", New: BarsWave},
		{Variant: VariantRipple, Name: "Sonar Ripple", Description: "Dual expanding concentric rings fading outward", New: Ripple},
		{Variant: VariantOrbit, Name: "Orbital Trail", Description: "Eight planetary dots revolving with comet size taper", New: Orbit},
		{Variant: VariantGrid, Name: "Matrix Grid", Description: "3x3 micro-tile grid with diagonal brightness wave", New: Grid},
		{Variant: VariantRadar, Name: "Radar Sweep", Description: "Circular reticle with rotating sweep beam and target flare", New: Radar},
		{Variant: VariantMorph, Name: "Kinetic Morph", Description: "Counter-rotating rounded frame and inner core", New: Morph},
	}
}

type variantDef struct {
	cycle  time.Duration
	aspect float32
	draw   func(ctx *drawCtx)
}

type drawCtx struct {
	p      *ui.Painter
	path   *ui.Path
	color  s.Color
	opts   Options
	x, y   float32
	w, h   float32
	dim    float32
	cycles float64
	still  bool
}

type animClock struct {
	started bool
	start   time.Time
	held    time.Duration
	paused  bool
	path    ui.Path
}

func resolveColor(c s.Color, tone Tone) s.Color {
	if c.IsSet() {
		return c
	}
	return ToneColor(tone)
}

func firstOpt(opts []Options) Options {
	if len(opts) > 0 {
		return opts[0]
	}
	return Options{}
}

func lookupVariant(v Variant) variantDef {
	switch v {
	case VariantConic:
		return variantDef{cycle: 950 * time.Millisecond, aspect: 1.0, draw: drawConic}
	case VariantSpokes:
		return variantDef{cycle: 960 * time.Millisecond, aspect: 1.0, draw: drawSpokes}
	case VariantDualOrbit:
		return variantDef{cycle: 1200 * time.Millisecond, aspect: 1.0, draw: drawDualOrbit}
	case VariantDotsBounce:
		return variantDef{cycle: 1050 * time.Millisecond, aspect: 2.1, draw: drawDotsBounce}
	case VariantDotsPulse:
		return variantDef{cycle: 1100 * time.Millisecond, aspect: 2.1, draw: drawDotsPulse}
	case VariantBarsWave:
		return variantDef{cycle: 1000 * time.Millisecond, aspect: 1.3, draw: drawBarsWave}
	case VariantRipple:
		return variantDef{cycle: 1500 * time.Millisecond, aspect: 1.0, draw: drawRipple}
	case VariantOrbit:
		return variantDef{cycle: 1150 * time.Millisecond, aspect: 1.0, draw: drawOrbit}
	case VariantGrid:
		return variantDef{cycle: 1250 * time.Millisecond, aspect: 1.0, draw: drawGrid}
	case VariantRadar:
		return variantDef{cycle: 1600 * time.Millisecond, aspect: 1.0, draw: drawRadar}
	case VariantMorph:
		return variantDef{cycle: 1400 * time.Millisecond, aspect: 1.0, draw: drawMorph}
	default:
		return variantDef{cycle: 1100 * time.Millisecond, aspect: 1.0, draw: drawRing}
	}
}

// Render constructs an animated vector loading indicator of the requested Variant.
func Render(variant Variant, opts ...Options) ui.Element {
	o := firstOpt(opts)
	def := lookupVariant(variant)
	size := o.Size
	if size <= 0 {
		size = DefaultSize
	}
	cycle := def.cycle
	if o.Duration > 0 {
		cycle = o.Duration
	}
	label := o.Label
	if label == "" {
		label = "Loading"
	}
	ink := resolveColor(o.Color, o.Tone)

	el := ui.Box().
		Role(ui.RoleProgress).
		Label(label).
		Style(
			s.Width(size*def.aspect),
			s.Height(size),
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

		still := p.ReduceMotion()
		var cycles float64
		if !still {
			elapsed := clk.held
			if !clk.paused {
				elapsed = now.Sub(clk.start)
				if o.FrameRate > 0 {
					p.AnimationFrameRate(o.FrameRate)
				} else {
					p.AnimationFrame()
				}
			}
			if cycle > 0 {
				cycles = float64(elapsed) / float64(cycle)
			}
		}

		dim := min(r.H, r.W/def.aspect)
		w := dim * def.aspect
		h := dim
		ctx := drawCtx{
			p:      p,
			path:   &clk.path,
			color:  ink,
			opts:   o,
			x:      r.X + (r.W-w)*0.5,
			y:      r.Y + (r.H-h)*0.5,
			w:      w,
			h:      h,
			dim:    dim,
			cycles: cycles,
			still:  still,
		}
		def.draw(&ctx)
	})
	return el
}

// Spinner renders the default elastic ring loading indicator (alias for Ring).
func Spinner(opts ...Options) ui.Element { return Render(VariantRing, opts...) }

// Ring renders a variable-sweep elastic arc spinner over a subtle circular track.
func Ring(opts ...Options) ui.Element { return Render(VariantRing, opts...) }

// Conic renders a 360-degree OKLab conic-gradient comet ring spinner.
func Conic(opts ...Options) ui.Element { return Render(VariantConic, opts...) }

// Spokes renders a 12-spoke radial desktop activity spinner.
func Spokes(opts ...Options) ui.Element { return Render(VariantSpokes, opts...) }

// DualOrbit renders counter-rotating outer and inner concentric arcs.
func DualOrbit(opts ...Options) ui.Element { return Render(VariantDualOrbit, opts...) }

// DotsBounce renders three staggered bouncing status dots.
func DotsBounce(opts ...Options) ui.Element { return Render(VariantDotsBounce, opts...) }

// DotsPulse renders three horizontal scale-and-opacity pulsing dots.
func DotsPulse(opts ...Options) ui.Element { return Render(VariantDotsPulse, opts...) }

// BarsWave renders five symmetric phase-shifted equalizer wave bars.
func BarsWave(opts ...Options) ui.Element { return Render(VariantBarsWave, opts...) }

// Ripple renders dual expanding sonar rings fading from a center point.
func Ripple(opts ...Options) ui.Element { return Render(VariantRipple, opts...) }

// Orbit renders eight planetary dots revolving with a comet size taper.
func Orbit(opts ...Options) ui.Element { return Render(VariantOrbit, opts...) }

// Grid renders a 3x3 rounded tile matrix pulsing in a diagonal wave.
func Grid(opts ...Options) ui.Element { return Render(VariantGrid, opts...) }

// Radar renders a circular radar reticle with a rotating sweep beam and target blip.
func Radar(opts ...Options) ui.Element { return Render(VariantRadar, opts...) }

// Morph renders a counter-rotating geometric rounded-frame and core indicator.
func Morph(opts ...Options) ui.Element { return Render(VariantMorph, opts...) }

func strokeFor(dim, custom, ratio, floor float32) float32 {
	if custom > 0 {
		return custom
	}
	return max(floor, dim*ratio)
}

func drawRing(c *drawCtx) {
	sw := strokeFor(c.dim, c.opts.StrokeWidth, 0.115, 1.6)
	cx, cy := c.x+c.w*0.5, c.y+c.h*0.5
	radius := max(2, (c.dim-sw)*0.5-0.5)

	c.path.Reset().Circle(cx, cy, radius)
	c.p.StrokePath(c.path, sw, c.color.Alpha(0.16))

	sweep := float32(0.28 + 0.44*(0.5-0.5*math.Cos(c.cycles*2*math.Pi)))
	rotDeg := float32(math.Mod(c.cycles*360.0*1.35+295.0, 360.0))
	c.p.Transform(ui.Rotation(rotDeg).Around(cx, cy), func() {
		c.path.Reset().Circle(cx, cy, radius).Trim(0, sweep).Cap(ui.RoundCap)
		c.p.StrokePath(c.path, sw, c.color)
	})
}

func drawConic(c *drawCtx) {
	sw := strokeFor(c.dim, c.opts.StrokeWidth, 0.125, 1.8)
	cx, cy := c.x+c.w*0.5, c.y+c.h*0.5
	radius := max(2, (c.dim-sw)*0.5-0.5)
	angleDeg := float32(math.Mod(c.cycles*360.0+42.0, 360.0))

	c.path.Reset().Circle(cx, cy, radius)
	c.p.StrokePathConicGradient(c.path, sw, ui.ConicGradient{
		Angle: angleDeg,
		Oklab: true,
		Stops: []ui.GradientStop{
			{Color: c.color.Alpha(0.02), At: 0.00},
			{Color: c.color.Alpha(0.14), At: 0.28},
			{Color: c.color.Alpha(0.58), At: 0.74},
			{Color: c.color, At: 1.00},
		},
	})

	rad := float64(angleDeg) * math.Pi / 180.0
	hx := cx + radius*float32(math.Sin(rad))
	hy := cy - radius*float32(math.Cos(rad))
	capR := sw * 0.5
	c.p.Fill(ui.Rect{X: hx - capR, Y: hy - capR, W: capR * 2, H: capR * 2}, c.color, capR)
}

func drawSpokes(c *drawCtx) {
	const count = 12
	cx, cy := c.x+c.w*0.5, c.y+c.h*0.5
	spokeW := max(1.4, c.dim*0.09)
	spokeLen := max(2.2, c.dim*0.26)
	innerR := c.dim * 0.20
	head := int(math.Floor(c.cycles*count)) % count
	if head < 0 {
		head += count
	}

	for i := 0; i < count; i++ {
		age := (head - i) % count
		if age < 0 {
			age += count
		}
		alpha := max(float32(0.15), 1.0-float32(age)*0.078)
		deg := float32(i) * (360.0 / count)
		c.p.Transform(ui.Rotation(deg).Around(cx, cy), func() {
			c.p.Fill(
				ui.Rect{X: cx - spokeW*0.5, Y: cy - innerR - spokeLen, W: spokeW, H: spokeLen},
				c.color.Alpha(alpha),
				spokeW*0.5,
			)
		})
	}
}

func drawDualOrbit(c *drawCtx) {
	sw := strokeFor(c.dim, c.opts.StrokeWidth, 0.10, 1.5)
	cx, cy := c.x+c.w*0.5, c.y+c.h*0.5
	rOuter := max(3, (c.dim-sw)*0.5-0.5)
	rInner := max(2, rOuter*0.58)

	c.path.Reset().Circle(cx, cy, rOuter)
	c.p.StrokePath(c.path, sw, c.color.Alpha(0.13))
	c.path.Reset().Circle(cx, cy, rInner)
	c.p.StrokePath(c.path, sw*0.85, c.color.Alpha(0.13))

	outerDeg := float32(math.Mod(c.cycles*360.0+310.0, 360.0))
	c.p.Transform(ui.Rotation(outerDeg).Around(cx, cy), func() {
		c.path.Reset().Circle(cx, cy, rOuter).Trim(0, 0.34).Cap(ui.RoundCap)
		c.p.StrokePath(c.path, sw, c.color)
	})

	innerDeg := float32(math.Mod(-c.cycles*360.0*1.35+125.0, 360.0))
	c.p.Transform(ui.Rotation(innerDeg).Around(cx, cy), func() {
		c.path.Reset().Circle(cx, cy, rInner).Trim(0, 0.38).Cap(ui.RoundCap)
		c.p.StrokePath(c.path, sw*0.85, c.color.Alpha(0.82))
	})
}

func drawDotsBounce(c *drawCtx) {
	const count = 3
	dotR := max(1.8, c.dim*0.165)
	amp := c.dim * 0.24
	stepX := (c.w - dotR*2) / float32(count-1)
	baseY := c.y + c.h*0.60

	for i := 0; i < count; i++ {
		phi := c.cycles*2*math.Pi - float64(i)*0.92 + 0.55
		lift := float32(math.Max(0, math.Sin(phi)))
		cx := c.x + dotR + float32(i)*stepX
		cy := baseY - lift*amp
		r := dotR * (0.88 + 0.14*lift)
		alpha := 0.45 + 0.55*lift
		c.p.Fill(ui.Rect{X: cx - r, Y: cy - r, W: r * 2, H: r * 2}, c.color.Alpha(alpha), r)
	}
}

func drawDotsPulse(c *drawCtx) {
	const count = 3
	maxR := max(1.8, c.dim*0.175)
	stepX := (c.w - maxR*2) / float32(count-1)
	cy := c.y + c.h*0.5

	for i := 0; i < count; i++ {
		phi := c.cycles*2*math.Pi - float64(i)*1.05 + 0.6
		wave := float32(0.5 + 0.5*math.Sin(phi))
		r := maxR * (0.56 + 0.44*wave)
		alpha := 0.28 + 0.72*wave
		cx := c.x + maxR + float32(i)*stepX
		c.p.Fill(ui.Rect{X: cx - r, Y: cy - r, W: r * 2, H: r * 2}, c.color.Alpha(alpha), r)
	}
}

func drawBarsWave(c *drawCtx) {
	const count = 5
	gap := max(1.5, c.w*0.075)
	barW := max(1.6, (c.w-gap*float32(count-1))/float32(count))
	totalW := barW*count + gap*float32(count-1)
	startX := c.x + (c.w-totalW)*0.5
	cy := c.y + c.h*0.5

	for i := 0; i < count; i++ {
		phi := c.cycles*2*math.Pi - float64(i)*0.72 + 0.75
		wave := float32(0.5 + 0.5*math.Sin(phi))
		bh := c.h * (0.24 + 0.68*wave)
		alpha := 0.40 + 0.60*wave
		bx := startX + float32(i)*(barW+gap)
		c.p.Fill(ui.Rect{X: bx, Y: cy - bh*0.5, W: barW, H: bh}, c.color.Alpha(alpha), barW*0.5)
	}
}

func drawRipple(c *drawCtx) {
	sw := strokeFor(c.dim, c.opts.StrokeWidth, 0.085, 1.3)
	cx, cy := c.x+c.w*0.5, c.y+c.h*0.5
	maxR := max(3, (c.dim-sw)*0.5-0.5)

	for i := 0; i < 2; i++ {
		u := math.Mod(c.cycles+0.22+float64(i)*0.5, 1.0)
		if u < 0 {
			u += 1.0
		}
		eased := float32(1.0 - (1.0-u)*(1.0-u))
		rad := maxR * (0.14 + 0.86*eased)
		alpha := (1.0 - float32(u)) * 0.92
		c.path.Reset().Circle(cx, cy, rad)
		c.p.StrokePath(c.path, max(1.0, sw*(1.1-0.4*float32(u))), c.color.Alpha(alpha))
	}

	coreR := max(1.5, c.dim*0.075)
	c.p.Fill(ui.Rect{X: cx - coreR, Y: cy - coreR, W: coreR * 2, H: coreR * 2}, c.color.Alpha(0.88), coreR)
}

func drawOrbit(c *drawCtx) {
	const count = 8
	cx, cy := c.x+c.w*0.5, c.y+c.h*0.5
	orbitR := c.dim * 0.35
	maxDotR := max(1.5, c.dim*0.105)

	for i := 0; i < count; i++ {
		frac := float32(i) / float32(count)
		theta := c.cycles*2*math.Pi - float64(i)*(2*math.Pi/count) - math.Pi*0.35
		dx := cx + orbitR*float32(math.Cos(theta))
		dy := cy + orbitR*float32(math.Sin(theta))
		r := maxDotR * (1.0 - 0.52*frac)
		alpha := 1.0 - 0.80*frac
		c.p.Fill(ui.Rect{X: dx - r, Y: dy - r, W: r * 2, H: r * 2}, c.color.Alpha(alpha), r)
	}
}

func drawGrid(c *drawCtx) {
	pad := c.dim * 0.08
	span := c.dim - pad*2
	gap := max(1.4, span*0.10)
	cell := (span - gap*2) / 3.0
	rad := max(1.2, cell*0.26)

	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			diag := float64(row + col)
			phi := c.cycles*2*math.Pi - diag*0.68 + 0.85
			wave := float32(0.5 + 0.5*math.Sin(phi))
			scale := 0.72 + 0.28*wave
			sCell := cell * scale
			cx := c.x + pad + float32(col)*(cell+gap) + (cell-sCell)*0.5
			cy := c.y + pad + float32(row)*(cell+gap) + (cell-sCell)*0.5
			alpha := 0.24 + 0.76*wave
			c.p.Fill(ui.Rect{X: cx, Y: cy, W: sCell, H: sCell}, c.color.Alpha(alpha), rad*scale)
		}
	}
}

func drawRadar(c *drawCtx) {
	sw := strokeFor(c.dim, c.opts.StrokeWidth, 0.075, 1.2)
	cx, cy := c.x+c.w*0.5, c.y+c.h*0.5
	radius := max(3, (c.dim-sw)*0.5-0.5)
	angleDeg := float32(math.Mod(c.cycles*360.0+52.0, 360.0))

	// Subtle radar sweep glow inside disc
	c.path.Reset().Circle(cx, cy, radius)
	c.p.FillPathConicGradient(c.path, ui.ConicGradient{
		Angle: angleDeg,
		Oklab: true,
		Stops: []ui.GradientStop{
			{Color: s.Transparent, At: 0.00},
			{Color: s.Transparent, At: 0.72},
			{Color: c.color.Alpha(0.36), At: 1.00},
		},
	})

	// Outer & inner range rings
	c.p.StrokePath(c.path, sw, c.color.Alpha(0.42))
	c.path.Reset().Circle(cx, cy, radius*0.52)
	c.p.StrokePath(c.path, max(1.0, sw*0.75), c.color.Alpha(0.20))

	// Sweep needle line
	rad := float64(angleDeg) * math.Pi / 180.0
	nx := cx + radius*float32(math.Sin(rad))
	ny := cy - radius*float32(math.Cos(rad))
	c.p.Line(cx, cy, nx, ny, max(1.2, sw*0.95), c.color)

	// Target blip at 45 deg bearing that flares when the beam sweeps past
	const blipBearing = 45.0
	diff := math.Mod(float64(angleDeg)-blipBearing+360.0, 360.0)
	flare := float32(math.Max(0.28, 1.0-diff/210.0))
	brad := blipBearing * math.Pi / 180.0
	bx := cx + radius*0.60*float32(math.Sin(brad))
	by := cy - radius*0.60*float32(math.Cos(brad))
	br := max(1.4, c.dim*0.075)
	c.p.Fill(ui.Rect{X: bx - br, Y: by - br, W: br * 2, H: br * 2}, c.color.Alpha(flare), br)
}

func drawMorph(c *drawCtx) {
	sw := strokeFor(c.dim, c.opts.StrokeWidth, 0.095, 1.4)
	cx, cy := c.x+c.w*0.5, c.y+c.h*0.5
	phase := 0.5 - 0.5*math.Cos(c.cycles*2*math.Pi)

	outerSide := c.dim * 0.58
	outerRad := outerSide * float32(0.22+0.26*phase)
	outerDeg := float32(32.0 + c.cycles*180.0)
	c.p.Transform(ui.Rotation(outerDeg).Around(cx, cy), func() {
		box := ui.Rect{X: cx - outerSide*0.5, Y: cy - outerSide*0.5, W: outerSide, H: outerSide}
		c.p.Fill(box, c.color.Alpha(0.12), outerRad)
		c.p.Border(box, c.color, sw, outerRad)
	})

	innerSide := c.dim * (0.24 + 0.06*float32(phase))
	innerRad := innerSide * float32(0.45-0.22*phase)
	innerDeg := float32(-22.0 - c.cycles*180.0)
	c.p.Transform(ui.Rotation(innerDeg).Around(cx, cy), func() {
		box := ui.Rect{X: cx - innerSide*0.5, Y: cy - innerSide*0.5, W: innerSide, H: innerSide}
		c.p.Fill(box, c.color.Alpha(0.88), innerRad)
	})
}
