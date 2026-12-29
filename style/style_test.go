// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package style

import "testing"

func TestStylePrimitivesAndPaletteTokens(t *testing.T) {
	c, err := ParseHex("#38bdf8")
	if err != nil {
		t.Fatalf("ParseHex failed: %v", err)
	}
	if c.R != 0x38 || c.G != 0xbd || c.B != 0xf8 || c.A != 0xff {
		t.Fatalf("unexpected parsed color: %+v", c)
	}

	attr := Of(
		Direction(Horizontal),
		Width(Fill),
		Padding(8, 12),
		Gap(6),
		GapX(6),
		Align(Center),
		Justify(SpaceBetween),
		Radius(0),
		Background(Palette.Surface),
		BorderWidth(1),
		BorderColor(Palette.Border),
		TextColor(Palette.Text),
		Hover(Background(Palette.SurfaceHover)),
	)
	res := Resolve(attr)
	if res.GapX() != 6 {
		t.Fatalf("expected resolved GapX=6, got %v", res.GapX())
	}
	if Transparent == (Color{}) {
		t.Fatal("expected Transparent sentinel to be initialized")
	}
}
