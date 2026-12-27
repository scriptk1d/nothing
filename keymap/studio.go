// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package keymap

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/components"
)

// StudioOptions configures the appearance and labels of RenderStudio.
type StudioOptions struct {
	ListHeight    float32
	RecordingHint string
	RecordLabel   string
	PressHint     string
	SaveLabel     string
	DefaultLabel  string
	ResetAllLabel string
}

// RenderStudio renders an interactive Keybinding Studio with live key-capture recording,
// conflict warnings, per-action Save/Default controls, and a Reset All action.
func RenderStudio(reg *Registry, opts StudioOptions) {
	if reg == nil {
		return
	}
	listH := opts.ListHeight
	if listH <= 0 {
		listH = 320
	}
	recHint := opts.RecordingHint
	if recHint == "" {
		recHint = "Listening... Press any modifier + key combination (Esc to cancel)."
	}
	recLbl := opts.RecordLabel
	if recLbl == "" {
		recLbl = "Record"
	}
	pressLbl := opts.PressHint
	if pressLbl == "" {
		pressLbl = "Press keys..."
	}
	saveLbl := opts.SaveLabel
	if saveLbl == "" {
		saveLbl = "Save"
	}
	defLbl := opts.DefaultLabel
	if defLbl == "" {
		defLbl = "Default"
	}
	resetLbl := opts.ResetAllLabel
	if resetLbl == "" {
		resetLbl = "Reset All Shortcuts"
	}

	ui.Column().
		OnKey(func(ev ui.KeyEvent) bool {
			return reg.HandleRecordingKey(ev)
		}).
		Style(s.Gap(8), s.Width(s.Fill)).
		Children(func() {
			ui.Dynamic(func() {
				recID := reg.RecordingID.Get()
				conflict := reg.ConflictMsg.Get()
				status := reg.StatusMsg.Get()
				if recID != "" {
					ui.Text(recHint).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
				} else if conflict != "" {
					ui.Text("Conflict: "+conflict).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Danger))
				} else if status != "" {
					ui.Text(status).Style(s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Success))
				}
			})

			ui.ScrollView().Style(
				s.Height(listH),
				s.Width(s.Fill),
				s.Padding(6, 10, 6, 6),
				s.Radius(5),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				ui.Column().Style(s.Gap(5), s.Width(s.Fill)).Children(func() {
					for _, specItem := range reg.Specs {
						spec := specItem
						sig, ok := reg.Drafts[spec.ID]
						if !ok {
							sig = ui.NewSignal(reg.Binding(spec.ID))
							reg.Drafts[spec.ID] = sig
						}
						label := spec.Label
						if label == "" {
							label = spec.ID
						}

						ui.Row().Style(
							s.Justify(s.SpaceBetween),
							s.Align(s.Center),
							s.Padding(5, 8),
							s.Radius(4),
							s.Background(s.Palette.Surface),
							s.Gap(6),
							s.Width(s.Fill),
						).Children(func() {
							ui.Column().Style(s.Grow(1), s.MinWidth(0), s.Gap(1)).Children(func() {
								ui.Text(label).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text), s.SingleLine(true))
								if spec.Description != "" {
									ui.Text(spec.Description).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
								}
							})

							ui.Dynamic(func() {
								isRec := reg.RecordingID.Get() == spec.ID
								btnLbl := recLbl
								if isRec {
									btnLbl = pressLbl
								}
								components.ChipButton(btnLbl, "Capture live key combination", isRec, func() {
									if reg.RecordingID.Peek() == spec.ID {
										reg.RecordingID.Set("")
									} else {
										reg.RecordingID.Set(spec.ID)
									}
								})
							})

							ui.TextInput(sig).
								OnSubmit(func() { _ = reg.Set(spec.ID, sig.Peek()) }).
								Style(s.Font("monospace"), s.Width(145))

							components.ChipButton(saveLbl, "Apply shortcut", false, func() {
								_ = reg.Set(spec.ID, sig.Peek())
							})
							components.ChipButton(defLbl, "Restore default ("+spec.DefaultBinding+")", false, func() {
								_ = reg.Reset(spec.ID)
							})
						})
					}
				})
			})

			ui.Row().Style(s.Justify(s.End), s.Width(s.Fill)).Children(func() {
				components.DangerButtonSM(resetLbl, func() {
					reg.ResetAll()
				})
			})
		})
}
