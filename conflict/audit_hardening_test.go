// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package conflict

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestValidateFileNameAndDotfileSuggestUnique(t *testing.T) {
	invalid := []string{"", ".", "..", "a/b", "a\\b", "bad:name", "CON", "nul.txt", "trail.", "trail ", "bad\x00name"}
	for _, name := range invalid {
		if msg := ValidateFileName(name); msg == "" {
			t.Fatalf("expected ValidateFileName(%q) to fail", name)
		}
	}
	if msg := ValidateFileName("report-2026.pdf"); msg != "" {
		t.Fatalf("expected valid filename, got %q", msg)
	}
	existing := map[string]bool{".gitignore": true}
	got := SuggestUniqueName(".gitignore", existing, true)
	if got != ".gitignore (2)" {
		t.Fatalf("expected dotfile suffix .gitignore (1), got %q", got)
	}
}

func TestPromptBusyGuard(t *testing.T) {
	st := NewModalState()
	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()

	done := make(chan Decision, 1)
	go func() {
		dec, _ := st.Prompt(ctx1, Request{DestDir: "/dest", Incoming: FileMeta{Name: "a.txt"}, Existing: FileMeta{Name: "a.txt"}}, nil)
		done <- dec
	}()

	deadline := time.Now().Add(time.Second)
	for !st.Open.Peek() && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	_, err := st.Prompt(context.Background(), Request{DestDir: "/dest", Incoming: FileMeta{Name: "b.txt"}, Existing: FileMeta{Name: "b.txt"}}, nil)
	if !errors.Is(err, ErrPromptBusy) {
		t.Fatalf("expected ErrPromptBusy on concurrent Prompt, got %v", err)
	}
	cancel1()
	<-done
}
