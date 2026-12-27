// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"math"
	"testing"
)

func TestBuildHostTopologyTreeDefaultSample(t *testing.T) {
	snap := BuildSampleSnapshot()
	defCol := DefaultCollapsedNodes(snap)
	tree := BuildHostTopologyTree(snap, TreeFilterOptions{
		Direction: "all",
		Protocol:  "all",
		Collapsed: defCol,
	})

	if tree.NICCount != 5 {
		t.Fatalf("expected 5 NICs, got %d", tree.NICCount)
	}
	if tree.ActiveConnCnt != 9 {
		t.Fatalf("expected 9 active connections, got %d", tree.ActiveConnCnt)
	}
	if tree.ListenerCount != 5 {
		t.Fatalf("expected 5 listeners, got %d", tree.ListenerCount)
	}
	if tree.CountAll != 14 {
		t.Fatalf("expected CountAll=14, got %d", tree.CountAll)
	}
	if len(tree.Nodes) == 0 || tree.Nodes[0].Kind != NodeKindHost {
		t.Fatalf("expected root host node at index 0, got %+v", tree.Nodes)
	}

	// Default collapse keeps eth0 and eth1 expanded while collapsing wg0, docker0, lo.
	if defCol["nic:eth0"] || defCol["nic:eth1"] {
		t.Fatalf("expected eth0 and eth1 expanded by default, got %+v", defCol)
	}
	if !defCol["nic:wg0"] || !defCol["nic:docker0"] || !defCol["nic:lo"] {
		t.Fatalf("expected secondary NICs collapsed by default, got %+v", defCol)
	}

	// Verify zero vertical overlap among nodes in the same column.
	byLevel := map[int][]*TreeNode{}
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

func TestBuildHostTopologyTreeFiltersAndFocus(t *testing.T) {
	snap := BuildSampleSnapshot()

	// Direction filter: listening only
	listenTree := BuildHostTopologyTree(snap, TreeFilterOptions{
		Direction: "listening",
	})
	for _, n := range listenTree.Nodes {
		if n.Kind == NodeKindGateway || n.Kind == NodeKindPeer {
			t.Fatalf("listening filter should not emit %s node (%s)", n.Kind, n.ID)
		}
	}

	// Focus NIC: eth0 only
	nicTree := BuildHostTopologyTree(snap, TreeFilterOptions{
		FocusNIC: "eth0",
	})
	for _, n := range nicTree.Nodes {
		if n.Kind == NodeKindNIC && n.NICName != "eth0" {
			t.Fatalf("FocusNIC=eth0 emitted unrelated NIC %s", n.NICName)
		}
	}

	// Focus Remote Peer IP: 10.10.0.45 (db-primary on eth1)
	peerTree := BuildHostTopologyTree(snap, TreeFilterOptions{
		FocusRemoteIP: "10.10.0.45",
	})
	foundPeer := false
	for _, n := range peerTree.Nodes {
		if n.Kind == NodeKindPeer {
			if n.PeerIP != "10.10.0.45" {
				t.Fatalf("FocusRemoteIP emitted unexpected peer %s", n.PeerIP)
			}
			foundPeer = true
		}
	}
	if !foundPeer {
		t.Fatal("FocusRemoteIP did not emit target peer 10.10.0.45")
	}

	// Search query: postgres
	searchTree := BuildHostTopologyTree(snap, TreeFilterOptions{
		SearchQuery: "postgres",
	})
	foundPG := false
	for _, n := range searchTree.Nodes {
		if n.PeerIP == "10.10.0.45" {
			foundPG = true
		}
	}
	if !foundPG {
		t.Fatal("SearchQuery=postgres did not match PostgreSQL peer 10.10.0.45")
	}
}

func TestStateCameraFitAndZoomAt(t *testing.T) {
	snap := BuildSampleSnapshot()
	st := NewState()
	st.SetSnapshot(&snap, true)
	st.SetViewport(1100, 680)

	tree := BuildHostTopologyTree(snap, st.FilterOptions())
	st.FitToTree(tree, false)

	pct := st.ZoomPercent.Peek()
	if pct < 40 || pct > 105 {
		t.Fatalf("expected fitted zoom in [40,105], got %d", pct)
	}

	// Cursor-anchored ZoomAt must preserve world coordinate under (cx, cy).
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

	// ToggleCollapse should flip collapse state and bump revision.
	rev0 := st.Revision.Peek()
	st.ToggleCollapse("nic:eth0")
	if !st.CollapsedIDs.Peek()["nic:eth0"] {
		t.Fatal("expected nic:eth0 to be collapsed after ToggleCollapse")
	}
	if st.Revision.Peek() <= rev0 {
		t.Fatal("expected Revision to increment on ToggleCollapse")
	}
}

func TestAbbreviateEdgeLabel(t *testing.T) {
	if got := AbbreviateEdgeLabel("PostgreSQL :5432"); got != "PG :5432" {
		t.Fatalf("expected PG :5432, got %q", got)
	}
	if got := AbbreviateEdgeLabel("WireGuard :51820"); got != "WG :51820" {
		t.Fatalf("expected WG :51820, got %q", got)
	}
	if got := AbbreviateEdgeLabel("HTTPS :443"); got != "HTTPS :443" {
		t.Fatalf("expected HTTPS :443, got %q", got)
	}
}
