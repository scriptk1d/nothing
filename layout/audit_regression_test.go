// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package layout

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSplitTreeInactivePaneFirstClickNotSwallowedAndZeroRemount(t *testing.T) {
	tree := NewSplitTree("left")
	tree.Split("left", "right", SplitRight)
	tree.ActivePaneID.Set("left")

	mountCounts := map[string]int{}
	rightClicks := 0
	rightText := ui.NewSignal("")

	tester := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			tree.RenderReactive(func(paneID string, isFocused func() bool) {
				mountCounts[paneID]++
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8),
					s.Dynamic(func() s.Attr {
						if isFocused() {
							return s.BorderColor(s.Hex("#3b82f6"))
						}
						return s.BorderColor(s.Hex("#334155"))
					}),
				).Children(func() {
					ui.Button("btn-" + paneID).OnClick(func() {
						if paneID == "right" {
							rightClicks++
						}
					})
					if paneID == "right" {
						ui.TextInputBase(rightText).Label("inp-right").Style(s.Width(160), s.Height(28))
					}
				})
			})
		})
	}, 800, 400)
	defer tester.Close()

	if mountCounts["left"] != 1 || mountCounts["right"] != 1 {
		t.Fatalf("expected each pane mounted once, got %v", mountCounts)
	}

	// Single click on button inside INACTIVE right pane must BOTH focus "right" AND fire OnClick immediately!
	if err := tester.Click("btn-right"); err != nil {
		t.Fatalf("click btn-right failed: %v", err)
	}
	if tree.ActivePaneID.Peek() != "right" {
		t.Fatalf("expected ActivePaneID=right, got %q", tree.ActivePaneID.Peek())
	}
	if rightClicks != 1 {
		t.Fatalf("expected first click in inactive pane NOT swallowed (rightClicks=1), got %d", rightClicks)
	}
	if mountCounts["left"] != 1 || mountCounts["right"] != 1 {
		t.Fatalf("expected zero pane remounts on focus switch, got %v", mountCounts)
	}

	// Switch back to left, then click input in inactive right pane and type immediately!
	tree.ActivePaneID.Set("left")
	tester.Frame()
	if err := tester.Click("inp-right"); err != nil {
		t.Fatalf("click inp-right failed: %v", err)
	}
	tester.Type("hello")
	if rightText.Peek() != "hello" {
		t.Fatalf("expected focus preserved in inactive-pane input after click, got %q", rightText.Peek())
	}
}

func TestSplitTreeSnapCollapseDeferredUntilPointerRelease(t *testing.T) {
	tree := NewSplitTree("sidebar")
	tree.SnapCollapse = true
	tree.Split("sidebar", "editor", SplitRight)
	// Narrow initial sidebar (10% <= 14% threshold) must NOT auto-collapse on mount!
	tree.Root.Peek().Pct.Set(10)

	tester := ui.NewTester(func() {
		ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			tree.Render(func(paneID string, _ bool) {
				ui.Box().Label("pane-"+paneID).Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
					ui.Text(paneID)
				})
			})
		})
	}, 1000, 500)
	defer tester.Close()

	if tree.Count() != 2 {
		t.Fatalf("expected narrow 10%% initial sidebar NOT collapsed on mount, got %d panes", tree.Count())
	}

	// Drag splitter from ~100px into collapse zone (x=50, 5%) and BACK OUT to x=350 (35%) BEFORE releasing!
	tester.PressButton(ui.Point{X: 100, Y: 250}, 0, 1)
	tester.MoveTo(ui.Point{X: 50, Y: 250})
	if tree.Count() != 2 {
		t.Fatal("expected branch NOT destroyed mid-drag before PointerRelease")
	}
	tester.MoveTo(ui.Point{X: 350, Y: 250})
	tester.ReleaseButton(ui.Point{X: 350, Y: 250}, 0)
	if tree.Count() != 2 {
		t.Fatalf("expected branch preserved when dragged back to 35%% before release, got %d", tree.Count())
	}

	// Now drag splitter to x=40 (4% <= 14%) and RELEASE -> should snap-collapse to 1 pane!
	sbRect, ok := tester.Find("pane-sidebar")
	if !ok {
		t.Fatal("failed to find pane-sidebar")
	}
	dividerX := sbRect.X + sbRect.W + 2
	tester.PressButton(ui.Point{X: dividerX, Y: 250}, 0, 1)
	tester.MoveTo(ui.Point{X: 40, Y: 250})
	tester.ReleaseButton(ui.Point{X: 40, Y: 250}, 0)
	if tree.Count() != 1 {
		t.Fatalf("expected SnapCollapse on PointerRelease at <= 14%%, got %d panes", tree.Count())
	}
}
