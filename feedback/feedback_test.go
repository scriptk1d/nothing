// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package feedback

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestFeedbackPrimitivesRenderHeadlessly(t *testing.T) {
	img := ui.Render(func() {
		Alert("Ready", "Zero sibling dependencies", ToneSuccess, func() {})
		Progress(64, ToneAccent, "Pipeline")
		Skeleton(120, 14, 4)
		EmptyState(nil, "Empty", "Nothing to display", nil)
	}, 360, 240, 1.0)
	if img == nil || img.Bounds().Dx() != 360 {
		t.Fatal("ui.Render failed")
	}
}
