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
	"github.com/scriptk1d/nothing/keymap"
	"github.com/scriptk1d/nothing/layout"
	"github.com/scriptk1d/nothing/markdown"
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
			button.SecondarySM("Reset Pos", func() {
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
				button.SecondarySM("Split Left", func() {
					paneCounter++
					a.splitTree.Split(a.splitTree.ActivePaneID.Peek(), fmt.Sprintf("workspace-%d", paneCounter), layout.SplitLeft)
				})
				button.SecondarySM("Split Right", func() {
					paneCounter++
					a.splitTree.Split(a.splitTree.ActivePaneID.Peek(), fmt.Sprintf("workspace-%d", paneCounter), layout.SplitRight)
				})
				button.SecondarySM("Split Up", func() {
					paneCounter++
					a.splitTree.Split(a.splitTree.ActivePaneID.Peek(), fmt.Sprintf("workspace-%d", paneCounter), layout.SplitUp)
				})
				button.SecondarySM("Split Down", func() {
					paneCounter++
					a.splitTree.Split(a.splitTree.ActivePaneID.Peek(), fmt.Sprintf("workspace-%d", paneCounter), layout.SplitDown)
				})
				button.SecondarySM("Equalize", func() {
					a.splitTree.Equalize()
				})
				button.SecondarySM("Focus Next", func() {
					next := a.splitTree.FocusNext()
					a.statusToast.Set("Focused pane: " + next)
				})
				button.SecondarySM("Swap First/Last", func() {
					leaves := a.splitTree.LeafIDs()
					if len(leaves) >= 2 && a.splitTree.Swap(leaves[0], leaves[len(leaves)-1]) {
						a.toastMgr.Push("Swapped Panes", leaves[0]+" <-> "+leaves[len(leaves)-1], feedback.ToneAccent)
					}
				})
				button.SecondarySM("Save JSON", func() {
					if raw, err := a.splitTree.ExportJSON(); err == nil {
						a.savedSplitJSON.Set(string(raw))
						a.toastMgr.Push("Layout Saved", fmt.Sprintf("Serialized %d panes to JSON", a.splitTree.Count()), feedback.ToneSuccess)
					}
				})
				button.SecondarySM("Restore JSON", func() {
					raw := a.savedSplitJSON.Peek()
					if raw == "" {
						a.toastMgr.Push("No Snapshot", "Click Save JSON first to capture a workspace layout.", feedback.ToneWarning)
						return
					}
					if err := a.splitTree.ImportJSON([]byte(raw)); err == nil {
						a.toastMgr.Push("Layout Restored", "Rehydrated split tree from JSON snapshot.", feedback.ToneSuccess)
					}
				})
				button.PrimarySM("Toggle Zoom", func() {
					a.splitTree.ToggleZoom(a.splitTree.ActivePaneID.Peek())
				})
			})
			ui.Dynamic(func() {
				leaves := len(a.splitTree.LeafIDs())
				_ = a.splitTree.Root.Get()
				badge.Status(fmt.Sprintf("%d Active Panes", leaves), badge.ToneAccent)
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
				tone := badge.ToneNeutral
				if focused {
					border = s.Palette.Accent
					tone = badge.ToneAccent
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
								badge.Status("Focused", tone)
							}
						})
						ui.Text("Click any pane to focus it, drag dividers to resize, or drag to edge to snap-collapse.").
							Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						if a.splitTree.IsSplit() {
							ui.Row().Style(s.Align(s.Center)).Children(func() {
								button.DangerSM("Close Pane", func() {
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
		card.Card(func() {
			card.Header(
				icons.Star,
				fmt.Sprintf("OKLab Theme Engine (%d Built-In Schemes)", len(allThemes)),
				"Select a featured scheme or open Ctrl+K to search all built-in dark and light schemes",
				func() {
					button.SecondarySM("Browse All in Ctrl+K", func() {
						a.cmdPalette.Open()
					})
				},
			)
			ui.Dynamic(func() {
				cur := a.themeMgr.Name.Get()
				ui.Row().Style(s.Gap(6), s.Wrap(true), s.Width(s.Fill)).Children(func() {
					for _, name := range theme.Featured() {
						n := name
						button.Chip(n, "Switch to "+n, cur == n, func() {
							a.themeMgr.SetByName(n)
							a.statusToast.Set("Applied built-in theme: " + n)
						})
					}
				})
			})
		})

		card.Card(func() {
			card.Header(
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
		card.Card(func() {
			card.Header(
				icons.Command,
				"Interactive Keybinding Studio",
				"Click Record to capture live modifier+key chords with automatic duplicate-conflict detection",
				nil,
			)
			keymap.RenderStudio(a.keys, keymap.StudioOptions{ListHeight: 340})
		})
	})
}

func (a *showcaseState) renderMarkdownStudioDemo() {
	opts := markdown.DefaultStudioOptions()
	opts.CodeActionLabel = "Stage"
	opts.OnSave = func(doc markdown.DocumentItem) {
		a.toastMgr.Push("Document Saved", doc.Title+" ("+doc.Folder+")", feedback.ToneSuccess)
		a.statusToast.Set("Saved Markdown document: " + doc.Title)
	}
	opts.OnCodeCopy = func(code, lang string) {
		a.statusToast.Set(fmt.Sprintf("Copied %s code block (%d bytes)", lang, len(code)))
	}
	opts.OnCodeAction = func(_, lang string, idx int) {
		a.toastMgr.Push("Staged Snippet", fmt.Sprintf("Staged %s block #%d", lang, idx), feedback.ToneAccent)
	}
	opts.OnLinkClick = func(url, _ string) {
		a.statusToast.Set("Activated Markdown link: " + url)
	}

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(12),
		s.Overflow(s.Clip),
	).Children(func() {
		markdown.RenderStudio(a.mdStudio, opts)
	})
}
