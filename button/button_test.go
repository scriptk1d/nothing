// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package button

import "testing"

func TestButtonVariantsAndSizes(t *testing.T) {
	if VariantPrimary == VariantSecondary || SizeMD == SizeSM || SizeSM == SizeXS {
		t.Fatal("expected distinct button variants and size tiers")
	}
	opts := Options{
		Label:    "Deploy",
		Variant:  VariantPrimary,
		Size:     SizeMD,
		Disabled: false,
	}
	if opts.Label != "Deploy" {
		t.Fatalf("unexpected label %q", opts.Label)
	}
}
