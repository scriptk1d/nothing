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

	clean := sanitizeSingleLine("Title\nInjected=1\r")
	if strings.ContainsAny(clean, "\r\n") {
		t.Fatalf("expected newline stripped, got %q", clean)
	}
}

func TestStaleMixedCaseDesktopAndShortcutCleanup(t *testing.T) {
	if !isStaleMixedCaseComponentID("SampleApp", "sampleapp") {
		t.Fatal("expected mixed-case component ID SampleApp to be flagged stale")
	}
	if !isStaleMixedCaseComponentID("SampleApp.desktop", "sampleapp") {
		t.Fatal("expected mixed-case desktop ID SampleApp.desktop to be flagged stale")
	}
	if isStaleMixedCaseComponentID("sampleapp", "sampleapp") {
		t.Fatal("canonical lowercase slug must not be flagged stale")
	}
	if isStaleMixedCaseComponentID("sampleapp.desktop", "sampleapp") {
		t.Fatal("canonical lowercase desktop ID must not be flagged stale")
	}
	if isStaleMixedCaseComponentID("other-launcher", "sampleapp") {
		t.Fatal("unrelated component ID must not be flagged stale")
	}

	tmpData := t.TempDir()
	appsDir := filepath.Join(tmpData, "applications")
	if err := os.MkdirAll(appsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	stalePath := filepath.Join(appsDir, "SampleApp.desktop")
	if err := os.WriteFile(stalePath, []byte("[Desktop Entry]\nName=SampleApp\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	opts := LinuxDesktopEntryOptions{
		Slug:       "sampleapp",
		Name:       "SampleApp",
		Categories: "Utility;",
	}
	canonical := syncCanonicalUserDesktopEntry(tmpData, "/home/user/bin/SampleApp", nil, opts)
	wantCanonical := filepath.Join(appsDir, "sampleapp.desktop")
	if canonical != wantCanonical {
		t.Fatalf("canonical = %q, want %q", canonical, wantCanonical)
	}
	if _, err := os.Stat(stalePath); !os.IsNotExist(err) {
		t.Fatalf("expected stale mixed-case %s to be removed, stat err = %v", stalePath, err)
	}
	raw, err := os.ReadFile(wantCanonical)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "StartupWMClass=sampleapp\n") {
		t.Fatalf("expected canonical StartupWMClass=sampleapp, got:\n%s", string(raw))
	}

	if !shouldOverrideLaunchedDesktopEnv(stalePath, "sampleapp") {
		t.Fatal("expected stale mixed-case GIO_LAUNCHED_DESKTOP_FILE to be overridden")
	}
	if shouldOverrideLaunchedDesktopEnv(wantCanonical, "sampleapp") {
		t.Fatal("expected existing canonical GIO_LAUNCHED_DESKTOP_FILE to be preserved")
	}

	// When a system package .desktop already matches the executable, redundant user overrides are cleaned up.
	sysDir := t.TempDir()
	sysDesktop := filepath.Join(sysDir, "sampleapp.desktop")
	if err := os.WriteFile(sysDesktop, []byte("[Desktop Entry]\nName=SampleApp\nExec=/opt/sampleapp/sampleapp\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	resolved := syncCanonicalUserDesktopEntry(tmpData, "/opt/sampleapp/sampleapp", []string{sysDir}, opts)
	if resolved != sysDesktop {
		t.Fatalf("resolved = %q, want system desktop %q", resolved, sysDesktop)
	}
	if _, err := os.Stat(wantCanonical); !os.IsNotExist(err) {
		t.Fatalf("expected redundant user desktop file removed when system desktop matches, err = %v", err)
	}
}

func TestKWinPanelScriptsGuardZeroGeometryAndHideTaskbar(t *testing.T) {
	for name, tpl := range map[string]string{
		"persistent": kwinPersistentRuleJSTemplate,
		"verify":     kwinMoveVerifyJSTemplate,
	} {
		for _, token := range []string{
			"w.skipTaskbar = true",
			"w.skipPager = true",
			"w.skipSwitcher = true",
			"w.onAllDesktops = true",
			"fg.width > 1 && fg.height > 1",
		} {
			if !strings.Contains(tpl, token) {
				t.Fatalf("expected KWin %s template to contain %q", name, token)
			}
		}
	}
	if !strings.Contains(kwinPersistentRuleJSTemplate, "frameGeometryChanged") {
		t.Fatal("expected KWin persistent rule template to hook frameGeometryChanged for deferred initial sizing")
	}
}
