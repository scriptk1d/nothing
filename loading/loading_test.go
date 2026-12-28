// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package loading

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestAll12VariantsRenderAndAnimateAcrossFrames(t *testing.T) {
	specs := All()
	if len(specs) != 12 {
		t.Fatalf("expected 12 loading variants in All(), got %d", len(specs))
	}

	for _, sp := range specs {
		t.Run(string(sp.Variant), func(t *testing.T) {
			paused := ui.NewSignal(false)
			tester := ui.NewTester(func() {
				ui.Box().Style(
					s.Width(96),
					s.Height(64),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Background(s.Hex("#111827")),
				).Children(func() {
					sp.New(Options{
						Size:   32,
						Color:  s.Hex("#38bdf8"),
						Label:  "Loader " + sp.Name,
						Paused: paused.Get,
					})
				})
			}, 96, 64)
			defer tester.Close()

			img0 := cloneBytes(tester.Image().Pix)
			if isUniform(img0) {
				t.Fatalf("variant %s rendered uniform blank frame at t=0", sp.Variant)
			}

			// Advance past one spoke step (>80ms) so stepped & continuous variants all move.
			tester.Advance(140 * time.Millisecond)
			img1 := cloneBytes(tester.Image().Pix)
			if bytes.Equal(img0, img1) {
				t.Fatalf("variant %s did not animate pixels after advancing 140ms", sp.Variant)
			}

			// Pause animation and verify pixels freeze across subsequent time advances.
			paused.Set(true)
			tester.Frame()
			imgPaused := cloneBytes(tester.Image().Pix)
			tester.Advance(220 * time.Millisecond)
			imgStillPaused := cloneBytes(tester.Image().Pix)
			if !bytes.Equal(imgPaused, imgStillPaused) {
				t.Fatalf("variant %s continued moving while Paused returned true", sp.Variant)
			}

			// Resume animation and verify motion continues smoothly.
			paused.Set(false)
			tester.Frame()
			tester.Advance(140 * time.Millisecond)
			imgResumed := cloneBytes(tester.Image().Pix)
			if bytes.Equal(imgStillPaused, imgResumed) {
				t.Fatalf("variant %s did not resume motion after unpausing", sp.Variant)
			}
		})
	}
}

func TestBarSkeletonInlineAndOverlayInteractions(t *testing.T) {
	overlayOpen := ui.NewSignal(true)
	underClicks := 0
	cancelled := false

	tester := ui.NewTester(func() {
		ui.Column().Style(
			s.Width(420),
			s.Height(420),
			s.Padding(12),
			s.Gap(10),
			s.Background(s.Hex("#0f172a")),
		).Children(func() {
			Inline("Syncing workspace...", Options{Tone: ToneAccent})
			Bar(BarOptions{Indeterminate: true, Label: "Indexing packages"})
			Bar(BarOptions{Percent: 68, Shimmer: true, ShowValue: true, Label: "Compiling shaders", Tone: ToneSuccess})
			SkeletonCard(2)

			ui.Box().Style(
				s.Width(s.Fill),
				s.Height(150),
				s.Position(s.Relative),
				s.Align(s.Center),
				s.Justify(s.Center),
			).Children(func() {
				ui.Button("Underlying Action").OnClick(func() {
					underClicks++
				})
				Overlay(overlayOpen.Get, "Fetching telemetry...", OverlayOptions{
					Variant:     VariantConic,
					Subtitle:    "Streaming live spans",
					CancelLabel: "Abort",
					OnCancel: func() {
						cancelled = true
						overlayOpen.Set(false)
					},
				})
			})
		})
	}, 420, 420)
	defer tester.Close()

	if !tester.HasText("68%") || !tester.HasText("Fetching telemetry...") {
		t.Fatal("expected determinate bar percentage and overlay title to render")
	}

	// Verify animated bars & skeleton shimmer advance pixels across frames.
	pix0 := cloneBytes(tester.Image().Pix)
	tester.Advance(180 * time.Millisecond)
	pix1 := cloneBytes(tester.Image().Pix)
	if bytes.Equal(pix0, pix1) {
		t.Fatal("expected composite loading bars, skeleton shimmer, and overlay spinner to animate")
	}

	// While overlay is active, clicking the center of the relative container hits the overlay, not Underlying Action.
	btnRect, ok := tester.Find("Underlying Action")
	if ok {
		tester.ClickAt(ui.Point{X: btnRect.X + 4, Y: btnRect.Y + 4})
	}
	if underClicks != 0 {
		t.Fatalf("expected active Overlay to block underlying button clicks, got %d", underClicks)
	}

	// Click Abort on the overlay -> cancels and unmounts the scrim.
	if err := tester.Click("Abort"); err != nil {
		t.Fatalf("click Abort on overlay: %v", err)
	}
	if !cancelled || overlayOpen.Peek() {
		t.Fatal("expected clicking Abort to trigger OnCancel and close overlay")
	}

	// Now the underlying button is clickable again!
	if err := tester.Click("Underlying Action"); err != nil {
		t.Fatalf("click Underlying Action after overlay closed: %v", err)
	}
	if underClicks != 1 {
		t.Fatalf("expected underlying button click to succeed once overlay closed, got %d", underClicks)
	}
}

func cloneBytes(b []byte) []byte {
	out := make([]byte, len(b))
	copy(out, b)
	return out
}

func isUniform(pix []byte) bool {
	if len(pix) < 4 {
		return true
	}
	r, g, b, a := pix[0], pix[1], pix[2], pix[3]
	for i := 4; i+3 < len(pix); i += 4 {
		if pix[i] != r || pix[i+1] != g || pix[i+2] != b || pix[i+3] != a {
			return false
		}
	}
	return true
}
