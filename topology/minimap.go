// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// renderMiniMap renders a ReactFlow-style interactive bottom-right MiniMap.
// Clicking or dragging inside the MiniMap pans the main canvas viewport.
func renderMiniMap(st *State, tree LayoutGraph, nodeByID map[string]*LayoutNode) {
	if st == nil || len(tree.Nodes) == 0 {
		return
	}
	const (
		mapW float32 = 164
		mapH float32 = 104
		pad  float32 = 10
	)

	computeBounds := func() (minX, minY, scale, offX, offY float32) {
		offs := st.NodeOffsets.Peek()
		minX, minY = float32(1e9), float32(1e9)
		maxX, maxY := float32(-1e9), float32(-1e9)
		for _, n := range tree.Nodes {
			if n == nil {
				continue
			}
			o := offs[n.ID]
			x1 := n.X + o.DX
			y1 := n.Y + o.DY
			x2 := x1 + n.W
			y2 := y1 + n.H
			if x1 < minX {
				minX = x1
			}
			if y1 < minY {
				minY = y1
			}
			if x2 > maxX {
				maxX = x2
			}
			if y2 > maxY {
				maxY = y2
			}
		}
		if minX > maxX {
			return 0, 0, 1, pad, pad
		}
		cw := maxX - minX
		ch := maxY - minY
		if cw < 100 {
			cw = 100
		}
		if ch < 100 {
			ch = 100
		}
		availW := mapW - pad*2
		availH := mapH - pad*2
		scale = availW / cw
		if sy := availH / ch; sy < scale {
			scale = sy
		}
		offX = pad + (availW-cw*scale)*0.5
		offY = pad + (availH-ch*scale)*0.5
		return minX, minY, scale, offX, offY
	}

	var draggingMap bool
	var mapOriginX, mapOriginY float32

	panToMapPoint := func(winX, winY float32) {
		minX, minY, mScale, offX, offY := computeBounds()
		if mScale <= 0 {
			return
		}
		lx := winX - mapOriginX
		ly := winY - mapOriginY
		wx := minX + (lx-offX)/mScale
		wy := minY + (ly-offY)/mScale
		zScale := float32(st.ZoomPercent.Peek()) / 100.0
		if zScale < 0.35 {
			zScale = 0.35
		}
		vw, vh := st.viewportW, st.viewportH
		if vw <= 0 {
			vw = 960
		}
		if vh <= 0 {
			vh = 600
		}
		st.PanX.Set(vw*0.5 - wx*zScale)
		st.PanY.Set(vh*0.5 - wy*zScale)
		st.userPannedOrZoomed = true
	}

	mm := ui.Box().OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				draggingMap = true
				panToMapPoint(ev.Window.X, ev.Window.Y)
			}
		case ui.PointerMove:
			if draggingMap {
				panToMapPoint(ev.Window.X, ev.Window.Y)
			}
		case ui.PointerRelease, ui.PointerCancel:
			draggingMap = false
		}
	}).Style(
		s.Position(s.Absolute), s.Right(10), s.Bottom(10),
		s.Width(mapW), s.Height(mapH), s.Radius(8),
		s.Background(s.Palette.Surface.Alpha(0.94)),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 10, Color: s.RGBA(0, 0, 0, 0.28)}),
		s.Cursor(s.CursorPointer),
		s.Overflow(s.Clip),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		mapOriginX = r.X
		mapOriginY = r.Y
		minX, minY, mScale, offX, offY := computeBounds()
		offs := st.NodeOffsets.Peek()
		selNode := st.SelectedNodeID.Peek()

		// Draw edges softly
		edgeCol := s.Palette.BorderStrong.Alpha(0.55)
		for _, e := range tree.Edges {
			fn, ok1 := nodeByID[e.FromID]
			tn, ok2 := nodeByID[e.ToID]
			if !ok1 || !ok2 {
				continue
			}
			fo, to := offs[fn.ID], offs[tn.ID]
			x1 := r.X + offX + (fn.X+fo.DX+fn.W-minX)*mScale
			y1 := r.Y + offY + (fn.Y+fo.DY+fn.H*0.5-minY)*mScale
			x2 := r.X + offX + (tn.X+to.DX-minX)*mScale
			y2 := r.Y + offY + (tn.Y+to.DY+tn.H*0.5-minY)*mScale
			var path ui.Path
			path.MoveTo(x1, y1)
			path.LineTo(x2, y2)
			p.StrokePath(&path, 1, edgeCol)
		}

		// Draw nodes as tinted mini rectangles
		for _, n := range tree.Nodes {
			if n == nil {
				continue
			}
			o := offs[n.ID]
			nx := r.X + offX + (n.X+o.DX-minX)*mScale
			ny := r.Y + offY + (n.Y+o.DY-minY)*mScale
			nw := n.W * mScale
			nh := n.H * mScale
			if nw < 4 {
				nw = 4
			}
			if nh < 3 {
				nh = 3
			}
			col := ToneColor(n.Accent)
			alpha := float32(0.75)
			if n.ID == selNode {
				alpha = 1.0
			}
			p.Fill(ui.Rect{X: nx, Y: ny, W: nw, H: nh}, col.Alpha(alpha), 2)
		}

		// Draw live viewport frame
		zScale := float32(st.ZoomPercent.Peek()) / 100.0
		if zScale < 0.35 {
			zScale = 0.35
		}
		vw, vh := st.viewportW, st.viewportH
		if vw > 0 && vh > 0 {
			wx0 := -st.PanX.Peek() / zScale
			wy0 := -st.PanY.Peek() / zScale
			ww := vw / zScale
			wh := vh / zScale

			vx := r.X + offX + (wx0-minX)*mScale
			vy := r.Y + offY + (wy0-minY)*mScale
			vwRect := ww * mScale
			vhRect := wh * mScale

			// Clamp to minimap bounds for visual cleanliness
			if vx < r.X+2 {
				vwRect -= (r.X + 2) - vx
				vx = r.X + 2
			}
			if vy < r.Y+2 {
				vhRect -= (r.Y + 2) - vy
				vy = r.Y + 2
			}
			if vx+vwRect > r.X+r.W-2 {
				vwRect = r.X + r.W - 2 - vx
			}
			if vy+vhRect > r.Y+r.H-2 {
				vhRect = r.Y + r.H - 2 - vy
			}
			if vwRect > 4 && vhRect > 4 {
				vRect := ui.Rect{X: vx, Y: vy, W: vwRect, H: vhRect}
				p.Fill(vRect, s.Palette.Accent.Alpha(0.10), 3)
				var frame ui.Path
				frame.MoveTo(vx, vy)
				frame.LineTo(vx+vwRect, vy)
				frame.LineTo(vx+vwRect, vy+vhRect)
				frame.LineTo(vx, vy+vhRect)
				frame.Close()
				p.StrokePath(&frame, 1.2, s.Palette.Accent.Alpha(0.85))
			}
		}
	})

	ui.Effect(func() {
		_ = st.ZoomPercent.Get()
		_ = st.PanX.Get()
		_ = st.PanY.Get()
		_ = st.NodeOffsets.Get()
		_ = st.SelectedNodeID.Get()
		_ = st.SelectedEdgeID.Get()
		mm.Repaint()
	})
}
