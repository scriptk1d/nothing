// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package kanban

import "testing"

func TestHCIReorderAndUndoRedo(t *testing.T) {
	board := NewBoardState(
		[]ColumnSpec{{ID: "todo", Title: "Todo"}, {ID: "done", Title: "Done"}},
		[]CardItem{
			{ID: "c1", ColumnID: "todo", Title: "First"},
			{ID: "c2", ColumnID: "todo", Title: "Second"},
		},
	)
	if !board.ReorderCard("c2", -1) {
		t.Fatalf("expected ReorderCard up to succeed")
	}
	todo := board.CardsInColumn("todo", "")
	if len(todo) != 2 || todo[0].ID != "c2" {
		t.Fatalf("expected c2 first after reorder, got %+v", todo)
	}
	if !board.Undo() {
		t.Fatalf("expected Undo to succeed")
	}
	todo = board.CardsInColumn("todo", "")
	if len(todo) != 2 || todo[0].ID != "c1" {
		t.Fatalf("expected c1 first after Undo, got %+v", todo)
	}
	if !board.Redo() {
		t.Fatalf("expected Redo to succeed")
	}
	todo = board.CardsInColumn("todo", "")
	if len(todo) != 2 || todo[0].ID != "c2" {
		t.Fatalf("expected c2 first after Redo, got %+v", todo)
	}
}
