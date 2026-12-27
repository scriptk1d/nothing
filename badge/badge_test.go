// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package badge

import "testing"

func TestToneColors(t *testing.T) {
	for _, tone := range []Tone{ToneNeutral, ToneSuccess, ToneWarning, ToneDanger} {
		col := ToneColor(tone)
		if !col.IsSet() {
			t.Fatalf("expected non-empty color for tone %q", tone)
		}
	}
}
