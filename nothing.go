// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package nothing provides a high-level facade over the reusable pure-Go (CGO_ENABLED=0)
// MyGo GPU UI component library for building cross-platform desktop applications.
//
// For fine-grained imports, applications can import individual subpackages directly:
//   - github.com/scriptk1d/nothing/theme      (OKLab UI theme derivation, 400+ schemes & 16-color editor)
//   - github.com/scriptk1d/nothing/topology   (Collapsible multi-level Topology canvas & Node Inspector)
//   - github.com/scriptk1d/nothing/components (Buttons, modals, cards, ISO 9241-115 inputs, table headers, zoom)
//   - github.com/scriptk1d/nothing/icons      (70+ pure-path 16x16 vector SVG icons)
//   - github.com/scriptk1d/nothing/tree       (GPU dashed parent-child rails & drill-down breadcrumbs)
//   - github.com/scriptk1d/nothing/layout     (Recursive 4-directional split-pane tree)
//   - github.com/scriptk1d/nothing/keymap     (Shortcut parsing, conflict detection & live-recording studio)
//   - github.com/scriptk1d/nothing/palette    (Command Palette controller & built-in theme switcher entries)
//   - github.com/scriptk1d/nothing/window     (Frameless GPU titlebar, z-ordered floating sub-windows & tab strip)
package nothing

import (
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/components"
	"github.com/scriptk1d/nothing/keymap"
	"github.com/scriptk1d/nothing/layout"
	"github.com/scriptk1d/nothing/palette"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/topology"
	"github.com/scriptk1d/nothing/window"
)

// NewThemeManager creates a reactive theme manager initialized with initialThemeName
// (defaults to "Catppuccin Mocha" when empty or unknown).
func NewThemeManager(initialThemeName string, extraDirs ...string) *theme.Manager {
	return theme.NewManager(initialThemeName, extraDirs...)
}

// NewThemeEditorState initializes reactive draft signals for the 16-color theme editor and importer.
func NewThemeEditorState() *theme.EditorState {
	return theme.NewEditorState()
}

// NewZoomController creates a reactive interface zoom controller clamped to [50, 250].
func NewZoomController(initialPct int) *components.ZoomController {
	return components.NewZoomController(initialPct)
}

// NewSplitTree creates a recursive 4-directional split-pane controller starting with initialPaneID.
func NewSplitTree(initialPaneID string) *layout.SplitTree {
	return layout.NewSplitTree(initialPaneID)
}

// NewTopologyState initializes reactive camera, selection, filter, and drag state for a topology canvas.
func NewTopologyState() *topology.State {
	return topology.NewState()
}

// NewKeymapRegistry creates a reactive keyboard shortcut registry with conflict detection.
func NewKeymapRegistry(specs []keymap.ActionSpec) *keymap.Registry {
	return keymap.NewRegistry(specs)
}

// NewWindowManager creates a reactive z-ordered floating sub-window manager.
func NewWindowManager() *window.Manager {
	return window.NewManager()
}

// NewPaletteController initializes a Command Palette controller.
func NewPaletteController() *palette.Controller {
	return palette.NewController()
}

// BindThemeAndZoom wires a theme.Manager and components.ZoomController to the active MyGo ui.Context
// inside a root ui.View so theme switches and zoom changes propagate immediately across the window.
func BindThemeAndZoom(themeMgr *theme.Manager, zoomCtrl *components.ZoomController) {
	ctx := ui.Current()
	if ctx == nil {
		return
	}
	if themeMgr != nil {
		ui.Effect(func() {
			if th := themeMgr.UITheme.Get(); th != nil {
				ctx.SetTheme(th)
			}
		})
	}
	if zoomCtrl != nil {
		zoomCtrl.AttachContext(ctx)
		ui.Effect(func() {
			ctx.SetZoom(zoomCtrl.Factor())
		})
	}
}
