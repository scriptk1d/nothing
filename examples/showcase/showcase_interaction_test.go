// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/markdown"
	"github.com/scriptk1d/nothing/window"
)

func TestShowcaseEndToEndInteractiveOperations(t *testing.T) {
	app := newShowcaseState()
	tester := ui.NewTester(func() {
		app.renderRootView()
	}, 1380, 860)
	defer tester.Close()

	// 1. Top frameless TitleBar OS drag region + navigation to Windows & Tabs
	if !tester.DragRegionAt(ui.Point{X: 680, Y: 14}) {
		t.Fatal("expected top frameless TitleBar to register OS window drag region")
	}

	app.activeSection.Set("windows")
	tester.Frame()

	// 2. Drag background sub-window "metrics" to front & move across desktop in one drag
	wMetrics := app.winMgr.Find("metrics")
	wInsp := app.winMgr.Find("inspector")
	if wMetrics == nil || wInsp == nil {
		t.Fatal("expected metrics and inspector sub-windows open in showcase")
	}
	origMX, origMY := wMetrics.X.Peek(), wMetrics.Y.Peek()
	tbRect, ok := tester.Find("metrics titlebar")
	if !ok {
		t.Fatal("failed to find metrics titlebar in Windows & Tabs showcase")
	}
	mp := ui.Point{X: tbRect.X + 70, Y: tbRect.Y + 16}
	tester.Press(mp, 0)
	tester.MoveTo(ui.Point{X: mp.X + 45, Y: mp.Y + 35})
	tester.MoveTo(ui.Point{X: mp.X + 95, Y: mp.Y + 70})
	tester.Release(ui.Point{X: mp.X + 95, Y: mp.Y + 70})

	if app.winMgr.Active.Peek() != "metrics" {
		t.Fatalf("expected metrics raised to active after drag, got %q", app.winMgr.Active.Peek())
	}
	if wMetrics.X.Peek() <= origMX+60 || wMetrics.Y.Peek() <= origMY+40 {
		t.Fatalf("expected metrics moved from (%.1f,%.1f), got (%.1f,%.1f)",
			origMX, origMY, wMetrics.X.Peek(), wMetrics.Y.Peek())
	}

	// 3. Resize "inspector" via SE corner and W edge in live showcase
	origIW, origIH := wInsp.Width.Peek(), wInsp.Height.Peek()
	seRect, ok := tester.Find("inspector resize se")
	if !ok {
		t.Fatal("failed to find inspector resize se handle")
	}
	sp := ui.Point{X: seRect.X + seRect.W*0.5, Y: seRect.Y + seRect.H*0.5}
	tester.Press(sp, 0)
	tester.MoveTo(ui.Point{X: sp.X + 20, Y: sp.Y + 15})
	tester.MoveTo(ui.Point{X: sp.X + 45, Y: sp.Y + 35})
	tester.Release(ui.Point{X: sp.X + 45, Y: sp.Y + 35})
	if wInsp.Width.Peek() != origIW+45 || wInsp.Height.Peek() != origIH+35 {
		t.Fatalf("expected inspector resized to (%.1f,%.1f), got (%.1f,%.1f)",
			origIW+45, origIH+35, wInsp.Width.Peek(), wInsp.Height.Peek())
	}

	// 4. Drag "metrics" to left edge of embedded desktop -> Aero Snap Left!
	tbRect, _ = tester.Find("metrics titlebar")
	// Embedded preview desktop left edge sits around sidebar(218) + outer padding(16) = 234
	snapPt := ui.Point{X: 240, Y: tbRect.Y + 60}
	startSnap := ui.Point{X: tbRect.X + 70, Y: tbRect.Y + 16}
	tester.Press(startSnap, 0)
	tester.MoveTo(ui.Point{X: 310, Y: snapPt.Y})
	tester.MoveTo(snapPt)
	tester.Release(snapPt)
	if wMetrics.Snap.Peek() != window.SnapLeft {
		t.Fatalf("expected metrics snapped to SnapLeft in showcase, got %v", wMetrics.Snap.Peek())
	}

	// 5. Switch to Topology section: verify crisp zoom (>= 75%), node drag, and + Node + Auto Layout
	app.activeSection.Set("topology")
	tester.Frame()
	if app.topoState.ZoomPercent.Peek() < 75 {
		t.Fatalf("expected crisp topology zoom >= 75%% on 1380x860 showcase, got %d%%",
			app.topoState.ZoomPercent.Peek())
	}
	nodeRect, ok := tester.Find("topo-node:zone:public")
	if !ok {
		t.Fatal("failed to locate topo-node:zone:public in showcase")
	}
	np := ui.Point{X: nodeRect.X + 50, Y: nodeRect.Y + 24}
	tester.Press(np, 0)
	tester.MoveTo(ui.Point{X: np.X + 35, Y: np.Y + 25})
	tester.Release(ui.Point{X: np.X + 35, Y: np.Y + 25})

	nodesBefore := len(app.topoState.Graph.Peek().Nodes)
	if err := tester.Click("+ Node"); err != nil {
		t.Fatalf("click + Node in showcase: %v", err)
	}
	if len(app.topoState.Graph.Peek().Nodes) != nodesBefore+1 {
		t.Fatal("expected + Node in showcase toolbar to add a new node")
	}
	if err := tester.Click("Auto Layout"); err != nil {
		t.Fatalf("click Auto Layout in showcase: %v", err)
	}

	// 6. Switch to Controls & Table: scroll down to table and drag column resize divider smoothly
	app.activeSection.Set("controls")
	tester.Frame()
	tester.Scroll(ui.Point{X: 800, Y: 500}, 0, 320)
	colDiv, ok := tester.Find("Resize column region")
	if !ok {
		t.Fatal("failed to locate Resize column region handle in Controls & Table")
	}
	hdrBefore, _ := tester.Find("Sort by Region")
	dp := ui.Point{X: colDiv.X + colDiv.W*0.5, Y: colDiv.Y + colDiv.H*0.5}
	tester.Press(dp, 0)
	tester.MoveTo(ui.Point{X: dp.X + 20, Y: dp.Y})
	tester.MoveTo(ui.Point{X: dp.X + 48, Y: dp.Y})
	tester.Release(ui.Point{X: dp.X + 48, Y: dp.Y})
	hdrAfter, _ := tester.Find("Sort by Region")
	if hdrAfter.W < hdrBefore.W+40 {
		t.Fatalf("expected Region column width to grow by ~48px (before=%.1f, after=%.1f)",
			hdrBefore.W, hdrAfter.W)
	}

	// 7. Switch to Markdown Studio: toggle interactive task checkbox in live GFM Preview
	app.activeSection.Set("markdown")
	tester.Frame()
	uncheckedLine := -1
	for _, b := range markdown.Parse(app.mdStudio.Text()) {
		if b.Kind == markdown.BlockTaskItem && !b.Checked {
			uncheckedLine = b.SourceLine
			break
		}
	}
	if uncheckedLine < 0 {
		t.Fatal("expected an unchecked task item in Markdown Studio sample doc")
	}
	if err := tester.Click(fmt.Sprintf("md-task:%d", uncheckedLine)); err != nil {
		t.Fatalf("click task checkbox in showcase Markdown Studio: %v", err)
	}
	if stats := markdown.ComputeStats(app.mdStudio.Text()); stats.TasksDone != 3 {
		t.Fatalf("expected 3/3 tasks done after checkbox click, got %+v", stats)
	}

	// 8. Switch to Inspector & Color: drag 2D Saturation-Value canvas & Hue spectrum bar
	app.activeSection.Set("devtools")
	tester.Frame()
	tester.Scroll(ui.Point{X: 800, Y: 500}, 0, 380)
	svRect, ok := tester.Find("colorpicker-sv")
	if !ok {
		t.Fatal("failed to locate colorpicker-sv in Inspector & Color")
	}
	colorBefore := app.pickedColor.Peek()
	tester.Press(ui.Point{X: svRect.X + 20, Y: svRect.Y + 20}, 0)
	tester.MoveTo(ui.Point{X: svRect.X + svRect.W*0.8, Y: svRect.Y + svRect.H*0.3})
	tester.Release(ui.Point{X: svRect.X + svRect.W*0.8, Y: svRect.Y + svRect.H*0.3})
	if strings.EqualFold(app.pickedColor.Peek(), colorBefore) {
		t.Fatalf("expected dragging 2D SV canvas to update pickedColor from %s", colorBefore)
	}
}
