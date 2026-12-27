// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package card

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestCardPackageCompilesHeadlessly(t *testing.T) {
	img := ui.Render(func() {
		Card(func() {
			Header(nil, "Overview", "Metrics", nil)
			Divider("KPI")
		})
	}, 320, 180, 1.0)
	if img == nil || img.Bounds().Dx() != 320 {
		t.Fatal("ui.Render failed")
	}
}
