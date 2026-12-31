// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package form

import (
	"strings"
	"testing"
)

func TestHCIValidateOnBlurMarkSavedAndFractionalBounds(t *testing.T) {
	st := NewState(Schema{
		Title: "Test",
		Sections: []Section{{
			ID:    "s1",
			Title: "General",
			Fields: []FieldSpec{
				{Key: "name", Label: "Name", Kind: FieldText, Required: true, Default: ""},
				{Key: "ratio", Label: "Ratio", Kind: FieldNumber, Min: 0.25, Max: 1.5, Default: "0.5"},
			},
		}},
	})
	st.ValidateOnBlur = true
	if st.ShouldShowError("name") {
		t.Fatalf("expected untouched field to defer error in ValidateOnBlur mode")
	}
	st.MarkTouched("name")
	if !st.ShouldShowError("name") {
		t.Fatalf("expected touched field to show error")
	}

	st.Set("ratio", "0.1")
	errMsg := st.ErrorSignal("ratio").Peek()
	if !strings.Contains(errMsg, "0.25") || !strings.Contains(errMsg, "1.5") {
		t.Fatalf("expected fractional bounds in error message, got %q", errMsg)
	}

	st.Set("name", "prod")
	st.Set("ratio", "1.0")
	if !st.IsDirty() {
		t.Fatalf("expected form to be dirty before MarkSaved")
	}
	st.MarkSaved()
	if st.IsDirty() {
		t.Fatalf("expected form to be clean immediately after MarkSaved")
	}
	st.Set("name", "staging")
	if !st.IsDirty() {
		t.Fatalf("expected form to become dirty again after editing post-save")
	}
}
