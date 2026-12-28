// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestBuildLayoutDefaultSampleAndZeroOverlap(t *testing.T) {
	g := BuildSampleGraph()
	defCol := DefaultCollapsedNodes(g, 2)
	tree := BuildLayout(g, FilterOptions{
		Category:  "all",
		Collapsed: defCol,
	})

	if len(tree.Nodes) == 0 || tree.Nodes[0].ID != "hub:root" {
		t.Fatalf("expected hub:root at index 0, got %+v", tree.Nodes)
	}
	if defCol["zone:public"] || defCol["zone:internal"] {
		t.Fatalf("expected first 2 tier-1 branches expanded, got %+v", defCol)
	}
	if !defCol["zone:tunnel"] || !defCol["zone:containers"] || !defCol["zone:local"] {
		t.Fatalf("expected remaining tier-1 branches collapsed, got %+v", defCol)
	}

	// Verify zero vertical overlap among nodes in the same column.
	byLevel := map[int][]*LayoutNode{}
	for _, n := range tree.Nodes {
		byLevel[n.Level] = append(byLevel[n.Level], n)
	}
	for lvl, nodes := range byLevel {
		for i := 0; i < len(nodes); i++ {
			for j := i + 1; j < len(nodes); j++ {
				a, b := nodes[i], nodes[j]
				if a.Y < b.Y+b.H && b.Y < a.Y+a.H {
					t.Fatalf("overlap at level %d between %s [%.1f..%.1f] and %s [%.1f..%.1f]",
						lvl, a.ID, a.Y, a.Y+a.H, b.ID, b.Y, b.Y+b.H)
				}
			}
		}
	}
}

func TestBuildLayoutCategorySearchAndFocus(t *testing.T) {
	g := BuildSampleGraph()

	listenTree := BuildLayout(g, FilterOptions{Category: "listener"})
	foundEP := false
	for _, n := range listenTree.Nodes {
		if n.ID == "ep:https" {
			foundEP = true
		}
		if n.ID == "peer:partner" {
			t.Fatal("listener category filter should exclude egress peer:partner")
		}
	}
	if !foundEP {
		t.Fatal("expected ep:https in listener category filter")
	}

	focusTree := BuildLayout(g, FilterOptions{FocusNodeID: "zone:public"})
	for _, n := range focusTree.Nodes {
		if n.ID == "zone:internal" {
			t.Fatal("FocusNodeID=zone:public should exclude sibling zone:internal")
		}
	}

	searchTree := BuildLayout(g, FilterOptions{SearchQuery: "billing"})
	foundBilling := false
	for _, n := range searchTree.Nodes {
		if n.ID == "peer:billing" {
			foundBilling = true
		}
	}
	if !foundBilling {
		t.Fatal("SearchQuery=billing did not match peer:billing")
	}
}

func TestStateCameraFitAndZoomAt(t *testing.T) {
	g := BuildSampleGraph()
	st := NewState()
	st.SetGraph(&g, true)
	st.SetViewport(1100, 680)

	tree := BuildLayout(g, st.FilterOptions())
	st.FitToLayout(tree, false)

	pct := st.ZoomPercent.Peek()
	if pct < 40 || pct > 105 {
		t.Fatalf("expected fitted zoom in [40,105], got %d", pct)
	}

	cx, cy := float32(520), float32(310)
	s0 := float32(st.ZoomPercent.Peek()) / 100.0
	wx0 := (cx - st.PanX.Peek()) / s0
	wy0 := (cy - st.PanY.Peek()) / s0

	st.ZoomAt(20, cx, cy)
	s1 := float32(st.ZoomPercent.Peek()) / 100.0
	wx1 := (cx - st.PanX.Peek()) / s1
	wy1 := (cy - st.PanY.Peek()) / s1

	if math.Abs(float64(wx1-wx0)) > 0.5 || math.Abs(float64(wy1-wy0)) > 0.5 {
		t.Fatalf("ZoomAt drifted anchor point: before=(%.2f,%.2f) after=(%.2f,%.2f)", wx0, wy0, wx1, wy1)
	}

	// Verify ScreenToWorld <-> WorldToScreen round-trip.
	sx, sy := st.WorldToScreen(wx1, wy1)
	if math.Abs(float64(sx-cx)) > 0.5 || math.Abs(float64(sy-cy)) > 0.5 {
		t.Fatalf("WorldToScreen mismatch: got (%.2f,%.2f) want (%.2f,%.2f)", sx, sy, cx, cy)
	}

	rev0 := st.Revision.Peek()
	st.ToggleCollapse("zone:public")
	if !st.CollapsedIDs.Peek()["zone:public"] {
		t.Fatal("expected zone:public to be collapsed after ToggleCollapse")
	}
	if st.Revision.Peek() <= rev0 {
		t.Fatal("expected Revision to increment on ToggleCollapse")
	}
}

func TestReactFlowEditorCRUDUndoRedoAndJSON(t *testing.T) {
	st := NewState()
	st.GridSize = 20
	st.SnapToGrid.Set(true)

	// Start from an empty diagram and add two freeform nodes with grid snapping.
	tpls := DefaultNodeTemplates()
	idA := st.AddNodeAt(tpls[0], 113, 87)  // snaps to 120, 80
	idB := st.AddNodeAt(tpls[1], 407, 163) // snaps to 400, 160
	if idA == "" || idB == "" || idA == idB {
		t.Fatalf("expected distinct node IDs, got %q and %q", idA, idB)
	}

	tree := BuildLayout(*st.Graph.Peek(), st.FilterOptions())
	if len(tree.Nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(tree.Nodes))
	}
	if tree.Nodes[0].X != 120 || tree.Nodes[0].Y != 80 {
		t.Fatalf("expected snapped position (120,80), got (%.1f,%.1f)", tree.Nodes[0].X, tree.Nodes[0].Y)
	}

	// Connect A -> B and verify duplicate/self-loop rejection.
	edgeID, ok := st.AddEdge(Edge{FromID: idA, ToID: idB, Label: "gRPC", Accent: ToneCyan, Type: EdgeSmoothStep})
	if !ok || edgeID == "" {
		t.Fatal("expected AddEdge A->B to succeed")
	}
	if _, dup := st.AddEdge(Edge{FromID: idA, ToID: idB}); dup {
		t.Fatal("expected duplicate edge A->B to be rejected")
	}
	if _, self := st.AddEdge(Edge{FromID: idA, ToID: idA}); self {
		t.Fatal("expected self-loop A->A to be rejected")
	}

	// Update edge label & reverse direction.
	if !st.UpdateEdge(edgeID, func(e *Edge) { e.Label = "HTTP/2"; e.Dashed = true }) {
		t.Fatal("expected UpdateEdge to succeed")
	}
	if !st.ReverseEdge(edgeID) {
		t.Fatal("expected ReverseEdge to succeed")
	}
	g := st.Graph.Peek()
	if g.Edges[0].FromID != idB || g.Edges[0].ToID != idA || g.Edges[0].Label != "HTTP/2" {
		t.Fatalf("unexpected reversed edge: %+v", g.Edges[0])
	}

	// Duplicate node B and commit a freeform drag move.
	idC := st.DuplicateNode(idB)
	if idC == "" {
		t.Fatal("expected DuplicateNode to return new ID")
	}
	st.CommitNodeMove(idC, 651, 229) // snaps to 660, 220
	tree = BuildLayout(*st.Graph.Peek(), st.FilterOptions())
	var nodeC *LayoutNode
	for _, n := range tree.Nodes {
		if n.ID == idC {
			nodeC = n
		}
	}
	if nodeC == nil || nodeC.X != 660 || nodeC.Y != 220 {
		t.Fatalf("expected moved nodeC at (660,220), got %+v", nodeC)
	}

	// JSON Export & Import round-trip.
	raw, err := st.Graph.Peek().ExportJSON()
	if err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}
	imported, err := ImportJSON(raw)
	if err != nil {
		t.Fatalf("ImportJSON failed: %v", err)
	}
	if len(imported.Nodes) != 3 || len(imported.Edges) != 1 {
		t.Fatalf("JSON round-trip mismatch: nodes=%d edges=%d", len(imported.Nodes), len(imported.Edges))
	}

	// Delete node A -> removes node A and its incident edge.
	if !st.DeleteNode(idA) {
		t.Fatal("expected DeleteNode to succeed")
	}
	if len(st.Graph.Peek().Nodes) != 2 || len(st.Graph.Peek().Edges) != 0 {
		t.Fatalf("expected 2 nodes and 0 edges after deleting A, got %d nodes %d edges",
			len(st.Graph.Peek().Nodes), len(st.Graph.Peek().Edges))
	}

	// Undo restores node A and its edge; Redo deletes it again.
	if !st.CanUndo() || !st.Undo() {
		t.Fatal("expected Undo to succeed")
	}
	if len(st.Graph.Peek().Nodes) != 3 || len(st.Graph.Peek().Edges) != 1 {
		t.Fatalf("expected Undo to restore 3 nodes and 1 edge, got %d nodes %d edges",
			len(st.Graph.Peek().Nodes), len(st.Graph.Peek().Edges))
	}
	if !st.CanRedo() || !st.Redo() {
		t.Fatal("expected Redo to succeed")
	}
	if len(st.Graph.Peek().Nodes) != 2 {
		t.Fatalf("expected Redo to re-delete node A, got %d nodes", len(st.Graph.Peek().Nodes))
	}

	// Background cycling covers all 4 ReactFlow variants.
	if st.CycleBackground() != BgLines || st.CycleBackground() != BgCross || st.CycleBackground() != BgNone || st.CycleBackground() != BgDots {
		t.Fatal("unexpected CycleBackground sequence")
	}
}

func TestMultiSelectAlignGroupDragClearAndKeyboardShortcuts(t *testing.T) {
	st := NewState()
	st.SetViewport(1200, 720)
	st.SnapToGrid.Set(false)

	tpls := DefaultNodeTemplates()
	// Verify Group template and SmoothStep edge type are registered.
	hasGroup := false
	for _, tpl := range tpls {
		if tpl.Variant == VariantGroup {
			hasGroup = true
		}
	}
	if !hasGroup {
		t.Fatal("expected VariantGroup preset in DefaultNodeTemplates")
	}
	hasSmooth := false
	for _, et := range AllEdgeTypes() {
		if et == EdgeSmoothStep {
			hasSmooth = true
		}
	}
	if !hasSmooth {
		t.Fatal("expected EdgeSmoothStep in AllEdgeTypes")
	}

	id1 := st.AddNodeAt(tpls[0], 100, 100)
	id2 := st.AddNodeAt(tpls[1], 320, 240)
	id3 := st.AddNodeAt(tpls[2], 640, 180)
	st.AddEdge(Edge{FromID: id1, ToID: id2, Type: EdgeSmoothStep})

	// Multi-select via ToggleSelectNode and SelectNodes.
	st.SelectNodes([]string{id1, id2})
	st.ToggleSelectNode(id3)
	if len(st.SelectedNodeList()) != 3 {
		t.Fatalf("expected 3 selected nodes, got %d", len(st.SelectedNodeList()))
	}

	// Group drag commit as a single atomic undo step.
	st.CommitNodesMove(map[string]NodePosition{
		id1: {X: 150, Y: 120},
		id2: {X: 370, Y: 260},
		id3: {X: 690, Y: 200},
	})
	g := st.Graph.Peek()
	if g.Nodes[0].Position.X != 150 || g.Nodes[1].Position.X != 370 || g.Nodes[2].Position.X != 690 {
		t.Fatalf("unexpected group move coordinates: %+v", g.Nodes)
	}
	st.Undo()
	if st.Graph.Peek().Nodes[0].Position.X != 100 || st.Graph.Peek().Nodes[2].Position.X != 640 {
		t.Fatal("expected single Undo to revert entire group drag")
	}
	st.Redo()

	// Align Top puts all selected nodes at minY (120).
	if !st.AlignSelected("top") {
		t.Fatal("expected AlignSelected(top) to succeed")
	}
	for _, n := range st.Graph.Peek().Nodes {
		if n.Position == nil || n.Position.Y != 120 {
			t.Fatalf("expected aligned Y=120 for %s, got %+v", n.ID, n.Position)
		}
	}

	// Distribute horizontally evenly spaces middle node between 150 and 690 -> 420.
	if !st.AlignSelected("distribute-x") {
		t.Fatal("expected AlignSelected(distribute-x) to succeed")
	}
	if math.Abs(float64(st.Graph.Peek().Nodes[1].Position.X-420)) > 0.5 {
		t.Fatalf("expected distributed middle X=420, got %.1f", st.Graph.Peek().Nodes[1].Position.X)
	}

	// Batch accent update.
	if st.UpdateSelectedNodes(func(n *Node) { n.Accent = ToneViolet }) != 3 {
		t.Fatal("expected UpdateSelectedNodes to update 3 nodes")
	}
	for _, n := range st.Graph.Peek().Nodes {
		if n.Accent != ToneViolet {
			t.Fatalf("expected ToneViolet for %s, got %s", n.ID, n.Accent)
		}
	}

	// Keyboard shortcuts via HandleKey.
	tree := BuildLayout(*st.Graph.Peek(), st.FilterOptions())

	// Ctrl+D duplicates all 3 selected nodes (and preserves internal edge).
	if !st.HandleKey(ui.KeyEvent{Key: ui.KeyD, Mods: ui.Ctrl}, tree, true) {
		t.Fatal("expected Ctrl+D to be handled")
	}
	if len(st.Graph.Peek().Nodes) != 6 || len(st.Graph.Peek().Edges) != 2 {
		t.Fatalf("expected 6 nodes and 2 edges after Ctrl+D, got %d nodes %d edges",
			len(st.Graph.Peek().Nodes), len(st.Graph.Peek().Edges))
	}

	// Delete removes the 3 newly duplicated selected nodes.
	if !st.HandleKey(ui.KeyEvent{Key: ui.KeyDelete}, tree, true) {
		t.Fatal("expected Delete to be handled")
	}
	if len(st.Graph.Peek().Nodes) != 3 {
		t.Fatalf("expected 3 nodes after Delete, got %d", len(st.Graph.Peek().Nodes))
	}

	// Ctrl+A selects all 3 remaining nodes; Escape clears selection.
	if !st.HandleKey(ui.KeyEvent{Key: ui.KeyA, Mods: ui.Ctrl}, tree, true) {
		t.Fatal("expected Ctrl+A to be handled")
	}
	if len(st.SelectedNodeList()) != 3 {
		t.Fatalf("expected 3 selected after Ctrl+A, got %d", len(st.SelectedNodeList()))
	}
	if !st.HandleKey(ui.KeyEvent{Key: ui.KeyEscape}, tree, true) {
		t.Fatal("expected Escape to be handled")
	}
	if len(st.SelectedNodeList()) != 0 {
		t.Fatalf("expected 0 selected after Escape, got %d", len(st.SelectedNodeList()))
	}

	// ClearGraph empties canvas and Undo restores it.
	st.ClearGraph()
	if len(st.Graph.Peek().Nodes) != 0 || len(st.Graph.Peek().Edges) != 0 {
		t.Fatal("expected empty graph after ClearGraph")
	}
	if !st.HandleKey(ui.KeyEvent{Key: ui.KeyZ, Mods: ui.Ctrl}, tree, true) {
		t.Fatal("expected Ctrl+Z to undo ClearGraph")
	}
	if len(st.Graph.Peek().Nodes) != 3 {
		t.Fatalf("expected 3 nodes restored after Ctrl+Z, got %d", len(st.Graph.Peek().Nodes))
	}
}

func TestVerticalLayoutSnapGuidesPortsAndJSONModal(t *testing.T) {
	g := BuildSampleGraph()
	st := NewState()
	st.SetGraph(&g, true)

	// Toggle to vertical (Top-to-Bottom) layout and verify zero horizontal overlap per row.
	if st.ToggleLayoutDirection() != LayoutTB {
		t.Fatal("expected ToggleLayoutDirection to switch to LayoutTB")
	}
	tbTree := BuildLayout(*st.Graph.Peek(), st.FilterOptions())
	if tbTree.Direction != LayoutTB {
		t.Fatalf("expected LayoutTB direction, got %q", tbTree.Direction)
	}
	byLevel := map[int][]*LayoutNode{}
	for _, n := range tbTree.Nodes {
		byLevel[n.Level] = append(byLevel[n.Level], n)
	}
	for lvl, nodes := range byLevel {
		for i := 0; i < len(nodes); i++ {
			for j := i + 1; j < len(nodes); j++ {
				a, b := nodes[i], nodes[j]
				if a.X < b.X+b.W && b.X < a.X+a.W {
					t.Fatalf("TB horizontal overlap at level %d between %s [%.1f..%.1f] and %s [%.1f..%.1f]",
						lvl, a.ID, a.X, a.X+a.W, b.ID, b.X, b.X+b.W)
				}
			}
		}
	}

	// Verify resolveEdgeSides defaults and explicit overrides.
	if sSide, dSide := resolveEdgeSides(Edge{}, LayoutLR); sSide != PortRight || dSide != PortLeft {
		t.Fatalf("unexpected LR default sides: %q -> %q", sSide, dSide)
	}
	if sSide, dSide := resolveEdgeSides(Edge{}, LayoutTB); sSide != PortBottom || dSide != PortTop {
		t.Fatalf("unexpected TB default sides: %q -> %q", sSide, dSide)
	}
	if sSide, dSide := resolveEdgeSides(Edge{SourceSide: PortTop, TargetSide: PortRight}, LayoutLR); sSide != PortTop || dSide != PortRight {
		t.Fatalf("unexpected explicit port sides: %q -> %q", sSide, dSide)
	}

	// Verify ComputeSnapGuides snaps within 6px threshold and returns guide lines.
	nodes := []*LayoutNode{
		{Node: Node{ID: "a"}, X: 100, Y: 200, W: 200, H: 60},
		{Node: Node{ID: "b"}, X: 104, Y: 320, W: 200, H: 60},
	}
	sx, sy, guides := ComputeSnapGuides("b", 104, 320, 200, 60, nodes, map[string]Point{}, 6)
	if sx != 100 || sy != 320 || len(guides) != 1 || guides[0].Horizontal {
		t.Fatalf("expected vertical snap to X=100, got (%.1f, %.1f) guides=%+v", sx, sy, guides)
	}

	// Verify JSON modal export, invalid JSON error handling, and valid JSON apply + undo.
	st.OpenJSONModal()
	if !st.JSONModalOpen.Peek() || st.JSONDraft.Peek() == "" {
		t.Fatal("expected OpenJSONModal to populate JSONDraft and open modal")
	}
	if err := st.ApplyJSON("{bad json"); err == nil || st.JSONError.Peek() == "" || !st.JSONModalOpen.Peek() {
		t.Fatal("expected invalid JSON to set JSONError and keep modal open")
	}
	validJSON := `{"title":"Imported","nodes":[{"id":"n1","title":"Alpha"},{"id":"n2","title":"Beta","parent_id":"n1"}],"edges":[{"id":"e1","from_id":"n1","to_id":"n2","source_side":"bottom","target_side":"top"}]}`
	if err := st.ApplyJSON(validJSON); err != nil {
		t.Fatalf("expected valid ApplyJSON to succeed: %v", err)
	}
	if st.JSONModalOpen.Peek() || len(st.Graph.Peek().Nodes) != 2 {
		t.Fatalf("expected modal closed and 2 imported nodes, got open=%v nodes=%d", st.JSONModalOpen.Peek(), len(st.Graph.Peek().Nodes))
	}
	if !st.Undo() || len(st.Graph.Peek().Nodes) != len(g.Nodes) {
		t.Fatal("expected Undo to restore original graph after ApplyJSON")
	}
}

func TestSugiyamaEdgeOnlyDAGAndInteractivePointerOperations(t *testing.T) {
	// 1. Verify pure ReactFlow edge-linked DAG (zero ParentID) + cycle safety lays out into distinct columns.
	dag := Graph{
		Nodes: []Node{
			{ID: "ingest", Title: "Ingest API"},
			{ID: "worker-a", Title: "Worker A"},
			{ID: "worker-b", Title: "Worker B"},
			{ID: "sink", Title: "Analytics Sink"},
		},
		Edges: []Edge{
			{ID: "e1", FromID: "ingest", ToID: "worker-a"},
			{ID: "e2", FromID: "ingest", ToID: "worker-b"},
			{ID: "e3", FromID: "worker-a", ToID: "sink"},
			{ID: "e4", FromID: "worker-b", ToID: "sink"},
			{ID: "e-cycle", FromID: "sink", ToID: "ingest"}, // back-edge cycle must not break ranking
		},
	}
	dagLayout := BuildLayout(dag, FilterOptions{Direction: LayoutLR})
	if len(dagLayout.Nodes) != 4 {
		t.Fatalf("expected 4 nodes in DAG layout, got %d", len(dagLayout.Nodes))
	}
	posByID := map[string]*LayoutNode{}
	for _, ln := range dagLayout.Nodes {
		posByID[ln.ID] = ln
	}
	if !(posByID["ingest"].X < posByID["worker-a"].X && posByID["worker-a"].X < posByID["sink"].X) {
		t.Fatalf("expected layered X progression ingest(%.1f) < worker-a(%.1f) < sink(%.1f)",
			posByID["ingest"].X, posByID["worker-a"].X, posByID["sink"].X)
	}
	if posByID["worker-a"].X != posByID["worker-b"].X {
		t.Fatalf("expected worker-a and worker-b in same rank column, got %.1f vs %.1f",
			posByID["worker-a"].X, posByID["worker-b"].X)
	}

	// 2. Verify BuildSampleGraph eliminates 200px vertical voids and achieves crisp fitted zoom (>= 75%).
	sample := BuildSampleGraph()
	st := NewState()
	st.SetGraph(&sample, true)
	st.SetViewport(1062, 662)
	sampleTree := BuildLayout(sample, st.FilterOptions())
	if sampleTree.CanvasH > 640 {
		t.Fatalf("expected compact CanvasH <= 640 without vertical voids, got %.1f", sampleTree.CanvasH)
	}
	st.FitToLayout(sampleTree, false)
	if st.ZoomPercent.Peek() < 75 {
		t.Fatalf("expected crisp fitted zoom >= 75%% on 1062x662 canvas, got %d%%", st.ZoomPercent.Peek())
	}

	// 3. Real GUI pointer verification via ui.NewTester: node drag, collapse click, and port-to-node connect.
	st.SnapToGrid.Set(false)
	cfg := DefaultConfig()
	cfg.Editable = true
	tester := ui.NewTester(func() {
		Render(st, cfg)
	}, 1200, 760)
	defer tester.Close()

	nodeRect, ok := tester.Find("topo-node:zone:public")
	if !ok {
		t.Fatal("failed to locate topo-node:zone:public in rendered UI")
	}
	startPt := ui.Point{X: nodeRect.X + nodeRect.W*0.5, Y: nodeRect.Y + nodeRect.H*0.4}
	tester.Press(startPt, 0)
	tester.MoveTo(ui.Point{X: startPt.X + 40, Y: startPt.Y + 30})
	tester.MoveTo(ui.Point{X: startPt.X + 80, Y: startPt.Y + 50})
	tester.Release(ui.Point{X: startPt.X + 80, Y: startPt.Y + 50})

	movedPos := (*NodePosition)(nil)
	for _, n := range st.Graph.Peek().Nodes {
		if n.ID == "zone:public" {
			movedPos = n.Position
			break
		}
	}
	if movedPos == nil {
		t.Fatal("expected dragging topo-node:zone:public to commit freeform NodePosition")
	}

	// Expand collapsed +2 node via real click on its collapse pill.
	if !st.CollapsedIDs.Peek()["zone:tunnel"] {
		t.Fatal("expected zone:tunnel to start collapsed")
	}
	collapseRect, ok := tester.Find("topo-collapse:zone:tunnel")
	if !ok {
		t.Fatal("failed to locate topo-collapse:zone:tunnel")
	}
	tester.ClickAt(ui.Point{X: collapseRect.X + collapseRect.W*0.5, Y: collapseRect.Y + collapseRect.H*0.5})
	if st.CollapsedIDs.Peek()["zone:tunnel"] {
		t.Fatal("expected clicking topo-collapse:zone:tunnel to expand subtree")
	}

	// Drag right source handle of peer:dns onto peer:client to create a new edge interactively.
	edgesBefore := len(st.Graph.Peek().Edges)
	portRect, ok := tester.Find("topo-port-out:peer:dns")
	if !ok {
		t.Fatal("failed to locate topo-port-out:peer:dns")
	}
	targetRect, ok := tester.Find("topo-node:peer:client")
	if !ok {
		t.Fatal("failed to locate topo-node:peer:client")
	}
	pFrom := ui.Point{X: portRect.X + portRect.W*0.5, Y: portRect.Y + portRect.H*0.5}
	pTo := ui.Point{X: targetRect.X + targetRect.W*0.5, Y: targetRect.Y + targetRect.H*0.5}
	tester.Press(pFrom, 0)
	tester.MoveTo(ui.Point{X: (pFrom.X + pTo.X) * 0.5, Y: (pFrom.Y + pTo.Y) * 0.5})
	tester.MoveTo(pTo)
	tester.Release(pTo)

	if len(st.Graph.Peek().Edges) != edgesBefore+1 {
		t.Fatalf("expected interactive port drag to add 1 edge (before=%d, after=%d)",
			edgesBefore, len(st.Graph.Peek().Edges))
	}
}

func TestExportSVGGroupAutoFrameAndArrowKeyNudge(t *testing.T) {
	g := Graph{
		Nodes: []Node{
			{ID: "grp", Title: "Zone Frame", Variant: VariantGroup, Accent: ToneBlue},
			{ID: "n1", ParentID: "grp", Title: "Alpha", Position: &NodePosition{X: 120, Y: 100}},
			{ID: "n2", ParentID: "grp", Title: "Beta", Position: &NodePosition{X: 120, Y: 200}},
		},
		Edges: []Edge{{ID: "e1", FromID: "n1", ToID: "n2", Label: "gRPC"}},
	}
	tree := BuildLayout(g, FilterOptions{})
	var grpNode *LayoutNode
	for _, n := range tree.Nodes {
		if n.ID == "grp" {
			grpNode = n
		}
	}
	if grpNode == nil || grpNode.X > 110 || grpNode.H < 170 {
		t.Fatalf("expected VariantGroup auto-framed around n1 and n2, got %+v", grpNode)
	}

	st := NewState()
	st.SetGraph(&g, false)
	st.SelectNode("n1")
	if !st.HandleKey(ui.KeyEvent{Key: ui.KeyRight, Mods: ui.Shift}, tree, true) {
		t.Fatal("expected Shift+Right arrow key to nudge selected node")
	}
	for _, n := range st.Graph.Peek().Nodes {
		if n.ID == "n1" && (n.Position == nil || n.Position.X != 140) {
			t.Fatalf("expected n1 nudged to X=140, got %+v", n.Position)
		}
	}

	svg := st.ExportSVG(true)
	if len(svg) < 200 || svg[:4] != "<svg" {
		t.Fatalf("expected valid <svg> output, got %d bytes", len(svg))
	}
}

func TestCollapseButtonCenteredOnOutgoingBorderAcrossZoomLevels(t *testing.T) {
	g := BuildSampleGraph()
	st := NewState()
	st.SetGraph(&g, true)
	cfg := DefaultConfig()

	tester := ui.NewTester(func() {
		Render(st, cfg)
	}, 1280, 800)
	defer tester.Close()

	checkLR := func(zoom int) {
		st.ZoomPercent.Set(zoom)
		tester.Frame()
		for _, id := range []string{"hub:root", "zone:public", "zone:tunnel", "router:wan", "router:lan-gw"} {
			nRect, okN := tester.Find("topo-node:" + id)
			cRect, okC := tester.Find("topo-collapse:" + id)
			if !okN || !okC {
				t.Fatalf("zoom=%d%%: missing node(%v) or collapse(%v) for %s", zoom, okN, okC, id)
			}
			wantCX := nRect.X + nRect.W
			wantCY := nRect.Y + nRect.H*0.5
			gotCX := cRect.X + cRect.W*0.5
			gotCY := cRect.Y + cRect.H*0.5
			if math.Abs(float64(gotCX-wantCX)) > 2.0 || math.Abs(float64(gotCY-wantCY)) > 1.5 {
				t.Fatalf("LR zoom=%d%% %s collapse button offset: got center=(%.2f,%.2f), want right-border midpoint=(%.2f,%.2f)",
					zoom, id, gotCX, gotCY, wantCX, wantCY)
			}
		}
	}

	for _, z := range []int{59, 81, 100, 125} {
		checkLR(z)
	}

	// Switch to Top-to-Bottom (LayoutTB) and verify bottom-border midpoint alignment.
	st.ToggleLayoutDirection()
	st.ZoomPercent.Set(85)
	tester.Frame()
	for _, id := range []string{"hub:root", "zone:public", "zone:tunnel", "router:lan-gw"} {
		nRect, okN := tester.Find("topo-node:" + id)
		cRect, okC := tester.Find("topo-collapse:" + id)
		if !okN || !okC {
			t.Fatalf("TB: missing node(%v) or collapse(%v) for %s", okN, okC, id)
		}
		wantCX := nRect.X + nRect.W*0.5
		wantCY := nRect.Y + nRect.H
		gotCX := cRect.X + cRect.W*0.5
		gotCY := cRect.Y + cRect.H*0.5
		if math.Abs(float64(gotCX-wantCX)) > 1.5 || math.Abs(float64(gotCY-wantCY)) > 2.0 {
			t.Fatalf("TB %s collapse button offset: got center=(%.2f,%.2f), want bottom-border midpoint=(%.2f,%.2f)",
				id, gotCX, gotCY, wantCX, wantCY)
		}
	}
}
