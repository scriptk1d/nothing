# nothing

[![CI](https://github.com/scriptk1d/nothing/actions/workflows/ci.yml/badge.svg)](https://github.com/scriptk1d/nothing/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/scriptk1d/nothing.svg)](https://pkg.go.dev/github.com/scriptk1d/nothing)
[![License](https://img.shields.io/badge/license-MIT%20AND%20MITNC--1.0-blue.svg)](LICENSE)

A **100% pure-Go (`CGO_ENABLED=0`)**, **zero-coupled atomic** desktop UI component library for [MyGo](https://github.com/egoist/mygo).

- **Atomic Imports & Zero Sibling Coupling**: Every one of the **37 atomic subpackages** (`button`, `badge`, `card`, `input`, `feedback`, `loading`, `dialog`, `table`, `zoom`, `icons`, `theme`, `palette`, `keymap`, `layout`, `tree`, `window`, `datetime`, `chart`, `panel`, `code`, `kanban`, `colorpicker`, `inspector`, `markdown`, `explorer`, `form`, `transfer`, `hexview`, `topology`) imports **zero** other `nothing/*` packages (enforced by AST unit tests and CI). Import a single primitive or studio without pulling 617 color schemes, 79 icons, or unrelated widgets into your binary.
- **Zero Domain Coupling**: Sole direct dependency is `github.com/egoist/mygo`.

---

## Screenshots

Every screenshot below is rendered directly from [`examples/showcase`](./examples/showcase) in CI using MyGo's renderer at 1920x1200 (1.5x Retina).

### Overview Dashboard (`examples/showcase`, Catppuccin Mocha)

![Overview Dashboard](docs/screenshots/overview-dashboard.png)

### Online Updater, Modular Workbench Shell & App Platform (`updater` · `workbench` · `lockscreen` · `conflict` · `autostart`)

![App Platform](docs/screenshots/app-platform.png)

### Topology — Dark & Light (`nothing/topology`, Catppuccin Mocha / Catppuccin Latte)

<table>
  <tr>
    <td><img src="docs/screenshots/topology-dark.png" alt="Topology Dark" /></td>
    <td><img src="docs/screenshots/topology-light.png" alt="Topology Light" /></td>
  </tr>
  <tr>
    <td align="center"><b>Catppuccin Mocha</b> — Sugiyama DAG diagram editor: LR/TB auto-layout, auto-framed groups, arrow-key nudging, 4-side port routing, SmoothStep edges, MiniMap, vector SVG export &amp; JSON modal</td>
    <td align="center"><b>Catppuccin Latte</b> — automatic OKLab light-theme contrast &amp; surface derivation</td>
  </tr>
</table>

### Dual-Pane File Explorer & Transfer Queue (`explorer` · `transfer`) and Schema Form Wizard & HexView (`form` · `hexview`)

<table>
  <tr>
    <td><img src="docs/screenshots/files-transfers.png" alt="Commander Dual-Pane File Explorer and Transfer Queue" /></td>
    <td><img src="docs/screenshots/forms-hexview.png" alt="Schema Form Wizard and Binary HexView Inspector" /></td>
  </tr>
  <tr>
    <td align="center"><b>Files &amp; Transfers</b> (Tokyo Night) — Commander dual-pane VFS/OS file browser with cross-pane drag-copy, history, List/Grid modes &amp; live throughput/ETA transfer queue</td>
    <td align="center"><b>Forms &amp; HexView</b> (Catppuccin Mocha) — Declarative conditional <code>VisibleWhen</code> form wizard beside a virtualized 16-byte/row Hex + ASCII &amp; Little/Big-Endian inspector</td>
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

### GPU Vector Loading Animations, Shimmer Skeletons & Overlays (`nothing/loading` · `button` · `feedback`, Catppuccin Mocha)

![Loading Animations and Shimmer Skeletons](docs/screenshots/loading-animations.png)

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

All **37 atomic packages** below depend **only** on `github.com/egoist/mygo` and the Go standard library — never on each other:

| Atomic Import Path | Category | Key Exports |
| :--- | :--- | :--- |
| `github.com/scriptk1d/nothing/ui` | Core SDK | Zero-overhead reactive `Signal`, `Memo`, `Watch`, layout containers (`Row`, `Column`, `Box`, `List`, `Show`, `Dynamic`), vector `SVG`/`Bitmap` & headless `NewTester` |
| `github.com/scriptk1d/nothing/style` | Core SDK | Zero-overhead layout, typography, border, shadow, color & `Palette` styling primitives |
| `github.com/scriptk1d/nothing/desktop` | Core SDK | Application lifecycle (`App`), native `Window`, zero-flash floating `NewPanelWindow` & `PanelPresenter` (X11/Wayland/Windows/macOS), `Tray`, `Menu`, `GlobalShortcut`, `Clipboard`, `Screen`, `Shell` & `Dialog` |
| `github.com/scriptk1d/nothing/button` | Primitive | `Render`, `Options` (with animated `Loading` & `LoadingLabel`), `Loading`, `Primary`, `PrimarySM`, `Secondary`, `SecondarySM`, `Danger`, `DangerSM`, `Chip`, `GhostIcon`, `GhostPill`, `GhostIconTextPill` |
| `github.com/scriptk1d/nothing/badge` | Primitive | `Tone`, `ToneColor`, `Status`, `Pill`, `Avatar` |
| `github.com/scriptk1d/nothing/card` | Primitive | `Card`, `Header`, `Divider`, `Metric` |
| `github.com/scriptk1d/nothing/input` | Primitive | `Search`, `Text`, `Password`, `Select`, `Slider`, `NumberStepper`, `TagInput`, `RadioGroup`, `Dropzone` (OS file drop), `Switch`, `Checkbox`, `Segmented`, `Field` |
| `github.com/scriptk1d/nothing/feedback` | Primitive | `Alert`, `ToastManager`, `RenderToastViewport`, `Progress`, `ProgressIndeterminate`, `Spinner`, `InfoPopover`, `EmptyState`, `Skeleton` (shimmer) |
| `github.com/scriptk1d/nothing/loading` | Motion & Feedback | 12 GPU vector spinners (`All`, `Render`, `Spinner`/`Ring`, `Conic`, `Spokes`, `DualOrbit`, `DotsBounce`, `DotsPulse`, `BarsWave`, `Ripple`, `Orbit`, `Grid`, `Radar`, `Morph`), `Bar` (indeterminate & shimmer), `Skeleton` / `SkeletonCard`, `Inline`, `Overlay` |
| `github.com/scriptk1d/nothing/dialog` | Primitive | `Render`, `Config`, `BackdropColor`, `ApplyPanelStyle` |
| `github.com/scriptk1d/nothing/table` | Data | `Render[T]` (`ui.List` virtualized 10k+ rows, memoized sort, `FillHeight`, multi-select, resizable columns, pagination), `PaginateRows[T]`, `ExportCSV[T]`, `SortRows[T]`, `SortableHeader` |
| `github.com/scriptk1d/nothing/zoom` | Chrome | `Controller`, `New`, `Bind`, `ParsePct`, `FormatMultiplier`, `BuildPageOptions` |
| `github.com/scriptk1d/nothing/icons` | Assets | 79 pure-path 16x16 vector SVG icons (`All()`, `Close`, `Search`, `Command`, `Globe`, ...) |
| `github.com/scriptk1d/nothing/theme` | Studio | `Manager` (`SetRadius` `0px`/`4px`/`8px` global `RadiusTokens`), `NewManager`, `Bind`, `DeriveUITheme`, `List` (617 schemes), `RenderEditor` |
| `github.com/scriptk1d/nothing/palette` | Studio | `Controller`, `Mount`, `ThemeSource` (structural interface), `ThemeEntries` |
| `github.com/scriptk1d/nothing/keymap` | Studio | `Parse`, `Canonical`, `DetectConflicts`, `Registry`, `RenderStudio` (live search + recorder) |
| `github.com/scriptk1d/nothing/layout` | Workspace | `SplitTree` (`RenderReactive` zero-remount focus, release-gated `SnapCollapse`, `SplitMinSize`), `SplitLeft`/`Right`/`Up`/`Down`, `Swap`, `FocusNext`/`FocusPrev`, `ExportJSON`/`ImportJSON`, `Equalize`, `ToggleZoom` |
| `github.com/scriptk1d/nothing/tree` | Navigation | `ComputeRails`, `PaintDashedRails`, `DoubleClickTracker`, `RenderBreadcrumbBar` |
| `github.com/scriptk1d/nothing/window` | Chrome | `RenderTitleBar`, `Manager` (8-edge resize, Aero `Snap`, `Minimize` dock, `TileGrid`, `DetachWindowOptions` frameless/custom OS `Detach`/`DockBack`, `RegisterDetachedCloser`), `RenderTabStrip` |
| `github.com/scriptk1d/nothing/datetime` | Date & Time | `Calendar`, `DatePicker`, `TimePicker` (24h), `DateRangePicker` (presets & range highlight), `MonthGrid`, `ParseDate` |
| `github.com/scriptk1d/nothing/chart` | Visualization | `Sparkline`, `LineChart` / `AreaChart`, `BarChart`, `StackedBarChart`, `DonutChart`, `Gauge` (240-deg arc), `Heatmap` (2D matrix), `RadarChart` (multi-axis polygon) |
| `github.com/scriptk1d/nothing/panel` | Containers | `Accordion` (single/multi expand), `Drawer` (left/right/bottom slide-over), `Stepper`, `Timeline` |
| `github.com/scriptk1d/nothing/code` | Editor & Logs | `EditorState`, `Editor` & `TextEditor` (GPU multi-line code/text editor with OKLab syntax theme, Find/Replace, Minimap & live `Ln/Col`), `Textarea`, `CodeBlock` (virtualized + OS Copy), `VirtualList` |
| `github.com/scriptk1d/nothing/kanban` | Workspace | `BoardState`, `Render` (native drag-and-drop columns/cards, WIP limit alerts, priority stripes, inline composer) |
| `github.com/scriptk1d/nothing/colorpicker` | Studio | `Render` (2D GPU SV gradient + 360-deg Hue spectrum + hex sync + swatches), `Popover`, `HSVToRGB`/`RGBToHSV` |
| `github.com/scriptk1d/nothing/markdown` | Studio & Docs | CommonMark + GFM `Parse`, `ParseInline`, `ExportHTML`, `ExtractHeadings`, `ToggleTaskLine`, `RenderView` (`Chromeless` & OS Copy), `StudioState`, `RenderStudio` |
| `github.com/scriptk1d/nothing/explorer` | Workspace | `Provider` (`MemoryProvider` & `OSProvider`), `State`, `RenderPane`, `RenderDualPane` (Commander dual-pane drag-copy, breadcrumbs, Back/Forward/Up history, List/Grid modes & inline mkdir) |
| `github.com/scriptk1d/nothing/form` | Data & Wizards | `Schema`, `FieldSpec` (10 field kinds, `VisibleWhen` predicates, live range/regex validators), `State` (`ExportJSON`/`ImportJSON`), `Render`, `RenderWizard` |
| `github.com/scriptk1d/nothing/transfer` | Workspace | `Queue`, `Job`, `ComputeSummary`, `FormatRate`, `FormatETA`, `Render` (filter tabs, progress bars & Pause/Resume/Cancel/Retry/Clear controls) |
| `github.com/scriptk1d/nothing/hexview` | DevTools | `State`, `DecodeAt` (Little/Big-Endian 8/16/32/64-bit, float32/64, binary & UTF-8), `FindPattern`, `ParseOffset`, `Render` (O(visible) 16-byte/row Hex + ASCII inspector) |
| `github.com/scriptk1d/nothing/inspector` | DevTools | `DiffViewer` (virtualized `Unified` & `Split` LCS diff, `FillHeight`), `JSONTree` (virtualized flattened explorer, `FillHeight`), `PropertyGrid` |
| `github.com/scriptk1d/nothing/topology` | Visualization | Sugiyama DAG diagram editor: `Graph`, `Node`, `Edge`, `LayoutLR`/`LayoutTB`, auto-framed `VariantGroup` containers, arrow-key nudging, `ExportSVG`, 4-side `PortSide`, SmoothStep/Bezier edges, MiniMap, JSON/SVG modals, `State`, `Render` |
| `github.com/scriptk1d/nothing/updater` | App Platform | Online GitHub Release checker (`Stable`/`Prerelease`, SemVer 2.0, HTML fallback), `ParseConciseChangelog`, `DetectRuntimeEnvironment`, SHA-256 + Ed25519 streaming `DownloadUpdate`, atomic `ApplyUpdate`, `Controller`, `RenderCard`, `RenderBanner` |
| `github.com/scriptk1d/nothing/workbench` | App Platform | Modular 5-zone app shell & type-safe capability kernel (`Module`, `Kernel`, `Provide[T]`/`Use[T]`/`UseAll[T]`, `ScopedStore`, `RunTask`, `RequestClose`, `RenderShell`) |
| `github.com/scriptk1d/nothing/lockscreen` | App Platform | Pure-Go stdlib PBKDF2-HMAC-SHA256 privacy lock screen (`State`, `StageSetup`/`StageLocked`, exponential brute-force cooldown, `CheckIdleTimeout`, `Render`) |
| `github.com/scriptk1d/nothing/conflict` | App Platform | File transfer collision resolver (`BatchSession`, `SuggestUniqueName`, `ModalState`, `Prompt`/`OpenPrompt`, `RenderModal`) |
| `github.com/scriptk1d/nothing/autostart` | App Platform | Pure-Go cross-platform Launch-at-Login manager (`EntryLocation`, `IsEnabled`, `Enable`, `Disable`, `SetEnabled` across Linux XDG, macOS LaunchAgent & Windows HKCU Run) |

### Optional Convenience Barrels

| Umbrella Import Path | Purpose |
| :--- | :--- |
| `github.com/scriptk1d/nothing` | Optional root constructors (`NewThemeManager`, `NewTopologyState`, `NewExplorerState`, `NewFormState`, `NewTransferQueue`, `NewHexViewState`, ...) & `BindThemeAndZoom` |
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
	"github.com/scriptk1d/nothing/desktop"
	s "github.com/scriptk1d/nothing/style"
	"github.com/scriptk1d/nothing/ui"

	"github.com/scriptk1d/nothing/badge"
	"github.com/scriptk1d/nothing/button"
	"github.com/scriptk1d/nothing/card"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/zoom"
)

func main() {
	themeMgr := theme.NewManager("Catppuccin Mocha")
	zoomCtrl := zoom.New(100)

	desktop.App.OnReady(func() {
		desktop.NewWindow(desktop.WindowOptions{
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
	desktop.App.OnWindowAllClosed(func() { desktop.App.Quit() })
	desktop.App.Run()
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

Prebuilt standalone preview executables (no installation required) and source archives are also built automatically on every [GitHub Actions CI run](https://github.com/scriptk1d/nothing/actions/workflows/ci.yml) and attached to [Releases](https://github.com/scriptk1d/nothing/releases):

- **Windows**: `nothing-showcase-windows-amd64.exe` (standalone GUI executable)
- **macOS**: `nothing-showcase-macos` (Universal `arm64` + `x86_64` standalone executable)
- **Linux**: `nothing-showcase-linux-amd64` (standalone `x86_64` executable)
- **Source**: `nothing-source.tar.gz` / `nothing-source.zip` + `SHA256SUMS.txt`

Regenerate all 18 Retina screenshots headlessly:

```bash
CGO_ENABLED=0 go run ./examples/showcase -screenshots docs/screenshots
```

---

## Engineering Recommendations

1. **Prefer atomic imports**: import `nothing/button`, `nothing/table`, `nothing/explorer`, `nothing/topology`, etc. directly rather than umbrella barrels to keep dependency graphs minimal and compile times instant.
2. **Bind theme and zoom atomically**: call `theme.Bind(themeMgr)` and `zoom.Bind(zoomCtrl)` once at the top of your root `ui.View` (or `nothing.BindThemeAndZoom(themeMgr, zoomCtrl)`).
3. **Bridge decoupled packages via structural interfaces**: e.g., `*theme.Manager` satisfies `palette.ThemeSource` automatically (`palette.ThemeEntries(themeMgr, true)`) without `palette` importing `theme`.
4. **Keep `Element.Draw` reactive**: MyGo's `Draw` callbacks do not auto-track signal reads; pair custom canvas painters with `ui.Effect(func() { _ = sig.Get(); el.Repaint() })`.
5. **Use `ui.NewSignalFunc(val, nil)` for slices and maps**: `ui.NewSignal` requires `comparable`.

---

## License

Dual-licensed under **`MIT AND LicenseRef-MITNC-1.0`**. See [`LICENSE`](LICENSE) for full terms.
The generated built-in color scheme table in `theme/builtin_themes.go` preserves its upstream MIT license.
