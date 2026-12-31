// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Config customizes the Topology studio, editor tools, HUD overlays, and host-app hooks.
type Config struct {
	Editable          bool
	ShowToolbar       bool
	ShowNodePalette   bool
	ShowStatsBar      bool
	ShowLegend        bool
	ShowZoomBar       bool
	ShowMiniMap       bool
	ShowInspector     bool
	InspectorWidth    float32
	SearchPlaceholder string
	StatusText        string
	StatusColor       s.Color
	EmptyTitle        string
	EmptyDescription  string

	// NodeTemplates populates the Quick-Add palette and canvas context menu.
	// Defaults to DefaultNodeTemplates() when empty.
	NodeTemplates []NodeTemplate

	// Optional callbacks for host applications.
	OnRefresh             func()
	OnCopy                func(text string)
	OnNodeSelect          func(n *LayoutNode)
	OnEdgeSelect          func(e Edge)
	OnNodeAdd             func(n Node)
	OnNodeDelete          func(id string)
	OnConnect             func(e Edge)
	OnEdgeDelete          func(id string)
	OnGraphChange         func(g *Graph)
	OnNodeContextMenu     func(m *ui.Menu, n *LayoutNode)
	RenderToolbarExtra    func()
	RenderInspectorFooter func(n *LayoutNode)
}

func (c Config) nodeTemplates() []NodeTemplate {
	if len(c.NodeTemplates) > 0 {
		return c.NodeTemplates
	}
	return DefaultNodeTemplates()
}

// DefaultConfig returns sensible defaults for a full-featured ReactFlow-aligned
// interactive Topology canvas and diagram editor.
func DefaultConfig() Config {
	return Config{
		Editable:          true,
		ShowToolbar:       true,
		ShowNodePalette:   true,
		ShowStatsBar:      true,
		ShowLegend:        true,
		ShowZoomBar:       true,
		ShowMiniMap:       true,
		ShowInspector:     true,
		InspectorWidth:    276,
		SearchPlaceholder: "Filter nodes, labels, metadata...",
		EmptyTitle:        "Empty Topology Canvas",
		EmptyDescription:  "Click + Node to start drawing a flow diagram, or pass a Graph to State.SetGraph.",
	}
}

// Render mounts the Topology studio: toolbar, 5-layer infinite canvas with
// marquee box selection, group dragging, interactive source/target connection
// handles, floating HUDs, MiniMap, keyboard shortcuts, and collapsible
// right-side Node, Multi-Selection & Edge Inspector.
func Render(st *State, cfg Config) {
	if st == nil {
		return
	}
	if cfg.InspectorWidth <= 0 {
		cfg.InspectorWidth = 276
	}
	if cfg.SearchPlaceholder == "" {
		cfg.SearchPlaceholder = "Filter nodes, labels, metadata..."
	}
	if cfg.EmptyTitle == "" {
		cfg.EmptyTitle = "Empty Topology Canvas"
	}

	var currentTree LayoutGraph

	ui.Column().OnKey(func(ev ui.KeyEvent) bool {
		if st.HandleKey(ev, currentTree, cfg.Editable) {
			if cfg.OnGraphChange != nil {
				cfg.OnGraphChange(st.Graph.Peek())
			}
			return true
		}
		return false
	}).Style(
		s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
		s.Position(s.Relative), s.Background(s.Palette.Background),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Dynamic(func() {
			_ = st.Revision.Get()
			g := st.Graph.Get()
			cat := st.CategoryFilter.Get()
			query := st.SearchQuery.Get()
			collapsed := st.CollapsedIDs.Get()
			focusID := st.FocusNodeID.Get()
			layoutDir := st.LayoutDir.Get()

			if g == nil || len(g.Nodes) == 0 {
				var action func()
				if cfg.Editable {
					action = func() {
						tpl := cfg.nodeTemplates()[0]
						id := st.AddNodeAt(tpl, 180, 160)
						if id != "" && cfg.OnGraphChange != nil {
							cfg.OnGraphChange(st.Graph.Peek())
						}
					}
				}
				topoEmptyState(svgGlobe, cfg.EmptyTitle, cfg.EmptyDescription, action)
				return
			}

			tree := BuildLayout(*g, FilterOptions{
				Category:    cat,
				SearchQuery: query,
				Collapsed:   collapsed,
				FocusNodeID: focusID,
				Direction:   layoutDir,
			})
			currentTree = tree

			nodeByID := make(map[string]*LayoutNode, len(tree.Nodes))
			for _, n := range tree.Nodes {
				if n != nil {
					nodeByID[n.ID] = n
				}
			}
			edgeByID := make(map[string]Edge, len(tree.Edges))
			for _, e := range tree.Edges {
				edgeByID[e.ID] = e
			}

			if cfg.ShowToolbar {
				renderToolbar(st, cfg, g, tree, nodeByID)
			}

			ui.Row().Style(
				s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Clip),
			).Children(func() {
				renderCanvas(st, cfg, g, tree, nodeByID)

				if cfg.ShowInspector {
					ui.Dynamic(func() {
						selNodeID := st.SelectedNodeID.Get()
						selMulti := st.SelectedNodeIDs.Get()
						selEdgeID := st.SelectedEdgeID.Get()

						if len(selMulti) > 1 {
							var picked []*LayoutNode
							for _, n := range tree.Nodes {
								if n != nil && selMulti[n.ID] {
									picked = append(picked, n)
								}
							}
							if len(picked) > 1 {
								renderMultiSelectionInspector(st, cfg, picked)
								return
							}
						}
						if selNodeID != "" {
							if node := nodeByID[selNodeID]; node != nil {
								renderNodeInspector(st, cfg, node)
								return
							}
						}
						if selEdgeID != "" {
							if edge, ok := edgeByID[selEdgeID]; ok {
								renderEdgeInspector(st, cfg, edge, nodeByID)
								return
							}
						}
					})
				}
			})
		})
		ui.Dynamic(func() {
			if st.JSONModalOpen.Get() {
				renderJSONModal(st, cfg)
			}
		})
	})
}

func renderToolbar(st *State, cfg Config, g *Graph, tree LayoutGraph, nodeByID map[string]*LayoutNode) {
	ui.Row().Style(
		s.Width(s.Fill), s.Height(40), s.Shrink(0), s.Padding(0, 12),
		s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
			if g.Title != "" {
				ui.Row().Style(
					s.Height(24), s.Padding(0, 8), rad(5),
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Align(s.Center), s.Gap(6), s.Shrink(0),
				).Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), rad(4), s.Background(s.Hex("#34d399")))
					ui.Text(g.Title).Style(
						s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.NoWrap(true),
					)
				})
				if len(g.Categories) > 0 {
					ui.Box().Style(s.Width(1), s.Height(16), s.Background(s.Palette.Border))
				}
			}

			curCat := st.CategoryFilter.Peek()
			for _, catOpt := range g.Categories {
				opt := catOpt
				key := strings.ToLower(strings.TrimSpace(opt.Key))
				active := strings.EqualFold(curCat, key)
				cnt := tree.CategoryCounts[key]
				label := opt.Label
				if cnt > 0 || key == "all" {
					label = fmt.Sprintf("%s (%d)", opt.Label, cnt)
				}
				topoChipBtn(label, "", active, func() {
					st.CategoryFilter.Set(key)
					st.Bump()
				})
			}

			if focusID := st.FocusNodeID.Peek(); focusID != "" {
				focusLabel := focusID
				if fn, ok := nodeByID[focusID]; ok && fn.Title != "" {
					focusLabel = fn.Title
				}
				topoChipBtn("Focus: "+focusLabel+" x", "Clear focus isolation", true, func() {
					st.ClearFocus()
				})
			}
		})

		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Shrink(0)).Children(func() {
			if cfg.Editable {
				topoPrimaryBtnSM("+ Node", func() {
					spawnTemplateAtCenter(st, cfg, cfg.nodeTemplates()[0])
				})

				ui.Dynamic(func() {
					selecting := st.SelectMode.Get()
					topoChipBtn("Select", "Drag on canvas to box-select multiple nodes (or hold Shift)", selecting, func() {
						next := !st.SelectMode.Peek()
						st.SelectMode.Set(next)
						if next {
							st.ConnectMode.Set(false)
							st.ConnectDraft.Set(nil)
						}
					})
				})

				ui.Dynamic(func() {
					connecting := st.ConnectMode.Get()
					topoChipBtn("Connect", "Click two nodes to link them (or drag any right handle)", connecting, func() {
						next := !st.ConnectMode.Peek()
						st.ConnectMode.Set(next)
						if next {
							st.SelectMode.Set(false)
						} else {
							st.ConnectDraft.Set(nil)
						}
					})
				})

				topoSecondaryBtnSM("Auto Layout", func() {
					st.AutoLayout()
					if cfg.OnGraphChange != nil {
						cfg.OnGraphChange(st.Graph.Peek())
					}
				})
				ui.Dynamic(func() {
					isTB := st.LayoutDir.Get() == LayoutTB
					lbl := "LR"
					if isTB {
						lbl = "TB"
					}
					topoChipBtn(lbl, "Toggle Horizontal (LR) / Vertical (TB) auto-layout", isTB, func() {
						st.ToggleLayoutDirection()
						if cfg.OnGraphChange != nil {
							cfg.OnGraphChange(st.Graph.Peek())
						}
					})
				})

				topoGhostIconBtn(svgArrowLeft, "Undo (Ctrl+Z)", false, func() {
					if st.Undo() && cfg.OnGraphChange != nil {
						cfg.OnGraphChange(st.Graph.Peek())
					}
				})
				topoGhostIconBtn(svgArrowRight, "Redo (Ctrl+Shift+Z)", false, func() {
					if st.Redo() && cfg.OnGraphChange != nil {
						cfg.OnGraphChange(st.Graph.Peek())
					}
				})

				ui.Box().Style(s.Width(1), s.Height(16), s.Background(s.Palette.Border))
			}

			ui.Box().Style(s.Width(164), s.Shrink(0)).Children(func() {
				topoSearchInput(st.SearchQuery, cfg.SearchPlaceholder)
			})
			if cfg.OnRefresh != nil {
				topoGhostIconBtn(svgRefresh, "Refresh topology", false, cfg.OnRefresh)
			}
			if cfg.RenderToolbarExtra != nil {
				cfg.RenderToolbarExtra()
			}
		})
	})
}

func spawnTemplateAtCenter(st *State, cfg Config, tpl NodeTemplate) {
	cx, cy := st.ViewportCenterWorld()
	jitter := float32((st.nextSeq % 5) * 24)
	w := tpl.Width
	if w <= 0 {
		w = 216
	}
	h := tpl.Height
	if h <= 0 {
		h = 60
	}
	x := cx - w*0.5 + jitter
	y := cy - h*0.5 + jitter
	id := st.AddNodeAt(tpl, x, y)
	if id != "" {
		if cfg.OnNodeAdd != nil {
			if g := st.Graph.Peek(); g != nil {
				for _, n := range g.Nodes {
					if n.ID == id {
						cfg.OnNodeAdd(n)
						break
					}
				}
			}
		}
		if cfg.OnGraphChange != nil {
			cfg.OnGraphChange(st.Graph.Peek())
		}
	}
}

func renderCanvas(st *State, cfg Config, g *Graph, tree LayoutGraph, nodeByID map[string]*LayoutNode) {
	outSlots := map[string][]int{}
	inSlots := map[string][]int{}
	for idx, e := range tree.Edges {
		outSlots[e.FromID] = append(outSlots[e.FromID], idx)
		inSlots[e.ToID] = append(inSlots[e.ToID], idx)
	}
	// Sort outgoing and incoming port slots monotonically by target/source coordinate
	// so multi-edge fanouts never cross at node boundaries.
	nodePerpCenter := func(id string) float32 {
		n := nodeByID[id]
		if n == nil {
			return 0
		}
		if tree.Direction == LayoutTB {
			return n.X + n.W*0.5
		}
		return n.Y + n.H*0.5
	}
	for _, slots := range outSlots {
		if len(slots) > 1 {
			sort.SliceStable(slots, func(a, b int) bool {
				ea := tree.Edges[slots[a]]
				eb := tree.Edges[slots[b]]
				return nodePerpCenter(ea.ToID) < nodePerpCenter(eb.ToID)
			})
		}
	}
	for _, slots := range inSlots {
		if len(slots) > 1 {
			sort.SliceStable(slots, func(a, b int) bool {
				ea := tree.Edges[slots[a]]
				eb := tree.Edges[slots[b]]
				return nodePerpCenter(ea.FromID) < nodePerpCenter(eb.FromID)
			})
		}
	}

	portYFrac := func(slots []int, edgeIdx int) float32 {
		n := len(slots)
		if n <= 1 {
			return 0.5
		}
		pos := 0
		for i, v := range slots {
			if v == edgeIdx {
				pos = i
				break
			}
		}
		return 0.20 + 0.60*float32(pos)/float32(n-1)
	}

	var panning bool
	var boxSelecting bool
	var panMoved bool
	var panStartX, panStartY float32
	var origPanX, origPanY float32
	var lastContextWorldX, lastContextWorldY float32

	ui.Box().Label("topology-canvas").OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				lx := ev.Window.X - st.canvasOriginX
				ly := ev.Window.Y - st.canvasOriginY
				if st.SelectMode.Peek() || ev.Mods&ui.Shift != 0 {
					boxSelecting = true
					panMoved = false
					st.Marquee.Set(&SelectionBox{X1: lx, Y1: ly, X2: lx, Y2: ly})
				} else {
					panning = true
					panMoved = false
					panStartX = ev.Window.X
					panStartY = ev.Window.Y
					origPanX = st.PanX.Peek()
					origPanY = st.PanY.Peek()
				}
			} else if ev.Button == 1 {
				lastContextWorldX, lastContextWorldY = st.ScreenToWorld(
					ev.Window.X-st.canvasOriginX,
					ev.Window.Y-st.canvasOriginY,
				)
			}
		case ui.PointerMove:
			if boxSelecting {
				if mb := st.Marquee.Peek(); mb != nil {
					cp := *mb
					cp.X2 = ev.Window.X - st.canvasOriginX
					cp.Y2 = ev.Window.Y - st.canvasOriginY
					if math.Abs(float64(cp.X2-cp.X1)) > 4 || math.Abs(float64(cp.Y2-cp.Y1)) > 4 {
						panMoved = true
					}
					st.Marquee.Set(&cp)
				}
			} else if panning {
				dx := ev.Window.X - panStartX
				dy := ev.Window.Y - panStartY
				if math.Abs(float64(dx)) > 3 || math.Abs(float64(dy)) > 3 {
					panMoved = true
				}
				st.PanX.Set(origPanX + dx)
				st.PanY.Set(origPanY + dy)
				st.userPannedOrZoomed = true
			} else if draft := st.ConnectDraft.Peek(); draft != nil {
				wx, wy := st.ScreenToWorld(ev.Window.X-st.canvasOriginX, ev.Window.Y-st.canvasOriginY)
				cp := *draft
				cp.CursorX = wx
				cp.CursorY = wy
				cp.HoverNodeID = hitTestNodeWorld(tree.Nodes, st.NodeOffsets.Peek(), wx, wy, draft.FromNodeID)
				st.ConnectDraft.Set(&cp)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if boxSelecting {
				if ev.Kind == ui.PointerRelease && panMoved {
					if mb := st.Marquee.Peek(); mb != nil {
						wx1, wy1 := st.ScreenToWorld(minF(mb.X1, mb.X2), minF(mb.Y1, mb.Y2))
						wx2, wy2 := st.ScreenToWorld(maxF(mb.X1, mb.X2), maxF(mb.Y1, mb.Y2))
						offs := st.NodeOffsets.Peek()
						var hits []string
						for _, n := range tree.Nodes {
							if n == nil {
								continue
							}
							o := offs[n.ID]
							nx1, ny1 := n.X+o.DX, n.Y+o.DY
							nx2, ny2 := nx1+n.W, ny1+n.H
							if nx1 <= wx2 && nx2 >= wx1 && ny1 <= wy2 && ny2 >= wy1 {
								hits = append(hits, n.ID)
							}
						}
						st.SelectNodes(hits)
					}
				} else if ev.Kind == ui.PointerRelease && !panMoved {
					st.ClearSelection()
				}
				st.Marquee.Set(nil)
				boxSelecting = false
			} else if panning {
				if ev.Kind == ui.PointerCancel && panMoved {
					st.PanX.Set(origPanX)
					st.PanY.Set(origPanY)
				} else if !panMoved && ev.Kind == ui.PointerRelease && ev.Button == 0 {
					st.ClearSelection()
				}
				panning = false
			}
		}
	}).OnScroll(func(ev ui.ScrollEvent) bool {
		if ev.DY == 0 {
			return false
		}
		delta := 10
		if ev.DY > 0 {
			delta = -10
		}
		ax, ay := ev.X, ev.Y
		if ax <= 0 && ay <= 0 {
			ax = st.viewportW * 0.5
			ay = st.viewportH * 0.5
		}
		st.ZoomAt(delta, ax, ay)
		return true
	}).ContextMenu(func(m *ui.Menu) {
		buildCanvasContextMenu(m, st, cfg, tree, lastContextWorldX, lastContextWorldY)
	}).Style(
		s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Position(s.Relative), s.Overflow(s.Clip),
		s.Background(s.Palette.Background),
	).Children(func() {
		// Layer 1: Infinite Background Pattern + Edges + Live Connection Draft + Marquee Box
		edgeCanvas := ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
			s.Cursor(s.CursorGrab),
		).Draw(func(p *ui.Painter, r ui.Rect) {
			st.canvasOriginX = r.X
			st.canvasOriginY = r.Y
			prevW, prevH := st.viewportW, st.viewportH
			st.viewportW = r.W
			st.viewportH = r.H
			if r.W > 100 && r.H > 100 {
				compact := r.W < 780
				needCompact := st.CompactCanvas.Peek() != compact
				dw := math.Abs(float64(r.W - st.lastFittedW))
				dh := math.Abs(float64(r.H - st.lastFittedH))
				needFit := !st.userPannedOrZoomed && len(tree.Nodes) > 0 && (prevW <= 0 || prevH <= 0 || dw > 40 || dh > 40)
				if needFit {
					st.lastFittedW = r.W
					st.lastFittedH = r.H
				}
				if needCompact || needFit {
					showInsp := cfg.ShowInspector && (st.SelectedNodeID.Peek() != "" || st.SelectedEdgeID.Peek() != "")
					applyViewport := func() {
						if needCompact && st.CompactCanvas.Peek() != compact {
							st.CompactCanvas.Set(compact)
						}
						if needFit {
							st.FitToLayout(tree, showInsp)
						}
					}
					if hostCtx := ui.Current(); hostCtx != nil {
						hostCtx.Post(applyViewport)
					} else {
						applyViewport()
					}
				}
			}

			zoomPct := st.ZoomPercent.Peek()
			scale := float32(zoomPct) / 100.0
			if scale < 0.35 {
				scale = 0.35
			}
			panX := st.PanX.Peek()
			panY := st.PanY.Peek()
			offs := st.NodeOffsets.Peek()
			selectedNodeID := st.SelectedNodeID.Peek()
			selectedMulti := st.SelectedNodeIDs.Peek()
			selectedEdgeID := st.SelectedEdgeID.Peek()
			hasNodeSel := selectedNodeID != "" || len(selectedMulti) > 0

			drawCanvasBackground(p, r, st.Background.Peek(), scale, panX, panY)

			// Draw all edges (Bezier, SmoothStep, Step, or Straight)
			for idx, e := range tree.Edges {
				fn, ok1 := nodeByID[e.FromID]
				tn, ok2 := nodeByID[e.ToID]
				if !ok1 || !ok2 {
					continue
				}
				fo := offs[fn.ID]
				to := offs[tn.ID]
				srcSide, dstSide := resolveEdgeSides(e, tree.Direction)
				x1, y1, onJunction := sourcePortAnchor(fn, fo, srcSide, portYFrac(outSlots[e.FromID], idx), scale, panX, panY, tree.Direction)
				x2, y2 := portAnchor(tn, to, dstSide, portYFrac(inSlots[e.ToID], idx), scale, panX, panY)
				x1 += r.X
				y1 += r.Y
				x2 += r.X
				y2 += r.Y

				col := ToneColor(e.Accent)
				width := float32(1.75)
				if selectedEdgeID != "" {
					if e.ID == selectedEdgeID {
						width = 3.0
					} else {
						col = col.Alpha(0.30)
					}
				} else if hasNodeSel {
					incident := e.FromID == selectedNodeID || e.ToID == selectedNodeID || selectedMulti[e.FromID] || selectedMulti[e.ToID]
					if incident {
						width = 2.6
					} else {
						col = col.Alpha(0.30)
					}
				}

				path := buildDirectionalEdgePath(e.Type, x1, y1, srcSide, x2, y2, dstSide, scale)
				if e.Dashed || e.Animated {
					path.Dash(0, 6*scale, 4*scale)
				}
				if e.ID == selectedEdgeID {
					glow := buildDirectionalEdgePath(e.Type, x1, y1, srcSide, x2, y2, dstSide, scale)
					p.StrokePath(&glow, 6.0, col.Alpha(0.22))
				}
				p.StrokePath(&path, width, col)

				if !onJunction {
					dotD := clampF(4.0*scale, 2.8, 4.6)
					p.Fill(ui.Rect{X: x1 - dotD*0.5, Y: y1 - dotD*0.5, W: dotD, H: dotD}, col, dotD*0.5)
				}
				drawDirectionalArrow(p, x2, y2, dstSide, scale, col)
			}

			// Draw live interactive ConnectionDraft wire
			if draft := st.ConnectDraft.Peek(); draft != nil {
				x1 := r.X + draft.FromX*scale + panX
				y1 := r.Y + draft.FromY*scale + panY
				x2 := r.X + draft.CursorX*scale + panX
				y2 := r.Y + draft.CursorY*scale + panY
				if draft.HoverNodeID != "" {
					if tn, ok := nodeByID[draft.HoverNodeID]; ok {
						to := offs[tn.ID]
						x2 = r.X + (tn.X+to.DX)*scale + panX
						y2 = r.Y + (tn.Y+to.DY+tn.H*0.5)*scale + panY
					}
				}
				wireCol := s.Palette.Accent
				if draft.HoverNodeID != "" {
					wireCol = s.Hex("#34d399")
				}
				wire := buildEdgePath(EdgeBezier, x1, y1, x2, y2, scale)
				wire.Dash(0, 6*scale, 4*scale)
				p.StrokePath(&wire, 2.4, wireCol)
				p.Fill(ui.Rect{X: x2 - 4, Y: y2 - 4, W: 8, H: 8}, wireCol, 4)
			}

			// Draw translucent rubber-band Marquee SelectionBox
			if mb := st.Marquee.Peek(); mb != nil {
				mx := r.X + minF(mb.X1, mb.X2)
				my := r.Y + minF(mb.Y1, mb.Y2)
				mw := maxF(mb.X1, mb.X2) - minF(mb.X1, mb.X2)
				mh := maxF(mb.Y1, mb.Y2) - minF(mb.Y1, mb.Y2)
				if mw > 2 && mh > 2 {
					p.Fill(ui.Rect{X: mx, Y: my, W: mw, H: mh}, s.Palette.Accent.Alpha(0.12), 4)
					var box ui.Path
					box.MoveTo(mx, my)
					box.LineTo(mx+mw, my)
					box.LineTo(mx+mw, my+mh)
					box.LineTo(mx, my+mh)
					box.Close()
					box.Dash(0, 5, 3)
					p.StrokePath(&box, 1.4, s.Palette.Accent)
				}
			}

			// Draw live magnetic alignment SnapGuides while dragging nodes
			for _, gLine := range st.SnapGuides.Peek() {
				var gp ui.Path
				if gLine.Horizontal {
					gy := r.Y + gLine.Pos*scale + panY
					gx1 := r.X + gLine.Start*scale + panX
					gx2 := r.X + gLine.End*scale + panX
					gp.MoveTo(gx1, gy)
					gp.LineTo(gx2, gy)
				} else {
					gx := r.X + gLine.Pos*scale + panX
					gy1 := r.Y + gLine.Start*scale + panY
					gy2 := r.Y + gLine.End*scale + panY
					gp.MoveTo(gx, gy1)
					gp.LineTo(gx, gy2)
				}
				gp.Dash(0, 4, 3)
				p.StrokePath(&gp, 1.2, s.Hex("#22d3ee"))
			}
		})

		ui.Effect(func() {
			_ = st.ZoomPercent.Get()
			_ = st.PanX.Get()
			_ = st.PanY.Get()
			_ = st.NodeOffsets.Get()
			_ = st.SelectedNodeID.Get()
			_ = st.SelectedNodeIDs.Get()
			_ = st.SelectedEdgeID.Get()
			_ = st.ConnectDraft.Get()
			_ = st.Marquee.Get()
			_ = st.SnapGuides.Get()
			_ = st.Background.Get()
			edgeCanvas.Repaint()
		})

		// Layer 2: Clickable Mid-Edge Protocol Pill Badges & Hover-Revealed Selection Hit Targets
		for edgeIdx, edgeItem := range tree.Edges {
			e := edgeItem
			fn, ok1 := nodeByID[e.FromID]
			tn, ok2 := nodeByID[e.ToID]
			if !ok1 || !ok2 {
				continue
			}
			labelTxt := strings.TrimSpace(e.Label)
			showPill := labelTxt != "" && len(outSlots[e.FromID]) <= 6
			if !showPill && !cfg.Editable {
				continue
			}
			col := ToneColor(e.Accent)
			fFrac := portYFrac(outSlots[e.FromID], edgeIdx)
			tFrac := portYFrac(inSlots[e.ToID], edgeIdx)
			edgeHover := ui.NewSignal(false)

			ui.Row().Label("topo-edge:"+e.ID).
				OnHover(func(in bool) {
					edgeHover.Set(in)
				}).
				OnClick(func() {
					st.SelectEdge(e.ID)
					if cfg.OnEdgeSelect != nil {
						cfg.OnEdgeSelect(e)
					}
				}).ContextMenu(func(m *ui.Menu) {
				buildEdgeContextMenu(m, st, cfg, e)
			}).Style(
				s.Position(s.Absolute),
				s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Dynamic(func() s.Attr {
					scale := float32(st.ZoomPercent.Get()) / 100.0
					if scale < 0.35 {
						scale = 0.35
					}
					panX := st.PanX.Get()
					panY := st.PanY.Get()
					offs := st.NodeOffsets.Get()
					fo := offs[fn.ID]
					to := offs[tn.ID]
					srcSide, dstSide := resolveEdgeSides(e, tree.Direction)
					x1, y1, _ := sourcePortAnchor(fn, fo, srcSide, fFrac, scale, panX, panY, tree.Direction)
					x2, y2 := portAnchor(tn, to, dstSide, tFrac, scale, panX, panY)
					midX, midY := evalEdgeMidpoint(e.Type, x1, y1, srcSide, x2, y2, dstSide, scale)
					if showPill {
						estChars := float32(len([]rune(labelTxt)))
						boxW := clampF((estChars*6.1+14)*scale, 46, 128)
						boxH := clampF(18*scale, 13.5, 21)
						return s.Of(s.Left(midX-boxW*0.5), s.Top(midY-boxH*0.5), s.Width(boxW), s.Height(boxH))
					}
					return s.Of(s.Left(midX-8), s.Top(midY-8), s.Width(16), s.Height(16))
				}),
			).Children(func() {
				if showPill {
					ui.Box().Style(
						s.Padding(0, 6), rad(4),
						s.Align(s.Center), s.Justify(s.Center),
						s.Dynamic(func() s.Attr {
							scale := float32(st.ZoomPercent.Get()) / 100.0
							sel := st.SelectedEdgeID.Get() == e.ID
							selNodeID := st.SelectedNodeID.Get()
							selMulti := st.SelectedNodeIDs.Get()
							hasNodeSel := selNodeID != "" || len(selMulti) > 0
							incident := !hasNodeSel || e.FromID == selNodeID || e.ToID == selNodeID || selMulti[e.FromID] || selMulti[e.ToID]

							bg := s.Palette.Surface
							bCol := col.Alpha(0.68)
							var bw float32 = 1
							if sel {
								bg = col.Alpha(0.20)
								bCol = col
								bw = 1.6
							} else if !incident {
								bCol = col.Alpha(0.32)
							}
							return s.Of(
								s.Height(clampF(18*scale, 13.5, 21)),
								s.Background(bg),
								s.BorderWidth(bw), s.BorderColor(bCol),
							)
						}),
					).Children(func() {
						ui.Text(labelTxt).Style(
							s.Font("monospace"), s.FontWeight(s.Semibold), s.NoWrap(true), s.Overflow(s.Clip),
							s.Dynamic(func() s.Attr {
								scale := float32(st.ZoomPercent.Get()) / 100.0
								selNodeID := st.SelectedNodeID.Get()
								selMulti := st.SelectedNodeIDs.Get()
								hasNodeSel := selNodeID != "" || len(selMulti) > 0
								incident := !hasNodeSel || e.FromID == selNodeID || e.ToID == selNodeID || selMulti[e.FromID] || selMulti[e.ToID]
								tCol := col
								if !incident && st.SelectedEdgeID.Get() != e.ID {
									tCol = col.Alpha(0.48)
								}
								return s.Of(
									s.TextColor(tCol),
									s.FontSize(clampF(9.0*scale, 7.2, 10.8)),
								)
							}),
						)
					})
				} else {
					// Unlabeled edges reveal their selection dot only when hovered or selected.
					ui.Box().Style(
						s.Width(9), s.Height(9), rad(5),
						s.Dynamic(func() s.Attr {
							if st.SelectedEdgeID.Get() == e.ID {
								return s.Of(s.Background(col), s.BorderWidth(1.5), s.BorderColor(s.Palette.Surface))
							}
							if edgeHover.Get() {
								return s.Of(s.Background(s.Palette.Surface), s.BorderWidth(1.5), s.BorderColor(col))
							}
							return s.Of(s.Background(s.RGBA(0, 0, 0, 0)), s.BorderWidth(0))
						}),
					)
				}
			})
		}

		// Layer 3: Group container frames rendered behind regular draggable node cards
		for _, nodeItem := range tree.Nodes {
			if nodeItem != nil && nodeItem.Variant == VariantGroup {
				renderNodeCard(st, cfg, tree, nodeByID, nodeItem)
			}
		}
		for _, nodeItem := range tree.Nodes {
			if nodeItem != nil && nodeItem.Variant != VariantGroup {
				renderNodeCard(st, cfg, tree, nodeByID, nodeItem)
			}
		}

		// Layer 4: Top-Left Stats Bar, Quick-Add Node Palette & Top-Right Legend
		if cfg.ShowStatsBar {
			renderFloatingStats(cfg, g, tree)
		}
		if cfg.Editable && cfg.ShowNodePalette {
			renderFloatingNodePalette(st, cfg)
		}
		if cfg.ShowLegend && len(g.Legend) > 0 {
			renderFloatingLegend(st, g.Legend)
		}

		// Layer 5: Bottom-Left ReactFlow Controls & Bottom-Right Interactive MiniMap
		if cfg.ShowZoomBar {
			renderFloatingZoom(st, cfg, tree)
		}
		if cfg.ShowMiniMap {
			renderMiniMap(st, tree, nodeByID)
		}
	})
}

func drawCanvasBackground(p *ui.Painter, r ui.Rect, variant BackgroundVariant, scale, panX, panY float32) {
	if variant == BgNone {
		return
	}
	step := float32(26) * scale
	if step < 12 {
		step = 12
	}
	offX := float32(math.Mod(float64(panX), float64(step)))
	if offX < 0 {
		offX += step
	}
	offY := float32(math.Mod(float64(panY), float64(step)))
	if offY < 0 {
		offY += step
	}

	switch variant {
	case BgLines:
		lineCol := s.RGBA(128, 138, 168, 0.14)
		for gx := r.X + offX; gx < r.X+r.W; gx += step {
			p.Fill(ui.Rect{X: gx, Y: r.Y, W: 1, H: r.H}, lineCol, 0)
		}
		for gy := r.Y + offY; gy < r.Y+r.H; gy += step {
			p.Fill(ui.Rect{X: r.X, Y: gy, W: r.W, H: 1}, lineCol, 0)
		}
	case BgCross:
		crossCol := s.RGBA(128, 138, 168, 0.24)
		for gx := r.X + offX; gx < r.X+r.W; gx += step {
			for gy := r.Y + offY; gy < r.Y+r.H; gy += step {
				p.Fill(ui.Rect{X: gx - 2.5, Y: gy - 0.5, W: 5, H: 1}, crossCol, 0)
				p.Fill(ui.Rect{X: gx - 0.5, Y: gy - 2.5, W: 1, H: 5}, crossCol, 0)
			}
		}
	default: // BgDots
		gridDot := s.RGBA(128, 138, 168, 0.22)
		for gx := r.X + offX; gx < r.X+r.W; gx += step {
			for gy := r.Y + offY; gy < r.Y+r.H; gy += step {
				p.Fill(ui.Rect{X: gx, Y: gy, W: 1.5, H: 1.5}, gridDot, 1)
			}
		}
	}
}

func buildEdgePath(et EdgeType, x1, y1, x2, y2, scale float32) ui.Path {
	var path ui.Path
	path.MoveTo(x1, y1)
	switch et {
	case EdgeStraight:
		path.LineTo(x2, y2)
	case EdgeStep:
		midX := (x1 + x2) * 0.5
		if x2 < x1+24*scale {
			midX = x1 + 24*scale
		}
		path.LineTo(midX, y1)
		path.LineTo(midX, y2)
		path.LineTo(x2, y2)
	case EdgeSmoothStep:
		midX := (x1 + x2) * 0.5
		if x2 < x1+24*scale {
			midX = x1 + 24*scale
		}
		dy := y2 - y1
		absDY := float32(math.Abs(float64(dy)))
		rad := float32(10) * scale
		if half := absDY * 0.5; half < rad {
			rad = half
		}
		if halfX := float32(math.Abs(float64(midX-x1))) * 0.5; halfX < rad {
			rad = halfX
		}
		if rad < 1.5 {
			path.LineTo(midX, y1)
			path.LineTo(midX, y2)
			path.LineTo(x2, y2)
		} else {
			signY := float32(1)
			if dy < 0 {
				signY = -1
			}
			signX1 := float32(1)
			if midX < x1 {
				signX1 = -1
			}
			signX2 := float32(1)
			if x2 < midX {
				signX2 = -1
			}
			path.LineTo(midX-signX1*rad, y1)
			path.QuadTo(midX, y1, midX, y1+signY*rad)
			path.LineTo(midX, y2-signY*rad)
			path.QuadTo(midX, y2, midX+signX2*rad, y2)
			path.LineTo(x2, y2)
		}
	default: // EdgeBezier
		dx := float32(math.Abs(float64(x2 - x1)))
		ctrlOffset := dx * 0.46
		if ctrlOffset < 38*scale {
			ctrlOffset = 38 * scale
		}
		path.CubeTo(x1+ctrlOffset, y1, x2-ctrlOffset, y2, x2, y2)
	}
	return path
}

func evalEdgeMidpoint(et EdgeType, x1, y1 float32, srcSide PortSide, x2, y2 float32, dstSide PortSide, scale float32) (float32, float32) {
	switch et {
	case EdgeStraight, EdgeStep, EdgeSmoothStep:
		return (x1 + x2) * 0.5, (y1 + y2) * 0.5
	default:
		if srcSide == PortRight && dstSide == PortLeft {
			dx := float32(math.Abs(float64(x2 - x1)))
			c := dx * 0.46
			if c < 38*scale {
				c = 38 * scale
			}
			cx1, cy1 := x1+c, y1
			cx2, cy2 := x2-c, y2
			return 0.125*x1 + 0.375*cx1 + 0.375*cx2 + 0.125*x2,
				0.125*y1 + 0.375*cy1 + 0.375*cy2 + 0.125*y2
		}
		nx1, ny1 := portNormal(srcSide)
		nx2, ny2 := portNormal(dstSide)
		dist := float32(math.Hypot(float64(x2-x1), float64(y2-y1)))
		ctrl := dist * 0.42
		if minC := float32(34) * scale; ctrl < minC {
			ctrl = minC
		}
		cx1, cy1 := x1+nx1*ctrl, y1+ny1*ctrl
		cx2, cy2 := x2+nx2*ctrl, y2+ny2*ctrl
		return 0.125*x1 + 0.375*cx1 + 0.375*cx2 + 0.125*x2,
			0.125*y1 + 0.375*cy1 + 0.375*cy2 + 0.125*y2
	}
}

func hitTestNodeWorld(nodes []*LayoutNode, offs map[string]Point, wx, wy float32, excludeID string) string {
	const pad float32 = 14
	for i := len(nodes) - 1; i >= 0; i-- {
		n := nodes[i]
		if n == nil || n.ID == excludeID {
			continue
		}
		o := offs[n.ID]
		x1 := n.X + o.DX - pad
		y1 := n.Y + o.DY - pad
		x2 := n.X + o.DX + n.W + pad
		y2 := n.Y + o.DY + n.H + pad
		if wx >= x1 && wx <= x2 && wy >= y1 && wy <= y2 {
			return n.ID
		}
	}
	return ""
}

func renderNodeCard(st *State, cfg Config, tree LayoutGraph, nodeByID map[string]*LayoutNode, n *LayoutNode) {
	accent := ToneColor(n.Accent)
	isDashed := n.Variant == VariantDashed
	isRoot := n.Variant == VariantRoot
	isStripe := n.Variant == VariantStripe
	isGroup := n.Variant == VariantGroup
	centered := !isGroup && (isRoot || isDashed)
	cardRadius := float32(10)
	if isDashed {
		cardRadius = 20
	} else if isGroup {
		cardRadius = 12
	}

	cardHovered := ui.NewSignal(false)
	var dragging bool
	var dragMoved bool
	var startMouseX, startMouseY float32
	var dragIDs []string
	var origOffs map[string]Point

	ui.Box().Label("topo-node:"+n.ID).OnHover(func(in bool) {
		cardHovered.Set(in)
	}).OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 && !st.Locked.Peek() {
				dragging = true
				dragMoved = false
				startMouseX = ev.Window.X
				startMouseY = ev.Window.Y
				if st.IsNodeSelected(n.ID) && len(st.SelectedNodeList()) > 1 {
					dragIDs = st.SelectedNodeList()
				} else {
					dragIDs = []string{n.ID}
				}
				cur := st.NodeOffsets.Peek()
				origOffs = make(map[string]Point, len(dragIDs))
				for _, id := range dragIDs {
					origOffs[id] = cur[id]
				}
			}
		case ui.PointerMove:
			if dragging && !st.Locked.Peek() {
				dxPx := ev.Window.X - startMouseX
				dyPx := ev.Window.Y - startMouseY
				if math.Abs(float64(dxPx)) > 3 || math.Abs(float64(dyPx)) > 3 {
					dragMoved = true
				}
				if dragMoved {
					scale := float32(st.ZoomPercent.Peek()) / 100.0
					if scale < 0.35 {
						scale = 0.35
					}
					dwx := dxPx / scale
					dwy := dyPx / scale
					cur := st.NodeOffsets.Peek()
					next := make(map[string]Point, len(cur)+len(dragIDs))
					for k, v := range cur {
						next[k] = v
					}
					if len(dragIDs) == 1 {
						id := dragIDs[0]
						orig := origOffs[id]
						if ln, ok := nodeByID[id]; ok {
							tx := st.snapCoord(ln.X + orig.DX + dwx)
							ty := st.snapCoord(ln.Y + orig.DY + dwy)
							sx, sy, guides := ComputeSnapGuides(id, tx, ty, ln.W, ln.H, tree.Nodes, cur, 6)
							next[id] = Point{DX: sx - ln.X, DY: sy - ln.Y}
							st.SnapGuides.Set(guides)
						}
					} else {
						st.SnapGuides.Set(nil)
						for _, id := range dragIDs {
							orig := origOffs[id]
							if ln, ok := nodeByID[id]; ok {
								snappedX := st.snapCoord(ln.X+orig.DX+dwx) - ln.X
								snappedY := st.snapCoord(ln.Y+orig.DY+dwy) - ln.Y
								next[id] = Point{DX: snappedX, DY: snappedY}
							}
						}
					}
					st.NodeOffsets.Set(next)
				}
			}
		case ui.PointerRelease, ui.PointerCancel:
			if dragging && dragMoved && ev.Kind == ui.PointerCancel {
				cur := st.NodeOffsets.Peek()
				restored := make(map[string]Point, len(cur))
				for k, v := range cur {
					restored[k] = v
				}
				for id, orig := range origOffs {
					restored[id] = orig
				}
				st.NodeOffsets.Set(restored)
				st.SnapGuides.Set(nil)
			} else if dragging && dragMoved && ev.Kind == ui.PointerRelease && cfg.Editable {
				cur := st.NodeOffsets.Peek()
				moves := make(map[string]NodePosition, len(dragIDs))
				for _, id := range dragIDs {
					if ln, ok := nodeByID[id]; ok {
						off := cur[id]
						moves[id] = NodePosition{X: ln.X + off.DX, Y: ln.Y + off.DY}
					}
				}
				st.CommitNodesMove(moves)
				if cfg.OnGraphChange != nil {
					cfg.OnGraphChange(st.Graph.Peek())
				}
			} else if dragging && !dragMoved && ev.Kind == ui.PointerRelease && ev.Button == 0 {
				if ev.Mods&ui.Shift != 0 {
					st.ToggleSelectNode(n.ID)
				} else if cfg.Editable && st.ConnectMode.Peek() {
					if draft := st.ConnectDraft.Peek(); draft == nil {
						off := st.NodeOffsets.Peek()[n.ID]
						st.ConnectDraft.Set(&ConnectionDraft{
							FromNodeID: n.ID,
							FromX:      n.X + off.DX + n.W,
							FromY:      n.Y + off.DY + n.H*0.5,
							CursorX:    n.X + off.DX + n.W + 60,
							CursorY:    n.Y + off.DY + n.H*0.5,
						})
					} else if draft.FromNodeID != n.ID {
						edge := Edge{
							FromID: draft.FromNodeID,
							ToID:   n.ID,
							Label:  "link",
							Accent: n.Accent,
							Type:   EdgeBezier,
						}
						if eid, ok := st.AddEdge(edge); ok {
							edge.ID = eid
							if cfg.OnConnect != nil {
								cfg.OnConnect(edge)
							}
							if cfg.OnGraphChange != nil {
								cfg.OnGraphChange(st.Graph.Peek())
							}
						}
						st.ConnectDraft.Set(nil)
					} else {
						st.ConnectDraft.Set(nil)
					}
				} else {
					if st.SelectedNodeID.Peek() == "" && st.SelectedEdgeID.Peek() == "" {
						st.userPannedOrZoomed = false
					}
					st.SelectNode(n.ID)
					if cfg.OnNodeSelect != nil {
						cfg.OnNodeSelect(n)
					}
				}
			}
			st.SnapGuides.Set(nil)
			dragging = false
		}
	}).ContextMenu(func(m *ui.Menu) {
		buildNodeContextMenu(m, st, cfg, n)
	}).Style(
		s.Position(s.Absolute),
		rad(cardRadius),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.24)}),
		s.Cursor(s.CursorGrab),
		s.Dynamic(func() s.Attr {
			scale := float32(st.ZoomPercent.Get()) / 100.0
			if scale < 0.35 {
				scale = 0.35
			}
			panX := st.PanX.Get()
			panY := st.PanY.Get()
			off := st.NodeOffsets.Get()[n.ID]
			selected := st.SelectedNodeID.Get() == n.ID || st.SelectedNodeIDs.Get()[n.ID]
			draft := st.ConnectDraft.Get()
			isConnectTarget := draft != nil && draft.HoverNodeID == n.ID

			bg := s.Palette.Surface
			borderCol := accent.Alpha(0.55)
			borderW := float32(1.2)
			if isGroup {
				bg = accent.Alpha(0.06)
				borderCol = accent.Alpha(0.55)
				borderW = 1.5
			} else if isRoot {
				bg = accent.Alpha(0.10)
				borderCol = accent.Alpha(0.85)
				borderW = 1.5
			} else if isDashed {
				bg = accent.Alpha(0.08)
				borderCol = accent.Alpha(0.80)
			} else if n.Level >= 3 {
				borderCol = accent.Alpha(0.45)
			}
			if selected {
				bg = accent.Alpha(0.16)
				borderCol = accent
				borderW = 2
			}
			if isConnectTarget {
				bg = s.Hex("#34d399").Alpha(0.18)
				borderCol = s.Hex("#34d399")
				borderW = 2.2
			}

			x := (n.X+off.DX)*scale + panX
			y := (n.Y+off.DY)*scale + panY
			return s.Of(
				s.Left(x), s.Top(y), s.Width(n.W*scale), s.Height(n.H*scale),
				s.Background(bg),
				s.BorderWidth(borderW), s.BorderColor(borderCol),
			)
		}),
	).Children(func() {
		if isStripe {
			ui.Box().Style(
				s.Position(s.Absolute), s.Left(0), s.Top(6), s.Bottom(6),
				s.Width(3.5), rad(2), s.Background(accent),
			)
		}

		alignItems := s.Start
		justifyItems := s.Center
		padLeft := float32(11)
		if isGroup {
			justifyItems = s.Start
			padLeft = 12
		} else if centered {
			alignItems = s.Center
			padLeft = 10
		} else if isStripe {
			padLeft = 13
		}
		padRight := float32(11)
		if n.Collapsible && tree.Direction != LayoutTB {
			padRight = 15
		}

		cardBorderWidthFor := func() float32 {
			selected := st.SelectedNodeID.Get() == n.ID || st.SelectedNodeIDs.Get()[n.ID]
			draft := st.ConnectDraft.Get()
			if draft != nil && draft.HoverNodeID == n.ID {
				return 2.2
			}
			if selected {
				return 2.0
			}
			if isGroup || isRoot {
				return 1.5
			}
			return 1.2
		}

		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill),
			s.Align(alignItems), s.Justify(justifyItems), s.Gap(2), s.Overflow(s.Clip),
			s.Dynamic(func() s.Attr {
				scale := float32(st.ZoomPercent.Get()) / 100.0
				if scale < 0.35 {
					scale = 0.35
				}
				vPad := clampF(5*scale, 2.5, 6.5)
				rPad := clampF(padRight*scale, 8, 17)
				lPad := clampF(padLeft*scale, 7, 15)
				return s.Padding(vPad, rPad, vPad, lPad)
			}),
		).Children(func() {
			titleCol := s.Palette.Text
			if isDashed || isGroup {
				titleCol = accent
			}
			ui.Text(n.Title).Style(
				s.MaxWidth(s.Fill),
				s.FontWeight(s.Semibold), s.TextColor(titleCol),
				s.NoWrap(true), s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					scale := float32(st.ZoomPercent.Get()) / 100.0
					return s.FontSize(clampF(11.8*scale, 8.6, 14.5))
				}),
			)

			if n.Subtitle != "" {
				subCol := s.Palette.TextMuted
				if isRoot {
					subCol = accent
				}
				ui.Text(n.Subtitle).Style(
					s.MaxWidth(s.Fill),
					s.TextColor(subCol), s.NoWrap(true), s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						scale := float32(st.ZoomPercent.Get()) / 100.0
						return s.FontSize(clampF(9.8*scale, 7.6, 12.0))
					}),
				)
			}

			if n.MetaLine != "" {
				ui.Text(n.MetaLine).Style(
					s.MaxWidth(s.Fill),
					s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						scale := float32(st.ZoomPercent.Get()) / 100.0
						return s.FontSize(clampF(9.0*scale, 7.0, 11.2))
					}),
				)
			}
		})

		// Unified Outgoing-Border Collapse / Expand Junction Badge:
		// Both expanded ("-") and collapsed ("+N") sit centered dead-on the outgoing border
		// midpoint (right border in LayoutLR, bottom border in LayoutTB) with zoom-proportional
		// dimensions and a sub-pixel vector-painted minus glyph so it never drifts or overlaps text.
		if n.Collapsible && !isGroup {
			if n.Collapsed {
				handleLabel := "+"
				baseW := float32(18)
				if n.HiddenChildren > 0 {
					handleLabel = fmt.Sprintf("+%d", n.HiddenChildren)
					baseW = 25
				}
				ui.Box().Label("topo-collapse:"+n.ID).PassThrough(false).OnPointer(func(ev ui.PointerEvent) {
					if ev.Kind == ui.PointerRelease && ev.Button == 0 {
						st.ToggleCollapse(n.ID)
					}
				}).Style(
					s.Position(s.Absolute),
					s.Background(accent),
					s.BorderWidth(1.5), s.BorderColor(s.Palette.Surface),
					s.Align(s.Center), s.Justify(s.Center),
					s.Cursor(s.CursorPointer),
					s.Dynamic(func() s.Attr {
						scale := float32(st.ZoomPercent.Get()) / 100.0
						if scale < 0.35 {
							scale = 0.35
						}
						bw := cardBorderWidthFor()
						innerW := maxF(0, n.W*scale-2*bw)
						innerH := maxF(0, n.H*scale-2*bw)
						btnH := clampF(17.5*scale, 13.5, 19.5)
						btnW := clampF(baseW*scale, 18.5, 27.5)
						if n.HiddenChildren == 0 {
							btnW = btnH
						}
						if tree.Direction == LayoutTB {
							cx := innerW * 0.5
							cy := innerH + bw*0.5
							return s.Of(
								s.Left(cx-btnW*0.5), s.Top(cy-btnH*0.5),
								s.Width(btnW), s.Height(btnH), rad(btnH*0.5),
							)
						}
						cx := innerW + bw*0.5
						cy := innerH * 0.5
						return s.Of(
							s.Left(cx-btnW*0.5), s.Top(cy-btnH*0.5),
							s.Width(btnW), s.Height(btnH), rad(btnH*0.5),
						)
					}),
				).Children(func() {
					ui.Text(handleLabel).Style(
						s.FontWeight(s.Bold), s.TextColor(s.Hex("#ffffff")), s.NoWrap(true),
						s.Dynamic(func() s.Attr {
							scale := float32(st.ZoomPercent.Get()) / 100.0
							return s.FontSize(clampF(9.5*scale, 8.0, 10.5))
						}),
					)
				})
			} else {
				btnHover := ui.NewSignal(false)
				collapseBtn := ui.Box().Label("topo-collapse:"+n.ID).PassThrough(false).
					OnHover(func(in bool) { btnHover.Set(in) }).
					OnPointer(func(ev ui.PointerEvent) {
						if ev.Kind == ui.PointerRelease && ev.Button == 0 {
							st.ToggleCollapse(n.ID)
						}
					}).
					Style(
						s.Position(s.Absolute),
						s.Cursor(s.CursorPointer),
						s.Dynamic(func() s.Attr {
							scale := float32(st.ZoomPercent.Get()) / 100.0
							if scale < 0.35 {
								scale = 0.35
							}
							bw := cardBorderWidthFor()
							innerW := maxF(0, n.W*scale-2*bw)
							innerH := maxF(0, n.H*scale-2*bw)
							d := collapseJunctionRadius(scale) * 2
							bg := s.Palette.Surface
							bCol := accent.Alpha(0.85)
							if btnHover.Get() {
								bg = accent
								bCol = accent
							}
							if tree.Direction == LayoutTB {
								cx := innerW * 0.5
								cy := innerH + bw*0.5
								return s.Of(
									s.Left(cx-d*0.5), s.Top(cy-d*0.5),
									s.Width(d), s.Height(d), rad(d*0.5),
									s.Background(bg), s.BorderWidth(1.4), s.BorderColor(bCol),
								)
							}
							cx := innerW + bw*0.5
							cy := innerH * 0.5
							return s.Of(
								s.Left(cx-d*0.5), s.Top(cy-d*0.5),
								s.Width(d), s.Height(d), rad(d*0.5),
								s.Background(bg), s.BorderWidth(1.4), s.BorderColor(bCol),
							)
						}),
					).
					Draw(func(p *ui.Painter, r ui.Rect) {
						barW := maxF(5.0, float32(math.Round(float64(r.W*0.44))))
						barH := clampF(r.H*0.11, 1.4, 1.9)
						col := accent
						if btnHover.Peek() {
							col = s.Hex("#ffffff")
						}
						p.Fill(ui.Rect{
							X: r.X + (r.W-barW)*0.5,
							Y: r.Y + (r.H-barH)*0.5,
							W: barW,
							H: barH,
						}, col, barH*0.5)
					})
				ui.Effect(func() {
					_ = btnHover.Get()
					_ = st.ZoomPercent.Get()
					collapseBtn.Repaint()
				})
			}
		}

		// ReactFlow-style Left Target Handle (input port): revealed on hover or active connection drag.
		if cfg.Editable {
			ui.Box().Label("topo-port-in:"+n.ID).Style(
				s.Position(s.Absolute),
				s.Left(-5),
				s.Width(10), s.Height(10),
				s.Align(s.Center), s.Justify(s.Center),
				s.Dynamic(func() s.Attr {
					scale := float32(st.ZoomPercent.Get()) / 100.0
					if scale < 0.35 {
						scale = 0.35
					}
					bw := cardBorderWidthFor()
					innerH := maxF(0, n.H*scale-2*bw)
					return s.Top(innerH*0.5 - 5)
				}),
			).Children(func() {
				ui.Box().Style(
					s.Dynamic(func() s.Attr {
						draft := st.ConnectDraft.Get()
						active := cardHovered.Get() || st.ConnectMode.Get() || draft != nil
						if draft != nil && draft.FromNodeID != n.ID {
							return s.Of(
								s.Width(9), s.Height(9), rad(5),
								s.Background(s.Hex("#34d399")),
								s.BorderWidth(1.5), s.BorderColor(s.Palette.Surface),
							)
						}
						if active {
							return s.Of(
								s.Width(8), s.Height(8), rad(4),
								s.Background(s.Palette.Surface),
								s.BorderWidth(1.6), s.BorderColor(accent),
							)
						}
						return s.Of(
							s.Width(0), s.Height(0),
						)
					}),
				)
			})
		}

		// ReactFlow-style Right Source Handle (drag directly to draw a live Bezier edge to any target node).
		if cfg.Editable {
			var connecting bool
			ui.Box().Label("topo-port-out:"+n.ID).PassThrough(false).OnPointer(func(ev ui.PointerEvent) {
				if st.Locked.Peek() {
					return
				}
				switch ev.Kind {
				case ui.PointerPress:
					if ev.Button == 0 {
						connecting = true
						off := st.NodeOffsets.Peek()[n.ID]
						wx, wy := st.ScreenToWorld(ev.Window.X-st.canvasOriginX, ev.Window.Y-st.canvasOriginY)
						st.ConnectDraft.Set(&ConnectionDraft{
							FromNodeID: n.ID,
							FromX:      n.X + off.DX + n.W,
							FromY:      n.Y + off.DY + n.H*0.5,
							CursorX:    wx,
							CursorY:    wy,
						})
					}
				case ui.PointerMove:
					if connecting {
						if draft := st.ConnectDraft.Peek(); draft != nil {
							wx, wy := st.ScreenToWorld(ev.Window.X-st.canvasOriginX, ev.Window.Y-st.canvasOriginY)
							cp := *draft
							cp.CursorX = wx
							cp.CursorY = wy
							cp.HoverNodeID = hitTestNodeWorld(tree.Nodes, st.NodeOffsets.Peek(), wx, wy, n.ID)
							st.ConnectDraft.Set(&cp)
						}
					}
				case ui.PointerRelease, ui.PointerCancel:
					if connecting {
						if ev.Kind == ui.PointerRelease {
							if draft := st.ConnectDraft.Peek(); draft != nil && draft.HoverNodeID != "" && draft.HoverNodeID != n.ID {
								edge := Edge{
									FromID: n.ID,
									ToID:   draft.HoverNodeID,
									Label:  "link",
									Accent: n.Accent,
									Type:   EdgeBezier,
								}
								if eid, ok := st.AddEdge(edge); ok {
									edge.ID = eid
									if cfg.OnConnect != nil {
										cfg.OnConnect(edge)
									}
									if cfg.OnGraphChange != nil {
										cfg.OnGraphChange(st.Graph.Peek())
									}
								}
							}
						}
						st.ConnectDraft.Set(nil)
						connecting = false
					}
				}
			}).Style(
				s.Position(s.Absolute),
				s.Right(-5),
				s.Width(10), s.Height(10),
				s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Dynamic(func() s.Attr {
					scale := float32(st.ZoomPercent.Get()) / 100.0
					if scale < 0.35 {
						scale = 0.35
					}
					bw := cardBorderWidthFor()
					innerH := maxF(0, n.H*scale-2*bw)
					if n.Collapsible && tree.Direction != LayoutTB {
						r := collapseJunctionRadius(scale)
						return s.Top(clampF(innerH*0.5+r+2, 2, maxF(2, innerH-10)))
					}
					return s.Top(innerH*0.5 - 5)
				}),
			).Children(func() {
				ui.Box().Style(
					s.Dynamic(func() s.Attr {
						active := cardHovered.Get() || st.ConnectMode.Get() || st.ConnectDraft.Get() != nil
						if active {
							return s.Of(
								s.Width(9), s.Height(9), rad(5),
								s.Background(accent),
								s.BorderWidth(1.6), s.BorderColor(s.Palette.Surface),
							)
						}
						return s.Of(
							s.Width(0), s.Height(0),
						)
					}),
				)
			})
		}
	})
}

func buildCanvasContextMenu(m *ui.Menu, st *State, cfg Config, tree LayoutGraph, wx, wy float32) {
	if m == nil || st == nil {
		return
	}
	if cfg.Editable {
		for _, tpl := range cfg.nodeTemplates() {
			t := tpl
			m.Item("Add " + t.Label + " Here").OnClick(func() {
				id := st.AddNodeAt(t, wx-100, wy-30)
				if id != "" && cfg.OnGraphChange != nil {
					cfg.OnGraphChange(st.Graph.Peek())
				}
			})
		}
		m.Separator()
		m.Item("Auto Layout").OnClick(func() {
			st.AutoLayout()
			if cfg.OnGraphChange != nil {
				cfg.OnGraphChange(st.Graph.Peek())
			}
		})
		m.Item("Select All Nodes").OnClick(func() {
			st.SelectAll(tree)
		})
		m.Item("Clear Canvas (Blank Diagram)").OnClick(func() {
			st.ClearGraph()
			if cfg.OnGraphChange != nil {
				cfg.OnGraphChange(st.Graph.Peek())
			}
		})
	}
	m.Separator()
	m.Item("Fit View").OnClick(func() {
		st.FitToLayout(tree, cfg.ShowInspector && (st.SelectedNodeID.Peek() != "" || st.SelectedEdgeID.Peek() != ""))
	})
	m.Item("Cycle Grid Pattern").OnClick(func() {
		st.CycleBackground()
	})
}

func buildNodeContextMenu(m *ui.Menu, st *State, cfg Config, n *LayoutNode) {
	if m == nil || st == nil || n == nil {
		return
	}
	m.Item("Inspect Node").OnClick(func() {
		st.SelectNode(n.ID)
	})
	if cfg.Editable {
		m.Item("Connect From Here").OnClick(func() {
			st.ConnectMode.Set(true)
			off := st.NodeOffsets.Peek()[n.ID]
			st.ConnectDraft.Set(&ConnectionDraft{
				FromNodeID: n.ID,
				FromX:      n.X + off.DX + n.W,
				FromY:      n.Y + off.DY + n.H*0.5,
				CursorX:    n.X + off.DX + n.W + 70,
				CursorY:    n.Y + off.DY + n.H*0.5,
			})
		})
		m.Item("Add Child Node").OnClick(func() {
			id := st.AddChildNode(n.ID, cfg.nodeTemplates()[0])
			if id != "" && cfg.OnGraphChange != nil {
				cfg.OnGraphChange(st.Graph.Peek())
			}
		})
		m.Item("Duplicate Node").OnClick(func() {
			id := st.DuplicateNode(n.ID)
			if id != "" && cfg.OnGraphChange != nil {
				cfg.OnGraphChange(st.Graph.Peek())
			}
		})
	}
	if n.Collapsible {
		lbl := "Collapse Subtree"
		if n.Collapsed {
			lbl = "Expand Subtree"
		}
		m.Item(lbl).OnClick(func() {
			st.ToggleCollapse(n.ID)
		})
	}
	m.Separator()
	m.Item(fmt.Sprintf("Focus Branch (%s)", n.Title)).OnClick(func() {
		st.FocusSubtree(n.ID)
	})
	if st.FocusNodeID.Peek() != "" {
		m.Item("Clear Focus").OnClick(func() {
			st.ClearFocus()
		})
	}
	if cfg.OnCopy != nil {
		copyVal := n.CopyValue
		if copyVal == "" {
			copyVal = n.Title
		}
		m.Separator()
		m.Item("Copy Value").OnClick(func() {
			cfg.OnCopy(copyVal)
		})
	}
	if cfg.OnNodeContextMenu != nil {
		m.Separator()
		cfg.OnNodeContextMenu(m, n)
	}
	if cfg.Editable {
		m.Separator()
		m.Item("Delete Node").OnClick(func() {
			deletedID := n.ID
			if st.DeleteNode(deletedID) {
				if cfg.OnNodeDelete != nil {
					cfg.OnNodeDelete(deletedID)
				}
				if cfg.OnGraphChange != nil {
					cfg.OnGraphChange(st.Graph.Peek())
				}
			}
		})
	}
}

func buildEdgeContextMenu(m *ui.Menu, st *State, cfg Config, e Edge) {
	if m == nil || st == nil {
		return
	}
	m.Item("Inspect Edge").OnClick(func() {
		st.SelectEdge(e.ID)
	})
	if cfg.Editable {
		m.Item("Reverse Direction").OnClick(func() {
			if st.ReverseEdge(e.ID) && cfg.OnGraphChange != nil {
				cfg.OnGraphChange(st.Graph.Peek())
			}
		})
		m.Item("Toggle Dashed").OnClick(func() {
			if st.UpdateEdge(e.ID, func(ed *Edge) {
				ed.Dashed = !ed.Dashed
			}) && cfg.OnGraphChange != nil {
				cfg.OnGraphChange(st.Graph.Peek())
			}
		})
		m.Separator()
		m.Item("Delete Edge").OnClick(func() {
			if st.DeleteEdge(e.ID) {
				if cfg.OnEdgeDelete != nil {
					cfg.OnEdgeDelete(e.ID)
				}
				if cfg.OnGraphChange != nil {
					cfg.OnGraphChange(st.Graph.Peek())
				}
			}
		})
	}
}

func renderFloatingStats(cfg Config, g *Graph, tree LayoutGraph) {
	stats := g.Stats
	if len(stats) == 0 {
		stats = []StatItem{
			{Label: "Nodes", Value: strconv.Itoa(tree.TotalNodes)},
			{Label: "Visible", Value: strconv.Itoa(len(tree.Nodes))},
			{Label: "Edges", Value: strconv.Itoa(len(tree.Edges))},
		}
	}
	statusText := cfg.StatusText
	if statusText == "" {
		statusText = g.StatusText
	}
	ui.Row().Style(
		s.Position(s.Absolute), s.Left(10), s.Top(8), s.MaxWidth(s.Percent(96)),
		s.Height(24), s.Padding(0, 8), rad(6),
		s.Align(s.Center), s.Gap(6), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface.Alpha(0.94)),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.24)}),
	).Children(func() {
		for i, item := range stats {
			if i > 0 {
				ui.Text("|").Style(s.FontSize(10), s.TextColor(s.Palette.BorderStrong))
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(3)).Children(func() {
				ui.Text(item.Label).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
				ui.Text(item.Value).Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.NoWrap(true))
			})
		}
		if statusText != "" {
			ui.Text("|").Style(s.FontSize(10), s.TextColor(s.Palette.BorderStrong))
			dotCol := cfg.StatusColor
			if dotCol == (s.Color{}) {
				dotCol = s.Hex("#34d399")
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
				ui.Box().Style(s.Width(6), s.Height(6), rad(3), s.Background(dotCol))
				ui.Text(statusText).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(dotCol), s.NoWrap(true))
			})
		}
	})
}

func renderFloatingNodePalette(st *State, cfg Config) {
	tpls := cfg.nodeTemplates()
	if len(tpls) == 0 {
		return
	}
	ui.Row().Style(
		s.Position(s.Absolute), s.Left(10), s.Top(36),
		s.Height(24), s.Padding(0, 8), rad(6),
		s.Align(s.Center), s.Gap(6),
		s.Background(s.Palette.Surface.Alpha(0.94)),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.20)}),
	).Children(func() {
		ui.Text("Add:").Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
		for _, tpl := range tpls {
			t := tpl
			col := ToneColor(t.Accent)
			ui.Row().OnClick(func() {
				spawnTemplateAtCenter(st, cfg, t)
			}).Style(
				s.Height(18), s.Padding(0, 6), rad(4),
				s.Align(s.Center), s.Gap(4),
				s.Background(col.Alpha(0.12)),
				s.BorderWidth(1), s.BorderColor(col.Alpha(0.45)),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Box().Style(s.Width(6), s.Height(6), rad(3), s.Background(col))
				ui.Text(t.Label).Style(s.FontSize(9.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.NoWrap(true))
			})
		}
	})
}

func renderFloatingLegend(st *State, legend []LegendItem) {
	ui.Row().Style(
		s.Position(s.Absolute),
		s.Height(24), s.Padding(0, 10), rad(6),
		s.Align(s.Center), s.Gap(10),
		s.Background(s.Palette.Surface.Alpha(0.94)),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.22)}),
		s.Dynamic(func() s.Attr {
			if st != nil && st.CompactCanvas != nil && st.CompactCanvas.Get() {
				return s.Of(s.Left(10), s.Top(64))
			}
			return s.Of(s.Right(10), s.Top(8))
		}),
	).Children(func() {
		for _, item := range legend {
			col := ToneColor(item.Tone)
			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Box().Style(s.Width(10), s.Height(2), rad(1), s.Background(col))
				ui.Text(item.Label).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			})
		}
	})
}

func renderFloatingZoom(st *State, cfg Config, tree LayoutGraph) {
	ui.Row().Style(
		s.Position(s.Absolute), s.Left(10), s.Bottom(10),
		s.Height(28), s.Padding(0, 8), rad(6),
		s.Align(s.Center), s.Gap(6),
		s.Background(s.Palette.Surface.Alpha(0.94)),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.28)}),
	).Children(func() {
		topoSecondaryBtnSM("-", func() {
			st.ZoomAt(-10, st.viewportW*0.5, st.viewportH*0.5)
		})
		ui.Text(func() string {
			return fmt.Sprintf("%d%%", st.ZoomPercent.Get())
		}).Style(
			s.Width(38), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
			s.NoWrap(true),
		)
		topoSecondaryBtnSM("+", func() {
			st.ZoomAt(10, st.viewportW*0.5, st.viewportH*0.5)
		})
		ui.Box().Style(s.Width(1), s.Height(14), s.Background(s.Palette.Border))
		topoSecondaryBtnSM("Fit", func() {
			st.FitToLayout(tree, cfg.ShowInspector && (st.SelectedNodeID.Peek() != "" || st.SelectedEdgeID.Peek() != ""))
		})
		topoSecondaryBtnSM("Reset", func() {
			st.ResetLayout()
		})
		ui.Box().Style(s.Width(1), s.Height(14), s.Background(s.Palette.Border))
		ui.Dynamic(func() {
			bgName := string(st.Background.Get())
			lbl := "Grid: " + strings.ToUpper(bgName[:1]) + bgName[1:]
			topoSecondaryBtnSM(lbl, func() {
				st.CycleBackground()
			})
		})
		if cfg.Editable {
			ui.Dynamic(func() {
				snap := st.SnapToGrid.Get()
				topoChipBtn("Snap", "Snap dragged nodes to grid", snap, func() {
					st.SnapToGrid.Set(!st.SnapToGrid.Peek())
				})
			})
			ui.Dynamic(func() {
				locked := st.Locked.Get()
				lbl := "Lock"
				if locked {
					lbl = "Locked"
				}
				topoChipBtn(lbl, "Lock or unlock node dragging and connecting", locked, func() {
					st.Locked.Set(!st.Locked.Peek())
				})
			})
			ui.Box().Style(s.Width(1), s.Height(14), s.Background(s.Palette.Border))
			topoSecondaryBtnSM("JSON", func() {
				st.OpenJSONModal()
			})
			topoSecondaryBtnSM("SVG", func() {
				svg := ExportSVG(tree, st.NodeOffsets.Peek(), true)
				if cfg.OnCopy != nil {
					cfg.OnCopy(svg)
				}
				st.JSONError.Set("")
				st.JSONDraft.Set(svg)
				st.JSONModalOpen.Set(true)
			})
		}
	})
}

// ToneColor maps an AccentTone to its semantic RGB color.
func ToneColor(tone AccentTone) s.Color {
	switch tone {
	case ToneBlue:
		return s.Hex("#3b82f6")
	case ToneCyan:
		return s.Hex("#22d3ee")
	case ToneViolet:
		return s.Hex("#a78bfa")
	case ToneAmber:
		return s.Hex("#fbbf24")
	case ToneEmerald:
		return s.Hex("#34d399")
	case ToneRose:
		return s.Hex("#f43f5e")
	default:
		return s.Hex("#94a3b8")
	}
}

func clampF(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func minF(a, b float32) float32 {
	if a < b {
		return a
	}
	return b
}

func maxF(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}

func resolveEdgeSides(e Edge, dir LayoutDirection) (PortSide, PortSide) {
	src := e.SourceSide
	dst := e.TargetSide
	if src == PortAuto {
		if dir == LayoutTB {
			src = PortBottom
		} else {
			src = PortRight
		}
	}
	if dst == PortAuto {
		if dir == LayoutTB {
			dst = PortTop
		} else {
			dst = PortLeft
		}
	}
	return src, dst
}

func collapseJunctionRadius(scale float32) float32 {
	return clampF(16.5*scale, 13.0, 19.0) * 0.5
}

func portAnchor(n *LayoutNode, off Point, side PortSide, frac, scale, panX, panY float32) (float32, float32) {
	baseX := n.X + off.DX
	baseY := n.Y + off.DY
	switch side {
	case PortLeft:
		return baseX*scale + panX, (baseY+n.H*frac)*scale + panY
	case PortTop:
		return (baseX+n.W*frac)*scale + panX, baseY*scale + panY
	case PortBottom:
		return (baseX+n.W*frac)*scale + panX, (baseY+n.H)*scale + panY
	default: // PortRight
		return (baseX+n.W)*scale + panX, (baseY+n.H*frac)*scale + panY
	}
}

func sourcePortAnchor(n *LayoutNode, off Point, side PortSide, frac, scale, panX, panY float32, dir LayoutDirection) (float32, float32, bool) {
	x, y := portAnchor(n, off, side, frac, scale, panX, panY)
	if n != nil && n.Collapsible && !n.Collapsed && n.Variant != VariantGroup {
		r := collapseJunctionRadius(scale)
		if dir != LayoutTB && side == PortRight {
			midY := (n.Y+off.DY+n.H*0.5)*scale + panY
			dy := y - midY
			if float32(math.Abs(float64(dy))) < r+2.0 {
				rem := float64(r*r - dy*dy)
				if rem > 0 {
					x += float32(math.Sqrt(rem))
				}
				return x, y, true
			}
		} else if dir == LayoutTB && side == PortBottom {
			midX := (n.X+off.DX+n.W*0.5)*scale + panX
			dx := x - midX
			if float32(math.Abs(float64(dx))) < r+2.0 {
				rem := float64(r*r - dx*dx)
				if rem > 0 {
					y += float32(math.Sqrt(rem))
				}
				return x, y, true
			}
		}
	}
	return x, y, false
}

func portNormal(side PortSide) (float32, float32) {
	switch side {
	case PortLeft:
		return -1, 0
	case PortTop:
		return 0, -1
	case PortBottom:
		return 0, 1
	default: // PortRight
		return 1, 0
	}
}

func buildDirectionalEdgePath(et EdgeType, x1, y1 float32, srcSide PortSide, x2, y2 float32, dstSide PortSide, scale float32) ui.Path {
	if srcSide == PortRight && dstSide == PortLeft {
		return buildEdgePath(et, x1, y1, x2, y2, scale)
	}
	var path ui.Path
	path.MoveTo(x1, y1)
	switch et {
	case EdgeStraight:
		path.LineTo(x2, y2)
	case EdgeStep:
		if srcSide == PortBottom || srcSide == PortTop {
			midY := (y1 + y2) * 0.5
			path.LineTo(x1, midY)
			path.LineTo(x2, midY)
			path.LineTo(x2, y2)
		} else {
			midX := (x1 + x2) * 0.5
			path.LineTo(midX, y1)
			path.LineTo(midX, y2)
			path.LineTo(x2, y2)
		}
	case EdgeSmoothStep:
		if srcSide == PortBottom || srcSide == PortTop {
			midY := (y1 + y2) * 0.5
			dx := x2 - x1
			absDX := float32(math.Abs(float64(dx)))
			rad := float32(10) * scale
			if half := absDX * 0.5; half < rad {
				rad = half
			}
			if halfY := float32(math.Abs(float64(midY-y1))) * 0.5; halfY < rad {
				rad = halfY
			}
			if rad < 1.5 {
				path.LineTo(x1, midY)
				path.LineTo(x2, midY)
				path.LineTo(x2, y2)
			} else {
				signX := float32(1)
				if dx < 0 {
					signX = -1
				}
				signY := float32(1)
				if midY < y1 {
					signY = -1
				}
				path.LineTo(x1, midY-rad*signY)
				path.QuadTo(x1, midY, x1+rad*signX, midY)
				path.LineTo(x2-rad*signX, midY)
				path.QuadTo(x2, midY, x2, midY+rad*signY)
				path.LineTo(x2, y2)
			}
		} else {
			return buildEdgePath(EdgeSmoothStep, x1, y1, x2, y2, scale)
		}
	default: // EdgeBezier with port-aware tangent normals
		nx1, ny1 := portNormal(srcSide)
		nx2, ny2 := portNormal(dstSide)
		dist := float32(math.Hypot(float64(x2-x1), float64(y2-y1)))
		ctrl := dist * 0.42
		if minC := float32(34) * scale; ctrl < minC {
			ctrl = minC
		}
		path.CubeTo(
			x1+nx1*ctrl, y1+ny1*ctrl,
			x2+nx2*ctrl, y2+ny2*ctrl,
			x2, y2,
		)
	}
	return path
}

func drawDirectionalArrow(p *ui.Painter, x2, y2 float32, dstSide PortSide, scale float32, col s.Color) {
	aw := float32(6.5) * scale
	ah := float32(4.0) * scale
	var arrow ui.Path
	arrow.MoveTo(x2, y2)
	switch dstSide {
	case PortRight:
		arrow.LineTo(x2+aw, y2-ah)
		arrow.LineTo(x2+aw, y2+ah)
	case PortTop:
		arrow.LineTo(x2-ah, y2-aw)
		arrow.LineTo(x2+ah, y2-aw)
	case PortBottom:
		arrow.LineTo(x2-ah, y2+aw)
		arrow.LineTo(x2+ah, y2+aw)
	default: // PortLeft
		arrow.LineTo(x2-aw, y2-ah)
		arrow.LineTo(x2-aw, y2+ah)
	}
	arrow.Close()
	p.FillPath(&arrow, col)
}

func renderJSONModal(st *State, cfg Config) {
	ui.Box().OnClick(func() {
		st.CloseJSONModal()
	}).Style(
		s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
		s.Background(s.RGBA(0, 0, 0, 0.48)),
		s.Align(s.Center), s.Justify(s.Center),
	).Children(func() {
		ui.Column().OnClick(func() {}).Style(
			s.Width(540), s.Height(420), rad(12), s.Padding(16), s.Gap(10),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.42)}),
		).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Column().Style(s.Gap(2)).Children(func() {
					ui.Text("Diagram JSON Export / Import").Style(s.FontSize(13.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
					ui.Text("Copy the serialized diagram or paste JSON to replace the canvas (Undo supported).").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
				})
				topoGhostIconBtn(svgClose, "Close JSON dialog", false, func() {
					st.CloseJSONModal()
				})
			})

			ui.TextInput(st.JSONDraft).Placeholder("Paste topology JSON here...").Style(
				s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Padding(10), rad(8),
				s.FontSize(11), s.Background(s.Palette.Background), s.TextColor(s.Palette.Text),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			)

			ui.Dynamic(func() {
				if errMsg := st.JSONError.Get(); errMsg != "" {
					ui.Text(errMsg).Style(s.FontSize(10.5), s.TextColor(s.Hex("#f43f5e")))
				}
			})

			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.End), s.Gap(8)).Children(func() {
				topoSecondaryBtnSM("Close", func() {
					st.CloseJSONModal()
				})
				topoPrimaryBtnSM("Apply JSON", func() {
					if err := st.ApplyJSON(st.JSONDraft.Peek()); err == nil && cfg.OnGraphChange != nil {
						cfg.OnGraphChange(st.Graph.Peek())
					}
				})
			})
		})
	})
}
