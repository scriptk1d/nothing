// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package keymap provides cross-platform keyboard shortcut parsing, canonicalization,
// duplicate-conflict detection, reactive override registries, window shortcut binding,
// and an interactive keybinding studio UI for MyGo desktop applications.
package keymap

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
)

// ActionSpec defines one remappable application keyboard action.
type ActionSpec struct {
	ID             string
	Label          string
	Description    string
	DefaultBinding string
}

// Registry manages default action specs, reactive user overrides, draft inputs,
// live key-recording state, and duplicate-conflict detection.
type Registry struct {
	Specs       []ActionSpec
	Overrides   *ui.Signal[map[string]string]
	Drafts      map[string]*ui.Signal[string]
	RecordingID *ui.Signal[string]
	ConflictMsg *ui.Signal[string]
	StatusMsg   *ui.Signal[string]

	// OnChange is invoked whenever overrides change via Set, Reset, or ResetAll.
	// Callers can persist the returned map to disk or settings storage.
	OnChange func(overrides map[string]string)
}

// NewRegistry creates a reactive keymap Registry from the provided action specs.
func NewRegistry(specs []ActionSpec) *Registry {
	copied := make([]ActionSpec, len(specs))
	copy(copied, specs)
	drafts := make(map[string]*ui.Signal[string], len(copied))
	for _, spec := range copied {
		drafts[spec.ID] = ui.NewSignal(spec.DefaultBinding)
	}
	return &Registry{
		Specs:       copied,
		Overrides:   ui.NewSignalFunc(map[string]string{}, nil),
		Drafts:      drafts,
		RecordingID: ui.NewSignal(""),
		ConflictMsg: ui.NewSignal(""),
		StatusMsg:   ui.NewSignal(""),
	}
}

// LoadOverrides replaces the active override map (for example, after reading saved config)
// and synchronizes all draft input signals without triggering OnChange.
func (r *Registry) LoadOverrides(overrides map[string]string) {
	if r == nil {
		return
	}
	next := make(map[string]string, len(overrides))
	for k, v := range overrides {
		if canon, ok := Canonical(v); ok {
			next[k] = canon
		}
	}
	r.Overrides.Set(next)
	r.syncDraftsFromState()
	r.ConflictMsg.Set("")
}

func (r *Registry) syncDraftsFromState() {
	if r == nil {
		return
	}
	all := r.AllBindings()
	for id, binding := range all {
		if sig, ok := r.Drafts[id]; ok {
			sig.Set(binding)
		}
	}
}

// Binding returns the effective binding string for actionID (override if set, else default).
func (r *Registry) Binding(actionID string) string {
	if r == nil {
		return ""
	}
	if ov := r.Overrides.Peek(); ov != nil {
		if v, ok := ov[actionID]; ok && strings.TrimSpace(v) != "" {
			return v
		}
	}
	for _, spec := range r.Specs {
		if spec.ID == actionID {
			return spec.DefaultBinding
		}
	}
	return ""
}

// AllBindings returns a merged snapshot of effective bindings for every registered action.
func (r *Registry) AllBindings() map[string]string {
	out := make(map[string]string, len(r.Specs))
	if r == nil {
		return out
	}
	for _, spec := range r.Specs {
		out[spec.ID] = spec.DefaultBinding
	}
	for k, v := range r.Overrides.Peek() {
		if strings.TrimSpace(v) != "" {
			out[k] = v
		}
	}
	return out
}

// Set validates, canonicalizes, checks for conflicts, and applies a binding for actionID.
func (r *Registry) Set(actionID, binding string) error {
	if r == nil {
		return errors.New("keymap registry is nil")
	}
	canon, ok := Canonical(binding)
	if !ok {
		err := fmt.Errorf("invalid shortcut %q (example: Ctrl+Shift+P or Alt+N)", binding)
		r.ConflictMsg.Set(err.Error())
		return err
	}
	merged := r.AllBindings()
	merged[actionID] = canon
	if conflicts := DetectConflicts(merged); len(conflicts) > 0 {
		msg := strings.Join(conflicts, "; ")
		r.ConflictMsg.Set(msg)
		return errors.New(msg)
	}

	cur := r.Overrides.Peek()
	next := make(map[string]string, len(cur)+1)
	for k, v := range cur {
		next[k] = v
	}

	defaultVal := ""
	for _, spec := range r.Specs {
		if spec.ID == actionID {
			defaultVal = spec.DefaultBinding
			break
		}
	}
	if defCanon, defOK := Canonical(defaultVal); defOK && defCanon == canon {
		delete(next, actionID)
	} else {
		next[actionID] = canon
	}

	r.Overrides.Set(next)
	if sig, exists := r.Drafts[actionID]; exists {
		sig.Set(canon)
	}
	r.ConflictMsg.Set("")
	r.StatusMsg.Set("Saved shortcut " + canon + " -> " + actionID)
	if r.OnChange != nil {
		r.OnChange(copyStringMap(next))
	}
	return nil
}

// Reset restores one action to its default binding.
func (r *Registry) Reset(actionID string) error {
	if r == nil {
		return nil
	}
	for _, spec := range r.Specs {
		if spec.ID == actionID {
			return r.Set(actionID, spec.DefaultBinding)
		}
	}
	return fmt.Errorf("unknown action %q", actionID)
}

// ResetAll clears all user overrides and restores every action to its default binding.
func (r *Registry) ResetAll() {
	if r == nil {
		return
	}
	r.Overrides.Set(map[string]string{})
	r.RecordingID.Set("")
	r.syncDraftsFromState()
	r.ConflictMsg.Set("")
	r.StatusMsg.Set("Reset all keyboard shortcuts to defaults.")
	if r.OnChange != nil {
		r.OnChange(map[string]string{})
	}
}

// Match returns the actionID matching (mods, key), normalizing Cmd to Ctrl for cross-platform chords.
func (r *Registry) Match(mods ui.Modifiers, key ui.Key) (string, bool) {
	if r == nil {
		return "", false
	}
	normMods := normalizeModifiers(mods)
	if normMods == 0 {
		return "", false
	}
	all := r.AllBindings()
	for _, spec := range r.Specs {
		raw := all[spec.ID]
		wantMods, wantKey, ok := Parse(raw)
		if !ok {
			continue
		}
		if wantMods == normMods && wantKey == key {
			return spec.ID, true
		}
	}
	return "", false
}

// Dispatch checks if (mods, key) matches a registered action and invokes handler(actionID).
func (r *Registry) Dispatch(mods ui.Modifiers, key ui.Key, handler func(actionID string) bool) bool {
	if handler == nil {
		return false
	}
	if actionID, ok := r.Match(mods, key); ok {
		return handler(actionID)
	}
	return false
}

// BindShortcuts reactively registers all active shortcuts in r into the current MyGo
// view scope via ui.Shortcut, automatically re-binding whenever user overrides change
// and pausing shortcut execution while live key recording is active.
// ShortcutOptions configures conditional gating for BindShortcutsWithOptions
// (for example suppressing global shortcuts while a lockscreen or modal dialog is open).
type ShortcutOptions struct {
	Enabled func() bool
}

func (r *Registry) BindShortcuts(handler func(actionID string)) {
	r.BindShortcutsWithOptions(handler, ShortcutOptions{})
}

// BindShortcutsWithOptions reactively binds all registry shortcuts with an optional Enabled gate.
func (r *Registry) BindShortcutsWithOptions(handler func(actionID string), opts ShortcutOptions) {
	if r == nil || handler == nil {
		return
	}
	ui.Dynamic(func() {
		_ = r.Overrides.Get()
		if r.RecordingID.Get() != "" {
			return
		}
		all := r.AllBindings()
		for _, specItem := range r.Specs {
			actID := specItem.ID
			mods, key, ok := Parse(all[actID])
			if !ok {
				continue
			}
			fire := func() {
				if r.RecordingID.Peek() != "" {
					return
				}
				if opts.Enabled != nil && !opts.Enabled() {
					return
				}
				handler(actID)
			}
			ui.Shortcut(mods, key, fire)
			if mods&ui.Ctrl != 0 {
				cmdMods := (mods &^ ui.Ctrl) | ui.Cmd
				ui.Shortcut(cmdMods, key, fire)
			}
		}
	})
}

// HandleRecordingKey intercepts a key event while RecordingID is active.
// Pressing Escape cancels recording; any valid chord updates the target action.
func (r *Registry) HandleRecordingKey(ev ui.KeyEvent) bool {
	if r == nil {
		return false
	}
	recID := r.RecordingID.Peek()
	if recID == "" {
		return false
	}
	if ev.Key == ui.KeyEscape {
		r.RecordingID.Set("")
		return true
	}
	if chord, ok := FormatKeyEvent(ev); ok {
		r.RecordingID.Set("")
		_ = r.Set(recID, chord)
		return true
	}
	return true
}

// Parse converts a human-readable shortcut such as "Ctrl+Shift+P" or "Alt+N"
// into (ui.Modifiers, ui.Key, true). Cmd/Command/CmdOrCtrl normalize to ui.Ctrl.
func Parse(raw string) (ui.Modifiers, ui.Key, bool) {
	clean := strings.TrimSpace(raw)
	if clean == "" {
		return 0, 0, false
	}
	if clean == "+" {
		clean = "plus"
	} else if strings.HasSuffix(clean, "++") {
		clean = strings.TrimSuffix(clean, "++") + "+plus"
	}
	parts := strings.Split(clean, "+")
	var mods ui.Modifiers
	var keyTok string
	for i, part := range parts {
		tok := strings.ToLower(strings.TrimSpace(part))
		if tok == "" {
			continue
		}
		if i < len(parts)-1 {
			switch tok {
			case "ctrl", "control", "cmd", "command", "cmdorctrl":
				mods |= ui.Ctrl
			case "shift":
				mods |= ui.Shift
			case "alt", "opt", "option":
				mods |= ui.Alt
			default:
				return 0, 0, false
			}
		} else {
			keyTok = tok
		}
	}
	k, ok := lookupKeyByName(keyTok)
	if !ok {
		return 0, 0, false
	}
	return mods, k, true
}

// Canonical normalizes a shortcut string into standard modifier order ("Ctrl+Alt+Shift+Key").
func Canonical(raw string) (string, bool) {
	mods, k, ok := Parse(raw)
	if !ok {
		return "", false
	}
	var parts []string
	if mods&ui.Ctrl != 0 || mods&ui.Cmd != 0 {
		parts = append(parts, "Ctrl")
	}
	if mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	parts = append(parts, KeyDisplayName(k))
	return strings.Join(parts, "+"), true
}

// FormatKeyEvent converts a live MyGo ui.KeyEvent into a canonical shortcut string.
// Requires at least one modifier key (Ctrl/Cmd, Alt, or Shift).
func FormatKeyEvent(ev ui.KeyEvent) (string, bool) {
	var parts []string
	if ev.Mods&ui.Ctrl != 0 || ev.Mods&ui.Cmd != 0 {
		parts = append(parts, "Ctrl")
	}
	if ev.Mods&ui.Alt != 0 {
		parts = append(parts, "Alt")
	}
	if ev.Mods&ui.Shift != 0 {
		parts = append(parts, "Shift")
	}
	if len(parts) == 0 {
		return "", false
	}
	kName := KeyDisplayName(ev.Key)
	if kName == "" || kName == "?" {
		return "", false
	}
	parts = append(parts, kName)
	return Canonical(strings.Join(parts, "+"))
}

// DetectConflicts inspects an actionID -> binding map and returns sorted conflict or syntax warnings.
func DetectConflicts(bindings map[string]string) []string {
	byChord := make(map[string][]string)
	for actID, raw := range bindings {
		if strings.TrimSpace(raw) == "" {
			continue
		}
		canon, ok := Canonical(raw)
		if !ok {
			byChord["INVALID:"+actID] = []string{fmt.Sprintf("invalid shortcut %q for %s", raw, actID)}
			continue
		}
		byChord[canon] = append(byChord[canon], actID)
	}
	var warnings []string
	for chord, acts := range byChord {
		if strings.HasPrefix(chord, "INVALID:") {
			warnings = append(warnings, acts[0])
			continue
		}
		if len(acts) > 1 {
			sort.Strings(acts)
			warnings = append(warnings, fmt.Sprintf("%s assigned to multiple actions (%s)", chord, strings.Join(acts, ", ")))
		}
	}
	sort.Strings(warnings)
	return warnings
}

func normalizeModifiers(mods ui.Modifiers) ui.Modifiers {
	norm := mods & (ui.Ctrl | ui.Alt | ui.Shift)
	if mods&ui.Cmd != 0 {
		norm |= ui.Ctrl
	}
	return norm
}

type keyEntry struct {
	token   string
	display string
	key     ui.Key
}

var supportedKeys = []keyEntry{
	{"a", "A", ui.KeyA}, {"b", "B", ui.KeyB}, {"c", "C", ui.KeyC}, {"d", "D", ui.KeyD},
	{"e", "E", ui.KeyE}, {"f", "F", ui.KeyF}, {"g", "G", ui.KeyG}, {"h", "H", ui.KeyH},
	{"i", "I", ui.KeyI}, {"j", "J", ui.KeyJ}, {"k", "K", ui.KeyK}, {"l", "L", ui.KeyL},
	{"m", "M", ui.KeyM}, {"n", "N", ui.KeyN}, {"o", "O", ui.KeyO}, {"p", "P", ui.KeyP},
	{"q", "Q", ui.KeyQ}, {"r", "R", ui.KeyR}, {"s", "S", ui.KeyS}, {"t", "T", ui.KeyT},
	{"u", "U", ui.KeyU}, {"v", "V", ui.KeyV}, {"w", "W", ui.KeyW}, {"x", "X", ui.KeyX},
	{"y", "Y", ui.KeyY}, {"z", "Z", ui.KeyZ},
	{"0", "0", ui.Key0}, {"1", "1", ui.Key1}, {"2", "2", ui.Key2}, {"3", "3", ui.Key3},
	{"4", "4", ui.Key4}, {"5", "5", ui.Key5}, {"6", "6", ui.Key6}, {"7", "7", ui.Key7},
	{"8", "8", ui.Key8}, {"9", "9", ui.Key9},
	{"f1", "F1", ui.KeyF1}, {"f2", "F2", ui.KeyF2}, {"f3", "F3", ui.KeyF3}, {"f4", "F4", ui.KeyF4},
	{"f5", "F5", ui.KeyF5}, {"f6", "F6", ui.KeyF6}, {"f7", "F7", ui.KeyF7}, {"f8", "F8", ui.KeyF8},
	{"f9", "F9", ui.KeyF9}, {"f10", "F10", ui.KeyF10}, {"f11", "F11", ui.KeyF11}, {"f12", "F12", ui.KeyF12},
	{",", ",", ui.KeyComma},
	{".", ".", ui.KeyPeriod},
	{"/", "/", ui.KeySlash},
	{"\\", "\\", ui.KeyBackslash},
	{"-", "-", ui.KeyMinus},
	{"=", "=", ui.KeyEqual},
	{"[", "[", ui.KeyBracketLeft},
	{"]", "]", ui.KeyBracketRight},
	{";", ";", ui.KeySemicolon},
	{"'", "'", ui.KeyQuote},
	{"`", "`", ui.KeyBackquote},
	{"space", "Space", ui.KeySpace},
	{"tab", "Tab", ui.KeyTab},
	{"enter", "Enter", ui.KeyEnter},
	{"backspace", "Backspace", ui.KeyBackspace},
	{"delete", "Delete", ui.KeyDelete},
	{"up", "Up", ui.KeyUp},
	{"down", "Down", ui.KeyDown},
	{"left", "Left", ui.KeyLeft},
	{"right", "Right", ui.KeyRight},
	{"home", "Home", ui.KeyHome},
	{"end", "End", ui.KeyEnd},
	{"pageup", "PageUp", ui.KeyPageUp},
	{"pagedown", "PageDown", ui.KeyPageDown},
}

func lookupKeyByName(tok string) (ui.Key, bool) {
	switch tok {
	case "comma":
		return ui.KeyComma, true
	case "period", "dot":
		return ui.KeyPeriod, true
	case "slash":
		return ui.KeySlash, true
	case "minus":
		return ui.KeyMinus, true
	case "equal", "equals", "plus":
		return ui.KeyEqual, true
	case "return":
		return ui.KeyEnter, true
	case "del":
		return ui.KeyDelete, true
	case "pgup":
		return ui.KeyPageUp, true
	case "pgdn":
		return ui.KeyPageDown, true
	}
	for _, e := range supportedKeys {
		if e.token == tok {
			return e.key, true
		}
	}
	return 0, false
}

// KeyDisplayName returns the human-readable label for a supported ui.Key.
func KeyDisplayName(k ui.Key) string {
	for _, e := range supportedKeys {
		if e.key == k {
			return e.display
		}
	}
	return "?"
}

func copyStringMap(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
