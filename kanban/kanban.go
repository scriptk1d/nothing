// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package kanban provides an atomic, zero-sibling-dependency interactive drag-and-drop
// Kanban task board with WIP limits, priority stripes, tag filtering, and inline card
// creation for MyGo applications.
package kanban

import (
	"fmt"
	"strings"
	"sync/atomic"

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

// Priority classifies urgency on a Kanban CardItem.
type Priority string

const (
	PriorityLow      Priority = "low"
	PriorityMedium   Priority = "medium"
	PriorityHigh     Priority = "high"
	PriorityCritical Priority = "critical"
)

// PriorityColor returns the semantic accent color for p.
func PriorityColor(p Priority) s.Color {
	switch p {
	case PriorityCritical:
		return s.Hex("#f87171")
	case PriorityHigh:
		return s.Hex("#fbbf24")
	case PriorityMedium:
		return s.Hex("#38bdf8")
	default:
		return s.Hex("#94a3b8")
	}
}

// NextPriority cycles Low -> Medium -> High -> Critical -> Low.
func NextPriority(p Priority) Priority {
	switch p {
	case PriorityLow:
		return PriorityMedium
	case PriorityMedium:
		return PriorityHigh
	case PriorityHigh:
		return PriorityCritical
	default:
		return PriorityLow
	}
}

// ColumnSpec defines one vertical lane in a Kanban Board.
type ColumnSpec struct {
	ID       string
	Title    string
	Accent   s.Color
	WIPLimit int // 0 means unlimited
}

// CardItem represents one movable work item on the Kanban Board.
type CardItem struct {
	ID          string
	ColumnID    string
	Title       string
	Description string
	Tag         string
	Assignee    string
	Priority    Priority
}

var cardSeq atomic.Uint64

var (
	svgPlus = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M7.25 2.5h1.5v4.75h4.75v1.5H8.75v4.75h-1.5V8.75H2.5v-1.5h4.75z"/></svg>`))
	svgClose = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M4.28 3.22a.75.75 0 0 0-1.06 1.06L6.94 8l-3.72 3.72a.75.75 0 1 0 1.06 1.06L8 9.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L9.06 8l3.72-3.72a.75.75 0 0 0-1.06-1.06L8 6.94z"/></svg>`))
)

// BoardState manages reactive Kanban columns, cards, search filter, and drag hover state.
type BoardState struct {
	Columns           []ColumnSpec
	Cards             *ui.Signal[[]CardItem]
	Filter            *ui.Signal[string]
	HoverColumnID     *ui.Signal[string]
	HoverBeforeCardID *ui.Signal[string]

	undoStack [][]CardItem
	redoStack [][]CardItem
}

// NewBoardState initializes a reactive Kanban board state.
func NewBoardState(cols []ColumnSpec, initialCards []CardItem) *BoardState {
	cpCols := make([]ColumnSpec, len(cols))
	copy(cpCols, cols)
	cpCards := make([]CardItem, len(initialCards))
	copy(cpCards, initialCards)
	return &BoardState{
		Columns:           cpCols,
		Cards:             ui.NewSignalFunc(cpCards, nil),
		Filter:            ui.NewSignal(""),
		HoverColumnID:     ui.NewSignal(""),
		HoverBeforeCardID: ui.NewSignal(""),
	}
}

// CardsInColumn returns all cards belonging to colID that match the active text filter.
func (b *BoardState) CardsInColumn(colID, filter string) []CardItem {
	if b == nil {
		return nil
	}
	q := strings.ToLower(strings.TrimSpace(filter))
	var out []CardItem
	for _, c := range b.Cards.Peek() {
		if c.ColumnID != colID {
			continue
		}
		if q != "" && !strings.Contains(strings.ToLower(c.Title+" "+c.Description+" "+c.Tag+" "+c.Assignee), q) {
			continue
		}
		out = append(out, c)
	}
	return out
}

// MoveCard moves cardID to targetColID. If beforeCardID is non-empty and belongs to
// targetColID, cardID is inserted immediately before beforeCardID; otherwise at the end.
func (b *BoardState) MoveCard(cardID, targetColID, beforeCardID string) bool {
	if b == nil || cardID == "" || targetColID == "" || cardID == beforeCardID {
		return false
	}
	validCol := false
	for _, col := range b.Columns {
		if col.ID == targetColID {
			validCol = true
			break
		}
	}
	if !validCol {
		return false
	}

	cur := b.Cards.Peek()
	var moving *CardItem
	without := make([]CardItem, 0, len(cur))
	for _, c := range cur {
		if c.ID == cardID {
			cp := c
			cp.ColumnID = targetColID
			moving = &cp
		} else {
			without = append(without, c)
		}
	}
	if moving == nil {
		return false
	}

	out := make([]CardItem, 0, len(cur))
	inserted := false
	if beforeCardID != "" {
		for _, c := range without {
			if c.ID == beforeCardID && c.ColumnID == targetColID && !inserted {
				out = append(out, *moving)
				inserted = true
			}
			out = append(out, c)
		}
	}
	if !inserted {
		out = append(without, *moving)
	}
	b.pushUndo()
	b.Cards.Set(out)
	return true
}

func (b *BoardState) pushUndo() {
	if b == nil || b.Cards == nil {
		return
	}
	cur := b.Cards.Peek()
	snap := make([]CardItem, len(cur))
	copy(snap, cur)
	b.undoStack = append(b.undoStack, snap)
	if len(b.undoStack) > 40 {
		b.undoStack = b.undoStack[len(b.undoStack)-40:]
	}
	b.redoStack = nil
}

// CanUndo reports whether a board mutation can be undone (UI6-4).
func (b *BoardState) CanUndo() bool {
	return b != nil && len(b.undoStack) > 0
}

// CanRedo reports whether an undone board mutation can be reapplied.
func (b *BoardState) CanRedo() bool {
	return b != nil && len(b.redoStack) > 0
}

// Undo reverts the last card move, reorder, add, delete, or priority change in one step (UI6-4).
func (b *BoardState) Undo() bool {
	if !b.CanUndo() {
		return false
	}
	cur := b.Cards.Peek()
	curSnap := make([]CardItem, len(cur))
	copy(curSnap, cur)
	b.redoStack = append(b.redoStack, curSnap)
	prev := b.undoStack[len(b.undoStack)-1]
	b.undoStack = b.undoStack[:len(b.undoStack)-1]
	b.Cards.Set(prev)
	return true
}

// Redo reapplies the most recently undone board mutation.
func (b *BoardState) Redo() bool {
	if !b.CanRedo() {
		return false
	}
	cur := b.Cards.Peek()
	curSnap := make([]CardItem, len(cur))
	copy(curSnap, cur)
	b.undoStack = append(b.undoStack, curSnap)
	next := b.redoStack[len(b.redoStack)-1]
	b.redoStack = b.redoStack[:len(b.redoStack)-1]
	b.Cards.Set(next)
	return true
}

// ReorderCard moves cardID up (delta < 0) or down (delta > 0) within its current column (UI6-1).
func (b *BoardState) ReorderCard(cardID string, delta int) bool {
	if b == nil || cardID == "" || delta == 0 {
		return false
	}
	cur := b.Cards.Peek()
	colID := ""
	var colIndices []int
	posInCol := -1
	for _, c := range cur {
		if c.ID == cardID {
			colID = c.ColumnID
			break
		}
	}
	if colID == "" {
		return false
	}
	for i, c := range cur {
		if c.ColumnID == colID {
			if c.ID == cardID {
				posInCol = len(colIndices)
			}
			colIndices = append(colIndices, i)
		}
	}
	targetPos := posInCol + delta
	if posInCol < 0 || targetPos < 0 || targetPos >= len(colIndices) {
		return false
	}
	b.pushUndo()
	next := make([]CardItem, len(cur))
	copy(next, cur)
	iA, iB := colIndices[posInCol], colIndices[targetPos]
	next[iA], next[iB] = next[iB], next[iA]
	b.Cards.Set(next)
	return true
}

// AddCard appends a new CardItem to colID and returns its generated ID.
func (b *BoardState) AddCard(item CardItem) string {
	if b == nil || item.ColumnID == "" || strings.TrimSpace(item.Title) == "" {
		return ""
	}
	if item.ID == "" {
		item.ID = fmt.Sprintf("kb-%d", cardSeq.Add(1))
	}
	if item.Priority == "" {
		item.Priority = PriorityMedium
	}
	cur := b.Cards.Peek()
	next := make([]CardItem, len(cur)+1)
	copy(next, cur)
	b.pushUndo()
	next[len(cur)] = item
	b.Cards.Set(next)
	return item.ID
}

// DeleteCard removes cardID from the board.
func (b *BoardState) DeleteCard(cardID string) bool {
	if b == nil || cardID == "" {
		return false
	}
	cur := b.Cards.Peek()
	next := make([]CardItem, 0, len(cur))
	removed := false
	for _, c := range cur {
		if c.ID == cardID {
			removed = true
		} else {
			next = append(next, c)
		}
	}
	if removed {
		b.pushUndo()
		b.Cards.Set(next)
	}
	return removed
}

// CycleCardPriority advances the priority of cardID to the next level.
func (b *BoardState) CycleCardPriority(cardID string) {
	if b == nil || cardID == "" {
		return
	}
	cur := b.Cards.Peek()
	next := make([]CardItem, len(cur))
	copy(next, cur)
	for i := range next {
		if next[i].ID == cardID {
			b.pushUndo()
			next[i].Priority = NextPriority(next[i].Priority)
			b.Cards.Set(next)
			return
		}
	}
}

type draggedCardPayload struct {
	CardID string
}

// Options customizes Kanban Board callbacks.
type Options struct {
	AllowAdd    bool
	OnCardMove  func(cardID, toColumnID string)
	OnCardClick func(card CardItem)
}

// Render mounts a multi-column drag-and-drop Kanban board filling its parent container.
func Render(state *BoardState, opts Options) ui.Element {
	if state == nil {
		return ui.Box()
	}

	addingCol := ui.NewSignal("")
	draftTitle := ui.NewSignal("")

	return ui.Row().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Gap(12),
		s.Align(s.Stretch),
		s.Overflow(s.Scroll),
	).Children(func() {
		for colIdx, colSpec := range state.Columns {
			cIdx := colIdx
			col := colSpec
			accent := col.Accent
			if accent == (s.Color{}) {
				accent = s.Palette.Accent
			}

			lane := ui.Column().
				OnDragOver(func(_ draggedCardPayload, over bool) {
					if over {
						state.HoverColumnID.Set(col.ID)
					} else if state.HoverColumnID.Peek() == col.ID {
						state.HoverColumnID.Set("")
					}
				}).
				OnDrop(func(payload draggedCardPayload, _ ui.Point) {
					state.HoverColumnID.Set("")
					if state.MoveCard(payload.CardID, col.ID, "") && opts.OnCardMove != nil {
						opts.OnCardMove(payload.CardID, col.ID)
					}
				}).
				Style(
					s.Grow(1),
					s.Basis(0),
					s.MinWidth(220),
					s.Height(s.Fill),
					s.Padding(10),
					s.Gap(8),
					rad(8),
					s.Background(s.Palette.Surface),
					s.BorderWidth(1.5),
					s.Dynamic(func() s.Attr {
						if state.HoverColumnID.Get() == col.ID {
							return s.BorderColor(accent)
						}
						return s.BorderColor(s.Palette.Border)
					}),
				)

			lane.Children(func() {
				ui.Dynamic(func() {
					_ = state.Cards.Get()
					filter := state.Filter.Get()
					cards := state.CardsInColumn(col.ID, filter)
					overWIP := col.WIPLimit > 0 && len(cards) > col.WIPLimit

					// Column Header
					ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Shrink(0)).Children(func() {
						ui.Row().Style(s.Align(s.Center), s.Gap(7)).Children(func() {
							ui.Box().Style(s.Width(8), s.Height(8), rad(4), s.Background(accent))
							ui.Text(col.Title).Style(s.FontSize(12), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
							countTxt := fmt.Sprintf("%d", len(cards))
							if col.WIPLimit > 0 {
								countTxt = fmt.Sprintf("%d/%d", len(cards), col.WIPLimit)
							}
							pillCol := s.Palette.TextMuted
							pillBg := s.Palette.Background
							if overWIP {
								pillCol = s.Hex("#f87171")
								pillBg = s.Hex("#f87171").Alpha(0.16)
							}
							ui.Text(countTxt).Style(
								s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Semibold),
								s.TextColor(pillCol), s.Background(pillBg),
								s.Padding(1, 6), rad(10),
							)
						})

						if opts.AllowAdd {
							ui.ButtonBase().
								Label("Add card to "+col.Title).
								Tooltip("Add Card").
								OnClick(func() {
									if addingCol.Peek() == col.ID {
										addingCol.Set("")
									} else {
										draftTitle.Set("")
										addingCol.Set(col.ID)
									}
								}).
								Style(
									s.Width(22), s.Height(22), rad(4),
									s.Align(s.Center), s.Justify(s.Center),
									s.TextColor(s.Palette.TextMuted),
									s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
									s.Cursor(s.CursorPointer),
								).
								Children(func() {
									ui.Icon(svgPlus).Style(s.Width(11), s.Height(11))
								})
						}
					})

					// Inline new-card composer when active for this column
					if addingCol.Get() == col.ID {
						submitCard := func() {
							title := strings.TrimSpace(draftTitle.Peek())
							if title != "" {
								state.AddCard(CardItem{
									ColumnID: col.ID,
									Title:    title,
									Tag:      "Task",
									Priority: PriorityMedium,
								})
							}
							draftTitle.Set("")
							addingCol.Set("")
						}
						ui.Row().Style(
							s.Width(s.Fill), s.Height(28), s.Padding(0, 6), s.Gap(4),
							s.Align(s.Center), rad(5),
							s.Background(s.Palette.Background),
							s.BorderWidth(1), s.BorderColor(accent),
						).Children(func() {
							inp := ui.TextInputBase(draftTitle).
								Placeholder("Card title (Enter)...").
								OnSubmit(submitCard)
							inp.Style(
								s.Grow(1), s.MinWidth(0), s.FontSize(11),
								s.BorderWidth(0), s.Background(s.Transparent), s.Padding(0),
							)
							inp.FocusRing(false)
							ui.ButtonBase().
								Label("Cancel").
								OnClick(func() { addingCol.Set("") }).
								Style(s.Width(18), s.Height(18), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer)).
								Children(func() {
									ui.Icon(svgClose).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
								})
						})
					}

					// Scrollable Card Stack
					ui.Column().Style(
						s.Width(s.Fill),
						s.Grow(1),
						s.MinHeight(0),
						s.Gap(8),
						s.Overflow(s.Scroll),
					).Children(func() {
						for _, entry := range cards {
							cd := entry
							pCol := PriorityColor(cd.Priority)

							cardEl := ui.Column().
								Drag(draggedCardPayload{CardID: cd.ID}).
								OnDragMissed(func(_ ui.Point) {
									state.HoverColumnID.Set("")
									if state.HoverBeforeCardID != nil {
										state.HoverBeforeCardID.Set("")
									}
								}).
								OnDragOver(func(_ draggedCardPayload, over bool) {
									if state.HoverBeforeCardID != nil {
										if over {
											state.HoverBeforeCardID.Set(cd.ID)
										} else if state.HoverBeforeCardID.Peek() == cd.ID {
											state.HoverBeforeCardID.Set("")
										}
									}
								}).
								OnDrop(func(payload draggedCardPayload, _ ui.Point) {
									state.HoverColumnID.Set("")
									if state.HoverBeforeCardID != nil {
										state.HoverBeforeCardID.Set("")
									}
									if state.MoveCard(payload.CardID, col.ID, cd.ID) && opts.OnCardMove != nil {
										opts.OnCardMove(payload.CardID, col.ID)
									}
								}).
								OnClick(func() {
									if opts.OnCardClick != nil {
										opts.OnCardClick(cd)
									}
								}).
								ContextMenu(func(m *ui.Menu) {
									if cIdx > 0 {
										prevCol := state.Columns[cIdx-1]
										m.Item("Move to " + prevCol.Title).OnClick(func() {
											state.MoveCard(cd.ID, prevCol.ID, "")
											if opts.OnCardMove != nil {
												opts.OnCardMove(cd.ID, prevCol.ID)
											}
										})
									}
									if cIdx+1 < len(state.Columns) {
										nextCol := state.Columns[cIdx+1]
										m.Item("Move to " + nextCol.Title).OnClick(func() {
											state.MoveCard(cd.ID, nextCol.ID, "")
											if opts.OnCardMove != nil {
												opts.OnCardMove(cd.ID, nextCol.ID)
											}
										})
									}
									m.Item("Move Up").OnClick(func() { state.ReorderCard(cd.ID, -1) })
									m.Item("Move Down").OnClick(func() { state.ReorderCard(cd.ID, 1) })
									m.Item("Cycle Priority (" + string(cd.Priority) + ")").OnClick(func() {
										state.CycleCardPriority(cd.ID)
									})
									m.Separator()
									m.Item("Delete Card").OnClick(func() {
										state.DeleteCard(cd.ID)
									})
								}).
								Style(
									s.Width(s.Fill),
									s.Padding(9, 10),
									s.Gap(5),
									rad(6),
									s.Background(s.Palette.Background),
									s.BorderWidth(1, 1, 1, 3),
									s.BorderColor(pCol.Alpha(0.75)),
									s.Hover(s.Background(s.Palette.SurfaceHover)),
									s.Cursor(s.CursorGrab),
									s.Shrink(0),
								)

							cardEl.Children(func() {
								ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6)).Children(func() {
									if cd.Tag != "" {
										ui.Text(cd.Tag).Style(
											s.FontSize(9.5), s.FontWeight(s.Semibold),
											s.TextColor(accent),
											s.Background(accent.Alpha(0.14)),
											s.Padding(1, 5), rad(3),
										)
									}
									ui.Text(strings.ToUpper(string(cd.Priority))).Style(
										s.Font("monospace"), s.FontSize(9), s.FontWeight(s.Bold), s.TextColor(pCol),
									)
								})
								ui.Text(cd.Title).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
								if cd.Description != "" {
									ui.Text(cd.Description).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
								}
								if cd.Assignee != "" {
									ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center)).Children(func() {
										ui.Box().Style(
											s.Width(20), s.Height(20), rad(10),
											s.Align(s.Center), s.Justify(s.Center),
											s.Background(s.Palette.Surface),
											s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
										).Children(func() {
											ui.Text(cd.Assignee).Style(s.FontSize(9), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
										})
									})
								}
							})
						}
					})
				})
			})
		}
	})
}
