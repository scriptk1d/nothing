// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package components

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CycleSortColumn toggles ascending/descending when clicking the already-active column,
// or activates colID with defaultDesc on first click.
func CycleSortColumn(sortBy *ui.Signal[string], sortDesc *ui.Signal[bool], colID string, defaultDesc bool) {
	if sortBy == nil || sortDesc == nil {
		return
	}
	if sortBy.Peek() == colID {
		sortDesc.Update(func(v bool) bool { return !v })
		return
	}
	sortBy.Set(colID)
	sortDesc.Set(defaultDesc)
}

// FormatSortArrow returns a compact directional indicator for an active sort column.
func FormatSortArrow(activeCol, colID string, desc bool) string {
	if activeCol != colID {
		return ""
	}
	if desc {
		return " v"
	}
	return " ^"
}

// SortableHeaderCell renders an interactive clickable column header button for tabular views.
func SortableHeaderCell(label, colID, activeCol string, desc bool, width float32, grow bool, alignEnd bool, onClick func()) ui.Element {
	isActive := activeCol == colID && colID != ""
	fg := s.Palette.TextMuted
	if isActive {
		fg = s.Palette.Accent
	}
	just := s.Start
	if alignEnd {
		just = s.End
	}
	btn := ui.ButtonBase().
		Label("Sort by " + label).
		Tooltip(label).
		Style(
			s.Height(24),
			s.Padding(0, 4),
			s.Radius(3),
			s.Align(s.Center),
			s.Justify(just),
			s.TextColor(fg),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer),
			s.MinWidth(0),
		)
	if width > 0 {
		btn.Style(s.Width(width), s.Shrink(0))
	}
	if grow {
		btn.Style(s.Grow(1))
	}
	if onClick != nil {
		btn.OnClick(onClick)
	}
	return btn.Children(func() {
		ui.Text(label + FormatSortArrow(activeCol, colID, desc)).Style(
			s.FontSize(11),
			s.FontWeight(s.Semibold),
			s.SingleLine(true),
		)
	})
}
