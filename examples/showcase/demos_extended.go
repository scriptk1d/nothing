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
	"github.com/scriptk1d/nothing/chart"
	"github.com/scriptk1d/nothing/code"
	"github.com/scriptk1d/nothing/datetime"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/input"
	"github.com/scriptk1d/nothing/panel"
)

type virtualLogItem struct {
	ID    int
	Level string
	Color s.Color
	Text  string
}

var demoVirtualLogs = func() []virtualLogItem {
	levels := []struct {
		lbl string
		col s.Color
		msg string
	}{
		{"INFO ", s.Hex("#34d399"), "scheduler dispatched worker batch in 1.4ms"},
		{"DEBUG", s.Hex("#38bdf8"), "raft heartbeat ack received from quorum peers"},
		{"INFO ", s.Hex("#a78bfa"), "snapshot compaction finished with zero stalls"},
		{"WARN ", s.Hex("#fbbf24"), "ingress rate-limiter approached 82% burst quota"},
	}
	out := make([]virtualLogItem, 10000)
	for i := range out {
		lv := levels[i%len(levels)]
		out[i] = virtualLogItem{
			ID:    i + 1,
			Level: lv.lbl,
			Color: lv.col,
			Text:  fmt.Sprintf("[22:%02d:%02d.%03d] %s  row #%05d — %s", (i/60)%60, i%60, (i*37)%1000, lv.lbl, i+1, lv.msg),
		}
	}
	return out
}()

func (a *showcaseState) renderChartsDemo() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(8, 12),
		s.Gap(6),
		s.Overflow(s.Scroll),
	).Children(func() {
		// Row 1: 3 KPI Sparkline Summary Cards
		ui.Row().Style(s.Width(s.Fill), s.Gap(10)).Children(func() {
			sparkCard := func(title, val, delta string, col s.Color, data []float64) {
				card.Card(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Column().Style(s.Gap(1)).Children(func() {
							ui.Text(title).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
							ui.Text(val).Style(s.FontSize(16.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
						})
						badge.Pill(delta, badge.ToneSuccess)
					})
					chart.Sparkline(data, col, chart.SparklineOptions{
						Height:   16,
						Smooth:   true,
						FillArea: true,
					})
				}, s.Grow(1), s.Basis(0), s.Padding(8, 12), s.Gap(4))
			}

			sparkCard("Requests / Sec", "18,420", "+14.2%", s.Hex("#3b82f6"), []float64{112, 128, 124, 145, 139, 162, 158, 176, 184})
			sparkCard("P99 Latency", "6.4 ms", "-1.8 ms", s.Hex("#34d399"), []float64{11.2, 9.8, 10.1, 8.9, 8.2, 7.6, 7.1, 6.8, 6.4})
			sparkCard("Cache Hit Ratio", "98.7%", "+0.6%", s.Hex("#a78bfa"), []float64{94.1, 95.0, 95.8, 96.2, 97.1, 97.5, 98.0, 98.4, 98.7})
		})

		// Row 2: Multi-Series Smooth Area/Line Chart + Multi-Series StackedBarChart
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			card.Card(func() {
				card.Header(
					icons.Display,
					"Smooth Area Chart (chart.LineChart)",
					"Hover GPU crosshair with OKLab gradient",
					func() {
						badge.Pill("GPU PATH", badge.ToneAccent)
					},
				)
				chart.LineChart(
					[]string{"00:00", "04:00", "08:00", "12:00", "16:00", "20:00", "24:00"},
					[]chart.Series{
						{Name: "Ingress Mbps", Values: []float64{320, 290, 480, 740, 690, 860, 790}, Color: s.Hex("#3b82f6")},
						{Name: "Egress Mbps", Values: []float64{210, 195, 340, 510, 495, 610, 560}, Color: s.Hex("#22d3ee")},
					},
					chart.LineChartOptions{
						Height:      82,
						Smooth:      true,
						AreaFill:    true,
						ZeroBase:    true,
						FormatValue: func(v float64) string { return fmt.Sprintf("%.0f Mbps", v) },
					},
				)
			}, s.Grow(3), s.Basis(0), s.Padding(10, 12), s.Gap(6))

			card.Card(func() {
				card.Header(icons.Container, "Traffic Stack (chart.StackedBarChart)", "Multi-layer protocol breakdown", nil)
				chart.StackedBarChart(
					[]string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
					[]chart.StackedSeries{
						{Name: "gRPC", Values: []float64{42, 48, 54, 58, 64, 38, 35}, Color: s.Hex("#3b82f6")},
						{Name: "HTTPS", Values: []float64{28, 31, 35, 34, 39, 24, 22}, Color: s.Hex("#34d399")},
						{Name: "QUIC", Values: []float64{16, 19, 22, 26, 29, 18, 17}, Color: s.Hex("#a78bfa")},
					},
					chart.StackedBarOptions{
						Height:      96,
						ShowLegend:  true,
						FormatValue: func(v float64) string { return fmt.Sprintf("%.0f Gbps", v) },
					},
				)
			}, s.Grow(2), s.Basis(0), s.Padding(10, 12), s.Gap(6))
		})

		// Row 3: RadarChart + BarChart + DonutChart (3 balanced columns)
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			card.Card(func() {
				card.Header(icons.Star, "Capability Profile (chart.RadarChart)", "Multi-axis polygon spider web", nil)
				chart.RadarChart(
					[]string{"RPS", "Latency", "SLA", "Cache", "Density", "Scale"},
					[]chart.RadarSeries{
						{Name: "v0.4", Values: []float64{94, 91, 96, 98, 88, 93}, Color: s.Hex("#3b82f6")},
						{Name: "Base", Values: []float64{70, 66, 80, 82, 64, 72}, Color: s.Hex("#34d399")},
					},
					chart.RadarOptions{Size: 102, MaxValue: 100, Rings: 4, ShowLegend: true, ShowDots: true},
				)
			}, s.Grow(1), s.Basis(0), s.Padding(10, 12), s.Gap(4))

			card.Card(func() {
				card.Header(icons.Sort, "Regional Throughput (chart.BarChart)", "Rounded GPU columns + grid", nil)
				chart.BarChart([]chart.BarItem{
					{Label: "ap-sg", Value: 840, Color: s.Hex("#3b82f6")},
					{Label: "ap-tk", Value: 710, Color: s.Hex("#22d3ee")},
					{Label: "us-w2", Value: 920, Color: s.Hex("#34d399")},
					{Label: "us-e1", Value: 660, Color: s.Hex("#a78bfa")},
					{Label: "eu-c1", Value: 590, Color: s.Hex("#f59e0b")},
				}, chart.BarChartOptions{
					Height:      96,
					FormatValue: func(v float64) string { return fmt.Sprintf("%.0f", v) },
				})
			}, s.Grow(1), s.Basis(0), s.Padding(10, 12), s.Gap(6))

			card.Card(func() {
				card.Header(icons.Cpu, "Allocation (chart.DonutChart)", "Ring sectors + center KPI", nil)
				chart.DonutChart([]chart.DonutSlice{
					{Label: "Compute", Value: 48, Color: s.Hex("#3b82f6")},
					{Label: "Storage", Value: 27, Color: s.Hex("#a78bfa")},
					{Label: "Cache", Value: 15, Color: s.Hex("#34d399")},
					{Label: "Control", Value: 10, Color: s.Hex("#fbbf24")},
				}, chart.DonutChartOptions{
					Diameter:    100,
					Thickness:   15,
					CenterTitle: "100%",
					CenterSub:   "Pool",
					FormatValue: func(v float64) string { return fmt.Sprintf("%.0fG", v) },
				})
			}, s.Grow(1), s.Basis(0), s.Padding(10, 12), s.Gap(6))
		})

		// Row 4: Radial Arc Gauges + 2D Regional Latency Heatmap
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			card.Card(func() {
				card.Header(icons.Bolt, "Radial Arc Gauges (chart.Gauge)", "240-degree GPU threshold meters (emerald / amber / coral)", nil)
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceAround), s.Align(s.Center)).Children(func() {
					chart.Gauge(38, 0, 100, chart.GaugeOptions{Diameter: 88, Label: "CPU Load"})
					chart.Gauge(74, 0, 100, chart.GaugeOptions{Diameter: 88, Label: "Memory RSS"})
					chart.Gauge(99.4, 0, 100, chart.GaugeOptions{
						Diameter:    88,
						Label:       "SLA Uptime",
						Color:       s.Hex("#3b82f6"),
						FormatValue: func(v float64) string { return fmt.Sprintf("%.1f%%", v) },
					})
				})
			}, s.Grow(1), s.Basis(0), s.Padding(10, 12), s.Gap(4))

			card.Card(func() {
				card.Header(icons.Globe, "Cross-Region Latency Matrix (chart.Heatmap)", "Alpha-interpolated 2D intensity grid in milliseconds", nil)
				chart.Heatmap(
					[]string{"ap-sg", "ap-tk", "us-w2", "eu-c1"},
					[]string{"00h", "04h", "08h", "12h", "16h", "20h"},
					[][]float64{
						{4, 5, 8, 12, 9, 6},
						{14, 16, 22, 28, 19, 15},
						{34, 31, 45, 62, 54, 38},
						{48, 52, 74, 88, 79, 58},
					},
					chart.HeatmapOptions{BaseColor: s.Hex("#38bdf8"), CellHeight: 15, ShowValues: true},
				)
			}, s.Grow(1), s.Basis(0), s.Padding(10, 12), s.Gap(4))
		})
	})
}

func (a *showcaseState) renderEnterpriseDemo() {
	const sampleGoSnippet = `package main

import "github.com/scriptk1d/nothing/window"

// Launch detached OS window from floating workbench
func openPanel(mgr *window.Manager) {
    sw := mgr.Open(window.SubWindowSpec{ID: "metrics", Width: 420})
    mgr.Snap(sw.ID, window.SnapRight)
}`

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(14, 16),
		s.Gap(12),
		s.Overflow(s.Scroll),
	).Children(func() {
		// Row 1: Workflow Stepper + Slide-Over Drawer Trigger
		card.Card(func() {
			card.Header(
				icons.Bolt,
				"Workflow Stepper & Slide-Over Drawer (nothing/panel)",
				"Click any stage or Advance Step, or open left/right/bottom slide-over drawers",
				func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
						button.SecondarySM("Advance Step", func() {
							next := (a.wizardStep.Peek() + 1) % 4
							a.wizardStep.Set(next)
						})
						button.PrimarySM("Open Right Drawer", func() {
							a.drawerSide.Set(string(panel.DrawerRight))
							a.drawerOpen.Set(true)
						})
					})
				},
			)
			panel.Stepper([]panel.StepItem{
				{Title: "Schedule", Subtitle: "Date & window"},
				{Title: "Configure", Subtitle: "Policy & limits"},
				{Title: "Canary", Subtitle: "25% traffic"},
				{Title: "Promote", Subtitle: "Global rollout"},
			}, a.wizardStep, panel.StepperOptions{Clickable: true})
		})

		// Row 2: Date/Time Pickers (nothing/datetime) + Accordion & Timeline (nothing/panel)
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			card.Card(func() {
				card.Header(icons.Calendar, "Date, Time & Range Pickers (nothing/datetime)", "Popover DatePicker, 24h TimePicker, DateRangePicker presets & inline Calendar", nil)
				ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
						input.Field("Release Date", "", "", func() {
							datetime.DatePicker(a.pickedDate, datetime.DatePickerOptions{TodayISO: "2026-12-27"})
						})
					})
					ui.Box().Style(s.Width(108), s.Shrink(0)).Children(func() {
						input.Field("Window (24h)", "", "", func() {
							datetime.TimePicker(a.pickedTime, datetime.TimePickerOptions{MinuteStep: 15})
						})
					})
				})
				input.Field("Audit Window (Presets + Range Highlight)", "", "", func() {
					datetime.DateRangePicker(a.rangeStart, a.rangeEnd, datetime.DateRangeOptions{TodayISO: "2026-12-27"})
				})
			}, s.Grow(1), s.Basis(0))

			card.Card(func() {
				card.Header(icons.Explorer, "Accordion & Activity Timeline (nothing/panel)", "Collapsible disclosure sections beside a semantic event rail", nil)
				ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Start)).Children(func() {
					ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
						panel.Accordion([]panel.AccordionItem{
							{
								ID: "tls", Title: "Transport Security", Subtitle: "mTLS 1.3 strict", Badge: "ACTIVE",
								Icon: icons.Lock,
								Body: func() {
									ui.Text("Automatic certificate rotation every 24h across all regional gateways.").
										Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
								},
							},
							{
								ID: "quota", Title: "Burst Rate Quotas", Subtitle: "Token-bucket limiter", Badge: "10K RPS",
								Icon: icons.Shield,
								Body: func() {
									ui.Text("Per-tenant burst ceiling set to 10,000 requests/sec with graceful retry headers.").
										Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
								},
							},
						}, a.accordionOpen, panel.AccordionOptions{})
					})
					ui.Box().Style(s.Grow(1), s.Basis(0)).Children(func() {
						panel.Timeline([]panel.TimelineEvent{
							{Title: "Schema validated", Timestamp: "21:48:10", Detail: "28 atomic packages verified", Tone: panel.ToneSuccess},
							{Title: "Canary shifted to 25%", Timestamp: "21:52:04", Detail: "Zero error-rate regression", Tone: panel.ToneAccent},
							{Title: "Rollout scheduled", Timestamp: "22:00:00", Detail: "Awaiting maintenance window", Tone: panel.ToneWarning},
						})
					})
				})
			}, s.Grow(1), s.Basis(0))
		})

		// Row 3: Syntax-Highlighted CodeBlock, Multi-Line Textarea & 10,000-Row VirtualList (nothing/code)
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			card.Card(func() {
				card.Header(icons.Terminal, "Syntax CodeBlock & Textarea (nothing/code)", "Pure-Go lexical highlighter with line numbers + multi-line editor", nil)
				code.CodeBlock(sampleGoSnippet, code.CodeBlockOptions{
					Language:    "go",
					Title:       "detach_window.go",
					LineNumbers: true,
					MaxHeight:   178,
					OnCopy: func(_ string) {
						a.toastMgr.Push("Copied Snippet", "Go source copied from code.CodeBlock.", feedback.ToneSuccess)
					},
				})
				code.Textarea(a.notesText, code.TextareaOptions{
					Placeholder: "Write release notes or configuration...",
					Height:      66,
					Monospace:   true,
					ShowMetrics: true,
					OnCopy: func(_ string) {
						a.toastMgr.Push("Copied Notes", "Textarea contents copied.", feedback.ToneAccent)
					},
				})
			}, s.Grow(1), s.Basis(0))

			card.Card(func() {
				card.Header(icons.Server, "10,000-Row Virtualized Stream (code.VirtualList)", "O(visible) GPU list materializing only on-screen rows", nil)
				code.VirtualList(demoVirtualLogs, func(r virtualLogItem) int { return r.ID }, code.VirtualListOptions[virtualLogItem, int]{
					Title:     "Cluster Event Stream",
					Height:    278,
					RowHeight: 22,
					Selected:  a.virtualSel,
					OnActivate: func(item virtualLogItem) {
						a.toastMgr.Push(fmt.Sprintf("Log #%d", item.ID), item.Text, feedback.ToneNeutral)
					},
					RenderRow: func(item virtualLogItem, _ int, selected bool) {
						fg := item.Color
						if selected {
							fg = s.Palette.Text
						}
						ui.Row().Style(s.Width(s.Fill), s.Height(22), s.Padding(0, 10), s.Align(s.Center)).Children(func() {
							ui.Text(item.Text).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(fg), s.SingleLine(true))
						})
					},
				})
			}, s.Grow(1), s.Basis(0))
		})
	})
}

func (a *showcaseState) renderDemoDrawer() {
	side := panel.DrawerSide(a.drawerSide.Get())
	panel.Drawer(panel.DrawerConfig{
		Open:     a.drawerOpen,
		Side:     side,
		Size:     360,
		Title:    "Release Inspector Drawer",
		Subtitle: "Slide-over overlay from github.com/scriptk1d/nothing/panel",
		Body: func() {
			ui.Text("Drawers keep contextual inspection, forms, and live timelines accessible without leaving the current workspace view.").
				Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			datetime.Calendar(a.pickedDate, datetime.CalendarOptions{TodayISO: "2026-12-27"})
			panel.Timeline([]panel.TimelineEvent{
				{Title: "Drawer opened", Timestamp: "Now", Detail: "Docked to " + string(side) + " edge", Tone: panel.ToneAccent},
				{Title: "Zero sibling coupling", Timestamp: "CI Gate", Detail: "All 28 packages verified", Tone: panel.ToneSuccess},
			})
		},
		Footer: func() {
			button.Secondary("Left Side", func() { a.drawerSide.Set(string(panel.DrawerLeft)) })
			button.Secondary("Bottom", func() { a.drawerSide.Set(string(panel.DrawerBottom)) })
			button.Primary("Done", func() { a.drawerOpen.Set(false) })
		},
	})
}
