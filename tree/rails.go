// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package tree

import (
	"sync"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// IndentStep is the horizontal indentation width (in DIPs) allocated per tree depth level.
const IndentStep float32 = 18.0

// RailMeta stores precomputed parent-to-child dashed tree connector flags as a Go-comparable
// value struct so ui.List preserves row identity across expand/collapse and double-click gestures.
// When Depth == 0, IndentPx() == 0 and no connector lines are painted.
type RailMeta struct {
	Depth         int
	AncestorMask  uint32 // bit c is set when outer ancestor column c (0 .. Depth-2) continues below
	IsLastSibling bool   // true when this node is the final visible sibling at Depth under its parent
}

// NewRailMeta constructs a comparable RailMeta from a boolean ancestor-continuation slice.
func NewRailMeta(depth int, ancestorContinues []bool, isLastSibling bool) RailMeta {
	if depth <= 0 {
		return RailMeta{}
	}
	var mask uint32
	limit := len(ancestorContinues)
	if limit > 32 {
		limit = 32
	}
	if limit > depth-1 {
		limit = depth - 1
	}
	for i := 0; i < limit; i++ {
		if ancestorContinues[i] {
			mask |= uint32(1) << uint(i)
		}
	}
	return RailMeta{
		Depth:         depth,
		AncestorMask:  mask,
		IsLastSibling: isLastSibling,
	}
}

// AncestorContinuesAt reports whether outer ancestor column colIdx (0 .. Depth-2) continues below.
func (m RailMeta) AncestorContinuesAt(colIdx int) bool {
	if colIdx < 0 || colIdx >= 32 || colIdx >= m.Depth-1 {
		return false
	}
	return (m.AncestorMask & (uint32(1) << uint(colIdx))) != 0
}

// IndentPx returns the left gutter width reserved for dashed tree connector rails.
func (m RailMeta) IndentPx() float32 {
	if m.Depth <= 0 {
		return 0
	}
	return float32(m.Depth) * IndentStep
}

// ComputeRails computes parent-child tree guide metadata for any pre-order flattened list
// of relative row depths (depths[i] >= 0).
func ComputeRails(depths []int) []RailMeta {
	n := len(depths)
	out := make([]RailMeta, n)
	for i := 0; i < n; i++ {
		d := depths[i]
		if d <= 0 {
			continue
		}
		isLast := true
		for j := i + 1; j < n; j++ {
			if depths[j] < d {
				isLast = true
				break
			}
			if depths[j] == d {
				isLast = false
				break
			}
		}
		var mask uint32
		if d > 1 {
			maxLvl := d
			if maxLvl > 33 {
				maxLvl = 33
			}
			for lvl := 1; lvl < maxLvl; lvl++ {
				cont := false
				for j := i + 1; j < n; j++ {
					if depths[j] < lvl {
						cont = false
						break
					}
					if depths[j] == lvl {
						cont = true
						break
					}
				}
				if cont {
					mask |= uint32(1) << uint(lvl-1)
				}
			}
		}
		out[i] = RailMeta{
			Depth:         d,
			AncestorMask:  mask,
			IsLastSibling: isLast,
		}
	}
	return out
}

func paintVerticalDashedSegment(p *ui.Painter, x, y0, y1 float32, col s.Color) {
	if y1 <= y0 {
		return
	}
	const dashH = float32(2.6)
	const gapH = float32(2.2)
	const step = dashH + gapH
	for y := y0; y < y1; y += step {
		h := min(dashH, y1-y)
		if h > 0.4 {
			p.Fill(ui.Rect{X: x, Y: y, W: 1.25, H: h}, col, 0.5)
		}
	}
}

func paintHorizontalDashedSegment(p *ui.Painter, x0, x1, y float32, col s.Color) {
	if x1 <= x0 {
		return
	}
	const dashW = float32(2.4)
	const gapW = float32(1.8)
	const step = dashW + gapW
	for x := x0; x < x1; x += step {
		w := min(dashW, x1-x)
		if w > 0.4 {
			p.Fill(ui.Rect{X: x, Y: y - 0.6, W: w, H: 1.25}, col, 0.5)
		}
	}
}

// PaintDashedRails renders GPU dashed parent-child guide rails inside the left gutter
// [r.X .. r.X + rails.IndentPx()] of a tree row. When rails.Depth <= 0, nothing is painted.
func PaintDashedRails(p *ui.Painter, r ui.Rect, rails RailMeta) {
	if p == nil || rails.Depth <= 0 || r.W <= 8 || r.H <= 4 {
		return
	}
	railCol := s.Palette.TextMuted.Alpha(0.56)
	arrowCol := s.Palette.TextMuted.Alpha(0.78)

	for colIdx := 0; colIdx < rails.Depth-1; colIdx++ {
		if !rails.AncestorContinuesAt(colIdx) {
			continue
		}
		cx := r.X + float32(colIdx)*IndentStep + 7.5
		paintVerticalDashedSegment(p, cx, r.Y, r.Y+r.H, railCol)
	}

	branchCol := rails.Depth - 1
	bx := r.X + float32(branchCol)*IndentStep + 7.5
	midY := r.Y + r.H*0.5
	vEnd := r.Y + r.H
	if rails.IsLastSibling {
		vEnd = midY + 0.6
	}
	paintVerticalDashedSegment(p, bx, r.Y, vEnd, railCol)

	armEnd := bx + 7.8
	paintHorizontalDashedSegment(p, bx+1.2, armEnd-1.4, midY, railCol)

	p.Fill(ui.Rect{X: armEnd - 3.0, Y: midY - 2.1, W: 1.3, H: 4.2}, arrowCol, 0.5)
	p.Fill(ui.Rect{X: armEnd - 1.7, Y: midY - 1.3, W: 1.2, H: 2.6}, arrowCol, 0.4)
	p.Fill(ui.Rect{X: armEnd - 0.5, Y: midY - 0.65, W: 1.1, H: 1.3}, arrowCol, 0.4)
}

// DoubleClickTracker detects consecutive clicks on the same logical key within a time window.
type DoubleClickTracker struct {
	mu      sync.Mutex
	Window  time.Duration
	lastKey string
	lastAt  time.Time
}

// RegisterClick returns true if key was clicked twice within Window (default 450ms).
func (d *DoubleClickTracker) RegisterClick(key string) bool {
	if d == nil || key == "" {
		return false
	}
	win := d.Window
	if win <= 0 {
		win = 450 * time.Millisecond
	}
	now := time.Now()
	d.mu.Lock()
	defer d.mu.Unlock()
	elapsed := now.Sub(d.lastAt)
	if d.lastKey == key && !d.lastAt.IsZero() && elapsed >= 0 && elapsed <= win {
		d.lastKey = ""
		d.lastAt = time.Time{}
		return true
	}
	d.lastKey = key
	d.lastAt = now
	return false
}
