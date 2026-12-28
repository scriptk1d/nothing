// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package explorer

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMemoryProviderNavigationAndInteractiveDualPane(t *testing.T) {
	mp := SampleMemoryProvider()
	left := NewState("left", mp, "/workspace/src")
	right := NewState("right", mp, "/releases/v0.4.0")

	if segs := SplitPathSegments("/workspace/src/docs"); len(segs) != 4 || segs[3].Label != "docs" {
		t.Fatalf("unexpected path segments: %+v", segs)
	}
	if got := FormatSize(1536); got != "1.5 KB" {
		t.Fatalf("expected 1.5 KB, got %q", got)
	}

	var transferredSrc, transferredDst string
	tester := ui.NewTester(func() {
		RenderDualPane(left, right, DualPaneOptions{
			LeftTitle:  "SOURCE",
			RightTitle: "RELEASE",
			OnTransfer: func(src, dst string) {
				transferredSrc = src
				transferredDst = dst
			},
		})
	}, 1220, 720)
	defer tester.Close()

	// 1. Select main.go in left pane and click Copy -> to transfer into right pane!
	itemRect, ok := tester.Find("left-item:main.go")
	if !ok {
		t.Fatal("failed to find left-item:main.go")
	}
	tester.ClickAt(ui.Point{X: itemRect.X + 40, Y: itemRect.Y + 12})
	if left.SelectedPath.Peek() != "/workspace/src/main.go" {
		t.Fatalf("expected /workspace/src/main.go selected, got %q", left.SelectedPath.Peek())
	}

	if err := tester.Click("dual-copy-right"); err != nil {
		t.Fatalf("click dual-copy-right: %v", err)
	}
	if transferredSrc != "/workspace/src/main.go" || transferredDst != "/releases/v0.4.0" {
		t.Fatalf("unexpected transfer: %s -> %s", transferredSrc, transferredDst)
	}

	// 2. Drag router.go directly from left pane and drop onto right pane!
	routerRect, ok := tester.Find("left-item:router.go")
	if !ok {
		t.Fatal("failed to find left-item:router.go")
	}
	rightPaneRect, ok := tester.Find("explorer-pane:right")
	if !ok {
		t.Fatal("failed to find explorer-pane:right")
	}
	tester.Drag(
		ui.Point{X: routerRect.X + 40, Y: routerRect.Y + 12},
		ui.Point{X: rightPaneRect.X + rightPaneRect.W*0.5, Y: rightPaneRect.Y + rightPaneRect.H*0.5},
	)
	rightList, err := right.VisibleEntries()
	if err != nil {
		t.Fatalf("right VisibleEntries: %v", err)
	}
	foundRouter := false
	for _, e := range rightList {
		if e.Name == "router.go" {
			foundRouter = true
			break
		}
	}
	if !foundRouter {
		t.Fatal("expected drag-and-drop from left to right pane to copy router.go")
	}

	// 3. Double-click docs folder to enter it, then click Back and switch to Grid view.
	docsRect, ok := tester.Find("left-item:docs")
	if !ok {
		t.Fatal("failed to find left-item:docs")
	}
	tester.ClickAt(ui.Point{X: docsRect.X + 40, Y: docsRect.Y + 12})
	tester.ClickAt(ui.Point{X: docsRect.X + 40, Y: docsRect.Y + 12})
	if left.CurrentDir.Peek() != "/workspace/src/docs" {
		t.Fatalf("expected double-click on docs to enter /workspace/src/docs, got %q", left.CurrentDir.Peek())
	}
	if err := tester.Click("left-back"); err != nil {
		t.Fatalf("click left-back: %v", err)
	}
	if left.CurrentDir.Peek() != "/workspace/src" {
		t.Fatalf("expected Back to return to /workspace/src, got %q", left.CurrentDir.Peek())
	}
	if err := tester.Click("left-mode-grid"); err != nil {
		t.Fatalf("click left-mode-grid: %v", err)
	}
	if left.Mode.Peek() != ModeGrid {
		t.Fatal("expected ModeGrid after clicking Grid button")
	}
}
