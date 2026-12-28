// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"fmt"
	"html"
	"math"
	"sort"
	"strings"
)

// ExportSVG renders tree (including any live transient drag offsets in offs) into a
// standalone, standards-compliant vector SVG document suitable for saving to `.svg`,
// embedding in documentation, or copying to clipboard.
func ExportSVG(tree LayoutGraph, offs map[string]Point, dark bool) string {
	bgHex := "#f8fafc"
	cardHex := "#ffffff"
	textHex := "#0f172a"
	mutedHex := "#64748b"
	borderHex := "#cbd5e1"
	if dark {
		bgHex = "#0f111a"
		cardHex = "#181b28"
		textHex = "#e2e8f0"
		mutedHex = "#94a3b8"
		borderHex = "#2e344e"
	}

	w := tree.CanvasW
	h := tree.CanvasH
	if w < 320 {
		w = 320
	}
	if h < 220 {
		h = 220
	}

	nodeByID := make(map[string]*LayoutNode, len(tree.Nodes))
	for _, n := range tree.Nodes {
		if n == nil {
			continue
		}
		nodeByID[n.ID] = n
		o := offs[n.ID]
		if rx := n.X + o.DX + n.W + 48; rx > w {
			w = rx
		}
		if by := n.Y + o.DY + n.H + 48; by > h {
			h = by
		}
	}

	outSlots := map[string][]int{}
	inSlots := map[string][]int{}
	for idx, e := range tree.Edges {
		outSlots[e.FromID] = append(outSlots[e.FromID], idx)
		inSlots[e.ToID] = append(inSlots[e.ToID], idx)
	}
	nodePerp := func(id string) float32 {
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
		sort.SliceStable(slots, func(a, b int) bool {
			return nodePerp(tree.Edges[slots[a]].ToID) < nodePerp(tree.Edges[slots[b]].ToID)
		})
	}
	for _, slots := range inSlots {
		sort.SliceStable(slots, func(a, b int) bool {
			return nodePerp(tree.Edges[slots[a]].FromID) < nodePerp(tree.Edges[slots[b]].FromID)
		})
	}
	slotFrac := func(slots []int, edgeIdx int) float32 {
		if len(slots) <= 1 {
			return 0.5
		}
		pos := 0
		for i, v := range slots {
			if v == edgeIdx {
				pos = i
				break
			}
		}
		return 0.20 + 0.60*float32(pos)/float32(len(slots)-1)
	}

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" font-family="Inter, -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif">`+"\n", w, h, w, h)
	fmt.Fprintf(&b, `  <rect width="100%%" height="100%%" fill="%s" rx="10"/>`+"\n", bgHex)

	// Layer 1: Group frames
	for _, n := range tree.Nodes {
		if n != nil && n.Variant == VariantGroup {
			writeSVGNode(&b, n, offs[n.ID], tree.Direction, cardHex, textHex, mutedHex, borderHex)
		}
	}

	// Layer 2: Directed edges & protocol pills
	for idx, e := range tree.Edges {
		fn := nodeByID[e.FromID]
		tn := nodeByID[e.ToID]
		if fn == nil || tn == nil {
			continue
		}
		fo := offs[fn.ID]
		to := offs[tn.ID]
		srcSide, dstSide := resolveEdgeSides(e, tree.Direction)
		x1, y1, onJunc := sourcePortAnchor(fn, fo, srcSide, slotFrac(outSlots[e.FromID], idx), 1.0, 0, 0, tree.Direction)
		x2, y2 := portAnchor(tn, to, dstSide, slotFrac(inSlots[e.ToID], idx), 1.0, 0, 0)
		col := ToneHex(e.Accent)
		pathD := svgEdgePathD(e.Type, x1, y1, srcSide, x2, y2, dstSide)
		dashAttr := ""
		if e.Dashed || e.Animated {
			dashAttr = ` stroke-dasharray="6 4"`
		}
		fmt.Fprintf(&b, `  <path d="%s" fill="none" stroke="%s" stroke-width="1.8"%s/>`+"\n", pathD, col, dashAttr)
		if !onJunc {
			fmt.Fprintf(&b, `  <circle cx="%.1f" cy="%.1f" r="2.5" fill="%s"/>`+"\n", x1, y1, col)
		}
		fmt.Fprintf(&b, `  <polygon points="%s" fill="%s"/>`+"\n", svgArrowPoints(x2, y2, dstSide), col)

		if lbl := strings.TrimSpace(e.Label); lbl != "" {
			mx, my := evalEdgeMidpoint(e.Type, x1, y1, srcSide, x2, y2, dstSide, 1.0)
			pw := float32(len([]rune(lbl)))*6.2 + 14
			if pw < 48 {
				pw = 48
			}
			ph := float32(18)
			fmt.Fprintf(&b, `  <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="4" fill="%s" stroke="%s" stroke-width="1"/>`+"\n",
				mx-pw*0.5, my-ph*0.5, pw, ph, cardHex, col)
			fmt.Fprintf(&b, `  <text x="%.1f" y="%.1f" fill="%s" font-family="ui-monospace, SFMono-Regular, Menlo, monospace" font-size="9.5" font-weight="600" text-anchor="middle" dominant-baseline="central">%s</text>`+"\n",
				mx, my, col, html.EscapeString(lbl))
		}
	}

	// Layer 3: Regular node cards
	for _, n := range tree.Nodes {
		if n != nil && n.Variant != VariantGroup {
			writeSVGNode(&b, n, offs[n.ID], tree.Direction, cardHex, textHex, mutedHex, borderHex)
		}
	}

	b.WriteString("</svg>\n")
	return b.String()
}

// ExportSVG renders the State's active filtered layout (including live transient offsets) to SVG.
func (st *State) ExportSVG(dark bool) string {
	if st == nil {
		return ""
	}
	g := st.Graph.Peek()
	if g == nil {
		return ""
	}
	tree := BuildLayout(*g, st.FilterOptions())
	return ExportSVG(tree, st.NodeOffsets.Peek(), dark)
}

// ToneHex returns the canonical `#RRGGBB` hex string for tone.
func ToneHex(tone AccentTone) string {
	switch tone {
	case ToneBlue:
		return "#3b82f6"
	case ToneCyan:
		return "#22d3ee"
	case ToneViolet:
		return "#a78bfa"
	case ToneAmber:
		return "#fbbf24"
	case ToneEmerald:
		return "#34d399"
	case ToneRose:
		return "#f43f5e"
	default:
		return "#94a3b8"
	}
}

func writeSVGNode(b *strings.Builder, n *LayoutNode, off Point, dir LayoutDirection, cardHex, textHex, mutedHex, _ string) {
	x := n.X + off.DX
	y := n.Y + off.DY
	accent := ToneHex(n.Accent)
	rx := float32(10)
	dash := ""
	fillOp := ""
	fillHex := cardHex
	if n.Variant == VariantDashed {
		rx = 20
		dash = ` stroke-dasharray="5 3"`
	} else if n.Variant == VariantGroup {
		rx = 12
		dash = ` stroke-dasharray="6 4"`
		fillHex = accent
		fillOp = ` fill-opacity="0.07"`
	}
	fmt.Fprintf(b, `  <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="%.0f" fill="%s"%s stroke="%s" stroke-width="1.4"%s/>`+"\n",
		x, y, n.W, n.H, rx, fillHex, fillOp, accent, dash)

	if n.Variant == VariantStripe {
		fmt.Fprintf(b, `  <rect x="%.1f" y="%.1f" width="3.5" height="%.1f" rx="2" fill="%s"/>`+"\n",
			x+1, y+6, maxF(8, n.H-12), accent)
	}

	tx := x + 13
	anchor := "start"
	if n.Variant == VariantRoot || n.Variant == VariantDashed {
		tx = x + n.W*0.5
		anchor = "middle"
	}
	titleCol := textHex
	if n.Variant == VariantDashed || n.Variant == VariantGroup {
		titleCol = accent
	}
	ty := y + 20
	if n.Variant == VariantGroup {
		ty = y + 18
	} else if n.Subtitle == "" && n.MetaLine == "" {
		ty = y + n.H*0.5 + 4
	}
	fmt.Fprintf(b, `  <text x="%.1f" y="%.1f" fill="%s" font-size="12" font-weight="600" text-anchor="%s">%s</text>`+"\n",
		tx, ty, titleCol, anchor, html.EscapeString(n.Title))
	if n.Subtitle != "" {
		subCol := mutedHex
		if n.Variant == VariantRoot {
			subCol = accent
		}
		fmt.Fprintf(b, `  <text x="%.1f" y="%.1f" fill="%s" font-size="10" text-anchor="%s">%s</text>`+"\n",
			tx, ty+15, subCol, anchor, html.EscapeString(n.Subtitle))
	}
	if n.MetaLine != "" {
		fmt.Fprintf(b, `  <text x="%.1f" y="%.1f" fill="%s" font-size="9.2" text-anchor="%s">%s</text>`+"\n",
			tx, ty+29, mutedHex, anchor, html.EscapeString(n.MetaLine))
	}
	if n.Collapsible && n.Variant != VariantGroup {
		cx := x + n.W
		cy := y + n.H*0.5
		if dir == LayoutTB {
			cx = x + n.W*0.5
			cy = y + n.H
		}
		if n.Collapsed {
			lbl := "+"
			bw := float32(18)
			if n.HiddenChildren > 0 {
				lbl = fmt.Sprintf("+%d", n.HiddenChildren)
				bw = 25
			}
			fmt.Fprintf(b, `  <rect x="%.1f" y="%.1f" width="%.1f" height="18" rx="9" fill="%s" stroke="%s" stroke-width="1.5"/>`+"\n",
				cx-bw*0.5, cy-9, bw, accent, cardHex)
			fmt.Fprintf(b, `  <text x="%.1f" y="%.1f" fill="#ffffff" font-size="9.5" font-weight="700" text-anchor="middle" dominant-baseline="central">%s</text>`+"\n",
				cx, cy, lbl)
		} else {
			r := collapseJunctionRadius(1.0)
			fmt.Fprintf(b, `  <circle cx="%.1f" cy="%.1f" r="%.1f" fill="%s" stroke="%s" stroke-width="1.4"/>`+"\n",
				cx, cy, r, cardHex, accent)
			fmt.Fprintf(b, `  <rect x="%.1f" y="%.1f" width="7.2" height="1.6" rx="0.8" fill="%s"/>`+"\n",
				cx-3.6, cy-0.8, accent)
		}
	}
}

func svgEdgePathD(et EdgeType, x1, y1 float32, srcSide PortSide, x2, y2 float32, dstSide PortSide) string {
	switch et {
	case EdgeStraight:
		return fmt.Sprintf("M %.1f %.1f L %.1f %.1f", x1, y1, x2, y2)
	case EdgeStep, EdgeSmoothStep:
		if srcSide == PortBottom || srcSide == PortTop {
			midY := (y1 + y2) * 0.5
			return fmt.Sprintf("M %.1f %.1f L %.1f %.1f L %.1f %.1f L %.1f %.1f", x1, y1, x1, midY, x2, midY, x2, y2)
		}
		midX := (x1 + x2) * 0.5
		return fmt.Sprintf("M %.1f %.1f L %.1f %.1f L %.1f %.1f L %.1f %.1f", x1, y1, midX, y1, midX, y2, x2, y2)
	default:
		if srcSide == PortRight && dstSide == PortLeft {
			dx := float32(math.Abs(float64(x2 - x1)))
			c := maxF(38, dx*0.46)
			return fmt.Sprintf("M %.1f %.1f C %.1f %.1f, %.1f %.1f, %.1f %.1f", x1, y1, x1+c, y1, x2-c, y2, x2, y2)
		}
		nx1, ny1 := portNormal(srcSide)
		nx2, ny2 := portNormal(dstSide)
		dist := float32(math.Hypot(float64(x2-x1), float64(y2-y1)))
		c := maxF(34, dist*0.42)
		return fmt.Sprintf("M %.1f %.1f C %.1f %.1f, %.1f %.1f, %.1f %.1f",
			x1, y1, x1+nx1*c, y1+ny1*c, x2+nx2*c, y2+ny2*c, x2, y2)
	}
}

func svgArrowPoints(x2, y2 float32, dstSide PortSide) string {
	const aw, ah float32 = 6.5, 4.0
	switch dstSide {
	case PortRight:
		return fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f", x2, y2, x2+aw, y2-ah, x2+aw, y2+ah)
	case PortTop:
		return fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f", x2, y2, x2-ah, y2-aw, x2+ah, y2-aw)
	case PortBottom:
		return fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f", x2, y2, x2-ah, y2+aw, x2+ah, y2+aw)
	default:
		return fmt.Sprintf("%.1f,%.1f %.1f,%.1f %.1f,%.1f", x2, y2, x2-aw, y2-ah, x2-aw, y2+ah)
	}
}
