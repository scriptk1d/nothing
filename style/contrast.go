// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package style

import "math"

// RelativeLuminance computes WCAG 2.1 relative luminance in [0, 1] for an sRGB Color.
func RelativeLuminance(c Color) float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255.0
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// ContrastText returns a high-contrast foreground color for a solid background token or RGB color.
// When bg equals Palette.Accent, it delegates directly to Palette.AccentText so OKLab dark and light
// themes preserve native contrast; for explicit RGB colors, it selects dark slate or pure white by luminance.
func ContrastText(bg Color) Color {
	if bg == Palette.Accent {
		return Palette.AccentText
	}
	if RelativeLuminance(bg) > 0.42 {
		return Hex("#0f172a")
	}
	return Hex("#ffffff")
}
