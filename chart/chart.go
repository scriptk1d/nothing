// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package chart provides atomic, zero-sibling-dependency GPU vector charts for
// MyGo applications: Sparkline, multi-series LineChart / AreaChart, BarChart,
// and DonutChart.
package chart

import (
	"fmt"
	"math"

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

// MinMax computes the minimum and maximum values across vals (ensuring max > min).
func MinMax(vals []float64) (lo, hi float64) {
	if len(vals) == 0 {
		return 0, 1
	}
	lo, hi = vals[0], vals[0]
	for _, v := range vals[1:] {
		if v < lo {
			lo = v
		}
		if v > hi {
			hi = v
		}
	}
	if hi-lo < 1e-9 {
		hi = lo + 1
	}
	return lo, hi
}

func appendSmoothCurve(path *ui.Path, pts [][2]float32, smooth bool) {
	if len(pts) == 0 {
		return
	}
	path.MoveTo(pts[0][0], pts[0][1])
	if !smooth || len(pts) < 3 {
		for _, pt := range pts[1:] {
			path.LineTo(pt[0], pt[1])
		}
		return
	}
	for i := 0; i < len(pts)-1; i++ {
		p0 := pts[max(0, i-1)]
		p1 := pts[i]
		p2 := pts[i+1]
		p3 := pts[min(len(pts)-1, i+2)]

		c1x := p1[0] + (p2[0]-p0[0])/6.0
		c1y := p1[1] + (p2[1]-p0[1])/6.0
		c2x := p2[0] - (p3[0]-p1[0])/6.0
		c2y := p2[1] - (p3[1]-p1[1])/6.0
		path.CubeTo(c1x, c1y, c2x, c2y, p2[0], p2[1])
	}
}

// SparklineOptions customizes an inline Sparkline widget.
type SparklineOptions struct {
	Width       float32
	Height      float32
	Smooth      bool
	FillArea    bool
	StrokeWidth float32
}

// Sparkline renders a compact inline trend curve with optional OKLab area gradient fill
// and a highlighted latest-value endpoint dot.
func Sparkline(values []float64, color s.Color, opts SparklineOptions) ui.Element {
	h := opts.Height
	if h <= 0 {
		h = 34
	}
	sw := opts.StrokeWidth
	if sw <= 0 {
		sw = 1.8
	}
	wAttr := s.Width(s.Fill)
	if opts.Width > 0 {
		wAttr = s.Width(opts.Width)
	}

	return ui.Box().
		Style(wAttr, s.Height(h), s.MinWidth(40)).
		Draw(func(p *ui.Painter, r ui.Rect) {
			if len(values) < 2 || r.W < 8 || r.H < 8 {
				return
			}
			lo, hi := MinMax(values)
			padX, padY := float32(4), float32(4)
			plotW := r.W - 2*padX
			plotH := r.H - 2*padY

			pts := make([][2]float32, len(values))
			for i, v := range values {
				tx := float32(i) / float32(len(values)-1)
				ty := float32((v - lo) / (hi - lo))
				pts[i] = [2]float32{
					r.X + padX + tx*plotW,
					r.Y + padY + (1-ty)*plotH,
				}
			}

			if opts.FillArea {
				var area ui.Path
				appendSmoothCurve(&area, pts, opts.Smooth)
				last := pts[len(pts)-1]
				first := pts[0]
				area.LineTo(last[0], r.Y+r.H-padY)
				area.LineTo(first[0], r.Y+r.H-padY)
				area.Close()
				p.FillPathGradient(&area, ui.LinearGradient{
					From:  color.Alpha(0.32),
					To:    color.Alpha(0.01),
					Angle: 180,
					Oklab: true,
				})
			}

			var line ui.Path
			appendSmoothCurve(&line, pts, opts.Smooth)
			p.StrokePath(&line, sw, color)

			end := pts[len(pts)-1]
			var dot ui.Path
			dot.Circle(end[0], end[1], 2.6)
			p.FillPath(&dot, color)
		})
}

// Series describes one plotted data line in a LineChart.
type Series struct {
	Name   string
	Values []float64
	Color  s.Color
}

// LineChartOptions configures a multi-series LineChart / AreaChart.
type LineChartOptions struct {
	Height      float32
	Smooth      bool
	AreaFill    bool
	ZeroBase    bool
	FormatValue func(v float64) string
}

// LineChart renders an interactive multi-series line or area chart with horizontal
// dashed gridlines, Y-axis scale ticks, X-axis labels, and live pointer hover inspection.
func LineChart(labels []string, series []Series, opts LineChartOptions) ui.Element {
	h := opts.Height
	if h <= 0 {
		h = 186
	}
	fmtFn := opts.FormatValue
	if fmtFn == nil {
		fmtFn = func(v float64) string { return fmt.Sprintf("%.0f", v) }
	}

	hoverIdx := ui.NewSignal(-1)

	maxLen := len(labels)
	for _, sr := range series {
		if len(sr.Values) > maxLen {
			maxLen = len(sr.Values)
		}
	}

	var lo, hi float64
	firstVal := true
	for _, sr := range series {
		for _, v := range sr.Values {
			if firstVal {
				lo, hi = v, v
				firstVal = false
				continue
			}
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	if firstVal {
		lo, hi = 0, 100
	}
	if opts.ZeroBase && lo > 0 {
		lo = 0
	}
	if hi-lo < 1e-9 {
		hi = lo + 10
	} else {
		hi += (hi - lo) * 0.08
	}

	return ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		// Interactive Legend & Hover Readout Header
		ui.Dynamic(func() {
			hIdx := hoverIdx.Get()
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(12), s.Wrap(true)).Children(func() {
					for _, item := range series {
						sr := item
						valStr := ""
						if hIdx >= 0 && hIdx < len(sr.Values) {
							valStr = ": " + fmtFn(sr.Values[hIdx])
						} else if len(sr.Values) > 0 {
							valStr = ": " + fmtFn(sr.Values[len(sr.Values)-1])
						}
						ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
							ui.Box().Style(s.Width(8), s.Height(8), rad(4), s.Background(sr.Color))
							ui.Text(sr.Name).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
							ui.Text(valStr).Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
						})
					}
				})
				if hIdx >= 0 && hIdx < len(labels) {
					ui.Text(labels[hIdx]).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.Accent))
				}
			})
		})

		// Y-Axis Ticks + GPU Plot Canvas
		ui.Row().Style(s.Width(s.Fill), s.Height(h), s.Gap(6)).Children(func() {
			// Y-axis tick column
			ui.Column().Style(s.Width(60), s.Height(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.End), s.Shrink(0), s.Padding(2, 0)).Children(func() {
				mid := (hi + lo) / 2
				ui.Text(fmtFn(hi)).Style(s.Font("monospace"), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				ui.Text(fmtFn(mid)).Style(s.Font("monospace"), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				ui.Text(fmtFn(lo)).Style(s.Font("monospace"), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})

			var plotW float32
			canvas := ui.Box().
				OnPointer(func(ev ui.PointerEvent) {
					if maxLen < 2 || plotW <= 12 {
						return
					}
					switch ev.Kind {
					case ui.PointerMove, ui.PointerPress:
						rel := (ev.X - 8) / (plotW - 16)
						idx := int(math.Round(float64(rel) * float64(maxLen-1)))
						idx = max(0, min(maxLen-1, idx))
						if hoverIdx.Peek() != idx {
							hoverIdx.Set(idx)
						}
					case ui.PointerCancel:
						hoverIdx.Set(-1)
					}
				}).
				Style(s.Grow(1), s.Height(s.Fill), s.Cursor(s.CursorCrosshair)).
				Draw(func(p *ui.Painter, r ui.Rect) {
					plotW = r.W
					if r.W < 16 || r.H < 16 || maxLen < 2 {
						return
					}
					padX, padY := float32(8), float32(6)
					innerW := r.W - 2*padX
					innerH := r.H - 2*padY

					// Horizontal dashed gridlines
					gridCol := s.RGBA(148, 163, 184, 0.18)
					for g := 0; g <= 4; g++ {
						gy := r.Y + padY + (float32(g)/4.0)*innerH
						var gl ui.Path
						gl.MoveTo(r.X+padX, gy)
						gl.LineTo(r.X+r.W-padX, gy)
						gl.Dash(0, 4, 4)
						p.StrokePath(&gl, 1, gridCol)
					}

					hIdx := hoverIdx.Peek()

					for _, sr := range series {
						if len(sr.Values) < 2 {
							continue
						}
						pts := make([][2]float32, len(sr.Values))
						for i, v := range sr.Values {
							tx := float32(i) / float32(maxLen-1)
							ty := float32((v - lo) / (hi - lo))
							pts[i] = [2]float32{
								r.X + padX + tx*innerW,
								r.Y + padY + (1-ty)*innerH,
							}
						}

						if opts.AreaFill {
							var area ui.Path
							appendSmoothCurve(&area, pts, opts.Smooth)
							area.LineTo(pts[len(pts)-1][0], r.Y+r.H-padY)
							area.LineTo(pts[0][0], r.Y+r.H-padY)
							area.Close()
							p.FillPathGradient(&area, ui.LinearGradient{
								From:  sr.Color.Alpha(0.28),
								To:    sr.Color.Alpha(0.01),
								Angle: 180,
								Oklab: true,
							})
						}

						var line ui.Path
						appendSmoothCurve(&line, pts, opts.Smooth)
						p.StrokePath(&line, 2.0, sr.Color)

						if hIdx >= 0 && hIdx < len(pts) {
							var dot ui.Path
							dot.Circle(pts[hIdx][0], pts[hIdx][1], 3.8)
							p.FillPath(&dot, sr.Color)
						}
					}

					if hIdx >= 0 && hIdx < maxLen {
						hx := r.X + padX + (float32(hIdx)/float32(maxLen-1))*innerW
						var cross ui.Path
						cross.MoveTo(hx, r.Y+padY)
						cross.LineTo(hx, r.Y+r.H-padY)
						cross.Dash(0, 3, 3)
						p.StrokePath(&cross, 1.2, s.RGBA(148, 163, 184, 0.55))
					}
				})

			ui.Effect(func() {
				_ = hoverIdx.Get()
				canvas.Repaint()
			})
		})

		// X-axis label strip (first, middle, last or up to 7 evenly spaced labels)
		if len(labels) >= 2 {
			ui.Row().Style(s.Width(s.Fill), s.Padding(0, 8, 0, 68), s.Justify(s.SpaceBetween)).Children(func() {
				step := 1
				if len(labels) > 7 {
					step = (len(labels) + 5) / 6
				}
				for i := 0; i < len(labels); i += step {
					ui.Text(labels[i]).Style(s.Font("monospace"), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted))
				}
			})
		}
	})
}

// BarItem defines one category bar in a BarChart.
type BarItem struct {
	Label string
	Value float64
	Color s.Color
}

// BarChartOptions customizes a BarChart widget.
type BarChartOptions struct {
	Height      float32
	FormatValue func(v float64) string
}

// BarChart renders a vertical rounded-bar chart with dashed gridlines, value badges,
// and category footers.
func BarChart(items []BarItem, opts BarChartOptions) ui.Element {
	h := opts.Height
	if h <= 0 {
		h = 168
	}
	fmtFn := opts.FormatValue
	if fmtFn == nil {
		fmtFn = func(v float64) string { return fmt.Sprintf("%.0f", v) }
	}
	maxVal := 1.0
	for _, it := range items {
		if it.Value > maxVal {
			maxVal = it.Value
		}
	}
	maxVal *= 1.10

	return ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
		ui.Box().
			Style(s.Width(s.Fill), s.Height(h)).
			Draw(func(p *ui.Painter, r ui.Rect) {
				if len(items) == 0 || r.W < 20 || r.H < 20 {
					return
				}
				padX, padY := float32(8), float32(8)
				innerW := r.W - 2*padX
				innerH := r.H - 2*padY

				gridCol := s.RGBA(148, 163, 184, 0.16)
				for g := 0; g <= 3; g++ {
					gy := r.Y + padY + (float32(g)/3.0)*innerH
					var gl ui.Path
					gl.MoveTo(r.X+padX, gy)
					gl.LineTo(r.X+r.W-padX, gy)
					gl.Dash(0, 4, 4)
					p.StrokePath(&gl, 1, gridCol)
				}

				slotW := innerW / float32(len(items))
				barW := min(float32(36), slotW*0.58)
				for i, it := range items {
					col := it.Color
					if col == (s.Color{}) {
						col = s.Hex("#3b82f6")
					}
					ratio := float32(max(0, it.Value) / maxVal)
					bh := max(float32(3), ratio*innerH)
					bx := r.X + padX + float32(i)*slotW + (slotW-barW)/2
					by := r.Y + padY + innerH - bh
					rect := ui.Rect{X: bx, Y: by, W: barW, H: bh}
					p.FillRadii(rect, [4]float32{5, 5, 2, 2}, col)
				}
			})

		// Labels + Values row
		ui.Row().Style(s.Width(s.Fill), s.Padding(0, 8)).Children(func() {
			for _, item := range items {
				it := item
				ui.Column().Style(s.Grow(1), s.Basis(0), s.Align(s.Center), s.Gap(1), s.MinWidth(0)).Children(func() {
					ui.Text(fmtFn(it.Value)).Style(s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
					ui.Text(it.Label).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				})
			}
		})
	})
}

// DonutSlice defines one proportional ring slice in a DonutChart.
type DonutSlice struct {
	Label string
	Value float64
	Color s.Color
}

// DonutChartOptions customizes a DonutChart widget.
type DonutChartOptions struct {
	Diameter    float32
	Thickness   float32
	CenterTitle string
	CenterSub   string
	FormatValue func(v float64) string
}

func buildRingSectorPath(cx, cy, outerR, innerR, startRad, endRad float64) ui.Path {
	var path ui.Path
	span := endRad - startRad
	if span <= 0.001 {
		return path
	}
	steps := max(8, int(math.Ceil(span/(math.Pi/24))))
	for i := 0; i <= steps; i++ {
		ang := startRad + (float64(i)/float64(steps))*span
		px := float32(cx + outerR*math.Cos(ang))
		py := float32(cy + outerR*math.Sin(ang))
		if i == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	for i := steps; i >= 0; i-- {
		ang := startRad + (float64(i)/float64(steps))*span
		px := float32(cx + innerR*math.Cos(ang))
		py := float32(cy + innerR*math.Sin(ang))
		path.LineTo(px, py)
	}
	path.Close()
	return path
}

// DonutChart renders a multi-segment ring chart with a centered summary KPI and
// an aligned percentage breakdown legend.
func DonutChart(slices []DonutSlice, opts DonutChartOptions) ui.Element {
	diam := opts.Diameter
	if diam <= 0 {
		diam = 144
	}
	thick := opts.Thickness
	if thick <= 0 {
		thick = 22
	}
	fmtFn := opts.FormatValue
	if fmtFn == nil {
		fmtFn = func(v float64) string { return fmt.Sprintf("%.0f", v) }
	}

	total := 0.0
	for _, sl := range slices {
		if sl.Value > 0 {
			total += sl.Value
		}
	}

	centerMain := opts.CenterTitle
	if centerMain == "" {
		centerMain = fmtFn(total)
	}
	centerSub := opts.CenterSub
	if centerSub == "" {
		centerSub = "Total"
	}

	return ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(18), s.Wrap(true)).Children(func() {
		// Ring canvas + centered metric overlay
		ui.Box().Style(
			s.Width(diam),
			s.Height(diam),
			s.Position(s.Relative),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Shrink(0),
		).Draw(func(p *ui.Painter, r ui.Rect) {
			cx := float64(r.X + r.W/2)
			cy := float64(r.Y + r.H/2)
			outerR := float64(min(r.W, r.H)/2 - 3)
			innerR := max(12, outerR-float64(thick))
			if total <= 0 {
				ring := buildRingSectorPath(cx, cy, outerR, innerR, 0, 2*math.Pi)
				p.FillPath(&ring, s.RGBA(148, 163, 184, 0.2))
				return
			}

			gapRad := 0.03
			if len(slices) <= 1 {
				gapRad = 0
			}
			curAngle := -math.Pi / 2
			for _, sl := range slices {
				if sl.Value <= 0 {
					continue
				}
				frac := sl.Value / total
				sweep := frac * 2 * math.Pi
				a0 := curAngle + gapRad/2
				a1 := curAngle + sweep - gapRad/2
				if a1 > a0 {
					sector := buildRingSectorPath(cx, cy, outerR, innerR, a0, a1)
					p.FillPath(&sector, sl.Color)
				}
				curAngle += sweep
			}
		}).Children(func() {
			ui.Column().Style(s.Align(s.Center), s.Gap(1)).Children(func() {
				ui.Text(centerMain).Style(s.FontSize(16), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.SingleLine(true))
				ui.Text(centerSub).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		})

		// Breakdown legend
		ui.Column().Style(s.Grow(1), s.MinWidth(140), s.Gap(6)).Children(func() {
			for _, item := range slices {
				sl := item
				pct := 0.0
				if total > 0 && sl.Value > 0 {
					pct = (sl.Value / total) * 100
				}
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
						ui.Box().Style(s.Width(8), s.Height(8), rad(4), s.Background(sl.Color), s.Shrink(0))
						ui.Text(sl.Label).Style(s.FontSize(11), s.TextColor(s.Palette.Text), s.SingleLine(true))
					})
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Shrink(0)).Children(func() {
						ui.Text(fmtFn(sl.Value)).Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
						ui.Text(fmt.Sprintf("(%.0f%%)", pct)).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
					})
				})
			}
		})
	})
}

// GaugeOptions customizes a 240-degree radial Gauge meter.
type GaugeOptions struct {
	Diameter    float32
	Thickness   float32
	Label       string
	Color       s.Color // zero uses automatic emerald/amber/coral thresholds
	FormatValue func(v float64) string
}

// Gauge renders a 240-degree radial arc meter clamped to [minVal, maxVal].
func Gauge(value, minVal, maxVal float64, opts GaugeOptions) ui.Element {
	diam := opts.Diameter
	if diam <= 0 {
		diam = 136
	}
	thick := opts.Thickness
	if thick <= 0 {
		thick = 14
	}
	if maxVal <= minVal {
		maxVal = minVal + 100
	}
	ratio := max(0, min(1, (value-minVal)/(maxVal-minVal)))
	fmtFn := opts.FormatValue
	if fmtFn == nil {
		fmtFn = func(v float64) string { return fmt.Sprintf("%.0f%%", v) }
	}

	arcCol := opts.Color
	if arcCol == (s.Color{}) {
		switch {
		case ratio >= 0.85:
			arcCol = s.Hex("#f87171")
		case ratio >= 0.65:
			arcCol = s.Hex("#fbbf24")
		default:
			arcCol = s.Hex("#34d399")
		}
	}

	return ui.Box().Style(
		s.Width(diam),
		s.Height(diam*0.84),
		s.Position(s.Relative),
		s.Align(s.Center),
		s.Justify(s.Center),
		s.Shrink(0),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		cx := float64(r.X + r.W/2)
		cy := float64(r.Y + r.H*0.58)
		outerR := float64(min(r.W, r.H*1.15)/2 - 4)
		innerR := max(10, outerR-float64(thick))

		// 240 degrees from 150 deg to 390 deg
		startRad := (150.0 / 180.0) * math.Pi
		fullSpan := (240.0 / 180.0) * math.Pi

		track := buildRingSectorPath(cx, cy, outerR, innerR, startRad, startRad+fullSpan)
		p.FillPath(&track, s.RGBA(148, 163, 184, 0.18))

		if ratio > 0.005 {
			valArc := buildRingSectorPath(cx, cy, outerR, innerR, startRad, startRad+fullSpan*ratio)
			p.FillPath(&valArc, arcCol)
		}
	}).Children(func() {
		ui.Column().Style(s.Align(s.Center), s.Gap(2), s.Padding(12, 0, 0, 0)).Children(func() {
			ui.Text(fmtFn(value)).Style(s.Font("monospace"), s.FontSize(17), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
			if opts.Label != "" {
				ui.Text(opts.Label).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			}
		})
	})
}

// HeatmapOptions configures a 2D matrix Heatmap grid.
type HeatmapOptions struct {
	BaseColor   s.Color
	CellHeight  float32
	ShowValues  bool
	FormatValue func(v float64) string
}

// Heatmap renders a 2D matrix intensity grid with row and column labels and an alpha-interpolated color scale.
func Heatmap(rowLabels, colLabels []string, matrix [][]float64, opts HeatmapOptions) ui.Element {
	baseCol := opts.BaseColor
	if baseCol == (s.Color{}) {
		baseCol = s.Hex("#3b82f6")
	}
	cellH := opts.CellHeight
	if cellH <= 0 {
		cellH = 22
	}
	fmtFn := opts.FormatValue
	if fmtFn == nil {
		fmtFn = func(v float64) string { return fmt.Sprintf("%.0f", v) }
	}

	var lo, hi float64
	first := true
	for _, row := range matrix {
		for _, v := range row {
			if first {
				lo, hi = v, v
				first = false
				continue
			}
			if v < lo {
				lo = v
			}
			if v > hi {
				hi = v
			}
		}
	}
	if first || hi-lo < 1e-9 {
		hi = lo + 1
	}

	return ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		if len(colLabels) > 0 {
			ui.Row().Style(s.Width(s.Fill), s.Gap(3), s.Padding(0, 0, 0, 44)).Children(func() {
				for _, cl := range colLabels {
					ui.Row().Style(s.Grow(1), s.Basis(0), s.Justify(s.Center)).Children(func() {
						ui.Text(cl).Style(s.Font("monospace"), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					})
				}
			})
		}

		for rIdx, rowVals := range matrix {
			rLbl := ""
			if rIdx < len(rowLabels) {
				rLbl = rowLabels[rIdx]
			}
			vals := rowVals
			ui.Row().Style(s.Width(s.Fill), s.Gap(3), s.Align(s.Center)).Children(func() {
				ui.Text(rLbl).Style(s.Width(41), s.Font("monospace"), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(0))
				for _, v := range vals {
					val := v
					norm := float32((val - lo) / (hi - lo))
					alpha := 0.10 + 0.85*norm
					ui.Box().
						Tooltip(fmtFn(val)).
						Style(
							s.Grow(1), s.Basis(0), s.Height(cellH), rad(4),
							s.Align(s.Center), s.Justify(s.Center),
							s.Background(baseCol.Alpha(alpha)),
						).
						Children(func() {
							if opts.ShowValues {
								fg := s.Palette.Text
								if alpha > 0.62 {
									fg = s.Hex("#ffffff")
								}
								ui.Text(fmtFn(val)).Style(s.Font("monospace"), s.FontSize(9), s.TextColor(fg))
							}
						})
				}
			})
		}
	})
}

// RadarSeries defines one multi-axis polygon series in a RadarChart.
type RadarSeries struct {
	Name   string
	Values []float64
	Color  s.Color
}

// RadarOptions configures a GPU RadarChart (spider/polygon chart).
type RadarOptions struct {
	Size       float32
	MaxValue   float64
	Rings      int
	ShowLegend bool
	ShowDots   bool
}

// RadarChart renders a multi-axis GPU polygon spider chart with concentric grid webs,
// radial spokes, axis labels, translucent series fills, and an optional legend.
func RadarChart(axes []string, series []RadarSeries, opts RadarOptions) ui.Element {
	size := opts.Size
	if size <= 0 {
		size = 210
	}
	rings := opts.Rings
	if rings < 2 {
		rings = 4
	}
	maxVal := opts.MaxValue
	if maxVal <= 0 {
		for _, sr := range series {
			for _, v := range sr.Values {
				if v > maxVal {
					maxVal = v
				}
			}
		}
		if maxVal <= 0 {
			maxVal = 100
		}
	}

	nAxes := len(axes)
	return ui.Column().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
		ui.Box().Style(
			s.Width(size+72),
			s.Height(size+44),
			s.Position(s.Relative),
		).Draw(func(p *ui.Painter, r ui.Rect) {
			if nAxes < 3 {
				return
			}
			cx := r.X + r.W*0.5
			cy := r.Y + r.H*0.5
			radius := min(r.W-68, r.H-40) * 0.5
			if radius < 24 {
				radius = 24
			}

			gridCol := s.RGBA(148, 163, 184, 0.22)
			// Concentric polygon web rings
			for ring := 1; ring <= rings; ring++ {
				rr := radius * float32(ring) / float32(rings)
				var web ui.Path
				for i := 0; i < nAxes; i++ {
					ang := -math.Pi*0.5 + 2*math.Pi*float64(i)/float64(nAxes)
					px := cx + rr*float32(math.Cos(ang))
					py := cy + rr*float32(math.Sin(ang))
					if i == 0 {
						web.MoveTo(px, py)
					} else {
						web.LineTo(px, py)
					}
				}
				web.Close()
				p.StrokePath(&web, 1, gridCol)
			}

			// Radial spokes
			for i := 0; i < nAxes; i++ {
				ang := -math.Pi*0.5 + 2*math.Pi*float64(i)/float64(nAxes)
				var spoke ui.Path
				spoke.MoveTo(cx, cy)
				spoke.LineTo(cx+radius*float32(math.Cos(ang)), cy+radius*float32(math.Sin(ang)))
				p.StrokePath(&spoke, 1, gridCol)
			}

			// Series polygons
			defaultCols := []s.Color{
				s.Hex("#3b82f6"),
				s.Hex("#34d399"),
				s.Hex("#a78bfa"),
				s.Hex("#fbbf24"),
			}
			for sIdx, sr := range series {
				col := sr.Color
				if col == (s.Color{}) {
					col = defaultCols[sIdx%len(defaultCols)]
				}
				var poly ui.Path
				pts := make([][2]float32, 0, nAxes)
				for i := 0; i < nAxes; i++ {
					val := 0.0
					if i < len(sr.Values) {
						val = sr.Values[i]
					}
					frac := float32(max(0, min(1, val/maxVal)))
					ang := -math.Pi*0.5 + 2*math.Pi*float64(i)/float64(nAxes)
					px := cx + radius*frac*float32(math.Cos(ang))
					py := cy + radius*frac*float32(math.Sin(ang))
					pts = append(pts, [2]float32{px, py})
					if i == 0 {
						poly.MoveTo(px, py)
					} else {
						poly.LineTo(px, py)
					}
				}
				poly.Close()
				p.FillPath(&poly, col.Alpha(0.20))
				p.StrokePath(&poly, 2, col)
				if opts.ShowDots {
					for _, pt := range pts {
						p.Fill(ui.Rect{X: pt[0] - 3, Y: pt[1] - 3, W: 6, H: 6}, col, 3)
					}
				}
			}
		}).Children(func() {
			if nAxes < 3 {
				return
			}
			w := size + 72
			h := size + 44
			cx := w * 0.5
			cy := h * 0.5
			radius := min(w-68, h-40)*0.5 + 14
			for i, lbl := range axes {
				ang := -math.Pi*0.5 + 2*math.Pi*float64(i)/float64(nAxes)
				lx := cx + radius*float32(math.Cos(ang)) - 28
				ly := cy + radius*float32(math.Sin(ang)) - 7
				ui.Row().Style(
					s.Position(s.Absolute),
					s.Left(lx), s.Top(ly), s.Width(56),
					s.Justify(s.Center),
				).Children(func() {
					ui.Text(lbl).Style(
						s.Font("monospace"), s.FontSize(9.5), s.FontWeight(s.Semibold),
						s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
					)
				})
			}
		})

		if opts.ShowLegend && len(series) > 0 {
			defaultCols := []s.Color{s.Hex("#3b82f6"), s.Hex("#34d399"), s.Hex("#a78bfa"), s.Hex("#fbbf24")}
			ui.Row().Style(s.Gap(12), s.Wrap(true), s.Justify(s.Center)).Children(func() {
				for idx, sr := range series {
					col := sr.Color
					if col == (s.Color{}) {
						col = defaultCols[idx%len(defaultCols)]
					}
					ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
						ui.Box().Style(s.Width(8), s.Height(8), rad(4), s.Background(col))
						ui.Text(sr.Name).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					})
				}
			})
		}
	})
}

// StackedSeries defines one stacked segment layer across categories in a StackedBarChart.
type StackedSeries struct {
	Name   string
	Values []float64
	Color  s.Color
}

// StackedBarOptions configures a GPU StackedBarChart.
type StackedBarOptions struct {
	Height      float32
	ShowLegend  bool
	FormatValue func(v float64) string
}

// StackedBarChart renders a multi-segment stacked vertical column chart with hover tooltips.
func StackedBarChart(categories []string, series []StackedSeries, opts StackedBarOptions) ui.Element {
	h := opts.Height
	if h <= 0 {
		h = 156
	}
	fmtFn := opts.FormatValue
	if fmtFn == nil {
		fmtFn = func(v float64) string { return fmt.Sprintf("%.1f", v) }
	}
	defaultCols := []s.Color{s.Hex("#3b82f6"), s.Hex("#34d399"), s.Hex("#fbbf24"), s.Hex("#a78bfa"), s.Hex("#f43f5e")}

	maxSum := 0.0
	for cIdx := range categories {
		sum := 0.0
		for _, sr := range series {
			if cIdx < len(sr.Values) && sr.Values[cIdx] > 0 {
				sum += sr.Values[cIdx]
			}
		}
		if sum > maxSum {
			maxSum = sum
		}
	}
	if maxSum <= 0 {
		maxSum = 1
	}

	barMaxH := h - 26
	if barMaxH < 40 {
		barMaxH = 40
	}

	return ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(h),
			s.Gap(10),
			s.Align(s.End),
			s.Padding(4, 6, 0, 6),
		).Children(func() {
			for cIdx, cat := range categories {
				ci := cIdx
				cName := cat
				ui.Column().Style(
					s.Grow(1), s.Basis(0), s.Height(s.Fill),
					s.Align(s.Center), s.Justify(s.End), s.Gap(5),
				).Children(func() {
					ui.Column().Style(
						s.Width(s.Percent(72)),
						s.MaxWidth(44),
						rad(4),
						s.Overflow(s.Clip),
						s.Justify(s.End),
					).Children(func() {
						// Render top-down so bottom series sits on baseline
						for sIdx := len(series) - 1; sIdx >= 0; sIdx-- {
							sr := series[sIdx]
							val := 0.0
							if ci < len(sr.Values) {
								val = sr.Values[ci]
							}
							if val <= 0 {
								continue
							}
							col := sr.Color
							if col == (s.Color{}) {
								col = defaultCols[sIdx%len(defaultCols)]
							}
							segH := max(2, float32(val/maxSum)*barMaxH)
							ui.Box().
								Tooltip(fmt.Sprintf("%s · %s: %s", cName, sr.Name, fmtFn(val))).
								Style(
									s.Width(s.Fill),
									s.Height(segH),
									s.Background(col),
								)
						}
					})
					ui.Text(cName).Style(
						s.Font("monospace"), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
					)
				})
			}
		})

		if opts.ShowLegend && len(series) > 0 {
			ui.Row().Style(s.Gap(12), s.Wrap(true), s.Justify(s.Center)).Children(func() {
				for sIdx, sr := range series {
					col := sr.Color
					if col == (s.Color{}) {
						col = defaultCols[sIdx%len(defaultCols)]
					}
					ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
						ui.Box().Style(s.Width(8), s.Height(8), rad(2), s.Background(col))
						ui.Text(sr.Name).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					})
				}
			})
		}
	})
}
