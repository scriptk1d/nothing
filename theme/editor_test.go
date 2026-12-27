// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package theme

import "testing"

func TestParseFlexibleJSONAndTOML(t *testing.T) {
	jsonRaw := `{"name":"Midnight","background":"#101218","foreground":"#e6edf3","palette":["#000000","#ff5555"]}`
	spec, err := ParseFlexible(jsonRaw)
	if err != nil {
		t.Fatalf("JSON parse failed: %v", err)
	}
	if spec.Name != "Midnight" || spec.Background != "#101218" || spec.Palette[1] != "#ff5555" {
		t.Fatalf("unexpected JSON spec: %+v", spec)
	}

	tomlRaw := `
name = "Solar Flare"
[colors.primary]
background = "0x1b1d24"
foreground = "#f8f8f2"
[colors.normal]
red = "#cc241d"
[colors.bright]
red = "#fb4934"
`
	spec2, err := ParseFlexible(tomlRaw)
	if err != nil {
		t.Fatalf("TOML parse failed: %v", err)
	}
	if spec2.Name != "Solar Flare" || spec2.Background != "#1b1d24" || spec2.Palette[1] != "#cc241d" || spec2.Palette[9] != "#fb4934" {
		t.Fatalf("unexpected TOML spec: %+v", spec2)
	}

	if _, err := ParseFlexible("not valid theme text"); err == nil {
		t.Fatal("expected error for unrecognized theme text")
	}
}

func TestEditorStateAndToPaletteTheme(t *testing.T) {
	st := NewEditorState()
	st.SetANSISlot(4, "#3b82f6")
	spec := st.BuildSpec()
	if spec.Palette[4] != "#3b82f6" {
		t.Fatalf("expected ANSI slot 4 to update, got %q", spec.Palette[4])
	}
	pal := spec.ToPaletteTheme()
	uiTh := DeriveUITheme(pal)
	if uiTh == nil || !uiTh.Dark {
		t.Fatal("expected valid dark derived UI theme")
	}
}
