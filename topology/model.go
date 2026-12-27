// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package topology provides a general-purpose, ReactFlow-inspired interactive
// node-graph and diagram editor for MyGo. It supports freeform node placement
// and collision-free hierarchical auto-layout, multi-select marquee box selection
// and group dragging, alignment tools, interactive drag-to-connect source/target
// handles, Bezier/SmoothStep/Step/Straight edges with editable mid-edge pill
// badges, snap-to-grid dragging, keyboard shortcuts, undo/redo history, JSON
// import/export, a live interactive MiniMap, collapsible subtrees, category &
// text filtering, floating HUD controls, and a live Node/Multi/Edge Inspector.
package topology

import "encoding/json"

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

// AllTones returns every supported AccentTone in display order.
func AllTones() []AccentTone {
	return []AccentTone{ToneBlue, ToneCyan, ToneViolet, ToneAmber, ToneEmerald, ToneRose, ToneSlate}
}

// CardVariant controls the visual card treatment of a node on the canvas.
type CardVariant string

const (
	// VariantDefault renders a standard rounded surface card with a subtle accent border.
	VariantDefault CardVariant = "default"
	// VariantRoot renders a highlighted root/hub card with a tinted accent background.
	VariantRoot CardVariant = "root"
	// VariantStripe renders a left 4px semantic accent stripe (ideal for groups/tiers).
	VariantStripe CardVariant = "stripe"
	// VariantDashed renders a pill-rounded dashed card (ideal for endpoints, queues, or annotations).
	VariantDashed CardVariant = "dashed"
	// VariantGroup renders a translucent ReactFlow-style subflow/group container frame.
	VariantGroup CardVariant = "group"
)

// AllVariants returns every supported CardVariant in display order.
func AllVariants() []CardVariant {
	return []CardVariant{VariantDefault, VariantRoot, VariantStripe, VariantDashed, VariantGroup}
}

// EdgeType controls how an edge path is routed between two nodes (aligned with ReactFlow).
type EdgeType string

const (
	// EdgeBezier draws a smooth horizontal cubic Bezier curve.
	EdgeBezier EdgeType = "bezier"
	// EdgeSmoothStep draws an orthogonal path with rounded corners.
	EdgeSmoothStep EdgeType = "smoothstep"
	// EdgeStep draws a sharp 90-degree orthogonal elbow path.
	EdgeStep EdgeType = "step"
	// EdgeStraight draws a direct straight line between source and target.
	EdgeStraight EdgeType = "straight"
)

// AllEdgeTypes returns every supported EdgeType in display order.
func AllEdgeTypes() []EdgeType {
	return []EdgeType{EdgeBezier, EdgeSmoothStep, EdgeStep, EdgeStraight}
}

// BackgroundVariant controls the infinite canvas background pattern (aligned with ReactFlow).
type BackgroundVariant string

const (
	BgDots  BackgroundVariant = "dots"
	BgLines BackgroundVariant = "lines"
	BgCross BackgroundVariant = "cross"
	BgNone  BackgroundVariant = "none"
)

// LayoutDirection controls hierarchical auto-layout orientation.
type LayoutDirection string

const (
	// LayoutLR arranges hierarchies horizontally from left to right (default).
	LayoutLR LayoutDirection = "lr"
	// LayoutTB arranges hierarchies vertically from top to bottom.
	LayoutTB LayoutDirection = "tb"
)

// PortSide selects which side of a node card an edge attaches to.
type PortSide string

const (
	// PortAuto uses Right->Left in LR layout and Bottom->Top in TB layout.
	PortAuto   PortSide = ""
	PortRight  PortSide = "right"
	PortLeft   PortSide = "left"
	PortTop    PortSide = "top"
	PortBottom PortSide = "bottom"
)

// AllPortSides returns all explicit and automatic port sides in display order.
func AllPortSides() []PortSide {
	return []PortSide{PortAuto, PortRight, PortLeft, PortTop, PortBottom}
}

// NodePosition stores an explicit logical canvas coordinate for freeform node placement.
type NodePosition struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
}

// Field is a single key-value row displayed inside the Node Inspector.
type Field struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// RelatedItem is a compact item displayed in the Inspector's related-items list.
type RelatedItem struct {
	Title    string     `json:"title"`
	Subtitle string     `json:"subtitle,omitempty"`
	Badge    string     `json:"badge,omitempty"`
	Tone     AccentTone `json:"tone,omitempty"`
}

// Node defines one domain-agnostic node in a topology or flow diagram.
type Node struct {
	ID         string        `json:"id"`
	ParentID   string        `json:"parent_id,omitempty"` // optional parent for hierarchical auto-layout
	Position   *NodePosition `json:"position,omitempty"`  // when set, places the node freely on the canvas
	Title      string        `json:"title"`
	Subtitle   string        `json:"subtitle,omitempty"`
	MetaLine   string        `json:"meta_line,omitempty"`
	KindLabel  string        `json:"kind_label,omitempty"` // short badge shown in Inspector header
	Accent     AccentTone    `json:"accent,omitempty"`
	Variant    CardVariant   `json:"variant,omitempty"`
	Categories []string      `json:"categories,omitempty"`
	CopyValue  string        `json:"copy_value,omitempty"`
	SearchText string        `json:"search_text,omitempty"`

	// Inspector details
	Fields         []Field       `json:"fields,omitempty"`
	CodeBlockTitle string        `json:"code_block_title,omitempty"`
	CodeBlock      string        `json:"code_block,omitempty"`
	RelatedTitle   string        `json:"related_title,omitempty"`
	Related        []RelatedItem `json:"related,omitempty"`

	// Optional explicit card dimensions (defaults based on depth/variant when 0)
	Width  float32 `json:"width,omitempty"`
	Height float32 `json:"height,omitempty"`
}

// Edge defines a directed connection between two nodes.
type Edge struct {
	ID         string     `json:"id"`
	FromID     string     `json:"from_id"`
	ToID       string     `json:"to_id"`
	Label      string     `json:"label,omitempty"`
	Category   string     `json:"category,omitempty"`
	Accent     AccentTone `json:"accent,omitempty"`
	Type       EdgeType   `json:"type,omitempty"` // defaults to EdgeBezier when empty
	SourceSide PortSide   `json:"source_side,omitempty"`
	TargetSide PortSide   `json:"target_side,omitempty"`
	Dashed     bool       `json:"dashed,omitempty"`
	Animated   bool       `json:"animated,omitempty"`
}

// NodeTemplate defines a reusable palette preset for spawning new nodes on the canvas.
type NodeTemplate struct {
	Label     string
	Title     string
	Subtitle  string
	KindLabel string
	Accent    AccentTone
	Variant   CardVariant
	Category  string
	Width     float32
	Height    float32
}

// DefaultNodeTemplates returns general-purpose diagram node presets for the editor palette.
func DefaultNodeTemplates() []NodeTemplate {
	return []NodeTemplate{
		{
			Label:     "Service",
			Title:     "New Service",
			Subtitle:  "worker · v1",
			KindLabel: "SERVICE",
			Accent:    ToneCyan,
			Variant:   VariantDefault,
			Category:  "egress",
		},
		{
			Label:     "Gateway",
			Title:     "New Gateway",
			Subtitle:  "router · active",
			KindLabel: "GATEWAY",
			Accent:    ToneBlue,
			Variant:   VariantStripe,
			Category:  "ingress",
		},
		{
			Label:     "Endpoint",
			Title:     "New Endpoint",
			Subtitle:  "listen · :8080",
			KindLabel: "ENDPOINT",
			Accent:    ToneAmber,
			Variant:   VariantDashed,
			Category:  "listener",
		},
		{
			Label:     "Data Store",
			Title:     "New Data Store",
			Subtitle:  "primary · replica",
			KindLabel: "STORAGE",
			Accent:    ToneEmerald,
			Variant:   VariantDefault,
			Category:  "egress",
		},
		{
			Label:     "Group",
			Title:     "Subflow Group",
			Subtitle:  "zone · container",
			KindLabel: "GROUP",
			Accent:    ToneViolet,
			Variant:   VariantGroup,
			Width:     320,
			Height:    180,
		},
	}
}

// CategoryOption defines one filter chip shown in the topology toolbar.
type CategoryOption struct {
	Key   string `json:"key"` // "all" matches everything
	Label string `json:"label"`
}

// StatItem is one metric displayed in the top-left floating stats bar.
type StatItem struct {
	Label string `json:"label"`
	Value string `json:"value"`
}

// LegendItem is one entry displayed in the top-right floating legend bar.
type LegendItem struct {
	Label  string     `json:"label"`
	Tone   AccentTone `json:"tone"`
	Dashed bool       `json:"dashed,omitempty"`
}

// Graph is the domain-agnostic topology and flow diagram model.
type Graph struct {
	Title      string           `json:"title,omitempty"`
	StatusText string           `json:"status_text,omitempty"`
	Nodes      []Node           `json:"nodes"`
	Edges      []Edge           `json:"edges"`
	Categories []CategoryOption `json:"categories,omitempty"`
	Stats      []StatItem       `json:"stats,omitempty"`
	Legend     []LegendItem     `json:"legend,omitempty"`
}

// Clone returns a deep copy of g safe for independent mutation or undo snapshots.
func (g *Graph) Clone() *Graph {
	if g == nil {
		return nil
	}
	cp := *g
	if g.Nodes != nil {
		cp.Nodes = make([]Node, len(g.Nodes))
		for i, n := range g.Nodes {
			nc := n
			if n.Position != nil {
				p := *n.Position
				nc.Position = &p
			}
			if n.Categories != nil {
				nc.Categories = append([]string(nil), n.Categories...)
			}
			if n.Fields != nil {
				nc.Fields = append([]Field(nil), n.Fields...)
			}
			if n.Related != nil {
				nc.Related = append([]RelatedItem(nil), n.Related...)
			}
			cp.Nodes[i] = nc
		}
	}
	if g.Edges != nil {
		cp.Edges = append([]Edge(nil), g.Edges...)
	}
	if g.Categories != nil {
		cp.Categories = append([]CategoryOption(nil), g.Categories...)
	}
	if g.Stats != nil {
		cp.Stats = append([]StatItem(nil), g.Stats...)
	}
	if g.Legend != nil {
		cp.Legend = append([]LegendItem(nil), g.Legend...)
	}
	return &cp
}

// ExportJSON serializes g to indented JSON for persistence or sharing.
func (g *Graph) ExportJSON() ([]byte, error) {
	if g == nil {
		return []byte("{}"), nil
	}
	return json.MarshalIndent(g, "", "  ")
}

// ImportJSON deserializes a Graph from JSON bytes.
func ImportJSON(data []byte) (*Graph, error) {
	var g Graph
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, err
	}
	return &g, nil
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
	Direction   LayoutDirection // LayoutLR (default) or LayoutTB
}

// LayoutGraph is the filtered, laid-out visual graph ready for canvas rendering.
type LayoutGraph struct {
	Nodes          []*LayoutNode
	Edges          []Edge
	Direction      LayoutDirection
	CanvasW        float32
	CanvasH        float32
	CategoryCounts map[string]int
	TotalNodes     int
	TotalEdges     int
}

// Point stores a transient drag delta offset (in logical canvas coordinates) for one node.
type Point struct {
	DX float32
	DY float32
}

// ConnectionDraft tracks an in-progress interactive edge creation wire.
type ConnectionDraft struct {
	FromNodeID  string
	FromX       float32 // logical world X of source handle
	FromY       float32 // logical world Y of source handle
	CursorX     float32 // logical world X of live cursor
	CursorY     float32 // logical world Y of live cursor
	HoverNodeID string  // target node ID currently hovered, if valid
}

// SelectionBox stores an active rubber-band marquee selection rectangle in canvas-local pixels.
type SelectionBox struct {
	X1 float32
	Y1 float32
	X2 float32
	Y2 float32
}

// SnapGuide represents a magnetic alignment helper line rendered during node dragging.
type SnapGuide struct {
	Horizontal bool    // true = horizontal line at Y=Pos; false = vertical line at X=Pos
	Pos        float32 // logical world coordinate of the alignment axis
	Start      float32 // logical start extent along the orthogonal axis
	End        float32 // logical end extent along the orthogonal axis
}
