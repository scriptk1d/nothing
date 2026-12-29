// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package keymap

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestParsePlusKey(t *testing.T) {
	mods, key, ok := Parse("Ctrl++")
	if !ok {
		t.Fatal("Parse(Ctrl++) failed")
	}
	if mods&ui.Ctrl == 0 || key != ui.KeyEqual {
		t.Fatalf("expected ui.Ctrl + KeyEqual, got mods=%v key=%v", mods, key)
	}
	_, key2, ok2 := Parse("+")
	if !ok2 || key2 != ui.KeyEqual {
		t.Fatalf("expected KeyEqual for '+', got ok=%v key=%v", ok2, key2)
	}
}
