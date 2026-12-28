// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package theme

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Standardized global corner-radius presets (in DIPs).
// Setting RadiusSharp (0) disables rounded corners across every nothing component
// and MyGo popup/control for crisp 0px industrial desktop UIs.
const (
	RadiusSharp   float32 = 0.0
	RadiusCompact float32 = 4.0
	RadiusRounded float32 = 8.0
	DefaultRadius float32 = RadiusCompact
)

// RadiusTokens exposes scaled SM / MD / LG / Pill corner-radius values derived from a base radius.
// When the base radius is <= 0, every token resolves to 0.
type RadiusTokens struct {
	Base float32
	SM   float32
	MD   float32
	LG   float32
	Pill float32
}

// ComputeRadiusTokens derives proportional SM / MD / LG / Pill corner-radius tokens from base.
func ComputeRadiusTokens(base float32) RadiusTokens {
	if base <= 0 {
		return RadiusTokens{}
	}
	scale := base / DefaultRadius
	return RadiusTokens{
		Base: base,
		SM:   3.0 * scale,
		MD:   5.0 * scale,
		LG:   8.0 * scale,
		Pill: 999.0,
	}
}

// ActiveRadiusTokens reads the active window ui.Theme radius (reactively inside Dynamic/Effect/Memo)
// and returns the corresponding RadiusTokens.
func ActiveRadiusTokens() RadiusTokens {
	c := ui.Current()
	if c == nil {
		return ComputeRadiusTokens(DefaultRadius)
	}
	th := c.Theme()
	if th == nil {
		return ComputeRadiusTokens(DefaultRadius)
	}
	return ComputeRadiusTokens(th.Radius)
}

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

// DeriveUITheme synthesizes a cohesive *ui.Theme in OKLab color space from any *PaletteTheme
// using DefaultRadius (4px).
func DeriveUITheme(pal *PaletteTheme) *ui.Theme {
	return DeriveUIThemeWithRadius(pal, DefaultRadius)
}

// DeriveUIThemeWithRadius synthesizes a cohesive *ui.Theme in OKLab color space from pal
// with an explicit global corner radius token (0 disables all rounded corners).
// Spacing is kept at 3.5 (0.875x base scale) so MyGo popups, dropdowns, and dialogs retain
// compact IDE proportions without clamping.
func DeriveUIThemeWithRadius(pal *PaletteTheme, radius float32) *ui.Theme {
	if pal == nil {
		pal = DarkPalette()
	}
	if radius < 0 {
		radius = 0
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
	out.Radius = radius
	out.ScrollbarWidth = 6.0
	sbRad := float32(3.0)
	if radius <= 0 {
		sbRad = 0
	}
	out.ScrollbarStyle = ui.ScrollbarStyle{
		ThumbWidth: 6.0,
		TrackWidth: 10.0,
		MinLength:  28.0,
		Radius:     sbRad,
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

// Manager provides reactive MyGo signals for live theme and corner-radius switching across an application.
type Manager struct {
	Name      *ui.Signal[string]
	UITheme   *ui.Signal[*ui.Theme]
	Palette   *ui.Signal[*PaletteTheme]
	Radius    *ui.Signal[float32]
	ExtraDirs []string
}

// NewManager creates a reactive theme Manager initialized with initialThemeName and DefaultRadius.
func NewManager(initialThemeName string, extraDirs ...string) *Manager {
	if initialThemeName == "" {
		initialThemeName = "Catppuccin Mocha"
	}
	uiTh, pal := DeriveUIThemeByName(initialThemeName, extraDirs...)
	return &Manager{
		Name:      ui.NewSignal(pal.Name),
		UITheme:   ui.NewSignal(uiTh),
		Palette:   ui.NewSignal(pal),
		Radius:    ui.NewSignal(DefaultRadius),
		ExtraDirs: extraDirs,
	}
}

func (m *Manager) currentRadius() float32 {
	if m == nil || m.Radius == nil {
		return DefaultRadius
	}
	r := m.Radius.Peek()
	if r < 0 {
		return 0
	}
	return r
}

// Tokens returns the current scaled RadiusTokens (SM/MD/LG/Pill) for m.
func (m *Manager) Tokens() RadiusTokens {
	return ComputeRadiusTokens(m.currentRadius())
}

// RadiusSM returns the small corner radius token (0 when sharp mode is active).
func (m *Manager) RadiusSM() float32 { return m.Tokens().SM }

// RadiusMD returns the medium corner radius token (0 when sharp mode is active).
func (m *Manager) RadiusMD() float32 { return m.Tokens().MD }

// RadiusLG returns the large corner radius token (0 when sharp mode is active).
func (m *Manager) RadiusLG() float32 { return m.Tokens().LG }

// SetRadius updates the global corner radius token (pass 0 for sharp 0px industrial mode)
// and re-emits UITheme so all bound windows and components restyle immediately.
func (m *Manager) SetRadius(radius float32) *ui.Theme {
	if m == nil {
		return nil
	}
	if radius < 0 {
		radius = 0
	}
	if m.Radius == nil {
		m.Radius = ui.NewSignal(radius)
	} else {
		m.Radius.Set(radius)
	}
	pal := DarkPalette()
	if m.Palette != nil && m.Palette.Peek() != nil {
		pal = m.Palette.Peek()
	}
	uiTh := DeriveUIThemeWithRadius(pal, radius)
	m.UITheme.Set(uiTh)
	return uiTh
}

// SetByName switches the active theme by name while preserving the configured Radius token.
func (m *Manager) SetByName(name string) (*ui.Theme, *PaletteTheme) {
	var dirs []string
	if m != nil {
		dirs = m.ExtraDirs
	}
	_, pal := DeriveUIThemeByName(name, dirs...)
	uiTh := DeriveUIThemeWithRadius(pal, m.currentRadius())
	if m != nil {
		m.Name.Set(pal.Name)
		m.Palette.Set(pal)
		m.UITheme.Set(uiTh)
	}
	return uiTh, pal
}

// SetPalette switches the active theme directly from a custom PaletteTheme while preserving Radius.
func (m *Manager) SetPalette(pal *PaletteTheme) *ui.Theme {
	uiTh := DeriveUIThemeWithRadius(pal, m.currentRadius())
	if m != nil && pal != nil {
		m.Name.Set(pal.Name)
		m.Palette.Set(pal)
		m.UITheme.Set(uiTh)
	}
	return uiTh
}

// Bind wires m to the active MyGo ui.Context inside a root ui.View so theme and radius switches apply live.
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
