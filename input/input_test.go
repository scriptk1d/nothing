// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package input

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInputPrimitivesRenderHeadlessly(t *testing.T) {
	q := ui.NewSignal("filter")
	pw := ui.NewSignal("secret")
	sw := ui.NewSignal(true)
	cb := ui.NewSignal(false)
	seg := ui.NewSignal("a")

	img := ui.Render(func() {
		Field("Search", "Press Esc to clear", "", func() {
			Search(q, SearchOptions{})
		})
		Password(pw, PasswordOptions{Placeholder: "Token"})
		Switch(sw, "Enabled", nil)
		Checkbox(cb, "Notify", nil)
		Segmented([]SegmentOption{{Key: "a", Label: "A"}, {Key: "b", Label: "B"}}, seg, nil)
	}, 360, 240, 1.0)
	if img == nil || img.Bounds().Dx() != 360 {
		t.Fatal("ui.Render failed")
	}
}
