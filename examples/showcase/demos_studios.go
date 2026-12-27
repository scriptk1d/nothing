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
	cfg := topology.DefaultConfig("Unified Network Topology")
	cfg.RootNodeID = "local"
	cfg.ColumnTitles = []string{"Local Host", "Mesh & Relays", "Bastions & Hops", "Targets"}
	cfg.Scopes = []topology.ScopeOption{
		{Key: "all", Label: "All"},
		{Key: "mesh", Label: "Mesh"},
		{Key: "bastion", Label: "Bastion"},
		{Key: "relay", Label: "Relay"},
	}
	cfg.OnNodeClick = func(node topology.Node) {
		a.statusToast.Set("Triggered node action for " + node.Title + " (" + node.Address + ")")
	}
	topology.Render(a.topoGraph, a.topoState, cfg)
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

func buildDemoGraph() topology.Graph {
	return topology.Graph{
		Nodes: []topology.Node{
			{ID: "local", Column: 0, Domain: "core", Title: "Workstation", Address: "127.0.0.1", Badge: "HOST", Status: topology.StatusOnline, LatencyText: "0 ms"},
			{ID: "wg-sg", Column: 1, Domain: "mesh", Title: "WireGuard SG", Address: "10.8.0.1/24", Badge: "WG", ScopeLabel: "Mesh", Status: topology.StatusOnline, LatencyText: "12 ms"},
			{ID: "relay-eu", Column: 1, Domain: "relay", Title: "Edge Relay EU", Address: "relay.example.net:443", Badge: "QUIC", ScopeLabel: "Relay", Status: topology.StatusOnline, LatencyText: "48 ms"},
			{ID: "bastion-1", Column: 2, Domain: "bastion", Title: "SSH Bastion", Address: "203.0.113.10:22", Badge: "JUMP", ScopeLabel: "Bastion", Status: topology.StatusOnline, LatencyText: "19 ms"},
			{ID: "db-prod", Column: 3, Domain: "mesh", Title: "Postgres Prod", Address: "10.8.0.20:5432", Badge: "PG17", ScopeLabel: "Mesh", Status: topology.StatusOnline, LatencyText: "14 ms", Metadata: map[string]string{"Region": "ap-southeast-1", "Role": "Primary"}},
			{ID: "k8s-api", Column: 3, Domain: "bastion", Title: "K8s Control Plane", Address: "10.20.0.5:6443", Badge: "K8S", ScopeLabel: "Bastion", Status: topology.StatusIdle, LatencyText: "26 ms"},
			{ID: "desk-lab", Column: 3, Domain: "relay", Title: "Lab Workstation", Address: "192.168.50.12", Badge: "DESK", ScopeLabel: "Relay", Status: topology.StatusSaved},
		},
		Edges: []topology.Edge{
			{ID: "e1", FromID: "local", ToID: "wg-sg", Label: "WireGuard", Active: true, Domain: "mesh"},
			{ID: "e2", FromID: "local", ToID: "relay-eu", Label: "QUIC Relay", Active: true, Domain: "relay"},
			{ID: "e3", FromID: "local", ToID: "bastion-1", Label: "SSH Jump", Active: true, Domain: "bastion"},
			{ID: "e4", FromID: "wg-sg", ToID: "db-prod", Label: "TCP/5432", Active: true, Domain: "mesh"},
			{ID: "e5", FromID: "bastion-1", ToID: "k8s-api", Label: "Port Forward", Active: true, Domain: "bastion"},
			{ID: "e6", FromID: "relay-eu", ToID: "desk-lab", Label: "P2P", Active: false, Domain: "relay"},
		},
	}
}
