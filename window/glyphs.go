// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package window

import "github.com/egoist/mygo/ui"

// Self-contained 16x16 window chrome vector glyphs so package window has zero
// sibling dependencies on any other nothing/* subpackage.
var (
	svgWinMinimize = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M3 7.5h10v1.2H3z"/></svg>`))
	svgWinMaximize = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M3 3h10v10H3zm1.2 1.2v7.6h7.6V4.2z"/></svg>`))
	svgWinRestore = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M5 2.5h8.5V11H11v2.5H2.5V5H5zm1.2 1.2V5H11v4.8h1.3V3.7zM3.7 6.2v6.1h6.1V6.2z"/></svg>`))
	svgClose = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M4.28 3.22a.75.75 0 0 0-1.06 1.06L6.94 8l-3.72 3.72a.75.75 0 1 0 1.06 1.06L8 9.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L9.06 8l3.72-3.72a.75.75 0 0 0-1.06-1.06L8 6.94z"/></svg>`))
	svgChevronUp = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4 10l4-4 4 4"/></svg>`))
	svgPin = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M9.82 1.72a.75.75 0 0 1 1.06 0l3.4 3.4a.75.75 0 0 1-.23 1.2l-2.3.92-.82 2.46a.75.75 0 0 1-1.24.29L7.63 7.93 3.59 11.97l-.56 1.5-1-1 1.5-.56 4.04-4.04-2.06-2.06a.75.75 0 0 1 .29-1.24l2.46-.82.92-2.3a.75.75 0 0 1 .64-.48z"/></svg>`))
	svgPlus = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M7.25 2.5h1.5v4.75h4.75v1.5H8.75v4.75h-1.5V8.75H2.5v-1.5h4.75z"/></svg>`))
	svgPopOut = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M9.5 2H14v4.5h-1.5V4.56L7.78 9.28 6.72 8.22l4.72-4.72H9.5zM3.5 3.5h4V5h-4v7.5H11v-4h1.5v4A1.5 1.5 0 0 1 11 14H3.5A1.5 1.5 0 0 1 2 12.5V5a1.5 1.5 0 0 1 1.5-1.5z"/></svg>`))
	svgDockIn = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M13.28 2.72a.75.75 0 0 1 0 1.06L9.56 7.5H12V9H7V4h1.5v2.44l3.72-3.72a.75.75 0 0 1 1.06 0zM3.5 3.5h2.5V5H3.5v7.5H11V10h1.5v2.5A1.5 1.5 0 0 1 11 14H3.5A1.5 1.5 0 0 1 2 12.5V5a1.5 1.5 0 0 1 1.5-1.5z"/></svg>`))
	svgSnapGrid = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M2 2.75A.75.75 0 0 1 2.75 2h4.5v5.25H2zm0 6.5h5.25V14h-4.5A.75.75 0 0 1 2 13.25zM8.75 2h4.5a.75.75 0 0 1 .75.75v4.5H8.75zm0 7.25H14v4a.75.75 0 0 1-.75.75h-4.5z"/></svg>`))
)
