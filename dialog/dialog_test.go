// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package dialog

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDialogBackdropAndRender(t *testing.T) {
	col := BackdropColor()
	if !col.IsSet() {
		t.Fatal("expected non-empty BackdropColor")
	}
	open := ui.NewSignal(true)
	img := ui.Render(func() {
		Render(Config{
			Open:     open,
			Title:    "Confirm Action",
			Subtitle: "Atomic dialog test",
			Body:     func() { ui.Text("Body") },
		})
	}, 520, 320, 1.0)
	if img == nil || img.Bounds().Dx() != 520 {
		t.Fatal("ui.Render failed")
	}
}
