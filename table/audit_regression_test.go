// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package table

import (
	"fmt"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestTable10KVirtualizationFillHeightAndZeroResortOnRowClick(t *testing.T) {
	type rec struct {
		ID  string
		Seq int
	}
	rows := make([]rec, 10000)
	for i := range rows {
		rows[i] = rec{ID: fmt.Sprintf("row-%05d", i+1), Seq: i + 1}
	}

	sortComparisons := 0
	sortBy := ui.NewSignal("seq")
	sortDesc := ui.NewSignal(false)
	selKey := ui.NewSignal("")

	tester := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Render(Config[rec]{
				Rows:        rows,
				RowKey:      func(r rec) string { return r.ID },
				SelectedKey: selKey,
				SortBy:      sortBy,
				SortDesc:    sortDesc,
				FillHeight:  true,
				Columns: []Column[rec]{
					{
						ID:    "seq",
						Title: "Sequence",
						Grow:  true,
						Less: func(a, b rec) bool {
							sortComparisons++
							return a.Seq < b.Seq
						},
						RenderCell: func(r rec) {
							ui.Text(r.ID)
						},
					},
				},
			})
		})
	}, 640, 520)
	defer tester.Close()

	// 1. Verify O(visible) virtualization: row-00001 is mounted, row-09999 is NOT mounted!
	if !tester.HasExactText("row-00001") {
		t.Fatal("expected top row-00001 mounted")
	}
	if tester.HasExactText("row-09999") {
		t.Fatal("expected 10,000-row unpaginated table virtualized via ui.List (row-09999 must not be mounted)")
	}

	// 2. Clicking rows to change SelectedKey must NOT re-execute SortRows comparator!
	compsBefore := sortComparisons
	if compsBefore == 0 {
		t.Fatal("expected initial sort comparisons > 0")
	}
	if err := tester.Click("row-00002"); err != nil {
		t.Fatalf("click row-00002 failed: %v", err)
	}
	if selKey.Peek() != "row-00002" {
		t.Fatalf("expected SelectedKey=row-00002, got %q", selKey.Peek())
	}
	if err := tester.Click("row-00003"); err != nil {
		t.Fatalf("click row-00003 failed: %v", err)
	}
	if selKey.Peek() != "row-00003" {
		t.Fatalf("expected SelectedKey=row-00003, got %q", selKey.Peek())
	}
	if sortComparisons != compsBefore {
		t.Fatalf("expected clicking rows NOT to re-sort 10,000 rows (before=%d after=%d)", compsBefore, sortComparisons)
	}
}
