// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package form provides a zero-coupled declarative schema-driven form builder,
// live field validator, JSON state serializer, and multi-step validated wizard
// for MyGo desktop applications.
package form

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

	fields   map[string]FieldSpec
	values   map[string]*ui.Signal[string]
	errors   map[string]*ui.Signal[string]
	defaults map[string]string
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
	}
	for _, sec := range schema.Sections {
		for _, f := range sec.Fields {
			if f.Key == "" {
				continue
			}
			st.fields[f.Key] = f
			st.defaults[f.Key] = f.Default
			st.values[f.Key] = ui.NewSignal(f.Default)
			st.errors[f.Key] = ui.NewSignal("")
		}
	}
	return st
}

func (st *State) bump() {
	if st != nil {
		st.Revision.Set(st.Revision.Peek() + 1)
	}
}

// Signal returns the underlying reactive string signal for key (creating one if unknown).
func (st *State) Signal(key string) *ui.Signal[string] {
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

// Values returns a snapshot map of all field keys to their current string values (tracking signal reads when reactive is true).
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

// IsDirty reports whether any field differs from its schema Default value.
func (st *State) IsDirty() bool {
	if st == nil {
		return false
	}
	for k, def := range st.defaults {
		if st.Get(k) != def {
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
	for k, def := range st.defaults {
		st.Signal(k).Set(def)
		st.ErrorSignal(k).Set("")
	}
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
	if f.Kind == FieldNumber && val != "" {
		num, err := strconv.ParseFloat(val, 64)
		if err != nil {
			st.ErrorSignal(key).Set(f.Label + " must be a number")
			return false
		}
		if (f.Min != 0 || f.Max != 0) && (num < f.Min || num > f.Max) {
			st.ErrorSignal(key).Set(fmt.Sprintf("%s must be between %.0f and %.0f", f.Label, f.Min, f.Max))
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
	OnReset  func()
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
				if strings.HasPrefix(msg, "Validation") {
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
				s.Width(s.Fill), s.Padding(8, 10), s.Gap(8), s.Radius(6),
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
					ui.Row().
						OnClick(func() {
							if i < st.ActiveStep.Peek() {
								st.ActiveStep.Set(i)
							}
						}).
						Style(s.Align(s.Center), s.Gap(6), s.Cursor(s.CursorPointer)).
						Children(func() {
							ui.Box().Style(
								s.Width(20), s.Height(20), s.Radius(10),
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
		s.Radius(8),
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

		ui.Dynamic(func() {
			vals := st.valuesReactive()
			ui.Column().Style(s.Width(s.Fill), s.Gap(9)).Children(func() {
				for _, fieldItem := range sec.Fields {
					f := fieldItem
					if f.VisibleWhen != nil && !f.VisibleWhen(vals) {
						continue
					}
					renderFieldControl(st, f)
				}
			})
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
			ui.Dynamic(func() {
				on := strings.EqualFold(sig.Get(), "true")
				bg := s.Palette.Background
				bd := s.Palette.BorderStrong
				knobX := float32(2)
				if on {
					bg = s.Palette.Accent
					bd = s.Palette.Accent
					knobX = 16
				}
				ui.ButtonBase().
					Label("form-field:"+f.Key).
					OnClick(func() {
						if strings.EqualFold(sig.Peek(), "true") {
							st.Set(f.Key, "false")
						} else {
							st.Set(f.Key, "true")
						}
					}).
					Style(
						s.Width(32), s.Height(18), s.Radius(9),
						s.Position(s.Relative),
						s.Background(bg), s.BorderWidth(1), s.BorderColor(bd),
						s.Cursor(s.CursorPointer), s.Shrink(0),
					).
					Children(func() {
						ui.Box().Style(
							s.Position(s.Absolute), s.Left(knobX), s.Top(2),
							s.Width(12), s.Height(12), s.Radius(6),
							s.Background(s.Hex("#ffffff")),
						)
					})
			})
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

		switch f.Kind {
		case FieldSegmented, FieldSelect:
			ui.Dynamic(func() {
				cur := sig.Get()
				ui.Row().Style(s.Width(s.Fill), s.Gap(5), s.Wrap(true)).Children(func() {
					for _, choiceItem := range f.Choices {
						ch := choiceItem
						active := cur == ch.Key
						formChoiceChip(ch.Label, "form-choice:"+f.Key+":"+ch.Key, active, func() {
							st.Set(f.Key, ch.Key)
						})
					}
				})
			})

		case FieldTextarea:
			ta := ui.TextArea(sig)
			if f.Placeholder != "" {
				ta.Placeholder(f.Placeholder)
			}
			ta.OnChange(func() {
				_ = st.ValidateField(f.Key)
			})
			ta.Label("form-field:" + f.Key)
			ta.Style(
				s.Width(s.Fill), s.Height(68), s.Padding(7, 9), s.Radius(5),
				s.Font("monospace"), s.FontSize(11),
				s.Background(s.Palette.Background),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			)

		default:
			inp := ui.TextInput(sig)
			if f.Placeholder != "" {
				inp.Placeholder(f.Placeholder)
			}
			if f.Kind == FieldPassword {
				inp.Password(true)
			}
			inp.OnChange(func() {
				_ = st.ValidateField(f.Key)
			})
			inp.Label("form-field:" + f.Key)
			inp.Style(
				s.Width(s.Fill), s.Height(28), s.Padding(0, 9), s.Radius(5),
				s.FontSize(11.5),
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
			if msg := errSig.Get(); msg != "" {
				ui.Text(msg).Style(s.FontSize(10), s.TextColor(s.Hex("#f43f5e")))
			}
		})
	})
}

func formChoiceChip(text, label string, active bool, onClick func()) {
	bg := s.Palette.Background
	bd := s.Palette.Border
	fg := s.Palette.TextMuted
	if active {
		bg = s.Palette.Accent.Alpha(0.16)
		bd = s.Palette.Accent
		fg = s.Palette.Accent
	}
	ui.ButtonBase().
		Label(label).
		OnClick(onClick).
		Style(
			s.Height(26), s.Padding(0, 10), s.Radius(5),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(bd),
			s.Hover(s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorPointer),
		).
		Children(func() {
			ui.Text(text).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(fg), s.SingleLine(true))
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
			s.Height(28), s.Padding(0, 12), s.Radius(5),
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
