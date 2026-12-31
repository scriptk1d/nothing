// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package code

import (
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// EditorOptions configures an encapsulated GPU code/text editor backed by MyGo's ui/editor.
type EditorOptions struct {
	Title         string
	Language      string // file extension or language hint, e.g. "go", "json", "toml", "yaml", "md", "sql", "txt"
	Placeholder   string
	Height        float32
	FillHeight    bool
	FontSize      float32
	TabSize       int
	SoftWrap      bool
	HideLineNums  bool
	ShowToolbar   bool
	ShowMinimap   bool
	ShowStatusBar bool
	ReadOnly      bool
	BracketColors bool
	SmoothCaret   bool
	NoAutoClose   bool
	OnChange      func(text string)
	OnCopy        func(text string)
}

// DefaultEditorOptions returns recommended defaults for an interactive code editor widget.
func DefaultEditorOptions(language string) EditorOptions {
	if language == "" {
		language = "go"
	}
	return EditorOptions{
		Language:      language,
		Height:        260,
		FontSize:      12,
		TabSize:       4,
		ShowToolbar:   true,
		ShowStatusBar: true,
		BracketColors: true,
		SmoothCaret:   true,
	}
}

// EditorState encapsulates a persistent MyGo *editor.State alongside reactive toggle signals
// for soft wrap, line numbers, minimap visibility, and buffer revision tracking.
type EditorState struct {
	Core        *editor.State
	Language    *ui.Signal[string]
	SoftWrap    *ui.Signal[bool]
	LineNumbers *ui.Signal[bool]
	Minimap     *ui.Signal[bool]
	Revision    *ui.Signal[uint64]
}

func resolveEditorFilename(lang string) string {
	clean := strings.ToLower(strings.TrimSpace(strings.TrimPrefix(lang, ".")))
	switch clean {
	case "", "plain", "text", "txt":
		return ""
	case "golang":
		return "file.go"
	case "javascript":
		return "file.js"
	case "typescript":
		return "file.ts"
	case "python":
		return "file.py"
	case "markdown":
		return "file.md"
	case "shell", "bash":
		return "file.sh"
	case "yml":
		return "file.yaml"
	default:
		if strings.Contains(clean, ".") {
			return clean
		}
		return "file." + clean
	}
}

// NewEditorState creates an encapsulated GPU EditorState initialized with initialText and opts.
func NewEditorState(initialText string, opts EditorOptions) *EditorState {
	buf := editor.NewBuffer(initialText)
	if fn := resolveEditorFilename(opts.Language); fn != "" {
		if lang := editor.LanguageFor(fn); lang != nil {
			buf.SetLanguage(lang)
		}
	}
	buf.MarkSaved()

	fs := opts.FontSize
	if fs <= 0 {
		fs = 12
	}
	tabSz := opts.TabSize
	if tabSz <= 0 {
		tabSz = 4
	}
	lnMode := editor.LineNumbersOn
	if opts.HideLineNums {
		lnMode = editor.LineNumbersOff
	}

	core := &editor.State{
		Buffer:        buf,
		Font:          editor.Font{Size: fs},
		LineHeight:    1.45,
		TabSize:       tabSz,
		SoftWrap:      opts.SoftWrap,
		LineNumbers:   lnMode,
		ReadOnly:      opts.ReadOnly,
		Placeholder:   opts.Placeholder,
		BracketColors: opts.BracketColors,
		SmoothCaret:   opts.SmoothCaret,
		NoAutoClose:   opts.NoAutoClose,
		Label:         "code-editor",
	}

	return &EditorState{
		Core:        core,
		Language:    ui.NewSignal(opts.Language),
		SoftWrap:    ui.NewSignal(opts.SoftWrap),
		LineNumbers: ui.NewSignal(!opts.HideLineNums),
		Minimap:     ui.NewSignal(opts.ShowMinimap),
		Revision:    ui.NewSignal(uint64(1)),
	}
}

// IsDirty reports whether the editor buffer has unsaved edits since initialization or MarkSaved (UI5-5/UI5-6).
func (st *EditorState) IsDirty() bool {
	if st == nil || st.Core == nil || st.Core.Buffer == nil {
		return false
	}
	return st.Core.Buffer.Modified()
}

// MarkSaved marks the current editor buffer revision as cleanly saved.
func (st *EditorState) MarkSaved() {
	if st == nil || st.Core == nil || st.Core.Buffer == nil {
		return
	}
	st.Core.Buffer.MarkSaved()
	st.Revision.Set(st.Revision.Peek() + 1)
}

// Text returns the current buffer contents of st.
func (st *EditorState) Text() string {
	if st == nil || st.Core == nil || st.Core.Buffer == nil {
		return ""
	}
	return st.Core.Buffer.String()
}

// SetText updates the buffer contents while preserving Undo history when changed.
func (st *EditorState) SetText(text string) {
	if st == nil || st.Core == nil || st.Core.Buffer == nil {
		return
	}
	if st.Core.Buffer.String() == text {
		return
	}
	st.Core.Buffer.Set(text)
	st.Revision.Set(st.Revision.Peek() + 1)
}

// SetLanguage dynamically switches syntax highlighting language on the buffer.
func (st *EditorState) SetLanguage(lang string) {
	if st == nil || st.Core == nil || st.Core.Buffer == nil {
		return
	}
	st.Language.Set(lang)
	if fn := resolveEditorFilename(lang); fn != "" {
		st.Core.Buffer.SetLanguage(editor.LanguageFor(fn))
	} else {
		st.Core.Buffer.SetLanguage(nil)
	}
	st.Core.Refresh()
}

// BindEditorSignal establishes loop-free two-way synchronization between st and textSig
// within the current reactive scope (cleaning up automatically on unmount).
func BindEditorSignal(st *EditorState, textSig *ui.Signal[string], onChange func(string)) {
	if st == nil || st.Core == nil || st.Core.Buffer == nil || textSig == nil {
		return
	}
	syncing := false
	if cur := textSig.Peek(); cur != st.Text() {
		st.Core.Buffer.Reset(cur)
		st.Core.Buffer.MarkSaved()
	}
	off := st.Core.Buffer.OnEdit(func(_, next editor.Snapshot, _ []editor.Change) {
		st.Revision.Set(st.Revision.Peek() + 1)
		if syncing {
			return
		}
		txt := next.String()
		syncing = true
		if textSig.Peek() != txt {
			textSig.Set(txt)
		}
		syncing = false
		if onChange != nil {
			onChange(txt)
		}
	})
	ui.OnCleanup(off)

	ui.Watch(textSig.Get, func(next, _ string) {
		if syncing {
			return
		}
		if next != st.Text() {
			syncing = true
			st.Core.Buffer.Set(next)
			syncing = false
		}
	})
}

func deriveEditorTheme(th *ui.Theme) *editor.Theme {
	if th == nil {
		th = ui.DarkTheme()
	}
	et := editor.DefaultTheme(th)
	et.Background = th.Resolve(th.Background)
	et.Text = th.Resolve(th.Text)
	et.LineNumber = th.Resolve(th.TextMuted).Alpha(0.65)
	et.ActiveLineNumber = th.Resolve(th.Accent)
	et.ActiveLine = th.Resolve(th.SurfaceHover).Alpha(0.55)
	et.GutterBorder = th.Resolve(th.Border).Alpha(0.65)
	et.Cursor = th.Resolve(th.Accent)
	et.Selection = th.Resolve(th.Selection)
	et.InactiveSelection = th.Resolve(th.Selection).Alpha(0.5)
	return et
}

// Editor mounts a full-featured GPU code/text editor from a persistent EditorState,
// synchronizing OKLab theme colors, KeepFocus toolbar commands (Find, Replace, Undo,
// Redo, SoftWrap, LineNumbers, Minimap, Copy), optional side Minimap, and live Ln/Col footer.
func Editor(st *EditorState, opts EditorOptions) ui.Element {
	if st == nil {
		st = NewEditorState("", opts)
	}
	copied := ui.NewSignal(false)
	var copySeq uint64

	if opts.OnChange != nil && st.Core != nil && st.Core.Buffer != nil {
		off := st.Core.Buffer.OnEdit(func(_, next editor.Snapshot, _ []editor.Change) {
			st.Revision.Set(st.Revision.Peek() + 1)
			opts.OnChange(next.String())
		})
		ui.OnCleanup(off)
	}

	// Keep editor theme & runtime options reactively synchronized with window Theme and toggle signals
	ui.Effect(func() {
		if c := ui.Current(); c != nil {
			st.Core.Theme = deriveEditorTheme(c.Theme())
		}
		st.Core.SoftWrap = st.SoftWrap.Get()
		if st.LineNumbers.Get() {
			st.Core.LineNumbers = editor.LineNumbersOn
		} else {
			st.Core.LineNumbers = editor.LineNumbersOff
		}
		st.Core.ReadOnly = opts.ReadOnly
		st.Core.Refresh()
	})

	outerAttrs := []s.Attr{
		s.Width(s.Fill),
		rad(7),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		s.Overflow(s.Clip),
	}
	if opts.FillHeight || opts.Height < 0 {
		outerAttrs = append(outerAttrs, s.Height(0), s.Grow(1), s.MinHeight(0))
	} else {
		h := opts.Height
		if h <= 0 {
			h = 260
		}
		outerAttrs = append(outerAttrs, s.Height(h))
	}

	toolbarBtn := func(label, aria string, active func() bool, onClick func()) {
		ui.ButtonBase().
			KeepFocus().
			Label(aria).
			Tooltip(aria).
			OnClick(onClick).
			Style(
				s.Height(20),
				s.Padding(0, 6),
				rad(3.5),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.BorderWidth(1),
				s.Dynamic(func() s.Attr {
					if active != nil && active() {
						return s.Of(
							s.Background(s.Palette.Accent.Alpha(0.16)),
							s.BorderColor(s.Palette.Accent),
							s.TextColor(s.Palette.Accent),
						)
					}
					return s.Of(
						s.Background(s.Palette.Background),
						s.BorderColor(s.Palette.Border),
						s.TextColor(s.Palette.TextMuted),
					)
				}),
				s.Hover(s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Text)),
				s.Cursor(s.CursorPointer),
				s.Shrink(0),
			).
			Children(func() {
				ui.Text(label).Style(s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Medium), s.SingleLine(true))
			})
	}

	return ui.Column().Label("nothing-code-editor").Style(outerAttrs...).Children(func() {
		if opts.ShowToolbar {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(28),
				s.Padding(0, 8),
				s.Gap(6),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Background(s.Palette.Surface),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
				s.Shrink(0),
			).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(6), s.MinWidth(0)).Children(func() {
					if opts.Title != "" {
						ui.Text(opts.Title).Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
					}
					ui.Dynamic(func() {
						lang := strings.TrimSpace(st.Language.Get())
						if lang == "" {
							lang = "TEXT"
						}
						ui.Text(strings.ToUpper(lang)).Style(
							s.Font("monospace"),
							s.FontSize(9.5),
							s.FontWeight(s.Semibold),
							s.TextColor(s.Palette.Accent),
							s.Background(s.Palette.Accent.Alpha(0.14)),
							s.Padding(1, 5),
							rad(3),
							s.Shrink(0),
						)
					})
				})

				ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Shrink(0)).Children(func() {
					if !opts.ReadOnly {
						toolbarBtn("Undo", "Undo (Ctrl+Z)", nil, func() {
							if !st.Core.Run(editor.Undo) && st.Core.Buffer != nil {
								st.Core.Buffer.Undo()
							}
						})
						toolbarBtn("Redo", "Redo (Ctrl+Shift+Z)", nil, func() {
							if !st.Core.Run(editor.Redo) && st.Core.Buffer != nil {
								st.Core.Buffer.Redo()
							}
						})
					}
					toolbarBtn("Find", "Find (Ctrl+F)", nil, func() {
						st.Core.Run(editor.Find)
					})
					if !opts.ReadOnly {
						toolbarBtn("Replace", "Find & Replace (Ctrl+H)", nil, func() {
							st.Core.Run(editor.FindReplace)
						})
					}
					toolbarBtn("Wrap", "Toggle Soft Wrap", st.SoftWrap.Get, func() {
						st.SoftWrap.Update(func(v bool) bool { return !v })
					})
					toolbarBtn("Lines", "Toggle Line Numbers", st.LineNumbers.Get, func() {
						st.LineNumbers.Update(func(v bool) bool { return !v })
					})
					toolbarBtn("Map", "Toggle Minimap", st.Minimap.Get, func() {
						st.Minimap.Update(func(v bool) bool { return !v })
					})

					ui.ButtonBase().
						KeepFocus().
						Label("Copy editor text").
						Tooltip("Copy to Clipboard").
						OnClick(func() {
							copyWithFeedback(st.Text(), copied, &copySeq, opts.OnCopy)
						}).
						Style(
							s.Height(20), s.Padding(0, 6), s.Gap(4), rad(3.5),
							s.Align(s.Center),
							s.Background(s.Palette.Background),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.Hover(s.BorderColor(s.Palette.Accent)),
							s.Cursor(s.CursorPointer), s.Shrink(0),
						).
						Children(func() {
							ui.Dynamic(func() {
								if copied.Get() {
									ui.Icon(svgCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Hex("#34d399")))
									ui.Text("Copied").Style(s.FontSize(10), s.TextColor(s.Hex("#34d399")))
								} else {
									ui.Icon(svgCopy).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
									ui.Text("Copy").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
								}
							})
						})
				})
			})
		}

		// Main Editor Surface + Optional GPU Minimap
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(0),
			s.Grow(1),
			s.MinWidth(0),
			s.MinHeight(0),
		).Children(func() {
			editor.View(st.Core).Style(
				s.Width(0),
				s.Grow(1),
				s.Height(s.Fill),
				s.MinWidth(0),
				s.MinHeight(0),
			)
			ui.Show(st.Minimap.Get, func() {
				ui.Box().Style(
					s.Width(74),
					s.Height(s.Fill),
					s.Shrink(0),
					s.BorderWidth(0, 0, 0, 1),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					editor.Minimap(st.Core).Style(s.Width(s.Fill), s.Height(s.Fill))
				})
			})
		})

		if opts.ShowStatusBar {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(23),
				s.Padding(0, 10),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(s.Palette.Border),
				s.Shrink(0),
			).Children(func() {
				ui.Text(func() string {
					pos := st.Core.CursorPos()
					sel := st.Core.SelectedText()
					if sel != "" {
						return fmt.Sprintf("Ln %d, Col %d · %d selected", pos.Line+1, pos.Col+1, len([]rune(sel)))
					}
					return fmt.Sprintf("Ln %d, Col %d", pos.Line+1, pos.Col+1)
				}).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.Accent), s.SingleLine(true))

				ui.Text(func() string {
					_ = st.Core.Version()
					_ = st.Revision.Get()
					ln, ch := CountLinesAndRunes(st.Text())
					mode := "UTF-8"
					if opts.ReadOnly {
						mode = "READ-ONLY"
					} else if st.IsDirty() {
						mode = "Modified · UTF-8"
					}
					return fmt.Sprintf("%d lines · %d chars · %s", ln, ch, mode)
				}).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
			})
		}
	})
}

// TextEditor mounts a reactive two-way signal-bound GPU code/text editor directly from
// a *ui.Signal[string], encapsulating buffer lifecycle, undo/redo, find/replace, syntax
// highlighting, and status bar metrics without requiring callers to manage *editor.State.
func TextEditor(value *ui.Signal[string], opts EditorOptions) ui.Element {
	if value == nil {
		value = ui.NewSignal("")
	}
	st := NewEditorState(value.Peek(), opts)
	onChg := opts.OnChange
	opts.OnChange = nil
	BindEditorSignal(st, value, onChg)
	return Editor(st, opts)
}
