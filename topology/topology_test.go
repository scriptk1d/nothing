// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package topology

import "testing"

func sampleGraph() Graph {
	return Graph{
		Nodes: []Node{
			{ID: "local", Column: 0, Domain: "core", Title: "Local Host", Address: "127.0.0.1", Status: StatusOnline},
			{ID: "wg-hub", Column: 1, Domain: "mesh", Title: "WG Hub", Address: "10.8.0.1", Status: StatusOnline},
			{ID: "bastion", Column: 2, Domain: "bastion", Title: "SSH Bastion", Address: "203.0.113.10:22", Status: StatusOnline},
			{ID: "db-prod", Column: 3, Domain: "mesh", Title: "Postgres Prod", Address: "10.8.0.20:5432", Status: StatusIdle},
		},
		Edges: []Edge{
			{ID: "e1", FromID: "local", ToID: "wg-hub", Label: "WireGuard", Active: true, Domain: "mesh"},
			{ID: "e2", FromID: "wg-hub", ToID: "db-prod", Label: "TCP/5432", Active: true, Domain: "mesh"},
			{ID: "e3", FromID: "local", ToID: "bastion", Label: "SSH", Active: false, Domain: "bastion"},
		},
	}
}

func TestLayoutAndFilterGraph(t *testing.T) {
	src := sampleGraph()
	all := FilterGraph(src, "all", "", "local", DefaultLayoutOptions())
	if len(all.Nodes) != 4 || len(all.Edges) != 3 {
		t.Fatalf("expected 4 nodes and 3 edges, got %d/%d", len(all.Nodes), len(all.Edges))
	}
	if all.CanvasW <= 0 || all.CanvasH <= 0 {
		t.Fatalf("expected positive canvas size, got %vx%v", all.CanvasW, all.CanvasH)
	}

	mesh := FilterGraph(src, "mesh", "", "local", DefaultLayoutOptions())
	if len(mesh.Nodes) != 3 || len(mesh.Edges) != 2 {
		t.Fatalf("expected 3 nodes and 2 edges in mesh scope, got %d/%d", len(mesh.Nodes), len(mesh.Edges))
	}

	searched := FilterGraph(src, "all", "postgres", "local", DefaultLayoutOptions())
	if len(searched.Nodes) != 2 {
		t.Fatalf("expected root + postgres match (2 nodes), got %d", len(searched.Nodes))
	}
}

func TestCanvasCameraFitAndZoomAt(t *testing.T) {
	g := FilterGraph(sampleGraph(), "all", "", "local", DefaultLayoutOptions())
	st := NewState()
	st.SetViewport(1000, 600)
	st.FitToGraph(g, false)

	z := st.ZoomPercent.Peek()
	if z < MinCanvasZoomPct || z > 110 {
		t.Fatalf("unexpected FitToGraph zoom %d", z)
	}

	anchorX, anchorY := float32(420), float32(280)
	oldScale := float32(st.ZoomPercent.Peek()) / 100.0
	gxBefore := (anchorX - st.PanX.Peek()) / oldScale
	gyBefore := (anchorY - st.PanY.Peek()) / oldScale

	st.ZoomAt(20, anchorX, anchorY)

	newScale := float32(st.ZoomPercent.Peek()) / 100.0
	gxAfter := (anchorX - st.PanX.Peek()) / newScale
	gyAfter := (anchorY - st.PanY.Peek()) / newScale

	if absF32(gxBefore-gxAfter) > 0.01 || absF32(gyBefore-gyAfter) > 0.01 {
		t.Fatalf("ZoomAt drifted anchor point: before=(%v,%v) after=(%v,%v)", gxBefore, gyBefore, gxAfter, gyAfter)
	}
}
