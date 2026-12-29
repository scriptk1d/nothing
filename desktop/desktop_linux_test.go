// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

//go:build linux && !android && (amd64 || arm64 || loong64)

package desktop

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxDesktopEntryFormattingHelpersAndGDBusBindings(t *testing.T) {
	if got := quoteExecPath(`/opt/My App/app%bin`, "app"); got != `"/opt/My App/app%%bin"` {
		t.Fatalf("unexpected quoteExecPath: %q", got)
	}
	if !isBenignLinuxGTKStartupWarning(`Gtk-WARNING **: No property named "-gtk-icon-effect"`) {
		t.Fatal("expected benign GTK icon-effect warning to match filter")
	}
	if isBenignLinuxGTKStartupWarning(`CRITICAL: real error`) {
		t.Fatal("expected non-benign warning not to match filter")
	}

	if got := regexpEscape("App (Panel) [1]"); got != `App \(Panel\) \[1\]` {
		t.Fatalf("unexpected regexpEscape: %q", got)
	}

	tree := swayTreeNode{
		FloatingNodes: []swayTreeNode{
			{PID: 4242, Name: "Launcher", Rect: swayRect{X: 600, Y: 28}},
		},
	}
	if x, y, ok := findSwayWindowPos(&tree, 4242, "Launcher"); !ok || x != 600 || y != 28 {
		t.Fatalf("findSwayWindowPos = (%d, %d, %v), want (600, 28, true)", x, y, ok)
	}

	// Verify purego GDBus dynamic bindings resolve cleanly when libgio-2.0 is installed.
	if _, err := os.Stat("/usr/lib/x86_64-linux-gnu/libgio-2.0.so.0"); err == nil {
		if !ensureGDBusBindings() {
			t.Fatal("expected ensureGDBusBindings() to succeed when libgio-2.0.so.0 is present")
		}
	}

	tmpXDG := t.TempDir()
	t.Setenv("XDG_DATA_HOME", tmpXDG)
	// Test sanitizeSingleLine strips control characters cleanly.
	clean := sanitizeSingleLine("Title\nInjected=1\r")
	if strings.ContainsAny(clean, "\r\n") {
		t.Fatalf("expected newline stripped, got %q", clean)
	}
	_ = filepath.Join(tmpXDG, "applications")
}
