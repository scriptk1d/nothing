// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package table

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCycleSortAndSortRows(t *testing.T) {
	col := ui.NewSignal("name")
	desc := ui.NewSignal(false)

	CycleSort(col, desc, "name", false)
	if !desc.Peek() || FormatSortArrow(col.Peek(), "name", desc.Peek()) != " v" {
		t.Fatal("expected toggling active column to flip desc=true")
	}

	CycleSort(col, desc, "latency", true)
	if col.Peek() != "latency" || !desc.Peek() {
		t.Fatal("expected switch to latency desc=true")
	}

	type item struct {
		Name    string
		Latency int
	}
	cols := []Column[item]{
		{ID: "name", Title: "Name", Less: func(a, b item) bool { return a.Name < b.Name }},
		{ID: "latency", Title: "Latency", Less: func(a, b item) bool { return a.Latency < b.Latency }},
	}
	rows := []item{{Name: "b", Latency: 10}, {Name: "a", Latency: 40}, {Name: "c", Latency: 5}}
	sorted := SortRows(rows, cols, "latency", false)
	if sorted[0].Name != "c" || sorted[2].Name != "a" {
		t.Fatalf("unexpected ascending sort order: %+v", sorted)
	}
	sortedDesc := SortRows(rows, cols, "latency", true)
	if sortedDesc[0].Name != "a" || sortedDesc[2].Name != "c" {
		t.Fatalf("unexpected descending sort order: %+v", sortedDesc)
	}
}

func TestPaginationMultiSelectAndExportCSV(t *testing.T) {
	type row struct {
		ID  string
		Val int
	}
	rows := []row{{"r1", 10}, {"r2", 20}, {"r3", 30}, {"r4", 40}, {"r5", 50}}
	slice, p, total, start, end := PaginateRows(rows, 1, 2)
	if len(slice) != 2 || slice[0].ID != "r3" || p != 1 || total != 3 || start != 3 || end != 4 {
		t.Fatalf("unexpected page 1 slice: %+v (p=%d total=%d %d..%d)", slice, p, total, start, end)
	}
	// Out-of-range page clamps to final page
	slice2, p2, _, start2, end2 := PaginateRows(rows, 99, 2)
	if len(slice2) != 1 || slice2[0].ID != "r5" || p2 != 2 || start2 != 5 || end2 != 5 {
		t.Fatalf("unexpected clamped page slice: %+v (p=%d %d..%d)", slice2, p2, start2, end2)
	}

	sel := NewSelectedKeys("r1")
	ToggleRowKey(sel, "r2")
	if !sel.Peek()["r1"] || !sel.Peek()["r2"] {
		t.Fatal("expected r1 and r2 selected")
	}
	ToggleRowKey(sel, "r1")
	if sel.Peek()["r1"] || !sel.Peek()["r2"] {
		t.Fatal("expected r1 unselected and r2 selected")
	}
	SetAllRowKeys(sel, []string{"r3", "r4"}, true)
	if len(sel.Peek()) != 3 {
		t.Fatalf("expected 3 selected keys, got %d", len(sel.Peek()))
	}

	cols := []Column[row]{
		{ID: "id", Title: "Identifier"},
		{ID: "val", Title: "Metric,Value"},
	}
	csvText := ExportCSV(rows[:2], cols, func(colID string, r row) string {
		if colID == "id" {
			return r.ID
		}
		return fmt.Sprintf("%d", r.Val)
	})
	if !strings.Contains(csvText, "Identifier,\"Metric,Value\"\nr1,10\nr2,20\n") {
		t.Fatalf("unexpected CSV output:\n%s", csvText)
	}

	// Headless render check with pagination, multi-select, and resizable columns enabled
	pageSig := ui.NewSignal(0)
	img := ui.Render(func() {
		Render(Config[row]{
			Columns: []Column[row]{
				{ID: "id", Title: "ID", Grow: true, RenderCell: func(r row) { ui.Text(r.ID) }},
				{ID: "val", Title: "Val", Width: 80, RenderCell: func(r row) { ui.Text(fmt.Sprintf("%d", r.Val)) }},
			},
			Rows:         rows,
			RowKey:       func(r row) string { return r.ID },
			SelectedKeys: sel,
			Resizable:    true,
			Page:         pageSig,
			PageSize:     3,
		})
	}, 480, 260, 1.0)
	if img == nil || img.Bounds().Dx() != 480 {
		t.Fatal("table headless render failed")
	}
}
