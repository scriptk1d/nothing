// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import "testing"

func TestHCIFloatingKeyboardGeometryControls(t *testing.T) {
	mgr := NewManager()
	sw := mgr.Open(SubWindowSpec{ID: "w1", Title: "Inspector", X: 20, Y: 30, Width: 300, Height: 200, MinWidth: 180, MinHeight: 120})
	if !mgr.MoveBy(sw.ID, 15, 25) {
		t.Fatalf("expected MoveBy to succeed")
	}
	if sw.X.Peek() != 35 || sw.Y.Peek() != 55 {
		t.Fatalf("unexpected position after MoveBy: (%v,%v)", sw.X.Peek(), sw.Y.Peek())
	}
	if !mgr.ResizeBy(sw.ID, -200, 40) {
		t.Fatalf("expected ResizeBy to succeed")
	}
	if sw.Width.Peek() != 180 || sw.Height.Peek() != 240 {
		t.Fatalf("expected width clamped to MinWidth=180 and height=240, got (%v,%v)", sw.Width.Peek(), sw.Height.Peek())
	}
	if !mgr.SetRect(sw.ID, 10, 12, 420, 310) {
		t.Fatalf("expected SetRect to succeed")
	}
	if sw.X.Peek() != 10 || sw.Y.Peek() != 12 || sw.Width.Peek() != 420 || sw.Height.Peek() != 310 {
		t.Fatalf("unexpected rect after SetRect")
	}
}
