// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/components"
	"github.com/scriptk1d/nothing/icons"
)

func renderMultiSelectionInspector(st *State, cfg Config, nodes []*LayoutNode) {
	ui.Column().Style(
		s.Width(cfg.InspectorWidth), s.Shrink(0), s.Height(s.Fill), s.MinHeight(0), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(40), s.Shrink(0), s.Padding(0, 14),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Box().Style(
					s.Height(18), s.Padding(0, 6), s.Radius(4),
					s.Background(s.Palette.Accent.Alpha(0.18)),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Text("MULTI").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.NoWrap(true))
				})
				ui.Text(fmt.Sprintf("%d Nodes Selected", len(nodes))).Style(
					s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.NoWrap(true),
				)
			})
			components.GhostIconButton(icons.Close, "Clear selection", false, func() {
				st.ClearSelection()
			})
		})

		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Scroll)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(12)).Children(func() {
				if cfg.Editable {
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						ui.Text("ALIGN & DISTRIBUTE").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
						ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
							components.SecondaryButtonSM("Align Left", func() {
								if st.AlignSelected("left") && cfg.OnGraphChange != nil {
									cfg.OnGraphChange(st.Graph.Peek())
								}
							})
							components.SecondaryButtonSM("Center X", func() {
								if st.AlignSelected("center-x") && cfg.OnGraphChange != nil {
									cfg.OnGraphChange(st.Graph.Peek())
								}
							})
							components.SecondaryButtonSM("Align Top", func() {
								if st.AlignSelected("top") && cfg.OnGraphChange != nil {
									cfg.OnGraphChange(st.Graph.Peek())
								}
							})
							components.SecondaryButtonSM("Center Y", func() {
								if st.AlignSelected("center-y") && cfg.OnGraphChange != nil {
									cfg.OnGraphChange(st.Graph.Peek())
								}
							})
							components.SecondaryButtonSM("Distribute H", func() {
								if st.AlignSelected("distribute-x") && cfg.OnGraphChange != nil {
									cfg.OnGraphChange(st.Graph.Peek())
								}
							})
						})
					})

					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text("BATCH ACCENT COLOR").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
						renderToneSwatches("", func(tone AccentTone) {
							if st.UpdateSelectedNodes(func(n *Node) {
								n.Accent = tone
							}) > 0 && cfg.OnGraphChange != nil {
								cfg.OnGraphChange(st.Graph.Peek())
							}
						})
					})

					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
						components.SecondaryButtonSM("Duplicate All", func() {
							if len(st.DuplicateSelected()) > 0 && cfg.OnGraphChange != nil {
								cfg.OnGraphChange(st.Graph.Peek())
							}
						})
						components.DangerButtonSM("Delete Selected", func() {
							if st.DeleteSelected() > 0 && cfg.OnGraphChange != nil {
								cfg.OnGraphChange(st.Graph.Peek())
							}
						})
					})
				}

				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Text("SELECTED ITEMS").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
					for _, n := range nodes {
						item := n
						col := ToneColor(item.Accent)
						ui.Row().OnClick(func() {
							st.SelectNode(item.ID)
						}).Style(
							s.Width(s.Fill), s.Padding(6, 8), s.Radius(6),
							s.Background(s.Palette.Background),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.Align(s.Center), s.Gap(8), s.Cursor(s.CursorPointer),
						).Children(func() {
							ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(col), s.Shrink(0))
							ui.Text(item.Title).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true), s.Overflow(s.Clip))
						})
					}
				})
			})
		})
	})
}

func renderNodeInspector(st *State, cfg Config, node *LayoutNode) {
	accent := ToneColor(node.Accent)
	kindLbl := node.KindLabel
	if kindLbl == "" {
		kindLbl = "NODE"
	}

	ui.Column().Style(
		s.Width(cfg.InspectorWidth), s.Shrink(0), s.Height(s.Fill), s.MinHeight(0), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		// Inspector Header
		ui.Row().Style(
			s.Width(s.Fill), s.Height(40), s.Shrink(0), s.Padding(0, 14),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
				ui.Box().Style(
					s.Height(18), s.Padding(0, 6), s.Radius(4), s.Shrink(0),
					s.Background(accent.Alpha(0.18)),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Text(kindLbl).Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(accent), s.NoWrap(true))
				})
				ui.Text(node.Title).Style(
					s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
					s.NoWrap(true), s.Overflow(s.Clip),
				)
			})
			components.GhostIconButton(icons.Close, "Close inspector", false, func() {
				st.ClearSelection()
			})
		})

		// Scrollable Body
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Scroll)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(12)).Children(func() {
				if cfg.Editable {
					renderNodeEditControls(st, cfg, node)
				}

				fields := node.Fields
				if len(fields) == 0 {
					fields = []Field{
						{Label: "ID", Value: node.ID},
						{Label: "Position", Value: fmt.Sprintf("%.0f, %.0f", node.X, node.Y)},
						{Label: "Size", Value: fmt.Sprintf("%.0f x %.0f", node.W, node.H)},
						{Label: "Depth", Value: fmt.Sprintf("Level %d", node.Level)},
					}
				}
				ui.Column().Style(
					s.Width(s.Fill), s.Padding(10, 12), s.Radius(8), s.Gap(6),
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				).Children(func() {
					for _, f := range fields {
						if f.Value == "" {
							continue
						}
						ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
							ui.Text(f.Label).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
							ui.Text(f.Value).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true), s.Overflow(s.Clip))
						})
					}
				})

				if node.CodeBlock != "" {
					title := node.CodeBlockTitle
					if title == "" {
						title = "DETAILS"
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text(title).Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
						ui.Box().Style(
							s.Width(s.Fill), s.Padding(8, 10), s.Radius(6),
							s.Background(s.Palette.Background),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
						).Children(func() {
							ui.Text(node.CodeBlock).Style(s.FontSize(10), s.Font("monospace"), s.TextColor(s.Palette.Accent), s.LineHeight(1.35))
						})
					})
				}

				if len(node.Related) > 0 {
					title := node.RelatedTitle
					if title == "" {
						title = fmt.Sprintf("RELATED (%d)", len(node.Related))
					}
					ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
						ui.Text(title).Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
						for _, item := range node.Related {
							bCol := ToneColor(item.Tone)
							ui.Row().Style(
								s.Width(s.Fill), s.Padding(6, 8), s.Radius(6),
								s.Background(s.Palette.Background),
								s.BorderWidth(1), s.BorderColor(s.Palette.Border),
								s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6),
							).Children(func() {
								ui.Column().Style(s.MinWidth(0), s.Gap(1)).Children(func() {
									ui.Text(item.Title).Style(
										s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
										s.NoWrap(true), s.Overflow(s.Clip),
									)
									if item.Subtitle != "" {
										ui.Text(item.Subtitle).Style(s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.Overflow(s.Clip))
									}
								})
								if item.Badge != "" {
									ui.Box().Style(
										s.Height(18), s.Padding(0, 6), s.Radius(4), s.Shrink(0),
										s.Background(bCol.Alpha(0.16)),
										s.Align(s.Center), s.Justify(s.Center),
									).Children(func() {
										ui.Text(item.Badge).Style(s.FontSize(9), s.FontWeight(s.Semibold), s.TextColor(bCol), s.NoWrap(true))
									})
								}
							})
						}
					})
				}

				// Focus isolation actions
				ui.Column().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
					ui.Text("FOCUS ISOLATION").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
						components.SecondaryButtonSM("Focus Branch", func() {
							st.FocusSubtree(node.ID)
						})
						if st.FocusNodeID.Peek() != "" {
							components.SecondaryButtonSM("Clear Focus", func() {
								st.ClearFocus()
							})
						}
					})
				})

				if cfg.RenderInspectorFooter != nil {
					cfg.RenderInspectorFooter(node)
				}
			})
		})
	})
}

func renderNodeEditControls(st *State, cfg Config, node *LayoutNode) {
	titleSig := ui.NewSignal(node.Title)
	subSig := ui.NewSignal(node.Subtitle)
	kindSig := ui.NewSignal(node.KindLabel)

	applyEdits := func() {
		t := strings.TrimSpace(titleSig.Peek())
		if t == "" {
			t = node.Title
		}
		sub := strings.TrimSpace(subSig.Peek())
		knd := strings.TrimSpace(kindSig.Peek())
		if t == node.Title && sub == node.Subtitle && knd == node.KindLabel {
			return
		}
		if st.UpdateNode(node.ID, func(n *Node) {
			n.Title = t
			n.Subtitle = sub
			n.KindLabel = knd
		}) && cfg.OnGraphChange != nil {
			cfg.OnGraphChange(st.Graph.Peek())
		}
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
		ui.Text("NODE PROPERTIES").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))

		renderInspectorInput("Title", titleSig, "Node title", applyEdits)
		renderInspectorInput("Subtitle", subSig, "Subtitle or endpoint", applyEdits)
		renderInspectorInput("Badge", kindSig, "Kind label (e.g. SERVICE)", applyEdits)

		// Card Variant selector
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Text("Card Style").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Wrap(true)).Children(func() {
				for _, v := range AllVariants() {
					variant := v
					lbl := strings.ToUpper(string(variant)[:1]) + string(variant)[1:]
					components.ChipButton(lbl, "", node.Variant == variant || (node.Variant == "" && variant == VariantDefault), func() {
						if st.UpdateNode(node.ID, func(n *Node) {
							n.Variant = variant
						}) && cfg.OnGraphChange != nil {
							cfg.OnGraphChange(st.Graph.Peek())
						}
					})
				}
			})
		})

		// Accent Tone swatch picker
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Text("Accent Color").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			renderToneSwatches(node.Accent, func(tone AccentTone) {
				if st.UpdateNode(node.ID, func(n *Node) {
					n.Accent = tone
				}) && cfg.OnGraphChange != nil {
					cfg.OnGraphChange(st.Graph.Peek())
				}
			})
		})

		// Quick actions: + Child, Duplicate, Delete
		ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
			components.PrimaryButtonSM("+ Child", func() {
				tpls := cfg.nodeTemplates()
				id := st.AddChildNode(node.ID, tpls[0])
				if id != "" && cfg.OnGraphChange != nil {
					cfg.OnGraphChange(st.Graph.Peek())
				}
			})
			components.SecondaryButtonSM("Duplicate", func() {
				id := st.DuplicateNode(node.ID)
				if id != "" && cfg.OnGraphChange != nil {
					cfg.OnGraphChange(st.Graph.Peek())
				}
			})
			components.DangerButtonSM("Delete", func() {
				deletedID := node.ID
				if st.DeleteNode(deletedID) {
					if cfg.OnNodeDelete != nil {
						cfg.OnNodeDelete(deletedID)
					}
					if cfg.OnGraphChange != nil {
						cfg.OnGraphChange(st.Graph.Peek())
					}
				}
			})
		})
	})
}

func renderEdgeInspector(st *State, cfg Config, edge Edge, nodeByID map[string]*LayoutNode) {
	accent := ToneColor(edge.Accent)
	fromTitle := edge.FromID
	if fn, ok := nodeByID[edge.FromID]; ok && fn.Title != "" {
		fromTitle = fn.Title
	}
	toTitle := edge.ToID
	if tn, ok := nodeByID[edge.ToID]; ok && tn.Title != "" {
		toTitle = tn.Title
	}
	labelSig := ui.NewSignal(edge.Label)
	applyLabel := func() {
		lbl := strings.TrimSpace(labelSig.Peek())
		if lbl == edge.Label {
			return
		}
		if st.UpdateEdge(edge.ID, func(e *Edge) {
			e.Label = lbl
		}) && cfg.OnGraphChange != nil {
			cfg.OnGraphChange(st.Graph.Peek())
		}
	}

	ui.Column().Style(
		s.Width(cfg.InspectorWidth), s.Shrink(0), s.Height(s.Fill), s.MinHeight(0), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 0, 1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(40), s.Shrink(0), s.Padding(0, 14),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
				ui.Box().Style(
					s.Height(18), s.Padding(0, 6), s.Radius(4), s.Shrink(0),
					s.Background(accent.Alpha(0.18)),
					s.Align(s.Center), s.Justify(s.Center),
				).Children(func() {
					ui.Text("EDGE").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(accent), s.NoWrap(true))
				})
				ui.Text("Connection").Style(
					s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
					s.NoWrap(true), s.Overflow(s.Clip),
				)
			})
			components.GhostIconButton(icons.Close, "Close inspector", false, func() {
				st.ClearSelection()
			})
		})

		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Scroll)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(12)).Children(func() {
				// Endpoint summary card
				ui.Column().Style(
					s.Width(s.Fill), s.Padding(10, 12), s.Radius(8), s.Gap(6),
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				).Children(func() {
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
						ui.Text("Source").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						ui.Text(fromTitle).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true), s.Overflow(s.Clip))
					})
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
						ui.Text("Target").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						ui.Text(toTitle).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true), s.Overflow(s.Clip))
					})
				})

				if cfg.Editable {
					ui.Text("EDGE PROPERTIES").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
					renderInspectorInput("Label", labelSig, "Edge pill label (Enter to apply)", applyLabel)

					// Edge Routing Type (Bezier / SmoothStep / Step / Straight)
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text("Curve Type").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
						ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Wrap(true)).Children(func() {
							curType := edge.Type
							if curType == "" {
								curType = EdgeBezier
							}
							for _, et := range AllEdgeTypes() {
								edgeType := et
								lbl := formatEdgeTypeLabel(edgeType)
								components.ChipButton(lbl, "", curType == edgeType, func() {
									if st.UpdateEdge(edge.ID, func(e *Edge) {
										e.Type = edgeType
									}) && cfg.OnGraphChange != nil {
										cfg.OnGraphChange(st.Graph.Peek())
									}
								})
							}
						})
					})

					// Source & Target Port Sides (Auto / Right / Left / Top / Bottom)
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text("Source Port").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
						ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Wrap(true)).Children(func() {
							for _, ps := range AllPortSides() {
								side := ps
								components.ChipButton(formatPortSideLabel(side), "", edge.SourceSide == side, func() {
									if st.UpdateEdge(edge.ID, func(e *Edge) {
										e.SourceSide = side
									}) && cfg.OnGraphChange != nil {
										cfg.OnGraphChange(st.Graph.Peek())
									}
								})
							}
						})
					})
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text("Target Port").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
						ui.Row().Style(s.Width(s.Fill), s.Gap(4), s.Wrap(true)).Children(func() {
							for _, ps := range AllPortSides() {
								side := ps
								components.ChipButton(formatPortSideLabel(side), "", edge.TargetSide == side, func() {
									if st.UpdateEdge(edge.ID, func(e *Edge) {
										e.TargetSide = side
									}) && cfg.OnGraphChange != nil {
										cfg.OnGraphChange(st.Graph.Peek())
									}
								})
							}
						})
					})

					// Dashed style toggle
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
						ui.Text("Stroke Style").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
						ui.Row().Style(s.Gap(4)).Children(func() {
							components.ChipButton("Solid", "", !edge.Dashed, func() {
								if st.UpdateEdge(edge.ID, func(e *Edge) {
									e.Dashed = false
								}) && cfg.OnGraphChange != nil {
									cfg.OnGraphChange(st.Graph.Peek())
								}
							})
							components.ChipButton("Dashed", "", edge.Dashed, func() {
								if st.UpdateEdge(edge.ID, func(e *Edge) {
									e.Dashed = true
								}) && cfg.OnGraphChange != nil {
									cfg.OnGraphChange(st.Graph.Peek())
								}
							})
						})
					})

					// Accent Color
					ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
						ui.Text("Edge Color").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
						renderToneSwatches(edge.Accent, func(tone AccentTone) {
							if st.UpdateEdge(edge.ID, func(e *Edge) {
								e.Accent = tone
							}) && cfg.OnGraphChange != nil {
								cfg.OnGraphChange(st.Graph.Peek())
							}
						})
					})

					// Edge Actions
					ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Wrap(true)).Children(func() {
						components.SecondaryButtonSM("Reverse", func() {
							if st.ReverseEdge(edge.ID) && cfg.OnGraphChange != nil {
								cfg.OnGraphChange(st.Graph.Peek())
							}
						})
						components.DangerButtonSM("Delete Edge", func() {
							deletedID := edge.ID
							if st.DeleteEdge(deletedID) {
								if cfg.OnEdgeDelete != nil {
									cfg.OnEdgeDelete(deletedID)
								}
								if cfg.OnGraphChange != nil {
									cfg.OnGraphChange(st.Graph.Peek())
								}
							}
						})
					})
				}
			})
		})
	})
}

func formatEdgeTypeLabel(et EdgeType) string {
	switch et {
	case EdgeSmoothStep:
		return "SmoothStep"
	case EdgeStep:
		return "Step"
	case EdgeStraight:
		return "Straight"
	default:
		return "Bezier"
	}
}

func renderInspectorInput(label string, sig *ui.Signal[string], placeholder string, onCommit func()) {
	ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
		ui.Text(label).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
		ui.Row().Style(
			s.Width(s.Fill), s.Height(26), s.Padding(0, 8), s.Radius(5),
			s.Align(s.Center), s.Gap(4),
			s.Background(s.Palette.Background),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.TextInput(sig).
				Placeholder(placeholder).
				OnSubmit(onCommit).
				Style(
					s.Grow(1), s.Basis(0), s.MinWidth(0),
					s.FontSize(11), s.BorderWidth(0), s.Background(s.Transparent), s.Padding(0),
				)
			components.GhostIconButton(icons.Check, "Apply", false, onCommit)
		})
	})
}

func renderToneSwatches(current AccentTone, onPick func(AccentTone)) {
	ui.Row().Style(s.Width(s.Fill), s.Gap(6), s.Align(s.Center)).Children(func() {
		for _, t := range AllTones() {
			tone := t
			col := ToneColor(tone)
			active := current == tone
			borderCol := s.Palette.Border
			var borderW float32 = 1
			if active {
				borderCol = s.Palette.Text
				borderW = 2
			}
			ui.Box().OnClick(func() {
				onPick(tone)
			}).Style(
				s.Width(20), s.Height(20), s.Radius(10),
				s.Background(col),
				s.BorderWidth(borderW), s.BorderColor(borderCol),
				s.Cursor(s.CursorPointer),
			)
		}
	})
}

func formatPortSideLabel(ps PortSide) string {
	switch ps {
	case PortRight:
		return "Right"
	case PortLeft:
		return "Left"
	case PortTop:
		return "Top"
	case PortBottom:
		return "Bottom"
	default:
		return "Auto"
	}
}
