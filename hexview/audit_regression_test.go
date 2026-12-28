// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package hexview

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestHexViewDragReleaseClearsSelectingAndDynamicViewportFill(t *testing.T) {
	payload := make([]byte, 512)
	for i := range payload {
		payload[i] = byte(i & 0xff)
	}
	st := NewState(payload)

	tester := ui.NewTester(func() {
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill)).Children(func() {
			Render(st, Options{ShowInspector: false})
		})
	}, 900, 620)
	defer tester.Close()

	b1, ok := tester.Find("hex-byte:1")
	if !ok {
		t.Fatal("failed to locate hex-byte:1")
	}
	b5, ok := tester.Find("hex-byte:5")
	if !ok {
		t.Fatal("failed to locate hex-byte:5")
	}
	b20, ok := tester.Find("hex-byte:20")
	if !ok {
		t.Fatal("failed to locate hex-byte:20")
	}

	// Verify dynamic viewport height renders far more than the old static 14 rows inside a 620px container!
	if _, okRow20 := tester.Find("hex-byte:320"); !okRow20 {
		t.Fatal("expected dynamic ui.List viewport in 620px container to materialize row 20 (offset 320)")
	}

	p1 := ui.Point{X: b1.X + b1.W*0.5, Y: b1.Y + b1.H*0.5}
	p5 := ui.Point{X: b5.X + b5.W*0.5, Y: b5.Y + b5.H*0.5}
	p20 := ui.Point{X: b20.X + b20.W*0.5, Y: b20.Y + b20.H*0.5}

	// Drag from byte 1 to byte 5 and release.
	tester.PressButton(p1, 0, 1)
	tester.MoveTo(p5)
	tester.ReleaseButton(p5, 0)

	if st.CursorOffset.Peek() != 1 || st.SelectEnd.Peek() != 5 {
		t.Fatalf("expected drag selection [1, 5], got [%d, %d]", st.CursorOffset.Peek(), st.SelectEnd.Peek())
	}

	// Move pointer across byte 20 AFTER release: selecting must be false so selection stays [1, 5]!
	tester.MoveTo(p20)
	if st.CursorOffset.Peek() != 1 || st.SelectEnd.Peek() != 5 {
		t.Fatalf("expected selection unchanged [1, 5] after hover post-release (stuck selecting bug!), got [%d, %d]",
			st.CursorOffset.Peek(), st.SelectEnd.Peek())
	}
}
