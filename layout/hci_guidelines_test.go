// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package layout

import "testing"

func TestHCISplitRatioAndUndoRedo(t *testing.T) {
	tree := NewSplitTree("p1")
	tree.Split("p1", "p2", SplitRight)
	root := tree.Root.Peek()
	if root == nil || root.IsLeaf() {
		t.Fatalf("expected split branch root")
	}
	if !tree.SetRatio(root.ID, 65) {
		t.Fatalf("expected SetRatio to succeed")
	}
	if got := tree.Root.Peek().Pct.Peek(); got != 65 {
		t.Fatalf("expected ratio 65, got %v", got)
	}
	if !tree.AdjustRatio(root.ID, -10) {
		t.Fatalf("expected AdjustRatio to succeed")
	}
	if got := tree.Root.Peek().Pct.Peek(); got != 55 {
		t.Fatalf("expected ratio 55, got %v", got)
	}
	if !tree.Undo() {
		t.Fatalf("expected Undo to succeed")
	}
	if got := tree.Root.Peek().Pct.Peek(); got != 65 {
		t.Fatalf("expected ratio 65 after Undo, got %v", got)
	}
	if !tree.Redo() {
		t.Fatalf("expected Redo to succeed")
	}
	if got := tree.Root.Peek().Pct.Peek(); got != 55 {
		t.Fatalf("expected ratio 55 after Redo, got %v", got)
	}
}
