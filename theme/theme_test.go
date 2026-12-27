// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package theme

import (
	"testing"
)

func TestBuiltinThemesAndOKLabDerivation(t *testing.T) {
	names := List()
	if len(names) < 100 {
		t.Fatalf("expected 100+ built-in themes, got %d", len(names))
	}

	for _, name := range Featured() {
		uiTh, pal := DeriveUIThemeByName(name)
		if uiTh == nil || pal == nil {
			t.Fatalf("DeriveUIThemeByName(%q) returned nil", name)
		}
		if !uiTh.Background.IsSet() || !uiTh.Text.IsSet() || !uiTh.Accent.IsSet() {
			t.Fatalf("derived theme %q missing core colors", name)
		}
		if uiTh.Spacing != 3.5 {
			t.Fatalf("expected Spacing=3.5 for %q, got %v", name, uiTh.Spacing)
		}
	}

	latte, err := Builtin("Catppuccin Latte")
	if err != nil {
		t.Fatalf("Builtin(Catppuccin Latte) failed: %v", err)
	}
	if latte.IsDark() {
		t.Fatalf("expected Catppuccin Latte to be light")
	}
	mocha, err := Builtin("catppuccin mocha")
	if err != nil {
		t.Fatalf("case-insensitive lookup failed: %v", err)
	}
	if !mocha.IsDark() {
		t.Fatalf("expected Catppuccin Mocha to be dark")
	}
}

func TestParseConfigAndJSONRoundTrip(t *testing.T) {
	cfg := []byte(`
# sample custom theme
background = #1e1e2e
foreground = #cdd6f4
cursor-color = #f5e0dc
selection-background = #585b70
palette = 1=#f38ba8
palette = 2=#a6e3a1
palette = 4=#89b4fa
`)
	pal, err := Parse(cfg)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}
	pal.Name = "Custom Mocha"
	if FormatHex(pal.Background) != "#1e1e2e" {
		t.Fatalf("unexpected background %s", FormatHex(pal.Background))
	}

	rawJSON, err := pal.ToJSON()
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}
	decoded, err := ParseJSON(rawJSON)
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}
	if decoded.Name != "Custom Mocha" || FormatHex(decoded.Palette[4]) != "#89b4fa" {
		t.Fatalf("JSON round-trip mismatch: %+v", decoded)
	}

	mgr := NewManager("Dracula")
	if mgr.Name.Peek() != "Dracula" {
		t.Fatalf("expected Dracula, got %q", mgr.Name.Peek())
	}
	mgr.SetPalette(decoded)
	if mgr.Name.Peek() != "Custom Mocha" {
		t.Fatalf("expected Custom Mocha after SetPalette, got %q", mgr.Name.Peek())
	}
}
