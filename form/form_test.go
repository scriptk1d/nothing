// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package form

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSchemaValidationVisibleWhenJSONAndWizard(t *testing.T) {
	st := NewState(SampleEndpointSchema())
	if st.IsDirty() {
		t.Fatal("expected fresh state not dirty")
	}

	// Invalid port fails section 0 validation
	st.Set("port", "99999")
	if !st.IsDirty() {
		t.Fatal("expected state dirty after mutation")
	}
	if st.ValidateSection(0) {
		t.Fatal("expected out-of-range port 99999 to fail validation")
	}
	st.Set("port", "443")
	if !st.ValidateSection(0) {
		t.Fatalf("expected port 443 to pass validation, got err=%q", st.ErrorSignal("port").Peek())
	}

	// VisibleWhen skips validation of hidden proxy_addr when route_mode == direct
	st.Set("proxy_addr", "")
	st.Set("route_mode", "direct")
	if !st.ValidateSection(1) {
		t.Fatal("expected hidden proxy_addr to skip validation when route_mode=direct")
	}
	st.Set("route_mode", "proxy")
	if st.ValidateSection(1) {
		t.Fatal("expected visible empty proxy_addr to fail validation when route_mode=proxy")
	}
	st.Set("proxy_addr", "10.0.0.9:1080")

	// JSON round-trip
	raw, err := st.ExportJSON()
	if err != nil {
		t.Fatalf("ExportJSON: %v", err)
	}
	st2 := NewState(SampleEndpointSchema())
	if err := st2.ImportJSON(raw); err != nil {
		t.Fatalf("ImportJSON: %v", err)
	}
	if st2.Int("port", 0) != 443 || st2.Get("proxy_addr") != "10.0.0.9:1080" {
		t.Fatalf("JSON round-trip mismatch: %+v", st2.Values())
	}

	// Real GUI Wizard navigation via ui.NewTester
	wiz := NewState(SampleEndpointSchema())
	var finished map[string]string
	tester := ui.NewTester(func() {
		RenderWizard(wiz, WizardOptions{
			OnFinish: func(values map[string]string) {
				finished = values
			},
		})
	}, 900, 640)
	defer tester.Close()

	// Step 0 -> click gRPC segmented chip -> Next Step -> Step 1 -> toggle mTLS switch -> Next Step -> Finish
	if err := tester.Click("form-choice:protocol:grpc"); err != nil {
		t.Fatalf("click protocol grpc: %v", err)
	}
	if err := tester.Click("wizard-next"); err != nil {
		t.Fatalf("click wizard-next (step 0): %v", err)
	}
	if wiz.ActiveStep.Peek() != 1 {
		t.Fatalf("expected ActiveStep=1, got %d", wiz.ActiveStep.Peek())
	}
	if err := tester.Click("form-field:tls_enabled"); err != nil {
		t.Fatalf("click tls_enabled switch: %v", err)
	}
	if wiz.Bool("tls_enabled") {
		t.Fatal("expected clicking tls_enabled switch to toggle false")
	}
	if err := tester.Click("wizard-next"); err != nil {
		t.Fatalf("click wizard-next (step 1): %v", err)
	}
	if err := tester.Click("wizard-finish"); err != nil {
		t.Fatalf("click wizard-finish: %v", err)
	}
	if finished == nil || finished["protocol"] != "grpc" {
		t.Fatalf("expected wizard OnFinish with protocol=grpc, got %+v", finished)
	}
}
