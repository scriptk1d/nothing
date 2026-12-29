// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package conflict

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSuggestUniqueNameBatchSessionAndHeadlessModal(t *testing.T) {
	existing := map[string]bool{"report.pdf": true, "report (2).pdf": true}
	if got := SuggestUniqueName("report.pdf", existing, false); got != "report (3).pdf" {
		t.Fatalf("expected 'report (3).pdf', got %q", got)
	}

	batch := NewBatchSession()
	batch.Record(Decision{Action: ActionSkip, ApplyAll: true})
	if act, cancelled := batch.Remembered(); act != ActionSkip || cancelled {
		t.Fatalf("expected remembered ActionSkip, got act=%q cancelled=%v", act, cancelled)
	}

	st := NewModalState()
	var got Decision
	st.OpenPrompt(Request{
		DestDir:       "/data/exports",
		Incoming:      FileMeta{Name: "report.pdf", Size: 204800, ModTime: time.Now()},
		Existing:      FileMeta{Name: "report.pdf", Size: 102400, ModTime: time.Now().Add(-time.Hour)},
		ExistingNames: []string{"report.pdf"},
		ShowApplyAll:  true,
	}, func(dec Decision) {
		got = dec
	})

	tester := ui.NewTester(func() {
		RenderModal(st)
	}, 640, 440)
	defer tester.Close()

	if !tester.HasText("File Conflict") || !tester.HasText("Overwrite") {
		t.Fatal("expected conflict modal title and action buttons")
	}
	if err := tester.Click("Rename"); err != nil {
		t.Fatalf("click Rename failed: %v", err)
	}
	tester.Frame()

	if got.Action != ActionRenameNew || got.NewName != "report (2).pdf" {
		t.Fatalf("expected ActionRenameNew -> 'report (2).pdf', got %+v", got)
	}
	if st.Open.Peek() {
		t.Fatal("expected modal to close after Rename decision")
	}
}
