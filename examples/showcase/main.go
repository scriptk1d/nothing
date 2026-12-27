// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Command showcase is a comprehensive interactive desktop gallery demonstrating
// every package and UI component in github.com/scriptk1d/nothing.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/scriptk1d/nothing"
	"github.com/scriptk1d/nothing/components"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/keymap"
	"github.com/scriptk1d/nothing/layout"
	"github.com/scriptk1d/nothing/palette"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/topology"
	"github.com/scriptk1d/nothing/tree"
)

type showcaseState struct {
	themeMgr    *theme.Manager
	themeEditor *theme.EditorState
	zoomCtrl    *components.ZoomController
	topoState   *topology.State
	topoGraph   topology.Graph
	splitTree   *layout.SplitTree
	cmdPalette  *palette.Controller
	keys        *keymap.Registry

	activeSection *ui.Signal[string]
	modalOpen     *ui.Signal[bool]
	statusToast   *ui.Signal[string]

	// Controls & table demo state
	searchQuery *ui.Signal[string]
	secretText  *ui.Signal[string]
	chipActive  *ui.Signal[bool]
	sortBy      *ui.Signal[string]
	sortDesc    *ui.Signal[bool]

	// Tree & breadcrumb demo state
	treeFocus  *ui.Signal[string]
	treeSelect *ui.Signal[string]
	dblClick   *tree.DoubleClickTracker
}

func newShowcaseState() *showcaseState {
	st := &showcaseState{
		themeMgr:    nothing.NewThemeManager("Catppuccin Mocha"),
		themeEditor: nothing.NewThemeEditorState(),
		zoomCtrl:    nothing.NewZoomController(100),
		topoState:   nothing.NewTopologyState(),
		topoGraph:   buildDemoGraph(),
		splitTree:   nothing.NewSplitTree("workspace-1"),
		cmdPalette:  nothing.NewPaletteController(),
		keys: nothing.NewKeymapRegistry([]keymap.ActionSpec{
			{ID: "command_palette", Label: "Command Palette", Description: "Search commands and switch 400+ themes", DefaultBinding: "Ctrl+K"},
			{ID: "tab_topology", Label: "Topology Studio", Description: "Interactive infinite-canvas DAG studio", DefaultBinding: "Ctrl+1"},
			{ID: "tab_controls", Label: "Controls & Table", Description: "Buttons, badges, inputs, modals, sortable table", DefaultBinding: "Ctrl+2"},
			{ID: "tab_tree_icons", Label: "Tree & Icons", Description: "Dashed tree rails, breadcrumbs & 70+ vector icons", DefaultBinding: "Ctrl+3"},
			{ID: "tab_split", Label: "Split Layout", Description: "4-directional recursive split-pane tree", DefaultBinding: "Ctrl+4"},
			{ID: "tab_theme", Label: "Theme Editor", Description: "16-color ANSI editor & JSON/TOML importer", DefaultBinding: "Ctrl+5"},
			{ID: "tab_keymap", Label: "Keymap Studio", Description: "Live shortcut recorder & conflict detector", DefaultBinding: "Ctrl+6"},
		}),
		activeSection: ui.NewSignal("topology"),
		modalOpen:     ui.NewSignal(false),
		statusToast:   ui.NewSignal("Ready - press Ctrl+K to open the Command Palette"),
		searchQuery:   ui.NewSignal(""),
		secretText:    ui.NewSignal("sk-demo-nothing-2026"),
		chipActive:    ui.NewSignal(true),
		sortBy:        ui.NewSignal("latency"),
		sortDesc:      ui.NewSignal(false),
		treeFocus:     ui.NewSignal("root"),
		treeSelect:    ui.NewSignal("gateway-01"),
		dblClick:      &tree.DoubleClickTracker{},
	}
	topology.LayoutLayered(&st.topoGraph, topology.DefaultLayoutOptions())
	st.topoState.FitToGraph(st.topoGraph, false)
	return st
}

func main() {
	shotsDir := flag.String("screenshots", "", "render showcase screenshots for all views into this directory and exit")
	flag.Parse()

	if *shotsDir != "" {
		if err := captureAllScreenshots(*shotsDir); err != nil {
			fmt.Fprintf(os.Stderr, "screenshot generation failed: %v\n", err)
			os.Exit(1)
		}
		return
	}

	app := newShowcaseState()

	mygo.App.OnReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "nothing - All-Components Showcase",
			Width:     1380,
			Height:    860,
			MinWidth:  960,
			MinHeight: 600,
			Page:      components.BuildWindowPageOptions(false),
			Content:   ui.View(app.renderRootView),
		})
	})

	mygo.App.OnWindowAllClosed(func() {
		mygo.App.Quit()
	})
	mygo.App.Run()
}

func (a *showcaseState) renderRootView() {
	nothing.BindThemeAndZoom(a.themeMgr, a.zoomCtrl)
	a.mountCommandPalette()
	a.renderDemoModal()

	ui.Column().
		OnKey(func(ev ui.KeyEvent) bool {
			return a.keys.Dispatch(ev.Mods, ev.Key, func(actionID string) bool {
				switch actionID {
				case "command_palette":
					a.cmdPalette.Toggle()
				case "tab_topology":
					a.activeSection.Set("topology")
				case "tab_controls":
					a.activeSection.Set("controls")
				case "tab_tree_icons":
					a.activeSection.Set("tree_icons")
				case "tab_split":
					a.activeSection.Set("split")
				case "tab_theme":
					a.activeSection.Set("theme")
				case "tab_keymap":
					a.activeSection.Set("keymap")
				default:
					return false
				}
				return true
			})
		}).
		Style(
			s.Width(s.Fill),
			s.Height(s.Fill),
			s.Background(s.Palette.Background),
		).
		Children(func() {
			a.renderTopBar()

			ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
				ui.Dynamic(func() {
					switch a.activeSection.Get() {
					case "controls":
						a.renderControlsAndTableDemo()
					case "tree_icons":
						a.renderTreeAndIconsDemo()
					case "split":
						a.renderSplitLayoutDemo()
					case "theme":
						a.renderThemeEditorDemo()
					case "keymap":
						a.renderKeymapStudioDemo()
					default:
						a.renderTopologyDemo()
					}
				})
			})

			a.renderStatusBar()
		})
}

func (a *showcaseState) mountCommandPalette() {
	palette.Mount(a.cmdPalette, func() []palette.Entry {
		entries := []palette.Entry{
			{
				ID: "nav.topology", Title: "View: Topology Studio", Detail: "Interactive DAG & network canvas",
				Keywords: "topology dag graph canvas zoom", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key1},
				OnSelect: func() { a.activeSection.Set("topology") },
			},
			{
				ID: "nav.controls", Title: "View: Controls & Sortable Table", Detail: "Buttons, cards, badges, inputs, modals & table",
				Keywords: "buttons inputs modals table cards badges", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key2},
				OnSelect: func() { a.activeSection.Set("controls") },
			},
			{
				ID: "nav.tree_icons", Title: "View: Tree Rails & Icon Gallery", Detail: "Dashed rails, breadcrumbs & 70+ SVG icons",
				Keywords: "tree rails breadcrumb icons svg gallery", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key3},
				OnSelect: func() { a.activeSection.Set("tree_icons") },
			},
			{
				ID: "nav.split", Title: "View: 4-Directional Split Layout", Detail: "Recursive split panes with zoom & snap collapse",
				Keywords: "split layout panes zoom collapse", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key4},
				OnSelect: func() { a.activeSection.Set("split") },
			},
			{
				ID: "nav.theme", Title: "View: 16-Color Theme Editor", Detail: "Clone presets, paint ANSI slots & import JSON/TOML",
				Keywords: "theme editor ansi json toml palette", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key5},
				OnSelect: func() { a.activeSection.Set("theme") },
			},
			{
				ID: "nav.keymap", Title: "View: Keybinding Studio", Detail: "Live key-capture recorder & conflict detector",
				Keywords: "keymap shortcuts bindings studio", Shortcut: command.Shortcut{Mods: ui.Cmd, Key: ui.Key6},
				OnSelect: func() { a.activeSection.Set("keymap") },
			},
			{
				ID: "action.modal", Title: "Action: Open Compact Dialog Demo", Detail: "Demonstrates ModalBackdropColor & ApplyCompactDialogPanelStyle",
				Keywords: "modal dialog popup",
				OnSelect: func() { a.modalOpen.Set(true) },
			},
			{
				ID: "action.zoom_reset", Title: "Action: Reset UI Zoom (100%)", Detail: "Reset ZoomController back to 100%",
				Keywords: "zoom scale reset 100",
				OnSelect: func() {
					a.zoomCtrl.Reset()
					a.statusToast.Set("UI Zoom reset to 100%")
				},
			},
		}
		entries = append(entries, palette.ThemeEntries(a.themeMgr, false)...)
		return entries
	}, nil)
}

func (a *showcaseState) renderTopBar() {
	tabs := []struct {
		id    string
		label string
		tip   string
	}{
		{"topology", "Topology", "Interactive DAG Canvas (Ctrl+1)"},
		{"controls", "Controls & Table", "Buttons, Inputs, Modals & Table (Ctrl+2)"},
		{"tree_icons", "Tree & Icons", "Dashed Rails, Breadcrumbs & 70+ Icons (Ctrl+3)"},
		{"split", "Split Layout", "4-Directional Split Tree (Ctrl+4)"},
		{"theme", "Theme Editor", "16-Color Editor & Importer (Ctrl+5)"},
		{"keymap", "Keymap Studio", "Live Shortcut Recorder (Ctrl+6)"},
	}

	ui.Row().Style(
		s.Width(s.Fill),
		s.Padding(7, 12),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
			ui.Icon(icons.AppBrand).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent), s.Shrink(0))
			ui.Text("nothing").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.Margin(0, 4, 0, 0))
			ui.Dynamic(func() {
				cur := a.activeSection.Get()
				for _, t := range tabs {
					tab := t
					components.ChipButton(tab.label, tab.tip, cur == tab.id, func() {
						a.activeSection.Set(tab.id)
					})
				}
			})
		})

		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Shrink(0)).Children(func() {
			components.GhostIconTextPillButton(icons.Search, "Ctrl+K", "Open Command Palette (400+ themes & actions)", false, func() {
				a.cmdPalette.Open()
			})
			components.GhostPillButton("-", "Zoom Out UI", false, func() {
				pct := a.zoomCtrl.Step(-1)
				a.statusToast.Set(fmt.Sprintf("UI Zoom: %d%% (%s)", pct, components.FormatZoomMultiplier(pct)))
			})
			ui.Dynamic(func() {
				pct := a.zoomCtrl.Percent.Get()
				components.GhostPillButton(fmt.Sprintf("%d%%", pct), "Reset UI Zoom to 100%", pct != 100, func() {
					a.zoomCtrl.Reset()
					a.statusToast.Set("UI Zoom reset to 100%")
				})
			})
			components.GhostPillButton("+", "Zoom In UI", false, func() {
				pct := a.zoomCtrl.Step(1)
				a.statusToast.Set(fmt.Sprintf("UI Zoom: %d%% (%s)", pct, components.FormatZoomMultiplier(pct)))
			})
		})
	})
}

func (a *showcaseState) renderStatusBar() {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(28),
		s.Padding(0, 12),
		s.Gap(8),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1, 0, 0, 0),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Dynamic(func() {
			ui.Text(a.statusToast.Get()).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			ui.Text("Quick Theme:").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
			ui.Dynamic(func() {
				cur := a.themeMgr.Name.Get()
				for _, name := range []string{"Catppuccin Mocha", "Tokyo Night", "Dracula", "Nord", "Catppuccin Latte"} {
					n := name
					components.GhostPillButton(n, "Switch theme to "+n, cur == n, func() {
						a.themeMgr.SetByName(n)
						a.statusToast.Set("Theme switched to " + n)
					})
				}
			})
		})
	})
}

func (a *showcaseState) renderDemoModal() {
	ui.DialogBase(a.modalOpen, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Padding(16),
			s.Background(components.ModalBackdropColor()),
		)
		panel.Role(ui.RoleDialog)
		components.ApplyCompactDialogPanelStyle(panel, 440)

		ui.Column().Style(s.Gap(10), s.Width(s.Fill)).Children(func() {
			components.SectionHeader(icons.Info, "Compact Modal Dialog", "Styled via ModalBackdropColor + ApplyCompactDialogPanelStyle", func() {
				components.GhostIconButton(icons.Close, "Close", false, func() {
					a.modalOpen.Set(false)
				})
			})
			ui.Text("All modal surfaces, borders, shadows, and 28px footer CTAs automatically adapt to both dark and light OKLab-derived themes.").
				Style(s.FontSize(11.5), s.TextColor(s.Palette.Text))
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Gap(8)).Children(func() {
				components.SecondaryButton("Cancel", func() {
					a.modalOpen.Set(false)
				})
				components.PrimaryButton("Confirm", func() {
					a.modalOpen.Set(false)
					a.statusToast.Set("Compact dialog confirmed")
				})
			})
		})
	})
}
