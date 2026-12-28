// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package hexview

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDecodeSearchOffsetAndInteractiveSelection(t *testing.T) {
	payload := SampleBinaryPayload()
	dec, ok := DecodeAt(payload, 8)
	if !ok || !dec.Has32 || dec.Uint32LE != 0x20261228 {
		t.Fatalf("unexpected decoded LE uint32 at offset 8: %+v", dec)
	}
	if off, ok := ParseOffset("0x0010"); !ok || off != 16 {
		t.Fatalf("expected ParseOffset(0x0010)=16, got %d (%v)", off, ok)
	}
	if hits := FindPattern(payload, "89 4e 54 48", true); len(hits) != 1 || hits[0] != 0 {
		t.Fatalf("expected hex magic pattern at offset 0, got %v", hits)
	}
	if hits := FindPattern(payload, "TLS1.3", false); len(hits) != 1 {
		t.Fatalf("expected ASCII pattern TLS1.3 match, got %v", hits)
	}

	st := NewState(payload)
	var selectedOff int = -1
	tester := ui.NewTester(func() {
		Render(st, Options{
			ShowInspector: true,
			VisibleRows:   14,
			OnSelectByte: func(offset int, _ byte) {
				selectedOff = offset
			},
		})
	}, 1100, 620)
	defer tester.Close()

	// Click byte cell at offset 12 via real hit-testing
	b12, ok := tester.Find("hex-byte:12")
	if !ok {
		t.Fatal("failed to locate hex-byte:12")
	}
	tester.ClickAt(ui.Point{X: b12.X + 8, Y: b12.Y + 8})
	if selectedOff != 12 || st.CursorOffset.Peek() != 12 {
		t.Fatalf("expected clicking hex-byte:12 to select offset 12, got %d", st.CursorOffset.Peek())
	}

	// Jump to offset 0x0020 via toolbar Go button
	st.OffsetInput.Set("0x0020")
	if err := tester.Click("hex-go-offset"); err != nil {
		t.Fatalf("click hex-go-offset: %v", err)
	}
	if st.CursorOffset.Peek() != 32 {
		t.Fatalf("expected CursorOffset=32 after 0x0020 jump, got %d", st.CursorOffset.Peek())
	}
}
