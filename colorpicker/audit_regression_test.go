// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package colorpicker

import (
	"runtime"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestColorPickerPreservesMidTyping3DigitPrefixAndWatchesExternalSignal(t *testing.T) {
	hexSig := ui.NewSignal("#000000")

	tester := ui.NewTester(func() {
		Render(hexSig, Options{})
	}, 320, 320)
	defer tester.Close()

	selectAllMod := ui.Ctrl
	if runtime.GOOS == "darwin" {
		selectAllMod = ui.Super
	}

	// 1. External signal mutation updates picker display reactively.
	hexSig.Set("#10b981")
	tester.Frame()
	if !tester.HasText("16,185,129") {
		t.Fatal("expected external hexSig.Set('#10b981') to update RGB readout to 16,185,129")
	}

	// 2. Typing a 6-digit hex code character-by-character (# -> 3 -> b -> 8 -> 2 -> f -> 6)
	// must NOT prematurely expand '#3b8' into '#33bb88' mid-typing!
	if err := tester.Focus("colorpicker-hex"); err != nil {
		t.Fatalf("focus hex input failed: %v", err)
	}
	tester.Key(selectAllMod, ui.KeyA)
	tester.Type("#3b82f6")
	if got := hexSig.Peek(); got != "#3b82f6" {
		t.Fatalf("expected typing '#3b82f6' not hijacked at 3rd hex digit '#3b8', got %q", got)
	}

	// 3. Typing a 3-digit shorthand '#f0a' and pressing Enter normalizes cleanly to '#ff00aa'!
	tester.Key(selectAllMod, ui.KeyA)
	tester.Type("#f0a")
	tester.Key(0, ui.KeyEnter)
	if got := hexSig.Peek(); got != "#ff00aa" {
		t.Fatalf("expected Enter on '#f0a' to normalize to '#ff00aa', got %q", got)
	}
}
