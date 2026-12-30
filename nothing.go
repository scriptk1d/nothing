// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package nothing provides an optional high-level facade over the pure-Go
// (CGO_ENABLED=0) atomic desktop UI and application platform library.
//
// Every UI primitive, studio, and host package in nothing is engineered for atomic,
// zero-coupled imports -- each of the 37 atomic subpackages imports zero other
// nothing/* packages:
//   - github.com/scriptk1d/nothing/ui          (Reactive signals, memos, layout containers, widgets, SVG/Bitmap & headless Tester)
//   - github.com/scriptk1d/nothing/style       (Layout, typography, color, border, shadow & theme Palette styling primitives)
//   - github.com/scriptk1d/nothing/desktop     (Application lifecycle, native windows, zero-flash floating panels, tray, global shortcuts, clipboard, screen, shell & dialogs)
//   - github.com/scriptk1d/nothing/button      (3-tier 28px/24px/21px buttons, loading state, chips & ghost icons)
//   - github.com/scriptk1d/nothing/badge       (Status badges, tinted pills & initials avatars)
//   - github.com/scriptk1d/nothing/card        (Surface cards, section headers, KPI metrics & dividers)
//   - github.com/scriptk1d/nothing/input       (GPU-animated Switch, Search, Text, Password, Select, Slider, Stepper, Tags, Radio & Dropzone)
//   - github.com/scriptk1d/nothing/feedback    (Alerts, stacked toasts, progress bars, spinners, popovers, empty states & shimmer skeletons)
//   - github.com/scriptk1d/nothing/loading     (12 GPU vector loading animations, indeterminate/shimmer bars, skeletons & overlays)
//   - github.com/scriptk1d/nothing/dialog      (DialogBase modal backdrop/panel chrome with Esc dismiss & focus trapping)
//   - github.com/scriptk1d/nothing/table       (Virtualized sortable/resizable tables, multi-select, pagination, CSV export & DataTable[T])
//   - github.com/scriptk1d/nothing/zoom        (Stepped interface zoom controller & page options)
//   - github.com/scriptk1d/nothing/icons       (79 pure-path 16x16 vector SVG icons)
//   - github.com/scriptk1d/nothing/theme       (OKLab UI theme derivation, global RadiusSM/MD/LG tokens, 617 schemes & 16-color editor)
//   - github.com/scriptk1d/nothing/palette     (Command Palette controller & structural ThemeSource adapter)
//   - github.com/scriptk1d/nothing/keymap      (Shortcut parser, conflict detector, reactive BindShortcuts & recording studio)
//   - github.com/scriptk1d/nothing/layout      (4-directional split-pane tree with focus-preserving RenderReactive, Swap & JSON persistence)
//   - github.com/scriptk1d/nothing/tree        (GPU dashed parent-child rails & drill-down breadcrumbs)
//   - github.com/scriptk1d/nothing/window      (Frameless titlebar, 8-edge resize, Aero Snap, DetachWindowOptions & tear-off tab strip)
//   - github.com/scriptk1d/nothing/datetime    (Calendar grid, DatePicker, 24h TimePicker & DateRangePicker)
//   - github.com/scriptk1d/nothing/chart       (GPU Sparkline, Line/Area, Bar, StackedBar, Donut, Gauge, Heatmap & RadarChart)
//   - github.com/scriptk1d/nothing/panel       (Accordion, Esc-dismissable slide-over Drawer, workflow Stepper & activity Timeline)
//   - github.com/scriptk1d/nothing/code        (Encapsulated GPU Editor/TextEditor, Buffer/DiffView, Textarea, virtualized CodeBlock & VirtualList)
//   - github.com/scriptk1d/nothing/kanban      (Drag-and-drop Kanban board with WIP limits, priorities & inline composer)
//   - github.com/scriptk1d/nothing/colorpicker (2D GPU Saturation-Value canvas, 360-deg Hue bar, swatches & Popover)
//   - github.com/scriptk1d/nothing/inspector   (Virtualized Unified/Split LCS DiffViewer, virtualized JSONTree & PropertyGrid)
//   - github.com/scriptk1d/nothing/markdown    (CommonMark + GFM AST parser, HTML exporter, Chromeless RenderView & Split Studio)
//   - github.com/scriptk1d/nothing/explorer    (Virtualized Single & Commander dual-pane file browser with VFS/OS providers)
//   - github.com/scriptk1d/nothing/form        (Focus-stable declarative schema-driven form builder, validator & multi-step wizard)
//   - github.com/scriptk1d/nothing/transfer    (File transfer & background task queue with throughput, ETA & lifecycle controls)
//   - github.com/scriptk1d/nothing/hexview     (Virtualized 16-byte/row Hex + ASCII inspector & Little/Big-Endian interpreter)
//   - github.com/scriptk1d/nothing/topology    (ReactFlow-aligned Sugiyama DAG diagram editor, SVG exporter & Inspector)
//   - github.com/scriptk1d/nothing/updater     (Online GitHub Release updater, SHA-256/Ed25519 downloader, atomic installer & GPU UI)
//   - github.com/scriptk1d/nothing/workbench   (Modular 5-zone app shell, type-safe capability kernel, scoped store & task tracker)
//   - github.com/scriptk1d/nothing/lockscreen  (Pure-Go PBKDF2-HMAC-SHA256 privacy lock screen, cooldown & idle timeout overlay)
//   - github.com/scriptk1d/nothing/conflict    (File transfer collision resolver, BatchSession policy & interactive GPU modal)
//   - github.com/scriptk1d/nothing/autostart   (Pure-Go cross-platform Launch-at-Login manager for Linux, macOS & Windows)
package nothing

import (
	"github.com/scriptk1d/nothing/code"
	"github.com/scriptk1d/nothing/conflict"
	"github.com/scriptk1d/nothing/explorer"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/form"
	"github.com/scriptk1d/nothing/hexview"
	"github.com/scriptk1d/nothing/keymap"
	"github.com/scriptk1d/nothing/layout"
	"github.com/scriptk1d/nothing/lockscreen"
	"github.com/scriptk1d/nothing/markdown"
	"github.com/scriptk1d/nothing/palette"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/topology"
	"github.com/scriptk1d/nothing/transfer"
	"github.com/scriptk1d/nothing/updater"
	"github.com/scriptk1d/nothing/window"
	"github.com/scriptk1d/nothing/workbench"
	"github.com/scriptk1d/nothing/zoom"
)

// Version is the semantic release version of the nothing UI component library.
const Version = "v0.8.1"

// NewThemeManager creates a reactive theme manager initialized with initialThemeName
// (defaults to "Catppuccin Mocha" when empty or unknown).
func NewThemeManager(initialThemeName string, extraDirs ...string) *theme.Manager {
	return theme.NewManager(initialThemeName, extraDirs...)
}

// NewThemeEditorState initializes reactive draft signals for the 16-color theme editor and importer.
func NewThemeEditorState() *theme.EditorState {
	return theme.NewEditorState()
}

// NewCodeEditorState initializes an encapsulated GPU code/text editor state with undo/redo,
// find/replace, word-wrap, line-number, and minimap controls.
func NewCodeEditorState(initialText string, opts ...code.EditorOptions) *code.EditorState {
	var o code.EditorOptions
	if len(opts) > 0 {
		o = opts[0]
	} else {
		o = code.DefaultEditorOptions("go")
	}
	return code.NewEditorState(initialText, o)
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

// BindThemeAndZoom wires a theme.Manager and zoom.Controller to the active UI context
// inside a root ui.View. For atomic usage without importing root nothing, call
// theme.Bind(themeMgr) and zoom.Bind(zoomCtrl) directly.
func BindThemeAndZoom(themeMgr *theme.Manager, zoomCtrl *zoom.Controller) {
	theme.Bind(themeMgr)
	zoom.Bind(zoomCtrl)
}

// NewUpdaterController creates a reactive online GitHub Release update controller.
func NewUpdaterController(currentVersion string, cfg updater.Config) *updater.Controller {
	return updater.NewController(currentVersion, cfg)
}

// NewWorkbenchKernel builds a modular application shell kernel from spec.
func NewWorkbenchKernel(spec workbench.AppSpec) (*workbench.Kernel, error) {
	return workbench.NewKernel(spec)
}

// NewLockScreenState initializes a pure-Go PBKDF2-HMAC-SHA256 privacy lock screen controller.
func NewLockScreenState() *lockscreen.State {
	return lockscreen.NewState()
}

// NewConflictModalState initializes reactive signals for interactive file collision resolution.
func NewConflictModalState() *conflict.ModalState {
	return conflict.NewModalState()
}
