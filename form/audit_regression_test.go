// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package form

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFormTypingPreservesFocusAcrossKeystrokesAndConditionalShow(t *testing.T) {
	st := NewState(SampleEndpointSchema())
	st.Set("service_name", "")

	tester := ui.NewTester(func() {
		Render(st, RenderOptions{})
	}, 640, 560)
	defer tester.Close()

	if err := tester.Click("form-field:service_name"); err != nil {
		t.Fatalf("click service_name failed: %v", err)
	}
	if !tester.Focused("form-field:service_name") {
		t.Fatal("expected service_name focused")
	}

	// Type multi-character string: pre-fix bug remounted the entire section on keystroke #1 and dropped focus!
	tester.Type("core-router-01")
	if got := st.Get("service_name"); got != "core-router-01" {
		t.Fatalf("expected continuous multi-keystroke typing to produce 'core-router-01', got %q", got)
	}
	if !tester.Focused("form-field:service_name") {
		t.Fatal("expected service_name to retain focus after typing")
	}

	// Conditional VisibleWhen field toggles cleanly via GPU SwitchBase.
	if !tester.HasText("Allowed Client Common Name") {
		t.Fatal("expected cert_cn visible when tls_enabled=true")
	}
	if err := tester.Click("form-field:tls_enabled"); err != nil {
		t.Fatalf("click tls_enabled switch failed: %v", err)
	}
	if st.Bool("tls_enabled") || tester.HasText("Allowed Client Common Name") {
		t.Fatal("expected cert_cn hidden when tls_enabled toggled off")
	}
}
