// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package code

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// Low-level GPU editor buffer, state, theme, and interactive diff primitives
// re-exported as zero-overhead Go type aliases so applications building custom
// editor chrome or editable side-by-side diffs never need to import mygo/ui/editor.
type (
	Buffer      = editor.Buffer
	State       = editor.State
	Theme       = editor.Theme
	Font        = editor.Font
	Language    = editor.Language
	Snapshot    = editor.Snapshot
	Change      = editor.Change
	Edit        = editor.Edit
	Pos         = editor.Pos
	Range       = editor.Range
	Selection   = editor.Selection
	LineNumbers = editor.LineNumbers
	DiffState   = editor.DiffState
	DiffLayout  = editor.DiffLayout
	DiffHunk    = editor.DiffHunk
	FilePatch   = editor.FilePatch
)

const (
	LineNumbersOn       = editor.LineNumbersOn
	LineNumbersOff      = editor.LineNumbersOff
	LineNumbersRelative = editor.LineNumbersRelative

	DiffSplit   = editor.DiffSplit
	DiffUnified = editor.DiffUnified
)

// NewBuffer constructs a new GPU text/code editor buffer initialized with text.
func NewBuffer(text string) *Buffer { return editor.NewBuffer(text) }

// LanguageFor resolves a syntax-highlighting Language definition from filename.
func LanguageFor(filename string) *Language { return editor.LanguageFor(filename) }

// LanguageForText resolves a syntax-highlighting Language from filename and content heuristics.
func LanguageForText(filename, text string) *Language { return editor.LanguageForText(filename, text) }

// LanguageNamed resolves a syntax-highlighting Language by canonical name.
func LanguageNamed(name string) *Language { return editor.LanguageNamed(name) }

// Languages returns all built-in syntax-highlighting Language definitions.
func Languages() []*Language { return editor.Languages() }

// View mounts a raw GPU code editor element backed by st.
func View(st *State) ui.Element { return editor.View(st) }

// DiffView mounts an interactive Unified or Split GPU diff editor element backed by d.
func DiffView(d *DiffState) ui.Element { return editor.DiffView(d) }

// Minimap mounts a GPU minimap overview linked to st.
func Minimap(st *State) ui.Element { return editor.Minimap(st) }
