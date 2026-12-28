// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package nothing provides an optional high-level facade over the pure-Go
// (CGO_ENABLED=0) MyGo GPU UI component library.
//
// Every UI primitive and studio in nothing is engineered for atomic, zero-coupled
// imports — each of the 29 atomic subpackages imports zero other nothing/* packages:
//   - github.com/scriptk1d/nothing/button      (3-tier 28px/24px/21px buttons, loading state, chips & ghost icons)
//   - github.com/scriptk1d/nothing/badge       (Status badges, tinted pills & initials avatars)
//   - github.com/scriptk1d/nothing/card        (Surface cards, section headers, KPI metrics & dividers)
//   - github.com/scriptk1d/nothing/input       (Search, text, password, select, slider, stepper, tags, radio & dropzone)
//   - github.com/scriptk1d/nothing/feedback    (Alerts, stacked toasts, progress bars, spinners, popovers, empty states & shimmer skeletons)
//   - github.com/scriptk1d/nothing/loading     (12 GPU vector loading animations, indeterminate/shimmer bars, skeletons & overlays)
//   - github.com/scriptk1d/nothing/dialog      (Modal backdrop/panel chrome & declarative modal dialog)
//   - github.com/scriptk1d/nothing/table       (Sortable/resizable headers, multi-select, pagination, CSV export & DataTable[T])
//   - github.com/scriptk1d/nothing/zoom        (Stepped interface zoom controller & page options)
//   - github.com/scriptk1d/nothing/icons       (79 pure-path 16x16 vector SVG icons)
//   - github.com/scriptk1d/nothing/theme       (OKLab UI theme derivation, 617 schemes & 16-color editor)
//   - github.com/scriptk1d/nothing/palette     (Command Palette controller & structural ThemeSource adapter)
//   - github.com/scriptk1d/nothing/keymap      (Shortcut parser, conflict detector & searchable recording studio)
//   - github.com/scriptk1d/nothing/layout      (4-directional split-pane tree with Swap, FocusNext & JSON persistence)
//   - github.com/scriptk1d/nothing/tree        (GPU dashed parent-child rails & drill-down breadcrumbs)
//   - github.com/scriptk1d/nothing/window      (Frameless titlebar, 8-edge resize, Aero Snap, OS detach & tear-off tab strip)
//   - github.com/scriptk1d/nothing/datetime    (Calendar grid, DatePicker, 24h TimePicker & DateRangePicker)
//   - github.com/scriptk1d/nothing/chart       (GPU Sparkline, Line/Area, Bar, StackedBar, Donut, Gauge, Heatmap & RadarChart)
//   - github.com/scriptk1d/nothing/panel       (Accordion, slide-over Drawer, workflow Stepper & activity Timeline)
//   - github.com/scriptk1d/nothing/code        (Multi-line Textarea, syntax-highlighted CodeBlock & O(visible) VirtualList)
//   - github.com/scriptk1d/nothing/kanban      (Drag-and-drop Kanban board with WIP limits, priorities & inline composer)
//   - github.com/scriptk1d/nothing/colorpicker (2D GPU Saturation-Value canvas, 360-deg Hue bar, swatches & Popover)
//   - github.com/scriptk1d/nothing/inspector   (Unified/Split LCS DiffViewer, collapsible JSONTree & PropertyGrid)
//   - github.com/scriptk1d/nothing/markdown    (CommonMark + GFM AST parser, HTML exporter, GPU previewer & Split Studio)
//   - github.com/scriptk1d/nothing/explorer    (Single & Commander dual-pane virtual file browser with VFS/OS providers)
//   - github.com/scriptk1d/nothing/form        (Declarative schema-driven form builder, live validator & multi-step wizard)
//   - github.com/scriptk1d/nothing/transfer    (File transfer & background task queue with throughput, ETA & lifecycle controls)
//   - github.com/scriptk1d/nothing/hexview     (Virtualized 16-byte/row Hex + ASCII inspector & Little/Big-Endian interpreter)
//   - github.com/scriptk1d/nothing/topology    (ReactFlow-aligned Sugiyama DAG diagram editor, SVG exporter & Inspector)
package nothing

import (
	"github.com/scriptk1d/nothing/explorer"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/form"
	"github.com/scriptk1d/nothing/hexview"
	"github.com/scriptk1d/nothing/keymap"
	"github.com/scriptk1d/nothing/layout"
	"github.com/scriptk1d/nothing/markdown"
	"github.com/scriptk1d/nothing/palette"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/topology"
	"github.com/scriptk1d/nothing/transfer"
	"github.com/scriptk1d/nothing/window"
	"github.com/scriptk1d/nothing/zoom"
)

// Version is the semantic release version of the nothing UI component library.
const Version = "v0.4.1"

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
func NewZoomController(initialPct int) *zoom.Controller {
	return zoom.New(initialPct)
}

// NewSplitTree creates a recursive 4-directional split-pane controller starting with initialPaneID.
func NewSplitTree(initialPaneID string) *layout.SplitTree {
	return layout.NewSplitTree(initialPaneID)
}

// NewTopologyState initializes reactive camera, selection, filter, and drag state for a topology canvas.
func NewTopologyState() *topology.State {
	return topology.NewState()
}

// NewMarkdownStudioState creates reactive editor, explorer, and outline state for a single Markdown document.
func NewMarkdownStudioState(initialMarkdown string) *markdown.StudioState {
	return markdown.NewStudioState(initialMarkdown)
}

// NewMarkdownStudioStateWithDocs creates a multi-document Markdown Studio state.
func NewMarkdownStudioStateWithDocs(docs []markdown.DocumentItem, activeID string) *markdown.StudioState {
	return markdown.NewStudioStateWithDocs(docs, activeID)
}

// NewExplorerState creates a virtual file browser pane state backed by provider.
func NewExplorerState(id string, provider explorer.Provider, initialDir string) *explorer.State {
	return explorer.NewState(id, provider, initialDir)
}

// NewFormState constructs reactive signals and live validators for a declarative form Schema.
func NewFormState(schema form.Schema) *form.State {
	return form.NewState(schema)
}

// NewTransferQueue creates a reactive transfer and background job queue.
func NewTransferQueue(initial ...transfer.Job) *transfer.Queue {
	return transfer.NewQueue(initial...)
}

// NewHexViewState initializes a virtualized binary Hex + ASCII inspector over data.
func NewHexViewState(data []byte) *hexview.State {
	return hexview.NewState(data)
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

// NewToastManager creates a reactive stacked toast notification manager.
func NewToastManager(maxVisible int) *feedback.ToastManager {
	return feedback.NewToastManager(maxVisible)
}

// BindThemeAndZoom wires a theme.Manager and zoom.Controller to the active MyGo ui.Context
// inside a root ui.View. For atomic usage without importing root nothing, call
// theme.Bind(themeMgr) and zoom.Bind(zoomCtrl) directly.
func BindThemeAndZoom(themeMgr *theme.Manager, zoomCtrl *zoom.Controller) {
	theme.Bind(themeMgr)
	zoom.Bind(zoomCtrl)
}
