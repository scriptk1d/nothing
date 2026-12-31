// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package form provides a zero-coupled declarative schema-driven form builder,
// live field validator, JSON state serializer, and multi-step validated wizard
// for MyGo desktop applications.
package form

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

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
	return max(0, base*(th.Radius/4.0))
}

func rad(base float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Radius(radPx(base))
	})
}

var (
	svgChevronDown = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6l4 4 4-4"/></svg>`))
	svgCheck = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5L6.5 11.5L12.5 4.5"/></svg>`))
	svgMinus = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M3.25 7.25h9.5v1.5h-9.5z"/></svg>`))
	svgPlus = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M7.25 2.5h1.5v4.75h4.75v1.5H8.75v4.75h-1.5V8.75H2.5v-1.5h4.75z"/></svg>`))
	svgEye = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M8 3C4.36 3 1.58 5.46.6 8c.98 2.54 3.76 5 7.4 5s6.42-2.46 7.4-5c-.98-2.54-3.76-5-7.4-5zm0 8.2A3.2 3.2 0 1 1 8 4.8a3.2 3.2 0 0 1 0 6.4zm0-5A1.8 1.8 0 1 0 8 9.8 1.8 1.8 0 0 0 8 6.2z"/></svg>`))
	svgEyeOff = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M2.22 1.72a.75.75 0 0 0-1.06 1.06l2.03 2.03C1.96 5.72 1.05 6.84.6 8c.98 2.54 3.76 5 7.4 5 1.48 0 2.83-.41 3.99-1.08l1.79 1.79a.75.75 0 1 0 1.06-1.06zM8 11.2A3.2 3.2 0 0 1 4.8 8c0-.53.13-1.03.36-1.47l1.15 1.15a1.8 1.8 0 0 0 2.01 2.01l1.15 1.15c-.44.23-.94.36-1.47.36zM8 3c-1.15 0-2.22.25-3.18.68l1.23 1.23A3.2 3.2 0 0 1 11.2 8c0 .69-.22 1.33-.59 1.85l1.88 1.88C13.79 10.74 14.82 9.45 15.4 8c-.98-2.54-3.76-5-7.4-5z"/></svg>`))
)

type smoothTween struct {
	from, to, shown float32
	start           time.Time
	turned          bool
}

func newSmoothTween(initial bool) *smoothTween {
	v := float32(0)
	if initial {
		v = 1
	}
	return &smoothTween{from: v, to: v, shown: v}
}

func (k *smoothTween) set(on bool) {
	to := float32(0)
	if on {
		to = 1
	}
	if to == k.to {
		return
	}
	k.from, k.to, k.turned = k.shown, to, true
}

func (k *smoothTween) at(p *ui.Painter, d time.Duration) float32 {
	if k.turned {
		k.turned, k.start = false, p.Now()
	}
	elapsed := p.Now().Sub(k.start)
	if k.from == k.to || elapsed >= d || p.ReduceMotion() {
		k.from, k.shown = k.to, k.to
		return k.to
	}
	f := float32(elapsed) / float32(d)
	if f < 0 {
		f = 0
	} else if f > 1 {
		f = 1
	}
	f = 1 - (1-f)*(1-f)*(1-f)
	p.AnimationFrame()
	k.shown = k.from + (k.to-k.from)*f
	return k.shown
}

// FieldKind selects the UI control rendered for a FieldSpec.
type FieldKind string

const (
	FieldText      FieldKind = "text"
	FieldPassword  FieldKind = "password"
	FieldNumber    FieldKind = "number"
	FieldSelect    FieldKind = "select"
	FieldSegmented FieldKind = "segmented"
	FieldSwitch    FieldKind = "switch"
	FieldSlider    FieldKind = "slider"
	FieldTextarea  FieldKind = "textarea"
)

// Choice defines one selectable option for FieldSelect or FieldSegmented.
type Choice struct {
	Key   string
	Label string
}

// FieldSpec declares one reactive form control, its default value, conditional visibility, and validation rules.
type FieldSpec struct {
	Key         string
	Label       string
	Description string
	Placeholder string
	Default     string
	Kind        FieldKind
	Choices     []Choice
	Min         float64
	Max         float64
	Step        float64
	Required    bool
	// VisibleWhen optionally hides the field (and skips its validation) when returning false.
	VisibleWhen func(values map[string]string) bool
	// Validate optionally returns a human-readable error message when val is invalid.
	Validate func(val string, values map[string]string) string
	// Render optionally replaces the built-in control widget for custom field types.
	Render func(st *State, f FieldSpec)
}

// Section groups related FieldSpecs into a card section or a Wizard step.
type Section struct {
	ID       string
	Title    string
	Subtitle string
	Fields   []FieldSpec
}

// Schema declares a complete multi-section form or multi-step wizard.
type Schema struct {
	Title       string
	Subtitle    string
	SubmitLabel string
	ResetLabel  string
	Sections    []Section
}

// State holds reactive field signals, live validation error signals, wizard step index, and dirty tracking.
type State struct {
	Schema       Schema
	ActiveStep   *ui.Signal[int]
	SubmittedMsg *ui.Signal[string]
	Revision     *ui.Signal[uint64]
	// ValidateOnBlur defers displaying field validation errors until a field loses focus or form submission (UI5-2).
	ValidateOnBlur bool

	fields    map[string]FieldSpec
	values    map[string]*ui.Signal[string]
	errors    map[string]*ui.Signal[string]
	defaults  map[string]string
	saved     map[string]string
	touched   map[string]bool
	submitted bool
}

// NewState constructs reactive signals for every FieldSpec in schema.
func NewState(schema Schema) *State {
	st := &State{
		Schema:       schema,
		ActiveStep:   ui.NewSignal(0),
		SubmittedMsg: ui.NewSignal(""),
		Revision:     ui.NewSignal(uint64(1)),
		fields:       make(map[string]FieldSpec),
		values:       make(map[string]*ui.Signal[string]),
		errors:       make(map[string]*ui.Signal[string]),
		defaults:     make(map[string]string),
		saved:        make(map[string]string),
		touched:      make(map[string]bool),
	}
	for _, sec := range schema.Sections {
		for _, f := range sec.Fields {
			if f.Key == "" {
				continue
			}
			st.fields[f.Key] = f
			st.defaults[f.Key] = f.Default
			st.saved[f.Key] = f.Default
			st.values[f.Key] = ui.NewSignal(f.Default)
			st.errors[f.Key] = ui.NewSignal("")
		}
	}
	return st
}

func (st *State) ensureInit() {
	if st == nil {
		return
	}
	if st.ActiveStep == nil {
		st.ActiveStep = ui.NewSignal(0)
	}
	if st.SubmittedMsg == nil {
		st.SubmittedMsg = ui.NewSignal("")
	}
	if st.Revision == nil {
		st.Revision = ui.NewSignal(uint64(1))
	}
	if st.fields == nil {
		st.fields = make(map[string]FieldSpec)
	}
	if st.values == nil {
		st.values = make(map[string]*ui.Signal[string])
	}
	if st.errors == nil {
		st.errors = make(map[string]*ui.Signal[string])
	}
	if st.defaults == nil {
		st.defaults = make(map[string]string)
	}
	if st.saved == nil {
		st.saved = make(map[string]string)
		for k, v := range st.defaults {
			st.saved[k] = v
		}
	}
	if st.touched == nil {
		st.touched = make(map[string]bool)
	}
}

func (st *State) bump() {
	if st != nil {
		st.ensureInit()
		st.Revision.Set(st.Revision.Peek() + 1)
	}
}

// Signal returns the underlying reactive string signal for key (creating one if unknown).
func (st *State) Signal(key string) *ui.Signal[string] {
	if st == nil {
		return ui.NewSignal("")
	}
	st.ensureInit()
	if sig, ok := st.values[key]; ok {
		return sig
	}
	sig := ui.NewSignal("")
	st.values[key] = sig
	st.errors[key] = ui.NewSignal("")
	return sig
}

// ErrorSignal returns the reactive validation error signal for key.
func (st *State) ErrorSignal(key string) *ui.Signal[string] {
	if st == nil {
		return ui.NewSignal("")
	}
	st.ensureInit()
	if sig, ok := st.errors[key]; ok {
		return sig
	}
	sig := ui.NewSignal("")
	st.errors[key] = sig
	return sig
}

// Get returns the current string value of key.
func (st *State) Get(key string) string {
	if st == nil {
		return ""
	}
	if sig, ok := st.values[key]; ok {
		return sig.Peek()
	}
	return ""
}

// Set updates key's value, re-runs single-field validation, and bumps Revision.
func (st *State) Set(key, val string) {
	if st == nil {
		return
	}
	st.Signal(key).Set(val)
	_ = st.ValidateField(key)
	st.bump()
}

// Bool parses key's value as a boolean (`"true"`, `"1"`, `"on"`).
func (st *State) Bool(key string) bool {
	v := strings.ToLower(strings.TrimSpace(st.Get(key)))
	return v == "true" || v == "1" || v == "yes" || v == "on"
}

// Int parses key's value as an integer, falling back to fallback on parse error.
func (st *State) Int(key string, fallback int) int {
	n, err := strconv.Atoi(strings.TrimSpace(st.Get(key)))
	if err != nil {
		return fallback
	}
	return n
}

// Values returns a non-reactive snapshot map of all field keys to their current string values.
func (st *State) Values() map[string]string {
	out := make(map[string]string, len(st.values))
	for k, sig := range st.values {
		out[k] = sig.Peek()
	}
	return out
}

func (st *State) valuesReactive() map[string]string {
	out := make(map[string]string, len(st.values))
	for k, sig := range st.values {
		out[k] = sig.Get()
	}
	return out
}

// MarkTouched marks field key as interacted with (typically on blur) for ValidateOnBlur mode (UI5-2).
func (st *State) MarkTouched(key string) {
	if st == nil || key == "" {
		return
	}
	st.ensureInit()
	st.touched[key] = true
}

// IsTouched reports whether key has been blurred or submitted.
func (st *State) IsTouched(key string) bool {
	if st == nil {
		return false
	}
	return st.submitted || st.touched[key]
}

// ShouldShowError reports whether key's validation error should currently be shown (UI5-2).
func (st *State) ShouldShowError(key string) bool {
	if st == nil {
		return false
	}
	if !st.ValidateOnBlur {
		return true
	}
	return st.IsTouched(key)
}

// MarkSaved snapshots the current field values as the clean persisted baseline so IsDirty returns false (UI5-5/UI5-6).
func (st *State) MarkSaved() {
	if st == nil {
		return
	}
	st.ensureInit()
	for k := range st.defaults {
		st.saved[k] = st.Get(k)
	}
	st.bump()
}

// IsDirty reports whether any field differs from its last saved baseline (initialized to schema Default).
func (st *State) IsDirty() bool {
	if st == nil {
		return false
	}
	st.ensureInit()
	for k := range st.defaults {
		base, ok := st.saved[k]
		if !ok {
			base = st.defaults[k]
		}
		if st.Get(k) != base {
			return true
		}
	}
	return false
}

// Reset restores all fields to their schema Default values and clears validation errors.
func (st *State) Reset() {
	if st == nil {
		return
	}
	st.ensureInit()
	for k, def := range st.defaults {
		st.Signal(k).Set(def)
		st.ErrorSignal(k).Set("")
		st.saved[k] = def
	}
	clear(st.touched)
	st.submitted = false
	st.ActiveStep.Set(0)
	st.SubmittedMsg.Set("")
	st.bump()
}

// ValidateField validates a single field against Required, numeric bounds, and custom Validate rules.
func (st *State) ValidateField(key string) bool {
	f, ok := st.fields[key]
	if !ok {
		return true
	}
	all := st.Values()
	if f.VisibleWhen != nil && !f.VisibleWhen(all) {
		st.ErrorSignal(key).Set("")
		return true
	}
	val := strings.TrimSpace(all[key])
	if f.Required && val == "" {
		st.ErrorSignal(key).Set(f.Label + " is required")
		return false
	}
	if (f.Kind == FieldNumber || f.Kind == FieldSlider) && val != "" {
		num, err := strconv.ParseFloat(val, 64)
		if err != nil {
			st.ErrorSignal(key).Set(f.Label + " must be a number")
			return false
		}
		if f.Min != 0 && f.Max == 0 {
			if num < f.Min {
				st.ErrorSignal(key).Set(fmt.Sprintf("%s must be at least %s", f.Label, strconv.FormatFloat(f.Min, 'f', -1, 64)))
				return false
			}
		} else if (f.Min != 0 || f.Max != 0) && (num < f.Min || num > f.Max) {
			st.ErrorSignal(key).Set(fmt.Sprintf("%s must be between %s and %s", f.Label, strconv.FormatFloat(f.Min, 'f', -1, 64), strconv.FormatFloat(f.Max, 'f', -1, 64)))
			return false
		}
	}
	if f.Validate != nil {
		if msg := strings.TrimSpace(f.Validate(val, all)); msg != "" {
			st.ErrorSignal(key).Set(msg)
			return false
		}
	}
	st.ErrorSignal(key).Set("")
	return true
}

// ValidateSection validates all visible fields inside sectionIdx.
func (st *State) ValidateSection(sectionIdx int) bool {
	if st == nil || sectionIdx < 0 || sectionIdx >= len(st.Schema.Sections) {
		return true
	}
	valid := true
	for _, f := range st.Schema.Sections[sectionIdx].Fields {
		if !st.ValidateField(f.Key) {
			valid = false
		}
	}
	st.bump()
	return valid
}

// ValidateAll validates all visible fields across every section in Schema.
func (st *State) ValidateAll() bool {
	if st == nil {
		return true
	}
	st.submitted = true
	valid := true
	for i := range st.Schema.Sections {
		if !st.ValidateSection(i) {
			valid = false
		}
	}
	return valid
}

// ExportJSON serializes all current form values into formatted JSON.
func (st *State) ExportJSON() ([]byte, error) {
	return json.MarshalIndent(st.Values(), "", "  ")
}

// ImportJSON populates matching form field keys from a JSON object.
func (st *State) ImportJSON(raw []byte) error {
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return err
	}
	for k, v := range parsed {
		if _, exists := st.fields[k]; exists {
			st.Signal(k).Set(fmt.Sprintf("%v", v))
			st.ErrorSignal(k).Set("")
		}
	}
	st.bump()
	return nil
}

// RenderOptions configures single-page categorized form rendering.
type RenderOptions struct {
	OnSubmit func(values map[string]string)
	// OnSubmitErr optionally handles submission with error feedback while preserving user input (UI5-4).
	OnSubmitErr func(values map[string]string) error
	OnReset     func()
}

// Render mounts all sections of st.Schema as a responsive categorized settings/dialog form.
func Render(st *State, opts RenderOptions) ui.Element {
	if st == nil {
		st = NewState(SampleEndpointSchema())
	}
	submitLbl := st.Schema.SubmitLabel
	if submitLbl == "" {
		submitLbl = "Save Configuration"
	}
	resetLbl := st.Schema.ResetLabel
	if resetLbl == "" {
		resetLbl = "Reset Defaults"
	}

	return ui.Column().Label("schema-form").Style(
		s.Width(s.Fill),
		s.Gap(12),
	).Children(func() {
		for sIdx := range st.Schema.Sections {
			sec := st.Schema.Sections[sIdx]
			renderSectionCard(st, sec)
		}

		ui.Row().Style(
			s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8),
		).Children(func() {
			ui.Dynamic(func() {
				_ = st.Revision.Get()
				msg := st.SubmittedMsg.Get()
				col := s.Palette.TextMuted
				if strings.HasPrefix(msg, "Validation") || strings.HasPrefix(msg, "Submit failed") {
					col = s.Hex("#f43f5e")
				} else if msg != "" {
					col = s.Hex("#34d399")
				}
				if msg == "" {
					if st.IsDirty() {
						msg = "Unsaved changes"
					} else {
						msg = "All fields in sync with defaults"
					}
				}
				ui.Text(msg).Style(s.FontSize(10.5), s.TextColor(col), s.SingleLine(true))
			})

			ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
				formBtn(resetLbl, "form-reset", false, func() {
					st.Reset()
					if opts.OnReset != nil {
						opts.OnReset()
					}
				})
				formBtn(submitLbl, "form-submit", true, func() {
					if !st.ValidateAll() {
						st.SubmittedMsg.Set("Validation failed: fix highlighted fields")
						return
					}
					vals := st.Values()
					if opts.OnSubmitErr != nil {
						if err := opts.OnSubmitErr(vals); err != nil {
							st.SubmittedMsg.Set("Submit failed: " + err.Error())
							return
						}
					}
					st.MarkSaved()
					st.SubmittedMsg.Set("Saved configuration successfully")
					if opts.OnSubmit != nil {
						opts.OnSubmit(vals)
					}
				})
			})
		})
	})
}

// WizardOptions configures step-by-step Wizard rendering where each Section is one gated step.
type WizardOptions struct {
	OnFinish func(values map[string]string)
}

// RenderWizard mounts st.Schema as a multi-step wizard that validates the current step before advancing.
func RenderWizard(st *State, opts WizardOptions) ui.Element {
	if st == nil {
		st = NewState(SampleEndpointSchema())
	}
	numSteps := len(st.Schema.Sections)
	if numSteps == 0 {
		return ui.Box()
	}

	return ui.Column().Label("schema-wizard").Style(
		s.Width(s.Fill),
		s.Gap(12),
	).Children(func() {
		// Step progress rail
		ui.Dynamic(func() {
			curStep := st.ActiveStep.Get()
			ui.Row().Style(
				s.Width(s.Fill), s.Padding(8, 10), s.Gap(8), rad(6),
				s.Align(s.Center), s.Background(s.Palette.Surface),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			).Children(func() {
				for idx, sec := range st.Schema.Sections {
					i := idx
					active := i == curStep
					done := i < curStep
					badgeBg := s.Palette.Background
					badgeFg := s.Palette.TextMuted
					badgeBd := s.Palette.Border
					if active {
						badgeBg = s.Palette.Accent
						badgeFg = s.Hex("#ffffff")
						badgeBd = s.Palette.Accent
					} else if done {
						badgeBg = s.Hex("#34d399").Alpha(0.18)
						badgeFg = s.Hex("#34d399")
						badgeBd = s.Hex("#34d399")
					}
					if i > 0 {
						ui.Box().Style(s.Grow(1), s.Height(1), s.Background(s.Palette.Border))
					}
					ui.ButtonBase().
						Label(sec.Title).
						Disabled(i > curStep).
						OnClick(func() {
							if i < st.ActiveStep.Peek() {
								st.ActiveStep.Set(i)
							}
						}).
						Style(s.Direction(s.Horizontal), s.Align(s.Center), s.Gap(6), s.Cursor(s.CursorPointer)).
						Children(func() {
							ui.Box().Style(
								s.Width(24), s.Height(24), rad(12),
								s.Align(s.Center), s.Justify(s.Center),
								s.Background(badgeBg), s.BorderWidth(1), s.BorderColor(badgeBd),
							).Children(func() {
								lbl := strconv.Itoa(i + 1)
								if done {
									lbl = "ok"
								}
								ui.Text(lbl).Style(s.Font("monospace"), s.FontSize(9.5), s.FontWeight(s.Bold), s.TextColor(badgeFg))
							})
							ui.Text(sec.Title).Style(
								s.FontSize(11), s.FontWeight(s.Semibold),
								s.TextColor(func() s.Color {
									if active {
										return s.Palette.Text
									}
									return s.Palette.TextMuted
								}()),
								s.SingleLine(true),
							)
						})
				}
			})
		})

		// Active step body
		ui.Dynamic(func() {
			step := st.ActiveStep.Get()
			if step < 0 {
				step = 0
			} else if step >= numSteps {
				step = numSteps - 1
			}
			renderSectionCard(st, st.Schema.Sections[step])
		})

		// Wizard navigation footer
		ui.Dynamic(func() {
			step := st.ActiveStep.Get()
			isLast := step >= numSteps-1
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
				ui.Text(func() string { return st.SubmittedMsg.Get() }).Style(
					s.FontSize(10.5), s.TextColor(s.Palette.Accent), s.SingleLine(true),
				)
				ui.Row().Style(s.Gap(6), s.Align(s.Center)).Children(func() {
					if step > 0 {
						formBtn("Back", "wizard-back", false, func() {
							st.ActiveStep.Set(step - 1)
						})
					}
					if !isLast {
						formBtn("Next Step", "wizard-next", true, func() {
							if st.ValidateSection(step) {
								st.SubmittedMsg.Set("")
								st.ActiveStep.Set(step + 1)
							} else {
								st.SubmittedMsg.Set("Complete required fields before continuing")
							}
						})
					} else {
						finishLbl := st.Schema.SubmitLabel
						if finishLbl == "" {
							finishLbl = "Finish"
						}
						formBtn(finishLbl, "wizard-finish", true, func() {
							if st.ValidateAll() {
								st.SubmittedMsg.Set("Completed wizard")
								if opts.OnFinish != nil {
									opts.OnFinish(st.Values())
								}
							} else {
								st.SubmittedMsg.Set("Fix validation errors before finishing")
							}
						})
					}
				})
			})
		})
	})
}

func renderSectionCard(st *State, sec Section) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Padding(12, 14),
		s.Gap(10),
		rad(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		if sec.Title != "" {
			ui.Column().Style(s.Gap(2)).Children(func() {
				ui.Text(sec.Title).Style(s.FontSize(12.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
				if sec.Subtitle != "" {
					ui.Text(sec.Subtitle).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
				}
			})
		}

		// Stably mount unconditional fields and wrap ONLY conditional fields in ui.Show
		// so typing in any text/number/textarea field never remounts sibling or focused inputs!
		ui.Column().Style(s.Width(s.Fill), s.Gap(9)).Children(func() {
			for _, fieldItem := range sec.Fields {
				f := fieldItem
				if f.VisibleWhen != nil {
					ui.Show(func() bool {
						return f.VisibleWhen(st.valuesReactive())
					}, func() {
						renderFieldControl(st, f)
					})
				} else {
					renderFieldControl(st, f)
				}
			}
		})
	})
}

func renderFormSwitch(st *State, f FieldSpec, sig *ui.Signal[string]) {
	boolSig := ui.NewSignal(strings.EqualFold(sig.Peek(), "true"))
	ui.Watch(sig.Get, func(v, _ string) {
		want := strings.EqualFold(v, "true")
		if boolSig.Peek() != want {
			boolSig.Set(want)
		}
	})

	el := ui.SwitchBase(boolSig).
		Label("form-field:"+f.Key).
		FocusRing(false).
		OnChange(func() {
			if boolSig.Peek() {
				st.Set(f.Key, "true")
			} else {
				st.Set(f.Key, "false")
			}
		}).
		Style(
			s.Direction(s.Horizontal),
			s.Align(s.Center),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		)

	tw := newSmoothTween(boolSig.Peek())
	el.Children(func() {
		track := ui.Box().
			Style(
				s.Width(36),
				s.Height(20),
				s.Shrink(0),
			).
			Draw(func(p *ui.Painter, r ui.Rect) {
				t := p.Theme()
				pos := tw.at(p, 140*time.Millisecond)
				offCol := t.Resolve(t.BorderStrong)
				if offCol.A == 0 {
					offCol = t.Resolve(t.Border).Mix(t.Resolve(t.Text), 0.18)
				}
				onCol := t.Resolve(t.Accent)
				trackCol := offCol.Mix(onCol, pos)

				const inset = float32(2)
				d := r.H - inset*2
				radius := r.H * 0.5
				knobRad := d * 0.5
				ringRad := radius + 2
				if t.Radius <= 0 {
					radius, knobRad, ringRad = 0, 0, 0
				}
				p.Fill(r, trackCol, radius)
				if pos < 0.99 {
					p.Border(r, t.Resolve(t.BorderStrong).Alpha((1-pos)*0.55), 1, radius)
				}
				if el.FocusVisible() {
					p.Border(ui.Rect{X: r.X - 2, Y: r.Y - 2, W: r.W + 4, H: r.H + 4}, onCol.Alpha(0.75), 1.8, ringRad)
				}
				travel := max(0, r.W-r.H)
				kx := r.X + inset + pos*travel
				ky := r.Y + inset
				knob := ui.Rect{X: kx, Y: ky, W: d, H: d}
				p.Shadow(knob, knobRad, 0, 1, 2.5, 0, s.RGBA(0, 0, 0, 0.28))
				p.Fill(knob, s.RGB(255, 255, 255), knobRad)
			})
		ui.Effect(func() {
			tw.set(boolSig.Get())
			_ = el.FocusVisible()
			if c := ui.Current(); c != nil {
				_ = c.Theme()
			}
			track.Repaint()
		})
	})
}

func renderFieldControl(st *State, f FieldSpec) {
	sig := st.Signal(f.Key)
	errSig := st.ErrorSignal(f.Key)

	if f.Kind == FieldSwitch {
		ui.Row().Style(
			s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10),
		).Children(func() {
			ui.Column().Style(s.Gap(1), s.MinWidth(0), s.Grow(1)).Children(func() {
				ui.Text(f.Label).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
				if f.Description != "" {
					ui.Text(f.Description).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				}
			})
			renderFormSwitch(st, f, sig)
		})
		return
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			lbl := f.Label
			if f.Required {
				lbl += " *"
			}
			ui.Text(lbl).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			if f.Description != "" {
				ui.Text(f.Description).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
			}
		})

		if f.Render != nil {
			f.Render(st, f)
			return
		}
		switch f.Kind {
		case FieldSegmented:
			ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Wrap(true)).Children(func() {
				for _, choiceItem := range f.Choices {
					ch := choiceItem
					ui.ButtonBase().
						Label("form-choice:"+f.Key+":"+ch.Key).
						Checked(func() bool { return sig.Get() == ch.Key }).
						OnClick(func() {
							st.Set(f.Key, ch.Key)
						}).
						Style(
							s.Height(26), s.Padding(0, 10), rad(5),
							s.Align(s.Center), s.Justify(s.Center),
							s.BorderWidth(1),
							s.Hover(s.BorderColor(s.Palette.Accent)),
							s.Cursor(s.CursorPointer),
							s.Dynamic(func() s.Attr {
								if sig.Get() == ch.Key {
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
						).
						Children(func() {
							ui.Text(ch.Label).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.SingleLine(true))
						})
				}
			})

		case FieldSelect:
			parts := ui.SelectBase(sig)
			parts.Trigger.
				Label("form-field:"+f.Key).
				OnChange(func() {
					_ = st.ValidateField(f.Key)
					st.bump()
				}).
				Style(
					s.Width(s.Fill), s.Height(28), s.Padding(0, 9), s.Gap(6), rad(5),
					s.Align(s.Center), s.Justify(s.SpaceBetween),
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
					s.Hover(s.BorderColor(s.Palette.BorderStrong)),
					s.Focused(s.BorderColor(s.Palette.Accent)),
					s.Cursor(s.CursorPointer),
				).
				Children(func() {
					ui.Dynamic(func() {
						cur := sig.Get()
						display := cur
						for _, ch := range f.Choices {
							if ch.Key == cur {
								display = ch.Label
								break
							}
						}
						if display == "" {
							display = "Select..."
						}
						ui.Text(display).Style(
							s.Grow(1), s.MinWidth(0), s.FontSize(11.5),
							s.TextColor(s.Palette.Text), s.SingleLine(true),
						)
						ui.Icon(svgChevronDown).Style(
							s.Width(11), s.Height(11), s.TextColor(s.Palette.TextMuted), s.Shrink(0),
						)
					})
				})
			parts.Popup(func(panel ui.Element) {
				panel.Style(
					s.MinWidth(216), s.MaxHeight(240), s.Padding(4), rad(6),
					s.Background(s.Palette.Surface),
					s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
					s.Shadow(s.BoxShadow{Y: 8, Blur: 22, Color: s.RGBA(0, 0, 0, 0.36)}),
					s.Overflow(s.Scroll),
				)
				ui.Column().Style(s.Width(s.Fill), s.Gap(2)).Children(func() {
					for _, choiceItem := range f.Choices {
						ch := choiceItem
						parts.Item(ch.Key).
							Label("form-choice:"+f.Key+":"+ch.Key).
							Style(
								s.Width(s.Fill), s.Height(26), s.Padding(0, 8), s.Gap(6),
								rad(4), s.Align(s.Center), s.Justify(s.SpaceBetween),
								s.Dynamic(func() s.Attr {
									if sig.Get() == ch.Key {
										return s.Background(s.Palette.Accent.Alpha(0.14))
									}
									return s.Background(s.Transparent)
								}),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.Focused(s.Background(s.Palette.SurfaceHover)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Dynamic(func() {
									isSel := sig.Get() == ch.Key
									fg := s.Palette.Text
									if isSel {
										fg = s.Palette.Accent
									}
									ui.Text(ch.Label).Style(s.Grow(1), s.FontSize(11.5), s.TextColor(fg), s.SingleLine(true))
									if isSel {
										ui.Icon(svgCheck).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Accent))
									}
								})
							})
					}
				})
			})

		case FieldSlider:
			minV, maxV := f.Min, f.Max
			if maxV <= minV {
				minV, maxV = 0, 100
			}
			stepV := f.Step
			valSig := ui.NewSignal(func() float64 {
				if v, err := strconv.ParseFloat(strings.TrimSpace(sig.Peek()), 64); err == nil {
					return max(minV, min(maxV, v))
				}
				return minV
			}())
			ui.Watch(sig.Get, func(raw, _ string) {
				if v, err := strconv.ParseFloat(strings.TrimSpace(raw), 64); err == nil {
					clamped := max(minV, min(maxV, v))
					if math.Abs(valSig.Peek()-clamped) > 1e-6 {
						valSig.Set(clamped)
					}
				}
			})
			formatVal := func(v float64) string {
				if stepV >= 1 || (stepV == 0 && math.Floor(v) == v) {
					return strconv.FormatInt(int64(math.Round(v)), 10)
				}
				return strconv.FormatFloat(v, 'f', 2, 64)
			}
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(10)).Children(func() {
				var sl ui.Element
				if stepV > 0 {
					sl = ui.StepSlider(valSig, minV, maxV, stepV)
				} else {
					sl = ui.Slider(valSig, minV, maxV)
				}
				sl.Label("form-field:"+f.Key).
					OnChange(func() {
						st.Set(f.Key, formatVal(valSig.Peek()))
					}).
					Style(s.Grow(1), s.MinWidth(80))
				ui.Text(func() string {
					return formatVal(valSig.Get())
				}).Style(
					s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Accent),
					s.Background(s.Palette.Background), s.Padding(2, 6), rad(4),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border), s.Shrink(0),
				)
			})

		case FieldNumber:
			step := f.Step
			if step <= 0 {
				step = 1
			}
			nudge := func(delta float64) {
				cur, err := strconv.ParseFloat(strings.TrimSpace(sig.Peek()), 64)
				if err != nil {
					cur = f.Min
				}
				next := cur + delta
				if f.Min != 0 && f.Max == 0 {
					next = max(f.Min, next)
				} else if f.Min != 0 || f.Max != 0 {
					next = max(f.Min, min(f.Max, next))
				}
				var formatted string
				if math.Floor(step) == step && math.Floor(next) == next {
					formatted = strconv.FormatInt(int64(math.Round(next)), 10)
				} else {
					formatted = strconv.FormatFloat(next, 'f', -1, 64)
				}
				st.Set(f.Key, formatted)
			}
			var inp *ui.TextInputElement
			ui.Row().
				OnClick(func() {
					if inp != nil {
						inp.Focus()
					}
				}).
				Style(
					s.Width(s.Fill), s.Height(28), s.Padding(0, 4, 0, 9), s.Gap(4),
					s.Align(s.Center), rad(5), s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.FocusWithin(s.BorderColor(s.Palette.Accent)),
					s.Dynamic(func() s.Attr {
						if errSig.Get() != "" {
							return s.BorderColor(s.Hex("#f43f5e"))
						}
						return s.BorderColor(s.Palette.Border)
					}),
				).Children(func() {
				inp = ui.TextInputBase(sig).
					OnChange(func() {
						_ = st.ValidateField(f.Key)
						st.bump()
					})
				if f.Placeholder != "" {
					inp.Placeholder(f.Placeholder)
				}
				inp.Label("form-field:" + f.Key)
				inp.Style(
					s.Grow(1), s.Basis(0), s.MinWidth(0),
					s.Font("monospace"), s.FontSize(11.5), s.TextColor(s.Palette.Text),
					s.BorderWidth(0), s.Background(s.Transparent), s.Padding(2, 0),
				)
				inp.FocusRing(false)

				stepBtn := func(lbl string, ic *ui.SVG, delta float64) {
					ui.ButtonBase().
						KeepFocus().
						Label(lbl).
						OnClick(func() { nudge(delta) }).
						Style(
							s.Width(24), s.Height(24), rad(4),
							s.Align(s.Center), s.Justify(s.Center),
							s.Background(s.Palette.Surface),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.TextColor(s.Palette.TextMuted),
							s.Hover(s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Text)),
							s.Cursor(s.CursorPointer), s.Shrink(0),
						).
						Children(func() {
							ui.Icon(ic).Style(s.Width(10), s.Height(10))
						})
				}
				stepBtn("Decrease "+f.Label, svgMinus, -step)
				stepBtn("Increase "+f.Label, svgPlus, step)
			})

		case FieldPassword:
			revealSig := ui.NewSignal(false)
			var inp *ui.TextInputElement
			ui.Row().
				OnClick(func() {
					if inp != nil {
						inp.Focus()
					}
				}).
				Style(
					s.Width(s.Fill), s.Height(28), s.Padding(0, 6, 0, 9), s.Gap(6),
					s.Align(s.Center), rad(5), s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.FocusWithin(s.BorderColor(s.Palette.Accent)),
					s.Dynamic(func() s.Attr {
						if errSig.Get() != "" {
							return s.BorderColor(s.Hex("#f43f5e"))
						}
						return s.BorderColor(s.Palette.Border)
					}),
				).Children(func() {
				inp = ui.TextInputBase(sig).
					Password(func() bool { return !revealSig.Get() }).
					OnChange(func() {
						_ = st.ValidateField(f.Key)
						st.bump()
					})
				if f.Placeholder != "" {
					inp.Placeholder(f.Placeholder)
				}
				inp.Label("form-field:" + f.Key)
				inp.Style(
					s.Grow(1), s.Basis(0), s.MinWidth(0), s.FontSize(11.5), s.TextColor(s.Palette.Text),
					s.BorderWidth(0), s.Background(s.Transparent), s.Padding(2, 0),
				)
				inp.FocusRing(false)

				ui.ButtonBase().
					KeepFocus().
					Label("Toggle password visibility").
					OnClick(func() { revealSig.Update(func(v bool) bool { return !v }) }).
					Style(
						s.Width(24), s.Height(24), rad(4),
						s.Align(s.Center), s.Justify(s.Center),
						s.TextColor(s.Palette.TextMuted),
						s.Hover(s.TextColor(s.Palette.Text), s.Background(s.Palette.SurfaceHover)),
						s.Cursor(s.CursorPointer), s.Shrink(0),
					).
					Children(func() {
						ui.Dynamic(func() {
							ic := svgEyeOff
							if revealSig.Get() {
								ic = svgEye
							}
							ui.Icon(ic).Style(s.Width(11.5), s.Height(11.5))
						})
					})
			})

		case FieldTextarea:
			ta := ui.TextAreaBase(sig).
				OnChange(func() {
					_ = st.ValidateField(f.Key)
					st.bump()
				})
			if f.Placeholder != "" {
				ta.Placeholder(f.Placeholder)
			}
			ta.Label("form-field:" + f.Key)
			ta.Style(
				s.Width(s.Fill), s.Height(68), s.Padding(7, 9), rad(5),
				s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.Dynamic(func() s.Attr {
					if errSig.Get() != "" {
						return s.BorderColor(s.Hex("#f43f5e"))
					}
					return s.BorderColor(s.Palette.Border)
				}),
			)

		default:
			inp := ui.TextInputBase(sig).
				OnChange(func() {
					_ = st.ValidateField(f.Key)
					st.bump()
				})
			inp.OnFocus(func(in bool) {
				if !in {
					st.MarkTouched(f.Key)
					_ = st.ValidateField(f.Key)
					st.bump()
				}
			})
			if f.Placeholder != "" {
				inp.Placeholder(f.Placeholder)
			}
			inp.Label("form-field:" + f.Key)
			inp.Style(
				s.Width(s.Fill), s.Height(28), s.Padding(0, 9), rad(5),
				s.FontSize(11.5), s.TextColor(s.Palette.Text),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.Dynamic(func() s.Attr {
					if errSig.Get() != "" {
						return s.BorderColor(s.Hex("#f43f5e"))
					}
					return s.BorderColor(s.Palette.Border)
				}),
			)
		}

		ui.Dynamic(func() {
			_ = st.Revision.Get()
			if msg := errSig.Get(); msg != "" && st.ShouldShowError(f.Key) {
				ui.Text(msg).Style(s.FontSize(10), s.TextColor(s.Hex("#f43f5e")))
			}
		})
	})
}

func formBtn(text, label string, primary bool, onClick func()) {
	bg := s.Palette.Background
	bd := s.Palette.Border
	fg := s.Palette.Text
	if primary {
		bg = s.Palette.Accent
		bd = s.Palette.Accent
		fg = s.Hex("#ffffff")
	}
	ui.ButtonBase().
		Label(label).
		OnClick(onClick).
		Style(
			s.Height(28), s.Padding(0, 12), rad(5),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(bd),
			s.Cursor(s.CursorPointer),
		).
		Children(func() {
			ui.Text(text).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(fg), s.SingleLine(true))
		})
}

// SampleEndpointSchema returns a 3-step validated service endpoint deployment schema
// demonstrating conditional VisibleWhen fields, numeric range checks, and custom validators.
func SampleEndpointSchema() Schema {
	return Schema{
		Title:       "Service Deployment Profile",
		Subtitle:    "Declarative schema-driven form & validated 3-step wizard",
		SubmitLabel: "Deploy Profile",
		Sections: []Section{
			{
				ID:       "identity",
				Title:    "1. Endpoint Identity",
				Subtitle: "Service name, protocol driver, and listen port",
				Fields: []FieldSpec{
					{
						Key: "service_name", Label: "Service Name", Required: true,
						Placeholder: "edge-api-gateway", Default: "edge-api-gateway",
						Kind: FieldText, Description: "DNS-safe lowercase identifier",
						Validate: func(val string, _ map[string]string) string {
							if strings.ContainsAny(val, " \t/") {
								return "Service Name cannot contain spaces or slashes"
							}
							return ""
						},
					},
					{
						Key: "protocol", Label: "Transport Protocol", Kind: FieldSegmented,
						Default: "https",
						Choices: []Choice{
							{Key: "https", Label: "HTTPS / H3"},
							{Key: "grpc", Label: "gRPC"},
							{Key: "tcp", Label: "Raw TCP"},
						},
					},
					{
						Key: "port", Label: "Listen Port", Kind: FieldNumber, Required: true,
						Default: "8443", Min: 1, Max: 65535, Description: "1 - 65535",
					},
				},
			},
			{
				ID:       "security",
				Title:    "2. Security & Upstream Proxy",
				Subtitle: "Conditional TLS & proxy fields driven by VisibleWhen",
				Fields: []FieldSpec{
					{
						Key: "tls_enabled", Label: "Enable Mutual TLS (mTLS)", Kind: FieldSwitch,
						Default: "true", Description: "Require client certificate verification",
					},
					{
						Key: "cert_cn", Label: "Allowed Client Common Name", Kind: FieldText,
						Default: "*.internal.svc", Required: true,
						VisibleWhen: func(v map[string]string) bool {
							return strings.EqualFold(v["tls_enabled"], "true")
						},
					},
					{
						Key: "route_mode", Label: "Upstream Routing", Kind: FieldSegmented,
						Default: "direct",
						Choices: []Choice{
							{Key: "direct", Label: "Direct"},
							{Key: "proxy", Label: "SOCKS5 Proxy"},
						},
					},
					{
						Key: "proxy_addr", Label: "SOCKS5 Proxy Address", Kind: FieldText,
						Placeholder: "10.0.0.10:1080", Default: "10.0.0.10:1080", Required: true,
						VisibleWhen: func(v map[string]string) bool {
							return v["route_mode"] == "proxy"
						},
					},
				},
			},
			{
				ID:       "notes",
				Title:    "3. Rollout Notes",
				Subtitle: "Optional deployment annotations",
				Fields: []FieldSpec{
					{
						Key: "notes", Label: "Change Summary", Kind: FieldTextarea,
						Default: "Canary 25% -> 100% rollout with automatic healthcheck rollback.",
					},
				},
			},
		},
	}
}
