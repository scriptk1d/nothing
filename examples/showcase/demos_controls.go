// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/components"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/tree"
)

type serviceRow struct {
	Name      string
	Region    string
	LatencyMS int
	Status    string
	Tone      components.BadgeTone
}

func (a *showcaseState) renderControlsAndTableDemo() {
	baseRows := []serviceRow{
		{Name: "edge-gateway-sg", Region: "ap-southeast-1", LatencyMS: 4, Status: "Online", Tone: components.ToneSuccess},
		{Name: "auth-token-api", Region: "us-west-2", LatencyMS: 38, Status: "Online", Tone: components.ToneSuccess},
		{Name: "billing-worker", Region: "eu-central-1", LatencyMS: 92, Status: "Degraded", Tone: components.ToneWarning},
		{Name: "analytics-clickhouse", Region: "ap-northeast-1", LatencyMS: 19, Status: "Syncing", Tone: components.ToneAccent},
		{Name: "legacy-smtp-relay", Region: "us-east-1", LatencyMS: 240, Status: "Offline", Tone: components.ToneDanger},
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(16),
		s.Gap(14),
		s.Overflow(s.Scroll),
	).Children(func() {
		// 1. Button Hierarchy & Status Badges Card
		components.Card(func() {
			components.SectionHeader(icons.Settings, "Button Hierarchy & Status Badges", "Strict 28px / 24px / 21px height tiers + semantic BadgeTone pills", func() {
				components.InfoHelpPopover("Control Hierarchy", func() string {
					return "Use 28px buttons in modal footers, 24px SM/Chip/Icon buttons in toolbars, and 21px pills in dense status bars."
				})
			})

			ui.Text("Modal Footer Tier (28px)").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				components.PrimaryButton("Primary CTA", func() { a.statusToast.Set("Clicked PrimaryButton (28px)") })
				components.SecondaryButton("Secondary Action", func() { a.statusToast.Set("Clicked SecondaryButton (28px)") })
				components.DangerButton("Danger Action", func() { a.statusToast.Set("Clicked DangerButton (28px)") })
				components.SecondaryButton("Open Modal Dialog", func() { a.modalOpen.Set(true) })
			})

			ui.Text("Toolbar Tier (24px)").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				components.PrimaryButtonSM("Save", func() { a.statusToast.Set("Clicked PrimaryButtonSM (24px)") })
				components.SecondaryButtonSM("Export", func() { a.statusToast.Set("Clicked SecondaryButtonSM (24px)") })
				components.DangerButtonSM("Remove", func() { a.statusToast.Set("Clicked DangerButtonSM (24px)") })
				ui.Dynamic(func() {
					active := a.chipActive.Get()
					components.ChipButton("Toggle Chip", "Click to toggle active state", active, func() {
						a.chipActive.Update(func(v bool) bool { return !v })
					})
				})
				components.GhostIconButton(icons.Refresh, "Refresh (GhostIconButton)", false, func() {
					a.statusToast.Set("Clicked GhostIconButton (24px)")
				})
				components.GhostIconButton(icons.Pin, "Pinned", true, nil)
			})

			ui.Text("Status Bar Pills (21px) & Semantic StatusBadges").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
				components.GhostPillButton("v0.2.0", "Release tag", false, nil)
				components.GhostIconTextPillButton(icons.Lock, "Encrypted", "Security status", true, nil)
				components.StatusBadge("Neutral", components.ToneNeutral)
				components.StatusBadge("Accent", components.ToneAccent)
				components.StatusBadge("Healthy", components.ToneSuccess)
				components.StatusBadge("Warning", components.ToneWarning)
				components.StatusBadge("Critical", components.ToneDanger)
			})
		})

		// 1b. General-Purpose Form Controls, Alerts, Progress & Avatars
		components.Card(func() {
			components.SectionHeader(icons.Bolt, "Switches, Checkboxes, Segmented Controls & Feedback", "General-purpose interactive widgets for dashboards and forms", nil)
			toggleSig := ui.NewSignal(true)
			checkSig := ui.NewSignal(true)
			segSig := ui.NewSignal("weekly")

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(12)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(14), s.Wrap(true)).Children(func() {
					components.ToggleSwitch(toggleSig, "Auto-sync", nil)
					components.Checkbox(checkSig, "Enable notifications", nil)
					components.SegmentedControl([]components.SegmentOption{
						{Key: "daily", Label: "Daily"},
						{Key: "weekly", Label: "Weekly"},
						{Key: "monthly", Label: "Monthly"},
					}, segSig, nil)
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					components.Avatar("AL", components.ToneAccent, 26)
					components.Avatar("MK", components.ToneSuccess, 26)
					components.Avatar("SR", components.ToneWarning, 26)
				})
			})

			components.Divider("Progress & Alerts")
			ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
				ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
					components.ProgressBar(76, components.ToneAccent, "Build Pipeline")
				})
				ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
					components.ProgressBar(92, components.ToneSuccess, "Test Coverage")
				})
			})
			components.Alert("Deployment Ready", "All packages compiled cleanly with CGO_ENABLED=0 across Linux, macOS, and Windows.", components.ToneSuccess, nil)
		})

		// 2. ISO 9241-115 Ergonomic Inputs & Empty State Row
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			components.Card(func() {
				components.SectionHeader(icons.Search, "ISO 9241-115 Inputs", "SearchInput (Esc-to-clear), PasswordInput (eye toggle) & InfoHelpPopover", func() {
					components.InfoHelpPopover("Ergonomic Inputs", func() string {
						return "SearchInput filters the table below live and clears on Escape. PasswordInput reveals/masks secrets inline."
					})
				})
				ui.Column().Style(s.Gap(8), s.Width(s.Fill)).Children(func() {
					ui.Text("Filter Table Rows (SearchInput)").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
					components.SearchInput(a.searchQuery, components.SearchInputOptions{
						Placeholder: func() string { return "Search service or region (Esc to clear)..." },
					})
					ui.Text("API Secret (PasswordInput)").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
					components.PasswordInput(a.secretText, components.PasswordInputOptions{
						Placeholder: "Enter API secret...",
					})
				})
			}, s.Grow(1), s.Basis(0))

			components.Card(func() {
				components.SectionHeader(icons.Folder, "Empty State Primitive", "components.RenderEmptyState with optional CTA button", nil)
				components.RenderEmptyState(
					icons.Relay,
					"No Saved Snapshots Yet",
					"Capture a baseline snapshot to compare latency drift over time.",
					func() {
						components.PrimaryButtonSM("Create Snapshot", func() {
							a.statusToast.Set("Created demo snapshot from RenderEmptyState CTA")
						})
					},
				)
			}, s.Grow(1), s.Basis(0))
		})

		// 3. Interactive Sortable Data Table Card
		components.Card(func() {
			components.SectionHeader(icons.Sort, "Sortable Table Headers", "Click any column header to cycle sort direction via CycleSortColumn", nil)
			ui.Dynamic(func() {
				col := a.sortBy.Get()
				desc := a.sortDesc.Get()
				q := strings.ToLower(strings.TrimSpace(a.searchQuery.Get()))

				rows := make([]serviceRow, 0, len(baseRows))
				for _, r := range baseRows {
					if q != "" && !strings.Contains(strings.ToLower(r.Name+" "+r.Region+" "+r.Status), q) {
						continue
					}
					rows = append(rows, r)
				}
				sort.Slice(rows, func(i, j int) bool {
					var less bool
					switch col {
					case "region":
						less = rows[i].Region < rows[j].Region
					case "latency":
						less = rows[i].LatencyMS < rows[j].LatencyMS
					case "status":
						less = rows[i].Status < rows[j].Status
					default:
						less = rows[i].Name < rows[j].Name
					}
					if desc {
						return !less
					}
					return less
				})

				ui.Column().Style(
					s.Width(s.Fill),
					s.Radius(5),
					s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Overflow(s.Clip),
				).Children(func() {
					ui.Row().Style(
						s.Width(s.Fill),
						s.Height(28),
						s.Padding(0, 10),
						s.Gap(8),
						s.Align(s.Center),
						s.Background(s.Palette.Surface),
						s.BorderWidth(0, 0, 1, 0),
						s.BorderColor(s.Palette.Border),
					).Children(func() {
						components.SortableHeaderCell("Service", "name", col, desc, 0, true, false, func() {
							components.CycleSortColumn(a.sortBy, a.sortDesc, "name", false)
						})
						components.SortableHeaderCell("Region", "region", col, desc, 150, false, false, func() {
							components.CycleSortColumn(a.sortBy, a.sortDesc, "region", false)
						})
						components.SortableHeaderCell("Latency", "latency", col, desc, 100, false, true, func() {
							components.CycleSortColumn(a.sortBy, a.sortDesc, "latency", true)
						})
						components.SortableHeaderCell("Status", "status", col, desc, 110, false, true, func() {
							components.CycleSortColumn(a.sortBy, a.sortDesc, "status", false)
						})
					})

					if len(rows) == 0 {
						components.RenderEmptyState(icons.Search, "No Matching Services", "Press Escape inside SearchInput to clear the filter.", nil)
					} else {
						for _, r := range rows {
							row := r
							ui.Row().Style(
								s.Width(s.Fill),
								s.Height(30),
								s.Padding(0, 10),
								s.Gap(8),
								s.Align(s.Center),
								s.BorderWidth(0, 0, 1, 0),
								s.BorderColor(s.Palette.Border),
							).Children(func() {
								ui.Text(row.Name).Style(s.Font("monospace"), s.FontSize(11.5), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0), s.SingleLine(true))
								ui.Text(row.Region).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Width(150), s.Shrink(0), s.SingleLine(true))
								ui.Row().Style(s.Width(100), s.Justify(s.End), s.Shrink(0)).Children(func() {
									ui.Text(fmt.Sprintf("%d ms", row.LatencyMS)).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
								})
								ui.Row().Style(s.Width(110), s.Justify(s.End), s.Shrink(0)).Children(func() {
									components.StatusBadge(row.Status, row.Tone)
								})
							})
						}
					}
				})
			})
		})
	})
}

type demoTreeRow struct {
	id     string
	label  string
	depth  int
	folder bool
	group  string
}

func (a *showcaseState) renderTreeAndIconsDemo() {
	allRows := []demoTreeRow{
		{id: "prod", label: "Production Cluster", depth: 0, folder: true, group: "root"},
		{id: "ap-se", label: "ap-southeast-1", depth: 1, folder: true, group: "prod"},
		{id: "gateway-01", label: "gateway-01 (10.8.0.1)", depth: 2, folder: false, group: "ap-se"},
		{id: "postgres-primary", label: "postgres-primary (10.8.0.20)", depth: 2, folder: false, group: "ap-se"},
		{id: "eu-c", label: "eu-central-1", depth: 1, folder: true, group: "prod"},
		{id: "relay-eu", label: "edge-relay-eu (48 ms)", depth: 2, folder: false, group: "eu-c"},
		{id: "staging", label: "Staging Lab", depth: 0, folder: true, group: "root"},
		{id: "sandbox-01", label: "sandbox-01", depth: 1, folder: false, group: "staging"},
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(16),
		s.Gap(14),
		s.Overflow(s.Scroll),
	).Children(func() {
		// 1. Tree Connector Rails + Drill-Down Breadcrumb Bar
		components.Card(func() {
			components.SectionHeader(icons.Folder, "Dashed Tree Rails & Drill-Down Breadcrumbs", "Double-click any folder row to drill down; click breadcrumb segments or Up arrow to return", nil)

			ui.Dynamic(func() {
				focus := a.treeFocus.Get()
				selected := a.treeSelect.Get()

				segments := []tree.BreadcrumbSegment{
					{Label: "All Clusters", FocusValue: "root"},
				}
				parentFocus := "root"
				if focus == "prod" {
					segments = append(segments, tree.BreadcrumbSegment{Label: "Production Cluster", FocusValue: "prod"})
				} else if focus == "ap-se" {
					parentFocus = "prod"
					segments = append(segments,
						tree.BreadcrumbSegment{Label: "Production Cluster", FocusValue: "prod"},
						tree.BreadcrumbSegment{Label: "ap-southeast-1", FocusValue: "ap-se"},
					)
				} else if focus == "eu-c" {
					parentFocus = "prod"
					segments = append(segments,
						tree.BreadcrumbSegment{Label: "Production Cluster", FocusValue: "prod"},
						tree.BreadcrumbSegment{Label: "eu-central-1", FocusValue: "eu-c"},
					)
				} else if focus == "staging" {
					segments = append(segments, tree.BreadcrumbSegment{Label: "Staging Lab", FocusValue: "staging"})
				}

				tree.RenderBreadcrumbBar(parentFocus, parentFocus, segments, func(target string) {
					a.treeFocus.Set(target)
				}, nil, func() {
					components.GhostPillButton("Reset", "Back to root", focus != "root", func() {
						a.treeFocus.Set("root")
					})
				})

				visible := make([]demoTreeRow, 0, len(allRows))
				for _, r := range allRows {
					if focus == "root" {
						visible = append(visible, r)
					} else if focus == "prod" && (r.group == "prod" || r.group == "ap-se" || r.group == "eu-c") {
						shifted := r
						shifted.depth = max(0, r.depth-1)
						visible = append(visible, shifted)
					} else if r.group == focus {
						shifted := r
						shifted.depth = 0
						visible = append(visible, shifted)
					}
				}

				depths := make([]int, len(visible))
				for i, r := range visible {
					depths[i] = r.depth
				}
				rails := tree.ComputeRails(depths)

				ui.Column().Style(
					s.Width(s.Fill),
					s.Padding(6),
					s.Radius(5),
					s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					for i, rowItem := range visible {
						row := rowItem
						rail := rails[i]
						bg := s.Color{}
						if selected == row.id {
							bg = s.Palette.Accent.Alpha(0.16)
						}
						ui.ButtonBase().
							OnClick(func() {
								a.treeSelect.Set(row.id)
								if row.folder && a.dblClick.RegisterClick(row.id) {
									a.treeFocus.Set(row.id)
									a.statusToast.Set("Drilled into folder: " + row.label)
								}
							}).
							Style(
								s.Width(s.Fill),
								s.Height(25),
								s.Align(s.Center),
								s.Justify(s.Start),
								s.Gap(6),
								s.Radius(4),
								s.Background(bg),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.Padding(0, 8, 0, rail.IndentPx()+4),
								s.Cursor(s.CursorPointer),
							).
							Draw(func(p *ui.Painter, r ui.Rect) {
								tree.PaintDashedRails(p, r, rail)
							}).
							Children(func() {
								ic := icons.Server
								if row.folder {
									ic = icons.Folder
								}
								ui.Icon(ic).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Accent), s.Shrink(0))
								ui.Text(row.label).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
							})
					}
				})
			})
		})

		// 2. Complete 70+ Pure-Path Vector Icon Gallery
		components.Card(func() {
			allIcons := icons.All()
			components.SectionHeader(
				icons.Star,
				fmt.Sprintf("Vector Icon Registry (%d Icons)", len(allIcons)),
				"16x16 pure-path SVGs from nothing/icons rendered directly on the GPU",
				nil,
			)
			ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
				for idx, svg := range allIcons {
					ic := svg
					i := idx
					ui.ButtonBase().
						Tooltip(fmt.Sprintf("Icon #%d", i+1)).
						OnClick(func() {
							a.statusToast.Set(fmt.Sprintf("Selected vector icon #%d of %d", i+1, len(allIcons)))
						}).
						Style(
							s.Width(34),
							s.Height(34),
							s.Align(s.Center),
							s.Justify(s.Center),
							s.Radius(5),
							s.Background(s.Palette.Background),
							s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
							s.BorderWidth(1),
							s.BorderColor(s.Palette.Border),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Icon(ic).Style(s.Width(15), s.Height(15), s.TextColor(s.Palette.Text))
						})
				}
			})
		})
	})
}
