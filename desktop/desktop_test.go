// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package desktop

import (
	"runtime"
	"strings"
	"testing"
)

func TestDesktopHostExportsTransferFormatsAndPanelHelpers(t *testing.T) {
	if App == nil || Screen == nil || Theme == nil || GlobalShortcut == nil {
		t.Fatal("expected non-nil desktop singletons")
	}

	offered := []Format{HTML, Text, PNG}
	got, ok := PreferredFormat(offered, URIList, Text)
	if !ok || got != Text {
		t.Fatalf("PreferredFormat = (%q, %v), want (%q, true)", got, ok, Text)
	}

	td := TextData("hello")
	if len(td.Items()) != 1 {
		t.Fatalf("expected 1 transfer item, got %d", len(td.Items()))
	}

	if !strings.Contains(TransparentCanvasGTKCSS, "window.mygo-transparent") {
		t.Fatal("expected TransparentCanvasGTKCSS to target window.mygo-transparent")
	}

	pt := Point{X: 600, Y: 24}
	pwo := PanelWindowOptions{
		WindowOptions: WindowOptions{
			Title:  "Launcher",
			Width:  720,
			Height: 56,
		},
		InitialX: pt.X,
		InitialY: pt.Y,
	}
	if pwo.InitialX != 600 || pwo.InitialY != 24 {
		t.Fatalf("unexpected PanelWindowOptions coordinates: %+v", pwo)
	}

	// Nil-safe PanelPresenter operations outside an active GUI event loop.
	var nilPres *PanelPresenter
	nilPres.Present(PanelPresentOptions{X: 100, Y: 24, Focus: true})
	nilPres.MoveAndResize(100, 24, 720, 56, true, true)
	nilPres.Hide()
	nilPres.SyncRule(100, 24, true)

	pres := NewPanelPresenter(nil, "Launcher", nil)
	pres.Present(PanelPresentOptions{X: 100, Y: 24, Focus: true})
	pres.MoveAndResize(120, 48, 720, 180, true, true)
	pres.Hide()

	EnsureWaylandPanelRule("Launcher", 600, 24, 720, 56, true)
	UpdateWaylandPanelPosition("Launcher", 600, 32, 720, 56, true)
	OnWaylandPanelDragged("Launcher", func(x, y int) {})
	PrimeWaylandPlacementRule("Launcher", 600, 24, true)
	ResetLinuxPortalShortcut("sampleapp", "toggle-main-panel")
	_, _, _ = QueryWaylandCursorPosFresh()

	called := false
	if !NeedsWaylandCompositorMove() {
		PlaceWaylandWindowAsync("Launcher", 600, 24, true, func() {
			called = true
		})
		if !called {
			t.Fatal("expected PlaceWaylandWindowAsync to invoke callback immediately when compositor move is inactive")
		}
	}
}

func TestWaylandSessionAndFixedPanelCanvasEnvDetection(t *testing.T) {
	t.Setenv("GDK_BACKEND", "x11")
	t.Setenv("WAYLAND_DISPLAY", "wayland-0")
	if IsWaylandSession() {
		t.Fatal("expected IsWaylandSession() == false when GDK_BACKEND=x11")
	}
	if UseFixedPanelCanvas() {
		t.Fatal("expected UseFixedPanelCanvas() == false when GDK_BACKEND=x11")
	}

	if runtime.GOOS == "linux" && (runtime.GOARCH == "amd64" || runtime.GOARCH == "arm64" || runtime.GOARCH == "loong64") {
		t.Setenv("GDK_BACKEND", "wayland")
		if !IsWaylandSession() {
			t.Fatal("expected IsWaylandSession() == true when GDK_BACKEND=wayland")
		}
	}
}
