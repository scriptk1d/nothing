// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package feedback

import (
	"testing"
	"time"
)

func TestHCIToastActionAndDangerStickyAndHistory(t *testing.T) {
	mgr := NewToastManager(2)
	mgr.MaxVisible = 2
	mgr.PushWithAction("Deleted item", "Moved to trash", ToneAccent, "Undo", func() {})
	mgr.Push("Error", "Sync failed", ToneDanger)
	mgr.Push("Info 1", "Saved", ToneSuccess)

	items := mgr.Items.Peek()
	if len(items) != 2 {
		t.Fatalf("expected 2 visible toasts, got %d", len(items))
	}
	for _, it := range items {
		if it.OnAction != nil && it.Duration != 0 {
			t.Fatalf("expected actionable toast to stay sticky (Duration=0), got %v", it.Duration)
		}
	}
	recent := mgr.Recent()
	if len(recent) < 2 {
		t.Fatalf("expected at least 2 archived actionable/danger toasts in Recent(), got %d", len(recent))
	}

	id := mgr.PushWithDuration("Timed", "Auto dismiss", ToneAccent, 2*time.Second, "", nil)
	mgr.expiries[id] = time.Now().Add(2 * time.Second)
	mgr.PauseExpiry(id)
	if _, ok := mgr.pausedRemain[id]; !ok {
		t.Fatalf("expected PauseExpiry to store remaining duration")
	}
	mgr.ResumeExpiry(id)
	if _, ok := mgr.expiries[id]; !ok {
		t.Fatalf("expected ResumeExpiry to restore expiry deadline")
	}
}
