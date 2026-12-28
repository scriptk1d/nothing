// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package inspector

import (
	"fmt"
	"strings"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestInspectorDiffViewerAndJSONTreeVirtualizationAndFillHeight(t *testing.T) {
	var oldSB, newSB, jsonSB strings.Builder
	jsonSB.WriteString(`{"entries":[`)
	for i := 0; i < 1200; i++ {
		fmt.Fprintf(&oldSB, "key_%04d = %d\n", i, i)
		fmt.Fprintf(&newSB, "key_%04d = %d\n", i, i+1)
		if i > 0 {
			jsonSB.WriteByte(',')
		}
		fmt.Fprintf(&jsonSB, `{"id":"item-%04d","ok":true}`, i)
	}
	jsonSB.WriteString(`]}`)

	tester := ui.NewTester(func() {
		ui.Row().Style(s.Width(s.Fill), s.Height(s.Fill), s.Gap(8)).Children(func() {
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill)).Children(func() {
				DiffViewer(oldSB.String(), newSB.String(), DiffOptions{
					Title:      "large.toml",
					FillHeight: true,
				})
			})
			ui.Column().Style(s.Grow(1), s.Basis(0), s.Height(s.Fill)).Children(func() {
				JSONTree(jsonSB.String(), JSONTreeOptions{
					Title:      "large.json",
					FillHeight: true,
				})
			})
		})
	}, 960, 560)
	defer tester.Close()

	// Both viewers stretch well past the old hardcoded 230px MaxHeight while keeping row 1199 virtualized off-screen!
	if tester.HasText("key_1199") {
		t.Fatal("expected 2,400-line DiffViewer virtualized via ui.List (key_1199 must not be mounted at top)")
	}
	if tester.HasText("item-1199") {
		t.Fatal("expected 1,200-item JSONTree virtualized via ui.List (item-1199 must not be mounted at top)")
	}
	// Verify JSONTree rows past 230px vertical offset ARE visible in the 560px container (FillHeight working).
	jRect, ok := tester.Find("Toggle $.entries[14]")
	if !ok || jRect.Y < 260 {
		t.Fatalf("expected FillHeight JSONTree to render rows below 230px cap (found=%v Y=%.1f)", ok, jRect.Y)
	}
}
