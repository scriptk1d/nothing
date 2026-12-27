// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/components"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/layout"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/topology"
	"github.com/scriptk1d/nothing/tree"
)

func main() {
	themeMgr := theme.NewManager("Catppuccin Mocha")
	topoState := topology.NewState()
	splitTree := layout.NewSplitTree("topology")
	secretSig := ui.NewSignal("")
	activeSection := ui.NewSignal("topology")

	sampleGraph := buildDemoGraph()
	topoState.FitToGraph(sampleGraph, false)

	mygo.App.OnReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "nothing Component Showcase",
			Width:     1320,
			Height:    820,
			MinWidth:  900,
			MinHeight: 560,
			Page:      components.BuildWindowPageOptions(false),
			Content: ui.View(func() {
				ctx := ui.Current()
				ui.Effect(func() {
					if th := themeMgr.UITheme.Get(); th != nil && ctx != nil {
						ctx.SetTheme(th)
					}
				})

				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill),
					s.Background(s.Palette.Background),
				).Children(func() {
					// Top Bar: Section Tabs + Live Theme Switcher
					ui.Row().Style(
						s.Width(s.Fill), s.Padding(8, 12), s.Gap(8),
						s.Align(s.Center), s.Justify(s.SpaceBetween),
						s.Background(s.Palette.Surface),
						s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
					).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Icon(icons.AppBrand).Style(s.Width(16), s.Height(16), s.TextColor(s.Palette.Accent))
							ui.Text("nothing").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
							ui.Dynamic(func() {
								cur := activeSection.Get()
								components.ChipButton("Topology Studio", "Interactive DAG Canvas", cur == "topology", func() {
									activeSection.Set("topology")
								})
								components.ChipButton("Components & Tree", "Controls, Inputs & Rails", cur == "controls", func() {
									activeSection.Set("controls")
								})
								components.ChipButton("Split Layout", "4-Directional Split Tree", cur == "split", func() {
									activeSection.Set("split")
								})
							})
						})

						ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
							ui.Text("Theme:").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							ui.Dynamic(func() {
								curTheme := themeMgr.Name.Get()
								for _, name := range theme.Featured()[:5] {
									n := name
									components.ChipButton(n, "Switch theme to "+n, curTheme == n, func() {
										themeMgr.SetByName(n)
									})
								}
							})
						})
					})

					// Main Content Area
					ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.MinHeight(0)).Children(func() {
						ui.Dynamic(func() {
							switch activeSection.Get() {
							case "controls":
								renderControlsShowcase(secretSig)
							case "split":
								renderSplitShowcase(splitTree)
							default:
								cfg := topology.DefaultConfig("Unified Network Topology")
								cfg.RootNodeID = "local"
								cfg.ColumnTitles = []string{"Local Host", "Mesh & Relays", "Bastions & Hops", "Targets"}
								cfg.Scopes = []topology.ScopeOption{
									{Key: "all", Label: "All"},
									{Key: "mesh", Label: "Mesh"},
									{Key: "bastion", Label: "Bastion"},
									{Key: "relay", Label: "Relay"},
								}
								topology.Render(sampleGraph, topoState, cfg)
							}
						})
					})
				})
			}),
		})
	})

	mygo.App.OnWindowAllClosed(func() {
		mygo.App.Quit()
	})
	mygo.App.Run()
}

func renderControlsShowcase(secretSig *ui.Signal[string]) {
	treeRows := []struct {
		label string
		depth int
	}{
		{"Production Cluster", 0},
		{"ap-southeast-1", 1},
		{"gateway-01", 2},
		{"postgres-primary", 2},
		{"eu-central-1", 1},
	}
	depths := make([]int, len(treeRows))
	for i, r := range treeRows {
		depths[i] = r.depth
	}
	rails := tree.ComputeRails(depths)

	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(16), s.Gap(12), s.Overflow(s.Scroll)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text("Buttons & Ergonomic Controls").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			components.InfoHelpPopover("Design System", func() string {
				return "All controls adapt automatically to the active OKLab-derived UI theme."
			})
		})
		ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			components.PrimaryButton("Primary CTA", nil)
			components.SecondaryButton("Secondary", nil)
			components.DangerButton("Delete", nil)
			components.ChipButton("Active Filter", "Toggle", true, nil)
			components.GhostIconTextPillButton(icons.Refresh, "Sync", "Refresh", false, nil)
		})
		ui.Box().Style(s.Width(280)).Children(func() {
			components.PasswordInput(secretSig, components.PasswordInputOptions{
				Placeholder: "Enter API secret...",
			})
		})

		ui.Text("Dashed Tree Connector Rails").Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
		ui.Column().Style(
			s.Width(320), s.Padding(6), s.Radius(6),
			s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			for i, row := range treeRows {
				rail := rails[i]
				ui.Row().Style(
					s.Width(s.Fill), s.Height(24), s.Align(s.Center),
					s.Padding(0, 8, 0, rail.IndentPx()+4),
				).Draw(func(p *ui.Painter, r ui.Rect) {
					tree.PaintDashedRails(p, r, rail)
				}).Children(func() {
					ui.Text(row.label).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text))
				})
			}
		})
	})
}

func renderSplitShowcase(st *layout.SplitTree) {
	paneCounter := 2
	ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(10), s.Gap(8)).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			components.SecondaryButtonSM("Split Right", func() {
				paneCounter++
				st.Split(st.ActivePaneID.Peek(), fmt.Sprintf("pane-%d", paneCounter), layout.SplitRight)
			})
			components.SecondaryButtonSM("Split Down", func() {
				paneCounter++
				st.Split(st.ActivePaneID.Peek(), fmt.Sprintf("pane-%d", paneCounter), layout.SplitDown)
			})
			components.SecondaryButtonSM("Toggle Zoom", func() {
				st.ToggleZoom(st.ActivePaneID.Peek())
			})
		})
		ui.Box().Style(s.Grow(1), s.Width(s.Fill), s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Radius(6), s.Overflow(s.Clip)).Children(func() {
			st.Render(func(paneID string, focused bool) {
				border := s.Palette.Border
				if focused {
					border = s.Palette.Accent
				}
				ui.Column().Style(
					s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(6),
					s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(border),
				).Children(func() {
					ui.Text("Pane: "+paneID).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
					if st.IsSplit() {
						components.DangerButtonSM("Close Pane", func() {
							st.Remove(paneID)
						})
					}
				})
			})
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
