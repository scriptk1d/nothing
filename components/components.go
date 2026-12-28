// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package components is an optional convenience barrel that re-exports the
// decoupled atomic UI primitive packages:
//   - github.com/scriptk1d/nothing/button
//   - github.com/scriptk1d/nothing/badge
//   - github.com/scriptk1d/nothing/card
//   - github.com/scriptk1d/nothing/code
//   - github.com/scriptk1d/nothing/input
//   - github.com/scriptk1d/nothing/feedback
//   - github.com/scriptk1d/nothing/loading
//   - github.com/scriptk1d/nothing/dialog
//   - github.com/scriptk1d/nothing/table
//   - github.com/scriptk1d/nothing/zoom
//
// For minimal binary size and zero transitive coupling, import the atomic
// subpackages directly.
package components

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/badge"
	"github.com/scriptk1d/nothing/button"
	"github.com/scriptk1d/nothing/card"
	"github.com/scriptk1d/nothing/code"
	"github.com/scriptk1d/nothing/dialog"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/input"
	"github.com/scriptk1d/nothing/loading"
	"github.com/scriptk1d/nothing/table"
	"github.com/scriptk1d/nothing/zoom"
)

// --- Badges & Tones (re-exported from package badge) ---

type BadgeTone = badge.Tone

const (
	ToneNeutral = badge.ToneNeutral
	ToneAccent  = badge.ToneAccent
	ToneSuccess = badge.ToneSuccess
	ToneWarning = badge.ToneWarning
	ToneDanger  = badge.ToneDanger
)

func StatusBadge(label string, tone BadgeTone) ui.Element {
	return badge.Status(label, tone)
}

func Avatar(initials string, tone BadgeTone, size float32) ui.Element {
	return badge.Avatar(initials, tone, size)
}

// --- Buttons (re-exported from package button) ---

func PrimaryButton[T ui.StringValue](label T, onClick func()) ui.Element {
	return button.Primary(label, onClick)
}

func PrimaryButtonSM[T ui.StringValue](label T, onClick func()) ui.Element {
	return button.PrimarySM(label, onClick)
}

func SecondaryButton[T ui.StringValue](label T, onClick func()) ui.Element {
	return button.Secondary(label, onClick)
}

func SecondaryButtonSM[T ui.StringValue](label T, onClick func()) ui.Element {
	return button.SecondarySM(label, onClick)
}

func DangerButton[T ui.StringValue](label T, onClick func()) ui.Element {
	return button.Danger(label, onClick)
}

func DangerButtonSM[T ui.StringValue](label T, onClick func()) ui.Element {
	return button.DangerSM(label, onClick)
}

func ChipButton(text, tip string, active bool, onClick func()) ui.Element {
	return button.Chip(text, tip, active, onClick)
}

func GhostIconButton(icon *ui.SVG, labelAndTip string, active bool, onClick func()) ui.Element {
	return button.GhostIcon(icon, labelAndTip, active, onClick)
}

func GhostPillButton(text, tip string, active bool, onClick func()) ui.Element {
	return button.GhostPill(text, tip, active, onClick)
}

func GhostIconTextPillButton(icon *ui.SVG, text, tip string, active bool, onClick func()) ui.Element {
	return button.GhostIconTextPill(icon, text, tip, active, onClick)
}

func LoadingButton(label string, variant button.Variant, size button.Size) ui.Element {
	return button.Loading(label, variant, size)
}

// --- Cards & Surfaces (re-exported from package card) ---

func Card(children func(), extraStyle ...s.Attr) ui.Element {
	return card.Card(children, extraStyle...)
}

func SectionHeader(icon *ui.SVG, title, subtitle string, trailing func()) ui.Element {
	return card.Header(icon, title, subtitle, trailing)
}

func Divider(label string) ui.Element {
	return card.Divider(label)
}

// --- Inputs & Form Controls (re-exported from package input & code) ---

type (
	SearchInputOptions   = input.SearchOptions
	TextInputOptions     = input.TextOptions
	PasswordInputOptions = input.PasswordOptions
	SwitchOptions        = input.SwitchOptions
	SegmentOption        = input.SegmentOption
	CodeEditorOptions    = code.EditorOptions
	CodeEditorState      = code.EditorState
)

func SearchInput(querySig *ui.Signal[string], opts SearchInputOptions) ui.Element {
	return input.Search(querySig, opts)
}

func TextInput(sig *ui.Signal[string], opts TextInputOptions) ui.Element {
	return input.Text(sig, opts)
}

func PasswordInput(sig *ui.Signal[string], opts PasswordInputOptions) ui.Element {
	return input.Password(sig, opts)
}

func ToggleSwitch(checked *ui.Signal[bool], label string, onChange func(bool)) ui.Element {
	return input.Switch(checked, label, onChange)
}

func ToggleSwitchWithOptions(checked *ui.Signal[bool], opts SwitchOptions) ui.Element {
	return input.SwitchWithOptions(checked, opts)
}

func Checkbox(checked *ui.Signal[bool], label string, onChange func(bool)) ui.Element {
	return input.Checkbox(checked, label, onChange)
}

func SegmentedControl(options []SegmentOption, active *ui.Signal[string], onChange func(string)) ui.Element {
	return input.Segmented(options, active, onChange)
}

func CodeEditor(st *CodeEditorState, opts CodeEditorOptions) ui.Element {
	return code.Editor(st, opts)
}

func TextEditor(sig *ui.Signal[string], opts CodeEditorOptions) ui.Element {
	return code.TextEditor(sig, opts)
}

// --- Feedback, Loading, Popovers & Empty States (re-exported from feedback & loading) ---

type (
	LoadingVariant        = loading.Variant
	LoadingOptions        = loading.Options
	LoadingBarOptions     = loading.BarOptions
	LoadingOverlayOptions = loading.OverlayOptions
)

func Alert(title, message string, tone BadgeTone, onDismiss func()) ui.Element {
	return feedback.Alert(title, message, feedback.Tone(tone), onDismiss)
}

func ProgressBar(percent float32, tone BadgeTone, label string) ui.Element {
	return feedback.Progress(percent, feedback.Tone(tone), label)
}

func IndeterminateProgressBar(tone BadgeTone, label string) ui.Element {
	return feedback.ProgressIndeterminate(feedback.Tone(tone), label)
}

func LoadingSpinner(opts ...LoadingOptions) ui.Element {
	return loading.Spinner(opts...)
}

func LoadingIndicator(variant LoadingVariant, opts ...LoadingOptions) ui.Element {
	return loading.Render(variant, opts...)
}

func LoadingBar(opts ...LoadingBarOptions) ui.Element {
	return loading.Bar(opts...)
}

func LoadingOverlay(active func() bool, title string, opts ...LoadingOverlayOptions) {
	loading.Overlay(active, title, opts...)
}

func InfoHelpPopover(title string, helpTextFn func() string) ui.Element {
	return feedback.InfoPopover(title, helpTextFn)
}

func RenderEmptyState(icon *ui.SVG, title, hint string, action func()) {
	feedback.EmptyState(icon, title, hint, action)
}

// --- Dialogs & Modals (re-exported from package dialog) ---

const ModalBackdropAlpha = dialog.BackdropAlpha

func ModalBackdropColor() s.Color {
	return dialog.BackdropColor()
}

func ApplyCompactDialogPanelStyle(panel ui.Element, preferredW float32) {
	dialog.ApplyPanelStyle(panel, preferredW)
}

// --- Tables (re-exported from package table) ---

func CycleSortColumn(sortBy *ui.Signal[string], sortDesc *ui.Signal[bool], colID string, defaultDesc bool) {
	table.CycleSort(sortBy, sortDesc, colID, defaultDesc)
}

func FormatSortArrow(activeCol, colID string, desc bool) string {
	return table.FormatSortArrow(activeCol, colID, desc)
}

func SortableHeaderCell(label, colID, activeCol string, desc bool, width float32, grow bool, alignEnd bool, onClick func()) ui.Element {
	return table.SortableHeader(label, colID, activeCol, desc, width, grow, alignEnd, onClick)
}

// --- Zoom Controller (re-exported from package zoom) ---

const (
	MinZoomPct     = zoom.MinPct
	MaxZoomPct     = zoom.MaxPct
	DefaultZoomPct = zoom.DefaultPct
)

var ZoomPresetSteps = zoom.PresetSteps

type ZoomController = zoom.Controller

func NewZoomController(initialPct int) *ZoomController {
	return zoom.New(initialPct)
}

func ZoomPresetStrings(currentRaw string) []string {
	return zoom.PresetStrings(currentRaw)
}

func BuildWindowPageOptions(enableDevTools bool) mygo.PageOptions {
	return zoom.BuildPageOptions(enableDevTools)
}

func ParseZoomPct(raw string) int {
	return zoom.ParsePct(raw)
}

func FormatZoomMultiplier(pct int) string {
	return zoom.FormatMultiplier(pct)
}
