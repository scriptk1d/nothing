// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package layout

import (
	"encoding/json"
	"errors"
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
// pane swapping, JSON persistence, non-destructive single-pane zoom, and drag-end snap auto-collapse.
type SplitTree struct {
	Root         *ui.Signal[*SplitNode]
	ActivePaneID *ui.Signal[string]
	ZoomedPaneID *ui.Signal[string]

	// SnapCollapse collapses a split branch when the user finishes dragging a splitter
	// (on PointerRelease) into the outer SnapThreshold percentage band (default 14% / 86%).
	// Unlike eager mid-drag collapsing, evaluating on PointerRelease preserves narrow
	// initial sidebars and lets the user drag back out of the edge zone before releasing.
	undoStack [][]byte
	redoStack [][]byte

	SnapCollapse  bool
	SnapThreshold float32

	// Limits configures optional DIP minimum/maximum pane constraints passed to MyGo's SplitElement.
	// When zero and SnapCollapse is false, a sensible 64 DIP minimum per pane is applied.
	Limits ui.SplitLimits
}

// NewSplitTree creates a SplitTree initialized with a single leaf pane.
func NewSplitTree(initialPaneID string) *SplitTree {
	var root *SplitNode
	if initialPaneID != "" {
		root = NewLeaf(initialPaneID)
	}
	return &SplitTree{
		Root:          ui.NewSignal(root),
		ActivePaneID:  ui.NewSignal(initialPaneID),
		ZoomedPaneID:  ui.NewSignal(""),
		SnapCollapse:  true,
		SnapThreshold: 14.0,
	}
}

// IsActive reactively reports whether paneID currently holds active focus in t.
// Safe to call inside s.Dynamic, ui.Text(func() string), or ui.Show without remounting the pane body.
func (t *SplitTree) IsActive(paneID string) bool {
	if t == nil || t.ActivePaneID == nil {
		return false
	}
	return t.ActivePaneID.Get() == paneID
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

func (t *SplitTree) pushUndo() {
	if t == nil {
		return
	}
	if raw, err := t.ExportJSON(); err == nil {
		t.undoStack = append(t.undoStack, raw)
		if len(t.undoStack) > 30 {
			t.undoStack = t.undoStack[len(t.undoStack)-30:]
		}
		t.redoStack = nil
	}
}

// CanUndo reports whether a split tree layout change can be undone (UI6-4).
func (t *SplitTree) CanUndo() bool {
	return t != nil && len(t.undoStack) > 0
}

// CanRedo reports whether an undone split tree change can be reapplied.
func (t *SplitTree) CanRedo() bool {
	return t != nil && len(t.redoStack) > 0
}

// Undo reverts the last split ratio or layout adjustment (UI6-4).
func (t *SplitTree) Undo() bool {
	if !t.CanUndo() {
		return false
	}
	if cur, err := t.ExportJSON(); err == nil {
		t.redoStack = append(t.redoStack, cur)
	}
	prev := t.undoStack[len(t.undoStack)-1]
	t.undoStack = t.undoStack[:len(t.undoStack)-1]
	return t.ImportJSON(prev) == nil
}

// Redo reapplies the most recently undone split tree layout change.
func (t *SplitTree) Redo() bool {
	if !t.CanRedo() {
		return false
	}
	if cur, err := t.ExportJSON(); err == nil {
		t.undoStack = append(t.undoStack, cur)
	}
	next := t.redoStack[len(t.redoStack)-1]
	t.redoStack = t.redoStack[:len(t.redoStack)-1]
	return t.ImportJSON(next) == nil
}

// SetRatio updates the percentage ratio of branchID directly without dragging (UI6-1).
func (t *SplitTree) SetRatio(branchID string, pct float32) bool {
	if t == nil || t.Root == nil || branchID == "" {
		return false
	}
	clamped := max(float32(5), min(float32(95), pct))
	var found bool
	var walk func(n *SplitNode)
	walk = func(n *SplitNode) {
		if n == nil || n.IsLeaf() || found {
			return
		}
		if n.ID == branchID && n.Pct != nil {
			t.pushUndo()
			n.Pct.Set(clamped)
			found = true
			return
		}
		walk(n.First)
		walk(n.Second)
	}
	walk(t.Root.Peek())
	return found
}

// AdjustRatio nudges the percentage ratio of branchID by deltaPct (UI6-1).
func (t *SplitTree) AdjustRatio(branchID string, deltaPct float32) bool {
	if t == nil || t.Root == nil || branchID == "" || deltaPct == 0 {
		return false
	}
	var cur float32
	var found bool
	var walk func(n *SplitNode)
	walk = func(n *SplitNode) {
		if n == nil || n.IsLeaf() || found {
			return
		}
		if n.ID == branchID && n.Pct != nil {
			cur = n.Pct.Peek()
			found = true
			return
		}
		walk(n.First)
		walk(n.Second)
	}
	walk(t.Root.Peek())
	if !found {
		return false
	}
	return t.SetRatio(branchID, cur+deltaPct)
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

// FocusNext advances focus to the next leaf pane in visual order (wrapping around).
func (t *SplitTree) FocusNext() string {
	return t.focusStep(1)
}

// FocusPrev moves focus to the previous leaf pane in visual order (wrapping around).
func (t *SplitTree) FocusPrev() string {
	return t.focusStep(-1)
}

func (t *SplitTree) focusStep(delta int) string {
	if t == nil {
		return ""
	}
	leaves := t.LeafIDs()
	if len(leaves) == 0 {
		return ""
	}
	cur := t.ActivePaneID.Peek()
	idx := 0
	for i, id := range leaves {
		if id == cur {
			idx = i
			break
		}
	}
	nextIdx := (idx + delta) % len(leaves)
	if nextIdx < 0 {
		nextIdx += len(leaves)
	}
	nextID := leaves[nextIdx]
	t.ActivePaneID.Set(nextID)
	return nextID
}

// Swap exchanges paneA and paneB in-place within the split tree while keeping split ratios intact.
func (t *SplitTree) Swap(paneA, paneB string) bool {
	if t == nil || paneA == "" || paneB == "" || paneA == paneB {
		return false
	}
	cur := t.Root.Peek()
	if cur == nil {
		return false
	}
	cp := cur.Clone()
	var foundA, foundB *SplitNode
	var walk func(n *SplitNode)
	walk = func(n *SplitNode) {
		if n == nil {
			return
		}
		if n.IsLeaf() {
			if n.PaneID == paneA {
				foundA = n
			} else if n.PaneID == paneB {
				foundB = n
			}
			return
		}
		walk(n.First)
		walk(n.Second)
	}
	walk(cp)
	if foundA == nil || foundB == nil {
		return false
	}
	foundA.PaneID, foundB.PaneID = foundB.PaneID, foundA.PaneID
	t.Root.Set(cp)
	return true
}

type serializedSplitNode struct {
	PaneID string               `json:"pane_id,omitempty"`
	Axis   string               `json:"axis,omitempty"`
	Pct    float32              `json:"pct,omitempty"`
	First  *serializedSplitNode `json:"first,omitempty"`
	Second *serializedSplitNode `json:"second,omitempty"`
}

type serializedSplitLayout struct {
	ActivePaneID string               `json:"active_pane_id"`
	ZoomedPaneID string               `json:"zoomed_pane_id,omitempty"`
	Root         *serializedSplitNode `json:"root"`
}

func encodeSplitNode(n *SplitNode) *serializedSplitNode {
	if n == nil {
		return nil
	}
	if n.IsLeaf() {
		return &serializedSplitNode{PaneID: n.PaneID}
	}
	pct := float32(50)
	if n.Pct != nil {
		pct = n.Pct.Peek()
	}
	return &serializedSplitNode{
		Axis:   n.Axis,
		Pct:    pct,
		First:  encodeSplitNode(n.First),
		Second: encodeSplitNode(n.Second),
	}
}

func decodeSplitNode(sn *serializedSplitNode) (*SplitNode, error) {
	if sn == nil {
		return nil, errors.New("layout: nil split node")
	}
	if sn.First == nil && sn.Second == nil {
		if sn.PaneID == "" {
			return nil, errors.New("layout: leaf split node missing pane_id")
		}
		return NewLeaf(sn.PaneID), nil
	}
	if sn.First == nil || sn.Second == nil {
		return nil, errors.New("layout: branch split node requires both first and second children")
	}
	f, err := decodeSplitNode(sn.First)
	if err != nil {
		return nil, err
	}
	sec, err := decodeSplitNode(sn.Second)
	if err != nil {
		return nil, err
	}
	axis := sn.Axis
	if axis != "vertical" {
		axis = "horizontal"
	}
	pct := sn.Pct
	if pct <= 2 || pct >= 98 {
		pct = 50
	}
	return &SplitNode{
		ID:     fmt.Sprintf("sp-branch-%d", nodeSeq.Add(1)),
		Axis:   axis,
		Pct:    ui.NewSignal(pct),
		First:  f,
		Second: sec,
	}, nil
}

// ExportJSON serializes the entire recursive split tree, split percentages, and active focus to JSON.
func (t *SplitTree) ExportJSON() ([]byte, error) {
	if t == nil {
		return nil, errors.New("layout: nil SplitTree")
	}
	payload := serializedSplitLayout{
		ActivePaneID: t.ActivePaneID.Peek(),
		ZoomedPaneID: t.ZoomedPaneID.Peek(),
		Root:         encodeSplitNode(t.Root.Peek()),
	}
	return json.MarshalIndent(payload, "", "  ")
}

// ImportJSON restores a recursive split tree layout previously produced by ExportJSON.
func (t *SplitTree) ImportJSON(data []byte) error {
	if t == nil {
		return errors.New("layout: nil SplitTree")
	}
	var payload serializedSplitLayout
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}
	if payload.Root == nil {
		return errors.New("layout: JSON payload missing root")
	}
	root, err := decodeSplitNode(payload.Root)
	if err != nil {
		return err
	}
	t.Root.Set(root)
	leaves := root.LeafIDs()
	active := payload.ActivePaneID
	validActive := false
	for _, id := range leaves {
		if id == active {
			validActive = true
			break
		}
	}
	if !validActive && len(leaves) > 0 {
		active = leaves[0]
	}
	t.ActivePaneID.Set(active)
	if len(leaves) >= 2 {
		zoomID := ""
		if payload.ZoomedPaneID != "" {
			for _, lid := range leaves {
				if lid == payload.ZoomedPaneID {
					zoomID = payload.ZoomedPaneID
					break
				}
			}
		}
		t.ZoomedPaneID.Set(zoomID)
	} else {
		t.ZoomedPaneID.Set("")
	}
	return nil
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
		curActive := t.ActivePaneID.Peek()
		stillPresent := false
		for _, id := range leaves {
			if id == curActive {
				stillPresent = true
				break
			}
		}
		if !stillPresent {
			t.ActivePaneID.Set(leaves[0])
		}
	}
}

// Render mounts the reactive split-pane workspace without remounting leaf subtrees when
// ActivePaneID changes (preserving button clicks, virtual-list scroll positions, and input focus).
// Callers needing fine-grained reactive focus styling inside a pane should use RenderReactive
// or call t.IsActive(paneID) inside s.Dynamic.
func (t *SplitTree) Render(renderPane func(paneID string, focused bool)) {
	if t == nil || renderPane == nil {
		return
	}
	t.RenderReactive(func(paneID string, isFocused func() bool) {
		renderPane(paneID, t.ActivePaneID.Peek() == paneID)
	})
}

// RenderReactive mounts the reactive split-pane workspace, passing a reactive isFocused
// accessor to each leaf pane so focus indicators update via s.Dynamic without unmounting
// or remounting pane subtrees on PointerPress.
func (t *SplitTree) RenderReactive(renderPane func(paneID string, isFocused func() bool)) {
	if t == nil || renderPane == nil {
		return
	}
	ui.Dynamic(func() {
		root := t.Root.Get()
		if root == nil {
			return
		}
		if zoomID := t.ZoomedPaneID.Get(); zoomID != "" && !root.IsLeaf() {
			ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0)).Children(func() {
				renderPane(zoomID, func() bool { return true })
			})
			return
		}
		t.renderNode(root, renderPane)
	})
}

func (t *SplitTree) effectiveLimits() ui.SplitLimits {
	if t.Limits != (ui.SplitLimits{}) {
		return t.Limits
	}
	if t.SnapCollapse {
		return ui.SplitLimits{FirstMin: 0, SecondMin: 0}
	}
	return ui.SplitLimits{FirstMin: 64, SecondMin: 64}
}

func (t *SplitTree) snapThresholdPct() float32 {
	if t.SnapThreshold > 0 && t.SnapThreshold < 45 {
		return t.SnapThreshold
	}
	return 14.0
}

func (t *SplitTree) renderNode(node *SplitNode, renderPane func(paneID string, isFocused func() bool)) {
	if node == nil {
		return
	}
	if node.IsLeaf() {
		pid := node.PaneID
		isFocused := func() bool {
			return t.ActivePaneID.Get() == pid
		}
		ui.Column().
			OnPressInside(func() {
				if t.ActivePaneID.Peek() != pid {
					t.ActivePaneID.Set(pid)
				}
			}).
			Style(
				s.Width(s.Fill),
				s.Height(s.Fill),
				s.Grow(1),
				s.MinWidth(0),
				s.MinHeight(0),
			).
			Children(func() {
				renderPane(pid, isFocused)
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

	var sp *ui.SplitElement
	if node.Axis == "vertical" {
		sp = ui.SplitVerticalPercent(pctSig,
			func() { t.renderNode(first, renderPane) },
			func() { t.renderNode(second, renderPane) },
		)
	} else {
		sp = ui.SplitPercent(pctSig,
			func() { t.renderNode(first, renderPane) },
			func() { t.renderNode(second, renderPane) },
		)
	}

	splitterDragged := false
	origPct := pctSig.Peek()
	sp.Limits(t.effectiveLimits()).
		Reset(50).
		OnChange(func() {
			splitterDragged = true
		}).
		ObserveInput(func(ev ui.InputEvent) {
			switch ev.Kind {
			case ui.InputPointerDown:
				splitterDragged = false
				origPct = pctSig.Peek()
			case ui.InputKeyDown:
				if splitterDragged && ev.Key == ui.KeyEscape {
					pctSig.Set(origPct)
					splitterDragged = false
				}
			case ui.InputPointerUp:
				if t.SnapCollapse && splitterDragged {
					splitterDragged = false
					p := pctSig.Peek()
					thresh := t.snapThresholdPct()
					if p <= thresh {
						t.collapseBranch(branchID, true)
					} else if p >= 100.0-thresh {
						t.collapseBranch(branchID, false)
					}
				}
			}
		}).
		Style(s.Width(s.Fill), s.Height(s.Fill), s.Grow(1), s.MinWidth(0), s.MinHeight(0))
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
