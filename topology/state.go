// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"fmt"
	"math"
	"sort"

	"github.com/egoist/mygo/ui"
)

const maxUndoHistory = 50

// State holds all reactive camera, filter, collapse, focus, multi-selection,
// interactive connection, marquee box selection, and undo/redo editing state
// for one Topology canvas.
type State struct {
	Graph *ui.Signal[*Graph]

	CategoryFilter *ui.Signal[string]
	SearchQuery    *ui.Signal[string]
	CollapsedIDs   *ui.Signal[map[string]bool]
	FocusNodeID    *ui.Signal[string]

	ZoomPercent     *ui.Signal[int]
	PanX            *ui.Signal[float32]
	PanY            *ui.Signal[float32]
	NodeOffsets     *ui.Signal[map[string]Point]
	SelectedNodeID  *ui.Signal[string]
	SelectedNodeIDs *ui.Signal[map[string]bool]
	SelectedEdgeID  *ui.Signal[string]
	Revision        *ui.Signal[uint64]
	CompactCanvas   *ui.Signal[bool]

	// ReactFlow-aligned editor signals
	SelectMode    *ui.Signal[bool]
	Marquee       *ui.Signal[*SelectionBox]
	ConnectMode   *ui.Signal[bool]
	ConnectDraft  *ui.Signal[*ConnectionDraft]
	SnapToGrid    *ui.Signal[bool]
	GridSize      float32
	Background    *ui.Signal[BackgroundVariant]
	Locked        *ui.Signal[bool]
	LayoutDir     *ui.Signal[LayoutDirection]
	SnapGuides    *ui.Signal[[]SnapGuide]
	JSONModalOpen *ui.Signal[bool]
	JSONDraft     *ui.Signal[string]
	JSONError     *ui.Signal[string]

	canvasOriginX      float32
	canvasOriginY      float32
	viewportW          float32
	viewportH          float32
	lastFittedW        float32
	lastFittedH        float32
	userPannedOrZoomed bool

	nextSeq   int
	undoStack []*Graph
	redoStack []*Graph
}

// NewState initializes reactive state for a Topology canvas/editor.
func NewState() *State {
	return &State{
		Graph:           ui.NewSignal[*Graph](nil),
		CategoryFilter:  ui.NewSignal("all"),
		SearchQuery:     ui.NewSignal(""),
		CollapsedIDs:    ui.NewSignalFunc(map[string]bool{}, nil),
		FocusNodeID:     ui.NewSignal(""),
		ZoomPercent:     ui.NewSignal(100),
		PanX:            ui.NewSignal(float32(24)),
		PanY:            ui.NewSignal(float32(28)),
		NodeOffsets:     ui.NewSignalFunc(map[string]Point{}, nil),
		SelectedNodeID:  ui.NewSignal(""),
		SelectedNodeIDs: ui.NewSignalFunc(map[string]bool{}, nil),
		SelectedEdgeID:  ui.NewSignal(""),
		Revision:        ui.NewSignal(uint64(1)),
		CompactCanvas:   ui.NewSignal(false),
		SelectMode:      ui.NewSignal(false),
		Marquee:         ui.NewSignalFunc[*SelectionBox](nil, nil),
		ConnectMode:     ui.NewSignal(false),
		ConnectDraft:    ui.NewSignalFunc[*ConnectionDraft](nil, nil),
		SnapToGrid:      ui.NewSignal(true),
		GridSize:        20,
		Background:      ui.NewSignal(BgDots),
		Locked:          ui.NewSignal(false),
		LayoutDir:       ui.NewSignal(LayoutLR),
		SnapGuides:      ui.NewSignalFunc([]SnapGuide(nil), nil),
		JSONModalOpen:   ui.NewSignal(false),
		JSONDraft:       ui.NewSignal(""),
		JSONError:       ui.NewSignal(""),
	}
}

// SetGraph installs a new topology graph. When applyDefaultCollapse is true,
// CollapsedIDs is seeded with DefaultCollapsedNodes(graph, 2) so large graphs open cleanly.
func (st *State) SetGraph(g *Graph, applyDefaultCollapse bool) {
	if st == nil {
		return
	}
	if g != nil {
		st.Graph.Set(g.Clone())
	} else {
		st.Graph.Set(nil)
	}
	st.undoStack = nil
	st.redoStack = nil
	st.NodeOffsets.Set(map[string]Point{})
	st.SelectedNodeIDs.Set(map[string]bool{})
	st.SelectedEdgeID.Set("")
	st.ConnectDraft.Set(nil)
	st.Marquee.Set(nil)
	st.SnapGuides.Set(nil)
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
		Direction:   st.LayoutDir.Peek(),
	}
}

// SelectNode selects a single node and clears any edge or multi-selection.
func (st *State) SelectNode(nodeID string) {
	if st == nil {
		return
	}
	st.SelectedEdgeID.Set("")
	st.SelectedNodeID.Set(nodeID)
	if nodeID != "" {
		st.SelectedNodeIDs.Set(map[string]bool{nodeID: true})
	} else {
		st.SelectedNodeIDs.Set(map[string]bool{})
	}
}

// SelectNodes replaces the active node selection with ids.
func (st *State) SelectNodes(ids []string) {
	if st == nil {
		return
	}
	st.SelectedEdgeID.Set("")
	next := make(map[string]bool, len(ids))
	primary := ""
	for _, id := range ids {
		if id == "" {
			continue
		}
		if primary == "" {
			primary = id
		}
		next[id] = true
	}
	st.SelectedNodeIDs.Set(next)
	if len(next) == 1 {
		st.SelectedNodeID.Set(primary)
	} else {
		st.SelectedNodeID.Set("")
	}
}

// ToggleSelectNode adds or removes nodeID from the multi-selection set (Shift+Click).
func (st *State) ToggleSelectNode(nodeID string) {
	if st == nil || nodeID == "" {
		return
	}
	st.SelectedEdgeID.Set("")
	cur := st.SelectedNodeIDs.Peek()
	next := make(map[string]bool, len(cur)+1)
	for k, v := range cur {
		if v {
			next[k] = true
		}
	}
	if prev := st.SelectedNodeID.Peek(); prev != "" {
		next[prev] = true
	}
	if next[nodeID] {
		delete(next, nodeID)
	} else {
		next[nodeID] = true
	}
	st.SelectedNodeIDs.Set(next)
	if len(next) == 1 {
		for k := range next {
			st.SelectedNodeID.Set(k)
		}
	} else {
		st.SelectedNodeID.Set("")
	}
}

// SelectAll selects all currently visible nodes in tree.
func (st *State) SelectAll(tree LayoutGraph) {
	if st == nil {
		return
	}
	ids := make([]string, 0, len(tree.Nodes))
	for _, n := range tree.Nodes {
		if n != nil {
			ids = append(ids, n.ID)
		}
	}
	st.SelectNodes(ids)
}

// IsNodeSelected reports whether nodeID is selected (either singly or in a multi-selection).
func (st *State) IsNodeSelected(nodeID string) bool {
	if st == nil || nodeID == "" {
		return false
	}
	if st.SelectedNodeID.Peek() == nodeID {
		return true
	}
	return st.SelectedNodeIDs.Peek()[nodeID]
}

// SelectedNodeList returns a deterministic slice of all currently selected node IDs.
func (st *State) SelectedNodeList() []string {
	if st == nil {
		return nil
	}
	seen := map[string]bool{}
	for k, v := range st.SelectedNodeIDs.Peek() {
		if v && k != "" {
			seen[k] = true
		}
	}
	if single := st.SelectedNodeID.Peek(); single != "" {
		seen[single] = true
	}
	out := make([]string, 0, len(seen))
	for k := range seen {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// SelectEdge selects an edge and clears any active node selection.
func (st *State) SelectEdge(edgeID string) {
	if st == nil {
		return
	}
	st.SelectedNodeID.Set("")
	st.SelectedNodeIDs.Set(map[string]bool{})
	st.SelectedEdgeID.Set(edgeID)
}

// ClearSelection clears node/edge selection, marquee box, and any connection draft.
func (st *State) ClearSelection() {
	if st == nil {
		return
	}
	st.SelectedNodeID.Set("")
	st.SelectedNodeIDs.Set(map[string]bool{})
	st.SelectedEdgeID.Set("")
	st.ConnectDraft.Set(nil)
	st.Marquee.Set(nil)
}

// ScreenToWorld converts canvas-local pixel coordinates to logical graph coordinates.
func (st *State) ScreenToWorld(sx, sy float32) (float32, float32) {
	if st == nil {
		return sx, sy
	}
	scale := float32(st.ZoomPercent.Peek()) / 100.0
	if scale < 0.35 {
		scale = 0.35
	}
	return (sx - st.PanX.Peek()) / scale, (sy - st.PanY.Peek()) / scale
}

// WorldToScreen converts logical graph coordinates to canvas-local pixel coordinates.
func (st *State) WorldToScreen(wx, wy float32) (float32, float32) {
	if st == nil {
		return wx, wy
	}
	scale := float32(st.ZoomPercent.Peek()) / 100.0
	if scale < 0.35 {
		scale = 0.35
	}
	return wx*scale + st.PanX.Peek(), wy*scale + st.PanY.Peek()
}

// ViewportCenterWorld returns the logical graph coordinate at the center of the current viewport.
func (st *State) ViewportCenterWorld() (float32, float32) {
	vw, vh := st.viewportW, st.viewportH
	if vw <= 0 {
		vw = 960
	}
	if vh <= 0 {
		vh = 600
	}
	return st.ScreenToWorld(vw*0.5, vh*0.5)
}

func (st *State) snapCoord(v float32) float32 {
	if st == nil || !st.SnapToGrid.Peek() || st.GridSize <= 1 {
		return v
	}
	g := float64(st.GridSize)
	return float32(math.Round(float64(v)/g) * g)
}

func (st *State) pushUndo() {
	cur := st.Graph.Peek()
	if cur == nil {
		return
	}
	st.undoStack = append(st.undoStack, cur.Clone())
	if len(st.undoStack) > maxUndoHistory {
		st.undoStack = st.undoStack[len(st.undoStack)-maxUndoHistory:]
	}
	st.redoStack = nil
}

// CanUndo reports whether at least one previous graph state can be restored.
func (st *State) CanUndo() bool {
	return st != nil && len(st.undoStack) > 0
}

// CanRedo reports whether at least one undone graph state can be reapplied.
func (st *State) CanRedo() bool {
	return st != nil && len(st.redoStack) > 0
}

// Undo restores the previous graph snapshot.
func (st *State) Undo() bool {
	if !st.CanUndo() {
		return false
	}
	if cur := st.Graph.Peek(); cur != nil {
		st.redoStack = append(st.redoStack, cur.Clone())
	}
	prev := st.undoStack[len(st.undoStack)-1]
	st.undoStack = st.undoStack[:len(st.undoStack)-1]
	st.Graph.Set(prev)
	st.NodeOffsets.Set(map[string]Point{})
	st.ConnectDraft.Set(nil)
	st.Marquee.Set(nil)
	st.Bump()
	return true
}

// Redo reapplies the most recently undone graph snapshot.
func (st *State) Redo() bool {
	if !st.CanRedo() {
		return false
	}
	if cur := st.Graph.Peek(); cur != nil {
		st.undoStack = append(st.undoStack, cur.Clone())
	}
	next := st.redoStack[len(st.redoStack)-1]
	st.redoStack = st.redoStack[:len(st.redoStack)-1]
	st.Graph.Set(next)
	st.NodeOffsets.Set(map[string]Point{})
	st.ConnectDraft.Set(nil)
	st.Marquee.Set(nil)
	st.Bump()
	return true
}

func (st *State) ensureGraph() *Graph {
	g := st.Graph.Peek()
	if g == nil {
		g = &Graph{Title: "Untitled Diagram"}
		st.Graph.Set(g)
	}
	return g
}

func (st *State) uniqueNodeID(g *Graph, prefix string) string {
	if prefix == "" {
		prefix = "node"
	}
	used := make(map[string]bool, len(g.Nodes))
	for _, n := range g.Nodes {
		used[n.ID] = true
	}
	for {
		st.nextSeq++
		cand := fmt.Sprintf("%s-%d", prefix, st.nextSeq)
		if !used[cand] {
			return cand
		}
	}
}

func (st *State) uniqueEdgeID(g *Graph) string {
	used := make(map[string]bool, len(g.Edges))
	for _, e := range g.Edges {
		used[e.ID] = true
	}
	for {
		st.nextSeq++
		cand := fmt.Sprintf("edge-%d", st.nextSeq)
		if !used[cand] {
			return cand
		}
	}
}

// AddNode inserts a node into the graph, records an undo snapshot, selects the
// new node, and returns its assigned ID.
func (st *State) AddNode(n Node) string {
	if st == nil {
		return ""
	}
	g := st.ensureGraph()
	st.pushUndo()
	next := g.Clone()
	if n.ID == "" {
		n.ID = st.uniqueNodeID(next, "node")
	}
	if n.Title == "" {
		n.Title = "Untitled Node"
	}
	if n.Accent == "" {
		n.Accent = ToneBlue
	}
	if n.Variant == "" {
		n.Variant = VariantDefault
	}
	if n.Position != nil {
		p := NodePosition{X: st.snapCoord(n.Position.X), Y: st.snapCoord(n.Position.Y)}
		n.Position = &p
	}
	next.Nodes = append(next.Nodes, n)
	st.Graph.Set(next)
	st.SelectNode(n.ID)
	st.Bump()
	return n.ID
}

// AddNodeAt spawns a node from tpl at logical canvas coordinates (x, y).
func (st *State) AddNodeAt(tpl NodeTemplate, x, y float32) string {
	n := Node{
		Position:  &NodePosition{X: x, Y: y},
		Title:     tpl.Title,
		Subtitle:  tpl.Subtitle,
		KindLabel: tpl.KindLabel,
		Accent:    tpl.Accent,
		Variant:   tpl.Variant,
		Width:     tpl.Width,
		Height:    tpl.Height,
	}
	if tpl.Category != "" {
		n.Categories = []string{tpl.Category}
	}
	return st.AddNode(n)
}

// AddChildNode creates a new node attached to parentID and adds a connecting edge.
func (st *State) AddChildNode(parentID string, tpl NodeTemplate) string {
	if st == nil {
		return ""
	}
	g := st.ensureGraph()
	var parentPos *NodePosition
	var parentW float32 = 204
	for _, n := range g.Nodes {
		if n.ID == parentID {
			if n.Position != nil {
				parentPos = n.Position
			}
			if n.Width > 0 {
				parentW = n.Width
			}
			break
		}
	}
	n := Node{
		ParentID:  parentID,
		Title:     tpl.Title,
		Subtitle:  tpl.Subtitle,
		KindLabel: tpl.KindLabel,
		Accent:    tpl.Accent,
		Variant:   tpl.Variant,
		Width:     tpl.Width,
		Height:    tpl.Height,
	}
	if parentPos != nil {
		n.Position = &NodePosition{X: parentPos.X + parentW + 120, Y: parentPos.Y}
	}
	if tpl.Category != "" {
		n.Categories = []string{tpl.Category}
	}
	id := st.AddNode(n)
	if parentID != "" && id != "" {
		if st.CollapsedIDs.Peek()[parentID] {
			st.ToggleCollapse(parentID)
		}
		st.AddEdge(Edge{
			FromID: parentID,
			ToID:   id,
			Label:  "link",
			Accent: n.Accent,
			Type:   EdgeBezier,
		})
		st.SelectNode(id)
	}
	return id
}

// UpdateNode mutates an existing node in place (with an undo snapshot).
func (st *State) UpdateNode(id string, mutate func(*Node)) bool {
	if st == nil || id == "" || mutate == nil {
		return false
	}
	g := st.Graph.Peek()
	if g == nil {
		return false
	}
	idx := -1
	for i := range g.Nodes {
		if g.Nodes[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	st.pushUndo()
	next := g.Clone()
	mutate(&next.Nodes[idx])
	st.Graph.Set(next)
	st.Bump()
	return true
}

// UpdateSelectedNodes applies mutate to all currently selected nodes in a single undo step.
func (st *State) UpdateSelectedNodes(mutate func(*Node)) int {
	if st == nil || mutate == nil {
		return 0
	}
	ids := st.SelectedNodeList()
	if len(ids) == 0 {
		return 0
	}
	g := st.Graph.Peek()
	if g == nil {
		return 0
	}
	idSet := make(map[string]bool, len(ids))
	for _, id := range ids {
		idSet[id] = true
	}
	st.pushUndo()
	next := g.Clone()
	count := 0
	for i := range next.Nodes {
		if idSet[next.Nodes[i].ID] {
			mutate(&next.Nodes[i])
			count++
		}
	}
	if count == 0 {
		st.undoStack = st.undoStack[:len(st.undoStack)-1]
		return 0
	}
	st.Graph.Set(next)
	st.Bump()
	return count
}

// DuplicateNode clones an existing node slightly offset from its current canvas position.
func (st *State) DuplicateNode(id string) string {
	if st == nil || id == "" {
		return ""
	}
	g := st.Graph.Peek()
	if g == nil {
		return ""
	}
	tree := BuildLayout(*g, st.FilterOptions())
	var src *LayoutNode
	for _, ln := range tree.Nodes {
		if ln != nil && ln.ID == id {
			src = ln
			break
		}
	}
	if src == nil {
		return ""
	}
	off := st.NodeOffsets.Peek()[id]
	cp := src.Node
	cp.ID = ""
	cp.ParentID = ""
	cp.Title = cp.Title + " Copy"
	cp.Position = &NodePosition{
		X: src.X + off.DX + 40,
		Y: src.Y + off.DY + 40,
	}
	return st.AddNode(cp)
}

// DuplicateSelected clones all currently selected nodes in a single undo step
// and selects the newly created clones.
func (st *State) DuplicateSelected() []string {
	if st == nil {
		return nil
	}
	ids := st.SelectedNodeList()
	if len(ids) == 0 {
		return nil
	}
	g := st.Graph.Peek()
	if g == nil {
		return nil
	}
	tree := BuildLayout(*g, st.FilterOptions())
	byID := make(map[string]*LayoutNode, len(tree.Nodes))
	for _, ln := range tree.Nodes {
		if ln != nil {
			byID[ln.ID] = ln
		}
	}
	offs := st.NodeOffsets.Peek()
	st.pushUndo()
	next := g.Clone()
	var created []string
	idMap := make(map[string]string, len(ids))
	for _, id := range ids {
		src, ok := byID[id]
		if !ok {
			continue
		}
		o := offs[id]
		cp := src.Node
		cp.ID = st.uniqueNodeID(next, "node")
		cp.ParentID = ""
		cp.Title = cp.Title + " Copy"
		cp.Position = &NodePosition{
			X: st.snapCoord(src.X + o.DX + 40),
			Y: st.snapCoord(src.Y + o.DY + 40),
		}
		next.Nodes = append(next.Nodes, cp)
		created = append(created, cp.ID)
		idMap[id] = cp.ID
	}
	// Preserve internal edges connecting nodes within the duplicated selection.
	for _, e := range g.Edges {
		newFrom, okFrom := idMap[e.FromID]
		newTo, okTo := idMap[e.ToID]
		if okFrom && okTo {
			ec := e
			ec.ID = st.uniqueEdgeID(next)
			ec.FromID = newFrom
			ec.ToID = newTo
			next.Edges = append(next.Edges, ec)
		}
	}
	if len(created) == 0 {
		st.undoStack = st.undoStack[:len(st.undoStack)-1]
		return nil
	}
	st.Graph.Set(next)
	st.SelectNodes(created)
	st.Bump()
	return created
}

// DeleteNode removes a node and all edges incident to it.
func (st *State) DeleteNode(id string) bool {
	if st == nil || id == "" {
		return false
	}
	return st.deleteNodeSet(map[string]bool{id: true}) > 0
}

// DeleteSelected deletes all selected nodes (or the selected edge) in one undo step.
func (st *State) DeleteSelected() int {
	if st == nil {
		return 0
	}
	ids := st.SelectedNodeList()
	if len(ids) > 0 {
		set := make(map[string]bool, len(ids))
		for _, id := range ids {
			set[id] = true
		}
		return st.deleteNodeSet(set)
	}
	if eid := st.SelectedEdgeID.Peek(); eid != "" {
		if st.DeleteEdge(eid) {
			return 1
		}
	}
	return 0
}

func (st *State) deleteNodeSet(remove map[string]bool) int {
	g := st.Graph.Peek()
	if g == nil || len(remove) == 0 {
		return 0
	}
	found := 0
	for _, n := range g.Nodes {
		if remove[n.ID] {
			found++
		}
	}
	if found == 0 {
		return 0
	}
	st.pushUndo()
	next := g.Clone()
	keptNodes := make([]Node, 0, len(next.Nodes)-found)
	for _, n := range next.Nodes {
		if remove[n.ID] {
			continue
		}
		if remove[n.ParentID] {
			n.ParentID = ""
		}
		keptNodes = append(keptNodes, n)
	}
	next.Nodes = keptNodes

	keptEdges := make([]Edge, 0, len(next.Edges))
	for _, e := range next.Edges {
		if remove[e.FromID] || remove[e.ToID] {
			continue
		}
		keptEdges = append(keptEdges, e)
	}
	next.Edges = keptEdges

	st.Graph.Set(next)
	st.ClearSelection()
	if remove[st.FocusNodeID.Peek()] {
		st.FocusNodeID.Set("")
	}
	for id := range remove {
		st.ResetNodeOffset(id)
	}
	st.Bump()
	return found
}

// AlignSelected aligns or distributes all currently selected nodes ("left", "center-x",
// "top", "center-y", "distribute-x") in a single atomic undo step.
func (st *State) AlignSelected(mode string) bool {
	if st == nil {
		return false
	}
	ids := st.SelectedNodeList()
	if len(ids) < 2 {
		return false
	}
	g := st.Graph.Peek()
	if g == nil {
		return false
	}
	tree := BuildLayout(*g, st.FilterOptions())
	offs := st.NodeOffsets.Peek()
	var targets []*LayoutNode
	idSet := make(map[string]bool, len(ids))
	for _, id := range ids {
		idSet[id] = true
	}
	for _, ln := range tree.Nodes {
		if ln != nil && idSet[ln.ID] {
			targets = append(targets, ln)
		}
	}
	if len(targets) < 2 {
		return false
	}

	moves := make(map[string]NodePosition, len(targets))
	switch mode {
	case "left":
		minX := float32(1e9)
		for _, n := range targets {
			x := n.X + offs[n.ID].DX
			if x < minX {
				minX = x
			}
		}
		for _, n := range targets {
			moves[n.ID] = NodePosition{X: minX, Y: n.Y + offs[n.ID].DY}
		}
	case "center-x":
		var sum float32
		for _, n := range targets {
			sum += n.X + offs[n.ID].DX + n.W*0.5
		}
		avg := sum / float32(len(targets))
		for _, n := range targets {
			moves[n.ID] = NodePosition{X: avg - n.W*0.5, Y: n.Y + offs[n.ID].DY}
		}
	case "top":
		minY := float32(1e9)
		for _, n := range targets {
			y := n.Y + offs[n.ID].DY
			if y < minY {
				minY = y
			}
		}
		for _, n := range targets {
			moves[n.ID] = NodePosition{X: n.X + offs[n.ID].DX, Y: minY}
		}
	case "center-y":
		var sum float32
		for _, n := range targets {
			sum += n.Y + offs[n.ID].DY + n.H*0.5
		}
		avg := sum / float32(len(targets))
		for _, n := range targets {
			moves[n.ID] = NodePosition{X: n.X + offs[n.ID].DX, Y: avg - n.H*0.5}
		}
	case "distribute-x":
		sort.Slice(targets, func(i, j int) bool {
			return targets[i].X+offs[targets[i].ID].DX < targets[j].X+offs[targets[j].ID].DX
		})
		firstX := targets[0].X + offs[targets[0].ID].DX
		lastX := targets[len(targets)-1].X + offs[targets[len(targets)-1].ID].DX
		step := (lastX - firstX) / float32(len(targets)-1)
		for i, n := range targets {
			moves[n.ID] = NodePosition{X: firstX + step*float32(i), Y: n.Y + offs[n.ID].DY}
		}
	default:
		return false
	}

	st.CommitNodesMove(moves)
	return true
}

// ClearGraph removes all nodes and edges (with an undo snapshot) so users can draw from scratch.
func (st *State) ClearGraph() {
	if st == nil {
		return
	}
	g := st.Graph.Peek()
	if g == nil {
		return
	}
	st.pushUndo()
	next := g.Clone()
	next.Nodes = nil
	next.Edges = nil
	st.Graph.Set(next)
	st.ClearSelection()
	st.NodeOffsets.Set(map[string]Point{})
	st.Bump()
}

// AddEdge connects two existing nodes. Duplicate FromID->ToID edges and self-loops
// are rejected cleanly. Returns the new edge ID and true on success.
func (st *State) AddEdge(e Edge) (string, bool) {
	if st == nil || e.FromID == "" || e.ToID == "" || e.FromID == e.ToID {
		return "", false
	}
	g := st.Graph.Peek()
	if g == nil {
		return "", false
	}
	hasFrom, hasTo := false, false
	for _, n := range g.Nodes {
		if n.ID == e.FromID {
			hasFrom = true
		}
		if n.ID == e.ToID {
			hasTo = true
		}
	}
	if !hasFrom || !hasTo {
		return "", false
	}
	for _, existing := range g.Edges {
		if existing.FromID == e.FromID && existing.ToID == e.ToID {
			return existing.ID, false
		}
	}
	st.pushUndo()
	next := g.Clone()
	if e.ID == "" {
		e.ID = st.uniqueEdgeID(next)
	}
	if e.Accent == "" {
		e.Accent = ToneCyan
	}
	if e.Type == "" {
		e.Type = EdgeBezier
	}
	next.Edges = append(next.Edges, e)
	st.Graph.Set(next)
	st.SelectEdge(e.ID)
	st.Bump()
	return e.ID, true
}

// UpdateEdge mutates an existing edge in place (with an undo snapshot).
func (st *State) UpdateEdge(id string, mutate func(*Edge)) bool {
	if st == nil || id == "" || mutate == nil {
		return false
	}
	g := st.Graph.Peek()
	if g == nil {
		return false
	}
	idx := -1
	for i := range g.Edges {
		if g.Edges[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return false
	}
	st.pushUndo()
	next := g.Clone()
	mutate(&next.Edges[idx])
	st.Graph.Set(next)
	st.Bump()
	return true
}

// ReverseEdge swaps FromID and ToID on an existing edge.
func (st *State) ReverseEdge(id string) bool {
	return st.UpdateEdge(id, func(e *Edge) {
		e.FromID, e.ToID = e.ToID, e.FromID
	})
}

// DeleteEdge removes an edge by ID. If the edge was synthesized from ParentID,
// it also detaches the child's ParentID so the connection stays deleted.
func (st *State) DeleteEdge(id string) bool {
	if st == nil || id == "" {
		return false
	}
	g := st.Graph.Peek()
	if g == nil {
		return false
	}
	st.pushUndo()
	next := g.Clone()
	removed := false
	kept := make([]Edge, 0, len(next.Edges))
	for _, e := range next.Edges {
		if e.ID == id {
			removed = true
			continue
		}
		kept = append(kept, e)
	}
	next.Edges = kept

	if !removed {
		for i := range next.Nodes {
			if next.Nodes[i].ParentID != "" && next.Nodes[i].ParentID+"->"+next.Nodes[i].ID == id {
				next.Nodes[i].ParentID = ""
				removed = true
				break
			}
		}
	}
	if !removed {
		if len(st.undoStack) > 0 {
			st.undoStack = st.undoStack[:len(st.undoStack)-1]
		}
		return false
	}
	st.Graph.Set(next)
	if st.SelectedEdgeID.Peek() == id {
		st.SelectedEdgeID.Set("")
	}
	st.Bump()
	return true
}

// CommitNodeMove persists a single dragged node's final logical (x, y) coordinates.
func (st *State) CommitNodeMove(id string, x, y float32) {
	if st == nil || id == "" {
		return
	}
	st.CommitNodesMove(map[string]NodePosition{id: {X: x, Y: y}})
}

// CommitNodesMove persists multiple dragged nodes' final logical coordinates in one undo step.
func (st *State) CommitNodesMove(moves map[string]NodePosition) {
	if st == nil || len(moves) == 0 {
		return
	}
	g := st.Graph.Peek()
	if g == nil {
		return
	}
	st.pushUndo()
	next := g.Clone()
	changed := false
	for i := range next.Nodes {
		if pos, ok := moves[next.Nodes[i].ID]; ok {
			p := NodePosition{X: st.snapCoord(pos.X), Y: st.snapCoord(pos.Y)}
			if next.Nodes[i].Position != nil && next.Nodes[i].Position.X == p.X && next.Nodes[i].Position.Y == p.Y {
				continue
			}
			next.Nodes[i].Position = &p
			changed = true
		}
	}
	if !changed {
		st.undoStack = st.undoStack[:len(st.undoStack)-1]
		return
	}
	st.Graph.Set(next)
	curOff := st.NodeOffsets.Peek()
	if len(curOff) > 0 {
		nextOff := make(map[string]Point, len(curOff))
		for k, v := range curOff {
			if _, moved := moves[k]; !moved {
				nextOff[k] = v
			}
		}
		st.NodeOffsets.Set(nextOff)
	}
	st.Bump()
}

// NudgeSelected shifts all currently selected nodes by (dx, dy) logical world pixels
// in a single undoable step, respecting active grid snapping when SnapToGrid is false.
func (st *State) NudgeSelected(dx, dy float32, tree LayoutGraph) int {
	if st == nil || st.Locked.Peek() || (dx == 0 && dy == 0) {
		return 0
	}
	ids := st.SelectedNodeList()
	if len(ids) == 0 {
		return 0
	}
	nodeByID := make(map[string]*LayoutNode, len(tree.Nodes))
	for _, n := range tree.Nodes {
		if n != nil {
			nodeByID[n.ID] = n
		}
	}
	offs := st.NodeOffsets.Peek()
	g := st.Graph.Peek()
	if g == nil {
		return 0
	}
	st.pushUndo()
	next := g.Clone()
	moved := 0
	for i := range next.Nodes {
		id := next.Nodes[i].ID
		ln, ok := nodeByID[id]
		if !ok || !st.IsNodeSelected(id) {
			continue
		}
		off := offs[id]
		baseX, baseY := ln.X+off.DX, ln.Y+off.DY
		if next.Nodes[i].Position != nil {
			baseX, baseY = next.Nodes[i].Position.X+off.DX, next.Nodes[i].Position.Y+off.DY
		}
		p := NodePosition{X: baseX + dx, Y: baseY + dy}
		next.Nodes[i].Position = &p
		moved++
	}
	if moved == 0 {
		st.undoStack = st.undoStack[:len(st.undoStack)-1]
		return 0
	}
	st.Graph.Set(next)
	st.Bump()
	return moved
}

// HandleKey processes standard ReactFlow diagram editor keyboard shortcuts.
func (st *State) HandleKey(ev ui.KeyEvent, tree LayoutGraph, editable bool) bool {
	if st == nil {
		return false
	}
	primary := ev.Mods&ui.Ctrl != 0 || ev.Mods&ui.Cmd != 0
	shift := ev.Mods&ui.Shift != 0

	switch ev.Key {
	case ui.KeyEscape:
		if st.ConnectDraft.Peek() != nil || st.Marquee.Peek() != nil ||
			st.SelectedNodeID.Peek() != "" || len(st.SelectedNodeIDs.Peek()) > 0 ||
			st.SelectedEdgeID.Peek() != "" {
			st.ClearSelection()
			st.ConnectMode.Set(false)
			return true
		}
	case ui.KeyDelete, ui.KeyBackspace:
		if editable && !st.Locked.Peek() && st.DeleteSelected() > 0 {
			return true
		}
	case ui.KeyZ:
		if editable && primary {
			if shift {
				return st.Redo()
			}
			return st.Undo()
		}
	case ui.KeyY:
		if editable && primary {
			return st.Redo()
		}
	case ui.KeyD:
		if editable && primary && len(st.DuplicateSelected()) > 0 {
			return true
		}
	case ui.KeyA:
		if primary && len(tree.Nodes) > 0 {
			st.SelectAll(tree)
			return true
		}
	case ui.KeyEqual:
		if primary {
			st.ZoomAt(10, st.viewportW*0.5, st.viewportH*0.5)
			return true
		}
	case ui.KeyMinus:
		if primary {
			st.ZoomAt(-10, st.viewportW*0.5, st.viewportH*0.5)
			return true
		}
	case ui.Key0:
		if primary {
			st.FitToLayout(tree, st.SelectedNodeID.Peek() != "" || st.SelectedEdgeID.Peek() != "")
			return true
		}
	case ui.KeyLeft, ui.KeyRight, ui.KeyUp, ui.KeyDown:
		if editable && !st.Locked.Peek() && len(st.SelectedNodeList()) > 0 {
			step := float32(4)
			if shift {
				step = 20
			}
			var dx, dy float32
			switch ev.Key {
			case ui.KeyLeft:
				dx = -step
			case ui.KeyRight:
				dx = step
			case ui.KeyUp:
				dy = -step
			case ui.KeyDown:
				dy = step
			}
			return st.NudgeSelected(dx, dy, tree) > 0
		}
	}
	return false
}

// AutoLayout clears explicit freeform node positions and drag offsets, re-runs
// the collision-free hierarchical layout, and fits the viewport.
func (st *State) AutoLayout() {
	if st == nil {
		return
	}
	g := st.Graph.Peek()
	if g == nil {
		return
	}
	st.pushUndo()
	next := g.Clone()
	for i := range next.Nodes {
		next.Nodes[i].Position = nil
	}
	st.Graph.Set(next)
	st.NodeOffsets.Set(map[string]Point{})
	st.userPannedOrZoomed = false
	fresh := BuildLayout(*next, st.FilterOptions())
	st.FitToLayout(fresh, st.SelectedNodeID.Peek() != "" || st.SelectedEdgeID.Peek() != "")
	st.Bump()
}

// CycleBackground cycles canvas background between Dots, Lines, Cross, and None.
func (st *State) CycleBackground() BackgroundVariant {
	if st == nil {
		return BgDots
	}
	var next BackgroundVariant
	switch st.Background.Peek() {
	case BgDots:
		next = BgLines
	case BgLines:
		next = BgCross
	case BgCross:
		next = BgNone
	default:
		next = BgDots
	}
	st.Background.Set(next)
	return next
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

// ResetNodeOffset clears a single node's transient drag offset.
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
	st.pushUndo()
	st.NodeOffsets.Set(map[string]Point{})
	st.FocusNodeID.Set("")
	st.CategoryFilter.Set("all")
	st.SearchQuery.Set("")
	st.ConnectDraft.Set(nil)
	st.Marquee.Set(nil)
	st.userPannedOrZoomed = false
	if g := st.Graph.Peek(); g != nil {
		defCol := DefaultCollapsedNodes(*g, 2)
		st.CollapsedIDs.Set(defCol)
		fresh := BuildLayout(*g, FilterOptions{
			Category:  "all",
			Collapsed: defCol,
		})
		st.FitToLayout(fresh, st.SelectedNodeID.Peek() != "" || st.SelectedEdgeID.Peek() != "")
	}
	st.Bump()
}

// SetLayoutDirection switches auto-layout orientation (LayoutLR or LayoutTB),
// clears freeform position overrides so the tree reflows cleanly, and re-fits the camera.
func (st *State) SetLayoutDirection(dir LayoutDirection) {
	if st == nil {
		return
	}
	if dir != LayoutTB {
		dir = LayoutLR
	}
	st.LayoutDir.Set(dir)
	st.AutoLayout()
}

// ToggleLayoutDirection switches between Horizontal (LR) and Vertical (TB) auto-layout.
func (st *State) ToggleLayoutDirection() LayoutDirection {
	if st == nil {
		return LayoutLR
	}
	next := LayoutTB
	if st.LayoutDir.Peek() == LayoutTB {
		next = LayoutLR
	}
	st.SetLayoutDirection(next)
	return next
}

// OpenJSONModal exports the current diagram JSON into JSONDraft and opens the modal.
func (st *State) OpenJSONModal() {
	if st == nil {
		return
	}
	raw, err := st.Graph.Peek().ExportJSON()
	if err != nil {
		st.JSONError.Set(err.Error())
		st.JSONDraft.Set("")
	} else {
		st.JSONError.Set("")
		st.JSONDraft.Set(string(raw))
	}
	st.JSONModalOpen.Set(true)
}

// CloseJSONModal closes the JSON Import/Export modal and clears any error message.
func (st *State) CloseJSONModal() {
	if st == nil {
		return
	}
	st.JSONModalOpen.Set(false)
	st.JSONError.Set("")
}

// ApplyJSON parses raw JSON into a Graph, replaces the active diagram with undo support,
// and closes the JSON modal on success.
func (st *State) ApplyJSON(raw string) error {
	if st == nil {
		return nil
	}
	g, err := ImportJSON([]byte(raw))
	if err != nil {
		st.JSONError.Set("Invalid JSON: " + err.Error())
		return err
	}
	st.pushUndo()
	st.Graph.Set(g)
	st.NodeOffsets.Set(map[string]Point{})
	st.ClearSelection()
	st.userPannedOrZoomed = false
	st.JSONError.Set("")
	st.JSONModalOpen.Set(false)
	st.Bump()
	return nil
}

// ComputeSnapGuides checks whether a dragged node's bounding box aligns within threshold
// (in logical world pixels) with any other visible node's edges or centers. It returns
// magnetically snapped (X, Y) coordinates and the active SnapGuide lines to draw.
func ComputeSnapGuides(draggedID string, x, y, w, h float32, nodes []*LayoutNode, offs map[string]Point, threshold float32) (float32, float32, []SnapGuide) {
	if threshold <= 0 {
		threshold = 6
	}
	bestDX := threshold + 1
	bestDY := threshold + 1
	snapX := x
	snapY := y
	var vGuide *SnapGuide
	var hGuide *SnapGuide

	dLeft, dMidX, dRight := x, x+w*0.5, x+w
	dTop, dMidY, dBottom := y, y+h*0.5, y+h

	for _, other := range nodes {
		if other == nil || other.ID == draggedID {
			continue
		}
		o := offs[other.ID]
		ox, oy := other.X+o.DX, other.Y+o.DY
		oLeft, oMidX, oRight := ox, ox+other.W*0.5, ox+other.W
		oTop, oMidY, oBottom := oy, oy+other.H*0.5, oy+other.H

		xPairs := [][3]float32{
			{dLeft, oLeft, 0},
			{dMidX, oMidX, -w * 0.5},
			{dRight, oRight, -w},
			{dLeft, oRight, 0},
			{dRight, oLeft, -w},
		}
		for _, pair := range xPairs {
			diff := float32(math.Abs(float64(pair[0] - pair[1])))
			if diff <= threshold && diff < bestDX {
				bestDX = diff
				snapX = pair[1] + pair[2]
				vGuide = &SnapGuide{
					Horizontal: false,
					Pos:        pair[1],
					Start:      minF(dTop, oTop) - 18,
					End:        maxF(dBottom, oBottom) + 18,
				}
			}
		}

		yPairs := [][3]float32{
			{dTop, oTop, 0},
			{dMidY, oMidY, -h * 0.5},
			{dBottom, oBottom, -h},
			{dTop, oBottom, 0},
			{dBottom, oTop, -h},
		}
		for _, pair := range yPairs {
			diff := float32(math.Abs(float64(pair[0] - pair[1])))
			if diff <= threshold && diff < bestDY {
				bestDY = diff
				snapY = pair[1] + pair[2]
				hGuide = &SnapGuide{
					Horizontal: true,
					Pos:        pair[1],
					Start:      minF(dLeft, oLeft) - 18,
					End:        maxF(dRight, oRight) + 18,
				}
			}
		}
	}

	var guides []SnapGuide
	if vGuide != nil {
		guides = append(guides, *vGuide)
	}
	if hGuide != nil {
		guides = append(guides, *hGuide)
	}
	return snapX, snapY, guides
}
