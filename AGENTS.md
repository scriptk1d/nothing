# AGENTS.md — Engineering Guide for `github.com/scriptk1d/nothing`

This file is the authoritative engineering contract for AI coding agents and human contributors working on **`nothing`**.

---

## 1. Repository Identity & Core Invariants

- **Module**: `github.com/scriptk1d/nothing`
- **Build constraint**: **100% pure Go (`CGO_ENABLED=0`)** across Linux, macOS, and Windows. Never introduce CGo dependencies or OS-specific syscalls unless cleanly isolated behind build-tagged files with pure-Go fallbacks.
- **Zero-coupled atomic architecture**: Every one of the **37 atomic packages** (`badge`, `button`, `card`, `chart`, `code`, `colorpicker`, `datetime`, `dialog`, `explorer`, `feedback`, `form`, `hexview`, `icons`, `input`, `inspector`, `kanban`, `keymap`, `layout`, `markdown`, `palette`, `panel`, `table`, `theme`, `topology`, `transfer`, `tree`, `window`, `zoom`) MUST have **zero imports of any other `github.com/scriptk1d/nothing/*` package**. Cross-package interoperability MUST be achieved via Go structural interfaces (such as `palette.ThemeSource` satisfied by `*theme.Manager`) or inside caller code. Only the optional convenience barrels (`/` root `nothing` and `components/`) and `examples/showcase` may import atomic packages.
- **Third-party dependency discipline**: Keep `github.com/egoist/mygo` as the **sole direct third-party dependency**. Never import application-specific or product-domain packages.
- **License headers**: Every authored `.go` file (excluding generated `theme/builtin_themes.go`, which retains upstream MIT) MUST begin with:
  ```go
  // SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
  // Copyright (c) 2026 scriptk1d
  ```
- **Language hygiene**: All source code, comments, tests, `README.md`, `AGENTS.md`, and `.github/` YAML files MUST be written in clean English with **0 CJK characters and 0 emoji** (enforced by CI).

---

## 2. Atomic Package Architecture

### 37 Zero-Coupled Atomic Packages

| Package | Responsibility | Sibling Imports |
| :--- | :--- | :--- |
| `ui/` | Zero-overhead reactive `Signal`, `Memo`, `Watch`, layout builders, widgets & headless `Tester` | **0** |
| `style/` | Zero-overhead layout, typography, color, border, shadow & `Palette` styling primitives | **0** |
| `desktop/` | Desktop `App` lifecycle, `Window`, zero-flash `PanelPresenter`, `Tray`, `GlobalShortcut`, `Clipboard`, `Screen`, `Shell` & `Dialog` | **0** |
| `button/` | 3-tier (`28px`/`24px`/`21px`) buttons, chips, ghost icons & configurable `Render(Options)` | **0** |
| `badge/` | Semantic `Tone`, `Status` badges, `Pill` tags & `Avatar` initials circles | **0** |
| `card/` | Surface `Card`, section `Header`, `Divider` & KPI `Metric` tiles | **0** |
| `input/` | ISO 9241-115 `Search`, `Text`, `Password`, `Select`, `Slider`, `NumberStepper`, `TagInput`, `RadioGroup`, `Dropzone`, `Switch`, `Checkbox`, `Segmented` & `Field` | **0** |
| `feedback/` | `Alert` banners, stacked `ToastManager` / `RenderToastViewport`, `Progress` bars, `InfoPopover`, `EmptyState` & `Skeleton` | **0** |
| `dialog/` | `BackdropColor`, `ApplyPanelStyle` & declarative `Render(Config)` modal overlay | **0** |
| `table/` | `CycleSort`, `SortableHeader`, multi-row checkboxes, column resize, `PaginateRows[T]`, `ExportCSV[T]` & generic reactive `Render[T]` | **0** |
| `zoom/` | Stepped interface `Controller`, `Bind`, `ParsePct`, `PopulateMenu` & `BuildPageOptions` | **0** |
| `icons/` | 79 pure-path 16x16 vector SVG icons (`All()` validation) | **0** |
| `theme/` | OKLab UI derivation, `Bind`, 617 schemes, Ghostty/JSON/TOML parsers & 16-color `RenderEditor` | **0** |
| `palette/` | Command Palette `Controller`, `Mount` & structural `ThemeSource` / `ThemeEntries` | **0** |
| `keymap/` | Chord parser, conflict detector, reactive `Registry` & searchable live-recording `RenderStudio` | **0** |
| `layout/` | 4-directional recursive `SplitTree` with `Swap`, `FocusNext`/`FocusPrev`, `ExportJSON`/`ImportJSON`, `Equalize` & `ToggleZoom` | **0** |
| `tree/` | GPU dashed parent-child rails, double-click tracker & customizable `RenderBreadcrumbBar` | **0** |
| `window/` | Frameless GPU title/menu bar, 8-edge resizable floating sub-windows with Aero `Snap` split-ratio memory & magnetic edge pinning, `Minimize` dock, `TileGrid` & OS `Detach`/`DockBack`, plus drag-reorder & tear-off tab strip | **0** |
| `datetime/` | Monday-first `Calendar` grid, popover `DatePicker`, 24h `TimePicker` & preset `DateRangePicker` | **0** |
| `chart/` | GPU `Sparkline`, multi-series `LineChart` / `AreaChart` with hover crosshair, `BarChart`, `StackedBarChart`, `DonutChart`, `Gauge`, `Heatmap` & `RadarChart` | **0** |
| `panel/` | Collapsible `Accordion`, left/right/bottom slide-over `Drawer`, workflow `Stepper` & `Timeline` | **0** |
| `code/` | Multi-line `Textarea`, pure-Go syntax-highlighted `CodeBlock` & O(visible) `VirtualList` | **0** |
| `kanban/` | Drag-and-drop `BoardState` & `Render` with WIP limits, priority stripes & inline card composer | **0** |
| `colorpicker/` | 2D GPU Saturation-Value gradient canvas, 360-deg Hue bar, swatches & `Popover` | **0** |
| `markdown/` | Pure-Go CommonMark + GFM AST parser, inline image/badge support, XSS-safe `ExportHTML`, GFM callout/table/task `RenderView`, and `Edit`/`Split`/`Preview` `RenderStudio` | **0** |
| `explorer/` | Single-pane & Commander Dual-Pane virtual file browser (`MemoryProvider` & `OSProvider`), breadcrumbs, Back/Forward/Up history, List/Grid modes, inline mkdir & cross-pane drag-copy | **0** |
| `form/` | Declarative schema-driven form builder, live field validator, conditional `VisibleWhen` predicates, JSON import/export & multi-step validated `RenderWizard` | **0** |
| `transfer/` | File transfer & background task queue with live throughput, ETA estimation, filter tabs & Pause/Resume/Cancel/Retry/Clear controls | **0** |
| `hexview/` | Virtualized O(visible) 16-byte/row binary Hex + ASCII inspector with byte selection, hex/ASCII search, `0x...` offset jump & Little/Big-Endian Data Interpreter | **0** |
| `inspector/` | Pure-Go LCS `DiffViewer` (`Unified`/`Split`), collapsible `JSONTree` & categorized `PropertyGrid` | **0** |
| `topology/` | Self-contained Sugiyama DAG diagram editor: LR/TB auto-layout, auto-framed `VariantGroup` containers, arrow-key nudging, `ExportSVG`, marquee multi-select, alignment tools, 4-side port routing, Bezier/SmoothStep/Step/Straight edges, MiniMap, JSON/SVG modal & Inspector | **0** |

### Convenience Barrels & Showcase

| Package | Responsibility |
| :--- | :--- |
| `/` (`nothing`) | Optional high-level facade constructors & `BindThemeAndZoom`, plus `TestAtomicPackagesZeroSiblingCoupling` |
| `components/` | Optional backward-compatible barrel re-exporting `button`, `badge`, `card`, `input`, `feedback`, `dialog`, `table` & `zoom` |
| `examples/showcase/` | TailwindAdmin-style categorized gallery built purely from atomic package imports & headless screenshot generator (`-screenshots <dir>`) |

---

## 3. MyGo Reactive & Rendering Rules

1. **Non-comparable signals**: Use `ui.NewSignalFunc(initial, nil)` for maps and slices (`map[string]bool`, `[]*SubWindow`, `[]TabItem`); `ui.NewSignal` requires `comparable`.
2. **Repainting custom `Draw` canvases**: Signals read inside `Element.Draw` are not auto-tracked. Always pair `Draw` with a `ui.Effect` that reads the relevant camera/selection signals and calls `el.Repaint()`.
3. **Avoid `_windows.go` filenames** for cross-platform Go files: Go treats `*_windows.go` as a `GOOS=windows` build constraint.
4. **No hardcoded dark-only colors**: Use `s.Palette.*` tokens (`Background`, `Surface`, `SurfaceHover`, `Border`, `BorderStrong`, `Text`, `TextMuted`, `Accent`) for all structural UI chrome so OKLab dark and light themes render with crisp contrast.
5. **Keyed list stability for interactive drag widgets**: Never wrap draggable/resizable overlays (`window.RenderLayer`, `table` column dividers, `layout.SplitTree` leaf focus, `explorer` draggable rows) in an outer `ui.Dynamic` that tears down and remounts elements during `PointerPress` or `PointerMove`; use keyed `ui.For` or leaf-scoped `s.Dynamic` / `ui.Dynamic` so pointer capture survives.
6. **End-to-end GUI pointer & visual verification**: Verify interactive operations through `ui.NewTester` real pointer sequences (`Press` -> `MoveTo` -> `Release`) and regenerate/inspect all 16 Retina screenshots via:
   ```bash
   CGO_ENABLED=0 go run ./examples/showcase -screenshots docs/screenshots
   ```

---

## 4. Mandatory Verification Gate Before Committing

Run all checks locally before pushing:

```bash
gofmt -w .
test -z "$(gofmt -l .)"
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test -count=1 ./...
CGO_ENABLED=0 go run ./examples/showcase -screenshots docs/screenshots
```

Confirm:
1. `TestAtomicPackagesZeroSiblingCoupling` passes (0 sibling `nothing/*` imports across all 37 atomic packages).
2. Zero CJK characters, zero emoji, and zero domain-specific references across all tracked `.go`, `.md`, and `.yml` files.
3. Valid dual SPDX headers (`MIT AND LicenseRef-MITNC-1.0`) on all authored `.go` files.
