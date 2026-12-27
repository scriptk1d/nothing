// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package icons

import "testing"

func TestAllIconsValid(t *testing.T) {
	all := All()
	if len(all) < 60 {
		t.Fatalf("expected at least 60 vector icons, got %d", len(all))
	}
	for i, ic := range all {
		if ic == nil {
			t.Fatalf("icon at index %d is nil", i)
		}
	}
}
