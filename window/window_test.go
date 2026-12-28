// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

func TestInteractivePointerDragResizeSnapReflowAndTabs(t *testing.T) {
	m := NewManager()
	w1 := m.Open(SubWindowSpec{ID: "metrics", Title: "Cluster Metrics", X: 40, Y: 40, Width: 300, Height: 200})
	w2 := m.Open(SubWindowSpec{ID: "inspector", Title: "Route Inspector", X: 420, Y: 60, Width: 300, Height: 200})

	winMax := ui.NewSignal(false)
	tabs := ui.NewSignalFunc([]TabItem{
		{ID: "t1", Title: "Overview", Pinned: true},
		{ID: "t2", Title: "Analytics", Pinned: false},
		{ID: "t3", Title: "Dataset", Pinned: false},
	}, nil)
	activeTab := ui.NewSignal("t1")
	var tornTabID string

	tester := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			RenderTitleBar(TitleBarConfig{
				BrandTitle:    "nothing",
				VersionBadge:  "v0.3",
				EnableOSDrag:  true,
				ShowWinChrome: true,
				CenterTitle:   func() string { return "Desktop Shell" },
				Controls: WindowControlsConfig{
					Maximized: winMax,
				},
			})
			ui.Dynamic(func() {
				RenderTabStrip(TabStripConfig{
					Tabs:     tabs.Get(),
					ActiveID: activeTab.Get(),
					OnSelect: func(id string) { activeTab.Set(id) },
					OnMove: func(fromID, toID string) {
						tabs.Set(MoveTab(tabs.Peek(), fromID, toID))
					},
					OnDetachTab: func(id string) {
						tornTabID = id
					},
				})
			})
			ui.Box().Style(
				s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Position(s.Relative),
			).Children(func() {
				RenderLayer(m, func(sw *SubWindow) {
					ui.Text("Body " + sw.ID)
				})
			})
		})
	}, 1000, 680)
	defer tester.Close()

	// 1. Verify top frameless RenderTitleBar registers an OS drag region and Maximize toggle works.
	if !tester.DragRegionAt(ui.Point{X: 500, Y: 15}) {
		t.Fatal("expected top RenderTitleBar center to be registered as an OS window drag region")
	}
	if err := tester.Click("Maximize Window"); err != nil {
		t.Fatalf("click Maximize Window: %v", err)
	}
	if !winMax.Peek() {
		t.Fatal("expected clicking Maximize Window to toggle winMax true")
	}

	// 2. Drag BACKGROUND window ("metrics", currently behind active "inspector") in ONE single drag!
	if m.Active.Peek() != "inspector" {
		t.Fatalf("expected inspector active initially, got %q", m.Active.Peek())
	}
	tb1, ok := tester.Find("metrics titlebar")
	if !ok {
		t.Fatal("failed to locate metrics titlebar")
	}
	p0 := ui.Point{X: tb1.X + 80, Y: tb1.Y + 16}
	tester.Press(p0, 0)
	tester.MoveTo(ui.Point{X: p0.X + 50, Y: p0.Y + 40})
	tester.MoveTo(ui.Point{X: p0.X + 110, Y: p0.Y + 85})
	tester.Release(ui.Point{X: p0.X + 110, Y: p0.Y + 85})

	if m.Active.Peek() != "metrics" {
		t.Fatalf("expected dragging background metrics window to raise it to active, got %q", m.Active.Peek())
	}
	if w1.X.Peek() < 130 || w1.Y.Peek() < 110 {
		t.Fatalf("expected background window metrics to move to (~150, ~125) in one drag, got (%.1f, %.1f)",
			w1.X.Peek(), w1.Y.Peek())
	}

	// 3. Test all 8 edge & corner resize handles via real pointer drags on w2 ("inspector").
	resizeCases := []struct {
		dir     string
		dx, dy  float32
		checkFn func(ox, oy, ow, oh, nx, ny, nw, nh float32) bool
	}{
		{"e", 40, 0, func(ox, oy, ow, oh, nx, ny, nw, nh float32) bool { return nw == ow+40 && nx == ox }},
		{"s", 0, 35, func(ox, oy, ow, oh, nx, ny, nw, nh float32) bool { return nh == oh+35 && ny == oy }},
		{"w", -30, 0, func(ox, oy, ow, oh, nx, ny, nw, nh float32) bool { return nw == ow+30 && nx == ox-30 }},
		{"n", 0, -20, func(ox, oy, ow, oh, nx, ny, nw, nh float32) bool { return nh == oh+20 && ny == oy-20 }},
		{"se", 25, 25, func(ox, oy, ow, oh, nx, ny, nw, nh float32) bool { return nw == ow+25 && nh == oh+25 }},
		{"sw", -20, 20, func(ox, oy, ow, oh, nx, ny, nw, nh float32) bool { return nw == ow+20 && nh == oh+20 && nx == ox-20 }},
		{"nw", -15, -15, func(ox, oy, ow, oh, nx, ny, nw, nh float32) bool {
			return nw == ow+15 && nh == oh+15 && nx == ox-15 && ny == oy-15
		}},
		{"ne", 20, -10, func(ox, oy, ow, oh, nx, ny, nw, nh float32) bool { return nw == ow+20 && nh == oh+10 && ny == oy-10 }},
	}
	for _, rc := range resizeCases {
		ox, oy, ow, oh := w2.X.Peek(), w2.Y.Peek(), w2.Width.Peek(), w2.Height.Peek()
		hRect, ok := tester.Find("inspector resize " + rc.dir)
		if !ok {
			t.Fatalf("failed to find resize handle: inspector resize %s", rc.dir)
		}
		hp := ui.Point{X: hRect.X + hRect.W*0.5, Y: hRect.Y + hRect.H*0.5}
		tester.Press(hp, 0)
		tester.MoveTo(ui.Point{X: hp.X + rc.dx*0.5, Y: hp.Y + rc.dy*0.5})
		tester.MoveTo(ui.Point{X: hp.X + rc.dx, Y: hp.Y + rc.dy})
		tester.Release(ui.Point{X: hp.X + rc.dx, Y: hp.Y + rc.dy})
		nx, ny, nw, nh := w2.X.Peek(), w2.Y.Peek(), w2.Width.Peek(), w2.Height.Peek()
		if !rc.checkFn(ox, oy, ow, oh, nx, ny, nw, nh) {
			t.Fatalf("resize %s failed: before=(%.1f,%.1f,%.1f,%.1f) after=(%.1f,%.1f,%.1f,%.1f)",
				rc.dir, ox, oy, ow, oh, nx, ny, nw, nh)
		}
	}

	// 4. Drag w1 titlebar to Left Edge -> activates SnapPreview=SnapLeft and snaps on Release!
	freeW := w1.Width.Peek()
	tb1, _ = tester.Find("metrics titlebar")
	dragFrom := ui.Point{X: tb1.X + 60, Y: tb1.Y + 16}
	snapLeftPt := ui.Point{X: 6, Y: 320}
	tester.Press(dragFrom, 0)
	tester.MoveTo(ui.Point{X: 120, Y: 320})
	tester.MoveTo(snapLeftPt)
	if m.SnapPreview.Peek() != SnapLeft {
		t.Fatalf("expected SnapPreview=SnapLeft near left edge, got %v", m.SnapPreview.Peek())
	}
	tester.Release(snapLeftPt)
	if w1.Snap.Peek() != SnapLeft || w1.X.Peek() != 8 {
		t.Fatalf("expected w1 snapped to SnapLeft on release, got snap=%v X=%.1f", w1.Snap.Peek(), w1.X.Peek())
	}

	// 5. Resize host viewport (1000 -> 1240) and verify snapped window reflows width automatically!
	snappedWBefore := w1.Width.Peek()
	tester.Resize(1240, 680)
	if w1.Width.Peek() <= snappedWBefore+100 {
		t.Fatalf("expected host resize to reflow SnapLeft width (before=%.1f, after=%.1f)",
			snappedWBefore, w1.Width.Peek())
	}

	// 6. Drag snapped window w1 away from edge -> restores original freeform width smoothly!
	tb1, _ = tester.Find("metrics titlebar")
	unSnapStart := ui.Point{X: tb1.X + 80, Y: tb1.Y + 16}
	tester.Press(unSnapStart, 0)
	tester.MoveTo(ui.Point{X: 460, Y: 260})
	tester.Release(ui.Point{X: 460, Y: 260})
	if w1.Snap.Peek() != SnapNone || w1.Width.Peek() != freeW {
		t.Fatalf("expected dragging snapped window away to restore freeform width %.1f, got snap=%v width=%.1f",
			freeW, w1.Snap.Peek(), w1.Width.Peek())
	}

	// 7a. Drag unpinned tab "Dataset" horizontally onto "Analytics" to reorder tabs!
	datasetRect, ok := tester.Find("Dataset")
	if !ok {
		t.Fatal("failed to locate Dataset tab")
	}
	analyticsRect, ok := tester.Find("Analytics")
	if !ok {
		t.Fatal("failed to locate Analytics tab")
	}
	tester.Drag(
		ui.Point{X: datasetRect.X + 20, Y: datasetRect.Y + 12},
		ui.Point{X: analyticsRect.X + 20, Y: analyticsRect.Y + 12},
	)
	if tabs.Peek()[1].ID != "t3" || tabs.Peek()[2].ID != "t2" {
		t.Fatalf("expected horizontal tab drag to reorder [t1, t3, t2], got [%s, %s, %s]",
			tabs.Peek()[0].ID, tabs.Peek()[1].ID, tabs.Peek()[2].ID)
	}

	// 7b. Tear off unpinned tab "Dataset" by dragging vertically downward >= 36px.
	tabRect, ok := tester.Find("Dataset")
	if !ok {
		t.Fatal("failed to locate Dataset tab")
	}
	tp := ui.Point{X: tabRect.X + 20, Y: tabRect.Y + 12}
	tester.Press(tp, 0)
	tester.MoveTo(ui.Point{X: tp.X, Y: tp.Y + 52})
	tester.Release(ui.Point{X: tp.X, Y: tp.Y + 52})
	if tornTabID != "t3" {
		t.Fatalf("expected vertical tab drag to tear off t3, got %q", tornTabID)
	}
}

func TestCustomSnapSplitRatioPreservedAcrossHostResize(t *testing.T) {
	m := NewManager()
	if m.HasFloatingOrDetached() {
		t.Fatal("expected empty manager HasFloatingOrDetached=false")
	}
	w1 := m.Open(SubWindowSpec{ID: "left", Title: "Left Pane", X: 40, Y: 40, Width: 320, Height: 220})
	if !m.HasFloatingOrDetached() {
		t.Fatal("expected HasFloatingOrDetached=true after Open")
	}

	tester := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative)).Children(func() {
			RenderLayer(m, func(sw *SubWindow) { ui.Text(sw.ID) })
		})
	}, 1000, 600)
	defer tester.Close()

	m.Snap("left", SnapLeft)
	tester.Frame()
	// Drag East edge of SnapLeft window wider by +120px (50% -> ~62% custom ratio)
	eRect, ok := tester.Find("left resize e")
	if !ok {
		t.Fatal("failed to find left resize e")
	}
	ep := ui.Point{X: eRect.X + eRect.W*0.5, Y: eRect.Y + eRect.H*0.5}
	tester.Press(ep, 0)
	tester.MoveTo(ui.Point{X: ep.X + 120, Y: ep.Y})
	tester.Release(ui.Point{X: ep.X + 120, Y: ep.Y})

	if w1.Snap.Peek() != SnapLeft {
		t.Fatalf("expected SnapLeft preserved when resizing inner East edge, got %v", w1.Snap.Peek())
	}
	// Resize host container from 1000 -> 1400 and verify ~62% custom ratio scales proportionally (> 820px)!
	tester.Resize(1400, 600)
	if w1.Width.Peek() < 820 {
		t.Fatalf("expected custom ~62%% SnapLeft ratio to scale > 820px at hostW=1400, got %.1f", w1.Width.Peek())
	}
}
