// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"math"
	"testing"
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

	// Category filter: listener only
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

	// Focus isolation: zone:public only
	focusTree := BuildLayout(g, FilterOptions{FocusNodeID: "zone:public"})
	for _, n := range focusTree.Nodes {
		if n.ID == "zone:internal" {
			t.Fatal("FocusNodeID=zone:public should exclude sibling zone:internal")
		}
	}

	// Search query: billing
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

	rev0 := st.Revision.Peek()
	st.ToggleCollapse("zone:public")
	if !st.CollapsedIDs.Peek()["zone:public"] {
		t.Fatal("expected zone:public to be collapsed after ToggleCollapse")
	}
	if st.Revision.Peek() <= rev0 {
		t.Fatal("expected Revision to increment on ToggleCollapse")
	}
}
