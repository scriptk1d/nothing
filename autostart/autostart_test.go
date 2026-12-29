// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package autostart

import (
	"os"
	"strings"
	"testing"
)

func TestAutostartLinuxMacOSAndWindowsLifecycle(t *testing.T) {
	cases := []struct {
		goos      string
		wantMatch string
	}{
		{"linux", "[Desktop Entry]"},
		{"darwin", "<key>RunAtLoad</key>"},
		{"windows", `"C:\Apps\demo.exe" --autostart`},
	}

	for _, tc := range cases {
		dir := t.TempDir()
		exe := "/usr/local/bin/demo"
		if tc.goos == "windows" {
			exe = `C:\Apps\demo.exe`
		}
		cfg := Config{
			AppID:          "com.example.demo",
			DisplayName:    "DemoApp",
			ExecutablePath: exe,
			GOOS:           tc.goos,
			BaseDir:        dir,
		}

		on, err := IsEnabled(cfg)
		if err != nil || on {
			t.Fatalf("%s: expected disabled initially, got on=%v err=%v", tc.goos, on, err)
		}
		if err := Enable(cfg); err != nil {
			t.Fatalf("%s: Enable failed: %v", tc.goos, err)
		}
		on, err = IsEnabled(cfg)
		if err != nil || !on {
			t.Fatalf("%s: expected enabled after Enable, got on=%v err=%v", tc.goos, on, err)
		}
		loc, err := EntryLocation(cfg)
		if err != nil {
			t.Fatalf("%s: EntryLocation failed: %v", tc.goos, err)
		}
		raw, err := os.ReadFile(loc)
		if err != nil || !strings.Contains(string(raw), tc.wantMatch) {
			t.Fatalf("%s: expected %q in %s, got %q (err=%v)", tc.goos, tc.wantMatch, loc, string(raw), err)
		}
		if err := Disable(cfg); err != nil {
			t.Fatalf("%s: Disable failed: %v", tc.goos, err)
		}
		on, err = IsEnabled(cfg)
		if err != nil || on {
			t.Fatalf("%s: expected disabled after Disable, got on=%v err=%v", tc.goos, on, err)
		}
	}
}
