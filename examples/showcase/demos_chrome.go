// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/badge"
	"github.com/scriptk1d/nothing/button"
	"github.com/scriptk1d/nothing/card"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/theme"
	"github.com/scriptk1d/nothing/window"
)

func (a *showcaseState) renderOverviewDemo() {
	allThemes := theme.List()
	allIcons := icons.All()

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(18),
		s.Gap(16),
		s.Overflow(s.Scroll),
	).Children(func() {
		// Row 1: 4 TailwindAdmin-style KPI Summary Cards
		ui.Row().Style(s.Width(s.Fill), s.Gap(12)).Children(func() {
			renderKPICard("Atomic Packages", "29", "Zero sibling coupling", icons.Container, s.Hex("#3b82f6"), func() {
				a.activeSection.Set("controls")
			})
			renderKPICard("Built-In Themes", fmt.Sprintf("%d", len(allThemes)), "OKLab dark & light", icons.Star, s.Hex("#a78bfa"), func() {
				a.activeSection.Set("theme")
			})
			renderKPICard("Vector Icons", fmt.Sprintf("%d", len(allIcons)), "16x16 pure-path SVG", icons.Bolt, s.Hex("#22d3ee"), func() {
				a.activeSection.Set("tree_icons")
			})
			renderKPICard("Topology Editor", "23 Nodes · SVG", "Sugiyama DAG & auto-groups", icons.Globe, s.Hex("#34d399"), func() {
				a.activeSection.Set("topology")
			})
		})

		// Row 2: Component Catalog Cards (2 columns)
		ui.Row().Style(s.Width(s.Fill), s.Gap(14), s.Align(s.Start)).Children(func() {
			// Left: Quick Launch Component Directory
			ui.Column().Style(s.Grow(3), s.Basis(0), s.MinWidth(0), s.Gap(12)).Children(func() {
				card.Card(func() {
					card.Header(
						icons.Display,
						"Component Directory",
						"Jump directly to any interactive gallery section",
						func() {
							button.PrimarySM("Open Topology", func() {
								a.activeSection.Set("topology")
							})
						},
					)

					catalogRow := func(icon *ui.SVG, name, pkg, desc, section, badgeLabel string, tone badge.Tone) {
						ui.Row().
							OnClick(func() { a.activeSection.Set(section) }).
							Style(
								s.Width(s.Fill),
								s.Padding(8, 10),
								showcaseRad(6),
								s.Align(s.Center),
								s.Justify(s.SpaceBetween),
								s.Gap(10),
								s.Background(s.Palette.Background),
								s.BorderWidth(1),
								s.BorderColor(s.Palette.Border),
								s.Hover(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Row().Style(s.Align(s.Center), s.Gap(10), s.MinWidth(0)).Children(func() {
									ui.Box().Style(
										s.Width(26), s.Height(26), showcaseRad(6),
										s.Background(s.Palette.Accent.Alpha(0.14)),
										s.Align(s.Center), s.Justify(s.Center), s.Shrink(0),
									).Children(func() {
										ui.Icon(icon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
									})
									ui.Column().Style(s.Gap(1), s.MinWidth(0)).Children(func() {
										ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
											ui.Text(name).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
											ui.Text(pkg).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
										})
										ui.Text(desc).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.Overflow(s.Clip))
									})
								})
								badge.Status(badgeLabel, tone)
							})
					}

					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						catalogRow(icons.Refresh, "Loading & Motion", "nothing/loading", "12 GPU vector spinners, indeterminate/shimmer bars, shimmer skeletons & container scrims", "loading", "New", badge.ToneAccent)
						catalogRow(icons.Folder, "Files & Transfers", "explorer · transfer", "Commander dual-pane VFS/OS file browser with drag-copy & live throughput/ETA queue", "files", "New", badge.ToneSuccess)
						catalogRow(icons.Shield, "Forms & HexView", "form · hexview", "Schema-driven conditional form wizard & virtualized 16-byte/row Hex + ASCII inspector", "forms_hex", "New", badge.ToneAccent)
						catalogRow(icons.Cpu, "Charts & Metrics", "nothing/chart", "GPU Line/Area, Bar, StackedBar, Donut, Gauge, Heatmap & Radar spider charts", "charts", "Charts", badge.ToneSuccess)
						catalogRow(icons.Globe, "Topology", "nothing/topology", "Sugiyama DAG auto-layout, auto-framed groups, arrow-key nudging & vector SVG export", "topology", "Canvas", badge.ToneSuccess)
						catalogRow(icons.Display, "Windows & Tabs", "nothing/window", "Frameless GPU titlebar, 8-edge resize, Aero Snap split memory & OS window detach", "windows", "Chrome", badge.ToneAccent)
						catalogRow(icons.Edit, "Markdown Studio", "nothing/markdown", "CommonMark + GFM AST parser, inline badges/images, HTML exporter & Split Studio", "markdown", "GFM", badge.ToneSuccess)
						catalogRow(icons.Calendar, "Date, Panels & Code", "datetime · panel · code", "Calendar, DateRangePicker, Stepper, Drawer, Accordion, Timeline, CodeBlock & VirtualList", "enterprise", "Suite", badge.ToneAccent)
						catalogRow(icons.Edit, "Controls & Table", "button · badge · input · table", "Decoupled atomic packages: button, badge, card, input, feedback, dialog, table, zoom", "controls", "UI Kit", badge.ToneNeutral)
						catalogRow(icons.Container, "Kanban Board", "nothing/kanban", "Drag-and-drop workflow lanes, WIP limits, priority stripes & inline card creation", "kanban", "Board", badge.ToneWarning)
						catalogRow(icons.Settings, "Inspector & Color", "inspector · colorpicker", "Unified/Split LCS DiffViewer, collapsible JSONTree, PropertyGrid & 2D GPU ColorPicker", "devtools", "DevTools", badge.ToneAccent)
						catalogRow(icons.SplitH, "Split Panes", "nothing/layout", "4-directional recursive split-pane tree with zoom & edge snap-collapse", "split", "Layout", badge.ToneWarning)
						catalogRow(icons.Star, "Theme Studio", "nothing/theme", "OKLab palette derivation across 617 themes plus 16-color ANSI editor", "theme", "OKLab", badge.ToneAccent)
						catalogRow(icons.Command, "Keymap & Palette", "nothing/keymap", "Live shortcut chord recorder, conflict detector & Ctrl+K Command Palette", "keymap", "Input", badge.ToneNeutral)
					})
				})
			})

			// Right: Live Theme Preview & Architecture Highlights
			ui.Column().Style(s.Grow(2), s.Basis(0), s.MinWidth(0), s.Gap(12)).Children(func() {
				card.Card(func() {
					card.Header(
						icons.Star,
						"Instant Theme Preview",
						"Switch themes live across every widget",
						nil,
					)
					ui.Dynamic(func() {
						cur := a.themeMgr.Name.Get()
						ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6)).Children(func() {
							for _, name := range theme.Featured() {
								n := name
								button.Chip(n, "Apply "+n, cur == n, func() {
									a.themeMgr.SetByName(n)
									a.statusToast.Set("Switched theme to " + n)
								})
							}
						})
					})
				})

				card.Card(func() {
					card.Header(
						icons.Shield,
						"Design Guarantees",
						"Production constraints enforced by CI",
						nil,
					)
					bullet := func(title, detail string, col s.Color) {
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8)).Children(func() {
							ui.Box().Style(s.Width(6), s.Height(6), showcaseRad(3), s.Background(col), s.Shrink(0))
							ui.Column().Style(s.Gap(1), s.MinWidth(0)).Children(func() {
								ui.Text(title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
								ui.Text(detail).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
							})
						})
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						bullet("100% Pure Go (CGO_ENABLED=0)", "Zero C toolchains on Linux, macOS, and Windows", s.Hex("#34d399"))
						bullet("29 Zero-Coupled Atomic Packages", "Import individual primitives without transitive bloat", s.Hex("#3b82f6"))
						bullet("OKLab Contrast Engine", "Automatic dark & light surface derivation", s.Hex("#a78bfa"))
						bullet("Dual SPDX Licensed", "MIT AND LicenseRef-MITNC-1.0 across all packages", s.Hex("#fbbf24"))
					})
				})
			})
		})
	})
}

func renderKPICard(label, value, sub string, icon *ui.SVG, accent s.Color, onClick func()) {
	ui.Column().
		OnClick(onClick).
		Style(
			s.Grow(1),
			s.Basis(0),
			s.MinWidth(0),
			s.Padding(14),
			s.Gap(6),
			showcaseRad(8),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(accent.Alpha(0.75))),
			s.Cursor(s.CursorPointer),
		).
		Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Medium), s.TextColor(s.Palette.TextMuted))
				ui.Box().Style(
					s.Width(26), s.Height(26), showcaseRad(6),
					s.Background(accent.Alpha(0.15)),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(accent))
				})
			})
			ui.Text(value).Style(s.FontSize(20), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.SingleLine(true))
			ui.Text(sub).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
}

func (a *showcaseState) renderWindowsDemo() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(16),
		s.Gap(12),
		s.Overflow(s.Clip),
	).Children(func() {
		// Top controls bar for spawning floating sub-windows & opening modal
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				button.PrimarySM("Open Metrics Window", func() {
					a.winMgr.Open(window.SubWindowSpec{
						ID: "metrics", Title: "Cluster Metrics", Badge: "LIVE", Icon: icons.Cpu,
						X: 28, Y: 22, Width: 360, Height: 220,
					})
				})
				button.SecondarySM("Open Inspector Window", func() {
					a.winMgr.Open(window.SubWindowSpec{
						ID: "inspector", Title: "Route Inspector", Badge: "FLOAT", Icon: icons.Globe,
						X: 416, Y: 44, Width: 370, Height: 230,
					})
				})
				button.SecondarySM("Open Log Tail", func() {
					a.winMgr.Open(window.SubWindowSpec{
						ID: "logs", Title: "Audit Stream", Badge: "TAIL", Icon: icons.Terminal,
						X: 160, Y: 140, Width: 390, Height: 200,
					})
				})
				button.SecondarySM("Cascade", func() {
					a.winMgr.Cascade(28, 22, 30)
				})
				button.SecondarySM("Tile Grid", func() {
					a.winMgr.TileGrid()
				})
				button.SecondarySM("Modal", func() {
					a.modalOpen.Set(true)
				})
			})
			ui.Dynamic(func() {
				cnt := len(a.winMgr.Windows.Get())
				det := len(a.winMgr.Detached.Get())
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					if det > 0 {
						button.SecondarySM(fmt.Sprintf("Dock All (%d)", det), func() {
							a.winMgr.DockAll()
						})
					}
					badge.Status(fmt.Sprintf("%d Floating · %d OS Detached", cnt, det), badge.ToneAccent)
				})
			})
		})

		// Interactive Desktop Window Preview Frame (TitleBar + TabStrip + Floating Sub-Windows Layer)
		ui.Column().Style(
			s.Width(s.Fill),
			s.Grow(1),
			s.MinHeight(0),
			showcaseRad(8),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
			s.Shadow(s.BoxShadow{Y: 6, Blur: 20, Color: s.RGBA(0, 0, 0, 0.28)}),
			s.Overflow(s.Clip),
		).Children(func() {
			// Embedded Frameless TitleBar preview
			window.RenderTitleBar(window.TitleBarConfig{
				BrandIcon:     icons.Terminal,
				BrandTitle:    "workspace",
				VersionBadge:  "v0.5",
				ShowWinChrome: true,
				CenterTitle: func() string {
					return "Embedded Frameless TitleBar & Window Chrome"
				},
				Menus: []window.MenuSpec{
					{Label: "File", Populate: func(m *ui.Menu) {
						m.Item("New Floating Window").OnClick(func() {
							a.winMgr.Open(window.SubWindowSpec{ID: "logs", Title: "Audit Stream", Badge: "TAIL", Icon: icons.Terminal})
						})
					}},
					{Label: "View", Populate: func(m *ui.Menu) {
						m.Item("Open Compact Modal").OnClick(func() { a.modalOpen.Set(true) })
					}},
				},
				Controls: window.WindowControlsConfig{
					Maximized: a.previewWinMax,
					OnMinimize: func() {
						wins := a.winMgr.Windows.Peek()
						allMin := len(wins) > 0
						for _, sw := range wins {
							if !sw.Minimized.Peek() {
								allMin = false
								break
							}
						}
						for _, sw := range wins {
							if allMin {
								a.winMgr.RestoreMinimized(sw.ID)
							} else {
								a.winMgr.Minimize(sw.ID)
							}
						}
						a.statusToast.Set("Preview workspace: toggled minimized dock state")
					},
					OnMaximize: func() {
						next := !a.previewWinMax.Peek()
						a.previewWinMax.Set(next)
						if actID := a.winMgr.Active.Peek(); actID != "" {
							a.winMgr.ToggleMaximize(actID)
						}
					},
					OnClose: func() {
						if actID := a.winMgr.Active.Peek(); actID != "" {
							a.winMgr.Close(actID)
							a.statusToast.Set("Closed active sub-window: " + actID)
						}
					},
				},
			})

			// Embedded Ergonomic TabStrip preview
			ui.Dynamic(func() {
				tabs := a.demoTabs.Get()
				activeTab := a.demoActiveTab.Get()
				window.RenderTabStrip(window.TabStripConfig{
					Tabs:     tabs,
					ActiveID: activeTab,
					OnSelect: func(id string) {
						a.demoActiveTab.Set(id)
					},
					OnTogglePin: func(id string) {
						cur := a.demoTabs.Peek()
						next := make([]window.TabItem, len(cur))
						copy(next, cur)
						for i := range next {
							if next[i].ID == id {
								next[i].Pinned = !next[i].Pinned
							}
						}
						a.demoTabs.Set(next)
					},
					OnSetColor: func(id, hex string) {
						cur := a.demoTabs.Peek()
						next := make([]window.TabItem, len(cur))
						copy(next, cur)
						for i := range next {
							if next[i].ID == id {
								next[i].BadgeHex = hex
							}
						}
						a.demoTabs.Set(next)
					},
					OnMove: func(fromID, toID string) {
						a.demoTabs.Set(window.MoveTab(a.demoTabs.Peek(), fromID, toID))
					},
					OnDuplicate: func(id string) {
						cur := a.demoTabs.Peek()
						for _, t := range cur {
							if t.ID == id {
								cp := t
								cp.ID = fmt.Sprintf("%s-copy-%d", t.ID, len(cur)+1)
								cp.Title = t.Title + " Copy"
								cp.Pinned = false
								a.demoTabs.Set(append(append([]window.TabItem{}, cur...), cp))
								a.demoActiveTab.Set(cp.ID)
								break
							}
						}
					},
					OnDetachTab: func(id string) {
						cur := a.demoTabs.Peek()
						var torn *window.TabItem
						next := make([]window.TabItem, 0, len(cur))
						for _, t := range cur {
							if t.ID == id && !t.Pinned {
								cp := t
								torn = &cp
							} else {
								next = append(next, t)
							}
						}
						if torn != nil {
							a.demoTabs.Set(next)
							a.winMgr.Open(window.SubWindowSpec{
								ID: "tabwin-" + torn.ID, Title: torn.Title, Badge: "TORN TAB", Icon: torn.Icon,
							})
							a.toastMgr.Push("Tab Torn Off", "Converted "+torn.Title+" into a floating window.", feedback.ToneAccent)
						}
					},
					OnClose: func(id string) {
						cur := a.demoTabs.Peek()
						next := make([]window.TabItem, 0, len(cur))
						for _, t := range cur {
							if t.ID != id {
								next = append(next, t)
							}
						}
						a.demoTabs.Set(next)
					},
					OnCloseOthers: func(keepID string) {
						a.demoTabs.Set(window.CloseOtherTabs(a.demoTabs.Peek(), keepID))
					},
					OnCloseRight: func(fromID string) {
						a.demoTabs.Set(window.CloseTabsToRight(a.demoTabs.Peek(), fromID))
					},
					OnNewTab: func() {
						cur := a.demoTabs.Peek()
						id := fmt.Sprintf("tab-%d", len(cur)+1)
						next := append(append([]window.TabItem{}, cur...), window.TabItem{
							ID: id, Title: fmt.Sprintf("node-%02d", len(cur)+1), BadgeHex: "#3b82f6", Icon: icons.Server,
						})
						a.demoTabs.Set(next)
						a.demoActiveTab.Set(id)
					},
				})
			})

			// Floating Sub-Windows Desktop Area
			ui.Box().Style(
				s.Width(s.Fill),
				s.Grow(1),
				s.MinHeight(0),
				s.Position(s.Relative),
				s.Overflow(s.Clip),
				s.Background(s.Palette.Background),
			).Children(func() {
				// Subtle background hint when all windows are closed
				ui.Dynamic(func() {
					if len(a.winMgr.Windows.Get()) == 0 {
						feedback.EmptyState(
							icons.Display,
							"No Floating Sub-Windows Open",
							"Use the toolbar buttons above to spawn draggable, resizable, shadeable sub-windows.",
							nil,
						)
					}
				})

				// Z-Ordered Floating Sub-Windows Layer
				var renderSubWindowBody func(sw *window.SubWindow)
				renderSubWindowBody = func(sw *window.SubWindow) {
					ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(12), s.Gap(8)).Children(func() {
						switch sw.ID {
						case "metrics":
							ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
								ui.Text("CPU Utilization").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
								ui.Text("24.8%").Style(s.Font("monospace"), s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Hex("#34d399")))
							})
							ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
								ui.Text("Memory RSS").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
								ui.Text("3.4 / 16.0 GB").Style(s.Font("monospace"), s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
							})
							ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
								ui.Text("Network Throughput").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
								ui.Text("RX 118 MB/s · TX 94 MB/s").Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Hex("#22d3ee")))
							})
							ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
							ui.Text("Drag any edge or corner to resize, drag titlebar to edges/corners for Aero Snap, or click Pop Out to detach into a native OS window.").
								Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.LineHeight(1.4))
						case "inspector":
							ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween)).Children(func() {
								ui.Text("Primary Gateway").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
								badge.Status("REACHABLE", badge.ToneSuccess)
							})
							ui.Box().Style(
								s.Width(s.Fill), s.Padding(8, 10), showcaseRad(6),
								s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							).Children(func() {
								ui.Text("default via 203.0.113.1 dev eth0 metric 100").Style(
									s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.Accent),
								)
							})
							ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
								button.SecondarySM("Snap Left", func() { a.winMgr.Snap(sw.ID, window.SnapLeft) })
								button.SecondarySM("Pop Out", func() { a.winMgr.Detach(sw.ID, renderSubWindowBody) })
								button.PrimarySM("Topology", func() { a.activeSection.Set("topology") })
							})
						default:
							ui.Box().Style(
								s.Width(s.Fill), s.Grow(1), s.Padding(8, 10), showcaseRad(6),
								s.Background(s.Palette.Background), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							).Children(func() {
								ui.Column().Style(s.Gap(4)).Children(func() {
									ui.Text("[19:42:01] INFO  worker pool scaled to 8 instances").Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Hex("#34d399")))
									ui.Text("[19:42:04] INFO  cache warmup completed in 140ms").Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Hex("#a78bfa")))
									ui.Text("[19:42:08] WARN  rate-limiter threshold at 82%").Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Hex("#fbbf24")))
								})
							})
						}
					})
				}
				window.RenderLayer(a.winMgr, renderSubWindowBody)
			})
		})
	})
}
