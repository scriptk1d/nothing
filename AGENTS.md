# AGENTS.md — Engineering Guide for `github.com/scriptk1d/nothing`

This file is the authoritative engineering contract for AI coding agents and human contributors working on **`nothing`**.

---

## 1. Repository Identity & Core Invariants

- **Module**: `github.com/scriptk1d/nothing`
- **Build constraint**: **100% pure Go (`CGO_ENABLED=0`)** across Linux, macOS, and Windows. Never introduce CGo dependencies or OS-specific syscalls unless cleanly isolated behind build-tagged files with pure-Go fallbacks.
- **Dependency discipline**: Keep `github.com/egoist/mygo` as the **sole direct third-party dependency**. Never import application-specific or product-domain packages; every package in `nothing` must remain general-purpose.
- **License headers**: Every authored `.go` file (excluding generated `theme/builtin_themes.go`, which retains upstream MIT) MUST begin with:
  ```go
  // SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
  // Copyright (c) 2026 scriptk1d
  ```
- **Language hygiene**: All source code, comments, tests, `README.md`, `AGENTS.md`, and `.github/` YAML files MUST be written in clean English with **0 CJK characters and 0 emoji** (enforced by CI).

---

## 2. Package Architecture

| Package | Responsibility | Key Files |
| :--- | :--- | :--- |
| `/` (`nothing`) | Root facade constructors & `BindThemeAndZoom` | `nothing.go`, `nothing_test.go` |
| `topology/` | ReactFlow-aligned interactive diagram editor: freeform + auto-layout, drag-to-connect handles, Bezier/Step/Straight edges, grid snap, undo/redo, JSON export/import, MiniMap, live Node & Edge Inspector | `model.go`, `layout.go`, `state.go`, `render.go`, `inspector.go`, `minimap.go`, `topology_test.go` |
| `window/` | Frameless GPU title/menu bar, OS window chrome controls, z-ordered draggable/resizable/shadeable floating sub-windows & pinnable/color-tagged tab strip | `titlebar.go`, `floating.go`, `tabs.go`, `window_test.go` |
| `theme/` | OKLab palette derivation, 617 built-in schemes, Ghostty/JSON/TOML parsers, reactive `Manager`, 16-color `RenderEditor` | `manager.go`, `oklab.go`, `parse.go`, `editor.go`, `builtin_themes.go` |
| `components/` | 3-tier buttons, alerts, progress bars, toggles, checkboxes, segmented controls, avatars, cards, badges, modals, ISO 9241-115 inputs, sortable tables, zoom controller | `buttons.go`, `surface.go`, `modals.go`, `inputs.go`, `table.go`, `zoom.go` |
| `icons/` | 78 pure-path 16x16 vector SVG icons (`All()` validation) | `icons.go`, `icons_test.go` |
| `tree/` | GPU dashed parent-child rails, double-click tracker, drill-down breadcrumbs | `tree.go`, `tree_test.go` |
| `layout/` | 4-directional recursive `SplitTree` with `ToggleZoom` and edge snap-collapse | `split.go`, `split_test.go` |
| `keymap/` | Chord parsing, canonicalization, conflict detection, reactive `Registry`, live-recording `RenderStudio` | `keymap.go`, `studio.go`, `keymap_test.go` |
| `palette/` | Command Palette `Controller`, `Mount`, `ThemeEntries` | `palette.go`, `palette_test.go` |
| `examples/showcase/` | TailwindAdmin-style categorized component gallery & headless screenshot renderer (`-screenshots <dir>`) | `main.go`, `demos_chrome.go`, `demos_controls.go`, `demos_studios.go`, `screenshots.go` |

---

## 3. MyGo Reactive & Rendering Rules

1. **Non-comparable signals**: Use `ui.NewSignalFunc(initial, nil)` for maps and slices (`map[string]bool`, `[]*SubWindow`, `[]TabItem`); `ui.NewSignal` requires `comparable`.
2. **Repainting custom `Draw` canvases**: Signals read inside `Element.Draw` are not auto-tracked. Always pair `Draw` with a `ui.Effect` that reads the relevant camera/selection signals and calls `el.Repaint()`.
3. **Avoid `_windows.go` filenames** for cross-platform Go files: Go treats `*_windows.go` as a `GOOS=windows` build constraint.
4. **No hardcoded dark-only colors**: Use `s.Palette.*` tokens (`Background`, `Surface`, `SurfaceHover`, `Border`, `BorderStrong`, `Text`, `TextMuted`, `Accent`) for all structural UI chrome so OKLab dark and light themes render with crisp contrast.
5. **Headless visual verification**: Always regenerate and visually inspect screenshots via:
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
CGO_ENABLED=0 go run ./examples/showcase -screenshots /tmp/nothing-screenshots
```

Confirm zero CJK characters and zero emoji across all tracked `.go`, `.md`, and `.yml` files, and verify SPDX headers on all authored `.go` files.
