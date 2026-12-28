// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package input

import (
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestSwitchHorizontalKnobTravelAndPasswordFillWidth(t *testing.T) {
	swSig := ui.NewSignal(false)
	pwSig := ui.NewSignal("secret-123")

	tester := ui.NewTester(func() {
		ui.Column().Style(s.Width(320), s.Padding(12), s.Gap(12), s.Background(s.Hex("#1e1e2e"))).Children(func() {
			Switch(swSig, "Enable Proxy", nil)
			Password(pwSig, PasswordOptions{Label: "API Secret"})
		})
	}, 360, 180)
	defer tester.Close()

	// 1. Verify Password input stretches to fill the 320px column width (minus 24px padding = 296px).
	pwRect, ok := tester.Find("Show / Hide Password")
	if !ok {
		t.Fatal("failed to locate Password toggle button")
	}
	if pwRect.X < 260 {
		t.Fatalf("expected Password input row to fill column width (eye toggle near right edge >= 260px), got X=%.1f", pwRect.X)
	}

	// Clicking KeepFocus eye button must NOT drop focus from the password input.
	if err := tester.Focus("API Secret"); err != nil {
		t.Fatalf("focus password failed: %v", err)
	}
	if !tester.Focused("API Secret") {
		t.Fatal("expected API Secret input focused")
	}
	if err := tester.Click("Show / Hide Password"); err != nil {
		t.Fatalf("click eye toggle failed: %v", err)
	}
	if !tester.Focused("API Secret") {
		t.Fatal("expected KeepFocus eye button to preserve Password input focus")
	}

	// 2. Measure the actual rendered white knob centroid X inside the 36x20 Switch track!
	swRect, ok := tester.Find("Enable Proxy")
	if !ok {
		t.Fatal("failed to locate Switch")
	}
	measureWhiteCentroidX := func() float64 {
		img := tester.Image()
		var sumX float64
		var count int
		x0 := int(swRect.X)
		x1 := int(swRect.X + 36)
		y0 := int(swRect.Y)
		y1 := int(swRect.Y + swRect.H)
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				px := img.RGBAAt(x, y)
				if px.R > 235 && px.G > 235 && px.B > 235 {
					sumX += float64(x - x0)
					count++
				}
			}
		}
		if count == 0 {
			t.Fatal("expected rendered white switch knob pixels")
		}
		return sumX / float64(count)
	}

	offX := measureWhiteCentroidX()
	if offX > 13.0 {
		t.Fatalf("expected OFF switch knob on left side (< 13px), got centroid %.2fpx", offX)
	}

	// Click switch -> advance 200ms -> knob must glide horizontally to right side (> 22px)!
	if err := tester.Click("Enable Proxy"); err != nil {
		t.Fatalf("click switch failed: %v", err)
	}
	tester.Advance(200 * time.Millisecond)
	if !swSig.Peek() {
		t.Fatal("expected switch signal true after click")
	}
	onX := measureWhiteCentroidX()
	if onX < 22.0 || onX-offX < 12.0 {
		t.Fatalf("expected ON switch knob to slide right (> 22px, travel >= 12px), got off=%.2f on=%.2f", offX, onX)
	}

	// Toggle back via Space keyboard press!
	tester.Key(0, ui.KeySpace)
	tester.Advance(200 * time.Millisecond)
	if swSig.Peek() {
		t.Fatal("expected Space key to toggle switch back off")
	}
	backX := measureWhiteCentroidX()
	if backX > 13.0 {
		t.Fatalf("expected knob back on left (< 13px) after Space toggle, got %.2fpx", backX)
	}
}
