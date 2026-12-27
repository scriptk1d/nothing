// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package nothing

import "testing"

func TestFacadeConstructors(t *testing.T) {
	tm := NewThemeManager("Tokyo Night")
	if tm == nil || tm.UITheme.Peek() == nil {
		t.Fatalf("NewThemeManager returned nil theme")
	}

	zc := NewZoomController(125)
	if zc == nil || zc.Percent.Peek() != 125 {
		t.Fatalf("NewZoomController failed")
	}

	st := NewSplitTree("main")
	if st == nil || len(st.LeafIDs()) != 1 {
		t.Fatalf("NewSplitTree failed")
	}

	ts := NewTopologyState()
	if ts == nil || ts.ZoomPercent.Peek() != 100 {
		t.Fatalf("NewTopologyState failed")
	}
}
