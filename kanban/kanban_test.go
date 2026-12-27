// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package kanban

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestBoardMoveAddDeleteFilterAndHeadlessRender(t *testing.T) {
	cols := []ColumnSpec{
		{ID: "todo", Title: "Backlog", Accent: s.Hex("#94a3b8")},
		{ID: "doing", Title: "In Progress", Accent: s.Hex("#3b82f6"), WIPLimit: 2},
		{ID: "done", Title: "Done", Accent: s.Hex("#34d399")},
	}
	st := NewBoardState(cols, []CardItem{
		{ID: "c1", ColumnID: "todo", Title: "Zero coupling audit", Tag: "CI", Priority: PriorityHigh, Assignee: "SK"},
		{ID: "c2", ColumnID: "doing", Title: "GPU DonutChart", Tag: "Chart", Priority: PriorityMedium, Assignee: "AL"},
	})

	if !st.MoveCard("c1", "doing", "c2") {
		t.Fatal("expected MoveCard to succeed")
	}
	doing := st.CardsInColumn("doing", "")
	if len(doing) != 2 || doing[0].ID != "c1" || doing[1].ID != "c2" {
		t.Fatalf("expected c1 inserted before c2 in doing, got %+v", doing)
	}

	newID := st.AddCard(CardItem{ColumnID: "todo", Title: "Write docs"})
	if newID == "" || len(st.CardsInColumn("todo", "docs")) != 1 {
		t.Fatal("expected AddCard and text filter to match")
	}

	st.CycleCardPriority("c2")
	if st.CardsInColumn("doing", "Donut")[0].Priority != PriorityHigh {
		t.Fatal("expected Medium -> High priority transition")
	}

	if !st.DeleteCard(newID) {
		t.Fatal("expected DeleteCard to remove added card")
	}

	img := ui.Render(func() {
		Render(st, Options{AllowAdd: true})
	}, 720, 360, 1.0)
	if img == nil || img.Bounds().Dx() != 720 {
		t.Fatal("kanban headless render failed")
	}
}
