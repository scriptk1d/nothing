// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package layout

import (
	"fmt"
	"sync/atomic"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Direction specifies one of the 4 cardinal directions for splitting a pane.
type Direction string

const (
	SplitUp    Direction = "up"
	SplitDown  Direction = "down"
	SplitLeft  Direction = "left"
	SplitRight Direction = "right"
)

// SplitNode represents either a single pane leaf (PaneID != "") or an internal
// horizontal/vertical split container (First and Second non-nil).
type SplitNode struct {
	ID     string
	PaneID string
	Axis   string // "horizontal" (Left | Right) or "vertical" (Up / Down)
	Pct    *ui.Signal[float32]
	First  *SplitNode
	Second *SplitNode
}

var nodeSeq atomic.Uint64

// NewLeaf creates a leaf SplitNode bound to paneID.
func NewLeaf(paneID string) *SplitNode {
	return &SplitNode{
		ID:     fmt.Sprintf("sp-leaf-%d", nodeSeq.Add(1)),
		PaneID: paneID,
	}
}

// IsLeaf reports whether n has no child split branches.
func (n *SplitNode) IsLeaf() bool {
	return n != nil && n.First == nil && n.Second == nil
}

// Clone deep-copies the split tree structure (preserving reactive Pct signals).
func (n *SplitNode) Clone() *SplitNode {
	if n == nil {
		return nil
	}
	cp := *n
	cp.First = n.First.Clone()
	cp.Second = n.Second.Clone()
	return &cp
}

// LeafIDs returns all leaf PaneIDs in visual left-to-right / top-to-bottom order.
func (n *SplitNode) LeafIDs() []string {
	var out []string
	collectLeaves(n, &out)
	return out
}

func collectLeaves(n *SplitNode, out *[]string) {
	if n == nil {
		return
	}
	if n.IsLeaf() {
		if n.PaneID != "" {
			*out = append(*out, n.PaneID)
		}
		return
	}
	collectLeaves(n.First, out)
	collectLeaves(n.Second, out)
}

// SplitTree manages reactive 4-directional recursive split panes, active focus,
// non-destructive single-pane zoom, and drag-to-snap auto-collapse.
type SplitTree struct {
	Root         *ui.Signal[*SplitNode]
	ActivePaneID *ui.Signal[string]
	ZoomedPaneID *ui.Signal[string]
	SnapCollapse bool // when true, dragging splitter below 14% or above 86% collapses the branch
}

// NewSplitTree creates a SplitTree initialized with a single leaf pane.
func NewSplitTree(initialPaneID string) *SplitTree {
	var root *SplitNode
	if initialPaneID != "" {
		root = NewLeaf(initialPaneID)
	}
	return &SplitTree{
		Root:         ui.NewSignal(root),
		ActivePaneID: ui.NewSignal(initialPaneID),
		ZoomedPaneID: ui.NewSignal(""),
		SnapCollapse: true,
	}
}

// LeafIDs returns all visible leaf PaneIDs in visual order.
func (t *SplitTree) LeafIDs() []string {
	if t == nil || t.Root == nil {
		return nil
	}
	return t.Root.Peek().LeafIDs()
}

// Count returns the number of mounted leaf panes.
func (t *SplitTree) Count() int {
	return len(t.LeafIDs())
}

// IsSplit reports whether 2 or more panes are currently mounted.
func (t *SplitTree) IsSplit() bool {
	return t.Count() >= 2
}

// Equalize resets every internal split branch ratio in the tree back to 50/50.
func (t *SplitTree) Equalize() {
	if t == nil || t.Root == nil {
		return
	}
	var walk func(n *SplitNode)
	walk = func(n *SplitNode) {
		if n == nil || n.IsLeaf() {
			return
		}
		if n.Pct != nil {
			n.Pct.Set(50)
		}
		walk(n.First)
		walk(n.Second)
	}
	walk(t.Root.Peek())
}

// Split splits targetPaneID in dir, mounting newPaneID beside it, and focuses newPaneID.
func (t *SplitTree) Split(targetPaneID, newPaneID string, dir Direction) bool {
	if t == nil || targetPaneID == "" || newPaneID == "" || targetPaneID == newPaneID {
		return false
	}
	cur := t.Root.Peek()
	if cur == nil {
		cur = NewLeaf(targetPaneID)
	}
	next, ok := replaceLeafWithSplit(cur.Clone(), targetPaneID, newPaneID, dir)
	if !ok {
		return false
	}
	t.Root.Set(next)
	t.ActivePaneID.Set(newPaneID)
	return true
}

// Remove closes paneID and promotes its sibling cleanly.
func (t *SplitTree) Remove(paneID string) bool {
	if t == nil || paneID == "" {
		return false
	}
	cur := t.Root.Peek()
	if cur == nil {
		return false
	}
	next, removed := removeLeaf(cur.Clone(), paneID)
	if !removed {
		return false
	}
	t.Root.Set(next)
	if t.ZoomedPaneID.Peek() == paneID || !t.IsSplit() {
		t.ZoomedPaneID.Set("")
	}
	if t.ActivePaneID.Peek() == paneID {
		leaves := next.LeafIDs()
		if len(leaves) > 0 {
			t.ActivePaneID.Set(leaves[0])
		} else {
			t.ActivePaneID.Set("")
		}
	}
	return true
}

// ToggleZoom toggles temporary non-destructive maximize on paneID when split.
func (t *SplitTree) ToggleZoom(paneID string) {
	if t == nil || !t.IsSplit() {
		return
	}
	if t.ZoomedPaneID.Peek() == paneID {
		t.ZoomedPaneID.Set("")
	} else {
		t.ZoomedPaneID.Set(paneID)
	}
}

func (t *SplitTree) collapseBranch(branchID string, keepSecond bool) {
	if t == nil || branchID == "" {
		return
	}
	cur := t.Root.Peek()
	if cur == nil {
		return
	}
	next, ok := collapseBranchNode(cur.Clone(), branchID, keepSecond)
	if !ok {
		return
	}
	t.Root.Set(next)
	if !t.IsSplit() {
		t.ZoomedPaneID.Set("")
	}
	leaves := next.LeafIDs()
	if len(leaves) > 0 {
		t.ActivePaneID.Set(leaves[0])
	}
}

// Render mounts the reactive split-pane workspace, invoking renderPane for each visible leaf.
func (t *SplitTree) Render(renderPane func(paneID string, focused bool)) {
	if t == nil || renderPane == nil {
		return
	}
	ui.Dynamic(func() {
		root := t.Root.Get()
		if root == nil {
			return
		}
		if zoomID := t.ZoomedPaneID.Get(); zoomID != "" && !root.IsLeaf() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1)).Children(func() {
				renderPane(zoomID, true)
			})
			return
		}
		t.renderNode(root, renderPane)
	})
}

func (t *SplitTree) renderNode(node *SplitNode, renderPane func(paneID string, focused bool)) {
	if node == nil {
		return
	}
	if node.IsLeaf() {
		pid := node.PaneID
		ui.Column().
			OnPressInside(func() {
				if t.ActivePaneID.Peek() != pid {
					t.ActivePaneID.Set(pid)
				}
			}).
			Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).
			Children(func() {
				renderPane(pid, t.ActivePaneID.Get() == pid)
			})
		return
	}

	pctSig := node.Pct
	if pctSig == nil {
		pctSig = ui.NewSignal[float32](50)
	}
	branchID := node.ID
	first := node.First
	second := node.Second

	if t.SnapCollapse {
		ui.Effect(func() {
			p := pctSig.Get()
			if p <= 14.0 {
				t.collapseBranch(branchID, true)
			} else if p >= 86.0 {
				t.collapseBranch(branchID, false)
			}
		})
	}

	if node.Axis == "vertical" {
		ui.SplitVerticalPercent(pctSig,
			func() { t.renderNode(first, renderPane) },
			func() { t.renderNode(second, renderPane) },
		).Limits(ui.SplitLimits{FirstMin: 0, SecondMin: 0}).
			Reset(50).
			Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1))
	} else {
		ui.SplitPercent(pctSig,
			func() { t.renderNode(first, renderPane) },
			func() { t.renderNode(second, renderPane) },
		).Limits(ui.SplitLimits{FirstMin: 0, SecondMin: 0}).
			Reset(50).
			Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1))
	}
}

func replaceLeafWithSplit(node *SplitNode, targetPaneID, newPaneID string, dir Direction) (*SplitNode, bool) {
	if node == nil {
		return nil, false
	}
	if node.IsLeaf() {
		if node.PaneID != targetPaneID {
			return node, false
		}
		axis := "horizontal"
		if dir == SplitUp || dir == SplitDown {
			axis = "vertical"
		}
		existingLeaf := NewLeaf(targetPaneID)
		createdLeaf := NewLeaf(newPaneID)
		first, second := existingLeaf, createdLeaf
		if dir == SplitUp || dir == SplitLeft {
			first, second = createdLeaf, existingLeaf
		}
		return &SplitNode{
			ID:     fmt.Sprintf("sp-branch-%d", nodeSeq.Add(1)),
			Axis:   axis,
			Pct:    ui.NewSignal[float32](50),
			First:  first,
			Second: second,
		}, true
	}
	if f, ok := replaceLeafWithSplit(node.First, targetPaneID, newPaneID, dir); ok {
		cp := *node
		cp.First = f
		return &cp, true
	}
	if sec, ok := replaceLeafWithSplit(node.Second, targetPaneID, newPaneID, dir); ok {
		cp := *node
		cp.Second = sec
		return &cp, true
	}
	return node, false
}

func removeLeaf(node *SplitNode, removePaneID string) (*SplitNode, bool) {
	if node == nil {
		return nil, false
	}
	if node.IsLeaf() {
		if node.PaneID == removePaneID {
			return nil, true
		}
		return node, false
	}
	if nextFirst, removed := removeLeaf(node.First, removePaneID); removed {
		if nextFirst == nil {
			return node.Second, true
		}
		cp := *node
		cp.First = nextFirst
		return &cp, true
	}
	if nextSec, removed := removeLeaf(node.Second, removePaneID); removed {
		if nextSec == nil {
			return node.First, true
		}
		cp := *node
		cp.Second = nextSec
		return &cp, true
	}
	return node, false
}

func collapseBranchNode(node *SplitNode, branchID string, keepSecond bool) (*SplitNode, bool) {
	if node == nil || node.IsLeaf() {
		return node, false
	}
	if node.ID == branchID {
		if keepSecond {
			return node.Second, true
		}
		return node.First, true
	}
	if f, ok := collapseBranchNode(node.First, branchID, keepSecond); ok {
		cp := *node
		cp.First = f
		return &cp, true
	}
	if sec, ok := collapseBranchNode(node.Second, branchID, keepSecond); ok {
		cp := *node
		cp.Second = sec
		return &cp, true
	}
	return node, false
}
