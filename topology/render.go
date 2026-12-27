// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/components"
	"github.com/scriptk1d/nothing/icons"
)

// Config customizes the Topology canvas, HUD overlays, and optional host-app hooks.
type Config struct {
	ShowToolbar       bool
	ShowStatsBar      bool
	ShowLegend        bool
	ShowZoomBar       bool
	ShowInspector     bool
	InspectorWidth    float32
	SearchPlaceholder string
	StatusText        string
	StatusColor       s.Color
	EmptyTitle        string
	EmptyDescription  string

	// Optional callbacks for host applications.
	OnRefresh             func()
	OnCopy                func(text string)
	OnNodeSelect          func(n *LayoutNode)
	OnNodeContextMenu     func(m *ui.Menu, n *LayoutNode)
	RenderToolbarExtra    func()
	RenderInspectorFooter func(n *LayoutNode)
}

// DefaultConfig returns sensible defaults for a full-featured Topology canvas.
func DefaultConfig() Config {
	return Config{
		ShowToolbar:       true,
		ShowStatsBar:      true,
		ShowLegend:        true,
		ShowZoomBar:       true,
		ShowInspector:     true,
		InspectorWidth:    268,
		SearchPlaceholder: "Filter nodes, labels, metadata...",
		EmptyTitle:        "No Topology Graph Loaded",
		EmptyDescription:  "Pass a Graph to State.SetGraph to visualize hierarchical nodes, routes, and dependencies.",
	}
}

// Render mounts the Topology studio: toolbar, 5-layer infinite canvas with floating
// HUDs, and collapsible right-side Node Inspector.
func Render(st *State, cfg Config) {
	if st == nil {
		return
	}
	if cfg.InspectorWidth <= 0 {
		cfg.InspectorWidth = 268
	}
	if cfg.SearchPlaceholder == "" {
		cfg.SearchPlaceholder = "Filter nodes, labels, metadata..."
	}
	if cfg.EmptyTitle == "" {
		cfg.EmptyTitle = "No Topology Graph Loaded"
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill), s.MinHeight(0),
		s.Background(s.Palette.Background),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Dynamic(func() {
			_ = st.Revision.Get()
			g := st.Graph.Get()
			cat := st.CategoryFilter.Get()
			query := st.SearchQuery.Get()
			collapsed := st.CollapsedIDs.Get()
			focusID := st.FocusNodeID.Get()

			if g == nil || len(g.Nodes) == 0 {
				components.RenderEmptyState(icons.Globe, cfg.EmptyTitle, cfg.EmptyDescription, nil)
				return
			}

			tree := BuildLayout(*g, FilterOptions{
				Category:    cat,
				SearchQuery: query,
				Collapsed:   collapsed,
				FocusNodeID: focusID,
			})

			nodeByID := make(map[string]*LayoutNode, len(tree.Nodes))
			for _, n := range tree.Nodes {
				if n != nil {
					nodeByID[n.ID] = n
				}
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
						selID := st.SelectedNodeID.Get()
						if selID == "" {
							return
						}
						node := nodeByID[selID]
						if node == nil {
							return
						}
						renderInspector(st, cfg, node)
					})
				}
			})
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
					s.Height(24), s.Padding(0, 8), s.Radius(5),
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Align(s.Center), s.Gap(6), s.Shrink(0),
				).Children(func() {
					ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(s.Hex("#34d399")))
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
				components.ChipButton(label, "", active, func() {
					st.CategoryFilter.Set(key)
					st.Bump()
				})
			}

			if focusID := st.FocusNodeID.Peek(); focusID != "" {
				focusLabel := focusID
				if fn, ok := nodeByID[focusID]; ok && fn.Title != "" {
					focusLabel = fn.Title
				}
				components.ChipButton("Focus: "+focusLabel+" x", "Clear focus isolation", true, func() {
					st.ClearFocus()
				})
			}
		})

		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Shrink(0)).Children(func() {
			ui.Box().Style(s.Width(200), s.Shrink(0)).Children(func() {
				components.SearchInput(st.SearchQuery, components.SearchInputOptions{
					Placeholder: func() string { return cfg.SearchPlaceholder },
				})
			})
			if cfg.OnRefresh != nil {
				components.GhostIconButton(icons.Refresh, "Refresh topology", false, cfg.OnRefresh)
			}
			if cfg.RenderToolbarExtra != nil {
				cfg.RenderToolbarExtra()
			}
		})
	})
}

func renderCanvas(st *State, cfg Config, g *Graph, tree LayoutGraph, nodeByID map[string]*LayoutNode) {
	outSlots := map[string][]int{}
	inSlots := map[string][]int{}
	for idx, e := range tree.Edges {
		outSlots[e.FromID] = append(outSlots[e.FromID], idx)
		inSlots[e.ToID] = append(inSlots[e.ToID], idx)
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
		return 0.24 + 0.52*float32(pos)/float32(n-1)
	}

	var panning bool
	var panStartX, panStartY float32
	var origPanX, origPanY float32

	ui.Box().OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				panning = true
				panStartX = ev.Window.X
				panStartY = ev.Window.Y
				origPanX = st.PanX.Peek()
				origPanY = st.PanY.Peek()
			}
		case ui.PointerMove:
			if panning {
				st.PanX.Set(origPanX + (ev.Window.X - panStartX))
				st.PanY.Set(origPanY + (ev.Window.Y - panStartY))
				st.userPannedOrZoomed = true
			}
		case ui.PointerRelease, ui.PointerCancel:
			panning = false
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
	}).Style(
		s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Position(s.Relative), s.Overflow(s.Clip),
		s.Background(s.Palette.Background),
	).Children(func() {
		// Layer 1: Panning/zooming dot-grid + cubic Bezier edges
		edgeCanvas := ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Right(0), s.Bottom(0), s.Left(0),
			s.Cursor(s.CursorGrab),
		).Draw(func(p *ui.Painter, r ui.Rect) {
			prevW, prevH := st.viewportW, st.viewportH
			st.viewportW = r.W
			st.viewportH = r.H
			if r.W > 100 && r.H > 100 {
				compact := r.W < 780
				if st.CompactCanvas.Peek() != compact {
					st.CompactCanvas.Set(compact)
				}
				dw := math.Abs(float64(r.W - st.lastFittedW))
				dh := math.Abs(float64(r.H - st.lastFittedH))
				if !st.userPannedOrZoomed && len(tree.Nodes) > 0 && (prevW <= 0 || prevH <= 0 || dw > 40 || dh > 40) {
					st.lastFittedW = r.W
					st.lastFittedH = r.H
					st.FitToLayout(tree, cfg.ShowInspector && st.SelectedNodeID.Peek() != "")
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
			selectedID := st.SelectedNodeID.Peek()

			// Dot-grid background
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
			gridDot := s.RGBA(128, 138, 168, 0.22)
			for gx := r.X + offX; gx < r.X+r.W; gx += step {
				for gy := r.Y + offY; gy < r.Y+r.H; gy += step {
					p.Fill(ui.Rect{X: gx, Y: gy, W: 1.5, H: 1.5}, gridDot, 1)
				}
			}

			// Cubic Bezier edges
			for idx, e := range tree.Edges {
				fn, ok1 := nodeByID[e.FromID]
				tn, ok2 := nodeByID[e.ToID]
				if !ok1 || !ok2 {
					continue
				}
				fo := offs[fn.ID]
				to := offs[tn.ID]
				x1 := r.X + (fn.X+fo.DX+fn.W)*scale + panX
				y1 := r.Y + (fn.Y+fo.DY+fn.H*portYFrac(outSlots[e.FromID], idx))*scale + panY
				x2 := r.X + (tn.X+to.DX)*scale + panX
				y2 := r.Y + (tn.Y+to.DY+tn.H*portYFrac(inSlots[e.ToID], idx))*scale + panY

				dx := float32(math.Abs(float64(x2 - x1)))
				ctrlOffset := dx * 0.48
				if ctrlOffset < 42*scale {
					ctrlOffset = 42 * scale
				}

				col := ToneColor(e.Accent)
				width := float32(1.8)
				incident := selectedID != "" && (e.FromID == selectedID || e.ToID == selectedID)
				if selectedID != "" {
					if incident {
						width = 2.6
					} else {
						col = col.Alpha(0.28)
					}
				}

				var path ui.Path
				path.MoveTo(x1, y1)
				path.CubeTo(x1+ctrlOffset, y1, x2-ctrlOffset, y2, x2, y2)
				if e.Dashed {
					path.Dash(0, 6*scale, 4*scale)
				}
				p.StrokePath(&path, width, col)

				dotD := float32(4.5) * scale
				if dotD < 3 {
					dotD = 3
				}
				p.Fill(ui.Rect{X: x1 - dotD*0.5, Y: y1 - dotD*0.5, W: dotD, H: dotD}, col, dotD*0.5)

				aw := float32(6.5) * scale
				ah := float32(4.0) * scale
				var arrow ui.Path
				arrow.MoveTo(x2, y2)
				arrow.LineTo(x2-aw, y2-ah)
				arrow.LineTo(x2-aw, y2+ah)
				arrow.Close()
				p.FillPath(&arrow, col)
			}
		})

		ui.Effect(func() {
			_ = st.ZoomPercent.Get()
			_ = st.PanX.Get()
			_ = st.PanY.Get()
			_ = st.NodeOffsets.Get()
			_ = st.SelectedNodeID.Get()
			edgeCanvas.Repaint()
		})

		// Layer 2: Mid-edge pill badges (suppressed when fan-out > 6)
		for edgeIdx, edgeItem := range tree.Edges {
			e := edgeItem
			if e.Label == "" || len(outSlots[e.FromID]) > 6 {
				continue
			}
			fn, ok1 := nodeByID[e.FromID]
			tn, ok2 := nodeByID[e.ToID]
			if !ok1 || !ok2 {
				continue
			}
			col := ToneColor(e.Accent)
			fFrac := portYFrac(outSlots[e.FromID], edgeIdx)
			tFrac := portYFrac(inSlots[e.ToID], edgeIdx)

			ui.Row().PassThrough(true).Style(
				s.Position(s.Absolute),
				s.Align(s.Center), s.Justify(s.Center),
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
					x1 := (fn.X+fo.DX+fn.W)*scale + panX
					y1 := (fn.Y+fo.DY+fn.H*fFrac)*scale + panY
					x2 := (tn.X+to.DX)*scale + panX
					y2 := (tn.Y+to.DY+tn.H*tFrac)*scale + panY
					midX := (x1 + x2) * 0.5
					midY := (y1 + y2) * 0.5
					boxW := clampF(92*scale, 58, 110)
					boxH := clampF(18*scale, 14, 22)
					return s.Of(
						s.Left(midX-boxW*0.5),
						s.Top(midY-boxH*0.5),
						s.Width(boxW),
						s.Height(boxH),
					)
				}),
			).Children(func() {
				ui.Box().Style(
					s.Padding(0, 5), s.Radius(4),
					s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(col.Alpha(0.65)),
					s.Align(s.Center), s.Justify(s.Center),
					s.Dynamic(func() s.Attr {
						scale := float32(st.ZoomPercent.Get()) / 100.0
						return s.Height(clampF(18*scale, 14, 22))
					}),
				).Children(func() {
					ui.Text(e.Label).Style(
						s.FontWeight(s.Semibold), s.TextColor(col), s.NoWrap(true), s.Overflow(s.Clip),
						s.Dynamic(func() s.Attr {
							scale := float32(st.ZoomPercent.Get()) / 100.0
							return s.FontSize(clampF(9.0*scale, 7.0, 11.0))
						}),
					)
				})
			})
		}

		// Layer 3: Draggable Interactive Node Cards
		for _, nodeItem := range tree.Nodes {
			if nodeItem != nil {
				renderNodeCard(st, cfg, nodeItem)
			}
		}

		// Layer 4: Top-Left Floating Stats Bar & Top-Right Legend
		if cfg.ShowStatsBar {
			renderFloatingStats(cfg, g, tree)
		}
		if cfg.ShowLegend && len(g.Legend) > 0 {
			renderFloatingLegend(st, g.Legend)
		}

		// Layer 5: Bottom-Left Floating Zoom, Fit & Reset Bar
		if cfg.ShowZoomBar {
			renderFloatingZoom(st, cfg, tree)
		}
	})
}

func renderNodeCard(st *State, cfg Config, n *LayoutNode) {
	accent := ToneColor(n.Accent)
	isDashed := n.Variant == VariantDashed
	isRoot := n.Variant == VariantRoot
	isStripe := n.Variant == VariantStripe
	centered := isRoot || isDashed || n.Level >= 3
	cardRadius := float32(10)
	if isDashed {
		cardRadius = 22
	}

	var dragging bool
	var dragMoved bool
	var startMouseX, startMouseY float32
	var origDX, origDY float32

	ui.Box().OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			if ev.Button == 0 {
				dragging = true
				dragMoved = false
				startMouseX = ev.Window.X
				startMouseY = ev.Window.Y
				off := st.NodeOffsets.Peek()[n.ID]
				origDX = off.DX
				origDY = off.DY
			}
		case ui.PointerMove:
			if dragging {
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
					cur := st.NodeOffsets.Peek()
					next := make(map[string]Point, len(cur)+1)
					for k, v := range cur {
						next[k] = v
					}
					next[n.ID] = Point{
						DX: origDX + dxPx/scale,
						DY: origDY + dyPx/scale,
					}
					st.NodeOffsets.Set(next)
				}
			}
		case ui.PointerRelease, ui.PointerCancel:
			if dragging && !dragMoved && ev.Kind == ui.PointerRelease && ev.Button == 0 {
				if st.SelectedNodeID.Peek() == "" {
					st.userPannedOrZoomed = false
				}
				st.SelectedNodeID.Set(n.ID)
				if cfg.OnNodeSelect != nil {
					cfg.OnNodeSelect(n)
				}
			}
			dragging = false
		}
	}).ContextMenu(func(m *ui.Menu) {
		buildNodeContextMenu(m, st, cfg, n)
	}).Style(
		s.Position(s.Absolute),
		s.Radius(cardRadius),
		s.Shadow(s.BoxShadow{Y: 4, Blur: 12, Color: s.RGBA(0, 0, 0, 0.28)}),
		s.Cursor(s.CursorGrab),
		s.Dynamic(func() s.Attr {
			scale := float32(st.ZoomPercent.Get()) / 100.0
			if scale < 0.35 {
				scale = 0.35
			}
			panX := st.PanX.Get()
			panY := st.PanY.Get()
			off := st.NodeOffsets.Get()[n.ID]
			selected := st.SelectedNodeID.Get() == n.ID

			bg := s.Palette.Surface
			borderCol := accent.Alpha(0.55)
			borderW := float32(1.2)
			if isRoot {
				bg = accent.Alpha(0.10)
				borderCol = accent.Alpha(0.85)
				borderW = 1.5
			} else if isDashed {
				bg = accent.Alpha(0.08)
				borderCol = accent.Alpha(0.80)
			} else if n.Level >= 3 {
				borderCol = s.Palette.BorderStrong
			}
			if selected {
				bg = accent.Alpha(0.16)
				borderCol = accent
				borderW = 2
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
				s.Position(s.Absolute), s.Left(0), s.Top(5), s.Bottom(5),
				s.Width(4), s.Radius(2), s.Background(accent),
			)
		}

		alignItems := s.Start
		padLeft := float32(12)
		if centered {
			alignItems = s.Center
			padLeft = 10
		} else if isStripe {
			padLeft = 14
		}
		padRight := float32(12)
		if n.Collapsible {
			padRight = 18
		}

		ui.Column().Style(
			s.Width(s.Fill), s.Height(s.Fill), s.Padding(6, padRight, 6, padLeft),
			s.Align(alignItems), s.Justify(s.Center), s.Gap(2), s.Overflow(s.Clip),
		).Children(func() {
			titleCol := s.Palette.Text
			if isDashed {
				titleCol = accent
			}
			ui.Text(n.Title).Style(
				s.FontWeight(s.Semibold), s.TextColor(titleCol),
				s.NoWrap(true), s.Overflow(s.Clip),
				s.Dynamic(func() s.Attr {
					scale := float32(st.ZoomPercent.Get()) / 100.0
					return s.FontSize(clampF(12.0*scale, 8.5, 15.0))
				}),
			)

			if n.Subtitle != "" {
				subCol := s.Palette.TextMuted
				if isRoot {
					subCol = accent
				}
				ui.Text(n.Subtitle).Style(
					s.TextColor(subCol), s.NoWrap(true), s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						scale := float32(st.ZoomPercent.Get()) / 100.0
						return s.FontSize(clampF(10.0*scale, 7.5, 12.5))
					}),
				)
			}

			if n.MetaLine != "" {
				ui.Text(n.MetaLine).Style(
					s.TextColor(s.Palette.TextMuted), s.NoWrap(true), s.Overflow(s.Clip),
					s.Dynamic(func() s.Attr {
						scale := float32(st.ZoomPercent.Get()) / 100.0
						return s.FontSize(clampF(9.2*scale, 7.0, 11.5))
					}),
				)
			}
		})

		// Right-edge Collapse / Expand Handle ("-" or "+N")
		if n.Collapsible {
			handleLabel := "-"
			handleW := float32(20)
			handleBg := s.Palette.Surface
			handleText := s.Palette.Text
			if n.Collapsed {
				handleBg = s.Palette.Accent
				handleText = s.Hex("#ffffff")
				if n.HiddenChildren > 0 {
					handleLabel = fmt.Sprintf("+%d", n.HiddenChildren)
					handleW = 28
				} else {
					handleLabel = "+"
				}
			}
			ui.Box().OnPointer(func(ev ui.PointerEvent) {
				if ev.Kind == ui.PointerRelease && ev.Button == 0 {
					st.ToggleCollapse(n.ID)
				}
			}).Style(
				s.Position(s.Absolute),
				s.Right(-handleW*0.5),
				s.Width(handleW), s.Height(20), s.Radius(10),
				s.Background(handleBg),
				s.BorderWidth(1), s.BorderColor(accent.Alpha(0.8)),
				s.Align(s.Center), s.Justify(s.Center),
				s.Cursor(s.CursorPointer),
				s.Dynamic(func() s.Attr {
					scale := float32(st.ZoomPercent.Get()) / 100.0
					if scale < 0.35 {
						scale = 0.35
					}
					return s.Top(n.H*scale*0.5 - 10)
				}),
			).Children(func() {
				ui.Text(handleLabel).Style(s.FontSize(9.5), s.FontWeight(s.Bold), s.TextColor(handleText), s.NoWrap(true))
			})
		}
	})
}

func buildNodeContextMenu(m *ui.Menu, st *State, cfg Config, n *LayoutNode) {
	if m == nil || st == nil || n == nil {
		return
	}
	m.Item("Inspect Node").OnClick(func() {
		st.SelectedNodeID.Set(n.ID)
	})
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
	if off, moved := st.NodeOffsets.Peek()[n.ID]; moved && (off.DX != 0 || off.DY != 0) {
		m.Separator()
		m.Item("Reset Node Position").OnClick(func() {
			st.ResetNodeOffset(n.ID)
		})
	}
}

func renderFloatingStats(cfg Config, g *Graph, tree LayoutGraph) {
	stats := g.Stats
	if len(stats) == 0 {
		stats = []StatItem{
			{Label: "Nodes", Value: strconv.Itoa(tree.TotalNodes)},
			{Label: "Edges", Value: strconv.Itoa(tree.TotalEdges)},
		}
	}
	statusText := cfg.StatusText
	if statusText == "" {
		statusText = g.StatusText
	}
	ui.Row().Style(
		s.Position(s.Absolute), s.Left(10), s.Top(8), s.MaxWidth(s.Percent(96)),
		s.Height(26), s.Padding(0, 8), s.Radius(6),
		s.Align(s.Center), s.Gap(6), s.Overflow(s.Clip),
		s.Background(s.Palette.Surface.Alpha(0.94)),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.28)}),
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
				ui.Box().Style(s.Width(6), s.Height(6), s.Radius(3), s.Background(dotCol))
				ui.Text(statusText).Style(s.FontSize(10.5), s.FontWeight(s.Medium), s.TextColor(dotCol), s.NoWrap(true))
			})
		}
	})
}

func renderFloatingLegend(st *State, legend []LegendItem) {
	ui.Row().Style(
		s.Position(s.Absolute),
		s.Height(24), s.Padding(0, 10), s.Radius(6),
		s.Align(s.Center), s.Gap(10),
		s.Background(s.Palette.Surface.Alpha(0.94)),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.24)}),
		s.Dynamic(func() s.Attr {
			if st != nil && st.CompactCanvas != nil && st.CompactCanvas.Get() {
				return s.Of(s.Left(10), s.Top(38))
			}
			return s.Of(s.Right(10), s.Top(8))
		}),
	).Children(func() {
		for _, item := range legend {
			col := ToneColor(item.Tone)
			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				ui.Box().Style(s.Width(10), s.Height(2), s.Radius(1), s.Background(col))
				ui.Text(item.Label).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.NoWrap(true))
			})
		}
	})
}

func renderFloatingZoom(st *State, cfg Config, tree LayoutGraph) {
	ui.Row().Style(
		s.Position(s.Absolute), s.Left(10), s.Bottom(10),
		s.Height(28), s.Padding(0, 8), s.Radius(6),
		s.Align(s.Center), s.Gap(6),
		s.Background(s.Palette.Surface.Alpha(0.94)),
		s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 2, Blur: 8, Color: s.RGBA(0, 0, 0, 0.28)}),
	).Children(func() {
		components.SecondaryButtonSM("-", func() {
			st.ZoomAt(-10, st.viewportW*0.5, st.viewportH*0.5)
		})
		ui.Text(func() string {
			return fmt.Sprintf("%d%%", st.ZoomPercent.Get())
		}).Style(
			s.Width(38), s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text),
			s.NoWrap(true),
		)
		components.SecondaryButtonSM("+", func() {
			st.ZoomAt(10, st.viewportW*0.5, st.viewportH*0.5)
		})
		ui.Box().Style(s.Width(1), s.Height(14), s.Background(s.Palette.Border))
		components.SecondaryButtonSM("Fit", func() {
			st.FitToLayout(tree, cfg.ShowInspector && st.SelectedNodeID.Peek() != "")
		})
		components.SecondaryButtonSM("Reset", func() {
			st.ResetLayout()
		})
		ui.Box().Style(s.Width(1), s.Height(14), s.Background(s.Palette.Border))
		ui.Text("Drag to pan · Wheel to zoom").Style(
			s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.NoWrap(true),
		)
	})
}

func renderInspector(st *State, cfg Config, node *LayoutNode) {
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
				st.SelectedNodeID.Set("")
			})
		})

		// Scrollable Body
		ui.Column().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Overflow(s.Scroll)).Children(func() {
			ui.Column().Style(s.Width(s.Fill), s.Padding(12, 14), s.Gap(12)).Children(func() {
				fields := node.Fields
				if len(fields) == 0 {
					fields = []Field{
						{Label: "ID", Value: node.ID},
						{Label: "Title", Value: node.Title},
						{Label: "Subtitle", Value: node.Subtitle},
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
					ui.Row().Style(s.Width(s.Fill), s.Gap(6)).Children(func() {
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
