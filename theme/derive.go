// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package theme

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Featured returns a curated set of popular dark and light themes suitable for quick menus.
func Featured() []string {
	return []string{
		"Catppuccin Mocha",
		"Dracula",
		"Tokyo Night",
		"Nord",
		"Gruvbox Dark",
		"Rose Pine",
		"One Half Dark",
		"Solarized Dark Higher Contrast",
		"Catppuccin Latte",
		"Solarized Light",
	}
}

// DeriveUIThemeByName resolves a built-in theme by name (falling back to Catppuccin Mocha)
// and synthesizes a cohesive, zero-seam *ui.Theme in OKLab color space.
func DeriveUIThemeByName(name string, extraDirs ...string) (*ui.Theme, *PaletteTheme) {
	pal, err := Builtin(name, extraDirs...)
	if err != nil || pal == nil {
		pal, err = Builtin("Catppuccin Mocha", extraDirs...)
		if err != nil || pal == nil {
			pal = DarkPalette()
		}
	}
	return DeriveUITheme(pal), pal
}

// DeriveUITheme synthesizes a cohesive *ui.Theme in OKLab color space from any *PaletteTheme.
// Spacing is kept at 3.5 (0.875x base scale) so MyGo popups, dropdowns, and dialogs retain
// compact IDE proportions without clamping.
func DeriveUITheme(pal *PaletteTheme) *ui.Theme {
	if pal == nil {
		pal = DarkPalette()
	}
	bg := pal.Background.SRGB()
	fg := pal.Foreground.SRGB()
	if !bg.IsSet() {
		bg = s.Hex("#1e1e2e")
	}
	if !fg.IsSet() {
		fg = s.Hex("#cdd6f4")
	}

	isDark := RelativeLuminance(bg) < 0.48
	var out *ui.Theme
	if isDark {
		out = ui.DarkTheme()
	} else {
		out = ui.LightTheme()
	}
	out.Dark = isDark

	out.Background = bg
	if isDark {
		out.Surface = bg.MixOklab(s.RGB(6, 7, 10), 0.22)
	} else {
		out.Surface = bg.MixOklab(s.RGB(15, 20, 30), 0.055)
	}

	out.SurfaceHover = bg.MixOklab(fg, 0.085)
	out.SurfacePressed = bg.MixOklab(fg, 0.145)
	out.Border = bg.MixOklab(fg, 0.105)
	out.BorderStrong = bg.MixOklab(fg, 0.185)
	out.Text = fg
	out.TextMuted = bg.MixOklab(fg, 0.56)

	accent := pickHarmoniousAccent(pal, bg, isDark)
	out.Accent = accent
	if isDark {
		out.AccentHover = accent.MixOklab(s.RGB(255, 255, 255), 0.14)
		out.AccentPressed = accent.MixOklab(s.RGB(0, 0, 0), 0.14)
	} else {
		out.AccentHover = accent.MixOklab(s.RGB(0, 0, 0), 0.12)
		out.AccentPressed = accent.MixOklab(s.RGB(0, 0, 0), 0.22)
	}
	if RelativeLuminance(accent) > 0.44 {
		out.AccentText = s.RGB(17, 18, 24)
	} else {
		out.AccentText = s.RGB(250, 251, 254)
	}
	out.InactiveAccent = bg.MixOklab(accent, 0.45)

	if c := pal.Palette[1].SRGB(); c.IsSet() {
		out.Danger = c
	}
	if c := pal.Palette[2].SRGB(); c.IsSet() {
		out.Success = c
	}
	if c := pal.Palette[3].SRGB(); c.IsSet() {
		out.Warning = c
	}

	if sel := pal.Selection.SRGB(); sel.IsSet() {
		out.Selection = sel.Alpha(0.38)
	} else {
		out.Selection = accent.Alpha(0.28)
	}
	out.Focus = accent.Alpha(0.60)
	out.Scrollbar = fg.Alpha(0.34)
	out.Inverse = fg
	out.InverseText = bg

	out.FontSize = 12.0
	out.Spacing = 3.5
	out.Radius = 4.0
	out.ScrollbarWidth = 6.0
	out.ScrollbarStyle = ui.ScrollbarStyle{
		ThumbWidth: 6.0,
		TrackWidth: 10.0,
		MinLength:  28.0,
		Track:      fg.Alpha(0.07),
		Thumb:      fg.Alpha(0.36),
		Hover:      fg.Alpha(0.55),
		Active:     accent.Alpha(0.75),
	}
	out.FocusRingWidth = 1.0
	out.FocusRingOffset = 0.0

	return out
}

func pickHarmoniousAccent(pal *PaletteTheme, bg s.Color, isDark bool) s.Color {
	candidates := []s.Color{
		pal.Palette[4].SRGB(),
		pal.Palette[12].SRGB(),
		pal.Palette[5].SRGB(),
		pal.Palette[6].SRGB(),
		pal.Cursor.SRGB(),
	}
	bgLum := RelativeLuminance(bg)
	for _, c := range candidates {
		if !c.IsSet() {
			continue
		}
		diff := math.Abs(RelativeLuminance(c) - bgLum)
		if (isDark && diff >= 0.16) || (!isDark && diff >= 0.14) {
			return c
		}
	}
	if isDark {
		return s.Hex("#89b4fa")
	}
	return s.Hex("#1e66f5")
}

// RelativeLuminance returns the WCAG 2.x relative luminance of an sRGB color in [0, 1].
func RelativeLuminance(c s.Color) float64 {
	lin := func(v uint8) float64 {
		x := float64(v) / 255.0
		if x <= 0.03928 {
			return x / 12.92
		}
		return math.Pow((x+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}

// Manager provides reactive MyGo signals for live theme switching across an application.
type Manager struct {
	Name      *ui.Signal[string]
	UITheme   *ui.Signal[*ui.Theme]
	Palette   *ui.Signal[*PaletteTheme]
	ExtraDirs []string
}

// NewManager creates a reactive theme Manager initialized with initialThemeName.
func NewManager(initialThemeName string, extraDirs ...string) *Manager {
	if initialThemeName == "" {
		initialThemeName = "Catppuccin Mocha"
	}
	uiTh, pal := DeriveUIThemeByName(initialThemeName, extraDirs...)
	return &Manager{
		Name:      ui.NewSignal(pal.Name),
		UITheme:   ui.NewSignal(uiTh),
		Palette:   ui.NewSignal(pal),
		ExtraDirs: extraDirs,
	}
}

// SetByName switches the active theme by name and updates all reactive signals.
func (m *Manager) SetByName(name string) (*ui.Theme, *PaletteTheme) {
	uiTh, pal := DeriveUIThemeByName(name, m.ExtraDirs...)
	if m != nil {
		m.Name.Set(pal.Name)
		m.Palette.Set(pal)
		m.UITheme.Set(uiTh)
	}
	return uiTh, pal
}

// SetPalette switches the active theme directly from a custom PaletteTheme.
func (m *Manager) SetPalette(pal *PaletteTheme) *ui.Theme {
	uiTh := DeriveUITheme(pal)
	if m != nil && pal != nil {
		m.Name.Set(pal.Name)
		m.Palette.Set(pal)
		m.UITheme.Set(uiTh)
	}
	return uiTh
}

// Bind wires m to the active MyGo ui.Context inside a root ui.View so theme switches apply live.
func Bind(m *Manager) {
	ctx := ui.Current()
	if ctx == nil || m == nil {
		return
	}
	ui.Effect(func() {
		if th := m.UITheme.Get(); th != nil {
			ctx.SetTheme(th)
		}
	})
}

// ThemeNames returns featured or all available theme names, satisfying palette.ThemeSource.
func (m *Manager) ThemeNames(featuredOnly bool) []string {
	if featuredOnly {
		return Featured()
	}
	var dirs []string
	if m != nil {
		dirs = m.ExtraDirs
	}
	names := List(dirs...)
	if len(names) == 0 {
		return Featured()
	}
	return names
}

// SelectTheme switches the active theme by name, satisfying palette.ThemeSource.
func (m *Manager) SelectTheme(name string) {
	if m != nil {
		m.SetByName(name)
	}
}
