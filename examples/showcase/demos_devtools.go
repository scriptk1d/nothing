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
	"github.com/scriptk1d/nothing/colorpicker"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/input"
	"github.com/scriptk1d/nothing/inspector"
	"github.com/scriptk1d/nothing/kanban"
)

func newSampleKanbanBoard() *kanban.BoardState {
	cols := []kanban.ColumnSpec{
		{ID: "backlog", Title: "Backlog", Accent: s.Hex("#94a3b8")},
		{ID: "active", Title: "In Progress", Accent: s.Hex("#3b82f6"), WIPLimit: 3},
		{ID: "review", Title: "Code Review", Accent: s.Hex("#a855f7"), WIPLimit: 2},
		{ID: "shipped", Title: "Shipped", Accent: s.Hex("#34d399")},
	}
	cards := []kanban.CardItem{
		{
			ID: "kb-1", ColumnID: "backlog",
			Title:       "Multi-monitor DPI snapshot persistence",
			Description: "Restore detached OS window bounds per display profile.",
			Tag:         "Window", Assignee: "SK", Priority: kanban.PriorityMedium,
		},
		{
			ID: "kb-2", ColumnID: "backlog",
			Title:       "Custom shader backdrop blur transitions",
			Description: "Optional GPU blur pass behind modal dialogs.",
			Tag:         "GPU", Assignee: "AL", Priority: kanban.PriorityLow,
		},
		{
			ID: "kb-3", ColumnID: "active",
			Title:       "23 zero-coupled atomic UI packages",
			Description: "Enforce zero sibling imports in AST unit tests & CI.",
			Tag:         "Architecture", Assignee: "SK", Priority: kanban.PriorityCritical,
		},
		{
			ID: "kb-4", ColumnID: "active",
			Title:       "2D HSV Saturation-Value color picker",
			Description: "GPU gradient canvas with rainbow hue slider & hex sync.",
			Tag:         "Color", Assignee: "MK", Priority: kanban.PriorityHigh,
		},
		{
			ID: "kb-5", ColumnID: "review",
			Title:       "Unified & Split LCS DiffViewer",
			Description: "Dual line-number gutters with +added / -deleted stats.",
			Tag:         "Inspector", Assignee: "SR", Priority: kanban.PriorityHigh,
		},
		{
			ID: "kb-6", ColumnID: "shipped",
			Title:       "8-edge resize, Aero Snap & OS window detach",
			Description: "Native mygo.NewWindow pop-out with Dock Back support.",
			Tag:         "Chrome", Assignee: "SK", Priority: kanban.PriorityHigh,
		},
		{
			ID: "kb-7", ColumnID: "shipped",
			Title:       "ReactFlow-aligned topology diagram studio",
			Description: "LR/TB layout, 4-side ports, marquee & JSON import/export.",
			Tag:         "Topology", Assignee: "AL", Priority: kanban.PriorityMedium,
		},
	}
	return kanban.NewBoardState(cols, cards)
}

func (a *showcaseState) renderKanbanDemo() {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(14, 16),
		s.Gap(10),
		s.Overflow(s.Clip),
	).Children(func() {
		// Board Toolbar: Search filter + Quick add + Total count
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.Grow(1), s.MaxWidth(420)).Children(func() {
				input.Search(a.kanbanBoard.Filter, input.SearchOptions{
					Placeholder: func() string { return "Filter cards by title, tag, or assignee (Esc)..." },
				})
			})
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				button.SecondarySM("Reset Board", func() {
					fresh := newSampleKanbanBoard()
					a.kanbanBoard.Cards.Set(fresh.Cards.Peek())
					a.kanbanBoard.Filter.Set("")
					a.toastMgr.Push("Board Reset", "Restored default Kanban columns and cards.", feedback.ToneNeutral)
				})
				button.PrimarySM("New Backlog Card", func() {
					id := a.kanbanBoard.AddCard(kanban.CardItem{
						ColumnID:    "backlog",
						Title:       fmt.Sprintf("Automated benchmark #%d", len(a.kanbanBoard.Cards.Peek())+1),
						Description: "Drag this card across lanes or right-click for actions.",
						Tag:         "Perf",
						Assignee:    "SK",
						Priority:    kanban.PriorityMedium,
					})
					if id != "" {
						a.toastMgr.Push("Card Added", "Drag cards across columns or right-click to cycle priority.", feedback.ToneSuccess)
					}
				})
				ui.Dynamic(func() {
					cnt := len(a.kanbanBoard.Cards.Get())
					badge.Status(fmt.Sprintf("%d Cards · Drag & Drop", cnt), badge.ToneAccent)
				})
			})
		})

		// Kanban Columns Workspace
		ui.Box().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0)).Children(func() {
			kanban.Render(a.kanbanBoard, kanban.Options{
				AllowAdd: true,
				OnCardMove: func(cardID, toCol string) {
					a.toastMgr.Push("Card Moved", fmt.Sprintf("Moved %s -> %s", cardID, toCol), feedback.ToneAccent)
				},
				OnCardClick: func(c kanban.CardItem) {
					a.statusToast.Set("Selected card: " + c.Title + " [" + string(c.Priority) + "]")
				},
			})
		})
	})
}

func (a *showcaseState) renderDevtoolsDemo() {
	const oldConfig = `[server]
host = "127.0.0.1"
port = 8080
tls_enabled = false
max_workers = 16
region = "us-west-2"`

	const newConfig = `[server]
host = "0.0.0.0"
port = 8443
tls_enabled = true
max_workers = 64
region = "ap-southeast-1"
http3_quic = true`

	const sampleManifestJSON = `{
  "library": "github.com/scriptk1d/nothing",
  "cgo_enabled": false,
  "atomic_packages": 23,
  "platforms": ["linux", "darwin", "windows"],
  "features": {
    "aero_snap": true,
    "os_window_detach": true,
    "oklab_themes": 617
  }
}`

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(14, 16),
		s.Gap(12),
		s.Overflow(s.Scroll),
	).Children(func() {
		// Row 1: Unified / Split LCS DiffViewer + Interactive JSONTree
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			card.Card(func() {
				card.Header(
					icons.Edit,
					"LCS DiffViewer — Unified & Split (nothing/inspector)",
					"Click Unified / Split in the diff header to toggle side-by-side comparison",
					nil,
				)
				inspector.DiffViewer(oldConfig, newConfig, inspector.DiffOptions{
					Title:     "gateway.toml",
					SplitView: true,
					MaxHeight: 196,
				})
			}, s.Grow(3), s.Basis(0))

			card.Card(func() {
				card.Header(
					icons.Explorer,
					"Collapsible JSONTree (nothing/inspector)",
					"Click nodes or Expand All / Collapse to inspect nested payloads",
					nil,
				)
				inspector.JSONTree(sampleManifestJSON, inspector.JSONTreeOptions{
					Title:     "manifest.json",
					MaxHeight: 196,
				})
			}, s.Grow(2), s.Basis(0))
		})

		// Row 2: 2D GPU ColorPicker + PropertyGrid + TagInput / RadioGroup / File Dropzone
		ui.Row().Style(s.Width(s.Fill), s.Gap(12), s.Align(s.Stretch)).Children(func() {
			card.Card(func() {
				card.Header(
					icons.Star,
					"2D GPU ColorPicker",
					"SV gradient + 360-deg Hue",
					func() {
						colorpicker.Popover(a.pickedColor, colorpicker.Options{})
					},
				)
				ui.Row().Style(s.Width(s.Fill), s.Justify(s.Center)).Children(func() {
					colorpicker.Render(a.pickedColor, colorpicker.Options{
						Width: 256,
						OnChange: func(hx string) {
							a.statusToast.Set("Selected accent color: " + hx)
						},
					})
				})
			}, s.Width(292), s.Shrink(0))

			card.Card(func() {
				card.Header(
					icons.Settings,
					"Categorized PropertyGrid (nothing/inspector)",
					"Collapsible 2-column inspector groups for selected entities",
					nil,
				)
				inspector.PropertyGrid([]inspector.PropertyGroup{
					{
						ID: "build", Title: "Build & Runtime",
						Rows: []inspector.PropertyRow{
							{Key: "Module", Value: "github.com/scriptk1d/nothing", Monospace: true},
							{Key: "CGO Requirement", Value: "CGO_ENABLED=0 (100% Pure Go)", Monospace: true, Accent: s.Hex("#34d399")},
							{Key: "Atomic Packages", Value: "23 (0 sibling coupling)", Monospace: true, Accent: s.Hex("#38bdf8")},
						},
					},
					{
						ID: "gpu", Title: "Rendering Pipeline",
						Rows: []inspector.PropertyRow{
							{Key: "Color Space", Value: "OKLab Perceptual Contrast"},
							{Key: "Built-In Schemes", Value: "617 Dark & Light Themes", Monospace: true},
							{Key: "Vector Icons", Value: "79 Pure-Path 16x16 SVGs", Monospace: true},
						},
					},
				})
			}, s.Grow(1), s.Basis(0))

			card.Card(func() {
				card.Header(
					icons.Folder,
					"Tags, Radios & OS Dropzone (nothing/input)",
					"Multi-tag chips, radio options & native OS file drop target",
					nil,
				)
				input.Field("Topic Tags (Enter or ',' to add)", "", "", func() {
					input.TagInput(a.tagList, input.TagInputOptions{})
				})
				input.Field("Release Channel (input.RadioGroup)", "", "", func() {
					input.RadioGroup([]input.RadioOption{
						{Key: "stable", Label: "Stable"},
						{Key: "canary", Label: "Canary"},
						{Key: "nightly", Label: "Nightly"},
					}, a.radioChoice, input.RadioOptions{Horizontal: true})
				})
				input.Dropzone(a.droppedFiles, input.DropzoneOptions{
					Title:       "Drop config or theme files here",
					Hint:        "Native OS OnFileDrop + click to attach sample",
					ActionLabel: "+ Attach Sample File",
					OnBrowse: func() {
						cur := a.droppedFiles.Peek()
						sample := fmt.Sprintf("bundle-%02d.tar.zst", len(cur)+1)
						if next, ok := input.AppendUniqueTag(cur, sample); ok {
							a.droppedFiles.Set(next)
							a.toastMgr.Push("Attached File", sample+" added to Dropzone.", feedback.ToneSuccess)
						}
					},
				})
			}, s.Grow(1), s.Basis(0))
		})
	})
}
