// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package zoom

import "testing"

func TestControllerAndParsePct(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"", 100},
		{"125%", 125},
		{"1.5x", 150},
		{"0.5", 50},
		{"10%", 50},
		{"400%", 250},
		{"invalid", 100},
	}
	for _, tc := range cases {
		if got := ParsePct(tc.in); got != tc.want {
			t.Fatalf("ParsePct(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
	if got := FormatMultiplier(125); got != "1.25x (125%)" {
		t.Fatalf("FormatMultiplier(125) = %q", got)
	}
	zc := New(100)
	if zc.Step(1) != 110 || zc.Step(-1) != 100 {
		t.Fatal("unexpected zoom stepping")
	}
	zc.Set(175)
	if zc.Reset() != 100 {
		t.Fatal("expected Reset() to return 100")
	}
}
