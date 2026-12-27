// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package topology

import (
	"fmt"
	"strings"
)

// BuildLayout filters graph according to opts and computes a collision-free
// horizontal collapsible tree layout with monotonic per-column Y tracking.
// Any node carrying an explicit Position keeps its freeform coordinates.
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
	childrenRaw := make(map[string][]string, len(graph.Nodes))
	var roots []string

	for _, n := range graph.Nodes {
		nodeMap[n.ID] = n
	}
	for _, n := range graph.Nodes {
		if n.ParentID != "" && n.ParentID != n.ID {
			if _, ok := nodeMap[n.ParentID]; ok {
				childrenRaw[n.ParentID] = append(childrenRaw[n.ParentID], n.ID)
				continue
			}
		}
		roots = append(roots, n.ID)
	}
	if len(roots) == 0 {
		roots = append(roots, graph.Nodes[0].ID)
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

	// Focus isolation set: ancestors + focused node + all descendants.
	focusSet := map[string]bool{}
	if opts.FocusNodeID != "" {
		if _, exists := nodeMap[opts.FocusNodeID]; exists {
			cur := opts.FocusNodeID
			guard := 0
			for cur != "" && guard <= len(graph.Nodes) {
				focusSet[cur] = true
				cur = nodeMap[cur].ParentID
				guard++
			}
			var markDesc func(id string)
			markDesc = func(id string) {
				if focusSet[id] && id != opts.FocusNodeID {
					return
				}
				focusSet[id] = true
				for _, cid := range childrenRaw[id] {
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

	// Keep any node that matches itself OR has at least one matching descendant.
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
		for _, cid := range childrenRaw[id] {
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
	for _, rID := range roots {
		evalKeep(rID)
	}

	// Build visible LayoutNode hierarchy respecting opts.Collapsed.
	var allNodes []*LayoutNode
	visibleMap := map[string]*LayoutNode{}
	childrenVis := map[string][]*LayoutNode{}

	var buildNode func(id string, level int) *LayoutNode
	buildNode = func(id string, level int) *LayoutNode {
		if !keepSet[id] {
			return nil
		}
		if existing, ok := visibleMap[id]; ok {
			return existing
		}
		n := nodeMap[id]
		var keptKids []string
		for _, cid := range childrenRaw[id] {
			if keepSet[cid] {
				keptKids = append(keptKids, cid)
			}
		}

		w, h := defaultCardSize(n, level)
		collapsed := len(keptKids) > 0 && opts.Collapsed[id]
		ln := &LayoutNode{
			Node:        n,
			Level:       level,
			Collapsible: len(keptKids) > 0,
			Collapsed:   collapsed,
			W:           w,
			H:           h,
		}
		allNodes = append(allNodes, ln)
		visibleMap[id] = ln

		if collapsed {
			ln.HiddenChildren = len(keptKids)
			return ln
		}
		for _, cid := range keptKids {
			if childLN := buildNode(cid, level+1); childLN != nil {
				childrenVis[id] = append(childrenVis[id], childLN)
			}
		}
		return ln
	}

	var visRoots []*LayoutNode
	for _, rID := range roots {
		if rn := buildNode(rID, 0); rn != nil {
			visRoots = append(visRoots, rn)
		}
	}

	// Build visible edges: use explicit graph.Edges when both endpoints are visible,
	// and synthesize parent->child edges for any tree link not explicitly declared.
	explicitPair := map[string]bool{}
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

	var maxY float32 = 520
	if dir == LayoutTB {
		// Collision-free vertical (Top-to-Bottom) tree layout with per-row monotonic right tracking.
		const (
			rowStartY   float32 = 44
			rowStepY    float32 = 152
			colGapTB    float32 = 28
			subtreeGapX float32 = 36
			leftPadX    float32 = 48
		)
		nextX := leftPadX
		levelRight := map[int]float32{}

		var layoutTB func(n *LayoutNode) (minX, maxX float32)
		layoutTB = func(n *LayoutNode) (float32, float32) {
			n.Y = rowStartY + float32(n.Level)*rowStepY
			kids := childrenVis[n.ID]
			if len(kids) == 0 {
				x := nextX
				if lr := levelRight[n.Level]; lr > x {
					x = lr
				}
				n.X = x
				right := n.X + n.W + colGapTB
				levelRight[n.Level] = right
				if right > nextX {
					nextX = right
				}
				return n.X, n.X + n.W
			}
			var firstMin, lastMax float32
			for i, k := range kids {
				if i > 0 && n.Level <= 1 {
					nextX += subtreeGapX
				}
				mn, mx := layoutTB(k)
				if i == 0 || mn < firstMin {
					firstMin = mn
				}
				if mx > lastMax {
					lastMax = mx
				}
			}
			mid := (firstMin + lastMax) * 0.5
			n.X = mid - n.W*0.5
			if n.X < leftPadX {
				n.X = leftPadX
			}
			if lr := levelRight[n.Level]; lr > n.X {
				n.X = lr
			}
			right := n.X + n.W + colGapTB
			levelRight[n.Level] = right
			if right > nextX {
				nextX = right
			}
			if n.X < firstMin {
				firstMin = n.X
			}
			if n.X+n.W > lastMax {
				lastMax = n.X + n.W
			}
			return firstMin, lastMax
		}

		for i, rn := range visRoots {
			if i > 0 {
				nextX += subtreeGapX * 1.5
			}
			layoutTB(rn)
		}
	} else {
		// Collision-free horizontal (Left-to-Right) tree layout with per-column monotonic bottom tracking.
		const (
			colStartX   float32 = 40
			colGapX     float32 = 136
			colStepX    float32 = 204 + colGapX
			rowGapY     float32 = 22
			subtreeGapY float32 = 24
			topPadY     float32 = 48
		)
		nextY := topPadY
		levelBottom := map[int]float32{}

		var layoutSubtree func(n *LayoutNode) (minY, maxY float32)
		layoutSubtree = func(n *LayoutNode) (float32, float32) {
			n.X = colStartX + float32(n.Level)*colStepX
			kids := childrenVis[n.ID]
			if len(kids) == 0 {
				y := nextY
				if lb := levelBottom[n.Level]; lb > y {
					y = lb
				}
				n.Y = y
				bottom := n.Y + n.H + rowGapY
				levelBottom[n.Level] = bottom
				if bottom > nextY {
					nextY = bottom
				}
				return n.Y, n.Y + n.H
			}
			var firstMin, lastMax float32
			for i, k := range kids {
				if i > 0 && n.Level <= 1 {
					nextY += subtreeGapY
				}
				mn, mx := layoutSubtree(k)
				if i == 0 || mn < firstMin {
					firstMin = mn
				}
				if mx > lastMax {
					lastMax = mx
				}
			}
			mid := (firstMin + lastMax) * 0.5
			n.Y = mid - n.H*0.5
			if n.Y < topPadY {
				n.Y = topPadY
			}
			if lb := levelBottom[n.Level]; lb > n.Y {
				n.Y = lb
			}
			bottom := n.Y + n.H + rowGapY
			levelBottom[n.Level] = bottom
			if bottom > nextY {
				nextY = bottom
			}
			if n.Y < firstMin {
				firstMin = n.Y
			}
			if n.Y+n.H > lastMax {
				lastMax = n.Y + n.H
			}
			return firstMin, lastMax
		}

		for i, rn := range visRoots {
			if i > 0 {
				nextY += subtreeGapY * 1.5
			}
			_, mx := layoutSubtree(rn)
			if mx > maxY {
				maxY = mx
			}
		}
	}

	// Apply explicit freeform node positions when present (ReactFlow-style free placement).
	var maxX float32 = 960
	for _, n := range allNodes {
		if n.Position != nil {
			n.X = n.Position.X
			n.Y = n.Position.Y
		}
		if right := n.X + n.W + 80; right > maxX {
			maxX = right
		}
		if bottom := n.Y + n.H + 90; bottom > maxY {
			maxY = bottom
		}
	}

	out.Nodes = allNodes
	out.Edges = visEdges
	out.CanvasW = maxX
	out.CanvasH = maxY + 90
	return out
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
			w = 224
		case n.Variant == VariantStripe:
			w = 202
		default:
			w = 204
		}
	}
	if h <= 0 {
		switch {
		case level == 0 || n.Variant == VariantRoot:
			h = 84
		case n.Variant == VariantStripe:
			h = 68
		case level == 2:
			h = 64
		default:
			h = 60
		}
	}
	return w, h
}

// FormatCompactCount returns a concise count string for stats bars.
func FormatCompactCount(n int) string {
	return fmt.Sprintf("%d", n)
}
