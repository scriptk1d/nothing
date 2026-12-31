// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package table

import "testing"

func TestHCISelectionClearAndPrune(t *testing.T) {
	sel := NewSelectedKeys("a", "b", "c")
	removed := PruneSelectedKeys(sel, []string{"b", "d"})
	if removed != 2 {
		t.Fatalf("expected 2 pruned keys, got %d", removed)
	}
	if !sel.Peek()["b"] || len(sel.Peek()) != 1 {
		t.Fatalf("expected only key b remaining, got %v", sel.Peek())
	}
	ClearSelection(sel)
	if len(sel.Peek()) != 0 {
		t.Fatalf("expected empty selection after ClearSelection, got %v", sel.Peek())
	}
}
