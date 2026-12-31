// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package feedback

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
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

	tester := ui.NewTester(func() {
		ui.Column().Style(s.Width(420), s.Height(300), s.Padding(12), s.Gap(8), s.Background(s.Hex("#0f172a"))).Children(func() {
			Alert("Ready", "Zero sibling dependencies", ToneSuccess, func() {})
			Progress(64, ToneAccent, "Pipeline")
			ProgressIndeterminate(ToneAccent, "Syncing")
			Spinner(20, ToneSuccess)
			Skeleton(160, 14, 4)
			EmptyState(nil, "Empty", "Nothing to display", nil)
			RenderToastViewport(tm)
		})
	}, 420, 300)
	defer tester.Close()

	pix0 := append([]byte(nil), tester.Image().Pix...)
	tester.Advance(140 * time.Millisecond)
	pix1 := append([]byte(nil), tester.Image().Pix...)
	if bytes.Equal(pix0, pix1) {
		t.Fatal("expected feedback Spinner, ProgressIndeterminate, and shimmer Skeleton to animate")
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

func TestToastAutoDismissesAfterTimeout(t *testing.T) {
	tm := NewToastManager(4)
	tm.DefaultDuration = 2 * time.Second
	id := tm.Push("Theme Applied", "Gruvbox Studio", ToneAccent)
	stickyID := tm.PushWithDuration("Sticky", "Stays until closed", ToneWarning, -1, "", nil)

	tester := ui.NewTester(func() {
		ui.Box().Style(s.Width(420), s.Height(300)).Children(func() {
			RenderToastViewport(tm)
		})
	}, 420, 300)
	defer tester.Close()

	// Paint initial frame to register expiry timestamps.
	_ = tester.Image()
	if len(tm.Items.Peek()) != 2 {
		t.Fatalf("expected 2 toasts initially, got %d", len(tm.Items.Peek()))
	}

	// Advance past the 2s auto-dismiss timeout; RenderToastViewport should dismiss id automatically.
	tester.Advance(2100 * time.Millisecond)
	_ = tester.Image()

	items := tm.Items.Peek()
	if len(items) != 1 || items[0].ID != stickyID {
		t.Fatalf("expected timed toast %s to auto-dismiss and sticky %s to remain, got %+v", id, stickyID, items)
	}
	tm.Clear()
}
