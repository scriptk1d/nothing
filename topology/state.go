// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package topology

import "github.com/egoist/mygo/ui"

const (
	MinCanvasZoomPct = 35
	MaxCanvasZoomPct = 180
)

// State holds reactive canvas camera, selection, filter, and node-drag state for a topology studio.
type State struct {
	FocusScope     *ui.Signal[string]
	SearchQuery    *ui.Signal[string]
	ZoomPercent    *ui.Signal[int]
	PanX           *ui.Signal[float32]
	PanY           *ui.Signal[float32]
	SelectedNodeID *ui.Signal[string]
	NodeOffsets    *ui.Signal[map[string]Point]
	Revision       *ui.Signal[int]

	viewportW          float32
	viewportH          float32
	userPannedOrZoomed bool
}

// NewState initializes a ready-to-use reactive topology State.
func NewState() *State {
	return &State{
		FocusScope:     ui.NewSignal("all"),
		SearchQuery:    ui.NewSignal(""),
		ZoomPercent:    ui.NewSignal(100),
		PanX:           ui.NewSignal[float32](0),
		PanY:           ui.NewSignal[float32](0),
		SelectedNodeID: ui.NewSignal(""),
		NodeOffsets:    ui.NewSignalFunc(map[string]Point{}, nil),
		Revision:       ui.NewSignal(0),
	}
}

// Bump triggers a reactive graph redraw.
func (st *State) Bump() {
	if st == nil || st.Revision == nil {
		return
	}
	st.Revision.Set(st.Revision.Peek() + 1)
}

// SelectNode highlights nodeID and opens the Inspector when enabled.
func (st *State) SelectNode(nodeID string) {
	if st == nil || st.SelectedNodeID == nil {
		return
	}
	st.SelectedNodeID.Set(nodeID)
}

// ClearSelection deselects any active node and closes the Inspector.
func (st *State) ClearSelection() {
	st.SelectNode("")
}

// SetScope switches the active domain filter scope and triggers a redraw.
func (st *State) SetScope(scope string) {
	if st == nil || st.FocusScope == nil {
		return
	}
	if scope == "" {
		scope = "all"
	}
	st.FocusScope.Set(scope)
	st.Bump()
}

// SetSearch updates the substring filter query.
func (st *State) SetSearch(query string) {
	if st == nil || st.SearchQuery == nil {
		return
	}
	st.SearchQuery.Set(query)
}

// SetNodeOffset stores a manual drag offset for nodeID in logical canvas units.
func (st *State) SetNodeOffset(nodeID string, pt Point) {
	if st == nil || st.NodeOffsets == nil || nodeID == "" {
		return
	}
	cur := st.NodeOffsets.Peek()
	next := make(map[string]Point, len(cur)+1)
	for k, v := range cur {
		next[k] = v
	}
	next[nodeID] = pt
	st.NodeOffsets.Set(next)
}

// ZoomIn zooms the canvas in by 15% around the viewport center.
func (st *State) ZoomIn() {
	if st == nil {
		return
	}
	st.ZoomAt(15, max(float32(320), st.viewportW*0.5), max(float32(220), st.viewportH*0.5))
}

// ZoomOut zooms the canvas out by 15% around the viewport center.
func (st *State) ZoomOut() {
	if st == nil {
		return
	}
	st.ZoomAt(-15, max(float32(320), st.viewportW*0.5), max(float32(220), st.viewportH*0.5))
}

// SetViewport records the current canvas viewport dimensions in DIPs.
func (st *State) SetViewport(w, h float32) {
	if st == nil || w <= 0 || h <= 0 {
		return
	}
	st.viewportW = w
	st.viewportH = h
}

// FitToGraph computes a zoom and pan offset that frames all visible nodes
// (including manual drag offsets) cleanly inside the current viewport.
func (st *State) FitToGraph(g Graph, inspectorOpen bool) {
	if st == nil || len(g.Nodes) == 0 {
		return
	}
	viewW := st.viewportW
	viewH := st.viewportH
	if viewW < 320 {
		viewW = 920
		if inspectorOpen {
			viewW = 640
		}
	}
	if viewH < 240 {
		viewH = 560
	}
	offs := st.NodeOffsets.Peek()
	minX, minY := float32(1e9), float32(1e9)
	maxX, maxY := float32(-1e9), float32(-1e9)
	for _, n := range g.Nodes {
		off := offs[n.ID]
		x1 := n.X + off.DX
		y1 := n.Y + off.DY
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
	graphW := max(float32(100), maxX-minX)
	graphH := max(float32(100), maxY-minY)

	const padX float32 = 40
	const padTop float32 = 52
	const padBottom float32 = 56
	usableW := max(float32(200), viewW-padX*2)
	usableH := max(float32(160), viewH-padTop-padBottom)

	scale := min(usableW/graphW, usableH/graphH)
	z := int(scale * 100.0)
	if z < MinCanvasZoomPct {
		z = MinCanvasZoomPct
	} else if z > 110 {
		z = 110
	}
	scale = float32(z) / 100.0
	panX := padX + (usableW-graphW*scale)*0.5 - minX*scale
	panY := padTop + (usableH-graphH*scale)*0.5 - minY*scale

	st.userPannedOrZoomed = false
	st.ZoomPercent.Set(z)
	st.PanX.Set(panX)
	st.PanY.Set(panY)
}

// ZoomAt adjusts canvas zoom by deltaPct while keeping the graph point under (anchorX, anchorY) stationary.
func (st *State) ZoomAt(deltaPct int, anchorX, anchorY float32) {
	if st == nil || deltaPct == 0 {
		return
	}
	oldPct := st.ZoomPercent.Peek()
	newPct := oldPct + deltaPct
	if newPct < MinCanvasZoomPct {
		newPct = MinCanvasZoomPct
	} else if newPct > MaxCanvasZoomPct {
		newPct = MaxCanvasZoomPct
	}
	if newPct == oldPct {
		return
	}
	oldScale := float32(oldPct) / 100.0
	newScale := float32(newPct) / 100.0
	if oldScale <= 0 {
		oldScale = 1.0
	}
	panX := st.PanX.Peek()
	panY := st.PanY.Peek()
	graphX := (anchorX - panX) / oldScale
	graphY := (anchorY - panY) / oldScale

	st.userPannedOrZoomed = true
	st.ZoomPercent.Set(newPct)
	st.PanX.Set(anchorX - graphX*newScale)
	st.PanY.Set(anchorY - graphY*newScale)
}

// ResetLayout clears manual node drag offsets and re-frames the graph.
func (st *State) ResetLayout(g Graph) {
	if st == nil {
		return
	}
	st.NodeOffsets.Set(map[string]Point{})
	st.FitToGraph(g, st.SelectedNodeID.Peek() != "")
	st.Bump()
}
