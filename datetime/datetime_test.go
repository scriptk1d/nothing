// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package datetime

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestMonthGridParseAndPresets(t *testing.T) {
	d, ok := ParseDate("2026-12-27")
	if !ok || d.Year != 2026 || d.Month != 12 || d.Day != 27 || d.Format() != "2026-12-27" {
		t.Fatalf("unexpected ParseDate result: %+v ok=%v", d, ok)
	}
	if _, bad := ParseDate("2026-13-45"); bad {
		t.Fatal("expected invalid date to fail ParseDate")
	}

	grid := MonthGrid(2026, 12)
	// December 1, 2026 is a Tuesday -> index 0 is Monday Nov 30, index 1 is Dec 1
	if grid[0].ISO != "2026-11-30" || grid[0].InMonth {
		t.Fatalf("expected grid[0]=2026-11-30 out-of-month, got %+v", grid[0])
	}
	if grid[1].ISO != "2026-12-01" || !grid[1].InMonth {
		t.Fatalf("expected grid[1]=2026-12-01 in-month, got %+v", grid[1])
	}

	h, m, tok := ParseTime("14:35")
	if !tok || h != 14 || m != 35 || FormatTime(h, m) != "14:35" {
		t.Fatalf("unexpected ParseTime result: %d:%d ok=%v", h, m, tok)
	}

	presets := PresetRanges(d)
	if len(presets) != 4 || presets[1].Start != "2026-12-21" || presets[3].Start != "2026-12-01" {
		t.Fatalf("unexpected PresetRanges: %+v", presets)
	}

	// Headless render verification
	dateSig := ui.NewSignal("2026-12-27")
	timeSig := ui.NewSignal("09:30")
	rStart := ui.NewSignal("2026-12-20")
	rEnd := ui.NewSignal("2026-12-27")

	img := ui.Render(func() {
		Calendar(dateSig, CalendarOptions{TodayISO: "2026-12-27"})
		DatePicker(dateSig, DatePickerOptions{TodayISO: "2026-12-27"})
		TimePicker(timeSig, TimePickerOptions{MinuteStep: 15})
		DateRangePicker(rStart, rEnd, DateRangeOptions{TodayISO: "2026-12-27"})
	}, 360, 420, 1.0)
	if img == nil || img.Bounds().Dx() != 360 {
		t.Fatal("datetime headless render failed")
	}
}
