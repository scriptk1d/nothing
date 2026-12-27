// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import "testing"

func TestManagerOpenFocusShadeMaximizeClose(t *testing.T) {
	m := NewManager()
	w1 := m.Open(SubWindowSpec{ID: "metrics", Title: "Live Metrics"})
	w2 := m.Open(SubWindowSpec{ID: "logs", Title: "System Logs"})

	if w1 == nil || w2 == nil {
		t.Fatal("expected non-nil sub-windows")
	}
	if m.Active.Peek() != "logs" {
		t.Fatalf("expected active=logs, got %q", m.Active.Peek())
	}

	m.BringToFront("metrics")
	z := m.ZOrder.Peek()
	if len(z) != 2 || z[1] != "metrics" {
		t.Fatalf("expected metrics at top of z-order, got %v", z)
	}

	m.ToggleShade("metrics")
	if !w1.Shaded.Peek() {
		t.Fatal("expected metrics to be shaded")
	}

	m.ToggleMaximize("metrics")
	if !w1.Maximized.Peek() || w1.Shaded.Peek() {
		t.Fatal("expected ToggleMaximize to maximize and unshade")
	}

	m.Close("metrics")
	if m.Find("metrics") != nil {
		t.Fatal("expected metrics to be removed after Close")
	}
	if m.Active.Peek() != "logs" {
		t.Fatalf("expected active to fall back to logs, got %q", m.Active.Peek())
	}
}

func TestReorderPinnedFirst(t *testing.T) {
	tabs := []TabItem{
		{ID: "a", Title: "Alpha", Pinned: false},
		{ID: "b", Title: "Beta", Pinned: true},
		{ID: "c", Title: "Gamma", Pinned: false},
		{ID: "d", Title: "Delta", Pinned: true},
	}
	got := ReorderPinnedFirst(tabs)
	want := []string{"b", "d", "a", "c"}
	for i, id := range want {
		if got[i].ID != id {
			t.Fatalf("index %d: expected %q, got %q", i, id, got[i].ID)
		}
	}
}
