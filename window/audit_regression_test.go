// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestMaximizedDragRestoreCenterAnchorCustomDetachLifecycleAndHeightConstraint(t *testing.T) {
	m := NewManager()
	sw := m.Open(SubWindowSpec{
		ID: "editor", Title: "Code Window",
		X: 80, Y: 60, Width: 360, Height: 220,
	})

	tallRows := make([]int, 500)
	for i := range tallRows {
		tallRows[i] = i + 1
	}

	tester := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill), s.Position(s.Relative)).Children(func() {
			RenderLayer(m, func(_ *SubWindow) {
				// Mount a 500-row ui.List inside the floating sub-window body; s.Height(0) must keep it strictly inside sw.Height!
				ui.List(tallRows, func(v int) int { return v }, func(v int, _ ui.ListRow) {
					ui.Row().Style(s.Height(22)).Children(func() {
						ui.Text(fmt.Sprintf("item-%03d", v))
					})
				}).RowHeight(22).Style(s.Width(s.Fill), s.Height(0), s.Grow(1))
			})
		})
	}, 1200, 720)
	defer tester.Close()

	// 1. Verify s.Height(0) on sub-window body constrains the 500-row list inside the 220px sub-window!
	if _, ok := tester.Find("editor titlebar"); !ok {
		t.Fatal("failed to locate editor titlebar")
	}
	if tester.HasExactText("item-025") {
		t.Fatal("expected s.Height(0) on floating window body to constrain ui.List inside 220px height (item-025 must not overflow)")
	}

	// 2. Maximize the 360px window inside the 1200px host, then drag from horizontal center (x=600).
	// Pre-fix bug: ev.X / sw.Width.Peek() computed 592 / 360 = 1.64 -> clamped dragRatioX to 0.85!
	// Post-fix: renderedW = 1184 -> dragRatioX = 592 / 1184 = 0.50 -> restored X ≈ 600 - 360*0.50 = 420!
	m.Snap("editor", SnapMaximize)
	tester.Frame()
	if !sw.Maximized.Peek() {
		t.Fatal("expected sw maximized")
	}
	centerGrab := ui.Point{X: 600, Y: 24}
	dragTarget := ui.Point{X: 600, Y: 140}
	tester.PressButton(centerGrab, 0, 1)
	tester.MoveTo(dragTarget)
	tester.ReleaseButton(dragTarget, 0)

	if sw.Maximized.Peek() || sw.Width.Peek() != 360 {
		t.Fatalf("expected drag from maximized titlebar to restore 360px width, got max=%v w=%.1f",
			sw.Maximized.Peek(), sw.Width.Peek())
	}
	if sw.X.Peek() < 395 || sw.X.Peek() > 445 {
		t.Fatalf("expected center drag-restore X near 420 (0.50 anchor ratio), got X=%.1f", sw.X.Peek())
	}

	// 3. Verify custom OnDetach + RegisterDetachedCloser lifecycle across Open (focus), DockBack, and CloseAll!
	customCloses := 0
	customFocuses := 0
	m.OnDetach = func(dsw *SubWindow) bool {
		m.RegisterDetachedCloser(
			dsw.ID,
			func() { customCloses++ },
			func() { customFocuses++ },
		)
		return true
	}
	m.Detach("editor", nil)
	if !m.IsDetached("editor") {
		t.Fatal("expected editor marked detached")
	}
	m.Open(SubWindowSpec{ID: "editor"})
	if customFocuses != 1 {
		t.Fatalf("expected Open on detached window to invoke registered focusFn, got %d", customFocuses)
	}
	m.DockBack("editor")
	if customCloses != 1 || m.IsDetached("editor") {
		t.Fatalf("expected DockBack to invoke registered closeFn (closes=%d detached=%v)", customCloses, m.IsDetached("editor"))
	}
	m.Detach("editor", nil)
	m.CloseAll()
	if customCloses != 2 || m.HasFloatingOrDetached() {
		t.Fatalf("expected CloseAll to invoke registered closeFn (closes=%d hasAny=%v)", customCloses, m.HasFloatingOrDetached())
	}
}
