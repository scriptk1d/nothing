// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package nothing_test

import (
	"testing"

	"github.com/scriptk1d/nothing"
	"github.com/scriptk1d/nothing/keymap"
)

func TestFacadeConstructors(t *testing.T) {
	tm := nothing.NewThemeManager("Nord")
	if tm.Name.Peek() != "Nord" {
		t.Fatalf("expected Nord theme, got %q", tm.Name.Peek())
	}

	ed := nothing.NewThemeEditorState()
	if ed.BuildSpec().Name == "" {
		t.Fatal("expected non-empty default theme editor spec name")
	}

	zc := nothing.NewZoomController(125)
	if zc.Percent.Peek() != 125 {
		t.Fatalf("expected 125%% zoom, got %d", zc.Percent.Peek())
	}

	st := nothing.NewSplitTree("main")
	if st.ActivePaneID.Peek() != "main" {
		t.Fatalf("expected main active pane, got %q", st.ActivePaneID.Peek())
	}

	ts := nothing.NewTopologyState()
	if ts.ZoomPercent.Peek() != 100 {
		t.Fatalf("expected initial topology zoom 100, got %d", ts.ZoomPercent.Peek())
	}

	km := nothing.NewKeymapRegistry([]keymap.ActionSpec{
		{ID: "palette", Label: "Command Palette", DefaultBinding: "Ctrl+K"},
	})
	if km.Binding("palette") != "Ctrl+K" {
		t.Fatalf("expected Ctrl+K binding, got %q", km.Binding("palette"))
	}

	pal := nothing.NewPaletteController()
	if pal.IsOpen() {
		t.Fatal("expected command palette closed initially")
	}
}
