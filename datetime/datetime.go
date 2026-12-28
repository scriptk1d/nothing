// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package datetime provides atomic, zero-sibling-dependency Calendar grids,
// DatePickers, TimePickers, and DateRangePickers for MyGo applications.
package datetime

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func radPx(base float32) float32 {
	c := ui.Current()
	if c == nil {
		return base
	}
	th := c.Theme()
	if th == nil {
		return base
	}
	if th.Radius <= 0 {
		return 0
	}
	return max(0, base*(th.Radius/4.0))
}

func rad(base float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Radius(radPx(base))
	})
}

var (
	svgCalendar = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M4.5 1.5h1.2v1.5h4.6V1.5h1.2V3h1.75A1.75 1.75 0 0 1 15 4.75v8.5A1.75 1.75 0 0 1 13.25 15h-10.5A1.75 1.75 0 0 1 1 13.25v-8.5A1.75 1.75 0 0 1 2.75 3H4.5zm-1.75 3a.25.25 0 0 0-.25.25V6h11V4.75a.25.25 0 0 0-.25-.25zm-.25 2.75v6c0 .14.11.25.25.25h10.5a.25.25 0 0 0 .25-.25v-6z"/></svg>`))
	svgClock = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M8 1.5a6.5 6.5 0 1 0 0 13 6.5 6.5 0 0 0 0-13zM2.75 8a5.25 5.25 0 1 1 10.5 0 5.25 5.25 0 0 1-10.5 0zm5.85-3.25H7.35v3.6l2.85 1.71.65-1.08-2.25-1.35z"/></svg>`))
	svgChevronLeft = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M10 4L6 8l4 4"/></svg>`))
	svgChevronRight = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4l4 4-4 4"/></svg>`))
)

// Date represents a calendar day without timezone ambiguity.
type Date struct {
	Year  int
	Month int
	Day   int
}

// TodayDate returns the local system calendar date.
func TodayDate() Date {
	now := time.Now()
	return Date{Year: now.Year(), Month: int(now.Month()), Day: now.Day()}
}

// Format returns the ISO-8601 YYYY-MM-DD representation of d.
func (d Date) Format() string {
	if d.Year <= 0 || d.Month < 1 || d.Month > 12 || d.Day < 1 || d.Day > 31 {
		return ""
	}
	return fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
}

// Time converts d into a midnight UTC time.Time for date arithmetic.
func (d Date) Time() time.Time {
	return time.Date(d.Year, time.Month(d.Month), d.Day, 0, 0, 0, 0, time.UTC)
}

// AddDays returns a new Date shifted by delta days.
func (d Date) AddDays(delta int) Date {
	t := d.Time().AddDate(0, 0, delta)
	return Date{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}
}

// ParseDate parses an ISO-8601 YYYY-MM-DD date string.
func ParseDate(raw string) (Date, bool) {
	t, err := time.Parse("2006-01-02", strings.TrimSpace(raw))
	if err != nil {
		return Date{}, false
	}
	return Date{Year: t.Year(), Month: int(t.Month()), Day: t.Day()}, true
}

// CompareDate returns -1 if a < b, 0 if a == b, or +1 if a > b.
func CompareDate(a, b Date) int {
	if a.Year != b.Year {
		if a.Year < b.Year {
			return -1
		}
		return 1
	}
	if a.Month != b.Month {
		if a.Month < b.Month {
			return -1
		}
		return 1
	}
	if a.Day != b.Day {
		if a.Day < b.Day {
			return -1
		}
		return 1
	}
	return 0
}

// ParseTime parses an HH:MM 24-hour time string.
func ParseTime(raw string) (hour, minute int, ok bool) {
	parts := strings.Split(strings.TrimSpace(raw), ":")
	if len(parts) != 2 {
		return 0, 0, false
	}
	h, err1 := strconv.Atoi(parts[0])
	m, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil || h < 0 || h > 23 || m < 0 || m > 59 {
		return 0, 0, false
	}
	return h, m, true
}

// FormatTime formats 24-hour clock fields as HH:MM.
func FormatTime(hour, minute int) string {
	hour = max(0, min(23, hour))
	minute = max(0, min(59, minute))
	return fmt.Sprintf("%02d:%02d", hour, minute)
}

// GridCell describes one cell in a 6-row x 7-column Monday-first month calendar grid.
type GridCell struct {
	Date    Date
	ISO     string
	InMonth bool
}

// StepMonth shifts (year, month) by deltaMonths and returns normalized (year, month).
func StepMonth(year, month, deltaMonths int) (int, int) {
	t := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC).AddDate(0, deltaMonths, 0)
	return t.Year(), int(t.Month())
}

// MonthGrid computes the 42-cell (6 weeks x 7 days, Monday-first) calendar matrix for year and month.
func MonthGrid(year, month int) [42]GridCell {
	var out [42]GridCell
	if year <= 0 {
		year = 2026
	}
	if month < 1 || month > 12 {
		month = 1
	}
	first := time.Date(year, time.Month(month), 1, 0, 0, 0, 0, time.UTC)
	// Convert Sunday=0..Saturday=6 into Monday=0..Sunday=6
	offset := (int(first.Weekday()) + 6) % 7
	start := first.AddDate(0, 0, -offset)
	for i := 0; i < 42; i++ {
		cur := start.AddDate(0, 0, i)
		d := Date{Year: cur.Year(), Month: int(cur.Month()), Day: cur.Day()}
		out[i] = GridCell{
			Date:    d,
			ISO:     d.Format(),
			InMonth: int(cur.Month()) == month && cur.Year() == year,
		}
	}
	return out
}

// RangePreset represents a named date-range shortcut (such as "Last 7 Days").
type RangePreset struct {
	Label string
	Start string
	End   string
}

// PresetRanges builds standard relative date-range presets anchored at ref.
func PresetRanges(ref Date) []RangePreset {
	end := ref.Format()
	firstOfMonth := Date{Year: ref.Year, Month: ref.Month, Day: 1}
	return []RangePreset{
		{Label: "Today", Start: end, End: end},
		{Label: "Last 7d", Start: ref.AddDays(-6).Format(), End: end},
		{Label: "Last 30d", Start: ref.AddDays(-29).Format(), End: end},
		{Label: "This Month", Start: firstOfMonth.Format(), End: end},
	}
}

// CalendarOptions configures an inline Calendar widget.
type CalendarOptions struct {
	RangeStart *ui.Signal[string]
	RangeEnd   *ui.Signal[string]
	TodayISO   string
	OnSelect   func(iso string)
}

var weekdayLabels = [7]string{"Mo", "Tu", "We", "Th", "Fr", "Sa", "Su"}

// Calendar renders an interactive monthly calendar view with month stepping, Today jump,
// single-day selection, and optional date-range highlighting.
func Calendar(selected *ui.Signal[string], opts CalendarOptions) ui.Element {
	today := TodayDate()
	if d, ok := ParseDate(opts.TodayISO); ok {
		today = d
	}
	initDate := today
	if selected != nil {
		if d, ok := ParseDate(selected.Peek()); ok {
			initDate = d
		}
	} else if opts.RangeStart != nil {
		if d, ok := ParseDate(opts.RangeStart.Peek()); ok {
			initDate = d
		}
	}

	viewYear := ui.NewSignal(initDate.Year)
	viewMonth := ui.NewSignal(initDate.Month)

	navBtn := func(tip string, ic *ui.SVG, onClick func()) {
		ui.ButtonBase().
			Label(tip).
			Tooltip(tip).
			OnClick(onClick).
			Style(
				s.Width(24), s.Height(24), rad(4),
				s.Align(s.Center), s.Justify(s.Center),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
				s.Cursor(s.CursorPointer), s.Shrink(0),
			).
			Children(func() {
				ui.Icon(ic).Style(s.Width(12), s.Height(12))
			})
	}

	return ui.Column().Style(
		s.Width(236),
		s.Padding(10),
		s.Gap(6),
		rad(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Dynamic(func() {
			yr := viewYear.Get()
			mo := viewMonth.Get()
			selISO := ""
			if selected != nil {
				selISO = selected.Get()
			}
			rStartISO, rEndISO := "", ""
			if opts.RangeStart != nil {
				rStartISO = opts.RangeStart.Get()
			}
			if opts.RangeEnd != nil {
				rEndISO = opts.RangeEnd.Get()
			}
			rStart, hasStart := ParseDate(rStartISO)
			rEnd, hasEnd := ParseDate(rEndISO)
			todayISO := today.Format()

			// Header: < Month YYYY > + Today pill
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				navBtn("Previous month", svgChevronLeft, func() {
					ny, nm := StepMonth(yr, mo, -1)
					viewYear.Set(ny)
					viewMonth.Set(nm)
				})
				monthTitle := fmt.Sprintf("%s %04d", time.Month(mo).String()[:3], yr)
				ui.Text(monthTitle).Style(s.FontSize(12), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				ui.Row().Style(s.Align(s.Center), s.Gap(2)).Children(func() {
					ui.ButtonBase().
						Label("Today").
						OnClick(func() {
							viewYear.Set(today.Year)
							viewMonth.Set(today.Month)
							if selected != nil {
								selected.Set(todayISO)
							}
							if opts.OnSelect != nil {
								opts.OnSelect(todayISO)
							}
						}).
						Style(
							s.Height(20), s.Padding(0, 6), rad(4),
							s.Align(s.Center), s.Justify(s.Center),
							s.Background(s.Palette.Background),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.TextColor(s.Palette.TextMuted),
							s.Hover(s.TextColor(s.Palette.Accent), s.BorderColor(s.Palette.Accent)),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Text("Today").Style(s.FontSize(9.5), s.FontWeight(s.Medium))
						})
					navBtn("Next month", svgChevronRight, func() {
						ny, nm := StepMonth(yr, mo, 1)
						viewYear.Set(ny)
						viewMonth.Set(nm)
					})
				})
			})

			// Weekday column labels
			ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
				for _, wd := range weekdayLabels {
					ui.Row().Style(s.Grow(1), s.Basis(0), s.Height(20), s.Align(s.Center), s.Justify(s.Center)).Children(func() {
						ui.Text(wd).Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
					})
				}
			})

			// 6 x 7 day cells
			cells := MonthGrid(yr, mo)
			for week := 0; week < 6; week++ {
				wIdx := week
				ui.Row().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for col := 0; col < 7; col++ {
						cell := cells[wIdx*7+col]
						isExactSel := (selISO != "" && cell.ISO == selISO) ||
							(rStartISO != "" && cell.ISO == rStartISO) ||
							(rEndISO != "" && cell.ISO == rEndISO)
						inRange := hasStart && hasEnd && CompareDate(cell.Date, rStart) > 0 && CompareDate(cell.Date, rEnd) < 0
						isToday := cell.ISO == todayISO

						bg := s.Color{}
						fg := s.Palette.Text
						borderCol := s.Color{}
						if !cell.InMonth {
							fg = s.Palette.TextMuted.Alpha(0.48)
						}
						if inRange {
							bg = s.Palette.Accent.Alpha(0.16)
							fg = s.Palette.Accent
						}
						if isExactSel {
							bg = s.Palette.Accent
							fg = s.Hex("#ffffff")
						} else if isToday {
							borderCol = s.Palette.Accent.Alpha(0.65)
						}

						ui.ButtonBase().
							Label(cell.ISO).
							OnClick(func() {
								if !cell.InMonth {
									viewYear.Set(cell.Date.Year)
									viewMonth.Set(cell.Date.Month)
								}
								if selected != nil {
									selected.Set(cell.ISO)
								}
								if opts.OnSelect != nil {
									opts.OnSelect(cell.ISO)
								}
							}).
							Style(
								s.Grow(1), s.Basis(0),
								s.Height(26),
								rad(5),
								s.Align(s.Center), s.Justify(s.Center),
								s.Background(bg),
								s.BorderWidth(1), s.BorderColor(borderCol),
								s.TextColor(fg),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Text(fmt.Sprintf("%d", cell.Date.Day)).Style(
									s.Font("monospace"), s.FontSize(10.5), s.FontWeight(s.Medium),
								)
							})
					}
				})
			}
		})
	})
}

// DatePickerOptions customizes a popover DatePicker field.
type DatePickerOptions struct {
	Placeholder string
	Width       float32
	TodayISO    string
	OnChange    func(iso string)
}

// DatePicker renders a compact YYYY-MM-DD button that opens a monthly Calendar popover.
func DatePicker(selected *ui.Signal[string], opts DatePickerOptions) ui.Element {
	openSig := ui.NewSignal(false)
	ph := opts.Placeholder
	if ph == "" {
		ph = "Select date..."
	}
	wAttr := s.Width(s.Fill)
	if opts.Width > 0 {
		wAttr = s.Width(opts.Width)
	}

	anchor := ui.ButtonBase().
		Label(ph).
		OnClick(func() {
			openSig.Update(func(v bool) bool { return !v })
		}).
		Style(
			wAttr,
			s.Height(28),
			s.Padding(0, 8),
			s.Gap(6),
			rad(5),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(s.Palette.SurfaceHover)),
			s.Cursor(s.CursorPointer),
		).
		Children(func() {
			ui.Dynamic(func() {
				val := ""
				if selected != nil {
					val = selected.Get()
				}
				txt := val
				fg := s.Palette.Text
				if txt == "" {
					txt = ph
					fg = s.Palette.TextMuted
				}
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
					ui.Icon(svgCalendar).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Accent), s.Shrink(0))
					ui.Text(txt).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(fg), s.SingleLine(true))
				})
			})
		})

	ui.Popover(anchor, openSig, func(panel ui.Element) {
		panel.Style(
			s.Padding(0),
			rad(8),
			s.Background(s.Transparent),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 26, Color: s.RGBA(0, 0, 0, 0.42)}),
		)
		Calendar(selected, CalendarOptions{
			TodayISO: opts.TodayISO,
			OnSelect: func(iso string) {
				openSig.Set(false)
				if opts.OnChange != nil {
					opts.OnChange(iso)
				}
			},
		})
	})
	return anchor
}

// TimePickerOptions customizes a 24-hour HH:MM TimePicker popover.
type TimePickerOptions struct {
	MinuteStep int
	Width      float32
	OnChange   func(hhmm string)
}

// TimePicker renders an HH:MM 24-hour clock selector opening Hour and Minute columns in a popover.
func TimePicker(selected *ui.Signal[string], opts TimePickerOptions) ui.Element {
	openSig := ui.NewSignal(false)
	step := opts.MinuteStep
	if step <= 0 || step > 30 {
		step = 5
	}
	wAttr := s.Width(s.Fill)
	if opts.Width > 0 {
		wAttr = s.Width(opts.Width)
	}

	anchor := ui.ButtonBase().
		Label("Select time").
		OnClick(func() {
			openSig.Update(func(v bool) bool { return !v })
		}).
		Style(
			wAttr,
			s.Height(28),
			s.Padding(0, 8),
			s.Gap(6),
			rad(5),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(s.Palette.SurfaceHover)),
			s.Cursor(s.CursorPointer),
		).
		Children(func() {
			ui.Dynamic(func() {
				val := "09:00"
				if selected != nil && selected.Get() != "" {
					val = selected.Get()
				}
				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.Icon(svgClock).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Accent), s.Shrink(0))
					ui.Text(val).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text))
				})
			})
		})

	ui.Popover(anchor, openSig, func(panel ui.Element) {
		panel.Style(
			s.Width(172),
			s.Padding(8),
			rad(8),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 26, Color: s.RGBA(0, 0, 0, 0.42)}),
		)
		ui.Dynamic(func() {
			raw := "09:00"
			if selected != nil && selected.Get() != "" {
				raw = selected.Get()
			}
			curH, curM, ok := ParseTime(raw)
			if !ok {
				curH, curM = 9, 0
			}
			setHM := func(nh, nm int) {
				formatted := FormatTime(nh, nm)
				if selected != nil {
					selected.Set(formatted)
				}
				if opts.OnChange != nil {
					opts.OnChange(formatted)
				}
			}

			ui.Row().Style(s.Width(s.Fill), s.Height(190), s.Gap(6)).Children(func() {
				// Hours column
				ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Gap(2), s.Overflow(s.Scroll)).Children(func() {
					ui.Text("Hour").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Padding(0, 4))
					for h := 0; h < 24; h++ {
						hh := h
						active := hh == curH
						bg := s.Color{}
						fg := s.Palette.Text
						if active {
							bg = s.Palette.Accent
							fg = s.Hex("#ffffff")
						}
						ui.ButtonBase().
							Label(fmt.Sprintf("%02d", hh)).
							OnClick(func() { setHM(hh, curM) }).
							Style(
								s.Width(s.Fill), s.Height(22), rad(4),
								s.Align(s.Center), s.Justify(s.Center),
								s.Background(bg), s.TextColor(fg),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.Cursor(s.CursorPointer), s.Shrink(0),
							).
							Children(func() {
								ui.Text(fmt.Sprintf("%02d", hh)).Style(s.Font("monospace"), s.FontSize(11))
							})
					}
				})

				ui.Box().Style(s.Width(1), s.Height(s.Fill), s.Background(s.Palette.Border))

				// Minutes column
				ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Gap(2), s.Overflow(s.Scroll)).Children(func() {
					ui.Text("Min").Style(s.FontSize(9.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.Padding(0, 4))
					for m := 0; m < 60; m += step {
						mm := m
						active := mm == curM
						bg := s.Color{}
						fg := s.Palette.Text
						if active {
							bg = s.Palette.Accent
							fg = s.Hex("#ffffff")
						}
						ui.ButtonBase().
							Label(fmt.Sprintf("%02d", mm)).
							OnClick(func() {
								setHM(curH, mm)
								openSig.Set(false)
							}).
							Style(
								s.Width(s.Fill), s.Height(22), rad(4),
								s.Align(s.Center), s.Justify(s.Center),
								s.Background(bg), s.TextColor(fg),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.Cursor(s.CursorPointer), s.Shrink(0),
							).
							Children(func() {
								ui.Text(fmt.Sprintf("%02d", mm)).Style(s.Font("monospace"), s.FontSize(11))
							})
					}
				})
			})
		})
	})
	return anchor
}

// DateRangeOptions customizes a DateRangePicker control.
type DateRangeOptions struct {
	TodayISO string
	Width    float32
	OnChange func(startISO, endISO string)
}

// DateRangePicker renders a dual-date range selector ("YYYY-MM-DD -> YYYY-MM-DD")
// with 1-click relative presets (Today, Last 7d, Last 30d, This Month) and live range highlighting.
func DateRangePicker(startSig, endSig *ui.Signal[string], opts DateRangeOptions) ui.Element {
	openSig := ui.NewSignal(false)
	pickingEnd := ui.NewSignal(false)
	ref := TodayDate()
	if d, ok := ParseDate(opts.TodayISO); ok {
		ref = d
	}
	wAttr := s.Width(s.Fill)
	if opts.Width > 0 {
		wAttr = s.Width(opts.Width)
	}

	anchor := ui.ButtonBase().
		Label("Select date range").
		OnClick(func() {
			pickingEnd.Set(false)
			openSig.Update(func(v bool) bool { return !v })
		}).
		Style(
			wAttr,
			s.Height(28),
			s.Padding(0, 8),
			s.Gap(6),
			rad(5),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong), s.Background(s.Palette.SurfaceHover)),
			s.Cursor(s.CursorPointer),
		).
		Children(func() {
			ui.Dynamic(func() {
				st, en := "", ""
				if startSig != nil {
					st = startSig.Get()
				}
				if endSig != nil {
					en = endSig.Get()
				}
				label := "Select range..."
				fg := s.Palette.TextMuted
				if st != "" || en != "" {
					label = fmt.Sprintf("%s -> %s", st, en)
					fg = s.Palette.Text
				}
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
					ui.Icon(svgCalendar).Style(s.Width(12), s.Height(12), s.TextColor(s.Palette.Accent), s.Shrink(0))
					ui.Text(label).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(fg), s.SingleLine(true))
				})
			})
		})

	ui.Popover(anchor, openSig, func(panel ui.Element) {
		panel.Style(
			s.Padding(10),
			rad(8),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.BorderStrong),
			s.Shadow(s.BoxShadow{Y: 10, Blur: 26, Color: s.RGBA(0, 0, 0, 0.42)}),
		)
		ui.Row().Style(s.Gap(10), s.Align(s.Start)).Children(func() {
			// Quick presets column
			ui.Column().Style(s.Width(96), s.Gap(4)).Children(func() {
				ui.Text("Presets").Style(s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
				for _, item := range PresetRanges(ref) {
					pr := item
					ui.ButtonBase().
						Label(pr.Label).
						OnClick(func() {
							if startSig != nil {
								startSig.Set(pr.Start)
							}
							if endSig != nil {
								endSig.Set(pr.End)
							}
							openSig.Set(false)
							if opts.OnChange != nil {
								opts.OnChange(pr.Start, pr.End)
							}
						}).
						Style(
							s.Width(s.Fill), s.Height(24), s.Padding(0, 8), rad(4),
							s.Align(s.Center), s.Justify(s.Start),
							s.Background(s.Palette.Background),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.TextColor(s.Palette.Text),
							s.Hover(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover)),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Text(pr.Label).Style(s.FontSize(10.5), s.FontWeight(s.Medium))
						})
				}
			})

			// Interactive range calendar
			Calendar(nil, CalendarOptions{
				RangeStart: startSig,
				RangeEnd:   endSig,
				TodayISO:   ref.Format(),
				OnSelect: func(iso string) {
					if !pickingEnd.Peek() {
						if startSig != nil {
							startSig.Set(iso)
						}
						if endSig != nil {
							endSig.Set(iso)
						}
						pickingEnd.Set(true)
						return
					}
					stISO := iso
					if startSig != nil && startSig.Peek() != "" {
						stISO = startSig.Peek()
					}
					stD, ok1 := ParseDate(stISO)
					enD, ok2 := ParseDate(iso)
					if ok1 && ok2 && CompareDate(enD, stD) < 0 {
						stISO, iso = iso, stISO
					}
					if startSig != nil {
						startSig.Set(stISO)
					}
					if endSig != nil {
						endSig.Set(iso)
					}
					pickingEnd.Set(false)
					openSig.Set(false)
					if opts.OnChange != nil {
						opts.OnChange(stISO, iso)
					}
				},
			})
		})
	})
	return anchor
}
