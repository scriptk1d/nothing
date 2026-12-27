// SPDX-License-Identifier: LicenseRef-MIT-No-Anthropic AND LicenseRef-MITNC-1.1
// Copyright (c) 2026 scriptk1d

package components

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

const (
	MinZoomPct     = 50
	MaxZoomPct     = 250
	DefaultZoomPct = 100
)

// ZoomPresetSteps defines standard stepped interface zoom percentages from 50% to 250%.
var ZoomPresetSteps = []int{50, 67, 75, 80, 90, 100, 110, 125, 150, 175, 200, 225, 250}

// ZoomPresetStrings returns ZoomPresetSteps as string keys (ensuring currentRaw is present).
func ZoomPresetStrings(currentRaw string) []string {
	cur := strconv.Itoa(ParseZoomPct(currentRaw))
	out := make([]string, 0, len(ZoomPresetSteps)+1)
	found := false
	for _, p := range ZoomPresetSteps {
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

// BuildWindowPageOptions constructs mygo.PageOptions with DevTools explicitly configured.
func BuildWindowPageOptions(enableDevTools bool) mygo.PageOptions {
	if enableDevTools {
		return mygo.PageOptions{DevTools: mygo.DevToolsEnabled}
	}
	return mygo.PageOptions{DevTools: mygo.DevToolsDisabled}
}

// ParseZoomPct parses either a percentage string ("125", "125%") or a multiplier string
// ("1.25", "1.25x") into a clamped integer percentage in [MinZoomPct, MaxZoomPct].
func ParseZoomPct(raw string) int {
	str := strings.TrimSpace(strings.ToLower(raw))
	if str == "" {
		return DefaultZoomPct
	}
	isMult := strings.HasSuffix(str, "x")
	str = strings.TrimSuffix(strings.TrimSuffix(str, "%"), "x")
	str = strings.TrimSpace(str)
	if str == "" {
		return DefaultZoomPct
	}
	val, err := strconv.ParseFloat(str, 64)
	if err != nil || math.IsNaN(val) || math.IsInf(val, 0) || val <= 0 {
		return DefaultZoomPct
	}
	var pct int
	if isMult || val <= 5.0 {
		pct = int(math.Round(val * 100.0))
	} else {
		pct = int(math.Round(val))
	}
	if pct < MinZoomPct {
		pct = MinZoomPct
	} else if pct > MaxZoomPct {
		pct = MaxZoomPct
	}
	return pct
}

// FormatZoomMultiplier formats an integer zoom percentage as both multiplier and percentage (e.g. "1.25x (125%)").
func FormatZoomMultiplier(pct int) string {
	if pct <= 0 {
		pct = DefaultZoomPct
	}
	mult := float64(pct) / 100.0
	if pct%10 == 0 {
		return fmt.Sprintf("%.1fx (%d%%)", mult, pct)
	}
	return fmt.Sprintf("%.2fx (%d%%)", mult, pct)
}

// ZoomController manages reactive UI zoom state and applies it to a MyGo ui.Context.
type ZoomController struct {
	Percent  *ui.Signal[int]
	OnChange func(pct int)
	ctx      *ui.Context
}

// NewZoomController creates a ZoomController initialized to initialPct (clamped to [50, 250]).
func NewZoomController(initialPct int) *ZoomController {
	if initialPct < MinZoomPct || initialPct > MaxZoomPct {
		initialPct = DefaultZoomPct
	}
	return &ZoomController{
		Percent: ui.NewSignal(initialPct),
	}
}

// AttachContext binds a MyGo ui.Context so zoom updates immediately apply to the window.
func (z *ZoomController) AttachContext(ctx *ui.Context) {
	if z == nil {
		return
	}
	z.ctx = ctx
	if ctx != nil {
		ctx.SetZoom(float32(z.Percent.Peek()) / 100.0)
	}
}

// Factor reactively returns the DIP scale factor (e.g. 1.25 for 125%).
func (z *ZoomController) Factor() float32 {
	if z == nil || z.Percent == nil {
		return 1.0
	}
	return float32(z.Percent.Get()) / 100.0
}

// Set updates the zoom percentage, applies ctx.SetZoom, and invokes OnChange.
func (z *ZoomController) Set(pct int) int {
	if pct < MinZoomPct {
		pct = MinZoomPct
	} else if pct > MaxZoomPct {
		pct = MaxZoomPct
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

// Step moves zoom up (dir > 0) or down (dir < 0) along ZoomPresetSteps.
func (z *ZoomController) Step(dir int) int {
	if z == nil {
		return DefaultZoomPct
	}
	cur := z.Percent.Peek()
	if dir == 0 {
		return cur
	}
	if dir > 0 {
		for _, step := range ZoomPresetSteps {
			if step > cur {
				return z.Set(step)
			}
		}
		return z.Set(MaxZoomPct)
	}
	for i := len(ZoomPresetSteps) - 1; i >= 0; i-- {
		if ZoomPresetSteps[i] < cur {
			return z.Set(ZoomPresetSteps[i])
		}
	}
	return z.Set(MinZoomPct)
}

// Reset restores zoom to 100%.
func (z *ZoomController) Reset() int {
	return z.Set(DefaultZoomPct)
}

// PopulateMenu adds Zoom In / Out / Reset and preset items to a ui.Menu.
func (z *ZoomController) PopulateMenu(m *ui.Menu) {
	if z == nil || m == nil {
		return
	}
	cur := z.Percent.Peek()
	m.Item("Zoom In").
		Shortcut(ui.Cmd, ui.KeyEqual).
		Disabled(cur >= MaxZoomPct).
		OnClick(func() { z.Step(1) })
	m.Item("Zoom Out").
		Shortcut(ui.Cmd, ui.KeyMinus).
		Disabled(cur <= MinZoomPct).
		OnClick(func() { z.Step(-1) })
	m.Item("Reset Zoom").
		Shortcut(ui.Cmd, ui.Key0).
		Disabled(cur == DefaultZoomPct).
		OnClick(func() { z.Reset() })
	m.Separator()
	for _, step := range ZoomPresetSteps {
		pct := step
		label := FormatZoomMultiplier(pct)
		if pct == DefaultZoomPct {
			label += " (Default)"
		}
		m.Item(label).
			Checked(cur == pct).
			OnClick(func() { z.Set(pct) })
	}
}
