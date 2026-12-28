// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package keymap

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestKeymapStudioRecordRetainsFocusAndCapturesFirstKeystroke(t *testing.T) {
	reg := NewRegistry([]ActionSpec{
		{ID: "palette", Label: "Command Palette", DefaultBinding: "Ctrl+K"},
		{ID: "reload", Label: "Reload Graph", DefaultBinding: "Ctrl+R"},
	})
	triggered := ""

	tester := ui.NewTester(func() {
		reg.BindShortcuts(func(actionID string) {
			triggered = actionID
		})
		RenderStudio(reg, StudioOptions{})
	}, 720, 440)
	defer tester.Close()

	// Click Record for "palette" -> button must stay mounted & focused so the very next chord is captured!
	if err := tester.Click("record:palette"); err != nil {
		t.Fatalf("click record:palette failed: %v", err)
	}
	if reg.RecordingID.Peek() != "palette" {
		t.Fatalf("expected RecordingID=palette, got %q", reg.RecordingID.Peek())
	}
	if !tester.Focused("record:palette") {
		t.Fatal("expected record:palette button to retain focus instead of unmounting on click")
	}

	tester.Key(ui.Ctrl|ui.Shift, ui.KeyP)
	if reg.RecordingID.Peek() != "" {
		t.Fatalf("expected RecordingID cleared after chord capture, got %q", reg.RecordingID.Peek())
	}
	if got := reg.Binding("palette"); got != "Ctrl+Shift+P" {
		t.Fatalf("expected recorded binding 'Ctrl+Shift+P', got %q", got)
	}

	// Verify BindShortcuts reactively re-bound the new chord!
	tester.Key(ui.Ctrl|ui.Shift, ui.KeyP)
	if triggered != "palette" {
		t.Fatalf("expected reactive BindShortcuts to trigger 'palette' on Ctrl+Shift+P, got %q", triggered)
	}
}
