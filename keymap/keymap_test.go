// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package keymap

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestParseAndCanonical(t *testing.T) {
	mods, key, ok := Parse("cmd + shift + p")
	if !ok || mods != (ui.Ctrl|ui.Shift) || key != ui.KeyP {
		t.Fatalf("unexpected Parse result: mods=%v key=%v ok=%v", mods, key, ok)
	}
	canon, ok := Canonical("opt + ctrl + k")
	if !ok || canon != "Ctrl+Alt+K" {
		t.Fatalf("expected Ctrl+Alt+K, got %q (ok=%v)", canon, ok)
	}
	if _, ok := Canonical("InvalidMod+K"); ok {
		t.Fatal("expected invalid modifier to fail")
	}
}

func TestDetectConflicts(t *testing.T) {
	warnings := DetectConflicts(map[string]string{
		"open": "Ctrl+K",
		"find": "cmd+k",
		"save": "Ctrl+S",
	})
	if len(warnings) != 1 {
		t.Fatalf("expected 1 conflict warning, got %v", warnings)
	}
}

func TestRegistryDispatchAndReset(t *testing.T) {
	reg := NewRegistry([]ActionSpec{
		{ID: "palette", Label: "Command Palette", DefaultBinding: "Ctrl+K"},
		{ID: "save", Label: "Save", DefaultBinding: "Ctrl+S"},
	})

	var lastOverrides map[string]string
	reg.OnChange = func(ov map[string]string) { lastOverrides = ov }

	if err := reg.Set("palette", "Ctrl+Shift+P"); err != nil {
		t.Fatalf("unexpected Set error: %v", err)
	}
	if lastOverrides["palette"] != "Ctrl+Shift+P" {
		t.Fatalf("expected OnChange override, got %v", lastOverrides)
	}
	if err := reg.Set("save", "Ctrl+Shift+P"); err == nil {
		t.Fatal("expected conflict error when assigning duplicate chord")
	}

	triggered := ""
	ok := reg.Dispatch(ui.Cmd|ui.Shift, ui.KeyP, func(actionID string) bool {
		triggered = actionID
		return true
	})
	if !ok || triggered != "palette" {
		t.Fatalf("expected palette dispatch, got ok=%v triggered=%q", ok, triggered)
	}

	reg.ResetAll()
	if got := reg.Binding("palette"); got != "Ctrl+K" {
		t.Fatalf("expected Ctrl+K after ResetAll, got %q", got)
	}
}
