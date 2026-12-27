// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package palette provides a high-level reusable Command Palette controller and
// theme-switching entry generator built on top of MyGo's ui/command package.
package palette

import (
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/command"

	"github.com/scriptk1d/nothing/theme"
)

// Entry describes one searchable action inside the Command Palette.
// If OnSelect is non-nil, Mount invokes it automatically when the item is chosen.
type Entry struct {
	ID       string
	Title    string
	Detail   string
	Keywords string
	Shortcut command.Shortcut
	OnSelect func()
}

// Controller wraps MyGo's command.State with ergonomic Open/Close/Toggle helpers.
type Controller struct {
	state *command.State
}

// NewController initializes a Command Palette controller.
func NewController() *Controller {
	return &Controller{
		state: command.NewState(),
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

// Mount attaches a reactive Command Palette to the current MyGo view.
// entriesFn is evaluated reactively inside ui.NewMemoFunc so dynamic commands update live.
// When a user picks an item, Entry.OnSelect (if present) runs first; otherwise onInvoke(id) is called.
func Mount(ctrl *Controller, entriesFn func() []Entry, onInvoke func(id string)) {
	if ctrl == nil || ctrl.state == nil || entriesFn == nil {
		return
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

// ThemeEntries builds live-switchable Command Palette entries for built-in themes.
// Set featuredOnly=true for the curated 10-theme subset or false for all 400+ schemes.
func ThemeEntries(mgr *theme.Manager, featuredOnly bool) []Entry {
	if mgr == nil {
		return nil
	}
	var names []string
	if featuredOnly {
		names = theme.Featured()
	} else {
		names = theme.List(mgr.ExtraDirs...)
		if len(names) == 0 {
			names = theme.Featured()
		}
	}
	entries := make([]Entry, 0, len(names))
	for _, name := range names {
		n := name
		entries = append(entries, Entry{
			ID:       "theme:" + n,
			Title:    "Theme: " + n,
			Detail:   "Switch active OKLab-derived UI and palette theme",
			Keywords: "theme color palette dark light appearance " + n,
			OnSelect: func() {
				mgr.SetByName(n)
			},
		})
	}
	return entries
}
