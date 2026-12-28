# nothing

[![CI](https://github.com/scriptk1d/nothing/actions/workflows/ci.yml/badge.svg)](https://github.com/scriptk1d/nothing/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/scriptk1d/nothing.svg)](https://pkg.go.dev/github.com/scriptk1d/nothing)
[![License](https://img.shields.io/badge/license-MIT%20AND%20MITNC--1.0-blue.svg)](LICENSE)

A **100% pure-Go (`CGO_ENABLED=0`)**, **zero-coupled atomic** desktop UI component library for [MyGo](https://github.com/egoist/mygo).

- **Atomic Imports & Zero Sibling Coupling**: Every one of the **24 atomic subpackages** (`button`, `badge`, `card`, `input`, `feedback`, `dialog`, `table`, `zoom`, `icons`, `theme`, `palette`, `keymap`, `layout`, `tree`, `window`, `datetime`, `chart`, `panel`, `code`, `kanban`, `colorpicker`, `inspector`, `markdown`, `topology`) imports **zero** other `nothing/*` packages (enforced by AST unit tests and CI). Import a single primitive or studio without pulling 617 color schemes, 79 icons, or unrelated widgets into your binary.
- **Zero Domain Coupling**: Sole direct dependency is `github.com/egoist/mygo`.

---

## Screenshots

Every screenshot below is rendered directly from [`examples/showcase`](./examples/showcase) in CI using MyGo's renderer at 1920x1200 (1.5x Retina).

### Overview Dashboard (`examples/showcase`, Catppuccin Mocha)

![Overview Dashboard](docs/screenshots/overview-dashboard.png)

### Topology — Dark & Light (`nothing/topology`, Catppuccin Mocha / Catppuccin Latte)

<table>
  <tr>
    <td><img src="docs/screenshots/topology-dark.png" alt="Topology Dark" /></td>
    <td><img src="docs/screenshots/topology-light.png" alt="Topology Light" /></td>
  </tr>
  <tr>
    <td align="center"><b>Catppuccin Mocha</b> — ReactFlow-aligned diagram editor: LR/TB auto-layout, marquee multi-select, alignment tools, 4-side port routing, SmoothStep edges, snap guides, MiniMap &amp; JSON modal</td>
    <td align="center"><b>Catppuccin Latte</b> — automatic OKLab light-theme contrast &amp; surface derivation</td>
  </tr>
</table>

### GPU Vector Charts & Analytics (`nothing/chart`, Catppuccin Mocha)

![GPU Vector Charts](docs/screenshots/charts-analytics.png)

### Date/Time Pickers, Workflow Panels & Syntax Code (`datetime` · `panel` · `code`, Tokyo Night)

![Date Panels and Code](docs/screenshots/enterprise-widgets.png)

### Windows, Tabs & Floating Sub-Windows (`nothing/window`, Tokyo Night)

![Windows and Floating Sub-Windows](docs/screenshots/windows-floating.png)

### Atomic Controls, ISO 9241-115 Inputs & Generic DataTable (`button` · `badge` · `input` · `feedback` · `table`)

![Controls and Table](docs/screenshots/controls-table.png)

### Tree Rails, Breadcrumbs & Vector Icons (`nothing/tree` + `nothing/icons`)

![Tree Rails and Icons](docs/screenshots/tree-icons.png)

### Markdown Studio (`nothing/markdown`, Catppuccin Mocha)

![Markdown Studio](docs/screenshots/markdown-studio.png)

### Kanban Board (`nothing/kanban`) & DevTools Inspector (`inspector` · `colorpicker`)

<table>
  <tr>
    <td><img src="docs/screenshots/kanban-board.png" alt="Kanban Board" /></td>
    <td><img src="docs/screenshots/inspector-devtools.png" alt="Inspector and ColorPicker" /></td>
  </tr>
  <tr>
    <td align="center"><b>Kanban Board</b> — native drag-and-drop cards, WIP limits &amp; inline composer</td>
    <td align="center"><b>Inspector &amp; ColorPicker</b> — Unified/Split LCS DiffViewer, JSONTree &amp; 2D GPU HSV ColorPicker</td>
  </tr>
</table>

### Split Panes (`nothing/layout`), Theme Studio (`nothing/theme`) & Keymap Studio (`nothing/keymap`)

<table>
  <tr>
    <td><img src="docs/screenshots/split-layout.png" alt="Split Layout" /></td>
    <td><img src="docs/screenshots/theme-editor.png" alt="Theme Editor" /></td>
    <td><img src="docs/screenshots/keymap-studio.png" alt="Keymap Studio" /></td>
  </tr>
  <tr>
    <td align="center"><b>Split Panes</b> (Nord)</td>
    <td align="center"><b>16-Color Theme Editor</b> (Dracula)</td>
    <td align="center"><b>Searchable Keymap Studio</b> (Catppuccin Mocha)</td>
  </tr>
</table>

---

## Atomic Packages (Zero Sibling Coupling)

All **24 atomic packages** below depend **only** on `github.com/egoist/mygo` and the Go standard library — never on each other:

| Atomic Import Path | Category | Key Exports |
| :--- | :--- | :--- |
| `github.com/scriptk1d/nothing/button` | Primitive | `Render`, `Options`, `Primary`, `PrimarySM`, `Secondary`, `SecondarySM`, `Danger`, `DangerSM`, `Chip`, `GhostIcon`, `GhostPill`, `GhostIconTextPill` |
| `github.com/scriptk1d/nothing/badge` | Primitive | `Tone`, `ToneColor`, `Status`, `Pill`, `Avatar` |
| `github.com/scriptk1d/nothing/card` | Primitive | `Card`, `Header`, `Divider`, `Metric` |
| `github.com/scriptk1d/nothing/input` | Primitive | `Search`, `Text`, `Password`, `Select`, `Slider`, `NumberStepper`, `TagInput`, `RadioGroup`, `Dropzone` (OS file drop), `Switch`, `Checkbox`, `Segmented`, `Field` |
| `github.com/scriptk1d/nothing/feedback` | Primitive | `Alert`, `ToastManager`, `RenderToastViewport`, `Progress`, `InfoPopover`, `EmptyState`, `Skeleton` |
| `github.com/scriptk1d/nothing/dialog` | Primitive | `Render`, `Config`, `BackdropColor`, `ApplyPanelStyle` |
| `github.com/scriptk1d/nothing/table` | Data | `Render[T]` (multi-select, resizable columns, pagination), `PaginateRows[T]`, `ExportCSV[T]`, `SortRows[T]`, `SortableHeader` |
| `github.com/scriptk1d/nothing/zoom` | Chrome | `Controller`, `New`, `Bind`, `ParsePct`, `FormatMultiplier`, `BuildPageOptions` |
| `github.com/scriptk1d/nothing/icons` | Assets | 79 pure-path 16x16 vector SVG icons (`All()`, `Close`, `Search`, `Command`, `Globe`, ...) |
| `github.com/scriptk1d/nothing/theme` | Studio | `Manager`, `NewManager`, `Bind`, `DeriveUITheme`, `List` (617 schemes), `RenderEditor` |
| `github.com/scriptk1d/nothing/palette` | Studio | `Controller`, `Mount`, `ThemeSource` (structural interface), `ThemeEntries` |
| `github.com/scriptk1d/nothing/keymap` | Studio | `Parse`, `Canonical`, `DetectConflicts`, `Registry`, `RenderStudio` (live search + recorder) |
| `github.com/scriptk1d/nothing/layout` | Workspace | `SplitTree`, `SplitLeft`/`Right`/`Up`/`Down`, `Swap`, `FocusNext`/`FocusPrev`, `ExportJSON`/`ImportJSON`, `Equalize`, `ToggleZoom` |
| `github.com/scriptk1d/nothing/tree` | Navigation | `ComputeRails`, `PaintDashedRails`, `DoubleClickTracker`, `RenderBreadcrumbBar` |
| `github.com/scriptk1d/nothing/window` | Chrome | `RenderTitleBar`, `Manager` (8-edge resize, Aero `Snap` + Snap Layouts picker, `Minimize` dock, `TileGrid`, OS `Detach`/`DockBack`), `RenderTabStrip` (drag reorder & tear-off) |
| `github.com/scriptk1d/nothing/datetime` | Date & Time | `Calendar`, `DatePicker`, `TimePicker` (24h), `DateRangePicker` (presets & range highlight), `MonthGrid`, `ParseDate` |
| `github.com/scriptk1d/nothing/chart` | Visualization | `Sparkline`, `LineChart` / `AreaChart`, `BarChart`, `DonutChart`, `Gauge` (240-deg arc), `Heatmap` (2D matrix) |
| `github.com/scriptk1d/nothing/panel` | Containers | `Accordion` (single/multi expand), `Drawer` (left/right/bottom slide-over), `Stepper`, `Timeline` |
| `github.com/scriptk1d/nothing/code` | Editor & Logs | `Textarea` (line/char metrics), `CodeBlock` (pure-Go lexical syntax highlighter + Copy), `VirtualList` (O(visible) 10k+ rows) |
| `github.com/scriptk1d/nothing/kanban` | Workspace | `BoardState`, `Render` (native drag-and-drop columns/cards, WIP limit alerts, priority stripes, inline composer) |
| `github.com/scriptk1d/nothing/colorpicker` | Studio | `Render` (2D GPU SV gradient + 360-deg Hue spectrum + hex sync + swatches), `Popover`, `HSVToRGB`/`RGBToHSV` |
| `github.com/scriptk1d/nothing/markdown` | Studio & Docs | CommonMark + GFM `Parse`, `ParseInline`, `ExtractHeadings`, `ToggleTaskLine`, `RenderView` (GFM callouts, aligned tables, task checkboxes, copyable code), `StudioState`, `RenderStudio` (`Edit` / `Split` / `Preview` + Explorer + Outline) |
| `github.com/scriptk1d/nothing/inspector` | DevTools | `DiffViewer` (`Unified` & `Split` pure-Go LCS diff), `JSONTree` (collapsible typed explorer), `PropertyGrid` |
| `github.com/scriptk1d/nothing/topology` | Visualization | ReactFlow-aligned diagram editor: `Graph`, `Node`, `Edge`, `LayoutLR`/`LayoutTB`, `EdgeBezier`/`EdgeSmoothStep`/`EdgeStep`/`EdgeStraight`, 4-side `PortSide`, marquee multi-select, snap guides, MiniMap, JSON modal, `State`, `Render` |

### Optional Convenience Barrels

| Umbrella Import Path | Purpose |
| :--- | :--- |
| `github.com/scriptk1d/nothing` | Optional root constructors (`NewThemeManager`, `NewTopologyState`, `NewWindowManager`, ...) & `BindThemeAndZoom` |
| `github.com/scriptk1d/nothing/components` | Backward-compatible barrel re-exporting `button`, `badge`, `card`, `input`, `feedback`, `dialog`, `table`, and `zoom` |

---

## Installation

```bash
go get github.com/scriptk1d/nothing@latest
```

---

## Usage: Pure Atomic Imports (Recommended)

Import only the exact atomic packages your application uses — zero unused themes, icons, or widgets are linked:

```go
package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/badge"
	"github.com/scriptk1d/nothing/button"
	"github.com/scriptk1d/nothing/card"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/zoom"
)

func main() {
	themeMgr := theme.NewManager("Catppuccin Mocha")
	zoomCtrl := zoom.New(100)

	mygo.App.OnReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Atomic nothing app",
			Width:  900,
			Height: 600,
			Page:   zoom.BuildPageOptions(false),
			Content: ui.View(func() {
				theme.Bind(themeMgr)
				zoom.Bind(zoomCtrl)

				ui.Column().Style(s.Padding(16), s.Gap(12)).Children(func() {
					card.Card(func() {
						card.Header(nil, "Service Status", "Zero-coupled atomic primitives", func() {
							badge.Status("HEALTHY", badge.ToneSuccess)
						})
						button.Primary("Switch to Light Theme", func() {
							themeMgr.SetByName("Catppuccin Latte")
						})
					})
				})
			}),
		})
	})
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	mygo.App.Run()
}
```

### Standalone ReactFlow-Style Diagram Editor (`nothing/topology`)

`nothing/topology` is also 100% self-contained and can be imported on its own:

```go
topoState := topology.NewState()
graph := topology.BuildSampleGraph()
topoState.SetGraph(&graph, true)

// Inside your ui.View:
topology.Render(topoState, topology.DefaultConfig())
```

### Run the Full Showcase App

```bash
CGO_ENABLED=0 go run ./examples/showcase
```

Regenerate all 14 Retina screenshots headlessly:

```bash
CGO_ENABLED=0 go run ./examples/showcase -screenshots docs/screenshots
```

---

## Engineering Recommendations

1. **Prefer atomic imports**: import `nothing/button`, `nothing/table`, `nothing/topology`, etc. directly rather than umbrella barrels to keep dependency graphs minimal and compile times instant.
2. **Bind theme and zoom atomically**: call `theme.Bind(themeMgr)` and `zoom.Bind(zoomCtrl)` once at the top of your root `ui.View` (or `nothing.BindThemeAndZoom(themeMgr, zoomCtrl)`).
3. **Bridge decoupled packages via structural interfaces**: e.g., `*theme.Manager` satisfies `palette.ThemeSource` automatically (`palette.ThemeEntries(themeMgr, true)`) without `palette` importing `theme`.
4. **Keep `Element.Draw` reactive**: MyGo's `Draw` callbacks do not auto-track signal reads; pair custom canvas painters with `ui.Effect(func() { _ = sig.Get(); el.Repaint() })`.
5. **Use `ui.NewSignalFunc(val, nil)` for slices and maps**: `ui.NewSignal` requires `comparable`.

---

## License

Dual-licensed under **`MIT AND LicenseRef-MITNC-1.0`**. See [`LICENSE`](LICENSE) for full terms.
The generated built-in color scheme table in `theme/builtin_themes.go` preserves its upstream MIT license.
