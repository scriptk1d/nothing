// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package table provides atomic, zero-sibling-dependency sortable column headers,
// interactive column resize dividers, multi-row checkbox selection, client-side
// pagination, O(visible) ui.List virtualization for 10,000+ row datasets, CSV export,
// and generic declarative data tables for MyGo applications.
package table

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"sort"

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
			rad(3),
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
	Columns []Column[T]
	Rows    []T
	// RowsFunc optionally supplies reactive or dynamically loaded rows instead of static Rows.
	RowsFunc func() []T
	// OnSortChange is invoked whenever the active sort column or direction changes.
	OnSortChange func(colID string, desc bool)
	SortBy       *ui.Signal[string]
	SortDesc     *ui.Signal[bool]
	RowKey       func(row T) string
	SelectedKey  *ui.Signal[string]
	SelectedKeys *ui.Signal[map[string]bool]
	ColumnWidths *ui.Signal[map[string]float32]
	Resizable    bool
	Page         *ui.Signal[int]
	PageSize     int
	// MaxHeight caps the virtualized scroll viewport when PageSize <= 0 and FillHeight is false
	// (defaults to 320 DIPs; short tables shrink naturally to fit their rows).
	MaxHeight float32
	// FillHeight stretches an unpaginated (PageSize <= 0) virtualized table via s.Height(0), s.Grow(1)
	// to fill adjustable split panes, floating windows, or full-screen views.
	FillHeight bool
	OnRowClick func(row T)
	EmptyText  string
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

// ClearSelection removes all selected row keys from sel (UI1-4).
func ClearSelection(sel *ui.Signal[map[string]bool]) {
	if sel == nil {
		return
	}
	if len(sel.Peek()) == 0 {
		return
	}
	sel.Set(map[string]bool{})
}

// PruneSelectedKeys removes any selected keys not present in validKeys and returns the count removed (UI1-5).
func PruneSelectedKeys(sel *ui.Signal[map[string]bool], validKeys []string) int {
	if sel == nil {
		return 0
	}
	cur := sel.Peek()
	if len(cur) == 0 {
		return 0
	}
	valid := make(map[string]bool, len(validKeys))
	for _, k := range validKeys {
		valid[k] = true
	}
	next := make(map[string]bool, len(cur))
	removed := 0
	for k, v := range cur {
		if v && valid[k] {
			next[k] = true
		} else if v {
			removed++
		}
	}
	if removed > 0 {
		sel.Set(next)
	}
	return removed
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

func renderReactiveMiniCheck(stateFn func() (checked, indeterminate bool), label string, onClick func()) {
	ui.ButtonBase().
		Label(label).
		OnClick(onClick).
		Style(
			s.Width(16), s.Height(16), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.BorderWidth(1),
			s.Dynamic(func() s.Attr {
				c, ind := stateFn()
				if c || ind {
					return s.Of(s.Background(s.Palette.Accent), s.BorderColor(s.Palette.Accent))
				}
				return s.Of(s.Background(s.Palette.Background), s.BorderColor(s.Palette.BorderStrong))
			}),
			s.Cursor(s.CursorPointer), s.Shrink(0),
		).
		Children(func() {
			ui.Dynamic(func() {
				c, ind := stateFn()
				if c {
					ui.Icon(svgCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.AccentText))
				} else if ind {
					ui.Icon(svgMinus).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.AccentText))
				}
			})
		})
}

type indexedTableRow[T any] struct {
	Index int
	Key   string
	Item  T
}

// Render builds a declarative, reactively sorted data table.
// Sorting is memoized strictly on SortBy/SortDesc (never re-sorting or rebuilding the table
// when SelectedKey or SelectedKeys changes), row selection highlights update in O(1) via
// per-row s.Dynamic, and unpaginated tables (PageSize <= 0) use MyGo's ui.List virtualization
// so 10,000+ rows scroll and select at 60+ FPS.
func Render[T any](cfg Config[T]) ui.Element {
	emptyMsg := cfg.EmptyText
	if emptyMsg == "" {
		emptyMsg = "No matching rows."
	}
	widthsSig := cfg.ColumnWidths
	if cfg.Resizable && widthsSig == nil {
		widthsSig = NewColumnWidths()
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

	// Memoize sorting strictly on SortBy & SortDesc: clicking/checking rows never re-sorts!
	sortedMemo := ui.NewMemoFunc(func() []T {
		col := ""
		desc := false
		if cfg.SortBy != nil {
			col = cfg.SortBy.Get()
		}
		if cfg.SortDesc != nil {
			desc = cfg.SortDesc.Get()
		}
		rows := cfg.Rows
		if cfg.RowsFunc != nil {
			rows = cfg.RowsFunc()
		}
		return SortRows(rows, cfg.Columns, col, desc)
	}, nil)

	visibleSliceMemo := ui.NewMemoFunc(func() []indexedTableRow[T] {
		sorted := sortedMemo.Get()
		pageIdx := 0
		if cfg.Page != nil {
			pageIdx = cfg.Page.Get()
		}
		vis, _, _, _, _ := PaginateRows(sorted, pageIdx, cfg.PageSize)
		out := make([]indexedTableRow[T], len(vis))
		for i, r := range vis {
			rk := ""
			if cfg.RowKey != nil {
				rk = cfg.RowKey(r)
			}
			if rk == "" {
				rk = fmt.Sprintf("__row_%d", i)
			}
			out[i] = indexedTableRow[T]{Index: i, Key: rk, Item: r}
		}
		return out
	}, nil)

	const rowH float32 = 32

	outerAttrs := []s.Attr{
		s.Width(s.Fill),
		rad(6),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Surface),
		s.Overflow(s.Clip),
	}
	if cfg.PageSize <= 0 && (cfg.FillHeight || cfg.MaxHeight < 0) {
		outerAttrs = append(outerAttrs, s.Height(0), s.Grow(1), s.MinHeight(0))
	}

	renderSingleRow := func(ir indexedTableRow[T], totalVis int) {
		r := ir.Item
		rawKey := ""
		if cfg.RowKey != nil {
			rawKey = cfg.RowKey(r)
		}
		borderBottom := float32(1)
		if ir.Index == totalVis-1 && cfg.PageSize <= 0 {
			borderBottom = 0
		}

		rowEl := ui.Row().Style(
			s.Width(s.Fill),
			s.Height(rowH),
			s.Padding(0, 10),
			s.Gap(8),
			s.Align(s.Center),
			s.Dynamic(func() s.Attr {
				isSel := false
				if rawKey != "" {
					if cfg.SelectedKey != nil && cfg.SelectedKey.Get() == rawKey {
						isSel = true
					}
					if !isSel && cfg.SelectedKeys != nil && cfg.SelectedKeys.Get()[rawKey] {
						isSel = true
					}
				}
				if isSel {
					return s.Background(s.Palette.Accent.Alpha(0.14))
				}
				return s.Background(s.Palette.Surface)
			}),
			s.BorderWidth(0, 0, borderBottom, 0),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover)),
		)
		if cfg.OnRowClick != nil || cfg.SelectedKey != nil {
			rowEl.Style(s.Cursor(s.CursorPointer)).OnClick(func() {
				if cfg.SelectedKey != nil && rawKey != "" {
					cfg.SelectedKey.Set(rawKey)
				}
				if cfg.OnRowClick != nil {
					cfg.OnRowClick(r)
				}
			})
		}
		rowEl.Children(func() {
			if cfg.SelectedKeys != nil && cfg.RowKey != nil {
				renderReactiveMiniCheck(func() (bool, bool) {
					return rawKey != "" && cfg.SelectedKeys.Get()[rawKey], false
				}, "Select row "+rawKey, func() {
					ToggleRowKey(cfg.SelectedKeys, rawKey)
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

	return ui.Column().Style(outerAttrs...).Children(func() {
		// Stably mounted Header Row (never destroyed on row selection or column resize!)
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(30),
			s.Padding(0, 10),
			s.Gap(8),
			s.Align(s.Center),
			s.Background(s.Palette.Background),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Border),
			s.Shrink(0),
		).Children(func() {
			if cfg.SelectedKeys != nil && cfg.RowKey != nil {
				renderReactiveMiniCheck(func() (bool, bool) {
					vis := visibleSliceMemo.Get()
					selMap := cfg.SelectedKeys.Get()
					totalKeys, selCount := 0, 0
					for _, ir := range vis {
						if k := cfg.RowKey(ir.Item); k != "" {
							totalKeys++
							if selMap[k] {
								selCount++
							}
						}
					}
					all := totalKeys > 0 && selCount == totalKeys
					some := selCount > 0 && !all
					return all, some
				}, "Select all visible rows", func() {
					vis := visibleSliceMemo.Peek()
					selMap := cfg.SelectedKeys.Peek()
					keys := make([]string, 0, len(vis))
					selCount := 0
					for _, ir := range vis {
						if k := cfg.RowKey(ir.Item); k != "" {
							keys = append(keys, k)
							if selMap[k] {
								selCount++
							}
						}
					}
					all := len(keys) > 0 && selCount == len(keys)
					SetAllRowKeys(cfg.SelectedKeys, keys, !all)
				})
			}

			for _, item := range cfg.Columns {
				c := item
				baseW := colWidthPeek(c)
				just := s.Start
				if c.AlignEnd {
					just = s.End
				}
				if c.Less != nil && cfg.SortBy != nil && cfg.SortDesc != nil {
					btn := ui.ButtonBase().
						Label("Sort by "+c.Title).
						Tooltip(c.Title).
						OnClick(func() {
							CycleSort(cfg.SortBy, cfg.SortDesc, c.ID, c.DefaultDesc)
							if cfg.OnSortChange != nil {
								cfg.OnSortChange(cfg.SortBy.Peek(), cfg.SortDesc.Peek())
							}
						}).
						Style(
							s.Height(24),
							s.Padding(0, 4),
							rad(3),
							s.Align(s.Center),
							s.Justify(just),
							s.Dynamic(func() s.Attr {
								if cfg.SortBy.Get() == c.ID && c.ID != "" {
									return s.TextColor(s.Palette.Accent)
								}
								return s.TextColor(s.Palette.TextMuted)
							}),
							s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
							s.Cursor(s.CursorPointer),
							s.MinWidth(0),
						)
					if baseW > 0 {
						btn.Style(s.Shrink(0), s.Dynamic(func() s.Attr { return s.Width(colWidthReactive(c)) }))
					}
					if c.Grow {
						btn.Style(s.Grow(1))
					}
					btn.Children(func() {
						ui.Text(func() string {
							return c.Title + FormatSortArrow(cfg.SortBy.Get(), c.ID, cfg.SortDesc.Get())
						}).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.SingleLine(true))
					})
				} else {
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
							case ui.PointerRelease:
								dragging = false
							case ui.PointerCancel:
								if dragging && widthsSig != nil {
									curMap := widthsSig.Peek()
									nextMap := make(map[string]float32, len(curMap)+1)
									for k, v := range curMap {
										nextMap[k] = v
									}
									nextMap[c.ID] = origW
									widthsSig.Set(nextMap)
								}
								dragging = false
							}
						}).
						Style(
							s.Width(5),
							s.Height(18),
							rad(2),
							s.Hover(s.Background(s.Palette.Accent.Alpha(0.55))),
							s.Cursor(s.CursorResizeColumn),
							s.Shrink(0),
						)
				}
			}
		})

		// Selection summary bar (UI1-4 / UI1-5): visible in both paginated and unpaginated modes
		if cfg.SelectedKeys != nil && cfg.RowKey != nil {
			ui.Dynamic(func() {
				selMap := cfg.SelectedKeys.Get()
				totalSel := 0
				for _, v := range selMap {
					if v {
						totalSel++
					}
				}
				if totalSel == 0 {
					return
				}
				sorted := sortedMemo.Get()
				valid := make(map[string]bool, len(sorted))
				for _, r := range sorted {
					if k := cfg.RowKey(r); k != "" {
						valid[k] = true
					}
				}
				hiddenSel := 0
				for k, v := range selMap {
					if v && !valid[k] {
						hiddenSel++
					}
				}
				label := fmt.Sprintf("%d selected", totalSel)
				if hiddenSel > 0 {
					label += fmt.Sprintf(" (%d outside current view)", hiddenSel)
				}
				ui.Row().Style(
					s.Width(s.Fill), s.Height(28), s.Padding(0, 10), s.Gap(8),
					s.Align(s.Center), s.Justify(s.SpaceBetween),
					s.Background(s.Palette.Accent.Alpha(0.08)),
					s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Accent.Alpha(0.25)),
					s.Shrink(0),
				).Children(func() {
					ui.Text(label).Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
					ui.ButtonBase().
						Label("Clear selection").
						OnClick(func() { ClearSelection(cfg.SelectedKeys) }).
						Style(
							s.Height(22), s.Padding(0, 8), rad(4),
							s.Align(s.Center), s.Justify(s.Center),
							s.Background(s.Palette.Surface), s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.TextColor(s.Palette.TextMuted),
							s.Hover(s.TextColor(s.Palette.Text), s.BorderColor(s.Palette.Accent)),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Text("Clear").Style(s.FontSize(10), s.FontWeight(s.Medium))
						})
				})
			})
		}

		initialCount := len(sortedMemo.Peek())
		if initialCount == 0 && cfg.RowsFunc == nil {
			ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Justify(s.Center)).Children(func() {
				ui.Text(emptyMsg).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			})
			return
		}

		// Unpaginated mode: O(visible) ui.List virtualization supporting 10,000+ rows smoothly
		if cfg.PageSize <= 0 {
			ui.Show(func() bool { return len(sortedMemo.Get()) == 0 }, func() {
				ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Justify(s.Center)).Children(func() {
					ui.Text(emptyMsg).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				})
			})
			ui.Show(func() bool { return len(sortedMemo.Get()) > 0 }, func() {
				listEl := ui.List(visibleSliceMemo.Get, func(ir indexedTableRow[T]) string { return ir.Key }, func(ir indexedTableRow[T], _ ui.ListRow) {
					renderSingleRow(ir, len(sortedMemo.Peek()))
				}).RowHeight(rowH)

				if cfg.FillHeight || cfg.MaxHeight < 0 {
					listEl.Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0))
				} else {
					maxH := cfg.MaxHeight
					if maxH <= 0 {
						maxH = 320
					}
					bodyH := min(maxH, float32(max(1, len(sortedMemo.Peek())))*rowH)
					listEl.Style(s.Width(s.Fill), s.Height(bodyH))
				}
			})
			return
		}

		// Paginated mode: render only the bounded page slice + pagination footer
		ui.Dynamic(func() {
			vis := visibleSliceMemo.Get()
			for _, ir := range vis {
				renderSingleRow(ir, len(vis))
			}
		})

		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(30),
			s.Padding(0, 10),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Background),
			s.Shrink(0),
		).Children(func() {
			ui.Text(func() string {
				sorted := sortedMemo.Get()
				pageIdx := 0
				if cfg.Page != nil {
					pageIdx = cfg.Page.Get()
				}
				_, _, _, startItem, endItem := PaginateRows(sorted, pageIdx, cfg.PageSize)
				summary := fmt.Sprintf("Showing %d-%d of %d", startItem, endItem, len(sorted))
				if cfg.SelectedKeys != nil {
					if cnt := len(cfg.SelectedKeys.Get()); cnt > 0 {
						summary += fmt.Sprintf(" (%d selected)", cnt)
					}
				}
				return summary
			}).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))

			ui.Dynamic(func() {
				sorted := sortedMemo.Get()
				pageIdx := 0
				if cfg.Page != nil {
					pageIdx = cfg.Page.Get()
				}
				_, clampedPage, totalPages, _, _ := PaginateRows(sorted, pageIdx, cfg.PageSize)

				ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
					pageBtn := func(label string, target int, active, enabled bool, disabledReason string) {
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
							Disabled(!enabled).
							Style(
								s.Height(24), s.Padding(0, 8), rad(4),
								s.Align(s.Center), s.Justify(s.Center),
								s.Background(bg), s.BorderWidth(1), s.BorderColor(borderCol),
								s.TextColor(fg), s.Cursor(cursor),
							)
						if enabled && cfg.Page != nil {
							btn.Style(s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text))).
								OnClick(func() { cfg.Page.Set(target) })
						} else {
							btn.Style(s.Opacity(0.45))
							if disabledReason != "" {
								btn.Tooltip(disabledReason)
							}
						}
						btn.Children(func() {
							ui.Text(label).Style(s.FontSize(10.5), s.FontWeight(s.Medium))
						})
					}

					pageBtn("Prev", clampedPage-1, false, clampedPage > 0, "Already on first page")
					for p := 0; p < totalPages && p < 7; p++ {
						pageBtn(fmt.Sprintf("%d", p+1), p, p == clampedPage, true, "")
					}
					pageBtn("Next", clampedPage+1, false, clampedPage+1 < totalPages, "Already on last page")
				})
			})
		})
	})
}
