// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/components"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/keymap"
	"github.com/scriptk1d/nothing/layout"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/topology"
)

func (a *showcaseState) renderTopologyDemo() {
	cfg := topology.DefaultConfig()
	cfg.Editable = true
	cfg.ShowNodePalette = true
	cfg.ShowMiniMap = true
	cfg.StatusText = "Editor · Snap 20px"
	cfg.StatusColor = s.Hex("#34d399")
	cfg.OnRefresh = func() {
		g := topology.BuildSampleGraph()
		a.topoState.SetGraph(&g, true)
		a.statusToast.Set("Reset sample diagram: " + g.Title)
	}
	cfg.OnCopy = func(text string) {
		a.statusToast.Set("Copied to clipboard: " + text)
	}
	cfg.OnNodeAdd = func(n topology.Node) {
		a.statusToast.Set("Added node: " + n.Title)
	}
	cfg.OnNodeDelete = func(id string) {
		a.statusToast.Set("Deleted node: " + id)
	}
	cfg.OnConnect = func(e topology.Edge) {
		a.statusToast.Set(fmt.Sprintf("Connected %s -> %s", e.FromID, e.ToID))
	}
	cfg.OnEdgeDelete = func(id string) {
		a.statusToast.Set("Deleted edge: " + id)
	}
	cfg.RenderInspectorFooter = func(n *topology.LayoutNode) {
		ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
			components.SecondaryButtonSM("Reset Pos", func() {
				a.topoState.ResetNodeOffset(n.ID)
			})
		})
	}
	topology.Render(a.topoState, cfg)
}

func (a *showcaseState) renderSplitLayoutDemo() {
	paneCounter := 2
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(6), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
				components.SecondaryButtonSM("Split Left", func() {
					paneCounter++
					a.splitTree.Split(a.splitTree.ActivePaneID.Peek(), fmt.Sprintf("workspace-%d", paneCounter), layout.SplitLeft)
				})
				components.SecondaryButtonSM("Split Right", func() {
					paneCounter++
					a.splitTree.Split(a.splitTree.ActivePaneID.Peek(), fmt.Sprintf("workspace-%d", paneCounter), layout.SplitRight)
				})
				components.SecondaryButtonSM("Split Up", func() {
					paneCounter++
					a.splitTree.Split(a.splitTree.ActivePaneID.Peek(), fmt.Sprintf("workspace-%d", paneCounter), layout.SplitUp)
				})
				components.SecondaryButtonSM("Split Down", func() {
					paneCounter++
					a.splitTree.Split(a.splitTree.ActivePaneID.Peek(), fmt.Sprintf("workspace-%d", paneCounter), layout.SplitDown)
				})
				components.PrimaryButtonSM("Toggle Zoom", func() {
					a.splitTree.ToggleZoom(a.splitTree.ActivePaneID.Peek())
				})
			})
			ui.Dynamic(func() {
				leaves := len(a.splitTree.LeafIDs())
				_ = a.splitTree.Root.Get()
				components.StatusBadge(fmt.Sprintf("%d Active Panes", leaves), components.ToneAccent)
			})
		})

		ui.Box().Style(
			s.Grow(1),
			s.Width(s.Fill),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Radius(6),
			s.Overflow(s.Clip),
		).Children(func() {
			a.splitTree.Render(func(paneID string, focused bool) {
				border := s.Palette.Border
				tone := components.ToneNeutral
				if focused {
					border = s.Palette.Accent
					tone = components.ToneAccent
				}
				ui.Column().
					OnClick(func() {
						a.splitTree.ActivePaneID.Set(paneID)
					}).
					Style(
						s.Width(s.Fill),
						s.Height(s.Fill),
						s.Padding(12),
						s.Gap(8),
						s.Background(s.Palette.Surface),
						s.BorderWidth(1),
						s.BorderColor(border),
					).
					Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
							ui.Text("Pane: "+paneID).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
							if focused {
								components.StatusBadge("Focused", tone)
							}
						})
						ui.Text("Click any pane to focus it, drag dividers to resize, or drag to edge to snap-collapse.").
							Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						if a.splitTree.IsSplit() {
							ui.Row().Style(s.Align(s.Center)).Children(func() {
								components.DangerButtonSM("Close Pane", func() {
									a.splitTree.Remove(paneID)
								})
							})
						}
					})
			})
		})
	})
}

func (a *showcaseState) renderThemeEditorDemo() {
	allThemes := theme.List()
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(16),
		s.Gap(14),
		s.Overflow(s.Scroll),
	).Children(func() {
		components.Card(func() {
			components.SectionHeader(
				icons.Star,
				fmt.Sprintf("OKLab Theme Engine (%d Built-In Schemes)", len(allThemes)),
				"Select a featured scheme or open Ctrl+K to search all built-in dark and light schemes",
				func() {
					components.SecondaryButtonSM("Browse All in Ctrl+K", func() {
						a.cmdPalette.Open()
					})
				},
			)
			ui.Dynamic(func() {
				cur := a.themeMgr.Name.Get()
				ui.Row().Style(s.Gap(6), s.Wrap(true), s.Width(s.Fill)).Children(func() {
					for _, name := range theme.Featured() {
						n := name
						components.ChipButton(n, "Switch to "+n, cur == n, func() {
							a.themeMgr.SetByName(n)
							a.statusToast.Set("Applied built-in theme: " + n)
						})
					}
				})
			})
		})

		components.Card(func() {
			components.SectionHeader(
				icons.Edit,
				"16-Color ANSI Theme Editor & JSON/TOML Importer",
				"Clone a preset, paint any of the 16 ANSI slots, preview live, or paste JSON/TOML",
				nil,
			)
			theme.RenderEditor(a.themeMgr, a.themeEditor, theme.EditorOptions{
				OnApply: func(spec theme.CustomSpec) {
					a.statusToast.Set("Applied custom theme: " + spec.Name)
				},
			})
		})
	})
}

func (a *showcaseState) renderKeymapStudioDemo() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(16),
		s.Gap(14),
		s.Overflow(s.Scroll),
	).Children(func() {
		components.Card(func() {
			components.SectionHeader(
				icons.Command,
				"Interactive Keybinding Studio",
				"Click Record to capture live modifier+key chords with automatic duplicate-conflict detection",
				nil,
			)
			keymap.RenderStudio(a.keys, keymap.StudioOptions{ListHeight: 340})
		})
	})
}
