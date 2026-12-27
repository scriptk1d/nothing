// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import "github.com/egoist/mygo/ui"

// State holds all reactive camera, filter, collapse, focus, and selection signals
// for one Topology canvas.
type State struct {
	Graph *ui.Signal[*Graph]

	CategoryFilter *ui.Signal[string]
	SearchQuery    *ui.Signal[string]
	CollapsedIDs   *ui.Signal[map[string]bool]
	FocusNodeID    *ui.Signal[string]

	ZoomPercent    *ui.Signal[int]
	PanX           *ui.Signal[float32]
	PanY           *ui.Signal[float32]
	NodeOffsets    *ui.Signal[map[string]Point]
	SelectedNodeID *ui.Signal[string]
	Revision       *ui.Signal[uint64]
	CompactCanvas  *ui.Signal[bool]

	viewportW          float32
	viewportH          float32
	lastFittedW        float32
	lastFittedH        float32
	userPannedOrZoomed bool
}

// NewState initializes reactive state for a Topology canvas.
func NewState() *State {
	return &State{
		Graph:          ui.NewSignal[*Graph](nil),
		CategoryFilter: ui.NewSignal("all"),
		SearchQuery:    ui.NewSignal(""),
		CollapsedIDs:   ui.NewSignalFunc(map[string]bool{}, nil),
		FocusNodeID:    ui.NewSignal(""),
		ZoomPercent:    ui.NewSignal(100),
		PanX:           ui.NewSignal(float32(24)),
		PanY:           ui.NewSignal(float32(28)),
		NodeOffsets:    ui.NewSignalFunc(map[string]Point{}, nil),
		SelectedNodeID: ui.NewSignal(""),
		Revision:       ui.NewSignal(uint64(1)),
		CompactCanvas:  ui.NewSignal(false),
	}
}

// SetGraph installs a new topology graph. When applyDefaultCollapse is true,
// CollapsedIDs is seeded with DefaultCollapsedNodes(graph, 2) so large graphs open cleanly.
func (st *State) SetGraph(g *Graph, applyDefaultCollapse bool) {
	if st == nil {
		return
	}
	st.Graph.Set(g)
	if g != nil && applyDefaultCollapse {
		st.CollapsedIDs.Set(DefaultCollapsedNodes(*g, 2))
	}
	st.userPannedOrZoomed = false
	st.Bump()
}

// SetViewport records logical canvas dimensions for FitToLayout and ZoomAt.
func (st *State) SetViewport(w, h float32) {
	if st == nil {
		return
	}
	st.viewportW = w
	st.viewportH = h
	st.CompactCanvas.Set(w > 0 && w < 780)
}

// Bump increments Revision to force a reactive layout rebuild.
func (st *State) Bump() {
	if st == nil {
		return
	}
	st.Revision.Set(st.Revision.Peek() + 1)
}

// FilterOptions returns the current filter snapshot from reactive signals.
func (st *State) FilterOptions() FilterOptions {
	if st == nil {
		return FilterOptions{Category: "all"}
	}
	return FilterOptions{
		Category:    st.CategoryFilter.Peek(),
		SearchQuery: st.SearchQuery.Peek(),
		Collapsed:   st.CollapsedIDs.Peek(),
		FocusNodeID: st.FocusNodeID.Peek(),
	}
}

// ToggleCollapse toggles the collapsed state of nodeID.
func (st *State) ToggleCollapse(nodeID string) {
	if st == nil || nodeID == "" {
		return
	}
	cur := st.CollapsedIDs.Peek()
	next := make(map[string]bool, len(cur)+1)
	for k, v := range cur {
		next[k] = v
	}
	if next[nodeID] {
		delete(next, nodeID)
	} else {
		next[nodeID] = true
	}
	st.CollapsedIDs.Set(next)
	st.Bump()
}

// ExpandAll expands every collapsible node.
func (st *State) ExpandAll() {
	if st == nil {
		return
	}
	st.CollapsedIDs.Set(map[string]bool{})
	st.Bump()
}

// FocusSubtree isolates the branch rooted at nodeID along with its ancestor chain.
func (st *State) FocusSubtree(nodeID string) {
	if st == nil {
		return
	}
	st.FocusNodeID.Set(nodeID)
	st.Bump()
}

// ClearFocus removes any active subtree focus isolation.
func (st *State) ClearFocus() {
	if st == nil {
		return
	}
	st.FocusNodeID.Set("")
	st.Bump()
}

// ResetNodeOffset clears a single node's manual drag offset.
func (st *State) ResetNodeOffset(nodeID string) {
	if st == nil || nodeID == "" {
		return
	}
	cur := st.NodeOffsets.Peek()
	if _, ok := cur[nodeID]; !ok {
		return
	}
	next := make(map[string]Point, len(cur))
	for k, v := range cur {
		if k != nodeID {
			next[k] = v
		}
	}
	st.NodeOffsets.Set(next)
}

// FitToLayout computes zoom and pan so all visible nodes fit comfortably inside the
// canvas viewport while respecting floating top/bottom HUD overlays.
func (st *State) FitToLayout(tree LayoutGraph, inspectorOpen bool) {
	if st == nil || len(tree.Nodes) == 0 {
		return
	}
	vw := st.viewportW
	vh := st.viewportH
	if vw <= 120 {
		vw = 1220
		if inspectorOpen {
			vw -= 268
		}
	}
	if vh <= 120 {
		vh = 700
	}

	offs := st.NodeOffsets.Peek()
	minX := float32(1e9)
	minY := float32(1e9)
	maxX := float32(-1e9)
	maxY := float32(-1e9)
	for _, n := range tree.Nodes {
		if n == nil {
			continue
		}
		o := offs[n.ID]
		x1 := n.X + o.DX
		y1 := n.Y + o.DY
		x2 := x1 + n.W + 16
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

	contentW := maxX - minX
	contentH := maxY - minY
	if contentW < 1 {
		contentW = 1
	}
	if contentH < 1 {
		contentH = 1
	}

	const (
		padLeft   float32 = 24
		padRight  float32 = 28
		padTop    float32 = 46
		padBottom float32 = 48
	)
	availW := vw - padLeft - padRight
	availH := vh - padTop - padBottom
	if availW < 180 {
		availW = 180
	}
	if availH < 180 {
		availH = 180
	}

	scale := availW / contentW
	if sy := availH / contentH; sy < scale {
		scale = sy
	}
	if scale > 1.05 {
		scale = 1.05
	}
	if scale < 0.40 {
		scale = 0.40
	}

	pct := int(scale*100 + 0.5)
	if pct < 40 {
		pct = 40
	}
	if pct > 105 {
		pct = 105
	}
	scale = float32(pct) / 100.0

	panX := padLeft + (availW-contentW*scale)*0.5 - minX*scale
	panY := padTop + (availH-contentH*scale)*0.5 - minY*scale

	st.ZoomPercent.Set(pct)
	st.PanX.Set(panX)
	st.PanY.Set(panY)
}

// ZoomAt zooms by deltaPct clamped to [40, 200] while keeping logical canvas
// coordinates under cursor (cx, cy) stationary.
func (st *State) ZoomAt(deltaPct int, cx, cy float32) {
	if st == nil {
		return
	}
	oldPct := st.ZoomPercent.Peek()
	newPct := oldPct + deltaPct
	if newPct < 40 {
		newPct = 40
	}
	if newPct > 200 {
		newPct = 200
	}
	if newPct == oldPct {
		return
	}
	oldScale := float32(oldPct) / 100.0
	newScale := float32(newPct) / 100.0
	oldPanX := st.PanX.Peek()
	oldPanY := st.PanY.Peek()

	if cx <= 0 {
		cx = st.viewportW * 0.5
	}
	if cy <= 0 {
		cy = st.viewportH * 0.5
	}
	if cx > 0 && cy > 0 {
		wx := (cx - oldPanX) / oldScale
		wy := (cy - oldPanY) / oldScale
		st.PanX.Set(cx - wx*newScale)
		st.PanY.Set(cy - wy*newScale)
	}
	st.ZoomPercent.Set(newPct)
	st.userPannedOrZoomed = true
}

// ResetLayout clears manual drag offsets, filters, and focus, restores default
// collapse state, and re-fits the graph to the viewport.
func (st *State) ResetLayout() {
	if st == nil {
		return
	}
	st.NodeOffsets.Set(map[string]Point{})
	st.FocusNodeID.Set("")
	st.CategoryFilter.Set("all")
	st.SearchQuery.Set("")
	st.userPannedOrZoomed = false
	if g := st.Graph.Peek(); g != nil {
		defCol := DefaultCollapsedNodes(*g, 2)
		st.CollapsedIDs.Set(defCol)
		fresh := BuildLayout(*g, FilterOptions{
			Category:  "all",
			Collapsed: defCol,
		})
		st.FitToLayout(fresh, st.SelectedNodeID.Peek() != "")
	}
	st.Bump()
}
