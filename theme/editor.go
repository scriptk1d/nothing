// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package theme

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func radPx(base float32) float32 {
	c := ui.Current()
	if c == nil {
		return base
	}
	th := c.Theme()
	if th == nil {
		return base
	}
	if th.Radius <= 0 {
		return 0
	}
	return max(0, base*(th.Radius/DefaultRadius))
}

func rad(base float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Radius(radPx(base))
	})
}

// CustomSpec is a JSON/TOML-serializable 16-color ANSI palette theme definition.
type CustomSpec struct {
	Name       string     `json:"name"`
	Background string     `json:"background"`
	Foreground string     `json:"foreground"`
	Cursor     string     `json:"cursor,omitempty"`
	Selection  string     `json:"selection,omitempty"`
	Palette    [16]string `json:"palette"`
}

// ToPaletteTheme converts a CustomSpec into a live *PaletteTheme suitable for DeriveUITheme.
func (spec CustomSpec) ToPaletteTheme() *PaletteTheme {
	base := DarkPalette()
	out := &PaletteTheme{
		Name:       strings.TrimSpace(spec.Name),
		Background: base.Background,
		Foreground: base.Foreground,
		Cursor:     base.Cursor,
		Selection:  base.Selection,
		Palette:    base.Palette,
	}
	if out.Name == "" {
		out.Name = "Custom Theme"
	}
	if bg := NormalizeHex(spec.Background, ""); bg != "" {
		out.Background = s.Hex(bg)
	}
	if fg := NormalizeHex(spec.Foreground, ""); fg != "" {
		out.Foreground = s.Hex(fg)
	}
	if cur := NormalizeHex(spec.Cursor, ""); cur != "" {
		out.Cursor = s.Hex(cur)
	} else {
		out.Cursor = out.Foreground
	}
	if sel := NormalizeHex(spec.Selection, ""); sel != "" {
		out.Selection = s.Hex(sel)
	}
	for i := 0; i < 16; i++ {
		if c := NormalizeHex(spec.Palette[i], ""); c != "" {
			out.Palette[i] = s.Hex(c)
		}
	}
	return out
}

// NormalizeHex validates and normalizes a 6-digit hex color string (accepting optional "#" or "0x" prefix).
func NormalizeHex(raw, fallback string) string {
	clean := strings.TrimSpace(raw)
	clean = strings.TrimPrefix(clean, "0x")
	clean = strings.TrimPrefix(clean, "0X")
	clean = strings.TrimPrefix(clean, "#")
	if len(clean) == 6 {
		for _, r := range clean {
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
				return fallback
			}
		}
		return "#" + strings.ToLower(clean)
	}
	return fallback
}

// ParseFlexible parses a 16-color theme from either JSON or TOML/Ghostty key-value text.
func ParseFlexible(raw string) (CustomSpec, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return CustomSpec{}, errors.New("empty theme payload")
	}

	defaultAnsi := [16]string{
		"#1d2021", "#cc241d", "#98971a", "#d79921", "#458588", "#b16286", "#689d6a", "#a89984",
		"#928374", "#fb4934", "#b8bb26", "#fabd2f", "#83a598", "#d3869b", "#8ec07c", "#ebdbb2",
	}

	if strings.HasPrefix(trimmed, "{") {
		var rawObj struct {
			Name       string   `json:"name"`
			Background string   `json:"background"`
			Foreground string   `json:"foreground"`
			Cursor     string   `json:"cursor"`
			Selection  string   `json:"selection"`
			Palette    []string `json:"palette"`
			Colors     []string `json:"colors"`
		}
		if err := json.Unmarshal([]byte(trimmed), &rawObj); err != nil {
			return CustomSpec{}, fmt.Errorf("invalid theme JSON: %w", err)
		}
		spec := CustomSpec{
			Name:       strings.TrimSpace(rawObj.Name),
			Background: NormalizeHex(rawObj.Background, "#0d1117"),
			Foreground: NormalizeHex(rawObj.Foreground, "#e6edf3"),
			Cursor:     NormalizeHex(rawObj.Cursor, ""),
			Selection:  NormalizeHex(rawObj.Selection, ""),
			Palette:    defaultAnsi,
		}
		if spec.Name == "" {
			spec.Name = "Imported JSON Theme"
		}
		srcPal := rawObj.Palette
		if len(srcPal) == 0 {
			srcPal = rawObj.Colors
		}
		for i := 0; i < len(srcPal) && i < 16; i++ {
			spec.Palette[i] = NormalizeHex(srcPal[i], defaultAnsi[i])
		}
		return spec, nil
	}

	spec := CustomSpec{
		Name:       "Imported TOML Theme",
		Background: "#0d1117",
		Foreground: "#e6edf3",
		Palette:    defaultAnsi,
	}
	ansiIdxByName := map[string]int{
		"black": 0, "red": 1, "green": 2, "yellow": 3,
		"blue": 4, "magenta": 5, "cyan": 6, "white": 7,
	}
	section := ""
	matchedFields := 0

	for _, line := range strings.Split(trimmed, "\n") {
		l := strings.TrimSpace(line)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if idx := strings.Index(l, " #"); idx > 0 {
			l = strings.TrimSpace(l[:idx])
		}
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			section = strings.ToLower(strings.TrimSpace(l[1 : len(l)-1]))
			continue
		}
		eq := strings.IndexByte(l, '=')
		if eq <= 0 {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(l[:eq]))
		val := strings.Trim(strings.TrimSpace(l[eq+1:]), `"'`)
		if key == "name" && (section == "" || section == "metadata") {
			if val != "" {
				spec.Name = val
				matchedFields++
			}
			continue
		}
		switch {
		case key == "background" && (section == "" || strings.HasSuffix(section, "primary")):
			spec.Background = NormalizeHex(val, spec.Background)
			matchedFields++
		case key == "foreground" && (section == "" || strings.HasSuffix(section, "primary")):
			spec.Foreground = NormalizeHex(val, spec.Foreground)
			matchedFields++
		case (key == "cursor" || key == "cursor-color") && (section == "" || strings.Contains(section, "cursor")):
			spec.Cursor = NormalizeHex(val, "")
			matchedFields++
		case (key == "selection-background" || (key == "background" && strings.Contains(section, "selection"))):
			spec.Selection = NormalizeHex(val, "")
			matchedFields++
		case key == "palette":
			if idxEq := strings.IndexByte(val, '='); idxEq > 0 {
				var slot int
				if _, err := fmt.Sscanf(strings.TrimSpace(val[:idxEq]), "%d", &slot); err == nil && slot >= 0 && slot < 16 {
					spec.Palette[slot] = NormalizeHex(val[idxEq+1:], spec.Palette[slot])
					matchedFields++
				}
			}
		default:
			if baseIdx, ok := ansiIdxByName[key]; ok {
				offset := 0
				if strings.Contains(section, "bright") {
					offset = 8
				}
				spec.Palette[baseIdx+offset] = NormalizeHex(val, spec.Palette[baseIdx+offset])
				matchedFields++
			}
		}
	}
	if matchedFields == 0 {
		return CustomSpec{}, errors.New("unrecognized theme format (provide JSON or TOML color table)")
	}
	return spec, nil
}

// CuratedSwatches returns 20 balanced dark, neutral, and accent swatch colors for 1-click painting.
func CuratedSwatches() []string {
	return []string{
		"#0d1117", "#1e1e2e", "#282a36", "#2e3440",
		"#e6edf3", "#cdd6f4", "#f8f8f2", "#eceff4",
		"#ef4444", "#f38ba8", "#f97316", "#eab308",
		"#22c55e", "#a6e3a1", "#06b6d4", "#38bdf8",
		"#3b82f6", "#89b4fa", "#a855f7", "#f472b6",
	}
}

var presetCloneSpecs = []CustomSpec{
	{
		Name: "Catppuccin Mocha", Background: "#1e1e2e", Foreground: "#cdd6f4", Cursor: "#f5e0dc", Selection: "#45475a",
		Palette: [16]string{"#45475a", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#f5c2e7", "#94e2d5", "#bac2de", "#585b70", "#f38ba8", "#a6e3a1", "#f9e2af", "#89b4fa", "#f5c2e7", "#94e2d5", "#a6adc8"},
	},
	{
		Name: "Tokyo Night", Background: "#1a1b26", Foreground: "#c0caf5", Cursor: "#c0caf5", Selection: "#33467c",
		Palette: [16]string{"#15161e", "#f7768e", "#9ece6a", "#e0af68", "#7aa2f7", "#bb9af7", "#7dcfff", "#a9b1d6", "#414868", "#f7768e", "#9ece6a", "#e0af68", "#7aa2f7", "#bb9af7", "#7dcfff", "#c0caf5"},
	},
	{
		Name: "Dracula", Background: "#282a36", Foreground: "#f8f8f2", Cursor: "#f8f8f2", Selection: "#44475a",
		Palette: [16]string{"#21222c", "#ff5555", "#50fa7b", "#f1fa8c", "#bd93f9", "#ff79c6", "#8be9fd", "#f8f8f2", "#6272a4", "#ff6e6e", "#69ff94", "#ffffa5", "#d6acff", "#ff92df", "#a4ffff", "#ffffff"},
	},
	{
		Name: "Nord", Background: "#2e3440", Foreground: "#d8dee9", Cursor: "#88c0d0", Selection: "#434c5e",
		Palette: [16]string{"#3b4252", "#bf616a", "#a3be8c", "#ebcb8b", "#81a1c1", "#b48ead", "#88c0d0", "#e5e9f0", "#4c566a", "#bf616a", "#a3be8c", "#ebcb8b", "#81a1c1", "#b48ead", "#8fbcbb", "#eceff4"},
	},
	{
		Name: "Gruvbox Dark", Background: "#282828", Foreground: "#ebdbb2", Cursor: "#fe8019", Selection: "#504945",
		Palette: [16]string{"#282828", "#cc241d", "#98971a", "#d79921", "#458588", "#b16286", "#689d6a", "#a89984", "#928374", "#fb4934", "#b8bb26", "#fabd2f", "#83a598", "#d3869b", "#8ec07c", "#ebdbb2"},
	},
}

// EditorState holds reactive draft signals for the 16-color theme editor and importer.
type EditorState struct {
	NameDraft     *ui.Signal[string]
	BgDraft       *ui.Signal[string]
	FgDraft       *ui.Signal[string]
	CursorDraft   *ui.Signal[string]
	SelectDraft   *ui.Signal[string]
	AnsiCSV       *ui.Signal[string]
	SelectedSlot  *ui.Signal[int]
	ShowRaw       *ui.Signal[bool]
	ImportRawText *ui.Signal[string]
	Status        *ui.Signal[string]
}

// NewEditorState initializes an EditorState pre-populated with Catppuccin Mocha defaults.
func NewEditorState() *EditorState {
	base := presetCloneSpecs[0]
	return &EditorState{
		NameDraft:     ui.NewSignal("Custom Slate"),
		BgDraft:       ui.NewSignal(base.Background),
		FgDraft:       ui.NewSignal(base.Foreground),
		CursorDraft:   ui.NewSignal(base.Cursor),
		SelectDraft:   ui.NewSignal(base.Selection),
		AnsiCSV:       ui.NewSignal(strings.Join(base.Palette[:], ", ")),
		SelectedSlot:  ui.NewSignal(0),
		ShowRaw:       ui.NewSignal(false),
		ImportRawText: ui.NewSignal(""),
		Status:        ui.NewSignal(""),
	}
}

// LoadSpec populates all draft inputs from an existing CustomSpec.
func (e *EditorState) LoadSpec(spec CustomSpec) {
	if e == nil {
		return
	}
	e.NameDraft.Set(spec.Name)
	e.BgDraft.Set(NormalizeHex(spec.Background, "#1e1e2e"))
	e.FgDraft.Set(NormalizeHex(spec.Foreground, "#cdd6f4"))
	e.CursorDraft.Set(NormalizeHex(spec.Cursor, "#f5e0dc"))
	e.SelectDraft.Set(NormalizeHex(spec.Selection, "#45475a"))
	e.AnsiCSV.Set(strings.Join(spec.Palette[:], ", "))
}

// BuildSpec materializes the current editor draft signals into a normalized CustomSpec.
func (e *EditorState) BuildSpec() CustomSpec {
	if e == nil {
		return presetCloneSpecs[0]
	}
	name := strings.TrimSpace(e.NameDraft.Peek())
	if name == "" {
		name = "Custom Theme"
	}
	return CustomSpec{
		Name:       name,
		Background: NormalizeHex(e.BgDraft.Peek(), "#1e1e2e"),
		Foreground: NormalizeHex(e.FgDraft.Peek(), "#cdd6f4"),
		Cursor:     NormalizeHex(e.CursorDraft.Peek(), "#f5e0dc"),
		Selection:  NormalizeHex(e.SelectDraft.Peek(), "#45475a"),
		Palette:    parseANSICSV(e.AnsiCSV.Peek()),
	}
}

// SetANSISlot updates one of the 16 ANSI color slots in AnsiCSV.
func (e *EditorState) SetANSISlot(slot int, hexColor string) {
	if e == nil || slot < 0 || slot >= 16 {
		return
	}
	pal := parseANSICSV(e.AnsiCSV.Peek())
	pal[slot] = NormalizeHex(hexColor, pal[slot])
	e.AnsiCSV.Set(strings.Join(pal[:], ", "))
}

func parseANSICSV(csv string) [16]string {
	var pal [16]string
	parts := strings.Split(csv, ",")
	defaults := presetCloneSpecs[0].Palette
	for i := 0; i < 16; i++ {
		if i < len(parts) && strings.TrimSpace(parts[i]) != "" {
			pal[i] = NormalizeHex(parts[i], defaults[i])
		} else {
			pal[i] = defaults[i]
		}
	}
	return pal
}

// EditorOptions configures optional callbacks for RenderEditor.
type EditorOptions struct {
	// OnApply is called after the custom theme is applied to mgr.
	OnApply func(spec CustomSpec)
}

func editorTextField(sig *ui.Signal[string], mono bool) {
	var inp *ui.TextInputElement
	ui.Row().
		OnClick(func() {
			if inp != nil {
				inp.Focus()
			}
		}).
		Style(
			s.Grow(1),
			s.MinWidth(0),
			s.Height(26),
			s.Padding(0, 8),
			s.Align(s.Center),
			rad(4),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong)),
			s.FocusWithin(s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorText),
		).
		Children(func() {
			inp = ui.TextInputBase(sig)
			attrs := []s.Attr{
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(0),
				s.FontSize(11),
				s.TextColor(s.Palette.Text),
			}
			if mono {
				attrs = append(attrs, s.Font("monospace"))
			}
			inp.Style(attrs...)
			inp.FocusRing(false)
		})
}

// RenderEditor mounts a visual 16-color ANSI theme editor with preset cloning,
// global corner-radius token selector (0px Sharp / 4px Compact / 8px Rounded),
// interactive 2x8 swatch grid, curated quick-pick colors, live preview, and JSON/TOML importer.
func RenderEditor(mgr *Manager, st *EditorState, opts EditorOptions) {
	if st == nil {
		return
	}

	chipBtn := func(label string, active bool, onClick func()) {
		bg := s.Palette.Surface
		fg := s.Palette.Text
		bc := s.Palette.Border
		if active {
			bg = s.Palette.Accent
			fg = s.Palette.AccentText
			bc = s.Palette.Accent
		}
		ui.ButtonBase().
			Label(label).
			OnClick(onClick).
			Style(
				s.Height(24),
				s.Padding(0, 8),
				rad(4),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.Background(bg),
				s.BorderWidth(1),
				s.BorderColor(bc),
				s.Cursor(s.CursorPointer),
			).Children(func() {
			ui.Text(label).Style(s.FontSize(11), s.TextColor(fg), s.SingleLine(true))
		})
	}

	renderColorField := func(label string, sig *ui.Signal[string], fallback string, width float32) {
		ui.Column().Style(s.Gap(3), s.Width(width)).Children(func() {
			ui.Text(label).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
				ui.Box().Style(
					s.Width(20),
					s.Height(20),
					rad(4),
					s.Dynamic(func() s.Attr {
						hexV := NormalizeHex(sig.Get(), fallback)
						return s.Background(s.Hex(hexV))
					}),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.BorderStrong),
					s.Shrink(0),
				)
				editorTextField(sig, true)
			})
		})
	}

	ui.Column().Style(s.Gap(10), s.Width(s.Fill)).Children(func() {
		// Row 1: 1-Click Clone from Presets + Global Corner Radius Token Switcher
		ui.Row().Style(s.Justify(s.SpaceBetween), s.Align(s.Center), s.Wrap(true), s.Gap(8), s.Width(s.Fill)).Children(func() {
			ui.Row().Style(s.Gap(5), s.Align(s.Center), s.Wrap(true)).Children(func() {
				ui.Text("Clone Preset:").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				for _, item := range presetCloneSpecs {
					tpl := item
					chipBtn(tpl.Name, false, func() {
						cloned := tpl
						cloned.Name = tpl.Name + " Custom"
						st.LoadSpec(cloned)
					})
				}
			})
			if mgr != nil {
				ui.Dynamic(func() {
					curR := mgr.Radius.Get()
					ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Text("Corner Radius:").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
						chipBtn("0px Sharp", curR == 0, func() { mgr.SetRadius(RadiusSharp) })
						chipBtn("4px Compact", curR > 0 && curR <= 5, func() { mgr.SetRadius(RadiusCompact) })
						chipBtn("8px Rounded", curR > 5, func() { mgr.SetRadius(RadiusRounded) })
					})
				})
			}
		})

		// Core Surface Color Inputs
		ui.Row().Style(s.Gap(8), s.Align(s.End), s.Wrap(true), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(s.Gap(3), s.Grow(1), s.MinWidth(140)).Children(func() {
				ui.Text("Theme Name").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				editorTextField(st.NameDraft, false)
			})
			renderColorField("Background", st.BgDraft, "#1e1e2e", 125)
			renderColorField("Foreground", st.FgDraft, "#cdd6f4", 125)
			renderColorField("Cursor", st.CursorDraft, "#f5e0dc", 125)
			renderColorField("Selection", st.SelectDraft, "#45475a", 125)
		})

		// 2x8 ANSI Swatch Grid + Live Preview
		ui.Row().Style(s.Gap(10), s.Align(s.Start), s.Width(s.Fill)).Children(func() {
			ui.Column().Style(
				s.Grow(1),
				s.Padding(8, 10),
				s.Gap(6),
				rad(5),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Dynamic(func() {
					pal := parseANSICSV(st.AnsiCSV.Get())
					selSlot := st.SelectedSlot.Get()
					if selSlot < 0 || selSlot >= 16 {
						selSlot = 0
					}

					ui.Row().Style(s.Justify(s.SpaceBetween), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
						ui.Text(fmt.Sprintf("ANSI 16-Color Grid (Slot %d: %s)", selSlot, pal[selSlot])).
							Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
						chipBtn("JSON / TOML Import", st.ShowRaw.Get(), func() {
							st.ShowRaw.Update(func(v bool) bool { return !v })
						})
					})

					for rowIdx := 0; rowIdx < 2; rowIdx++ {
						rBase := rowIdx * 8
						ui.Row().Style(s.Gap(5), s.Width(s.Fill)).Children(func() {
							for colIdx := 0; colIdx < 8; colIdx++ {
								slot := rBase + colIdx
								colHex := pal[slot]
								bw := float32(1)
								bc := s.Palette.Border
								if slot == selSlot {
									bw = 2
									bc = s.Palette.Accent
								}
								ui.ButtonBase().
									Tooltip(fmt.Sprintf("ANSI %d (%s)", slot, colHex)).
									OnClick(func() { st.SelectedSlot.Set(slot) }).
									Style(
										s.Grow(1),
										s.Basis(0),
										s.Height(26),
										rad(4),
										s.Background(s.Hex(colHex)),
										s.BorderWidth(bw),
										s.BorderColor(bc),
										s.Cursor(s.CursorPointer),
									)
							}
						})
					}

					ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Wrap(true), s.Width(s.Fill)).Children(func() {
						ui.Text("Quick Paint:").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
						for _, swItem := range CuratedSwatches() {
							sw := swItem
							ui.ButtonBase().
								Tooltip(sw).
								OnClick(func() { st.SetANSISlot(selSlot, sw) }).
								Style(
									s.Width(16),
									s.Height(16),
									rad(3),
									s.Background(s.Hex(sw)),
									s.BorderWidth(1),
									s.BorderColor(s.Palette.BorderStrong),
									s.Cursor(s.CursorPointer),
								)
						}
					})
				})

				ui.Show(func() bool { return st.ShowRaw.Get() }, func() {
					editorTextField(st.AnsiCSV, true)
				})
			})

			// Live Mini Preview Box
			ui.Dynamic(func() {
				bg := NormalizeHex(st.BgDraft.Get(), "#1e1e2e")
				fg := NormalizeHex(st.FgDraft.Get(), "#cdd6f4")
				cur := NormalizeHex(st.CursorDraft.Get(), "#f5e0dc")
				pal := parseANSICSV(st.AnsiCSV.Get())

				ui.Column().Style(
					s.Width(255),
					s.Shrink(0),
					s.Padding(10, 12),
					s.Gap(4),
					rad(5),
					s.Background(s.Hex(bg)),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.BorderStrong),
				).Children(func() {
					ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Text("dev@host").Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Hex(pal[2])))
						ui.Text("~/app").Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Hex(pal[4])))
						ui.Text("$ status").Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Hex(fg)))
					})
					ui.Text("[OK] OKLab surface active").Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Hex(pal[10])))
					ui.Text("[WARN] latency=12.4ms").Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Hex(pal[3])))
					ui.Text("[ERR] timeout on port 443").Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Hex(pal[1])))
					ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						ui.Text("$ ").Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Hex(pal[6])))
						ui.Box().Style(s.Width(8), s.Height(14), s.Background(s.Hex(cur)))
					})
				})
			})
		})

		// Optional Raw JSON/TOML Paste Importer
		ui.Show(func() bool { return st.ShowRaw.Get() }, func() {
			ui.Row().Style(s.Gap(6), s.Align(s.End), s.Width(s.Fill)).Children(func() {
				var ta *ui.TextAreaElement
				ui.Box().
					OnClick(func() {
						if ta != nil {
							ta.Focus()
						}
					}).
					Style(
						s.Grow(1),
						s.Height(64),
						s.Padding(6, 8),
						rad(4),
						s.Background(s.Palette.Background),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.FocusWithin(s.BorderColor(s.Palette.Accent)),
					).
					Children(func() {
						ta = ui.TextAreaBase(st.ImportRawText).
							Placeholder("Paste JSON or TOML/Ghostty color scheme...")
						ta.Style(
							s.Width(s.Fill),
							s.Height(s.Fill),
							s.MinWidth(0),
							s.MinHeight(0),
							s.Font("monospace"),
							s.FontSize(11),
							s.TextColor(s.Palette.Text),
						)
						ta.FocusRing(false)
					})
				ui.Button("Import").Style(rad(4)).OnClick(func() {
					spec, err := ParseFlexible(st.ImportRawText.Peek())
					if err != nil {
						st.Status.Set(err.Error())
						return
					}
					st.LoadSpec(spec)
					if mgr != nil {
						mgr.SetPalette(spec.ToPaletteTheme())
					}
					if opts.OnApply != nil {
						opts.OnApply(spec)
					}
					st.Status.Set("Imported and applied: " + spec.Name)
				})
			})
		})

		// Footer Action Bar
		ui.Row().Style(s.Justify(s.SpaceBetween), s.Align(s.Center), s.Width(s.Fill)).Children(func() {
			ui.Dynamic(func() {
				msg := st.Status.Get()
				if msg != "" {
					ui.Text(msg).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Accent))
				} else {
					ui.Box()
				}
			})
			ui.PrimaryButton("Apply Custom Theme").Style(rad(5)).OnClick(func() {
				spec := st.BuildSpec()
				if mgr != nil {
					mgr.SetPalette(spec.ToPaletteTheme())
				}
				if opts.OnApply != nil {
					opts.OnApply(spec)
				}
				st.Status.Set("Applied theme: " + spec.Name)
			})
		})
	})
}
