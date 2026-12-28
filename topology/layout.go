// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"fmt"
	"sort"
	"strings"
)

// BuildLayout filters graph according to opts and computes a collision-free
// layered Sugiyama + hierarchical tree layout (LayoutLR or LayoutTB).
// Both ParentID links and directed Edges contribute to rank layering, crossing
// minimization, and subtree collapse, while any node carrying an explicit
// freeform Position preserves its user-placed coordinates.
func BuildLayout(graph Graph, opts FilterOptions) LayoutGraph {
	dir := opts.Direction
	if dir != LayoutTB {
		dir = LayoutLR
	}
	out := LayoutGraph{
		Direction:      dir,
		CategoryCounts: map[string]int{},
		TotalNodes:     len(graph.Nodes),
		TotalEdges:     len(graph.Edges),
	}
	if len(graph.Nodes) == 0 {
		return out
	}

	nodeMap := make(map[string]Node, len(graph.Nodes))
	nodeOrder := make(map[string]int, len(graph.Nodes))
	for i, n := range graph.Nodes {
		nodeMap[n.ID] = n
		nodeOrder[n.ID] = i
	}

	// Build unified directed adjacency from both ParentID and explicit Edges.
	outRaw := make(map[string][]string, len(graph.Nodes))
	inRaw := make(map[string][]string, len(graph.Nodes))
	seenLink := make(map[string]bool, len(graph.Nodes)+len(graph.Edges))
	addDirLink := func(fromID, toID string) {
		if fromID == "" || toID == "" || fromID == toID {
			return
		}
		if _, ok1 := nodeMap[fromID]; !ok1 {
			return
		}
		if _, ok2 := nodeMap[toID]; !ok2 {
			return
		}
		key := fromID + "->" + toID
		if seenLink[key] {
			return
		}
		seenLink[key] = true
		outRaw[fromID] = append(outRaw[fromID], toID)
		inRaw[toID] = append(inRaw[toID], fromID)
	}

	for _, n := range graph.Nodes {
		if n.ParentID != "" {
			addDirLink(n.ParentID, n.ID)
		}
	}
	for _, e := range graph.Edges {
		addDirLink(e.FromID, e.ToID)
	}

	// Cycle-safe DAG projection via 3-color DFS starting from 0-indegree roots.
	var roots []string
	for _, n := range graph.Nodes {
		if len(inRaw[n.ID]) == 0 {
			roots = append(roots, n.ID)
		}
	}
	if len(roots) == 0 {
		roots = append(roots, graph.Nodes[0].ID)
	}

	color := make(map[string]uint8, len(graph.Nodes))
	backEdge := make(map[string]bool)
	var dfsCycle func(u string)
	dfsCycle = func(u string) {
		color[u] = 1
		for _, v := range outRaw[u] {
			switch color[v] {
			case 0:
				dfsCycle(v)
			case 1:
				backEdge[u+"->"+v] = true
			}
		}
		color[u] = 2
	}
	for _, rID := range roots {
		if color[rID] == 0 {
			dfsCycle(rID)
		}
	}
	for _, n := range graph.Nodes {
		if color[n.ID] == 0 {
			roots = append(roots, n.ID)
			dfsCycle(n.ID)
		}
	}

	outDAG := make(map[string][]string, len(graph.Nodes))
	inDAG := make(map[string][]string, len(graph.Nodes))
	for _, n := range graph.Nodes {
		u := n.ID
		for _, v := range outRaw[u] {
			if !backEdge[u+"->"+v] {
				outDAG[u] = append(outDAG[u], v)
				inDAG[v] = append(inDAG[v], u)
			}
		}
	}

	// Count category occurrences across categorized nodes for toolbar chips.
	out.CategoryCounts["all"] = 0
	for _, n := range graph.Nodes {
		if len(n.Categories) == 0 {
			continue
		}
		out.CategoryCounts["all"]++
		seen := map[string]bool{}
		for _, c := range n.Categories {
			ck := strings.ToLower(strings.TrimSpace(c))
			if ck != "" && !seen[ck] {
				seen[ck] = true
				out.CategoryCounts[ck]++
			}
		}
	}
	if out.CategoryCounts["all"] == 0 {
		out.CategoryCounts["all"] = len(graph.Nodes)
	}

	catFilter := strings.ToLower(strings.TrimSpace(opts.Category))
	if catFilter == "" {
		catFilter = "all"
	}
	query := strings.ToLower(strings.TrimSpace(opts.SearchQuery))

	// Focus isolation set: all DAG ancestors + focused node + all DAG descendants.
	focusSet := map[string]bool{}
	if opts.FocusNodeID != "" {
		if _, exists := nodeMap[opts.FocusNodeID]; exists {
			var markAnc func(id string)
			markAnc = func(id string) {
				if focusSet[id] {
					return
				}
				focusSet[id] = true
				for _, pid := range inDAG[id] {
					markAnc(pid)
				}
			}
			markAnc(opts.FocusNodeID)

			seenDesc := map[string]bool{}
			var markDesc func(id string)
			markDesc = func(id string) {
				if seenDesc[id] {
					return
				}
				seenDesc[id] = true
				focusSet[id] = true
				for _, cid := range outDAG[id] {
					markDesc(cid)
				}
			}
			markDesc(opts.FocusNodeID)
		}
	}

	nodeMatchesSelf := func(n Node) bool {
		if len(focusSet) > 0 && !focusSet[n.ID] {
			return false
		}
		if catFilter != "all" {
			matched := false
			for _, c := range n.Categories {
				if strings.EqualFold(strings.TrimSpace(c), catFilter) {
					matched = true
					break
				}
			}
			if !matched {
				return false
			}
		}
		if query != "" {
			var b strings.Builder
			b.WriteString(n.Title)
			b.WriteByte(' ')
			b.WriteString(n.Subtitle)
			b.WriteByte(' ')
			b.WriteString(n.MetaLine)
			b.WriteByte(' ')
			b.WriteString(n.KindLabel)
			b.WriteByte(' ')
			b.WriteString(n.SearchText)
			for _, f := range n.Fields {
				b.WriteByte(' ')
				b.WriteString(f.Value)
			}
			if !strings.Contains(strings.ToLower(b.String()), query) {
				return false
			}
		}
		return true
	}

	// Keep any node that matches itself OR has at least one matching DAG descendant.
	activeFilter := catFilter != "all" || query != "" || len(focusSet) > 0
	keepSet := map[string]bool{}
	visitedEval := map[string]bool{}
	var evalKeep func(id string) bool
	evalKeep = func(id string) bool {
		if visitedEval[id] {
			return keepSet[id]
		}
		visitedEval[id] = true
		n := nodeMap[id]
		if len(focusSet) > 0 && !focusSet[id] {
			return false
		}
		childMatched := false
		for _, cid := range outDAG[id] {
			if evalKeep(cid) {
				childMatched = true
			}
		}
		selfMatched := !activeFilter || nodeMatchesSelf(n)
		if selfMatched || childMatched {
			keepSet[id] = true
			return true
		}
		return false
	}
	for _, n := range graph.Nodes {
		evalKeep(n.ID)
	}

	// Build kept DAG subgraph and compute longest-path topological ranks.
	outKept := make(map[string][]string, len(keepSet))
	inKept := make(map[string][]string, len(keepSet))
	inDeg := make(map[string]int, len(keepSet))
	var keptIDs []string
	for _, n := range graph.Nodes {
		if keepSet[n.ID] {
			keptIDs = append(keptIDs, n.ID)
		}
	}
	for _, u := range keptIDs {
		for _, v := range outDAG[u] {
			if keepSet[v] {
				outKept[u] = append(outKept[u], v)
				inKept[v] = append(inKept[v], u)
				inDeg[v]++
			}
		}
	}

	rawRank := make(map[string]int, len(keptIDs))
	var queue []string
	for _, id := range keptIDs {
		if inDeg[id] == 0 {
			queue = append(queue, id)
		}
	}
	var topoOrder []string
	for len(queue) > 0 {
		u := queue[0]
		queue = queue[1:]
		topoOrder = append(topoOrder, u)
		for _, v := range outKept[u] {
			if cand := rawRank[u] + 1; cand > rawRank[v] {
				rawRank[v] = cand
			}
			inDeg[v]--
			if inDeg[v] == 0 {
				queue = append(queue, v)
			}
		}
	}
	if len(topoOrder) < len(keptIDs) {
		inTopo := make(map[string]bool, len(topoOrder))
		for _, id := range topoOrder {
			inTopo[id] = true
		}
		for _, id := range keptIDs {
			if !inTopo[id] {
				topoOrder = append(topoOrder, id)
			}
		}
	}

	// Resolve interactive collapse state across the DAG: a downstream node is hidden
	// when it has incoming DAG parents and every incoming parent is collapsed or hidden.
	hiddenByCollapse := make(map[string]bool)
	for _, id := range topoOrder {
		parents := inKept[id]
		if len(parents) == 0 {
			continue
		}
		allCollapsed := true
		for _, pid := range parents {
			if !hiddenByCollapse[pid] && !opts.Collapsed[pid] {
				allCollapsed = false
				break
			}
		}
		if allCollapsed {
			hiddenByCollapse[id] = true
		}
	}

	// Compact active non-empty ranks so user-drawn DAGs have zero empty column voids.
	usedRanks := map[int]bool{}
	for _, id := range keptIDs {
		if !hiddenByCollapse[id] {
			usedRanks[rawRank[id]] = true
		}
	}
	sortedRanks := make([]int, 0, len(usedRanks))
	for r := range usedRanks {
		sortedRanks = append(sortedRanks, r)
	}
	sort.Ints(sortedRanks)
	compactRank := make(map[int]int, len(sortedRanks))
	for idx, r := range sortedRanks {
		compactRank[r] = idx
	}

	// Construct visible LayoutNodes preserving root-first / declaration order.
	allNodes := make([]*LayoutNode, 0, len(keptIDs))
	visibleMap := make(map[string]*LayoutNode, len(keptIDs))
	for _, id := range keptIDs {
		if hiddenByCollapse[id] {
			continue
		}
		n := nodeMap[id]
		lvl := compactRank[rawRank[id]]
		kids := outKept[id]
		collapsible := len(kids) > 0
		collapsed := collapsible && opts.Collapsed[id]
		hiddenDirect := 0
		if collapsed {
			for _, cid := range kids {
				if hiddenByCollapse[cid] {
					hiddenDirect++
				}
			}
			if hiddenDirect == 0 {
				hiddenDirect = len(kids)
			}
		}
		w, h := defaultCardSize(n, lvl)
		ln := &LayoutNode{
			Node:           n,
			Level:          lvl,
			Collapsible:    collapsible,
			Collapsed:      collapsed,
			HiddenChildren: hiddenDirect,
			W:              w,
			H:              h,
		}
		allNodes = append(allNodes, ln)
		visibleMap[id] = ln
	}

	// Build visible edges: explicit graph.Edges first, plus synthesized ParentID edges.
	explicitPair := make(map[string]bool, len(graph.Edges))
	var visEdges []Edge
	for _, e := range graph.Edges {
		if _, ok1 := visibleMap[e.FromID]; !ok1 {
			continue
		}
		if _, ok2 := visibleMap[e.ToID]; !ok2 {
			continue
		}
		if e.Type == "" {
			e.Type = EdgeBezier
		}
		explicitPair[e.FromID+"->"+e.ToID] = true
		visEdges = append(visEdges, e)
	}
	for _, ln := range allNodes {
		if ln.ParentID == "" {
			continue
		}
		if _, ok := visibleMap[ln.ParentID]; !ok {
			continue
		}
		pair := ln.ParentID + "->" + ln.ID
		if !explicitPair[pair] {
			visEdges = append(visEdges, Edge{
				ID:     pair,
				FromID: ln.ParentID,
				ToID:   ln.ID,
				Accent: ln.Accent,
				Type:   EdgeBezier,
				Dashed: ln.Variant == VariantDashed,
			})
		}
	}

	// Build visible forward adjacency for Sugiyama crossing minimization & alignment.
	visParents := make(map[string][]*LayoutNode, len(allNodes))
	visChildren := make(map[string][]*LayoutNode, len(allNodes))
	seenVisAdj := make(map[string]bool, len(visEdges))
	for _, e := range visEdges {
		fn := visibleMap[e.FromID]
		tn := visibleMap[e.ToID]
		if fn == nil || tn == nil || fn.ID == tn.ID {
			continue
		}
		if fn.Level < tn.Level {
			k := fn.ID + "->" + tn.ID
			if !seenVisAdj[k] {
				seenVisAdj[k] = true
				visChildren[fn.ID] = append(visChildren[fn.ID], tn)
				visParents[tn.ID] = append(visParents[tn.ID], fn)
			}
		} else if tn.Level < fn.Level {
			k := tn.ID + "->" + fn.ID
			if !seenVisAdj[k] {
				seenVisAdj[k] = true
				visChildren[tn.ID] = append(visChildren[tn.ID], fn)
				visParents[fn.ID] = append(visParents[fn.ID], tn)
			}
		}
	}

	numCols := len(sortedRanks)
	if numCols == 0 {
		numCols = 1
	}
	buckets := make([][]*LayoutNode, numCols)
	for _, ln := range allNodes {
		c := ln.Level
		if c < 0 {
			c = 0
		} else if c >= numCols {
			c = numCols - 1
		}
		buckets[c] = append(buckets[c], ln)
	}

	// 2-pass barycenter crossing minimization preserving declaration order on ties.
	slotPos := make(map[string]float32, len(allNodes))
	updateSlotPos := func(c int) {
		for idx, ln := range buckets[c] {
			slotPos[ln.ID] = float32(idx)
		}
	}
	for c := 0; c < numCols; c++ {
		sort.SliceStable(buckets[c], func(i, j int) bool {
			return nodeOrder[buckets[c][i].ID] < nodeOrder[buckets[c][j].ID]
		})
		updateSlotPos(c)
	}

	sortByParents := func(c int) {
		sort.SliceStable(buckets[c], func(i, j int) bool {
			a, b := buckets[c][i], buckets[c][j]
			ba := avgNeighborPos(visParents[a.ID], slotPos)
			bb := avgNeighborPos(visParents[b.ID], slotPos)
			if ba != bb {
				return ba < bb
			}
			return nodeOrder[a.ID] < nodeOrder[b.ID]
		})
		updateSlotPos(c)
	}
	for c := 1; c < numCols; c++ {
		sortByParents(c)
	}
	// Backward pass refines multi-root / unparented columns, followed by final forward sweep.
	for c := numCols - 2; c >= 0; c-- {
		if len(buckets[c]) <= 1 {
			continue
		}
		sort.SliceStable(buckets[c], func(i, j int) bool {
			a, b := buckets[c][i], buckets[c][j]
			// Preserve explicit sibling order when nodes share the same parent.
			if a.ParentID != "" && a.ParentID == b.ParentID {
				return nodeOrder[a.ID] < nodeOrder[b.ID]
			}
			ca := avgNeighborPos(visChildren[a.ID], slotPos)
			cb := avgNeighborPos(visChildren[b.ID], slotPos)
			if ca < 90000 && cb < 90000 && ca != cb {
				return ca < cb
			}
			return nodeOrder[a.ID] < nodeOrder[b.ID]
		})
		updateSlotPos(c)
	}
	for c := 1; c < numCols; c++ {
		sortByParents(c)
	}

	if dir == LayoutTB {
		layoutSugiyamaTB(buckets, visParents, visChildren)
	} else {
		layoutSugiyamaLR(buckets, visParents, visChildren)
	}

	// Auto-frame VariantGroup container nodes around their visible member nodes when freeform Position is unset.
	for _, grp := range allNodes {
		if grp == nil || grp.Variant != VariantGroup || grp.Position != nil {
			continue
		}
		var minGX, minGY float32 = 1e9, 1e9
		var maxGX, maxGY float32 = -1e9, -1e9
		members := 0
		for _, m := range allNodes {
			if m == nil || m.ID == grp.ID || m.ParentID != grp.ID {
				continue
			}
			x1, y1 := m.X, m.Y
			if m.Position != nil {
				x1, y1 = m.Position.X, m.Position.Y
			}
			if x1 < minGX {
				minGX = x1
			}
			if y1 < minGY {
				minGY = y1
			}
			if x1+m.W > maxGX {
				maxGX = x1 + m.W
			}
			if y1+m.H > maxGY {
				maxGY = y1 + m.H
			}
			members++
		}
		if members > 0 {
			grp.X = minGX - 16
			grp.Y = minGY - 32
			grp.W = (maxGX - minGX) + 32
			grp.H = (maxGY - minGY) + 48
		}
	}

	// Apply explicit freeform node positions when present (ReactFlow-style free placement).
	var maxX float32 = 880
	var maxY float32 = 460
	for _, n := range allNodes {
		if n.Position != nil {
			n.X = n.Position.X
			n.Y = n.Position.Y
		}
		if right := n.X + n.W + 56; right > maxX {
			maxX = right
		}
		if bottom := n.Y + n.H + 64; bottom > maxY {
			maxY = bottom
		}
	}

	out.Nodes = allNodes
	out.Edges = visEdges
	out.CanvasW = maxX
	out.CanvasH = maxY
	return out
}

func avgNeighborPos(neighbors []*LayoutNode, pos map[string]float32) float32 {
	if len(neighbors) == 0 {
		return 99999
	}
	var sum float32
	for _, nb := range neighbors {
		sum += pos[nb.ID]
	}
	return sum / float32(len(neighbors))
}

func layoutSugiyamaLR(buckets [][]*LayoutNode, visParents, visChildren map[string][]*LayoutNode) {
	const (
		padLeft  float32 = 40
		padTop   float32 = 58
		colGapX  float32 = 122
		rowGapY  float32 = 16
		groupGap float32 = 22
	)

	numCols := len(buckets)
	colX := make([]float32, numCols)
	curX := padLeft
	var maxSpanH float32
	colSpans := make([]float32, numCols)

	for c := 0; c < numCols; c++ {
		colX[c] = curX
		var maxW float32 = 212
		var spanH float32
		for i, n := range buckets[c] {
			if n.W > maxW {
				maxW = n.W
			}
			spanH += n.H
			if i > 0 {
				if buckets[c][i-1].ParentID != n.ParentID && n.Level >= 2 {
					spanH += groupGap
				} else {
					spanH += rowGapY
				}
			}
		}
		colSpans[c] = spanH
		if spanH > maxSpanH {
			maxSpanH = spanH
		}
		curX += maxW + colGapX
	}

	// Place every column compactly centered within maxSpanH (zero vertical voids).
	for c := 0; c < numCols; c++ {
		curY := padTop + (maxSpanH-colSpans[c])*0.5
		for i, n := range buckets[c] {
			n.X = colX[c]
			n.Y = curY
			gap := rowGapY
			if i+1 < len(buckets[c]) && n.ParentID != buckets[c][i+1].ParentID && n.Level >= 2 {
				gap = groupGap
			}
			curY += n.H + gap
		}
	}

	maxBottom := padTop + maxSpanH
	// Align sparse downstream/upstream nodes toward connected neighbors while strictly
	// clamping inside [padTop, maxBottom] so no column creates bottom overhang or voids.
	for pass := 0; pass < 2; pass++ {
		for c := 1; c < numCols; c++ {
			if colSpans[c] >= maxSpanH*0.88 {
				continue
			}
			for _, n := range buckets[c] {
				parents := visParents[n.ID]
				if len(parents) == 0 {
					continue
				}
				var sum float32
				for _, p := range parents {
					sum += p.Y + p.H*0.5
				}
				targetY := sum/float32(len(parents)) - n.H*0.5
				n.Y = 0.65*targetY + 0.35*n.Y
			}
			resolveColumnOverlapClampedY(buckets[c], padTop, maxBottom, rowGapY, groupGap)
		}
		for c := numCols - 2; c >= 0; c-- {
			if colSpans[c] >= maxSpanH*0.82 {
				continue
			}
			for _, n := range buckets[c] {
				kids := visChildren[n.ID]
				if len(kids) == 0 {
					continue
				}
				minCY := kids[0].Y + kids[0].H*0.5
				maxCY := minCY
				for _, k := range kids[1:] {
					cy := k.Y + k.H*0.5
					if cy < minCY {
						minCY = cy
					}
					if cy > maxCY {
						maxCY = cy
					}
				}
				targetY := (minCY+maxCY)*0.5 - n.H*0.5
				n.Y = 0.70*targetY + 0.30*n.Y
			}
			resolveColumnOverlapClampedY(buckets[c], padTop, maxBottom, rowGapY, groupGap)
		}
	}
}

func resolveColumnOverlapClampedY(col []*LayoutNode, minTop, maxBottom, gap, groupGap float32) {
	n := len(col)
	if n == 0 {
		return
	}
	for i := 0; i < n; i++ {
		if col[i].Y < minTop {
			col[i].Y = minTop
		}
		if i > 0 {
			g := gap
			if col[i-1].ParentID != col[i].ParentID && col[i].Level >= 2 {
				g = groupGap
			}
			if minY := col[i-1].Y + col[i-1].H + g; col[i].Y < minY {
				col[i].Y = minY
			}
		}
	}
	if overflow := (col[n-1].Y + col[n-1].H) - maxBottom; overflow > 0 {
		col[n-1].Y -= overflow
		for i := n - 2; i >= 0; i-- {
			g := gap
			if col[i].ParentID != col[i+1].ParentID && col[i+1].Level >= 2 {
				g = groupGap
			}
			if maxY := col[i+1].Y - g - col[i].H; col[i].Y > maxY {
				col[i].Y = maxY
			}
			if col[i].Y < minTop {
				col[i].Y = minTop
			}
		}
	}
}

func layoutSugiyamaTB(buckets [][]*LayoutNode, visParents, visChildren map[string][]*LayoutNode) {
	const (
		padLeft  float32 = 44
		padTop   float32 = 56
		rowGapY  float32 = 92
		colGapX  float32 = 22
		groupGap float32 = 30
	)

	numRows := len(buckets)
	rowY := make([]float32, numRows)
	curY := padTop
	var maxSpanW float32
	rowSpans := make([]float32, numRows)

	for r := 0; r < numRows; r++ {
		rowY[r] = curY
		var maxH float32 = 64
		var spanW float32
		for i, n := range buckets[r] {
			if n.H > maxH {
				maxH = n.H
			}
			spanW += n.W
			if i > 0 {
				if buckets[r][i-1].ParentID != n.ParentID && n.Level >= 2 {
					spanW += groupGap
				} else {
					spanW += colGapX
				}
			}
		}
		rowSpans[r] = spanW
		if spanW > maxSpanW {
			maxSpanW = spanW
		}
		curY += maxH + rowGapY
	}

	for r := 0; r < numRows; r++ {
		curX := padLeft + (maxSpanW-rowSpans[r])*0.5
		for i, n := range buckets[r] {
			n.X = curX
			n.Y = rowY[r]
			gap := colGapX
			if i+1 < len(buckets[r]) && n.ParentID != buckets[r][i+1].ParentID && n.Level >= 2 {
				gap = groupGap
			}
			curX += n.W + gap
		}
	}

	maxRight := padLeft + maxSpanW
	for pass := 0; pass < 2; pass++ {
		for r := 1; r < numRows; r++ {
			if rowSpans[r] >= maxSpanW*0.88 {
				continue
			}
			for _, n := range buckets[r] {
				parents := visParents[n.ID]
				if len(parents) == 0 {
					continue
				}
				var sum float32
				for _, p := range parents {
					sum += p.X + p.W*0.5
				}
				targetX := sum/float32(len(parents)) - n.W*0.5
				n.X = 0.65*targetX + 0.35*n.X
			}
			resolveRowOverlapClampedX(buckets[r], padLeft, maxRight, colGapX, groupGap)
		}
		for r := numRows - 2; r >= 0; r-- {
			if rowSpans[r] >= maxSpanW*0.82 {
				continue
			}
			for _, n := range buckets[r] {
				kids := visChildren[n.ID]
				if len(kids) == 0 {
					continue
				}
				minCX := kids[0].X + kids[0].W*0.5
				maxCX := minCX
				for _, k := range kids[1:] {
					cx := k.X + k.W*0.5
					if cx < minCX {
						minCX = cx
					}
					if cx > maxCX {
						maxCX = cx
					}
				}
				targetX := (minCX+maxCX)*0.5 - n.W*0.5
				n.X = 0.70*targetX + 0.30*n.X
			}
			resolveRowOverlapClampedX(buckets[r], padLeft, maxRight, colGapX, groupGap)
		}
	}
}

func resolveRowOverlapClampedX(row []*LayoutNode, minLeft, maxRight, gap, groupGap float32) {
	n := len(row)
	if n == 0 {
		return
	}
	for i := 0; i < n; i++ {
		if row[i].X < minLeft {
			row[i].X = minLeft
		}
		if i > 0 {
			g := gap
			if row[i-1].ParentID != row[i].ParentID && row[i].Level >= 2 {
				g = groupGap
			}
			if minX := row[i-1].X + row[i-1].W + g; row[i].X < minX {
				row[i].X = minX
			}
		}
	}
	if overflow := (row[n-1].X + row[n-1].W) - maxRight; overflow > 0 {
		row[n-1].X -= overflow
		for i := n - 2; i >= 0; i-- {
			g := gap
			if row[i].ParentID != row[i+1].ParentID && row[i+1].Level >= 2 {
				g = groupGap
			}
			if maxX := row[i+1].X - g - row[i].W; row[i].X > maxX {
				row[i].X = maxX
			}
			if row[i].X < minLeft {
				row[i].X = minLeft
			}
		}
	}
}

// DefaultCollapsedNodes keeps up to maxExpanded Tier-1 branches expanded and collapses
// remaining Tier-1 branches so large topologies open cleanly with "+N" badges.
func DefaultCollapsedNodes(graph Graph, maxExpanded int) map[string]bool {
	out := map[string]bool{}
	if maxExpanded <= 0 {
		maxExpanded = 2
	}
	roots := map[string]bool{}
	hasChildren := map[string]bool{}
	for _, n := range graph.Nodes {
		if n.ParentID == "" {
			roots[n.ID] = true
		} else {
			hasChildren[n.ParentID] = true
		}
	}
	for _, e := range graph.Edges {
		if e.FromID != "" && e.ToID != "" && e.FromID != e.ToID {
			hasChildren[e.FromID] = true
		}
	}
	expanded := 0
	for _, n := range graph.Nodes {
		if !roots[n.ParentID] || !hasChildren[n.ID] {
			continue
		}
		if expanded < maxExpanded {
			expanded++
			continue
		}
		out[n.ID] = true
	}
	return out
}

// BuildSampleGraph returns a general-purpose 4-level distributed service & routing
// topology suitable for demos, showcases, and unit tests.
func BuildSampleGraph() Graph {
	return Graph{
		Title:      "edge-cluster-01",
		StatusText: "Live · 5s",
		Categories: []CategoryOption{
			{Key: "all", Label: "All"},
			{Key: "egress", Label: "Egress"},
			{Key: "ingress", Label: "Ingress"},
			{Key: "listener", Label: "Endpoints"},
		},
		Legend: []LegendItem{
			{Label: "Router", Tone: ToneBlue},
			{Label: "Egress", Tone: ToneCyan},
			{Label: "Ingress", Tone: ToneViolet},
			{Label: "Endpoint", Tone: ToneAmber, Dashed: true},
		},
		Nodes: []Node{
			// Level 0: Root Hub
			{
				ID: "hub:root", Title: "edge-cluster-01", Subtitle: "ap-southeast-1 · primary",
				MetaLine: "5 Zones · 9 Flows", KindLabel: "CLUSTER", Accent: ToneBlue, Variant: VariantRoot,
				Fields: []Field{
					{Label: "Cluster", Value: "edge-cluster-01"},
					{Label: "Region", Value: "ap-southeast-1"},
					{Label: "Zones", Value: "5 Active"},
					{Label: "Active Flows", Value: "9"},
					{Label: "Endpoints", Value: "5"},
				},
			},
			// Level 1: 5 Tier-1 Groups (2 expanded by default, 3 collapsed with +N handles)
			{
				ID: "zone:public", ParentID: "hub:root", Title: "public-edge", Subtitle: "203.0.113.18/24",
				MetaLine: "IN 42.6 MB/s · OUT 18.2 MB/s", KindLabel: "ZONE", Accent: ToneCyan, Variant: VariantStripe,
				Fields: []Field{
					{Label: "Zone", Value: "public-edge"},
					{Label: "CIDR", Value: "203.0.113.18/24"},
					{Label: "State", Value: "HEALTHY"},
					{Label: "Throughput", Value: "42.6 / 18.2 MB/s"},
				},
			},
			{
				ID: "zone:internal", ParentID: "hub:root", Title: "service-mesh", Subtitle: "10.10.0.12/24",
				MetaLine: "IN 118.4 MB/s · OUT 94.1 MB/s", KindLabel: "ZONE", Accent: ToneCyan, Variant: VariantStripe,
				Fields: []Field{
					{Label: "Zone", Value: "service-mesh"},
					{Label: "CIDR", Value: "10.10.0.12/24"},
					{Label: "State", Value: "HEALTHY"},
					{Label: "Throughput", Value: "118.4 / 94.1 MB/s"},
				},
			},
			{
				ID: "zone:tunnel", ParentID: "hub:root", Title: "mesh-overlay", Subtitle: "10.88.0.1/24",
				MetaLine: "IN 8.2 MB/s · OUT 6.4 MB/s", KindLabel: "OVERLAY", Accent: ToneViolet, Variant: VariantStripe,
			},
			{
				ID: "zone:containers", ParentID: "hub:root", Title: "worker-bridge", Subtitle: "172.17.0.1/16",
				MetaLine: "IN 24.5 MB/s · OUT 12.1 MB/s", KindLabel: "BRIDGE", Accent: ToneEmerald, Variant: VariantStripe,
			},
			{
				ID: "zone:local", ParentID: "hub:root", Title: "local-bus", Subtitle: "127.0.0.1/8",
				MetaLine: "IN 4.1 MB/s · OUT 4.1 MB/s", KindLabel: "LOCAL", Accent: ToneSlate, Variant: VariantStripe,
			},

			// Level 2 under public-edge
			{
				ID: "router:wan", ParentID: "zone:public", Title: "GW 203.0.113.1", Subtitle: "Default Route · 0.0.0.0/0",
				KindLabel: "GATEWAY", Accent: ToneBlue, Variant: VariantDefault,
				Fields: []Field{
					{Label: "Router Kind", Value: "GATEWAY"},
					{Label: "Zone", Value: "public-edge"},
					{Label: "Next Hop", Value: "203.0.113.1"},
					{Label: "Prefix", Value: "0.0.0.0/0"},
					{Label: "Active Flows", Value: "2"},
				},
				CodeBlockTitle: "ROUTING RULE",
				CodeBlock:      "default via 203.0.113.1 zone public-edge metric 100",
				RelatedTitle:   "ACTIVE FLOWS (2)",
				Related: []RelatedItem{
					{Title: "api.partner.io:443", Subtitle: "webhook-sync", Badge: "HTTPS", Tone: ToneCyan},
					{Title: "1.1.1.1:53", Subtitle: "dns-resolver", Badge: "DNS", Tone: ToneAmber},
				},
			},
			{
				ID: "router:direct-pub", ParentID: "zone:public", Title: "Direct Ingress", Subtitle: "203.0.113.0/24",
				KindLabel: "ON-LINK", Accent: ToneSlate, Variant: VariantDefault,
			},
			{
				ID: "ep:https", ParentID: "zone:public", Title: "LISTEN :443", Subtitle: "edge-proxy · PID 1042",
				KindLabel: "ENDPOINT", Accent: ToneAmber, Variant: VariantDashed, Categories: []string{"listener"},
				Fields: []Field{
					{Label: "Bind", Value: "0.0.0.0:443"},
					{Label: "Protocol", Value: "TLS / HTTP3"},
					{Label: "Exposure", Value: "Public"},
					{Label: "Service", Value: "edge-proxy"},
				},
			},

			// Level 3 under public-edge
			{
				ID: "peer:partner", ParentID: "router:wan", Title: "140.82.121.4", Subtitle: "webhook-sync [PID 3104]",
				KindLabel: "TARGET", Accent: ToneCyan, Variant: VariantDefault, Categories: []string{"egress"},
			},
			{
				ID: "peer:dns", ParentID: "router:wan", Title: "1.1.1.1", Subtitle: "dns-resolver [PID 612]",
				KindLabel: "TARGET", Accent: ToneCyan, Variant: VariantDefault, Categories: []string{"egress"},
			},
			{
				ID: "peer:client", ParentID: "router:direct-pub", Title: "198.51.100.77", Subtitle: "admin-console [PID 4210]",
				KindLabel: "CLIENT", Accent: ToneViolet, Variant: VariantDefault, Categories: []string{"ingress"},
			},

			// Level 2 under service-mesh
			{
				ID: "router:lan-direct", ParentID: "zone:internal", Title: "Direct Mesh", Subtitle: "10.10.0.0/24",
				KindLabel: "ON-LINK", Accent: ToneSlate, Variant: VariantDefault,
			},
			{
				ID: "router:lan-gw", ParentID: "zone:internal", Title: "GW 10.10.0.254", Subtitle: "Route · 10.20.0.0/16 · m50",
				KindLabel: "GATEWAY", Accent: ToneBlue, Variant: VariantDefault,
				CodeBlockTitle: "ROUTING RULE",
				CodeBlock:      "10.20.0.0/16 via 10.10.0.254 zone service-mesh metric 50",
			},
			{
				ID: "ep:grpc", ParentID: "zone:internal", Title: "LISTEN :8080", Subtitle: "api-router · PID 2184",
				KindLabel: "ENDPOINT", Accent: ToneAmber, Variant: VariantDashed, Categories: []string{"listener"},
			},

			// Level 3 under service-mesh
			{
				ID: "peer:pg", ParentID: "router:lan-direct", Title: "10.10.0.45", Subtitle: "db-primary · api-router",
				KindLabel: "DATA", Accent: ToneCyan, Variant: VariantDefault, Categories: []string{"egress"},
			},
			{
				ID: "peer:redis", ParentID: "router:lan-direct", Title: "10.10.0.52", Subtitle: "cache-01 · api-router",
				KindLabel: "CACHE", Accent: ToneCyan, Variant: VariantDefault, Categories: []string{"egress"},
			},
			{
				ID: "peer:billing", ParentID: "router:lan-gw", Title: "10.20.8.15", Subtitle: "billing-core · api-router",
				KindLabel: "SERVICE", Accent: ToneCyan, Variant: VariantDefault, Categories: []string{"egress"},
			},

			// Collapsed children under mesh-overlay, worker-bridge, local-bus (so +2, +1, +2 appear)
			{
				ID: "router:overlay", ParentID: "zone:tunnel", Title: "Overlay Mesh", Subtitle: "10.88.0.0/24",
				KindLabel: "OVERLAY", Accent: ToneViolet, Variant: VariantDefault, Categories: []string{"egress"},
			},
			{
				ID: "ep:overlay", ParentID: "zone:tunnel", Title: "LISTEN :51820", Subtitle: "mesh-daemon",
				KindLabel: "ENDPOINT", Accent: ToneAmber, Variant: VariantDashed, Categories: []string{"listener"},
			},
			{
				ID: "router:bridge", ParentID: "zone:containers", Title: "Worker Subnet", Subtitle: "172.17.0.0/16",
				KindLabel: "BRIDGE", Accent: ToneEmerald, Variant: VariantDefault, Categories: []string{"egress", "ingress"},
			},
			{
				ID: "ep:local-metrics", ParentID: "zone:local", Title: "LISTEN :9090", Subtitle: "metrics-agent",
				KindLabel: "ENDPOINT", Accent: ToneAmber, Variant: VariantDashed, Categories: []string{"listener"},
			},
			{
				ID: "ep:local-cache", ParentID: "zone:local", Title: "LISTEN :6379", Subtitle: "local-cache",
				KindLabel: "ENDPOINT", Accent: ToneAmber, Variant: VariantDashed, Categories: []string{"listener"},
			},
		},
		Edges: []Edge{
			{ID: "e-wan-partner", FromID: "router:wan", ToID: "peer:partner", Label: "HTTPS :443", Accent: ToneCyan, Type: EdgeBezier, Category: "egress"},
			{ID: "e-wan-dns", FromID: "router:wan", ToID: "peer:dns", Label: "DNS :53", Accent: ToneCyan, Type: EdgeBezier, Category: "egress"},
			{ID: "e-pub-client", FromID: "router:direct-pub", ToID: "peer:client", Label: "TLS :443", Accent: ToneViolet, Type: EdgeBezier, Category: "ingress"},
			{ID: "e-pub-ep", FromID: "zone:public", ToID: "ep:https", Label: "HTTPS :443", Accent: ToneAmber, Type: EdgeBezier, Dashed: true, Category: "listener"},
			{ID: "e-lan-pg", FromID: "router:lan-direct", ToID: "peer:pg", Label: "PG :5432", Accent: ToneCyan, Type: EdgeBezier, Category: "egress"},
			{ID: "e-lan-redis", FromID: "router:lan-direct", ToID: "peer:redis", Label: "Redis :6379", Accent: ToneCyan, Type: EdgeBezier, Category: "egress"},
			{ID: "e-gw-billing", FromID: "router:lan-gw", ToID: "peer:billing", Label: "HTTPS :8443", Accent: ToneCyan, Type: EdgeBezier, Category: "egress"},
			{ID: "e-int-ep", FromID: "zone:internal", ToID: "ep:grpc", Label: "gRPC :8080", Accent: ToneAmber, Type: EdgeBezier, Dashed: true, Category: "listener"},
		},
	}
}

func defaultCardSize(n Node, level int) (float32, float32) {
	w, h := n.Width, n.Height
	if w <= 0 {
		switch {
		case level == 0 || n.Variant == VariantRoot:
			w = 216
		case n.Variant == VariantStripe:
			w = 220
		default:
			w = 216
		}
	}
	if h <= 0 {
		switch {
		case level == 0 || n.Variant == VariantRoot:
			h = 78
		case n.Variant == VariantStripe:
			h = 64
		case level == 2:
			h = 58
		default:
			h = 56
		}
	}
	return w, h
}

// FormatCompactCount returns a concise count string for stats bars.
func FormatCompactCount(n int) string {
	return fmt.Sprintf("%d", n)
}
