// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package table

import (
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
