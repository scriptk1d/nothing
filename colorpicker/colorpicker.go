// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package colorpicker provides an atomic, zero-sibling-dependency GPU 2D
// Saturation-Value canvas, 360-degree Hue spectrum slider, preset swatches,
// hex editor, and popover color swatch button for MyGo applications.
package colorpicker

import (
	"fmt"
	"math"
	"strconv"
	"strings"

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

// DefaultSwatches provides 12 balanced semantic and accent colors.
var DefaultSwatches = []string{
	"#ef4444", "#f97316", "#f59e0b", "#84cc16",
	"#10b981", "#14b8a6", "#06b6d4", "#3b82f6",
	"#6366f1", "#8b5cf6", "#d946ef", "#f43f5e",
}

// ParseHex parses #RGB or #RRGGBB into 0..255 sRGB channels.
func ParseHex(raw string) (r, g, b uint8, ok bool) {
	str := strings.TrimPrefix(strings.TrimSpace(raw), "#")
	if len(str) == 3 {
		str = string([]byte{str[0], str[0], str[1], str[1], str[2], str[2]})
	}
	if len(str) != 6 {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(str, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(v >> 16), uint8((v >> 8) & 0xff), uint8(v & 0xff), true
}

// FormatHex formats 0..255 sRGB channels as lowercase #rrggbb.
func FormatHex(r, g, b uint8) string {
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}

// HSVToRGB converts h in [0, 360), sat in [0, 1], val in [0, 1] into 0..255 sRGB.
func HSVToRGB(h, sat, val float64) (r, g, b uint8) {
	h = math.Mod(h, 360)
	if h < 0 {
		h += 360
	}
	sat = max(0, min(1, sat))
	val = max(0, min(1, val))

	c := val * sat
	x := c * (1 - math.Abs(math.Mod(h/60.0, 2)-1))
	m := val - c

	var rf, gf, bf float64
	switch {
	case h < 60:
		rf, gf, bf = c, x, 0
	case h < 120:
		rf, gf, bf = x, c, 0
	case h < 180:
		rf, gf, bf = 0, c, x
	case h < 240:
		rf, gf, bf = 0, x, c
	case h < 300:
		rf, gf, bf = x, 0, c
	default:
		rf, gf, bf = c, 0, x
	}
	toByte := func(v float64) uint8 {
		return uint8(math.Round(max(0, min(255, (v+m)*255))))
	}
	return toByte(rf), toByte(gf), toByte(bf)
}

// RGBToHSV converts 0..255 sRGB channels into h in [0, 360), sat in [0, 1], val in [0, 1].
func RGBToHSV(r, g, b uint8) (h, sat, val float64) {
	rf := float64(r) / 255.0
	gf := float64(g) / 255.0
	bf := float64(b) / 255.0

	hi := max(rf, max(gf, bf))
	lo := min(rf, min(gf, bf))
	delta := hi - lo
	val = hi
	if hi > 1e-9 {
		sat = delta / hi
	}
	if delta < 1e-9 {
		return 0, sat, val
	}
	switch hi {
	case rf:
		h = 60 * math.Mod((gf-bf)/delta, 6)
	case gf:
		h = 60 * (((bf - rf) / delta) + 2)
	default:
		h = 60 * (((rf - gf) / delta) + 4)
	}
	if h < 0 {
		h += 360
	}
	return h, sat, val
}

// Options customizes a ColorPicker widget.
type Options struct {
	Width    float32
	Swatches []string
	OnChange func(hex string)
}

var hueStops = []ui.GradientStop{
	{Color: s.Hex("#ff0000"), At: 0.0},
	{Color: s.Hex("#ffff00"), At: 1.0 / 6.0},
	{Color: s.Hex("#00ff00"), At: 2.0 / 6.0},
	{Color: s.Hex("#00ffff"), At: 3.0 / 6.0},
	{Color: s.Hex("#0000ff"), At: 4.0 / 6.0},
	{Color: s.Hex("#ff00ff"), At: 5.0 / 6.0},
	{Color: s.Hex("#ff0000"), At: 1.0},
}

// Render mounts an inline interactive 2D SV + Hue spectrum color picker bound to hexSig.
func Render(hexSig *ui.Signal[string], opts Options) ui.Element {
	if hexSig == nil {
		hexSig = ui.NewSignal("#3b82f6")
	}
	initR, initG, initB, ok := ParseHex(hexSig.Peek())
	if !ok {
		initR, initG, initB = 59, 130, 246
	}
	initH, initS, initV := RGBToHSV(initR, initG, initB)

	hueSig := ui.NewSignal(initH)
	satSig := ui.NewSignal(initS)
	valSig := ui.NewSignal(initV)
	textSig := ui.NewSignal(FormatHex(initR, initG, initB))
	var inputFocused bool

	w := opts.Width
	if w <= 0 {
		w = 248
	}
	swatches := opts.Swatches
	if len(swatches) == 0 {
		swatches = DefaultSwatches
	}

	syncFromHSV := func() {
		cr, cg, cb := HSVToRGB(hueSig.Peek(), satSig.Peek(), valSig.Peek())
		hx := FormatHex(cr, cg, cb)
		textSig.Set(hx)
		if hexSig.Peek() != hx {
			hexSig.Set(hx)
			if opts.OnChange != nil {
				opts.OnChange(hx)
			}
		}
	}

	applyParsedRGB := func(r, g, b uint8, rewriteText bool, fireChange bool) {
		nh, ns, nv := RGBToHSV(r, g, b)
		if ns > 0.001 {
			hueSig.Set(nh)
		}
		satSig.Set(ns)
		valSig.Set(nv)
		norm := FormatHex(r, g, b)
		if hexSig.Peek() != norm {
			hexSig.Set(norm)
			if fireChange && opts.OnChange != nil {
				opts.OnChange(norm)
			}
		}
		if rewriteText {
			textSig.Set(norm)
		}
	}

	syncFromHex := func(hx string, rewriteText bool) {
		if r, g, b, valid := ParseHex(hx); valid {
			applyParsedRGB(r, g, b, rewriteText, true)
		}
	}

	ui.Watch(hexSig.Get, func(ext, _ string) {
		r, g, b, valid := ParseHex(ext)
		if !valid {
			return
		}
		cr, cg, cb := HSVToRGB(hueSig.Peek(), satSig.Peek(), valSig.Peek())
		norm := FormatHex(r, g, b)
		if FormatHex(cr, cg, cb) != norm {
			applyParsedRGB(r, g, b, !inputFocused, false)
		} else if !inputFocused && textSig.Peek() != norm {
			textSig.Set(norm)
		}
	})

	return ui.Column().Style(
		s.Width(w),
		s.Padding(10),
		s.Gap(8),
		rad(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		// 1. 2D Saturation (X) x Value (Y) GPU Gradient Canvas
		var svW, svH float32
		var svDragging bool
		var origS, origV float64
		updateSV := func(lx, ly float32) {
			if svW <= 2 || svH <= 2 {
				return
			}
			ns := float64(max(0, min(1, lx/svW)))
			nv := float64(max(0, min(1, 1.0-(ly/svH))))
			satSig.Set(ns)
			valSig.Set(nv)
			syncFromHSV()
		}

		svCanvas := ui.Box().
			Label("colorpicker-sv").
			Focusable().
			OnKey(func(ev ui.KeyEvent) bool {
				step := 0.02
				if ev.Mods&ui.Shift != 0 {
					step = 0.10
				}
				switch ev.Key {
				case ui.KeyLeft:
					satSig.Set(max(0, satSig.Peek()-step))
					syncFromHSV()
					return true
				case ui.KeyRight:
					satSig.Set(min(1, satSig.Peek()+step))
					syncFromHSV()
					return true
				case ui.KeyUp:
					valSig.Set(min(1, valSig.Peek()+step))
					syncFromHSV()
					return true
				case ui.KeyDown:
					valSig.Set(max(0, valSig.Peek()-step))
					syncFromHSV()
					return true
				}
				return false
			}).
			OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button == 0 {
						svDragging = true
						origS, origV = satSig.Peek(), valSig.Peek()
						updateSV(ev.X, ev.Y)
					}
				case ui.PointerMove:
					if svDragging {
						updateSV(ev.X, ev.Y)
					}
				case ui.PointerRelease:
					svDragging = false
				case ui.PointerCancel:
					if svDragging {
						satSig.Set(origS)
						valSig.Set(origV)
						syncFromHSV()
					}
					svDragging = false
				}
			}).
			Style(
				s.Width(s.Fill),
				s.Height(124),
				rad(6),
				s.Cursor(s.CursorCrosshair),
				s.Overflow(s.Clip),
			).
			Draw(func(p *ui.Painter, r ui.Rect) {
				svW, svH = r.W, r.H
				hr, hg, hb := HSVToRGB(hueSig.Peek(), 1, 1)
				pureHue := s.RGB(hr, hg, hb)
				cr := float32(6)
				if th := p.Theme(); th != nil {
					if th.Radius <= 0 {
						cr = 0
					} else {
						cr = 6 * (th.Radius / 4.0)
					}
				}

				p.FillGradient(r, ui.LinearGradient{
					From:  s.Hex("#ffffff"),
					To:    pureHue,
					Angle: 90,
				}, cr)
				p.FillGradient(r, ui.LinearGradient{
					From:  s.RGBA(0, 0, 0, 0),
					To:    s.RGBA(0, 0, 0, 1),
					Angle: 180,
				}, cr)
				p.Border(r, s.RGBA(255, 255, 255, 0.14), 1, cr)

				cx := r.X + float32(satSig.Peek())*r.W
				cy := r.Y + float32(1.0-valSig.Peek())*r.H
				var outer, inner ui.Path
				outer.Circle(cx, cy, 6)
				inner.Circle(cx, cy, 4.5)
				p.StrokePath(&outer, 2, s.RGBA(0, 0, 0, 0.65))
				p.StrokePath(&inner, 1.8, s.Hex("#ffffff"))
			})

		ui.Effect(func() {
			_ = hueSig.Get()
			_ = satSig.Get()
			_ = valSig.Get()
			svCanvas.Repaint()
		})

		// 2. 360-degree Rainbow Hue Spectrum Slider
		var hueW float32
		var hueDragging bool
		var origH float64
		updateHue := func(lx float32) {
			if hueW <= 2 {
				return
			}
			nh := float64(max(0, min(1, lx/hueW))) * 359.9
			hueSig.Set(nh)
			syncFromHSV()
		}

		hueBar := ui.Box().
			Label("colorpicker-hue").
			Focusable().
			OnKey(func(ev ui.KeyEvent) bool {
				step := 2.0
				if ev.Mods&ui.Shift != 0 {
					step = 15.0
				}
				switch ev.Key {
				case ui.KeyLeft, ui.KeyDown:
					h := hueSig.Peek() - step
					if h < 0 {
						h += 360
					}
					hueSig.Set(h)
					syncFromHSV()
					return true
				case ui.KeyRight, ui.KeyUp:
					h := hueSig.Peek() + step
					if h >= 360 {
						h -= 360
					}
					hueSig.Set(h)
					syncFromHSV()
					return true
				}
				return false
			}).
			OnPointer(func(ev ui.PointerEvent) {
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button == 0 {
						hueDragging = true
						origH = hueSig.Peek()
						updateHue(ev.X)
					}
				case ui.PointerMove:
					if hueDragging {
						updateHue(ev.X)
					}
				case ui.PointerRelease:
					hueDragging = false
				case ui.PointerCancel:
					if hueDragging {
						hueSig.Set(origH)
						syncFromHSV()
					}
					hueDragging = false
				}
			}).
			Style(
				s.Width(s.Fill),
				s.Height(14),
				rad(7),
				s.Cursor(s.CursorPointer),
			).
			Draw(func(p *ui.Painter, r ui.Rect) {
				hueW = r.W
				cr := float32(7)
				tr := float32(4)
				if th := p.Theme(); th != nil {
					if th.Radius <= 0 {
						cr, tr = 0, 0
					} else {
						cr = 7 * (th.Radius / 4.0)
						tr = 4 * (th.Radius / 4.0)
					}
				}
				p.FillGradient(r, ui.LinearGradient{
					Angle: 90,
					Stops: hueStops,
				}, cr)
				tx := r.X + float32(hueSig.Peek()/360.0)*r.W
				thumb := ui.Rect{X: tx - 4, Y: r.Y - 1, W: 8, H: r.H + 2}
				p.Fill(thumb, s.Hex("#ffffff"), tr)
				p.Border(thumb, s.RGBA(0, 0, 0, 0.55), 1.2, tr)
			})

		ui.Effect(func() {
			_ = hueSig.Get()
			hueBar.Repaint()
		})

		// 3. Live Swatch + Editable #RRGGBB Input + RGB Readout
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Box().Style(
				s.Width(28), s.Height(28), rad(6),
				s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
				s.Shrink(0),
				s.Dynamic(func() s.Attr {
					hx := hexSig.Get()
					if _, _, _, valid := ParseHex(hx); !valid {
						hx = "#3b82f6"
					}
					return s.Background(s.Hex(hx))
				}),
			)

			var inp *ui.TextInputElement
			ui.Row().
				OnClick(func() {
					if inp != nil {
						inp.Focus()
					}
				}).
				Style(
					s.Width(86), s.Height(28), s.Padding(0, 6),
					s.Align(s.Center), rad(5),
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.FocusWithin(s.BorderColor(s.Palette.Accent)),
					s.Shrink(0),
				).Children(func() {
				// Preserve partial #RGB typing without expanding to #RRGGBB mid-keystroke;
				// live-update on full 6-digit hex and normalize 3-digit #RGB on Enter or blur.
				inp = ui.TextInputBase(textSig).
					OnChange(func() {
						raw := textSig.Peek()
						clean := strings.TrimPrefix(strings.TrimSpace(raw), "#")
						if len(clean) == 6 {
							syncFromHex(raw, false)
						}
					}).
					OnSubmit(func() {
						syncFromHex(textSig.Peek(), true)
					})
				inp.OnFocus(func(in bool) {
					inputFocused = in
					if !in {
						if _, _, _, valid := ParseHex(textSig.Peek()); valid {
							syncFromHex(textSig.Peek(), true)
						} else if r, g, b, valid := ParseHex(hexSig.Peek()); valid {
							textSig.Set(FormatHex(r, g, b))
						}
					}
				})
				inp.Label("colorpicker-hex")
				inp.Style(
					s.Width(s.Fill), s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text),
					s.BorderWidth(0), s.Background(s.Transparent), s.Padding(2, 0),
				)
				inp.FocusRing(false)
			})

			ui.Text(func() string {
				r, g, b, valid := ParseHex(hexSig.Get())
				if !valid {
					return "rgb(59,130,246)"
				}
				return fmt.Sprintf("%d,%d,%d", r, g, b)
			}).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})

		// 4. Preset Color Swatches Grid
		ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Justify(s.SpaceBetween)).Children(func() {
			for _, item := range swatches {
				sw := item
				ui.ButtonBase().
					Label("Select "+sw).
					Tooltip(sw).
					OnClick(func() {
						syncFromHex(sw, true)
					}).
					Style(
						s.Width(15), s.Height(15), rad(4),
						s.Background(s.Hex(sw)),
						s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.2)),
						s.Cursor(s.CursorPointer),
					)
			}
		})
	})
}

// Popover renders a compact color swatch button showing the current hex color and
// opening a full 2D ColorPicker inside a popover on click.
func Popover(hexSig *ui.Signal[string], opts Options) ui.Element {
	if hexSig == nil {
		hexSig = ui.NewSignal("#3b82f6")
	}
	openSig := ui.NewSignal(false)
	anchor := ui.ButtonBase().
		Label("Pick color").
		OnClick(func() {
			openSig.Update(func(v bool) bool { return !v })
		}).
		Style(
			s.Height(28),
			s.Padding(0, 8),
			s.Gap(7),
			rad(5),
			s.Align(s.Center),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(s.Palette.SurfaceHover)),
			s.Cursor(s.CursorPointer),
		).
		Children(func() {
			ui.Box().Style(
				s.Width(14), s.Height(14), rad(3),
				s.BorderWidth(1), s.BorderColor(s.RGBA(255, 255, 255, 0.25)),
				s.Dynamic(func() s.Attr {
					hx := hexSig.Get()
					if _, _, _, valid := ParseHex(hx); !valid {
						hx = "#3b82f6"
					}
					return s.Background(s.Hex(hx))
				}),
			)
			ui.Text(func() string {
				hx := hexSig.Get()
				if _, _, _, valid := ParseHex(hx); !valid {
					return "#3b82f6"
				}
				return hx
			}).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
		})

	ui.Popover(anchor, openSig, func(panel ui.Element) {
		panel.Style(
			s.Padding(0),
			rad(8),
			s.Background(s.Transparent),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.44)}),
		)
		Render(hexSig, opts)
	})
	return anchor
}
