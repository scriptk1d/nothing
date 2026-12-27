// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package palette

import "testing"

type mockThemeSource struct {
	active string
}

func (m *mockThemeSource) ThemeNames(featuredOnly bool) []string {
	if featuredOnly {
		return []string{"Catppuccin Mocha", "Dracula"}
	}
	return []string{"Catppuccin Mocha", "Dracula", "Nord", "Tokyo Night"}
}

func (m *mockThemeSource) SelectTheme(name string) {
	m.active = name
}

func TestControllerToggle(t *testing.T) {
	ctrl := NewController()
	if ctrl.IsOpen() {
		t.Fatal("expected controller to start closed")
	}
	ctrl.Open()
	if !ctrl.IsOpen() {
		t.Fatal("expected controller to be open")
	}
	ctrl.Toggle()
	if ctrl.IsOpen() {
		t.Fatal("expected controller to close on toggle")
	}
}

func TestThemeEntriesSwitchTheme(t *testing.T) {
	src := &mockThemeSource{active: "Catppuccin Mocha"}
	featured := ThemeEntries(src, true)
	if len(featured) != 2 {
		t.Fatalf("expected 2 featured theme entries, got %d", len(featured))
	}

	all := ThemeEntries(src, false)
	if len(all) != 4 {
		t.Fatalf("expected 4 total theme entries, got %d", len(all))
	}

	for _, entry := range featured {
		if entry.ID == "theme:Dracula" && entry.OnSelect != nil {
			entry.OnSelect()
			break
		}
	}
	if src.active != "Dracula" {
		t.Fatalf("expected theme source to switch to Dracula, got %q", src.active)
	}
}
