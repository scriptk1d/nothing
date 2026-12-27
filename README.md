# nothing

[![CI](https://github.com/scriptk1d/nothing/actions/workflows/ci.yml/badge.svg)](https://github.com/scriptk1d/nothing/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/scriptk1d/nothing.svg)](https://pkg.go.dev/github.com/scriptk1d/nothing)
[![License](https://img.shields.io/badge/license-MIT%20AND%20MITNC--1.0-blue.svg)](LICENSE)

A **100% pure-Go (`CGO_ENABLED=0`)**, domain-decoupled desktop UI component library for [MyGo](https://github.com/egoist/mygo), extracted from [scriptk1d/myterm](https://github.com/scriptk1d/myterm).

Zero SSH, terminal, database, or application-specific coupling. Your only direct dependency is `github.com/egoist/mygo`.

---

## Screenshots

Every screenshot below is rendered directly from [`examples/showcase`](./examples/showcase) in CI using MyGo's GPU/CPU renderer at 1920x1200 (1.5x Retina).

### Overview Dashboard (`examples/showcase`, Catppuccin Mocha)

![Overview Dashboard](docs/screenshots/overview-dashboard.png)

### Topology — Dark & Light (`topology`, Catppuccin Mocha / Catppuccin Latte)

<table>
  <tr>
    <td><img src="docs/screenshots/topology-dark.png" alt="Topology Dark" /></td>
    <td><img src="docs/screenshots/topology-light.png" alt="Topology Light" /></td>
  </tr>
  <tr>
    <td align="center"><b>Catppuccin Mocha</b> — 4-level collapsible tree, mid-edge protocol pills, floating HUDs &amp; Node Inspector</td>
    <td align="center"><b>Catppuccin Latte</b> — automatic OKLab light-theme contrast &amp; surface derivation</td>
  </tr>
</table>

### Windows, Tabs & Floating Sub-Windows (`window`, Tokyo Night)

![Windows and Floating Sub-Windows](docs/screenshots/windows-floating.png)

### Controls, ISO 9241-115 Inputs & Sortable Table (`components`, Tokyo Night)

![Controls and Table](docs/screenshots/controls-table.png)

### Tree Rails, Breadcrumbs & Vector Icons (`tree` + `icons`, Catppuccin Mocha)

![Tree Rails and Icons](docs/screenshots/tree-icons.png)

### Split Panes (`layout`), Theme Studio (`theme`) & Keymap Studio (`keymap`)

<table>
  <tr>
    <td><img src="docs/screenshots/split-layout.png" alt="Split Layout" /></td>
    <td><img src="docs/screenshots/theme-editor.png" alt="Theme Editor" /></td>
    <td><img src="docs/screenshots/keymap-studio.png" alt="Keymap Studio" /></td>
  </tr>
  <tr>
    <td align="center"><b>Split Panes</b> (Nord)</td>
    <td align="center"><b>16-Color Theme Editor</b> (Dracula)</td>
    <td align="center"><b>Keymap Studio</b> (Catppuccin Mocha)</td>
  </tr>
</table>

---

## Packages

| Package | Purpose | Key Exports |
| :--- | :--- | :--- |
| `github.com/scriptk1d/nothing` | High-level facade | `NewThemeManager`, `NewTopologyState`, `NewWindowManager`, `NewSplitTree`, `NewKeymapRegistry`, `NewPaletteController`, `BindThemeAndZoom` |
| `github.com/scriptk1d/nothing/topology` | 4-level collapsible Network Topology canvas & Inspector | `HostSnapshot`, `BuildHostTopologyTree`, `DefaultCollapsedNodes`, `BuildSampleSnapshot`, `State`, `Config`, `Render` |
| `github.com/scriptk1d/nothing/window` | Frameless GPU titlebar, z-ordered floating sub-windows & tab strip | `RenderTitleBar`, `RenderWindowControls`, `Manager`, `SubWindow`, `RenderLayer`, `RenderTabStrip`, `BuiltInTabColorPresets` |
| `github.com/scriptk1d/nothing/theme` | OKLab UI theme derivation, 617 built-in schemes & 16-color editor | `Manager`, `DeriveUITheme`, `List`, `Featured`, `ParseGhostty`, `ParseJSON`, `ParseTOML`, `RenderEditor` |
| `github.com/scriptk1d/nothing/components` | Buttons, cards, badges, modals, ISO 9241-115 inputs, sortable tables & zoom | `PrimaryButton`, `SecondaryButton`, `DangerButton`, `ChipButton`, `GhostIconButton`, `Card`, `SectionHeader`, `StatusBadge`, `InfoHelpPopover`, `SearchInput`, `PasswordInput`, `SortableHeaderCell`, `ZoomController` |
| `github.com/scriptk1d/nothing/icons` | 78 pure-path 16x16 vector SVG icons | `All()`, `Close`, `Search`, `Command`, `Globe`, `Server`, `WinMinimize`, `WinMaximize`, `WinRestore`, `Pin`, ... |
| `github.com/scriptk1d/nothing/tree` | GPU dashed parent-child connector rails & drill-down breadcrumbs | `ComputeRails`, `PaintDashedRails`, `DoubleClickTracker`, `RenderBreadcrumbBar` |
| `github.com/scriptk1d/nothing/layout` | 4-directional recursive split-pane tree | `SplitTree`, `SplitLeft`/`Right`/`Up`/`Down`, `ToggleZoom`, `Render` |
| `github.com/scriptk1d/nothing/keymap` | Shortcut parsing, conflict detection & live-recording studio | `Parse`, `Canonical`, `FormatKeyEvent`, `DetectConflicts`, `Registry`, `RenderStudio` |
| `github.com/scriptk1d/nothing/palette` | Command Palette controller & theme switcher entries | `Controller`, `Mount`, `ThemeEntries` |

---

## Installation

```bash
go get github.com/scriptk1d/nothing@latest
```

---

## Quick Start

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing"
	"github.com/scriptk1d/nothing/components"
	"github.com/scriptk1d/nothing/topology"
)

func main() {
	themeMgr := nothing.NewThemeManager("Catppuccin Mocha")
	zoomCtrl := nothing.NewZoomController(100)
	topoState := nothing.NewTopologyState()

	snap := topology.BuildSampleSnapshot()
	topoState.SetSnapshot(&snap, true)

	mygo.App.OnReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "nothing topology demo",
			Width:   1280,
			Height:  800,
			Page:    components.BuildWindowPageOptions(false),
			Content: ui.View(func() {
				nothing.BindThemeAndZoom(themeMgr, zoomCtrl)
				topology.Render(topoState, topology.DefaultConfig())
			}),
		})
	})
	mygo.App.OnWindowAllClosed(func() { mygo.App.Quit() })
	mygo.App.Run()
}
```

### Run the Full Showcase App

The repository includes an interactive, TailwindAdmin-style desktop gallery demonstrating every package in [`examples/showcase`](./examples/showcase):

```bash
CGO_ENABLED=0 go run ./examples/showcase
```

Regenerate all 9 Retina screenshots headlessly:

```bash
CGO_ENABLED=0 go run ./examples/showcase -screenshots docs/screenshots
```

---

## Usage Recommendations

1. **Always bind theme and zoom inside the root `ui.View`**: call `nothing.BindThemeAndZoom(themeMgr, zoomCtrl)` once at the top of your root view so live OKLab theme switches and interface zoom updates propagate across every component.
2. **Use `DefaultCollapsedNodes` for dense topologies**: seeding `State.SetSnapshot(&snap, true)` expands up to 2 primary active NICs and collapses secondary NICs (`+N` handle) and dense listener groups (>4), keeping large hosts legible.
3. **Keep `Element.Draw` reactive**: MyGo's `Draw` callbacks do not auto-track signal reads; pair custom canvas painters with `ui.Effect(func() { _ = sig.Get(); el.Repaint() })` as implemented in `topology/render.go`.
4. **Use `ui.NewSignalFunc(val, nil)` for non-comparable state**: maps and slices (such as `CollapsedIDs`, `NodeOffsets`, or floating window lists) must use `ui.NewSignalFunc` rather than `ui.NewSignal`.
5. **Respect the 3-tier button height hierarchy**: `28px` standard (`PrimaryButton` / `SecondaryButton` / `DangerButton`), `24px` compact (`*SM`), and `21px` micro toolbar (`ChipButton` / `GhostIconButton`).

---

## License

Dual-licensed under **`MIT AND LicenseRef-MITNC-1.0`**. See [`LICENSE`](LICENSE) and [`LICENSE-MITNC-1.0`](LICENSE-MITNC-1.0) for full terms.
The generated built-in color scheme table in `theme/builtin_themes.go` preserves its upstream MIT license.
