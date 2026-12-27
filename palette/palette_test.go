// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package palette

import (
	"testing"

	"github.com/scriptk1d/nothing/theme"
)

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
	mgr := theme.NewManager("Catppuccin Mocha")
	featured := ThemeEntries(mgr, true)
	if len(featured) == 0 {
		t.Fatal("expected featured theme entries")
	}

	all := ThemeEntries(mgr, false)
	if len(all) < len(featured) {
		t.Fatalf("expected all theme entries (%d) >= featured (%d)", len(all), len(featured))
	}

	for _, entry := range featured {
		if entry.ID == "theme:Dracula" && entry.OnSelect != nil {
			entry.OnSelect()
			break
		}
	}
	if got := mgr.Name.Peek(); got != "Dracula" {
		t.Fatalf("expected theme manager to switch to Dracula, got %q", got)
	}
}
