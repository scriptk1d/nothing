// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package tree

import (
	"testing"
	"time"
)

func TestComputeRailsAndDoubleClick(t *testing.T) {
	depths := []int{0, 1, 2, 2, 1}
	rails := ComputeRails(depths)
	if len(rails) != len(depths) {
		t.Fatalf("unexpected rails length %d", len(rails))
	}
	if rails[0].Depth != 0 || rails[0].IndentPx() != 0 {
		t.Fatalf("root depth 0 should have zero indent")
	}
	if rails[1].IsLastSibling {
		t.Fatalf("index 1 has sibling at index 4, must not be last")
	}
	if !rails[2].AncestorContinuesAt(0) {
		t.Fatalf("index 2 ancestor level 0 should continue toward index 4")
	}
	if !rails[3].IsLastSibling {
		t.Fatalf("index 3 should be last sibling at depth 2")
	}
	if !rails[4].IsLastSibling {
		t.Fatalf("index 4 should be last sibling at depth 1")
	}

	var dc DoubleClickTracker
	dc.Window = 200 * time.Millisecond
	if dc.RegisterClick("folder-a") {
		t.Fatalf("first click must not trigger double click")
	}
	if !dc.RegisterClick("folder-a") {
		t.Fatalf("second rapid click must trigger double click")
	}
	if dc.RegisterClick("folder-a") {
		t.Fatalf("third click after reset must start new cycle")
	}
}
