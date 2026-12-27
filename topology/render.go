// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package topology

import (
	"fmt"
	"math"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/components"
	"github.com/scriptk1d/nothing/icons"
)

// Config customizes the appearance and interaction hooks of the reusable Topology Studio widget.
type Config struct {
	Title                string
	RootNodeID           string
	ColumnTitles         []string
	Scopes               []ScopeOption
	Layout               LayoutOptions
	ShowToolbar          bool
	ShowInspector        bool
	ShowFloatingZoom     bool
	ShowFloatingLegend   bool
	DraggableNodes       bool
	EmptyTitle           string
	EmptyHint            string
	OnNodeClick          func(node Node)
	OnRefresh            func()
	RenderInspectorExtra func(node Node)
}

// DefaultConfig returns a ready-to-use Config with toolbar, inspector, floating controls, and node dragging enabled.
func DefaultConfig(title string) Config {
	if title == "" {
		title = "Topology Studio"
	}
	return Config{
		Title:              title,
		Layout:             DefaultLayoutOptions(),
		ShowToolbar:        true,
		ShowInspector:      true,
		ShowFloatingZoom:   true,
		ShowFloatingLegend: true,
		DraggableNodes:     true,
		EmptyTitle:         "No matching topology nodes",
		EmptyHint:          "Adjust your scope filter or search query to inspect nodes.",
	}
}

// Render mounts the interactive GPU Topology Studio (toolbar, infinite dot-grid canvas with
// pan/zoom/Bezier routing/draggable cards, floating legend & zoom bar, and right-side Inspector).
func Render(sourceGraph Graph, st *State, cfg Config) {
	if st == nil {
		st = NewState()
	}
	if cfg.Title == "" {
		cfg.Title = "Topology Studio"
	}

	ui.Column().Style(
		s.Width(s.Fill), s.Height(s.Fill),
		s.Background(s.Palette.Background),
		s.Padding(10), s.Gap(8), s.Overflow(s.Clip),
	).Children(func() {
		if cfg.ShowToolbar {
			renderToolbar(sourceGraph, st, cfg)
		}

		ui.Dynamic(func() {
			_ = st.Revision.Get()
			scope := st.FocusScope.Get()
			query := st.SearchQuery.Get()
			selectedID := st.SelectedNodeID.Get()

			graph := FilterGraph(sourceGraph, scope, query, cfg.RootNodeID, cfg.Layout)

			var selectedNode *Node
			for i := range graph.Nodes {
				if graph.Nodes[i].ID == selectedID {
					selectedNode = &graph.Nodes[i]
					break
				}
			}

			ui.Row().Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0), s.Gap(10)).Children(func() {
				renderInfiniteCanvas(graph, st, cfg, selectedID)
				if cfg.ShowInspector && selectedNode != nil {
					renderInspector(graph, st, cfg, *selectedNode)
				}
			})
		})
	})
}

func renderToolbar(sourceGraph Graph, st *State, cfg Config) {
	ui.Row().Style(
		s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Wrap(true),
		s.Padding(8, 10), s.Radius(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Dynamic(func() {
			_ = st.Revision.Get()
			scope := st.FocusScope.Get()
			query := st.SearchQuery.Get()
			graph := FilterGraph(sourceGraph, scope, query, cfg.RootNodeID, cfg.Layout)

			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
				ui.Icon(icons.Relay).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent), s.Shrink(0))
				ui.Text(cfg.Title).Style(s.FontSize(13), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				ui.Text(fmt.Sprintf("%d nodes · %d edges", len(graph.Nodes), len(graph.Edges))).
					Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))

				for _, sc := range cfg.Scopes {
					scCopy := sc
					active := scope == scCopy.Key
					label := fmt.Sprintf("%s (%d)", scCopy.Label, graph.Counts[scCopy.Key])
					components.ChipButton(label, scCopy.Label, active, func() {
						st.FocusScope.Set(scCopy.Key)
						st.Bump()
					})
				}
			})
		})

		ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
			ui.Box().Style(s.Width(190)).Children(func() {
				components.SearchInput(st.SearchQuery, components.SearchInputOptions{
					Placeholder: func() string { return "Filter nodes..." },
				})
			})
			components.SecondaryButtonSM("Reset", func() {
				graph := FilterGraph(sourceGraph, st.FocusScope.Peek(), st.SearchQuery.Peek(), cfg.RootNodeID, cfg.Layout)
				st.ResetLayout(graph)
			})
			if cfg.OnRefresh != nil {
				components.SecondaryButtonSM("Refresh", func() {
					cfg.OnRefresh()
					st.Bump()
				})
			}
		})
	})
}

func renderInfiniteCanvas(graph Graph, st *State, cfg Config, selectedID string) {
	if len(graph.Nodes) == 0 {
		ui.Box().Style(
			s.Grow(1), s.Height(s.Fill), s.MinWidth(0),
			s.Background(s.Palette.Background),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Radius(8), s.Align(s.Center), s.Justify(s.Center),
		).Children(func() {
			components.RenderEmptyState(icons.Relay, cfg.EmptyTitle, cfg.EmptyHint, nil)
		})
		return
	}

	var panDragging bool
	var panStartX, panStartY float32
	var panOrigX, panOrigY float32
	var panMoved bool

	ui.Box().OnScroll(func(se ui.ScrollEvent) bool {
		if (se.Mods&ui.Ctrl != 0 || se.Mods&ui.Cmd != 0) && se.DY != 0 {
			step := 8
			if se.DY > 0 {
				step = -8
			}
			ax, ay := se.X, se.Y
			if ax <= 0 && ay <= 0 {
				ax = max(float32(320), st.viewportW*0.5)
				ay = max(float32(220), st.viewportH*0.5)
			}
			st.ZoomAt(step, ax, ay)
			return true
		}
		if se.DX != 0 || se.DY != 0 {
			dx, dy := se.DX, se.DY
			if se.Mods&ui.Shift != 0 && dx == 0 {
				dx, dy = dy, 0
			}
			st.userPannedOrZoomed = true
			st.PanX.Set(st.PanX.Peek() - dx)
			st.PanY.Set(st.PanY.Peek() - dy)
			return true
		}
		return false
	}).Style(
		s.Grow(1), s.Height(s.Fill), s.MinWidth(0), s.MinHeight(0),
		s.Position(s.Relative),
		s.Background(s.Palette.Background),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(8), s.Overflow(s.Clip),
	).Children(func() {
		// Layer 1: Infinite dot-grid + Bezier edges + blank-canvas drag-to-pan surface
		ui.Box().OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 || ev.Button == 2 {
					panDragging = true
					panMoved = false
					panStartX = ev.Window.X
					panStartY = ev.Window.Y
					panOrigX = st.PanX.Peek()
					panOrigY = st.PanY.Peek()
				}
			case ui.PointerMove:
				if panDragging {
					dx := ev.Window.X - panStartX
					dy := ev.Window.Y - panStartY
					if math.Abs(float64(dx)) > 3 || math.Abs(float64(dy)) > 3 {
						panMoved = true
						st.userPannedOrZoomed = true
					}
					st.PanX.Set(panOrigX + dx)
					st.PanY.Set(panOrigY + dy)
				}
			case ui.PointerRelease, ui.PointerCancel:
				if panDragging && !panMoved && ev.Kind == ui.PointerRelease && ev.Button == 0 {
					st.SelectedNodeID.Set("")
				}
				panDragging = false
			}
		}).Style(
			s.Position(s.Absolute), s.Left(0), s.Top(0), s.Width(s.Fill), s.Height(s.Fill),
			s.Cursor(s.CursorGrab),
		).Draw(func(p *ui.Painter, r ui.Rect) {
			st.SetViewport(r.W, r.H)
			scale := float32(st.ZoomPercent.Get()) / 100.0
			panX := st.PanX.Get()
			panY := st.PanY.Get()
			offs := st.NodeOffsets.Get()

			paintDotGrid(p, r, scale, panX, panY)
			paintEdges(p, r, graph, offs, scale, panX, panY, selectedID)
		})

		// Layer 2: Positioned column headers & draggable node cards
		ui.Dynamic(func() {
			scale := float32(st.ZoomPercent.Get()) / 100.0
			panX := st.PanX.Get()
			panY := st.PanY.Get()
			offs := st.NodeOffsets.Get()
			layoutOpts := cfg.Layout
			if layoutOpts.ColumnWidth <= 0 {
				layoutOpts = DefaultLayoutOptions()
			}

			for ci, title := range cfg.ColumnTitles {
				if title == "" {
					continue
				}
				hx := panX + (layoutOpts.PadX+float32(ci)*(layoutOpts.ColumnWidth+layoutOpts.ColumnGap))*scale
				hy := panY + 12*scale
				ui.Text(title).Style(
					s.Position(s.Absolute),
					s.Left(hx), s.Top(hy),
					s.Width(layoutOpts.ColumnWidth*scale),
					s.FontSize(max(float32(8), 10.5*scale)),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Accent),
					s.SingleLine(true),
				)
			}

			for _, n := range graph.Nodes {
				node := n
				off := offs[node.ID]
				renderNodeCard(node, off, scale, panX, panY, node.ID == selectedID, st, cfg)
			}
		})

		// Layer 3: Floating legend & zoom controls
		if cfg.ShowFloatingLegend {
			renderFloatingLegend()
		}
		if cfg.ShowFloatingZoom {
			renderFloatingZoom(graph, st)
		}
	})
}

func paintDotGrid(p *ui.Painter, r ui.Rect, scale, panX, panY float32) {
	step := max(float32(14), 26*scale)
	gridDot := s.RGBA(128, 134, 156, 0.22)
	offX := float32(math.Mod(float64(panX), float64(step)))
	if offX < 0 {
		offX += step
	}
	offY := float32(math.Mod(float64(panY), float64(step)))
	if offY < 0 {
		offY += step
	}
	for gx := r.X + offX; gx < r.X+r.W; gx += step {
		for gy := r.Y + offY; gy < r.Y+r.H; gy += step {
			p.Fill(ui.Rect{X: gx, Y: gy, W: 1.5, H: 1.5}, gridDot, 1)
		}
	}
}

func paintEdges(p *ui.Painter, r ui.Rect, graph Graph, offs map[string]Point, scale, panX, panY float32, selectedID string) {
	nodeByID := make(map[string]Node, len(graph.Nodes))
	for _, n := range graph.Nodes {
		off := offs[n.ID]
		n.X += off.DX
		n.Y += off.DY
		nodeByID[n.ID] = n
	}

	outSlots := make(map[string][]int)
	inSlots := make(map[string][]int)
	for idx, e := range graph.Edges {
		fn, ok1 := nodeByID[e.FromID]
		tn, ok2 := nodeByID[e.ToID]
		if !ok1 || !ok2 {
			continue
		}
		if absF32(fn.X-tn.X) >= 10 {
			outSlots[e.FromID] = append(outSlots[e.FromID], idx)
			inSlots[e.ToID] = append(inSlots[e.ToID], idx)
		}
	}
	for k := range outSlots {
		sl := outSlots[k]
		sort.Slice(sl, func(i, j int) bool {
			return nodeByID[graph.Edges[sl[i]].ToID].Y < nodeByID[graph.Edges[sl[j]].ToID].Y
		})
	}
	for k := range inSlots {
		sl := inSlots[k]
		sort.Slice(sl, func(i, j int) bool {
			return nodeByID[graph.Edges[sl[i]].FromID].Y < nodeByID[graph.Edges[sl[j]].FromID].Y
		})
	}

	portYFrac := func(slots []int, edgeIdx int) float32 {
		n := len(slots)
		if n <= 1 {
			return 0.5
		}
		for pos, id := range slots {
			if id == edgeIdx {
				return 0.26 + 0.48*float32(pos)/float32(n-1)
			}
		}
		return 0.5
	}
	drawArrow := func(tipX, tipY, dirX, dirY float32, col s.Color) {
		ah := float32(4.6) * scale
		aw := float32(7.0) * scale
		px, py := -dirY, dirX
		baseX := tipX - dirX*aw
		baseY := tipY - dirY*aw
		var arrow ui.Path
		arrow.MoveTo(tipX, tipY)
		arrow.LineTo(baseX+px*ah, baseY+py*ah)
		arrow.LineTo(baseX-px*ah, baseY-py*ah)
		arrow.Close()
		p.FillPath(&arrow, col)
	}
	drawPortDot := func(px, py float32, col s.Color) {
		d := float32(5.0) * scale
		p.Fill(ui.Rect{X: px - d*0.5, Y: py - d*0.5, W: d, H: d}, col, d*0.5)
	}

	for idx, e := range graph.Edges {
		fromN, ok1 := nodeByID[e.FromID]
		toN, ok2 := nodeByID[e.ToID]
		if !ok1 || !ok2 {
			continue
		}
		incident := selectedID != "" && (e.FromID == selectedID || e.ToID == selectedID)
		edgeColor := s.RGBA(148, 156, 184, 0.72)
		width := float32(1.5)
		if e.Active {
			edgeColor = s.Hex("#a6e3a1")
			width = 2.1
		}
		if selectedID != "" {
			if incident {
				width = 2.4
				if !e.Active {
					edgeColor = s.Palette.Accent
				}
			} else {
				edgeColor = edgeColor.Alpha(0.26)
			}
		}

		var path ui.Path
		if absF32(fromN.X-toN.X) < 10 {
			downward := toN.Y >= fromN.Y
			xMid := r.X + panX + (fromN.X+fromN.W*0.5)*scale
			var y1, y2 float32
			if downward {
				y1 = r.Y + panY + (fromN.Y+fromN.H)*scale
				y2 = r.Y + panY + toN.Y*scale
			} else {
				y1 = r.Y + panY + fromN.Y*scale
				y2 = r.Y + panY + (toN.Y+toN.H)*scale
			}
			blocked := false
			minY, maxY := min(fromN.Y, toN.Y), max(fromN.Y, toN.Y)
			for _, other := range nodeByID {
				if other.ID == fromN.ID || other.ID == toN.ID {
					continue
				}
				if absF32(other.X-fromN.X) < 10 && other.Y > minY && other.Y < maxY {
					blocked = true
					break
				}
			}
			if !blocked {
				path.MoveTo(xMid, y1)
				path.LineTo(xMid, y2)
				if !e.Active {
					path.Dash(0, 5*scale, 3.5*scale)
				}
				p.StrokePath(&path, width, edgeColor)
				drawPortDot(xMid, y1, edgeColor)
				if downward {
					drawArrow(xMid, y2, 0, 1, edgeColor)
				} else {
					drawArrow(xMid, y2, 0, -1, edgeColor)
				}
			} else {
				xEdge := r.X + panX + (fromN.X+fromN.W)*scale
				xArc := xEdge + 26*scale
				srcY := r.Y + panY + (fromN.Y+fromN.H*0.5)*scale
				dstY := r.Y + panY + (toN.Y+toN.H*0.5)*scale
				path.MoveTo(xEdge, srcY)
				path.CubeTo(xArc, srcY, xArc, dstY, xEdge, dstY)
				if !e.Active {
					path.Dash(0, 6*scale, 4*scale)
				}
				p.StrokePath(&path, width, edgeColor)
				drawPortDot(xEdge, srcY, edgeColor)
				drawArrow(xEdge, dstY, -1, 0, edgeColor)
			}
		} else if toN.X >= fromN.X {
			x1 := r.X + panX + (fromN.X+fromN.W)*scale
			y1 := r.Y + panY + (fromN.Y+fromN.H*portYFrac(outSlots[e.FromID], idx))*scale
			x2 := r.X + panX + toN.X*scale
			y2 := r.Y + panY + (toN.Y+toN.H*portYFrac(inSlots[e.ToID], idx))*scale
			dx := clampF32((x2-x1)*0.45, 32*scale, 140*scale)
			path.MoveTo(x1, y1)
			path.CubeTo(x1+dx, y1, x2-dx, y2, x2, y2)
			if !e.Active {
				path.Dash(0, 6*scale, 4*scale)
			}
			p.StrokePath(&path, width, edgeColor)
			drawPortDot(x1, y1, edgeColor)
			drawArrow(x2, y2, 1, 0, edgeColor)
		} else {
			x1 := r.X + panX + fromN.X*scale
			y1 := r.Y + panY + (fromN.Y+fromN.H*0.5)*scale
			x2 := r.X + panX + (toN.X+toN.W)*scale
			y2 := r.Y + panY + (toN.Y+toN.H*0.5)*scale
			dx := max(float32(28)*scale, (x1-x2)*0.45)
			path.MoveTo(x1, y1)
			path.CubeTo(x1-dx, y1, x2+dx, y2, x2, y2)
			if !e.Active {
				path.Dash(0, 6*scale, 4*scale)
			}
			p.StrokePath(&path, width, edgeColor)
			drawPortDot(x1, y1, edgeColor)
			drawArrow(x2, y2, -1, 0, edgeColor)
		}
	}
}

func renderNodeCard(node Node, off Point, scale, panX, panY float32, isSel bool, st *State, cfg Config) {
	borderCol := s.Palette.Border
	if isSel {
		borderCol = s.Palette.Accent
	} else if node.Status == StatusOnline {
		borderCol = StatusColor(StatusOnline)
	}
	dotCol := StatusColor(node.Status)

	var dragging bool
	var dragStartX, dragStartY float32
	var origDX, origDY float32
	var moved bool

	card := ui.Column().Style(
		s.Position(s.Absolute),
		s.Left(panX+(node.X+off.DX)*scale),
		s.Top(panY+(node.Y+off.DY)*scale),
		s.Width(node.W*scale),
		s.Height(node.H*scale),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1.3), s.BorderColor(borderCol),
		s.Radius(8*scale),
		s.Padding(6*scale, 9*scale),
		s.Gap(2*scale),
		s.Overflow(s.Clip),
		s.Cursor(s.CursorPointer),
	)

	if cfg.DraggableNodes {
		card.OnPointer(func(ev ui.PointerEvent) {
			switch ev.Kind {
			case ui.PointerPress:
				if ev.Button == 0 {
					dragging = true
					moved = false
					dragStartX = ev.Window.X
					dragStartY = ev.Window.Y
					cur := st.NodeOffsets.Peek()[node.ID]
					origDX, origDY = cur.DX, cur.DY
				}
			case ui.PointerMove:
				if dragging && scale > 0 {
					dx := (ev.Window.X - dragStartX) / scale
					dy := (ev.Window.Y - dragStartY) / scale
					if absF32(dx) > 2 || absF32(dy) > 2 {
						moved = true
					}
					next := make(map[string]Point, len(st.NodeOffsets.Peek())+1)
					for k, v := range st.NodeOffsets.Peek() {
						next[k] = v
					}
					next[node.ID] = Point{DX: origDX + dx, DY: origDY + dy}
					st.NodeOffsets.Set(next)
				}
			case ui.PointerRelease, ui.PointerCancel:
				if dragging && !moved && ev.Kind == ui.PointerRelease && ev.Button == 0 {
					st.SelectedNodeID.Set(node.ID)
					if cfg.OnNodeClick != nil {
						cfg.OnNodeClick(node)
					}
				}
				dragging = false
			}
		})
	} else {
		card.OnClick(func() {
			st.SelectedNodeID.Set(node.ID)
			if cfg.OnNodeClick != nil {
				cfg.OnNodeClick(node)
			}
		})
	}

	card.Children(func() {
		ui.Row().Style(s.Align(s.Center), s.Gap(5*scale), s.Width(s.Fill)).Children(func() {
			ui.Box().Style(s.Width(7*scale), s.Height(7*scale), s.Radius(4*scale), s.Background(dotCol), s.Shrink(0))
			ui.Text(node.Title).Style(
				s.FontSize(max(float32(8), 11*scale)), s.FontWeight(s.Semibold),
				s.TextColor(s.Palette.Text),
				s.SingleLine(true), s.Grow(1), s.MinWidth(0),
			)
			if node.Badge != "" {
				ui.Text(node.Badge).Style(
					s.FontSize(max(float32(7), 9*scale)),
					s.TextColor(s.Hex("#11111b")),
					s.Background(dotCol),
					s.Radius(4*scale),
					s.Padding(1*scale, 4*scale),
					s.Shrink(0),
				)
			}
		})
		if node.Address != "" {
			ui.Text(node.Address).Style(
				s.FontSize(max(float32(7.5), 9.5*scale)),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			)
		}
		if node.LatencyText != "" || node.ScopeLabel != "" {
			meta := node.ScopeLabel
			if node.LatencyText != "" {
				if meta != "" {
					meta += " · "
				}
				meta += node.LatencyText
			}
			ui.Text(meta).Style(
				s.FontSize(max(float32(7.5), 9*scale)),
				s.TextColor(s.Palette.TextMuted),
				s.SingleLine(true),
			)
		}
	})
}

func renderFloatingLegend() {
	item := func(label string, col s.Color) {
		ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
			ui.Box().Style(s.Width(7), s.Height(7), s.Radius(4), s.Background(col), s.Shrink(0))
			ui.Text(label).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
		})
	}
	ui.Row().Style(
		s.Position(s.Absolute), s.Left(12), s.Bottom(12),
		s.Padding(5, 9), s.Gap(10), s.Align(s.Center), s.Radius(6),
		s.Background(s.Palette.Surface.Alpha(0.92)),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		item("Online", StatusColor(StatusOnline))
		item("Idle", StatusColor(StatusIdle))
		item("Error", StatusColor(StatusError))
		item("Saved", StatusColor(StatusSaved))
	})
}

func renderFloatingZoom(graph Graph, st *State) {
	ui.Row().Style(
		s.Position(s.Absolute), s.Right(12), s.Bottom(12),
		s.Padding(4, 6), s.Gap(4), s.Align(s.Center), s.Radius(6),
		s.Background(s.Palette.Surface.Alpha(0.92)),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		components.SecondaryButtonSM("-", func() {
			st.ZoomAt(-15, max(float32(320), st.viewportW*0.5), max(float32(220), st.viewportH*0.5))
		})
		ui.Dynamic(func() {
			ui.Text(fmt.Sprintf("%d%%", st.ZoomPercent.Get())).Style(
				s.FontSize(10.5), s.TextColor(s.Palette.Text), s.Width(38), s.SingleLine(true),
			)
		})
		components.SecondaryButtonSM("+", func() {
			st.ZoomAt(15, max(float32(320), st.viewportW*0.5), max(float32(220), st.viewportH*0.5))
		})
		components.SecondaryButtonSM("Fit", func() {
			st.FitToGraph(graph, st.SelectedNodeID.Peek() != "")
		})
	})
}

func renderInspector(graph Graph, st *State, cfg Config, node Node) {
	ui.Column().Style(
		s.Width(268), s.Height(s.Fill), s.Shrink(0),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		s.Radius(8), s.Padding(12), s.Gap(8), s.Overflow(s.Scroll),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Grow(1), s.MinWidth(0)).Children(func() {
				ui.Box().Style(s.Width(8), s.Height(8), s.Radius(4), s.Background(StatusColor(node.Status)), s.Shrink(0))
				ui.Text(node.Title).Style(s.FontSize(12.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
			})
			components.GhostIconButton(icons.Close, "Close Inspector", false, func() {
				st.SelectedNodeID.Set("")
			})
		})

		if node.Subtitle != "" {
			ui.Text(node.Subtitle).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
		}

		kv := func(k, v string) {
			if v == "" {
				return
			}
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Text(k).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
				ui.Text(v).Style(s.FontSize(10.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
			})
		}
		kv("Status", string(node.Status))
		kv("Domain", node.Domain)
		kv("Address", node.Address)
		kv("Latency", node.LatencyText)
		kv("Traffic", node.TrafficText)

		if len(node.Metadata) > 0 {
			keys := make([]string, 0, len(node.Metadata))
			for k := range node.Metadata {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				kv(k, node.Metadata[k])
			}
		}

		// Connected neighbor links
		var neighbors []string
		seen := map[string]bool{}
		for _, e := range graph.Edges {
			if e.FromID == node.ID && !seen[e.ToID] {
				seen[e.ToID] = true
				neighbors = append(neighbors, e.ToID)
			} else if e.ToID == node.ID && !seen[e.FromID] {
				seen[e.FromID] = true
				neighbors = append(neighbors, e.FromID)
			}
		}
		if len(neighbors) > 0 {
			ui.Text("Connected Nodes").Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent), s.Padding(4, 0, 0, 0))
			for _, nid := range neighbors {
				targetID := nid
				title := targetID
				for _, gn := range graph.Nodes {
					if gn.ID == targetID {
						title = gn.Title
						break
					}
				}
				components.ChipButton(title, targetID, false, func() {
					st.SelectedNodeID.Set(targetID)
				})
			}
		}

		if cfg.RenderInspectorExtra != nil {
			cfg.RenderInspectorExtra(node)
		}
	})
}

func clampF32(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
