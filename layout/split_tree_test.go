// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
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

func TestSplitTreeSwapFocusCycleAndJSONRoundTrip(t *testing.T) {
	st := NewSplitTree("alpha")
	st.Split("alpha", "beta", SplitRight)
	st.Split("beta", "gamma", SplitDown)

	// Leaves in visual order: alpha, beta, gamma
	if !st.Swap("alpha", "gamma") {
		t.Fatal("Swap(alpha, gamma) failed")
	}
	if got := st.LeafIDs(); !reflect.DeepEqual(got, []string{"gamma", "beta", "alpha"}) {
		t.Fatalf("unexpected leaves after Swap: %v", got)
	}

	st.ActivePaneID.Set("gamma")
	if next := st.FocusNext(); next != "beta" {
		t.Fatalf("expected FocusNext=beta, got %q", next)
	}
	if prev := st.FocusPrev(); prev != "gamma" {
		t.Fatalf("expected FocusPrev=gamma, got %q", prev)
	}
	if wrap := st.FocusPrev(); wrap != "alpha" {
		t.Fatalf("expected FocusPrev wrap=alpha, got %q", wrap)
	}

	// Adjust root branch ratio before JSON serialization
	st.Root.Peek().Pct.Set(35)
	raw, err := st.ExportJSON()
	if err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}

	restored := NewSplitTree("temp")
	if err := restored.ImportJSON(raw); err != nil {
		t.Fatalf("ImportJSON failed: %v", err)
	}
	if got := restored.LeafIDs(); !reflect.DeepEqual(got, []string{"gamma", "beta", "alpha"}) {
		t.Fatalf("unexpected restored leaves: %v", got)
	}
	if restored.ActivePaneID.Peek() != "alpha" {
		t.Fatalf("expected restored active=alpha, got %q", restored.ActivePaneID.Peek())
	}
	if restored.Root.Peek().Pct.Peek() != 35 {
		t.Fatalf("expected restored root Pct=35, got %.1f", restored.Root.Peek().Pct.Peek())
	}
}
