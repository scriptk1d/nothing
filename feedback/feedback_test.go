// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package feedback

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFeedbackPrimitivesRenderHeadlessly(t *testing.T) {
	tm := NewToastManager(3)
	id1 := tm.Push("Saved", "Configuration written", ToneSuccess)
	tm.Push("Warning", "High memory pressure", ToneWarning)
	tm.Push("Info", "Sync queued", ToneAccent)
	id4 := tm.Push("Overflow", "Evicts oldest toast", ToneNeutral)

	items := tm.Items.Peek()
	if len(items) != 3 || items[0].ID == id1 || items[2].ID != id4 {
		t.Fatalf("expected bounded toast queue of 3 items, got %+v", items)
	}

	img := ui.Render(func() {
		ui.Box().Children(func() {
			Alert("Ready", "Zero sibling dependencies", ToneSuccess, func() {})
			Progress(64, ToneAccent, "Pipeline")
			Skeleton(120, 14, 4)
			EmptyState(nil, "Empty", "Nothing to display", nil)
			RenderToastViewport(tm)
		})
	}, 420, 300, 1.0)
	if img == nil || img.Bounds().Dx() != 420 {
		t.Fatal("ui.Render failed")
	}

	tm.Dismiss(id4)
	if len(tm.Items.Peek()) != 2 {
		t.Fatal("expected 2 toasts after Dismiss")
	}
	tm.Clear()
	if len(tm.Items.Peek()) != 0 {
		t.Fatal("expected 0 toasts after Clear")
	}
}
