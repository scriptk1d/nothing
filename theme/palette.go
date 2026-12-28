// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package theme

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// PaletteTheme holds a 16-color ANSI palette together with foreground, background,
// cursor, selection, and search highlight colors. It is decoupled from any terminal
// emulator and can drive both UI chrome derivation (via DeriveUITheme) and custom widgets.
type PaletteTheme struct {
	Name               string
	Foreground         style.Color
	Background         style.Color
	Cursor             style.Color
	CursorText         style.Color
	Selection          style.Color
	SelectionText      style.Color
	Search             style.Color
	SearchText         style.Color
	SearchSelected     style.Color
	SearchSelectedText style.Color
	Palette            [16]style.Color
}

// CustomThemeJSON is the JSON interchange format for importing/exporting custom 16-color themes.
type CustomThemeJSON struct {
	Name       string     `json:"name"`
	Background string     `json:"background"`
	Foreground string     `json:"foreground"`
	Cursor     string     `json:"cursor,omitempty"`
	Selection  string     `json:"selection,omitempty"`
	Palette    [16]string `json:"palette"`
}

// DarkPalette returns the default dark 16-color palette.
func DarkPalette() *PaletteTheme {
	ut := ui.DarkTheme()
	return &PaletteTheme{
		Name:       "Default Dark",
		Foreground: ut.Text,
		Background: ut.Background,
		Palette: [16]style.Color{
			style.Hex("#000000"), style.Hex("#cd3131"), style.Hex("#0dbc79"), style.Hex("#e5e510"),
			style.Hex("#2472c8"), style.Hex("#bc3fbc"), style.Hex("#11a8cd"), style.Hex("#e5e5e5"),
			style.Hex("#666666"), style.Hex("#f14c4c"), style.Hex("#23d18b"), style.Hex("#f5f543"),
			style.Hex("#3b8eea"), style.Hex("#d670d6"), style.Hex("#29b8db"), style.Hex("#ffffff"),
		},
	}
}

// LightPalette returns the default light 16-color palette.
func LightPalette() *PaletteTheme {
	ut := ui.LightTheme()
	return &PaletteTheme{
		Name:       "Default Light",
		Foreground: ut.Text,
		Background: ut.Background,
		Palette: [16]style.Color{
			style.Hex("#000000"), style.Hex("#cd3131"), style.Hex("#00bc00"), style.Hex("#949800"),
			style.Hex("#0451a5"), style.Hex("#bc05bc"), style.Hex("#0598bc"), style.Hex("#555555"),
			style.Hex("#666666"), style.Hex("#cd3131"), style.Hex("#14ce14"), style.Hex("#b5ba00"),
			style.Hex("#0451a5"), style.Hex("#bc05bc"), style.Hex("#0598bc"), style.Hex("#a5a5a5"),
		},
	}
}

// IsDark reports whether the theme's background is perceptually dark.
func (th *PaletteTheme) IsDark() bool {
	if th == nil {
		return true
	}
	b := th.Background
	return 299*int(b.R)+587*int(b.G)+114*int(b.B) < 128*1000
}

func normalizeThemeSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(s) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Builtin looks up a built-in color scheme by name (case- and separator-insensitive) or reads a theme file
// if name is an absolute path. Pass optional extraDirs to check user theme directories first.
func Builtin(name string, extraDirs ...string) (*PaletteTheme, error) {
	if filepath.IsAbs(name) {
		return ReadThemeFile(name)
	}
	if name == "" || strings.ContainsAny(name, `/\`) || name == "." || name == ".." {
		return nil, fmt.Errorf("theme: %q names no built-in theme", name)
	}
	for _, dir := range extraDirs {
		if dir == "" {
			continue
		}
		th, err := ReadThemeFile(filepath.Join(dir, name))
		if !errors.Is(err, fs.ErrNotExist) {
			return th, err
		}
	}
	i := slices.IndexFunc(builtinThemes[:], func(t builtinTheme) bool { return t.name == name })
	if i < 0 {
		i = slices.IndexFunc(builtinThemes[:], func(t builtinTheme) bool { return strings.EqualFold(t.name, name) })
	}
	if i < 0 {
		slug := normalizeThemeSlug(name)
		if slug != "" {
			i = slices.IndexFunc(builtinThemes[:], func(t builtinTheme) bool { return normalizeThemeSlug(t.name) == slug })
		}
	}
	if i < 0 {
		return nil, fmt.Errorf("theme: unknown built-in theme %q", name)
	}
	return builtinThemes[i].theme(), nil
}

// List returns the sorted list of all built-in theme names (plus any files found in extraDirs).
func List(extraDirs ...string) []string {
	names := make([]string, 0, len(builtinThemes))
	for _, t := range builtinThemes {
		names = append(names, t.name)
	}
	for _, dir := range extraDirs {
		if dir == "" {
			continue
		}
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if !e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				names = append(names, e.Name())
			}
		}
	}
	slices.SortFunc(names, func(a, b string) int {
		if c := strings.Compare(strings.ToLower(a), strings.ToLower(b)); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	return slices.Compact(names)
}

// DefaultUserThemeDirs returns standard per-OS user theme directories for the given appName.
func DefaultUserThemeDirs(appName string) []string {
	if appName == "" {
		appName = "nothing"
	}
	home, _ := os.UserHomeDir()
	var dirs []string
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		dirs = append(dirs, dir)
	} else {
		if dir := os.Getenv("LOCALAPPDATA"); dir != "" && runtime.GOOS == "windows" {
			dirs = append(dirs, dir)
		}
		if home != "" {
			dirs = append(dirs, filepath.Join(home, ".config"))
		}
	}
	for i, dir := range dirs {
		dirs[i] = filepath.Join(dir, appName, "themes")
	}
	return dirs
}

// ReadThemeFile reads and parses a key=value theme configuration file from disk.
func ReadThemeFile(path string) (*PaletteTheme, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("theme: %w", err)
	}
	th, err := Parse(data)
	if err != nil {
		return nil, fmt.Errorf("%w in %s", err, path)
	}
	if th.Name == "" {
		th.Name = filepath.Base(path)
	}
	return th, nil
}

// Parse parses a key=value theme file (compatible with Ghostty / iTerm2 key=value theme format):
//
//	palette = 0=#45475a
//	background = #1e1e2e
//	foreground = #cdd6f4
//	cursor-color = #f5e0dc
//	selection-background = #585b70
func Parse(data []byte) (*PaletteTheme, error) {
	var (
		th  PaletteTheme
		set = map[string]bool{}
	)
	sc := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || line[0] == '#' {
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			return nil, fmt.Errorf("theme: line %d sets nothing", n)
		}
		key, value = strings.TrimSpace(key), strings.TrimSpace(value)
		if len(value) >= 2 && value[0] == '"' && value[len(value)-1] == '"' {
			value = value[1 : len(value)-1]
		}
		var dst *style.Color
		switch key {
		case "background":
			dst = &th.Background
		case "foreground":
			dst = &th.Foreground
		case "cursor-color":
			dst = &th.Cursor
		case "cursor-text":
			dst = &th.CursorText
		case "selection-background":
			dst = &th.Selection
		case "selection-foreground":
			dst = &th.SelectionText
		case "search-background":
			dst = &th.Search
		case "search-foreground":
			dst = &th.SearchText
		case "search-selected-background":
			dst = &th.SearchSelected
		case "search-selected-foreground":
			dst = &th.SearchSelectedText
		case "palette":
			i, c, ok := strings.Cut(value, "=")
			index, err := strconv.ParseUint(strings.TrimSpace(i), 0, 8)
			if !ok || err != nil {
				return nil, fmt.Errorf("theme: line %d: %q is not a palette entry (expected e.g. 0=#000000)", n, value)
			}
			if index >= 16 {
				continue
			}
			dst, value, key = &th.Palette[index], strings.TrimSpace(c), "palette"+strconv.Itoa(int(index))
		default:
			continue
		}
		if value == "" || value == "cell-foreground" || value == "cell-background" {
			*dst, set[key] = style.Color{}, false
			continue
		}
		c, ok := ParseHexColor(value)
		if !ok {
			return nil, fmt.Errorf("theme: line %d: %q is not a valid hex color", n, value)
		}
		*dst, set[key] = c, true
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	def := DarkPalette()
	if set["background"] && !th.IsDark() {
		def = LightPalette()
	}
	if !set["background"] {
		th.Background = def.Background
	}
	if !set["foreground"] {
		th.Foreground = def.Foreground
	}
	for i := range th.Palette {
		if !set["palette"+strconv.Itoa(i)] {
			th.Palette[i] = def.Palette[i]
		}
	}
	return &th, nil
}

// ParseJSON decodes a CustomThemeJSON payload into a PaletteTheme.
func ParseJSON(data []byte) (*PaletteTheme, error) {
	var raw CustomThemeJSON
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("theme: invalid json: %w", err)
	}
	def := DarkPalette()
	th := &PaletteTheme{Name: strings.TrimSpace(raw.Name)}
	if c, ok := ParseHexColor(strings.TrimSpace(raw.Background)); ok {
		th.Background = c
	} else {
		th.Background = def.Background
	}
	if !th.IsDark() {
		def = LightPalette()
	}
	if c, ok := ParseHexColor(strings.TrimSpace(raw.Foreground)); ok {
		th.Foreground = c
	} else {
		th.Foreground = def.Foreground
	}
	if c, ok := ParseHexColor(strings.TrimSpace(raw.Cursor)); ok {
		th.Cursor = c
	}
	if c, ok := ParseHexColor(strings.TrimSpace(raw.Selection)); ok {
		th.Selection = c
	}
	for i := range th.Palette {
		if c, ok := ParseHexColor(strings.TrimSpace(raw.Palette[i])); ok {
			th.Palette[i] = c
		} else {
			th.Palette[i] = def.Palette[i]
		}
	}
	return th, nil
}

// ToJSON serializes a PaletteTheme to indented JSON.
func (th *PaletteTheme) ToJSON() ([]byte, error) {
	if th == nil {
		th = DarkPalette()
	}
	out := CustomThemeJSON{
		Name:       th.Name,
		Background: FormatHex(th.Background),
		Foreground: FormatHex(th.Foreground),
	}
	if th.Cursor.IsSet() {
		out.Cursor = FormatHex(th.Cursor)
	}
	if th.Selection.IsSet() {
		out.Selection = FormatHex(th.Selection)
	}
	for i := range th.Palette {
		out.Palette[i] = FormatHex(th.Palette[i])
	}
	return json.MarshalIndent(out, "", "  ")
}

// FormatHex formats a style.Color as a lowercase #rrggbb string.
func FormatHex(c style.Color) string {
	return fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B)
}

// ParseHexColor parses hex colors in #rgb, #rrggbb, #rrrgggbbb, #rrrrggggbbbb,
// or bare rgb / rrggbb formats.
func ParseHexColor(raw string) (style.Color, bool) {
	hex, hasHash := strings.CutPrefix(strings.TrimSpace(raw), "#")
	if !hasHash && len(hex) != 3 && len(hex) != 6 {
		return style.Color{}, false
	}
	if len(hex) == 0 || len(hex)%3 != 0 || len(hex) > 12 {
		return style.Color{}, false
	}
	w := len(hex) / 3
	var rgb [3]uint8
	for i := range rgb {
		v, err := strconv.ParseUint(hex[i*w:(i+1)*w], 16, 16)
		if err != nil {
			return style.Color{}, false
		}
		rgb[i] = uint8(v * 255 / (1<<(4*w) - 1))
	}
	return style.RGB(rgb[0], rgb[1], rgb[2]), true
}

// builtinTheme stores a compact built-in color scheme: 16 palette colors,
// background, foreground, cursor color/text, and selection background/text as 0xRRGGBB.
type builtinTheme struct {
	name   string
	colors [22]uint32
}

func (t *builtinTheme) theme() *PaletteTheme {
	c := func(i int) style.Color {
		v := t.colors[i]
		return style.RGB(uint8(v>>16), uint8(v>>8), uint8(v))
	}
	th := &PaletteTheme{
		Name:          t.name,
		Background:    c(16),
		Foreground:    c(17),
		Cursor:        c(18),
		CursorText:    c(19),
		Selection:     c(20),
		SelectionText: c(21),
	}
	for i := range th.Palette {
		th.Palette[i] = c(i)
	}
	return th
}
