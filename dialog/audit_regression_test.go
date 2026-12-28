// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package dialog

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestDialogEscapeKeyDismissesModal(t *testing.T) {
	open := ui.NewSignal(true)

	tester := ui.NewTester(func() {
		Render(Config{
			Open:  open,
			Title: "Confirm Operation",
			Body: func() {
				ui.Text("Press Escape to close")
			},
		})
	}, 640, 420)
	defer tester.Close()

	if !tester.HasText("Confirm Operation") {
		t.Fatal("expected dialog mounted initially")
	}

	tester.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("expected KeyEscape to set cfg.Open = false")
	}
}
