// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package topology provides a general-purpose, interactive collapsible tree
// topology canvas for MyGo. It supports arbitrary multi-level hierarchies,
// collision-free horizontal layout, collapsible subtrees with "+N" badges,
// smooth cubic Bezier edges with mid-edge pill badges, pan/zoom/node-drag
// camera controls, subtree focus isolation, category & text filtering,
// floating HUD overlays, and a collapsible Node Inspector.
package topology

// AccentTone selects the semantic color for a topology node or edge.
type AccentTone string

const (
	ToneBlue    AccentTone = "blue"
	ToneCyan    AccentTone = "cyan"
	ToneViolet  AccentTone = "violet"
	ToneAmber   AccentTone = "amber"
	ToneEmerald AccentTone = "emerald"
	ToneRose    AccentTone = "rose"
	ToneSlate   AccentTone = "slate"
)

// CardVariant controls the visual card treatment of a node on the canvas.
type CardVariant string

const (
	// VariantDefault renders a standard rounded surface card with a subtle accent border.
	VariantDefault CardVariant = "default"
	// VariantRoot renders a highlighted root/hub card with a tinted accent background.
	VariantRoot CardVariant = "root"
	// VariantStripe renders a left 4px semantic accent stripe (ideal for tier-1 groups/interfaces).
	VariantStripe CardVariant = "stripe"
	// VariantDashed renders a pill-rounded amber/accent dashed card (ideal for endpoints, listeners, or queues).
	VariantDashed CardVariant = "dashed"
)

// Field is a single key-value row displayed inside the Node Inspector.
type Field struct {
	Label string
	Value string
}

// RelatedItem is a compact item displayed in the Inspector's related-items list.
type RelatedItem struct {
	Title    string
	Subtitle string
	Badge    string
	Tone     AccentTone
}

// Node defines one domain-agnostic node in a hierarchical topology graph.
type Node struct {
	ID         string
	ParentID   string // empty for root node(s)
	Title      string
	Subtitle   string
	MetaLine   string
	KindLabel  string // short badge shown in Inspector header (e.g. "HUB", "GROUP", "ROUTER", "ENDPOINT")
	Accent     AccentTone
	Variant    CardVariant
	Categories []string // optional filter category keys (e.g. "egress", "ingress", "event")
	CopyValue  string   // optional text copied via context menu (defaults to Title)
	SearchText string   // optional extra keywords matched by search

	// Inspector details
	Fields         []Field
	CodeBlockTitle string
	CodeBlock      string
	RelatedTitle   string
	Related        []RelatedItem

	// Optional explicit card dimensions (defaults based on depth/variant when 0)
	Width  float32
	Height float32
}

// Edge defines a directed connection between two nodes.
type Edge struct {
	ID       string
	FromID   string
	ToID     string
	Label    string // optional mid-edge pill badge (e.g. "HTTPS :443", "gRPC", "SQL")
	Category string // optional filter category key
	Accent   AccentTone
	Dashed   bool
}

// CategoryOption defines one filter chip shown in the topology toolbar.
type CategoryOption struct {
	Key   string // "all" matches everything
	Label string
}

// StatItem is one metric displayed in the top-left floating stats bar.
type StatItem struct {
	Label string
	Value string
}

// LegendItem is one entry displayed in the top-right floating legend bar.
type LegendItem struct {
	Label  string
	Tone   AccentTone
	Dashed bool
}

// Graph is the domain-agnostic topology input model.
type Graph struct {
	Title      string
	StatusText string
	Nodes      []Node
	Edges      []Edge
	Categories []CategoryOption
	Stats      []StatItem
	Legend     []LegendItem
}

// LayoutNode is a visible, positioned node computed by BuildLayout.
type LayoutNode struct {
	Node
	Level          int
	Collapsible    bool
	Collapsed      bool
	HiddenChildren int
	X              float32
	Y              float32
	W              float32
	H              float32
}

// FilterOptions controls category, text search, collapse, and subtree focus isolation.
type FilterOptions struct {
	Category    string          // "all" or empty shows all categories
	SearchQuery string          // case-insensitive substring filter
	Collapsed   map[string]bool // node IDs currently collapsed
	FocusNodeID string          // when non-empty, isolates this node's ancestor path + subtree
}

// LayoutGraph is the filtered, laid-out visual graph ready for canvas rendering.
type LayoutGraph struct {
	Nodes          []*LayoutNode
	Edges          []Edge
	CanvasW        float32
	CanvasH        float32
	CategoryCounts map[string]int
	TotalNodes     int
	TotalEdges     int
}

// Point stores a user-dragged delta offset (in logical canvas coordinates) for one node.
type Point struct {
	DX float32
	DY float32
}
