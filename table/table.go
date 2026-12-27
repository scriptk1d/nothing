// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package table provides atomic, zero-sibling-dependency sortable column headers and
// generic declarative data tables for MyGo applications.
package table

import (
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CycleSort toggles ascending/descending when clicking the already-active column,
// or activates colID with defaultDesc on first click.
func CycleSort(sortBy *ui.Signal[string], sortDesc *ui.Signal[bool], colID string, defaultDesc bool) {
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

// SortableHeader renders an interactive clickable column header button for tabular views.
func SortableHeader(label, colID, activeCol string, desc bool, width float32, grow bool, alignEnd bool, onClick func()) ui.Element {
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
		Label("Sort by "+label).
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
		ui.Text(label+FormatSortArrow(activeCol, colID, desc)).Style(
			s.FontSize(11),
			s.FontWeight(s.Semibold),
			s.SingleLine(true),
		)
	})
}

// Column defines one typed column in a generic DataTable.
type Column[T any] struct {
	ID          string
	Title       string
	Width       float32
	Grow        bool
	AlignEnd    bool
	DefaultDesc bool
	// Less optionally defines ascending comparison between two rows when sorting by this column.
	Less func(a, b T) bool
	// RenderCell renders the cell contents for row.
	RenderCell func(row T)
}

// Config configures a generic reactive DataTable rendered via Render.
type Config[T any] struct {
	Columns     []Column[T]
	Rows        []T
	SortBy      *ui.Signal[string]
	SortDesc    *ui.Signal[bool]
	RowKey      func(row T) string
	SelectedKey *ui.Signal[string]
	OnRowClick  func(row T)
	EmptyText   string
}

// SortRows returns a sorted shallow copy of rows according to activeCol and desc.
func SortRows[T any](rows []T, cols []Column[T], activeCol string, desc bool) []T {
	out := make([]T, len(rows))
	copy(out, rows)
	if activeCol == "" || len(out) <= 1 {
		return out
	}
	var less func(a, b T) bool
	for _, c := range cols {
		if c.ID == activeCol && c.Less != nil {
			less = c.Less
			break
		}
	}
	if less == nil {
		return out
	}
	sort.SliceStable(out, func(i, j int) bool {
		if desc {
			return less(out[j], out[i])
		}
		return less(out[i], out[j])
	})
	return out
}

// Render builds a declarative, reactively sorted data table with hover states and optional row selection.
func Render[T any](cfg Config[T]) ui.Element {
	emptyMsg := cfg.EmptyText
	if emptyMsg == "" {
		emptyMsg = "No matching rows."
	}
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(6),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Dynamic(func() {
			col := ""
			desc := false
			if cfg.SortBy != nil {
				col = cfg.SortBy.Get()
			}
			if cfg.SortDesc != nil {
				desc = cfg.SortDesc.Get()
			}
			selKey := ""
			if cfg.SelectedKey != nil {
				selKey = cfg.SelectedKey.Get()
			}

			// Header row
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(30),
				s.Padding(0, 10),
				s.Gap(8),
				s.Align(s.Center),
				s.Background(s.Palette.Background),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				for _, item := range cfg.Columns {
					c := item
					if c.Less != nil && cfg.SortBy != nil && cfg.SortDesc != nil {
						SortableHeader(c.Title, c.ID, col, desc, c.Width, c.Grow, c.AlignEnd, func() {
							CycleSort(cfg.SortBy, cfg.SortDesc, c.ID, c.DefaultDesc)
						})
					} else {
						just := s.Start
						if c.AlignEnd {
							just = s.End
						}
						cell := ui.Row().Style(s.Height(24), s.Padding(0, 4), s.Align(s.Center), s.Justify(just), s.MinWidth(0))
						if c.Width > 0 {
							cell.Style(s.Width(c.Width), s.Shrink(0))
						}
						if c.Grow {
							cell.Style(s.Grow(1))
						}
						cell.Children(func() {
							ui.Text(c.Title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						})
					}
				}
			})

			sorted := SortRows(cfg.Rows, cfg.Columns, col, desc)
			if len(sorted) == 0 {
				ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Justify(s.Center)).Children(func() {
					ui.Text(emptyMsg).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
				return
			}

			for idx, item := range sorted {
				r := item
				rowKey := ""
				if cfg.RowKey != nil {
					rowKey = cfg.RowKey(r)
				}
				isSelected := rowKey != "" && rowKey == selKey
				bg := s.Palette.Surface
				if isSelected {
					bg = s.Palette.Accent.Alpha(0.14)
				}
				borderBottom := float32(1)
				if idx == len(sorted)-1 {
					borderBottom = 0
				}

				rowEl := ui.Row().Style(
					s.Width(s.Fill),
					s.Height(32),
					s.Padding(0, 10),
					s.Gap(8),
					s.Align(s.Center),
					s.Background(bg),
					s.BorderWidth(0, 0, borderBottom, 0),
					s.BorderColor(s.Palette.Border),
					s.Hover(s.Background(s.Palette.SurfaceHover)),
				)
				if cfg.OnRowClick != nil || cfg.SelectedKey != nil {
					rowEl.Style(s.Cursor(s.CursorPointer)).OnClick(func() {
						if cfg.SelectedKey != nil && rowKey != "" {
							cfg.SelectedKey.Set(rowKey)
						}
						if cfg.OnRowClick != nil {
							cfg.OnRowClick(r)
						}
					})
				}
				rowEl.Children(func() {
					for _, colItem := range cfg.Columns {
						c := colItem
						just := s.Start
						if c.AlignEnd {
							just = s.End
						}
						box := ui.Row().Style(s.Align(s.Center), s.Justify(just), s.MinWidth(0))
						if c.Width > 0 {
							box.Style(s.Width(c.Width), s.Shrink(0))
						}
						if c.Grow {
							box.Style(s.Grow(1))
						}
						box.Children(func() {
							if c.RenderCell != nil {
								c.RenderCell(r)
							}
						})
					}
				})
			}
		})
	})
}
