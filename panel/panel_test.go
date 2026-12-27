// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package panel

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestAccordionToggleAndHeadlessRender(t *testing.T) {
	open := NewOpenKeys("s1")
	ToggleAccordionKey(open, "s2", false)
	if !open.Peek()["s1"] || !open.Peek()["s2"] {
		t.Fatal("expected multi-expand to keep both s1 and s2 open")
	}

	// Single-expand collapses siblings
	ToggleAccordionKey(open, "s3", true)
	if open.Peek()["s1"] || open.Peek()["s2"] || !open.Peek()["s3"] {
		t.Fatalf("expected single-expand to leave only s3 open, got %+v", open.Peek())
	}

	drawerOpen := ui.NewSignal(true)
	stepSig := ui.NewSignal(1)

	img := ui.Render(func() {
		ui.Box().Children(func() {
			Stepper([]StepItem{
				{Title: "Validate", Subtitle: "Schema"},
				{Title: "Deploy", Subtitle: "Canary"},
				{Title: "Verify", Subtitle: "Health"},
			}, stepSig, StepperOptions{Clickable: true})

			Accordion([]AccordionItem{
				{ID: "s1", Title: "Runtime Limits", Badge: "DEFAULT", Body: func() { ui.Text("Max 64 workers") }},
				{ID: "s3", Title: "TLS Policy", Subtitle: "Strict mTLS", Body: func() { ui.Text("TLS 1.3 required") }},
			}, open, AccordionOptions{})

			Timeline([]TimelineEvent{
				{Title: "Release tagged", Timestamp: "10:12:04", Detail: "v0.3.0 published", Tone: ToneSuccess},
				{Title: "Canary traffic shifted", Timestamp: "10:14:20", Detail: "25% weight", Tone: ToneAccent},
			})

			Drawer(DrawerConfig{
				Open:     drawerOpen,
				Side:     DrawerRight,
				Title:    "Inspector Drawer",
				Subtitle: "Slide-over panel",
				Body:     func() { ui.Text("Drawer body content") },
			})
		})
	}, 520, 460, 1.0)
	if img == nil || img.Bounds().Dx() != 520 {
		t.Fatal("panel headless render failed")
	}
}
