// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package topology

import s "github.com/egoist/mygo/style"

// Status normalizes node health states for semantic color coding.
type Status string

const (
	StatusOnline  Status = "online"
	StatusIdle    Status = "idle"
	StatusWarning Status = "warning"
	StatusError   Status = "error"
	StatusSaved   Status = "saved"
)

// Point represents a 2D coordinate or drag offset in logical graph units.
type Point struct {
	DX float32
	DY float32
}

// Node represents one vertex in a layered or free-form topology graph.
type Node struct {
	ID          string
	Column      int               // 0-based column index for layered DAG layout
	Domain      string            // logical scope/category (e.g. "mesh", "gateway", "service")
	Title       string
	Subtitle    string
	Address     string
	Badge       string
	ScopeLabel  string
	Status      Status
	LatencyText string
	TrafficText string
	Metadata    map[string]string // optional key-value details shown in the Inspector

	// Computed layout coordinates in logical canvas units.
	X float32
	Y float32
	W float32
	H float32
}

// Edge represents a directed connectivity edge between two nodes.
type Edge struct {
	ID     string
	FromID string
	ToID   string
	Label  string
	Active bool
	Domain string
}

// Graph is an immutable snapshot of topology nodes, edges, and canvas dimensions.
type Graph struct {
	Scope       string
	Query       string
	Nodes       []Node
	Edges       []Edge
	CanvasW     float32
	CanvasH     float32
	Counts      map[string]int
	ColumnCount []int
}

// ScopeOption defines one scope filter pill rendered in the topology toolbar.
type ScopeOption struct {
	Key   string
	Label string
}

// LayoutOptions configures automatic layered multi-column DAG placement.
type LayoutOptions struct {
	ColumnWidth float32
	ColumnGap   float32
	NodeHeight  float32
	NodeGap     float32
	PadX        float32
	PadY        float32
	MinColumns  int
}

// DefaultLayoutOptions returns ergonomic spacing defaults matching myterm's Topology Studio.
func DefaultLayoutOptions() LayoutOptions {
	return LayoutOptions{
		ColumnWidth: 204,
		ColumnGap:   68,
		NodeHeight:  68,
		NodeGap:     16,
		PadX:        28,
		PadY:        46,
		MinColumns:  4,
	}
}

// StatusColor returns the semantic accent color for a node status.
func StatusColor(st Status) s.Color {
	switch st {
	case StatusOnline:
		return s.Hex("#a6e3a1")
	case StatusIdle, StatusWarning:
		return s.Hex("#f9e2af")
	case StatusError:
		return s.Hex("#f38ba8")
	default:
		return s.Hex("#6c7086")
	}
}
