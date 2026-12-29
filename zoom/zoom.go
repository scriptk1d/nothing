// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package zoom provides an atomic, zero-sibling-dependency interface zoom controller,
// percentage/multiplier parser, menu builder, and reactive MyGo context binder.
package zoom

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	MinPct     = 50
	MaxPct     = 250
	DefaultPct = 100
)

// PresetSteps defines standard stepped interface zoom percentages from 50% to 250%.
var PresetSteps = []int{50, 67, 75, 80, 90, 100, 110, 125, 150, 175, 200, 225, 250}

// PresetStrings returns PresetSteps as string keys (ensuring currentRaw is present).
func PresetStrings(currentRaw string) []string {
	cur := strconv.Itoa(ParsePct(currentRaw))
	out := make([]string, 0, len(PresetSteps)+1)
	found := false
	for _, p := range PresetSteps {
		str := strconv.Itoa(p)
		if str == cur {
			found = true
		}
		out = append(out, str)
	}
	if !found {
		out = append(out, cur)
	}
	return out
}

// BuildPageOptions constructs mygo.PageOptions with DevTools explicitly configured.
func BuildPageOptions(enableDevTools bool) mygo.PageOptions {
	if enableDevTools {
		return mygo.PageOptions{DevTools: mygo.DevToolsEnabled}
	}
	return mygo.PageOptions{DevTools: mygo.DevToolsDisabled}
}

// ParsePct parses either a percentage string ("125", "125%") or a multiplier string
// ("1.25", "1.25x") into a clamped integer percentage in [MinPct, MaxPct].
func ParsePct(raw string) int {
	str := strings.TrimSpace(strings.ToLower(raw))
	if str == "" {
		return DefaultPct
	}
	isMult := strings.HasSuffix(str, "x")
	str = strings.TrimSuffix(strings.TrimSuffix(str, "%"), "x")
	str = strings.TrimSpace(str)
	if str == "" {
		return DefaultPct
	}
	val, err := strconv.ParseFloat(str, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
		return DefaultPct
	}
	var pct int
	if isMult || val <= 5.0 {
		pct = int(math.Round(val * 100.0))
	} else {
		pct = int(math.Round(val))
	}
	if pct < MinPct {
		pct = MinPct
	} else if pct > MaxPct {
		pct = MaxPct
	}
	return pct
}

// FormatMultiplier formats an integer zoom percentage as both multiplier and percentage (e.g. "1.25x (125%)").
func FormatMultiplier(pct int) string {
	if pct <= 0 {
		pct = DefaultPct
	}
	mult := float64(pct) / 100.0
	if pct%10 == 0 {
		return fmt.Sprintf("%.1fx (%d%%)", mult, pct)
	}
	return fmt.Sprintf("%.2fx (%d%%)", mult, pct)
}

// Controller manages reactive UI zoom state and applies it to a MyGo ui.Context.
type Controller struct {
	Percent  *ui.Signal[int]
	OnChange func(pct int)
	ctx      *ui.Context
}

// New creates a Controller initialized to initialPct (clamped to [50, 250]).
func New(initialPct int) *Controller {
	if initialPct < MinPct || initialPct > MaxPct {
		initialPct = DefaultPct
	}
	return &Controller{
		Percent: ui.NewSignal(initialPct),
	}
}

// Bind wires z to the active MyGo ui.Context inside a root ui.View so zoom changes apply live.
func Bind(z *Controller) {
	ctx := ui.Current()
	if ctx == nil || z == nil {
		return
	}
	z.AttachContext(ctx)
	ui.Effect(func() {
		ctx.SetZoom(z.Factor())
	})
}

// AttachContext binds a MyGo ui.Context so zoom updates immediately apply to the window.
func (z *Controller) AttachContext(ctx *ui.Context) {
	if z == nil {
		return
	}
	z.ctx = ctx
	if ctx != nil {
		ctx.SetZoom(float32(z.Percent.Peek()) / 100.0)
	}
}

// Factor reactively returns the DIP scale factor (e.g. 1.25 for 125%).
func (z *Controller) Factor() float32 {
	if z == nil || z.Percent == nil {
		return 1.0
	}
	return float32(z.Percent.Get()) / 100.0
}

// Set updates the zoom percentage, applies ctx.SetZoom, and invokes OnChange.
func (z *Controller) Set(pct int) int {
	if pct < MinPct {
		pct = MinPct
	} else if pct > MaxPct {
		pct = MaxPct
	}
	if z == nil {
		return pct
	}
	z.Percent.Set(pct)
	if z.ctx != nil {
		z.ctx.SetZoom(float32(pct) / 100.0)
	}
	if z.OnChange != nil {
		z.OnChange(pct)
	}
	return pct
}

// Step moves zoom up (dir > 0) or down (dir < 0) along PresetSteps.
func (z *Controller) Step(dir int) int {
	if z == nil {
		return DefaultPct
	}
	cur := z.Percent.Peek()
	if dir == 0 {
		return cur
	}
	if dir > 0 {
		for _, step := range PresetSteps {
			if step > cur {
				return z.Set(step)
			}
		}
		return z.Set(MaxPct)
	}
	for i := len(PresetSteps) - 1; i >= 0; i-- {
		if PresetSteps[i] < cur {
			return z.Set(PresetSteps[i])
		}
	}
	return z.Set(MinPct)
}

// Reset restores zoom to 100%.
func (z *Controller) Reset() int {
	return z.Set(DefaultPct)
}

// PopulateMenu adds Zoom In / Out / Reset and preset items to a ui.Menu.
func (z *Controller) PopulateMenu(m *ui.Menu) {
	if z == nil || m == nil || z.Percent == nil {
		return
	}
	cur := z.Percent.Peek()
	m.Item("Zoom In").
		Shortcut(ui.Cmd, ui.KeyEqual).
		Disabled(cur >= MaxPct).
		OnClick(func() { z.Step(1) })
	m.Item("Zoom Out").
		Shortcut(ui.Cmd, ui.KeyMinus).
		Disabled(cur <= MinPct).
		OnClick(func() { z.Step(-1) })
	m.Item("Reset Zoom").
		Shortcut(ui.Cmd, ui.Key0).
		Disabled(cur == DefaultPct).
		OnClick(func() { z.Reset() })
	m.Separator()
	for _, step := range PresetSteps {
		pct := step
		label := FormatMultiplier(pct)
		if pct == DefaultPct {
			label += " (Default)"
		}
		m.Item(label).
			Checked(cur == pct).
			OnClick(func() { z.Set(pct) })
	}
}
