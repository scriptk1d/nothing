// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package form

import "testing"

func TestFormMinOnlyRangeAndZeroValueSafety(t *testing.T) {
	var zero State
	if zero.Get("missing") != "" || zero.ValidateAll() != true {
		t.Fatal("expected zero-value State methods to be nil-safe")
	}
	zero.Set("k", "v")
	if zero.Get("k") != "v" {
		t.Fatalf("expected Set/Get on zero-value State to work, got %q", zero.Get("k"))
	}

	st := NewState(Schema{
		Sections: []Section{{
			ID: "s1",
			Fields: []FieldSpec{{
				Key:     "port",
				Label:   "Port",
				Kind:    FieldNumber,
				Min:     1024,
				Default: "80",
			}},
		}},
	})
	if st.ValidateField("port") {
		t.Fatal("expected Min-only (Max==0) numeric field to reject value 80 < 1024")
	}
	st.Set("port", "8080")
	if !st.ValidateField("port") {
		t.Fatal("expected 8080 to pass Min-only validation")
	}
}
