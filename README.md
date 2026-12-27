# nothing

Reusable, 100% pure-Go (`CGO_ENABLED=0`) native GPU UI component library extracted from [scriptk1d/myterm](https://github.com/scriptk1d/myterm) and built on [MyGo](https://github.com/egoist/mygo).

`nothing` packages the visual primitives, OKLab theme engine, interactive topology studio, tree connector rails, and recursive split-pane layout engine from `myterm` into cleanly decoupled, zero-CGO Go packages with minimal external dependencies (`github.com/egoist/mygo` only).

## Package Architecture

```
github.com/scriptk1d/nothing
├── nothing.go          Root facade (BindThemeAndZoom, constructors)
├── theme/              OKLab UI theme derivation + 400+ built-in color schemes + JSON/config parsers
├── topology/           Interactive infinite-canvas DAG & network topology studio
├── components/         Buttons, cards, badges, modals, ISO 9241-115 inputs, sortable headers, UI zoom
├── icons/              70+ crisp 16x16 pure-path vector SVG icons
├── tree/               GPU dashed parent-child rails, double-click tracker, drill-down breadcrumbs
├── layout/             Recursive 4-directional split-pane tree with non-destructive zoom
└── examples/showcase/  Runnable desktop demo combining all packages
```

Dependency direction is strictly acyclic:

- `icons` -> `mygo/ui`
- `theme` -> `mygo/style`, `mygo/ui`
- `tree` -> `icons`, `mygo/style`, `mygo/ui`
- `layout` -> `mygo/style`, `mygo/ui`
- `components` -> `icons`, `mygo`, `mygo/style`, `mygo/ui`
- `topology` -> `components`, `icons`, `mygo/style`, `mygo/ui`
- `nothing` (root facade) -> `theme`, `components`, `layout`, `topology`

## Installation

```bash
go get github.com/scriptk1d/nothing@latest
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

### 2. OKLab Theme Engine (`theme`)

- Switch live between 400+ built-in dark and light schemes (`theme.List()`, `theme.Featured()`):
  ```go
  themeMgr.SetByName("Tokyo Night")
  ```
- Import custom Ghostty / iTerm2 / myterm key-value theme files or JSON palettes:
  ```go
  pal, err := theme.Parse(rawBytes)
  if err == nil {
      themeMgr.SetPalette(pal)
  }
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

### 4. Design System Controls (`components`)

- **Button hierarchy**:
  - Modal footers (`28px` height): `PrimaryButton`, `SecondaryButton`, `DangerButton`
  - Dense toolbars (`24px` height): `PrimaryButtonSM`, `SecondaryButtonSM`, `DangerButtonSM`, `ChipButton`, `GhostIconButton`
  - Status bars (`21px` height): `GhostPillButton`, `GhostIconTextPillButton`
- **Surfaces & modals**: `Card`, `SectionHeader`, `StatusBadge`, `ApplyCompactDialogPanelStyle`, `ModalBackdropColor`, `RenderEmptyState`
- **ISO 9241-115 ergonomic inputs**: `InfoHelpPopover` (progressive disclosure without text walls), `SearchInput` (Esc-to-clear + 1-click clear button), `PasswordInput` (inline eye reveal toggle)
- **Tables & Zoom**: `CycleSortColumn`, `SortableHeaderCell`, `ZoomController` (`Step`, `Reset`, `PopulateMenu`)

### 5. Tree Connector Rails (`tree`) & Split Panes (`layout`)

- **Tree rails**: Precompute comparable `tree.RailMeta` via `tree.ComputeRails(depths)` so virtualized `ui.List` rows preserve identity across expand/collapse and double-click gestures, then paint GPU dashed rails with `tree.PaintDashedRails(p, r, rail)`.
- **Split panes**: Manage recursive 4-directional splits (`SplitUp`, `SplitDown`, `SplitLeft`, `SplitRight`), non-destructive single-pane maximize (`ToggleZoom`), and drag-to-snap auto-collapse (`SnapCollapse = true`) via `layout.SplitTree`.

## Usage Recommendations & Best Practices

1. **Always use semantic palette tokens (`s.Palette.*`)**: Never hardcode dark/light hex colors for backgrounds, surfaces, borders, or text—otherwise live switching between dark themes (`Catppuccin Mocha`) and light themes (`Catppuccin Latte`) will break contrast.
2. **Use `Peek()` in event handlers, `Get()` in reactive scopes**: Inside `OnClick`, `OnPointer`, and `OnScroll` callbacks, read signals with `.Peek()` to avoid accidental reactive subscriptions. Reserve `.Get()` for `ui.Dynamic` and `ui.Effect`.
3. **Keep topology as a unified Main View**: For multi-domain graphs, mount a single `topology.Render` tab or pane with scope pills (`cfg.Scopes`) instead of scattering mini-diagrams or repetitive badges across sidebar rows.
4. **Use `ui.NewSignalFunc` for non-comparable values**: When storing maps or slices in MyGo signals (such as `topology.State.NodeOffsets`), initialize them with `ui.NewSignalFunc(val, nil)` so updates trigger reliably.
5. **Respect `Spacing = 3.5` in custom themes**: MyGo scales built-in popup/menu metrics proportionally to `Theme.Spacing / 4.0`. Setting `Spacing` too small clamps dropdown widths; `theme.DeriveUITheme` already calibrates this value.

## Build & Verification

```bash
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test -v ./...
CGO_ENABLED=0 go run ./examples/showcase
```

## License

Dual-licensed under `LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1` (see `LICENSE`). Built-in color schemes in `theme/builtin_themes.go` originate from `iTerm2-Color-Schemes` under the MIT License.
