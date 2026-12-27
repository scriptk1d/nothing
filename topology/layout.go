// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package topology

import "strings"

// LayoutLayered computes deterministic multi-column left-to-right DAG coordinates for all nodes
// in g and updates g.CanvasW, g.CanvasH, and g.ColumnCount.
func LayoutLayered(g *Graph, opts LayoutOptions) {
	if g == nil {
		return
	}
	def := DefaultLayoutOptions()
	if opts.ColumnWidth <= 0 {
		opts.ColumnWidth = def.ColumnWidth
	}
	if opts.ColumnGap <= 0 {
		opts.ColumnGap = def.ColumnGap
	}
	if opts.NodeHeight <= 0 {
		opts.NodeHeight = def.NodeHeight
	}
	if opts.NodeGap <= 0 {
		opts.NodeGap = def.NodeGap
	}
	if opts.PadX <= 0 {
		opts.PadX = def.PadX
	}
	if opts.PadY <= 0 {
		opts.PadY = def.PadY
	}
	if opts.MinColumns <= 0 {
		opts.MinColumns = def.MinColumns
	}

	numCols := opts.MinColumns
	for _, n := range g.Nodes {
		if n.Column+1 > numCols {
			numCols = n.Column + 1
		}
	}

	colCounts := make([]int, numCols)
	for i := range g.Nodes {
		c := g.Nodes[i].Column
		if c < 0 {
			c = 0
		}
		if c >= numCols {
			c = numCols - 1
		}
		row := colCounts[c]
		colCounts[c]++
		g.Nodes[i].X = opts.PadX + float32(c)*(opts.ColumnWidth+opts.ColumnGap)
		g.Nodes[i].Y = opts.PadY + float32(row)*(opts.NodeHeight+opts.NodeGap)
		if g.Nodes[i].W <= 0 {
			g.Nodes[i].W = opts.ColumnWidth
		}
		if g.Nodes[i].H <= 0 {
			g.Nodes[i].H = opts.NodeHeight
		}
	}

	maxRows := 1
	for _, cnt := range colCounts {
		if cnt > maxRows {
			maxRows = cnt
		}
	}
	g.ColumnCount = colCounts
	g.CanvasW = opts.PadX*2 + float32(numCols)*opts.ColumnWidth + float32(max(0, numCols-1))*opts.ColumnGap
	g.CanvasH = opts.PadY + float32(maxRows)*(opts.NodeHeight+opts.NodeGap) + 36
}

// FilterGraph filters nodes and edges by domain scope (pass "" or "all" for everything)
// and case-insensitive substring query, preserving upstream/downstream path context for scope filters.
func FilterGraph(src Graph, scope, query, rootNodeID string, opts LayoutOptions) Graph {
	normScope := strings.ToLower(strings.TrimSpace(scope))
	if normScope == "" {
		normScope = "all"
	}
	q := strings.ToLower(strings.TrimSpace(query))

	counts := map[string]int{"all": len(src.Nodes)}
	for _, n := range src.Nodes {
		if d := strings.ToLower(strings.TrimSpace(n.Domain)); d != "" {
			counts[d]++
		}
	}

	keepID := make(map[string]bool, len(src.Nodes))
	if normScope == "all" {
		for _, n := range src.Nodes {
			keepID[n.ID] = true
		}
	} else {
		if rootNodeID != "" {
			keepID[rootNodeID] = true
		}
		for _, n := range src.Nodes {
			if strings.EqualFold(n.Domain, normScope) {
				keepID[n.ID] = true
			}
		}
		// Include downstream targets connected from matched domain nodes (excluding root).
		changed := true
		for changed {
			changed = false
			for _, e := range src.Edges {
				if keepID[e.FromID] && e.FromID != rootNodeID && !keepID[e.ToID] {
					keepID[e.ToID] = true
					changed = true
				}
			}
		}
		// Include immediate upstream parents so paths stay anchored.
		for _, e := range src.Edges {
			if keepID[e.ToID] && !keepID[e.FromID] {
				keepID[e.FromID] = true
			}
		}
	}

	if q != "" {
		matched := make(map[string]bool)
		if rootNodeID != "" {
			matched[rootNodeID] = true
		}
		for _, n := range src.Nodes {
			if !keepID[n.ID] {
				continue
			}
			hay := strings.ToLower(n.Title + " " + n.Subtitle + " " + n.Address + " " + n.Badge + " " + n.ScopeLabel + " " + n.Domain)
			if strings.Contains(hay, q) {
				matched[n.ID] = true
			}
		}
		keepID = matched
	}

	filteredNodes := make([]Node, 0, len(keepID))
	for _, n := range src.Nodes {
		if keepID[n.ID] {
			filteredNodes = append(filteredNodes, n)
		}
	}
	filteredEdges := make([]Edge, 0, len(src.Edges))
	for _, e := range src.Edges {
		if keepID[e.FromID] && keepID[e.ToID] {
			filteredEdges = append(filteredEdges, e)
		}
	}

	out := Graph{
		Scope:  normScope,
		Query:  query,
		Nodes:  filteredNodes,
		Edges:  filteredEdges,
		Counts: counts,
	}
	LayoutLayered(&out, opts)
	return out
}

func absF32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
