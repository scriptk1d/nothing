# AGENTS.md

Operational guide for AI coding agents working on or integrating `github.com/scriptk1d/nothing`.

## 1. Mission & Technical Constraints

- **100% Pure Go (`CGO_ENABLED=0`)**: Never introduce CGo dependencies, C headers, or native shared-library bindings. Every package must build and pass tests under `CGO_ENABLED=0`.
- **Minimal Dependency Footprint**: `github.com/egoist/mygo` is the sole direct third-party dependency. Do not add external UI, graph, or state libraries without explicit approval.
- **Zero Application Coupling**: Packages in `nothing` must remain domain-agnostic. Never import `myterm` internals or hardcode SSH/WireGuard/vault domain types into `theme`, `components`, `icons`, `tree`, `layout`, `keymap`, `palette`, or `topology`.
- **Dual SPDX License & Repo Hygiene**:
  - Every authored `.go` file MUST begin with:
    ```go
    // SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
    // Copyright (c) 2026 scriptk1d
    ```
  - Keep code comments, `README.md`, `AGENTS.md`, and `.github/` workflows strictly in English with **0 CJK characters and 0 emoji**.

## 2. Repository Map & Package Boundaries

| Path | Responsibility | Allowed Internal Imports |
| --- | --- | --- |
| `nothing.go` | High-level facade (`BindThemeAndZoom`, constructors) | `theme`, `components`, `layout`, `topology`, `keymap`, `palette` |
| `icons/` | 16x16 pure-path vector SVG registry (`All()` tested) | None |
| `theme/` | `PaletteTheme`, 400+ built-in schemes, Ghostty/JSON/TOML parsers, OKLab `DeriveUITheme`, reactive `Manager`, 16-color `RenderEditor` | None |
| `tree/` | Value-comparable `RailMeta`, `ComputeRails`, `PaintDashedRails`, `DoubleClickTracker`, `RenderBreadcrumbBar` | `icons` |
| `layout/` | Recursive 4-directional `SplitTree` (`ui.SplitPercent` / `ui.SplitVerticalPercent`) | None |
| `components/` | Standardized buttons, cards, badges, modals, ISO 9241-115 inputs, table headers, `ZoomController` | `icons` |
| `keymap/` | Shortcut parser, canonicalizer, conflict detector, reactive `Registry`, live-recording `RenderStudio` | `components` |
| `palette/` | Reusable Command Palette `Controller`, `Mount`, and `ThemeEntries` switcher | `theme` |
| `topology/` | Layered DAG layout, scope/search filtering, infinite pan/zoom canvas, Bezier routing, Inspector | `components`, `icons` |
| `examples/showcase/` | Runnable desktop demo exercising every package | All packages |

Maintain strict acyclic imports. Never introduce a cycle between `components`, `topology`, `tree`, `layout`, `keymap`, `palette`, or `theme`.

## 3. MyGo Reactive & Styling Rules

1. **Context access**: Retrieve the active window context inside a `ui.View` via `ui.Current()` (not `ui.UseContext`).
2. **Signal reads**:
   - Use `.Get()` inside `ui.Dynamic` and `ui.Effect` to establish reactive dependencies.
   - Use `.Peek()` inside event callbacks (`OnClick`, `OnPointer`, `OnKey`, `OnScroll`, `OnSubmit`) to read state without subscribing.
3. **Non-comparable signal types**: MyGo's `ui.NewSignal[T]` requires `T comparable`. For maps or slices (e.g., `map[string]Point`, `map[string]string`), always use `ui.NewSignalFunc(initial, nil)`.
4. **Borders & scrolling**:
   - Use `s.BorderWidth(top, right, bottom, left)` + `s.BorderColor(...)` (not `s.BorderBottom`).
   - Use `s.Overflow(s.Scroll)` for vertical scrolling and `s.Overflow(s.ScrollBoth)` for 2D scrolling (not `s.ScrollY`).
5. **Split panes**: Horizontal splits use `ui.SplitPercent(...)` and vertical splits use `ui.SplitVerticalPercent(...)` with `.Limits(ui.SplitLimits{FirstMin: 0, SecondMin: 0}).Reset(50)`.
6. **Command Palette**: Built on `github.com/egoist/mygo/ui/command` (`command.NewState()`, `command.Palette(state, memoItems, onChoose)`). Always wrap dynamic item builders in `ui.NewMemoFunc(..., nil)`.

## 4. Design System & UX Invariants

- **Control height hierarchy**:
  - Modal footer CTA buttons: `28px` (`PrimaryButton`, `SecondaryButton`, `DangerButton`)
  - Toolbar controls & chips: `24px` (`PrimaryButtonSM`, `SecondaryButtonSM`, `DangerButtonSM`, `ChipButton`, `GhostIconButton`)
  - Compact status pills: `21px` (`GhostPillButton`, `GhostIconTextPillButton`)
- **Theme spacing calibration**: Keep `out.Spacing = 3.5` in `theme.DeriveUITheme`. MyGo scales overlay and dropdown dimensions by `Spacing / 4.0`; lowering it further clips popups.
- **Zero hardcoded neutral colors**: Use `s.Palette.Background`, `s.Palette.Surface`, `s.Palette.SurfaceHover`, `s.Palette.Border`, `s.Palette.BorderStrong`, `s.Palette.Text`, `s.Palette.TextMuted`, and `s.Palette.Accent` so dark and light themes stay WCAG-readable.
- **Progressive disclosure (ISO 9241-115:2024)**: Prefer `components.InfoHelpPopover` over permanent multi-line instructional paragraphs inside toolbars or forms.
- **Unified Main View pattern**: Expose complex multi-scope views (such as topology studios) through a single workspace entry point with in-view scope pills rather than duplicating badges across every list row.

## 5. Topology Canvas Invariants

When modifying `topology/`:
- Preserve cursor-anchored zoom math in `State.ZoomAt`: the graph coordinate `(anchorX - panX) / scale` under the cursor must remain invariant before and after zoom.
- Preserve distributed fan-out/fan-in port slots (`outSlots` / `inSlots`) so multiple edges entering or leaving a node do not stack on top of each other.
- Preserve same-column bypass routing: if an intermediate node sits vertically between `FromID` and `ToID` in the same column, route cleanly along the right gutter instead of cutting through the intermediate card body.
- Clicking empty canvas must deselect the active node (closing the Inspector) without triggering when the user actually dragged to pan (`!panMoved`).

## 6. Verification Checklist (Run Before Every Commit)

Run all checks with `CGO_ENABLED=0`:

```bash
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test -v ./...
```

When changing visual layout, rendering geometry, or pointer/scroll interactions:
1. Launch `CGO_ENABLED=0 go run ./examples/showcase` on a real display (or virtual framebuffer), exercise the changed interactions end-to-end, and visually inspect rendered screenshots rather than relying solely on unit tests.
2. Verify both a dark theme (`Catppuccin Mocha`) and a light theme (`Catppuccin Latte`) for contrast, alignment, and zero text truncation.
3. Add or update unit tests in the corresponding `*_test.go` file for any new logic or bug fix.
