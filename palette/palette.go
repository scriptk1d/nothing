// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package palette provides an atomic, zero-sibling-dependency Command Palette
// controller and theme-switching entry generator built on top of MyGo's ui/command.
package palette

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"
)

// Shortcut, State, and Item re-export the underlying command palette primitives
// so callers never need to import mygo/ui/command directly.
type (
	Shortcut = command.Shortcut
	State    = command.State
	Item     = command.Item
)

// Provider is an optional extension interface that dynamically supplies
// searchable Command Palette entries.
type Provider interface {
	PaletteEntries() []Entry
}

// ThemeSource abstracts any live theme manager (such as *theme.Manager) via structural
// typing so package palette remains decoupled from package theme and its built-in schemes.
type ThemeSource interface {
	ThemeNames(featuredOnly bool) []string
	SelectTheme(name string)
}

// Entry describes one searchable action inside the Command Palette.
// If OnSelect is non-nil, Mount invokes it automatically when the item is chosen.
type Entry struct {
	ID       string
	Title    string
	Detail   string
	Keywords string
	Shortcut Shortcut
	OnSelect func()
}

// Controller wraps MyGo's command.State with ergonomic Open/Close/Toggle helpers.
type Controller struct {
	state *command.State
}

// NewController initializes a Command Palette controller.
// Options configures localized labels and geometry for MountWithOptions.
type Options struct {
	Label       func() string
	Placeholder func() string
	EmptyText   func() string
	Width       float32
	Height      float32
}

func NewController() *Controller {
	st := command.NewState()
	// 336 DIPs fits exactly 7 standard 48 DIP rows without slicing the bottom item in half.
	st.Height = 336
	return &Controller{
		state: st,
	}
}

// State returns the underlying MyGo *command.State for advanced integrations.
func (c *Controller) State() *command.State {
	if c == nil {
		return nil
	}
	return c.state
}

// Open displays the Command Palette overlay.
func (c *Controller) Open() {
	if c != nil && c.state != nil && c.state.Open != nil {
		c.state.Open.Set(true)
	}
}

// Close hides the Command Palette overlay.
func (c *Controller) Close() {
	if c != nil && c.state != nil && c.state.Open != nil {
		c.state.Open.Set(false)
	}
}

// Toggle flips the open state of the Command Palette overlay.
func (c *Controller) Toggle() {
	if c != nil && c.state != nil && c.state.Open != nil {
		c.state.Open.Update(func(v bool) bool { return !v })
	}
}

// IsOpen reports whether the Command Palette is currently visible.
func (c *Controller) IsOpen() bool {
	if c == nil || c.state == nil || c.state.Open == nil {
		return false
	}
	return c.state.Open.Peek()
}

// MountProviders attaches a reactive Command Palette driven by one or more Providers.
func MountProviders(ctrl *Controller, onInvoke func(id string), providers ...Provider) {
	Mount(ctrl, func() []Entry {
		var all []Entry
		for _, p := range providers {
			if p != nil {
				all = append(all, p.PaletteEntries()...)
			}
		}
		return all
	}, onInvoke)
}

// Mount attaches a reactive Command Palette to the current MyGo view.
// entriesFn is evaluated reactively inside ui.NewMemoFunc so dynamic commands update live.
// When a user picks an item, Entry.OnSelect (if present) runs first; otherwise onInvoke(id) is called.
// MountWithOptions attaches a reactive Command Palette with live-updating localized labels and geometry.
func MountWithOptions(ctrl *Controller, opts Options, entriesFn func() []Entry, onInvoke func(id string)) {
	if ctrl == nil || ctrl.state == nil || entriesFn == nil {
		return
	}
	if opts.Width > 0 {
		ctrl.state.Width = opts.Width
	}
	if opts.Height > 0 {
		ctrl.state.Height = opts.Height
	} else if ctrl.state.Height <= 0 {
		ctrl.state.Height = 336
	}
	if opts.Label != nil || opts.Placeholder != nil || opts.EmptyText != nil {
		ui.Effect(func() {
			if opts.Label != nil {
				ctrl.state.Label = opts.Label()
			}
			if opts.Placeholder != nil {
				ctrl.state.Placeholder = opts.Placeholder()
			}
			if opts.EmptyText != nil {
				ctrl.state.EmptyText = opts.EmptyText()
			}
		})
	}
	Mount(ctrl, entriesFn, onInvoke)
}

func Mount(ctrl *Controller, entriesFn func() []Entry, onInvoke func(id string)) {
	if ctrl == nil || ctrl.state == nil || entriesFn == nil {
		return
	}
	if ctrl.state.Height <= 0 {
		ctrl.state.Height = 336
	}
	callbacks := make(map[string]func())
	items := ui.NewMemoFunc(func() []command.Item {
		entries := entriesFn()
		callbacks = make(map[string]func(), len(entries))
		out := make([]command.Item, 0, len(entries))
		for _, e := range entries {
			if e.ID == "" {
				continue
			}
			if e.OnSelect != nil {
				callbacks[e.ID] = e.OnSelect
			}
			out = append(out, command.Item{
				ID:       e.ID,
				Title:    e.Title,
				Detail:   e.Detail,
				Keywords: e.Keywords,
				Shortcut: e.Shortcut,
			})
		}
		return out
	}, nil)

	command.Palette(ctrl.state, items, func(id string) {
		if fn, ok := callbacks[id]; ok && fn != nil {
			fn()
			return
		}
		if onInvoke != nil {
			onInvoke(id)
		}
	})
}

// ThemeEntries builds live-switchable Command Palette entries from any ThemeSource
// (including *theme.Manager). Set featuredOnly=true for featured schemes or false for all schemes.
func ThemeEntries(src ThemeSource, featuredOnly bool) []Entry {
	if src == nil {
		return nil
	}
	names := src.ThemeNames(featuredOnly)
	entries := make([]Entry, 0, len(names))
	for _, name := range names {
		n := name
		entries = append(entries, Entry{
			ID:       "theme:" + n,
			Title:    "Theme: " + n,
			Detail:   "Switch active OKLab-derived UI and palette theme",
			Keywords: "theme color palette dark light appearance " + n,
			OnSelect: func() {
				src.SelectTheme(n)
			},
		})
	}
	return entries
}
