// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import "testing"

func TestManagerOpenFocusShadeMaximizeClose(t *testing.T) {
	m := NewManager()
	w1 := m.Open(SubWindowSpec{ID: "metrics", Title: "Live Metrics"})
	w2 := m.Open(SubWindowSpec{ID: "logs", Title: "System Logs"})

	if w1 == nil || w2 == nil {
		t.Fatal("expected non-nil sub-windows")
	}
	if m.Active.Peek() != "logs" {
		t.Fatalf("expected active=logs, got %q", m.Active.Peek())
	}

	m.BringToFront("metrics")
	z := m.ZOrder.Peek()
	if len(z) != 2 || z[1] != "metrics" {
		t.Fatalf("expected metrics at top of z-order, got %v", z)
	}

	m.ToggleShade("metrics")
	if !w1.Shaded.Peek() {
		t.Fatal("expected metrics to be shaded")
	}

	m.ToggleMaximize("metrics")
	if !w1.Maximized.Peek() || w1.Shaded.Peek() {
		t.Fatal("expected ToggleMaximize to maximize and unshade")
	}

	m.Close("metrics")
	if m.Find("metrics") != nil {
		t.Fatal("expected metrics to be removed after Close")
	}
	if m.Active.Peek() != "logs" {
		t.Fatalf("expected active to fall back to logs, got %q", m.Active.Peek())
	}
}

func TestComputeResizedRectAllEightDirections(t *testing.T) {
	const (
		origX, origY float32 = 100, 80
		origW, origH float32 = 400, 300
		minW, minH   float32 = 200, 150
	)

	tests := []struct {
		name           string
		dir            ResizeDir
		dx, dy         float32
		wx, wy, ww, wh float32
	}{
		{"EastGrow", ResizeE, 50, 20, 100, 80, 450, 300},
		{"EastClampMin", ResizeE, -300, 0, 100, 80, 200, 300},
		{"WestGrow", ResizeW, -40, 0, 60, 80, 440, 300},
		{"WestShrinkClampAnchorRight", ResizeW, 280, 0, 300, 80, 200, 300},
		{"SouthGrow", ResizeS, 0, 60, 100, 80, 400, 360},
		{"SouthClampMin", ResizeS, 0, -250, 100, 80, 400, 150},
		{"NorthGrow", ResizeN, 0, -30, 100, 50, 400, 330},
		{"NorthShrinkClampAnchorBottom", ResizeN, 220, 220, 100, 230, 400, 150},
		{"NorthWest", ResizeNW, -20, -10, 80, 70, 420, 310},
		{"NorthEast", ResizeNE, 30, -20, 100, 60, 430, 320},
		{"SouthWest", ResizeSW, -25, 45, 75, 80, 425, 345},
		{"SouthEast", ResizeSE, 60, 40, 100, 80, 460, 340},
		{"WestClampHostLeftZero", ResizeW, -180, 0, 0, 80, 500, 300},
		{"NorthClampHostTopZero", ResizeN, 0, -120, 100, 0, 400, 380},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y, w, h := ComputeResizedRect(tc.dir, origX, origY, origW, origH, tc.dx, tc.dy, minW, minH)
			if x != tc.wx || y != tc.wy || w != tc.ww || h != tc.wh {
				t.Fatalf("got (%.1f, %.1f, %.1f, %.1f), want (%.1f, %.1f, %.1f, %.1f)",
					x, y, w, h, tc.wx, tc.wy, tc.ww, tc.wh)
			}
		})
	}
}

func TestDetectSnapZoneAndRect(t *testing.T) {
	const hostW, hostH float32 = 1000, 600

	cases := []struct {
		name string
		x, y float32
		want SnapZone
	}{
		{"CenterNone", 500, 300, SnapNone},
		{"LeftHalf", 10, 300, SnapLeft},
		{"RightHalf", 990, 300, SnapRight},
		{"TopLeftQuarter", 12, 30, SnapTopLeft},
		{"BottomLeftQuarter", 12, 570, SnapBottomLeft},
		{"TopRightQuarter", 988, 30, SnapTopRight},
		{"BottomRightQuarter", 988, 570, SnapBottomRight},
		{"TopCenterMaximize", 500, 10, SnapMaximize},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DetectSnapZone(tc.x, tc.y, hostW, hostH)
			if got != tc.want {
				t.Fatalf("DetectSnapZone(%.0f, %.0f) = %v, want %v", tc.x, tc.y, got, tc.want)
			}
		})
	}

	// Verify half and quarter tiling geometry with 8px padding
	lx, ly, lw, lh := SnapZoneRect(SnapLeft, hostW, hostH, 8)
	rx, ry, rw, rh := SnapZoneRect(SnapRight, hostW, hostH, 8)
	if lx != 8 || ly != 8 || lw != 488 || lh != 584 {
		t.Fatalf("unexpected SnapLeft rect: %.1f %.1f %.1f %.1f", lx, ly, lw, lh)
	}
	if rx != 504 || ry != 8 || rw != 488 || rh != 584 {
		t.Fatalf("unexpected SnapRight rect: %.1f %.1f %.1f %.1f", rx, ry, rw, rh)
	}
	tlx, tly, tlw, tlh := SnapZoneRect(SnapTopLeft, hostW, hostH, 8)
	brx, bry, brw, brh := SnapZoneRect(SnapBottomRight, hostW, hostH, 8)
	if tlx != 8 || tly != 8 || tlw != 488 || tlh != 288 {
		t.Fatalf("unexpected SnapTopLeft rect: %.1f %.1f %.1f %.1f", tlx, tly, tlw, tlh)
	}
	if brx != 504 || bry != 304 || brw != 488 || brh != 288 {
		t.Fatalf("unexpected SnapBottomRight rect: %.1f %.1f %.1f %.1f", brx, bry, brw, brh)
	}
}

func TestManagerSnapAndRestoreGeometry(t *testing.T) {
	m := NewManager()
	m.SetHostBounds(1000, 600)
	sw := m.Open(SubWindowSpec{ID: "w1", Title: "Panel", X: 60, Y: 50, Width: 340, Height: 220})

	m.Snap("w1", SnapTopRight)
	if sw.Snap.Peek() != SnapTopRight {
		t.Fatalf("expected SnapTopRight, got %v", sw.Snap.Peek())
	}
	if sw.X.Peek() != 504 || sw.Y.Peek() != 8 || sw.Width.Peek() != 488 || sw.Height.Peek() != 288 {
		t.Fatalf("unexpected snapped rect: (%.1f, %.1f, %.1f, %.1f)",
			sw.X.Peek(), sw.Y.Peek(), sw.Width.Peek(), sw.Height.Peek())
	}

	// Switching snap zones preserves original freeform restore geometry
	m.Snap("w1", SnapLeft)
	if sw.Snap.Peek() != SnapLeft || sw.X.Peek() != 8 || sw.Height.Peek() != 584 {
		t.Fatalf("unexpected SnapLeft rect: (%.1f, %.1f, %.1f, %.1f)",
			sw.X.Peek(), sw.Y.Peek(), sw.Width.Peek(), sw.Height.Peek())
	}

	// Restoring returns original pre-snap position and size
	m.Snap("w1", SnapNone)
	if sw.Snap.Peek() != SnapNone || sw.Maximized.Peek() {
		t.Fatalf("expected unsnapped state")
	}
	if sw.X.Peek() != 60 || sw.Y.Peek() != 50 || sw.Width.Peek() != 340 || sw.Height.Peek() != 220 {
		t.Fatalf("expected restored (60,50,340,220), got (%.1f,%.1f,%.1f,%.1f)",
			sw.X.Peek(), sw.Y.Peek(), sw.Width.Peek(), sw.Height.Peek())
	}
}

func TestManagerDetachAndDockBack(t *testing.T) {
	m := NewManager()
	var detachedID, dockedID string
	// Use OnDetach hook so unit tests run headlessly without spawning an OS window.
	m.OnDetach = func(sw *SubWindow) bool {
		detachedID = sw.ID
		return true
	}
	m.OnDockBack = func(sw *SubWindow) {
		dockedID = sw.ID
	}

	m.Open(SubWindowSpec{ID: "metrics", Title: "Metrics"})
	m.Open(SubWindowSpec{ID: "logs", Title: "Logs"})

	m.Detach("metrics", nil)
	if detachedID != "metrics" {
		t.Fatalf("expected OnDetach for metrics, got %q", detachedID)
	}
	if m.Find("metrics") != nil {
		t.Fatal("expected detached window to be removed from floating layer")
	}
	if !m.IsDetached("metrics") || len(m.Detached.Peek()) != 1 {
		t.Fatal("expected metrics to be tracked in Detached list")
	}

	// Re-opening a detached window returns the detached instance without duplicating
	again := m.Open(SubWindowSpec{ID: "metrics", Title: "Metrics Updated"})
	if again == nil || m.Find("metrics") != nil || again.Title.Peek() != "Metrics Updated" {
		t.Fatal("expected Open on detached window to reuse detached instance")
	}

	m.DockBack("metrics")
	if dockedID != "metrics" {
		t.Fatalf("expected OnDockBack for metrics, got %q", dockedID)
	}
	if m.IsDetached("metrics") || len(m.Detached.Peek()) != 0 {
		t.Fatal("expected metrics to be removed from Detached after DockBack")
	}
	if m.Find("metrics") == nil || m.Active.Peek() != "metrics" {
		t.Fatal("expected metrics to be restored and focused in floating layer")
	}
}

func TestReorderPinnedFirst(t *testing.T) {
	tabs := []TabItem{
		{ID: "a", Title: "Alpha", Pinned: false},
		{ID: "b", Title: "Beta", Pinned: true},
		{ID: "c", Title: "Gamma", Pinned: false},
		{ID: "d", Title: "Delta", Pinned: true},
	}
	got := ReorderPinnedFirst(tabs)
	want := []string{"b", "d", "a", "c"}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("index %d: expected %q, got %q", i, id, got[i].ID)
		}
	}
}

func TestManagerMinimizeRestoreAndTileGrid(t *testing.T) {
	m := NewManager()
	m.SetHostBounds(1000, 600)
	w1 := m.Open(SubWindowSpec{ID: "a", Title: "A"})
	w2 := m.Open(SubWindowSpec{ID: "b", Title: "B"})
	w3 := m.Open(SubWindowSpec{ID: "c", Title: "C"})

	m.Minimize("c")
	if !w3.Minimized.Peek() {
		t.Fatal("expected window c to be minimized")
	}
	if m.Active.Peek() != "b" {
		t.Fatalf("expected active to fall back to non-minimized b, got %q", m.Active.Peek())
	}

	// TileGrid should tile only non-minimized windows (a and b -> Left and Right halves)
	m.TileGrid()
	if w1.Snap.Peek() != SnapLeft || w2.Snap.Peek() != SnapRight {
		t.Fatalf("expected a=SnapLeft, b=SnapRight, got %v, %v", w1.Snap.Peek(), w2.Snap.Peek())
	}

	m.RestoreMinimized("c")
	if w3.Minimized.Peek() || m.Active.Peek() != "c" {
		t.Fatal("expected RestoreMinimized to unminimize and focus c")
	}
}

func TestMoveTabAndBatchCloseHelpers(t *testing.T) {
	tabs := []TabItem{
		{ID: "p1", Title: "Pinned1", Pinned: true},
		{ID: "u1", Title: "Unpinned1", Pinned: false},
		{ID: "u2", Title: "Unpinned2", Pinned: false},
		{ID: "u3", Title: "Unpinned3", Pinned: false},
	}

	moved := MoveTab(tabs, "u3", "u1")
	wantMoved := []string{"p1", "u3", "u1", "u2"}
	for i, id := range wantMoved {
		if moved[i].ID != id {
			t.Fatalf("MoveTab index %d: expected %q, got %q", i, id, moved[i].ID)
		}
	}

	// Cross-partition move between pinned and unpinned is rejected cleanly
	noOp := MoveTab(tabs, "u2", "p1")
	if noOp[0].ID != "p1" || noOp[2].ID != "u2" {
		t.Fatalf("expected cross-pin MoveTab to preserve order, got %+v", noOp)
	}

	rightClosed := CloseTabsToRight(tabs, "u1")
	if len(rightClosed) != 2 || rightClosed[0].ID != "p1" || rightClosed[1].ID != "u1" {
		t.Fatalf("unexpected CloseTabsToRight result: %+v", rightClosed)
	}

	othersClosed := CloseOtherTabs(tabs, "u2")
	if len(othersClosed) != 2 || othersClosed[0].ID != "p1" || othersClosed[1].ID != "u2" {
		t.Fatalf("unexpected CloseOtherTabs result: %+v", othersClosed)
	}
}
