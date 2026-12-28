// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package table provides atomic, zero-sibling-dependency sortable column headers,
// interactive column resize dividers, multi-row checkbox selection, client-side
// pagination, CSV export, and generic declarative data tables for MyGo applications.
package table

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"sort"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	svgCheck = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5L6.5 11.5L12.5 4.5"/></svg>`))
	svgMinus = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M3.5 7.25h9v1.5h-9z"/></svg>`))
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
	MinWidth    float32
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
	Columns      []Column[T]
	Rows         []T
	SortBy       *ui.Signal[string]
	SortDesc     *ui.Signal[bool]
	RowKey       func(row T) string
	SelectedKey  *ui.Signal[string]
	SelectedKeys *ui.Signal[map[string]bool]
	ColumnWidths *ui.Signal[map[string]float32]
	Resizable    bool
	Page         *ui.Signal[int]
	PageSize     int
	OnRowClick   func(row T)
	EmptyText    string
}

// NewSelectedKeys creates a non-comparable reactive selection map signal for multi-row selection.
func NewSelectedKeys(initial ...string) *ui.Signal[map[string]bool] {
	m := make(map[string]bool, len(initial))
	for _, k := range initial {
		if k != "" {
			m[k] = true
		}
	}
	return ui.NewSignalFunc(m, nil)
}

// NewColumnWidths creates a non-comparable reactive column width override map signal.
func NewColumnWidths() *ui.Signal[map[string]float32] {
	return ui.NewSignalFunc(map[string]float32{}, nil)
}

// ToggleRowKey flips key inside sel and updates the signal with a cloned map.
func ToggleRowKey(sel *ui.Signal[map[string]bool], key string) {
	if sel == nil || key == "" {
		return
	}
	cur := sel.Peek()
	next := make(map[string]bool, len(cur)+1)
	for k, v := range cur {
		if v {
			next[k] = true
		}
	}
	if next[key] {
		delete(next, key)
	} else {
		next[key] = true
	}
	sel.Set(next)
}

// SetAllRowKeys selects or clears all provided keys inside sel.
func SetAllRowKeys(sel *ui.Signal[map[string]bool], keys []string, checked bool) {
	if sel == nil {
		return
	}
	cur := sel.Peek()
	next := make(map[string]bool, len(cur)+len(keys))
	for k, v := range cur {
		if v {
			next[k] = true
		}
	}
	for _, k := range keys {
		if k == "" {
			continue
		}
		if checked {
			next[k] = true
		} else {
			delete(next, k)
		}
	}
	sel.Set(next)
}

// PaginateRows slices rows for 0-indexed page with pageSize, returning the clamped
// page index, total page count, and 1-based display bounds [startItem..endItem].
func PaginateRows[T any](rows []T, page, pageSize int) (slice []T, clampedPage, totalPages, startItem, endItem int) {
	n := len(rows)
	if pageSize <= 0 || n == 0 {
		if n == 0 {
			return rows, 0, 1, 0, 0
		}
		return rows, 0, 1, 1, n
	}
	totalPages = (n + pageSize - 1) / pageSize
	clampedPage = page
	if clampedPage < 0 {
		clampedPage = 0
	}
	if clampedPage >= totalPages {
		clampedPage = totalPages - 1
	}
	lo := clampedPage * pageSize
	hi := lo + pageSize
	if hi > n {
		hi = n
	}
	return rows[lo:hi], clampedPage, totalPages, lo + 1, hi
}

// ExportCSV serializes rows and columns into RFC 4180 CSV text using cellText(colID, row).
func ExportCSV[T any](rows []T, cols []Column[T], cellText func(colID string, row T) string) string {
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)
	headers := make([]string, len(cols))
	for i, c := range cols {
		if c.Title != "" {
			headers[i] = c.Title
		} else {
			headers[i] = c.ID
		}
	}
	_ = w.Write(headers)
	for _, r := range rows {
		rec := make([]string, len(cols))
		for i, c := range cols {
			if cellText != nil {
				rec[i] = cellText(c.ID, r)
			}
		}
		_ = w.Write(rec)
	}
	w.Flush()
	return buf.String()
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

func renderMiniCheck(checked, indeterminate bool, label string, onClick func()) {
	active := checked || indeterminate
	bg := s.Palette.Background
	borderCol := s.Palette.BorderStrong
	if active {
		bg = s.Palette.Accent
		borderCol = s.Palette.Accent
	}
	ui.ButtonBase().
		Label(label).
		OnClick(onClick).
		Style(
			s.Width(16), s.Height(16), s.Radius(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg),
			s.BorderWidth(1), s.BorderColor(borderCol),
			s.Cursor(s.CursorPointer), s.Shrink(0),
		).
		Children(func() {
			if checked {
				ui.Icon(svgCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Hex("#ffffff")))
			} else if indeterminate {
				ui.Icon(svgMinus).Style(s.Width(10), s.Height(10), s.TextColor(s.Hex("#ffffff")))
			}
		})
}

// Render builds a declarative, reactively sorted data table with hover states,
// optional single/multi-row selection, interactive column resizing, and client-side pagination.
func Render[T any](cfg Config[T]) ui.Element {
	emptyMsg := cfg.EmptyText
	if emptyMsg == "" {
		emptyMsg = "No matching rows."
	}
	widthsSig := cfg.ColumnWidths
	if cfg.Resizable && widthsSig == nil {
		widthsSig = NewColumnWidths()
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
			var selMap map[string]bool
			if cfg.SelectedKeys != nil {
				selMap = cfg.SelectedKeys.Get()
			}
			colWidthPeek := func(c Column[T]) float32 {
				if widthsSig != nil {
					if w, ok := widthsSig.Peek()[c.ID]; ok && w > 0 {
						return w
					}
				}
				return c.Width
			}
			colWidthReactive := func(c Column[T]) float32 {
				if widthsSig != nil {
					if w, ok := widthsSig.Get()[c.ID]; ok && w > 0 {
						return w
					}
				}
				return c.Width
			}

			sorted := SortRows(cfg.Rows, cfg.Columns, col, desc)
			pageIdx := 0
			if cfg.Page != nil {
				pageIdx = cfg.Page.Get()
			}
			visibleRows, clampedPage, totalPages, startItem, endItem := PaginateRows(sorted, pageIdx, cfg.PageSize)

			// Compute multi-select header state across visible rows
			var visibleKeys []string
			selectedVisible := 0
			if cfg.SelectedKeys != nil && cfg.RowKey != nil {
				visibleKeys = make([]string, 0, len(visibleRows))
				for _, r := range visibleRows {
					if k := cfg.RowKey(r); k != "" {
						visibleKeys = append(visibleKeys, k)
						if selMap[k] {
							selectedVisible++
						}
					}
				}
			}
			allSelected := len(visibleKeys) > 0 && selectedVisible == len(visibleKeys)
			someSelected := selectedVisible > 0 && !allSelected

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
				if cfg.SelectedKeys != nil && cfg.RowKey != nil {
					renderMiniCheck(allSelected, someSelected, "Select all visible rows", func() {
						SetAllRowKeys(cfg.SelectedKeys, visibleKeys, !allSelected)
					})
				}
				for _, item := range cfg.Columns {
					c := item
					baseW := colWidthPeek(c)
					if c.Less != nil && cfg.SortBy != nil && cfg.SortDesc != nil {
						hdrEl := SortableHeader(c.Title, c.ID, col, desc, baseW, c.Grow, c.AlignEnd, func() {
							CycleSort(cfg.SortBy, cfg.SortDesc, c.ID, c.DefaultDesc)
						})
						if !c.Grow && baseW > 0 && widthsSig != nil {
							hdrEl.Style(s.Dynamic(func() s.Attr { return s.Width(colWidthReactive(c)) }))
						}
					} else {
						just := s.Start
						if c.AlignEnd {
							just = s.End
						}
						cell := ui.Row().Style(s.Height(24), s.Padding(0, 4), s.Align(s.Center), s.Justify(just), s.MinWidth(0))
						if baseW > 0 {
							cell.Style(s.Shrink(0), s.Dynamic(func() s.Attr { return s.Width(colWidthReactive(c)) }))
						}
						if c.Grow {
							cell.Style(s.Grow(1))
						}
						cell.Children(func() {
							ui.Text(c.Title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
						})
					}

					// Interactive column resize handle for fixed-width columns (never unmounted during drag!)
					if cfg.Resizable && !c.Grow && baseW > 0 && c.ID != "" {
						var dragging bool
						var startX, origW float32
						minW := c.MinWidth
						if minW <= 0 {
							minW = 56
						}
						ui.Box().
							Label("Resize column "+c.ID).
							OnPointer(func(ev ui.PointerEvent) {
								switch ev.Kind {
								case ui.PointerPress:
									if ev.Button == 0 {
										dragging = true
										startX = ev.Window.X
										origW = colWidthPeek(c)
									}
								case ui.PointerMove:
									if dragging && widthsSig != nil {
										nw := max(minW, origW+(ev.Window.X-startX))
										curMap := widthsSig.Peek()
										nextMap := make(map[string]float32, len(curMap)+1)
										for k, v := range curMap {
											nextMap[k] = v
										}
										nextMap[c.ID] = nw
										widthsSig.Set(nextMap)
									}
								case ui.PointerRelease, ui.PointerCancel:
									dragging = false
								}
							}).
							Style(
								s.Width(5),
								s.Height(18),
								s.Radius(2),
								s.Hover(s.Background(s.Palette.Accent.Alpha(0.55))),
								s.Cursor(s.CursorResizeColumn),
								s.Shrink(0),
							)
					}
				}
			})

			if len(visibleRows) == 0 {
				ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Justify(s.Center)).Children(func() {
					ui.Text(emptyMsg).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
				return
			}

			for idx, item := range visibleRows {
				r := item
				rowKey := ""
				if cfg.RowKey != nil {
					rowKey = cfg.RowKey(r)
				}
				checked := rowKey != "" && selMap != nil && selMap[rowKey]
				isSelected := checked || (rowKey != "" && rowKey == selKey)
				bg := s.Palette.Surface
				if isSelected {
					bg = s.Palette.Accent.Alpha(0.14)
				}
				borderBottom := float32(1)
				if idx == len(visibleRows)-1 && cfg.PageSize <= 0 {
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
					if cfg.SelectedKeys != nil && cfg.RowKey != nil {
						renderMiniCheck(checked, false, "Select row "+rowKey, func() {
							ToggleRowKey(cfg.SelectedKeys, rowKey)
						})
					}
					for _, colItem := range cfg.Columns {
						c := colItem
						baseW := colWidthPeek(c)
						just := s.Start
						if c.AlignEnd {
							just = s.End
						}
						box := ui.Row().Style(s.Align(s.Center), s.Justify(just), s.MinWidth(0))
						if baseW > 0 {
							box.Style(s.Shrink(0), s.Dynamic(func() s.Attr { return s.Width(colWidthReactive(c)) }))
						}
						if c.Grow {
							box.Style(s.Grow(1))
						}
						box.Children(func() {
							if c.RenderCell != nil {
								c.RenderCell(r)
							}
						})
						if cfg.Resizable && !c.Grow && baseW > 0 && c.ID != "" {
							ui.Box().Style(s.Width(5), s.Shrink(0))
						}
					}
				})
			}

			// Pagination footer bar when PageSize > 0
			if cfg.PageSize > 0 {
				ui.Row().Style(
					s.Width(s.Fill),
					s.Height(30),
					s.Padding(0, 10),
					s.Align(s.Center),
					s.Justify(s.SpaceBetween),
					s.Background(s.Palette.Background),
				).Children(func() {
					summary := fmt.Sprintf("Showing %d-%d of %d", startItem, endItem, len(sorted))
					if cfg.SelectedKeys != nil && len(selMap) > 0 {
						summary += fmt.Sprintf(" (%d selected)", len(selMap))
					}
					ui.Text(summary).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))

					ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
						pageBtn := func(label string, target int, active, enabled bool) {
							fg := s.Palette.TextMuted
							bg := s.Palette.Surface
							borderCol := s.Palette.Border
							cursor := s.CursorPointer
							if active {
								fg = s.Palette.Accent
								bg = s.Palette.Accent.Alpha(0.15)
								borderCol = s.Palette.Accent.Alpha(0.6)
							}
							if !enabled {
								cursor = s.CursorNotAllowed
							}
							btn := ui.ButtonBase().
								Label(label).
								Style(
									s.Height(22), s.Padding(0, 7), s.Radius(4),
									s.Align(s.Center), s.Justify(s.Center),
									s.Background(bg), s.BorderWidth(1), s.BorderColor(borderCol),
									s.TextColor(fg), s.Cursor(cursor),
								)
							if enabled && cfg.Page != nil {
								btn.Style(s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text))).
									OnClick(func() { cfg.Page.Set(target) })
							} else {
								btn.Style(s.Opacity(0.45))
							}
							btn.Children(func() {
								ui.Text(label).Style(s.FontSize(10.5), s.FontWeight(s.Medium))
							})
						}

						pageBtn("Prev", clampedPage-1, false, clampedPage > 0)
						for p := 0; p < totalPages && p < 7; p++ {
							pageBtn(fmt.Sprintf("%d", p+1), p, p == clampedPage, true)
						}
						pageBtn("Next", clampedPage+1, false, clampedPage+1 < totalPages)
					})
				})
			}
		})
	})
}
