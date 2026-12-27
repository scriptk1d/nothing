// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package window provides reusable desktop window chrome, frameless GPU
// title/menu bars, z-ordered draggable/resizable/shadeable floating sub-windows,
// and ergonomic pinnable/color-tagged tab strips for MyGo applications.
package window

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/icons"
)

// MenuSpec defines one top-level dropdown menu mounted in a frameless TitleBar.
type MenuSpec struct {
	Label    string
	Populate func(m *ui.Menu)
}

// TitleBarConfig configures a custom frameless GPU title and menu bar.
type TitleBarConfig struct {
	BrandIcon     *ui.SVG
	BrandTitle    string
	VersionBadge  string
	CenterTitle   func() string
	Menus         []MenuSpec
	RenderRight   func()
	Height        float32
	EnableOSDrag  bool
	ShowWinChrome bool
	Controls      WindowControlsConfig
}

// WindowControlsConfig wires minimize, maximize/restore, and close buttons to a native window or preview state.
type WindowControlsConfig struct {
	Window     *mygo.Window
	Maximized  *ui.Signal[bool]
	OnMinimize func()
	OnMaximize func()
	OnClose    func()
}

// RenderTitleBar renders a unified client-side GPU title and menu bar with brand mark,
// popover menus, unobstructed OS drag region, trailing actions, and OS window controls.
func RenderTitleBar(cfg TitleBarConfig) ui.Element {
	barH := cfg.Height
	if barH <= 0 {
		barH = 30
	}

	row := ui.Row()
	if cfg.EnableOSDrag {
		row.DragWindow()
	}

	return row.Style(
		s.Width(s.Fill),
		s.Height(barH),
		s.Shrink(0),
		s.Radius(0),
		s.Background(s.Palette.Surface),
		s.BorderWidth(0, 0, 1, 0),
		s.BorderColor(s.Palette.Border),
		s.Align(s.Center),
		s.Padding(0, 0, 0, 10),
	).Children(func() {
		// Brand emblem + title + optional version pill
		if cfg.BrandIcon != nil || cfg.BrandTitle != "" {
			ui.Row().Style(s.Padding(0, 8, 0, 0), s.Align(s.Center), s.Gap(6), s.Shrink(0)).Children(func() {
				if cfg.BrandIcon != nil {
					ui.Icon(cfg.BrandIcon).Style(s.Width(14), s.Height(14), s.TextColor(s.Palette.Accent))
				}
				if cfg.BrandTitle != "" {
					ui.Text(cfg.BrandTitle).Style(
						s.FontSize(11.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.SingleLine(true),
					)
				}
				if cfg.VersionBadge != "" {
					ui.Text(cfg.VersionBadge).Style(
						s.Font("monospace"),
						s.FontSize(9.5),
						s.TextColor(s.Palette.Accent),
						s.Background(s.Palette.Accent.Alpha(0.14)),
						s.Padding(1, 5),
						s.Radius(3),
						s.SingleLine(true),
					)
				}
			})
		}

		// Top application menus
		for _, item := range cfg.Menus {
			mItem := item
			renderTopMenuButton(mItem.Label, mItem.Populate)
		}

		// Center OS drag handle + title
		ui.Spacer()
		if cfg.CenterTitle != nil {
			ui.Text(cfg.CenterTitle).Style(
				s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
			)
		}
		ui.Spacer()

		// Optional trailing action cluster
		if cfg.RenderRight != nil {
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Padding(0, 6), s.Shrink(0)).Children(cfg.RenderRight)
		}

		// OS Window Control Buttons (Minimize / Maximize / Close)
		if cfg.ShowWinChrome {
			RenderWindowControls(cfg.Controls, barH)
		}
	})
}

func renderTopMenuButton(label string, populate func(m *ui.Menu)) {
	ui.ButtonBase().
		Label(label).
		PopoverMenuButton(func(m *ui.Menu) {
			if populate != nil {
				populate(m)
			}
		}).
		Style(
			s.Height(22),
			s.Padding(0, 7),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Radius(4),
			s.TextColor(s.Palette.TextMuted),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer),
			s.Shrink(0),
		).
		Children(func() {
			ui.Text(label).Style(s.FontSize(11), s.SingleLine(true))
		})
}

// RenderWindowControls renders frameless desktop Minimize, Maximize/Restore, and Close
// chrome buttons with consistent geometry and red hover feedback on Close.
func RenderWindowControls(cfg WindowControlsConfig, barHeight float32) ui.Element {
	if barHeight <= 0 {
		barHeight = 30
	}
	return ui.Row().Style(s.Gap(0), s.Align(s.Center), s.Height(barHeight), s.Shrink(0)).Children(func() {
		ui.ButtonBase().
			Label("Minimize Window").
			Tooltip("Minimize").
			OnClick(func() {
				if cfg.OnMinimize != nil {
					cfg.OnMinimize()
				} else if cfg.Window != nil {
					cfg.Window.Minimize()
				}
			}).
			Style(
				s.Width(36),
				s.Height(barHeight),
				s.Radius(0),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
				s.Cursor(s.CursorPointer),
			).
			Children(func() {
				ui.Icon(icons.WinMinimize).Style(s.Width(11), s.Height(11))
			})

		ui.Dynamic(func() {
			isMax := cfg.Maximized != nil && cfg.Maximized.Get()
			ic := icons.WinMaximize
			tip := "Maximize"
			if isMax {
				ic = icons.WinRestore
				tip = "Restore"
			}
			ui.ButtonBase().
				Label("Maximize Window").
				Tooltip(tip).
				MaximizeButton().
				OnClick(func() {
					if cfg.OnMaximize != nil {
						cfg.OnMaximize()
					} else if cfg.Window != nil {
						cfg.Window.ToggleMaximize()
					} else if cfg.Maximized != nil {
						cfg.Maximized.Update(func(v bool) bool { return !v })
					}
				}).
				Style(
					s.Width(36),
					s.Height(barHeight),
					s.Radius(0),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.TextColor(s.Palette.TextMuted),
					s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
					s.Cursor(s.CursorPointer),
				).
				Children(func() {
					ui.Icon(ic).Style(s.Width(11), s.Height(11))
				})
		})

		ui.ButtonBase().
			Label("Close Window").
			Tooltip("Close").
			OnClick(func() {
				if cfg.OnClose != nil {
					cfg.OnClose()
				} else if cfg.Window != nil {
					cfg.Window.Close()
				}
			}).
			Style(
				s.Width(38),
				s.Height(barHeight),
				s.Radius(0),
				s.Align(s.Center),
				s.Justify(s.Center),
				s.TextColor(s.Palette.TextMuted),
				s.Hover(s.Background(s.Hex("#e81123")), s.TextColor(s.Hex("#ffffff"))),
				s.Cursor(s.CursorPointer),
			).
			Children(func() {
				ui.Icon(icons.Close).Style(s.Width(11), s.Height(11))
			})
	})
}
