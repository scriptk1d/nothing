// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package components

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestZoomControllerAndParsing(t *testing.T) {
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
		if got := ParseZoomPct(tc.in); got != tc.want {
			t.Fatalf("ParseZoomPct(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}

	if got := FormatZoomMultiplier(125); got != "1.25x (125%)" {
		t.Fatalf("FormatZoomMultiplier(125) = %q", got)
	}

	zc := NewZoomController(100)
	if got := zc.Step(1); got != 110 {
		t.Fatalf("Step(1) from 100 = %d, want 110", got)
	}
	if got := zc.Step(-1); got != 100 {
		t.Fatalf("Step(-1) from 110 = %d, want 100", got)
	}
	zc.Set(175)
	if got := zc.Reset(); got != 100 {
		t.Fatalf("Reset() = %d, want 100", got)
	}
}

func TestSortColumnCycling(t *testing.T) {
	col := ui.NewSignal("name")
	desc := ui.NewSignal(false)

	CycleSortColumn(col, desc, "name", false)
	if !desc.Peek() {
		t.Fatalf("expected toggling active column to flip desc to true")
	}
	if FormatSortArrow(col.Peek(), "name", desc.Peek()) != " v" {
		t.Fatalf("unexpected sort arrow")
	}

	CycleSortColumn(col, desc, "size", true)
	if col.Peek() != "size" || !desc.Peek() {
		t.Fatalf("expected switch to size desc=true")
	}
}
