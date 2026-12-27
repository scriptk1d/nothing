# nothing

[![CI](https://github.com/scriptk1d/nothing/actions/workflows/ci.yml/badge.svg)](https://github.com/scriptk1d/nothing/actions/workflows/ci.yml)

Reusable, 100% pure-Go (`CGO_ENABLED=0`) native GPU UI component library extracted from [scriptk1d/myterm](https://github.com/scriptk1d/myterm) and built on [MyGo](https://github.com/egoist/mygo).

`nothing` packages the visual primitives, OKLab theme engine, 16-color theme editor, interactive topology studio, command palette controller, keybinding studio, tree connector rails, and recursive split-pane layout engine from `myterm` into cleanly decoupled, zero-CGO Go packages with minimal external dependencies (`github.com/egoist/mygo` only).

## Showcase Gallery

All screenshots below are rendered directly by `examples/showcase` (`CGO_ENABLED=0 go run ./examples/showcase -screenshots docs/screenshots`).

### Topology Studio (Dark & Light OKLab Derivation)

| Catppuccin Mocha (Dark + Inspector) | Catppuccin Latte (Light) |
| --- | --- |
| ![Topology Studio Dark](docs/screenshots/topology-dark.png) | ![Topology Studio Light](docs/screenshots/topology-light.png) |

### Design System Controls, Inputs, Modals & Sortable Table

![Controls and Sortable Table](docs/screenshots/controls-table.png)

### Tree Connector Rails, Breadcrumbs & 78 Vector Icons

![Tree Rails and Vector Icons](docs/screenshots/tree-icons.png)

### 4-Directional Recursive Split Layout

![Split Layout](docs/screenshots/split-layout.png)

### OKLab Theme Engine & 16-Color ANSI Editor

![16-Color Theme Editor](docs/screenshots/theme-editor.png)

### Keybinding Studio (Live Capture & Conflict Detection)

![Keybinding Studio](docs/screenshots/keymap-studio.png)

## Package Architecture

```
github.com/scriptk1d/nothing
├── nothing.go          Root facade (BindThemeAndZoom, constructors)
├── theme/              OKLab UI theme derivation, 600+ built-in schemes, JSON/TOML/Ghostty parsers & 16-color editor UI
├── topology/           Interactive infinite-canvas DAG & network topology studio
├── components/         Buttons, cards, badges, modals, ISO 9241-115 inputs, sortable headers, UI zoom
├── icons/              78 crisp 16x16 pure-path vector SVG icons
├── tree/               GPU dashed parent-child rails, double-click tracker, drill-down breadcrumbs
├── layout/             Recursive 4-directional split-pane tree with non-destructive zoom
├── keymap/             Cross-platform shortcut parser, conflict detector, reactive Registry & live-recording Studio UI
├── palette/            Reusable Command Palette controller & instant built-in theme switcher entries
├── docs/screenshots/   Rendered showcase screenshots
└── examples/showcase/  Runnable desktop demo combining all packages (plus -screenshots renderer)
```

Dependency direction is strictly acyclic:

- `icons` -> `mygo/ui`
- `theme` -> `mygo/style`, `mygo/ui`
- `tree` -> `icons`, `mygo/style`, `mygo/ui`
- `layout` -> `mygo/style`, `mygo/ui`
- `components` -> `icons`, `mygo`, `mygo/style`, `mygo/ui`
- `keymap` -> `components`, `mygo/style`, `mygo/ui`
- `palette` -> `theme`, `mygo/ui`, `mygo/ui/command`
- `topology` -> `components`, `icons`, `mygo/style`, `mygo/ui`
- `nothing` (root facade) -> `theme`, `components`, `layout`, `topology`, `keymap`, `palette`

## Installation

```bash
go get github.com/scriptk1d/nothing@v0.1.0
```

## Quick Start

### 1. Bootstrap Theme & Global UI Zoom

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/scriptk1d/nothing"
	"github.com/scriptk1d/nothing/components"
)

func main() {
	themeMgr := nothing.NewThemeManager("Catppuccin Mocha")
	zoomCtrl := nothing.NewZoomController(100)

	mygo.App.OnReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "My App",
			Width:  1280,
			Height: 800,
			Page:   components.BuildWindowPageOptions(false),
			Content: ui.View(func() {
				nothing.BindThemeAndZoom(themeMgr, zoomCtrl)
				// Render your application here.
			}),
		})
	})
	mygo.App.Run()
}
```

### 2. OKLab Theme Engine & 16-Color Editor (`theme`)

- Switch live between 600+ built-in dark and light schemes (`theme.List()`, `theme.Featured()`):
  ```go
  themeMgr.SetByName("Tokyo Night")
  ```
- Import custom Ghostty / iTerm2 / TOML / JSON palettes:
  ```go
  spec, err := theme.ParseFlexible(rawText)
  if err == nil {
      themeMgr.SetPalette(spec.ToPaletteTheme())
  }
  ```
- Mount the visual 16-color theme editor with 1-click preset cloning, 2x8 ANSI swatch painting, and live preview:
  ```go
  ed := nothing.NewThemeEditorState()
  theme.RenderEditor(themeMgr, ed, theme.EditorOptions{
      OnApply: func(spec theme.CustomSpec) { /* persist spec */ },
  })
  ```
- Every derived `*ui.Theme` automatically computes surface, hover, pressed, border, muted text, and WCAG-checked accent contrast in OKLab space, while preserving `Spacing = 3.5` so MyGo popups, dropdowns, and dialogs retain compact desktop proportions.

### 3. Interactive Topology Studio (`topology`)

`topology` combines layered multi-column DAG auto-layout with an infinite dot-grid GPU canvas (drag-to-pan, Ctrl/Cmd+Wheel cursor-anchored zoom, draggable nodes, cubic Bezier curves with distributed fan-out/fan-in ports, same-column bypass routing, floating legend & zoom bar, and a collapsible right-side Inspector):

```go
st := topology.NewState()
graph := topology.Graph{
	Nodes: []topology.Node{
		{ID: "edge", Column: 0, Domain: "core", Title: "Edge Gateway", Address: "10.0.0.1", Badge: "GW", Status: topology.StatusOnline, LatencyText: "1 ms"},
		{ID: "api", Column: 1, Domain: "svc", Title: "Orders API", Address: "10.0.1.12:8080", Badge: "HTTP", Status: topology.StatusOnline, LatencyText: "6 ms"},
	},
	Edges: []topology.Edge{
		{ID: "e1", FromID: "edge", ToID: "api", Label: "gRPC", Active: true, Domain: "svc"},
	},
}
topology.LayoutLayered(&graph, topology.DefaultLayoutOptions())
st.FitToGraph(graph, false)

cfg := topology.DefaultConfig("Service Topology")
cfg.RootNodeID = "edge"
cfg.ColumnTitles = []string{"Ingress", "Services", "Workers", "Storage"}
cfg.Scopes = []topology.ScopeOption{
	{Key: "all", Label: "All"},
	{Key: "svc", Label: "Services"},
}
topology.Render(graph, st, cfg)
```

### 4. Command Palette (`palette`) & Keybinding Studio (`keymap`)

```go
cmdPalette := nothing.NewPaletteController()
keys := nothing.NewKeymapRegistry([]keymap.ActionSpec{
	{ID: "command_palette", Label: "Command Palette", DefaultBinding: "Ctrl+K"},
})

palette.Mount(cmdPalette, func() []palette.Entry {
	return palette.ThemeEntries(themeMgr, false) // Instant live search over all built-in themes
}, nil)

// Render interactive live key-recorder & conflict detector:
keymap.RenderStudio(keys, keymap.StudioOptions{})
```

### 5. Design System Controls (`components`), Tree Rails (`tree`) & Split Panes (`layout`)

- **Button hierarchy**:
  - Modal footers (`28px` height): `PrimaryButton`, `SecondaryButton`, `DangerButton`
  - Dense toolbars (`24px` height): `PrimaryButtonSM`, `SecondaryButtonSM`, `DangerButtonSM`, `ChipButton`, `GhostIconButton`
  - Status bars (`21px` height): `GhostPillButton`, `GhostIconTextPillButton`
- **Surfaces & modals**: `Card`, `SectionHeader`, `StatusBadge`, `ApplyCompactDialogPanelStyle`, `ModalBackdropColor`, `RenderEmptyState`
- **ISO 9241-115 ergonomic inputs**: `InfoHelpPopover` (progressive disclosure without text walls), `SearchInput` (Esc-to-clear + 1-click clear button), `PasswordInput` (inline eye reveal toggle)
- **Tables & Zoom**: `CycleSortColumn`, `SortableHeaderCell`, `ZoomController` (`Step`, `Reset`, `PopulateMenu`)
- **Tree rails**: Precompute comparable `tree.RailMeta` via `tree.ComputeRails(depths)` so virtualized `ui.List` rows preserve identity across expand/collapse and double-click gestures, then paint GPU dashed rails with `tree.PaintDashedRails(p, r, rail)`.
- **Split panes**: Manage recursive 4-directional splits (`SplitUp`, `SplitDown`, `SplitLeft`, `SplitRight`), non-destructive single-pane maximize (`ToggleZoom`), and drag-to-snap auto-collapse (`SnapCollapse = true`) via `layout.SplitTree`.

## Usage Recommendations & Best Practices

1. **Always use semantic palette tokens (`s.Palette.*`)**: Never hardcode dark/light hex colors for backgrounds, surfaces, borders, or text—otherwise live switching between dark themes (`Catppuccin Mocha`) and light themes (`Catppuccin Latte`) will break contrast.
2. **Use `Peek()` in event handlers, `Get()` in reactive scopes**: Inside `OnClick`, `OnPointer`, `OnKey`, and `OnScroll` callbacks, read signals with `.Peek()` to avoid accidental reactive subscriptions. Reserve `.Get()` for `ui.Dynamic` and `ui.Effect`.
3. **Keep topology as a unified Main View**: For multi-domain graphs, mount a single `topology.Render` tab or pane with scope pills (`cfg.Scopes`) instead of scattering mini-diagrams or repetitive badges across sidebar rows.
4. **Use `ui.NewSignalFunc` for non-comparable values**: When storing maps or slices in MyGo signals (such as `topology.State.NodeOffsets` or `keymap.Registry.Overrides`), initialize them with `ui.NewSignalFunc(val, nil)` so updates trigger reliably.
5. **Respect `Spacing = 3.5` in custom themes**: MyGo scales built-in popup/menu metrics proportionally to `Theme.Spacing / 4.0`. Setting `Spacing` too small clamps dropdown widths; `theme.DeriveUITheme` already calibrates this value.

## Build & Verification

```bash
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test -count=1 -v ./...
CGO_ENABLED=0 go run ./examples/showcase
CGO_ENABLED=0 go run ./examples/showcase -screenshots docs/screenshots
```

## License

Dual-licensed under `MIT AND LicenseRef-MITNC-1.0` (MIT License and MIT + NO CLAUDE License 1.0; see `LICENSE`). Built-in color schemes in `theme/builtin_themes.go` originate from `iTerm2-Color-Schemes` under the MIT License.
