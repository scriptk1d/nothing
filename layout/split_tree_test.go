// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package layout

import (
	"reflect"
	"testing"
)

func TestSplitTreeOperations(t *testing.T) {
	st := NewSplitTree("pane-1")
	if st.IsSplit() {
		t.Fatalf("single pane should not report split")
	}

	if !st.Split("pane-1", "pane-2", SplitRight) {
		t.Fatalf("SplitRight failed")
	}
	if !st.IsSplit() {
		t.Fatalf("expected split after SplitRight")
	}
	if got := st.LeafIDs(); !reflect.DeepEqual(got, []string{"pane-1", "pane-2"}) {
		t.Fatalf("unexpected leaves after SplitRight: %v", got)
	}

	if !st.Split("pane-2", "pane-3", SplitUp) {
		t.Fatalf("SplitUp failed")
	}
	if got := st.LeafIDs(); !reflect.DeepEqual(got, []string{"pane-1", "pane-3", "pane-2"}) {
		t.Fatalf("unexpected leaves after SplitUp: %v", got)
	}

	st.ToggleZoom("pane-3")
	if st.ZoomedPaneID.Peek() != "pane-3" {
		t.Fatalf("expected pane-3 zoomed")
	}

	if !st.Remove("pane-3") {
		t.Fatalf("Remove(pane-3) failed")
	}
	if st.ZoomedPaneID.Peek() != "" {
		t.Fatalf("removing zoomed pane should clear ZoomedPaneID")
	}
	if got := st.LeafIDs(); !reflect.DeepEqual(got, []string{"pane-1", "pane-2"}) {
		t.Fatalf("unexpected leaves after Remove: %v", got)
	}
}
