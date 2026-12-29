// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package autostart

import (
	"strings"
	"testing"
)

type stubBackend struct {
	enabled bool
}

func (b *stubBackend) Location() (string, error) { return "/virtual/autostart", nil }
func (b *stubBackend) IsEnabled() (bool, error)  { return b.enabled, nil }
func (b *stubBackend) Enable() error             { b.enabled = true; return nil }
func (b *stubBackend) Disable() error            { b.enabled = false; return nil }

func TestAutostartCustomBackendAndEscaping(t *testing.T) {
	b := &stubBackend{}
	cfg := Config{AppID: "com.example.demo", DisplayName: "Demo", Backend: b}
	if err := Enable(cfg); err != nil {
		t.Fatalf("Enable with custom backend failed: %v", err)
	}
	en, err := IsEnabled(cfg)
	if err != nil || !en {
		t.Fatalf("expected enabled=true, got %v (err=%v)", en, err)
	}
	if err := Disable(cfg); err != nil {
		t.Fatalf("Disable failed: %v", err)
	}

	if err := Enable(Config{AppID: "../evil", DisplayName: "Evil", GOOS: "linux"}); err == nil {
		t.Fatal("expected traversal AppID to be rejected")
	}

	q := quoteWinArg(`C:\Program Files\App\`)
	if !strings.HasSuffix(q, `\\"`) {
		t.Fatalf("expected trailing backslash doubled in quoteWinArg, got %q", q)
	}

	val, ok := parseRegQueryValue("    MyApp    REG_SZ    \"C:\\app.exe\" --bg\r\n", "MyApp")
	if !ok || !strings.Contains(val, "app.exe") {
		t.Fatalf("parseRegQueryValue failed: ok=%v val=%q", ok, val)
	}
}
