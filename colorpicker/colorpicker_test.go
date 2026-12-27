// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package colorpicker

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestHexAndHSVConversionAndHeadlessRender(t *testing.T) {
	r, g, b, ok := ParseHex("#3B82F6")
	if !ok || r != 59 || g != 130 || b != 246 {
		t.Fatalf("unexpected ParseHex: %d,%d,%d ok=%v", r, g, b, ok)
	}
	if _, _, _, shortOK := ParseHex("#f80"); !shortOK {
		t.Fatal("expected 3-digit shorthand hex to parse")
	}

	h, sat, val := RGBToHSV(r, g, b)
	rr, gg, bb := HSVToRGB(h, sat, val)
	diff := func(a, b uint8) int {
		d := int(a) - int(b)
		if d < 0 {
			return -d
		}
		return d
	}
	if diff(r, rr) > 1 || diff(g, gg) > 1 || diff(b, bb) > 1 {
		t.Fatalf("HSV round-trip drift: (%d,%d,%d) -> (%d,%d,%d)", r, g, b, rr, gg, bb)
	}

	sig := ui.NewSignal("#3b82f6")
	img := ui.Render(func() {
		ui.Column().Children(func() {
			Render(sig, Options{Width: 240})
			Popover(sig, Options{})
		})
	}, 300, 320, 1.0)
	if img == nil || img.Bounds().Dx() != 300 {
		t.Fatal("colorpicker headless render failed")
	}
}
