// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package button

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestButtonVariantsAndSizes(t *testing.T) {
	if VariantPrimary == VariantSecondary || SizeMD == SizeSM || SizeSM == SizeXS {
		t.Fatal("expected distinct button variants and size tiers")
	}
	opts := Options{
		Label:    "Deploy",
		Variant:  VariantPrimary,
		Size:     SizeMD,
		Disabled: false,
	}
	if opts.Label != "Deploy" {
		t.Fatalf("unexpected label %q", opts.Label)
	}
}

func TestButtonLoadingSpinnerAnimatesAndBlocksClicks(t *testing.T) {
	busy := ui.NewSignal(true)
	clicks := 0

	tester := ui.NewTester(func() {
		ui.Box().Style(s.Padding(16), s.Background(s.Hex("#0f172a"))).Children(func() {
			ui.Dynamic(func() {
				Render(Options{
					Label:        "Deploy Release",
					LoadingLabel: "Deploying...",
					Variant:      VariantPrimary,
					Size:         SizeMD,
					Loading:      busy.Get(),
					OnClick: func() {
						clicks++
					},
				})
			})
		})
	}, 220, 80)
	defer tester.Close()

	if !tester.HasText("Deploying...") {
		t.Fatal("expected LoadingLabel 'Deploying...' while button is loading")
	}

	pix0 := append([]byte(nil), tester.Image().Pix...)
	tester.Advance(130 * time.Millisecond)
	pix1 := append([]byte(nil), tester.Image().Pix...)
	if bytes.Equal(pix0, pix1) {
		t.Fatal("expected inline button loading spinner to animate across frames")
	}

	if r, ok := tester.Find("Deploying..."); ok {
		tester.ClickAt(ui.Point{X: r.X + r.W*0.5, Y: r.Y + r.H*0.5})
	}
	if clicks != 0 {
		t.Fatalf("expected loading button to suppress clicks, got %d", clicks)
	}

	busy.Set(false)
	tester.Frame()
	if err := tester.Click("Deploy Release"); err != nil {
		t.Fatalf("click Deploy Release once ready: %v", err)
	}
	if clicks != 1 {
		t.Fatalf("expected 1 click once loading completed, got %d", clicks)
	}
}
