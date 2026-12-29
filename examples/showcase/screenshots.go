// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"

	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/layout"
	"github.com/scriptk1d/nothing/topology"
)

type shotSpec struct {
	Filename string
	Section  string
	Theme    string
	Prepare  func(app *showcaseState)
}

func captureAllScreenshots(outDir string) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}

	specs := []shotSpec{
		{
			Filename: "overview-dashboard.png",
			Section:  "overview",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("Overview Dashboard (Catppuccin Mocha) - 34 zero-coupled atomic packages")
			},
		},
		{
			Filename: "app-platform.png",
			Section:  "platform",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("App Platform: Online Updater, Modular Workbench Kernel, LockScreen, Conflict Modal & Autostart")
			},
		},
		{
			Filename: "topology-dark.png",
			Section:  "topology",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				g := app.topoState.Graph.Peek()
				app.topoState.SelectedNodeID.Set("router:wan")
				app.topoState.SetViewport(794, 662)
				if g != nil {
					tree := topology.BuildLayout(*g, app.topoState.FilterOptions())
					app.topoState.FitToLayout(tree, true)
				}
				app.statusToast.Set("Topology (Catppuccin Mocha) - Sugiyama DAG, auto-framed groups & vector SVG export")
			},
		},
		{
			Filename: "topology-light.png",
			Section:  "topology",
			Theme:    "Catppuccin Latte",
			Prepare: func(app *showcaseState) {
				g := app.topoState.Graph.Peek()
				app.topoState.SelectedNodeID.Set("")
				app.topoState.SetViewport(1062, 662)
				if g != nil {
					tree := topology.BuildLayout(*g, app.topoState.FilterOptions())
					app.topoState.FitToLayout(tree, false)
				}
				app.statusToast.Set("Topology (Catppuccin Latte) - Automatic OKLab light-theme derivation")
			},
		},
		{
			Filename: "charts-analytics.png",
			Section:  "charts",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("GPU Vector Charts: Sparkline, Area/Line, Bar, Donut, Gauge, Heatmap, Radar & StackedBar")
			},
		},
		{
			Filename: "files-transfers.png",
			Section:  "files",
			Theme:    "Tokyo Night",
			Prepare: func(app *showcaseState) {
				app.expLeft.SelectedPath.Set("/workspace/src/router.go")
				app.statusToast.Set("Commander Dual-Pane Virtual File Explorer & Live Transfer Queue (Tokyo Night)")
			},
		},
		{
			Filename: "forms-hexview.png",
			Section:  "forms_hex",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				app.hexState.CursorOffset.Set(8)
				app.statusToast.Set("Schema-Driven Form Wizard & Virtualized 16-Byte/Row Hex + ASCII Inspector")
			},
		},
		{
			Filename: "enterprise-widgets.png",
			Section:  "enterprise",
			Theme:    "Tokyo Night",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("Date/Time Pickers, Stepper, Accordion, Timeline, Syntax CodeBlock & 10k VirtualList")
			},
		},
		{
			Filename: "windows-floating.png",
			Section:  "windows",
			Theme:    "Tokyo Night",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("Windows & Tabs (Tokyo Night) - Frameless TitleBar, Pinned Tabs & Floating Sub-Windows")
			},
		},
		{
			Filename: "controls-table.png",
			Section:  "controls",
			Theme:    "Tokyo Night",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("Controls, ISO 9241-115 Inputs & Sortable Table (Tokyo Night)")
			},
		},
		{
			Filename: "loading-animations.png",
			Section:  "loading",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("Loading & Motion (Catppuccin Mocha) - 12 GPU vector spinners, shimmer skeletons & container overlay")
			},
		},
		{
			Filename: "tree-icons.png",
			Section:  "tree_icons",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("Dashed Tree Connector Rails, Breadcrumbs & 79 Pure-Path Vector Icons")
			},
		},
		{
			Filename: "kanban-board.png",
			Section:  "kanban",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("Interactive Drag-and-Drop Kanban Board with WIP Limits & Priority Stripes")
			},
		},
		{
			Filename: "markdown-studio.png",
			Section:  "markdown",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("Markdown Studio (Catppuccin Mocha) - CommonMark + GFM Live Split Editor & HTML Export")
			},
		},
		{
			Filename: "inspector-devtools.png",
			Section:  "devtools",
			Theme:    "Tokyo Night",
			Prepare: func(app *showcaseState) {
				app.statusToast.Set("LCS DiffViewer (Unified/Split), JSONTree, PropertyGrid, 2D ColorPicker & OS Dropzone")
			},
		},
		{
			Filename: "split-layout.png",
			Section:  "split",
			Theme:    "Nord",
			Prepare: func(app *showcaseState) {
				app.splitTree.Split("workspace-1", "workspace-2", layout.SplitRight)
				app.splitTree.Split("workspace-2", "workspace-3", layout.SplitDown)
				app.splitTree.ActivePaneID.Set("workspace-2")
				app.statusToast.Set("4-Directional Recursive Split-Pane Tree (Nord)")
			},
		},
		{
			Filename: "theme-editor.png",
			Section:  "theme",
			Theme:    "Dracula",
			Prepare: func(app *showcaseState) {
				app.themeEditor.SelectedSlot.Set(4)
				app.statusToast.Set("OKLab Theme Engine & 16-Color ANSI Theme Editor (Dracula)")
			},
		},
		{
			Filename: "keymap-studio.png",
			Section:  "keymap",
			Theme:    "Catppuccin Mocha",
			Prepare: func(app *showcaseState) {
				app.keys.StatusMsg.Set("Saved shortcut Ctrl+K -> command_palette")
				app.statusToast.Set("Interactive Keybinding Studio with Live Capture & Conflict Detection")
			},
		},
	}

	const (
		shotW = 1280
		shotH = 800
		scale = float32(1.5)
	)

	for _, sp := range specs {
		app := newShowcaseState()
		app.themeMgr.SetByName(sp.Theme)
		app.activeSection.Set(sp.Section)
		if sp.Prepare != nil {
			sp.Prepare(app)
		}

		img := ui.Render(func() {
			app.renderRootView()
		}, shotW, shotH, scale)

		dest := filepath.Join(outDir, sp.Filename)
		f, err := os.Create(dest)
		if err != nil {
			return fmt.Errorf("create %s: %w", dest, err)
		}
		if err := png.Encode(f, img); err != nil {
			_ = f.Close()
			return fmt.Errorf("encode %s: %w", dest, err)
		}
		if err := f.Close(); err != nil {
			return fmt.Errorf("close %s: %w", dest, err)
		}
		fmt.Printf("Rendered %s (%dx%d)\n", dest, img.Bounds().Dx(), img.Bounds().Dy())
	}
	return nil
}
