// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package input

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestInputPrimitivesRenderHeadlessly(t *testing.T) {
	q := ui.NewSignal("filter")
	txt := ui.NewSignal("endpoint-01")
	pw := ui.NewSignal("secret")
	sel := ui.NewSignal("pro")
	sl := ui.NewSignal(64.0)
	step := ui.NewSignal(4)
	sw := ui.NewSignal(true)
	cb := ui.NewSignal(false)
	seg := ui.NewSignal("a")

	img := ui.Render(func() {
		Field("Search", "Press Esc to clear", "", func() {
			Search(q, SearchOptions{})
		})
		Text(txt, TextOptions{Placeholder: "Name", Clearable: true})
		Password(pw, PasswordOptions{Placeholder: "Token"})
		Select([]SelectOption{
			{Key: "free", Label: "Starter", Detail: "Up to 3 nodes"},
			{Key: "pro", Label: "Production", Detail: "Unlimited nodes"},
		}, sel, SelectOptions{})
		Slider(sl, 0, 100, 5, SliderOptions{Label: "Threshold"})
		NumberStepper(step, 1, 16, 1, nil)
		Switch(sw, "Enabled", nil)
		Checkbox(cb, "Notify", nil)
		Segmented([]SegmentOption{{Key: "a", Label: "A"}, {Key: "b", Label: "B"}}, seg, nil)
		TagInput(NewTagList("go", "mygo"), TagInputOptions{})
		RadioGroup([]RadioOption{{Key: "a", Label: "Alpha"}, {Key: "b", Label: "Beta"}}, seg, RadioOptions{Horizontal: true})
		Dropzone(NewTagList("config.yaml"), DropzoneOptions{ActionLabel: "Add Sample", OnBrowse: func() {}})
	}, 420, 420, 1.0)
	if img == nil || img.Bounds().Dx() != 420 {
		t.Fatal("ui.Render failed")
	}
}

func TestClampStepInt(t *testing.T) {
	if got := ClampStepInt(5, 3, 0, 10); got != 8 {
		t.Fatalf("expected 8, got %d", got)
	}
	if got := ClampStepInt(9, 5, 0, 10); got != 10 {
		t.Fatalf("expected clamp to 10, got %d", got)
	}
	if got := ClampStepInt(1, -4, 0, 10); got != 0 {
		t.Fatalf("expected clamp to 0, got %d", got)
	}
}
