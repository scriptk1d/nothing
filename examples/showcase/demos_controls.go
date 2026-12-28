// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/badge"
	"github.com/scriptk1d/nothing/button"
	"github.com/scriptk1d/nothing/card"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/input"
	"github.com/scriptk1d/nothing/table"
	"github.com/scriptk1d/nothing/tree"
)

type serviceRow struct {
	Name      string
	Region    string
	LatencyMS int
	Status    string
	Tone      badge.Tone
}

func (a *showcaseState) renderControlsAndTableDemo() {
	baseRows := []serviceRow{
		{Name: "edge-gateway-sg", Region: "ap-southeast-1", LatencyMS: 4, Status: "Online", Tone: badge.ToneSuccess},
		{Name: "search-index-tk", Region: "ap-northeast-1", LatencyMS: 18, Status: "Online", Tone: badge.ToneSuccess},
		{Name: "auth-token-api", Region: "us-west-2", LatencyMS: 38, Status: "Online", Tone: badge.ToneSuccess},
		{Name: "stream-ingest-eu", Region: "eu-west-1", LatencyMS: 64, Status: "Online", Tone: badge.ToneSuccess},
		{Name: "billing-worker", Region: "eu-central-1", LatencyMS: 92, Status: "Degraded", Tone: badge.ToneWarning},
		{Name: "audit-archiver", Region: "us-east-1", LatencyMS: 135, Status: "Degraded", Tone: badge.ToneWarning},
		{Name: "legacy-smtp-relay", Region: "us-east-1", LatencyMS: 240, Status: "Offline", Tone: badge.ToneDanger},
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(12, 16),
		s.Gap(10),
		s.Overflow(s.Scroll),
	).Children(func() {
		// Row 1: 2-Column Button Hierarchy + Form Switches/Feedback
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			card.Card(func() {
				card.Header(icons.Settings, "Button Hierarchy & Badges (button · badge)", "Strict 28px / 24px / 21px height tiers + semantic Tone pills", func() {
					feedback.InfoPopover("Control Hierarchy", func() string {
						return "Use 28px buttons in modal footers, 24px SM/Chip/Icon buttons in toolbars, and 21px pills in dense status bars."
					})
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					button.Primary("Primary 28px", func() { a.statusToast.Set("Clicked button.Primary (28px)") })
					button.Secondary("Secondary", func() { a.statusToast.Set("Clicked button.Secondary (28px)") })
					button.Danger("Danger", func() { a.statusToast.Set("Clicked button.Danger (28px)") })
					button.Secondary("Modal", func() { a.modalOpen.Set(true) })
					button.Secondary("Push Toast", func() {
						a.toastMgr.Push("Deployment Ready", "All 29 atomic UI packages passed zero-coupling checks.", feedback.ToneSuccess)
					})
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					button.PrimarySM("Save 24px", func() { a.statusToast.Set("Clicked button.PrimarySM (24px)") })
					button.SecondarySM("Export", func() { a.statusToast.Set("Clicked button.SecondarySM (24px)") })
					button.DangerSM("Remove", func() { a.statusToast.Set("Clicked button.DangerSM (24px)") })
					ui.Dynamic(func() {
						active := a.chipActive.Get()
						button.Chip("Chip", "Click to toggle active state", active, func() {
							a.chipActive.Update(func(v bool) bool { return !v })
						})
					})
					button.GhostIcon(icons.Refresh, "Refresh", false, func() {
						a.statusToast.Set("Clicked button.GhostIcon (24px)")
					})
					button.GhostIcon(icons.Pin, "Pinned", true, nil)
				})
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
					button.GhostPill("v0.5", "Release tag", false, nil)
					button.GhostIconTextPill(icons.Lock, "TLS", "Security status", true, nil)
					badge.Status("Neutral", badge.ToneNeutral)
					badge.Status("Accent", badge.ToneAccent)
					badge.Status("Healthy", badge.ToneSuccess)
					badge.Status("Warning", badge.ToneWarning)
					badge.Status("Critical", badge.ToneDanger)
				})
			}, s.Grow(1), s.Basis(0))

			card.Card(func() {
				card.Header(icons.Bolt, "Switches, Segmented & Feedback (input · feedback)", "Atomic reactive form toggles, avatars, progress bars & alerts", nil)
				toggleSig := ui.NewSignal(true)
				checkSig := ui.NewSignal(true)
				segSig := ui.NewSignal("weekly")

				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Wrap(true), s.Gap(8)).Children(func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Wrap(true)).Children(func() {
						input.Switch(toggleSig, "Auto-sync", nil)
						input.Checkbox(checkSig, "Alerts", nil)
						input.Segmented([]input.SegmentOption{
							{Key: "daily", Label: "Day"},
							{Key: "weekly", Label: "Week"},
							{Key: "monthly", Label: "Month"},
						}, segSig, nil)
					})
					ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
						badge.Avatar("AL", badge.ToneAccent, 24)
						badge.Avatar("MK", badge.ToneSuccess, 24)
						badge.Avatar("SR", badge.ToneWarning, 24)
					})
				})

				ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
						feedback.Progress(76, feedback.ToneAccent, "Build Pipeline")
					})
					ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
						feedback.Progress(92, feedback.ToneSuccess, "Test Coverage")
					})
				})
				feedback.Alert("Zero-Coupled Atomic Architecture", "All 29 atomic packages compile with CGO_ENABLED=0 and zero sibling imports.", feedback.ToneSuccess, nil)
			}, s.Grow(1), s.Basis(0))
		})

		// Row 2: ISO 9241-115 Ergonomic Inputs + Empty State Primitive
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			card.Card(func() {
				card.Header(icons.Search, "ISO 9241-115 Inputs (nothing/input)", "input.Search (Esc-to-clear), input.Password (eye toggle) & input.Field", func() {
					feedback.InfoPopover("Ergonomic Inputs", func() string {
						return "input.Search filters the DataTable below live and clears on Escape. input.Password reveals or masks secrets inline."
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
						input.Field("Filter Table Rows", "", "", func() {
							input.Search(a.searchQuery, input.SearchOptions{
								Placeholder: func() string { return "Search service or region (Esc)..." },
							})
						})
					})
					ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
						input.Field("Region Dropdown (input.Select)", "", "", func() {
							input.Select([]input.SelectOption{
								{Key: "all", Label: "All Regions", Detail: "Show every cluster"},
								{Key: "ap-", Label: "Asia Pacific (ap-*)", Detail: "Singapore & Tokyo"},
								{Key: "us-", Label: "North America (us-*)", Detail: "US East & West"},
								{Key: "eu-", Label: "Europe (eu-*)", Detail: "Frankfurt & Ireland"},
							}, a.regionFilter, input.SelectOptions{
								OnChange: func(key string) {
									a.tablePage.Set(0)
								},
							})
						})
					})
					ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
						input.Field("API Secret", "", "", func() {
							input.Password(a.secretText, input.PasswordOptions{
								Placeholder: "Enter API secret...",
							})
						})
					})
				})
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.End)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
						input.Slider(a.timeoutSlider, 20, 300, 10, input.SliderOptions{
							Label:       "Latency SLA Budget (input.Slider)",
							FormatValue: func(v float64) string { return fmt.Sprintf("%.0f ms", v) },
						})
					})
					ui.Box().Style(s.Width(150), s.Shrink(0)).Children(func() {
						input.Field("Replicas (Stepper)", "", "", func() {
							input.NumberStepper(a.replicaStepper, 1, 32, 1, nil)
						})
					})
				})
			}, s.Grow(3), s.Basis(0))

			card.Card(func() {
				card.Header(icons.Folder, "Empty State (nothing/feedback)", "feedback.EmptyState with CTA slot", nil)
				feedback.EmptyState(
					icons.Relay,
					"No Saved Snapshots",
					"Capture a baseline to track latency drift.",
					func() {
						button.PrimarySM("Create Snapshot", func() {
							a.statusToast.Set("Created snapshot from feedback.EmptyState")
						})
					},
				)
			}, s.Grow(2), s.Basis(0))
		})

		// Row 3: Generic Declarative DataTable (github.com/scriptk1d/nothing/table)
		selRowKey := ui.NewSignal("edge-gateway-sg")
		colWidths := table.NewColumnWidths()
		card.Card(func() {
			card.Header(icons.Sort, "Generic Reactive DataTable (nothing/table)", "Multi-row checkboxes, draggable column dividers, client-side pagination & RFC 4180 CSV export", func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					button.SecondarySM("Export CSV", func() {
						cols := []table.Column[serviceRow]{
							{ID: "name", Title: "Service"},
							{ID: "region", Title: "Region"},
							{ID: "latency", Title: "LatencyMS"},
							{ID: "status", Title: "Status"},
						}
						csvOut := table.ExportCSV(baseRows, cols, func(colID string, r serviceRow) string {
							switch colID {
							case "name":
								return r.Name
							case "region":
								return r.Region
							case "latency":
								return fmt.Sprintf("%d", r.LatencyMS)
							default:
								return r.Status
							}
						})
						lines := strings.Count(strings.TrimSpace(csvOut), "\n") + 1
						a.toastMgr.Push("Exported CSV", fmt.Sprintf("Generated %d CSV lines (%d bytes)", lines, len(csvOut)), feedback.ToneSuccess)
					})
					badge.Pill("RESIZABLE · PAGINATED", badge.ToneAccent)
				})
			})
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(a.searchQuery.Get()))
				reg := a.regionFilter.Get()
				filtered := make([]serviceRow, 0, len(baseRows))
				for _, r := range baseRows {
					if reg != "" && reg != "all" && !strings.HasPrefix(r.Region, reg) {
						continue
					}
					if q != "" && !strings.Contains(strings.ToLower(r.Name+" "+r.Region+" "+r.Status), q) {
						continue
					}
					filtered = append(filtered, r)
				}
				table.Render(table.Config[serviceRow]{
					Rows:         filtered,
					SortBy:       a.sortBy,
					SortDesc:     a.sortDesc,
					SelectedKey:  selRowKey,
					SelectedKeys: a.tableSelected,
					ColumnWidths: colWidths,
					Resizable:    true,
					Page:         a.tablePage,
					PageSize:     4,
					RowKey:       func(r serviceRow) string { return r.Name },
					OnRowClick: func(r serviceRow) {
						a.statusToast.Set("Selected row: " + r.Name + " (" + r.Region + ")")
					},
					EmptyText: "No matching services - press Escape inside input.Search to clear.",
					Columns: []table.Column[serviceRow]{
						{
							ID: "name", Title: "Service", Grow: true,
							Less: func(x, y serviceRow) bool { return x.Name < y.Name },
							RenderCell: func(r serviceRow) {
								ui.Text(r.Name).Style(s.Font("monospace"), s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
							},
						},
						{
							ID: "region", Title: "Region", Width: 150,
							Less: func(x, y serviceRow) bool { return x.Region < y.Region },
							RenderCell: func(r serviceRow) {
								ui.Text(r.Region).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
							},
						},
						{
							ID: "latency", Title: "Latency", Width: 100, AlignEnd: true, DefaultDesc: true,
							Less: func(x, y serviceRow) bool { return x.LatencyMS < y.LatencyMS },
							RenderCell: func(r serviceRow) {
								ui.Text(fmt.Sprintf("%d ms", r.LatencyMS)).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
							},
						},
						{
							ID: "status", Title: "Status", Width: 110, AlignEnd: true,
							Less: func(x, y serviceRow) bool { return x.Status < y.Status },
							RenderCell: func(r serviceRow) {
								badge.Status(r.Status, r.Tone)
							},
						},
					},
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
		s.Padding(12, 16),
		s.Gap(10),
		s.Overflow(s.Scroll),
	).Children(func() {
		// 1. Tree Connector Rails + Drill-Down Breadcrumb Bar
		card.Card(func() {
			card.Header(icons.Folder, "Dashed Tree Rails & Drill-Down Breadcrumbs", "Double-click any folder row to drill down; click breadcrumb segments or Up arrow to return", nil)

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
					button.GhostPill("Reset", "Back to root", focus != "root", func() {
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
					showcaseRad(5),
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
								showcaseRad(4),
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
		card.Card(func() {
			allIcons := icons.All()
			card.Header(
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
							showcaseRad(5),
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
