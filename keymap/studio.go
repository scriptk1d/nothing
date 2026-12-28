// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package keymap

import (
	"fmt"
	"strings"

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

var svgSearch = ui.MustParseSVG([]byte(
	`<svg viewBox="0 0 16 16"><path d="M6.75 2a4.75 4.75 0 1 0 2.97 8.46l3.16 3.16a.75.75 0 1 0 1.06-1.06l-3.16-3.16A4.75 4.75 0 0 0 6.75 2zm-3.25 4.75a3.25 3.25 0 1 1 6.5 0 3.25 3.25 0 0 1-6.5 0z"/></svg>`))

// StudioOptions configures the appearance and labels of RenderStudio.
type StudioOptions struct {
	ListHeight        float32
	FillHeight        bool
	HideSearch        bool
	SearchPlaceholder string
	RecordingHint     string
	RecordLabel       string
	PressHint         string
	SaveLabel         string
	DefaultLabel      string
	ResetAllLabel     string
}

// RenderStudio renders an atomic, zero-sibling-dependency interactive Keybinding Studio
// with live search filtering, stable-focus key-capture recording, conflict warnings,
// per-action Save/Default controls, and a Reset All action.
func RenderStudio(reg *Registry, opts StudioOptions) {
	if reg == nil {
		return
	}
	listH := opts.ListHeight
	if listH <= 0 {
		listH = 320
	}
	searchPh := opts.SearchPlaceholder
	if searchPh == "" {
		searchPh = "Filter shortcuts by action, description, or chord (Esc to clear)..."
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

	filterSig := ui.NewSignal("")

	rootStyle := []s.Attr{s.Gap(8), s.Width(s.Fill)}
	if opts.FillHeight {
		rootStyle = append(rootStyle, s.Height(0), s.Grow(1), s.MinHeight(0))
	}

	ui.Column().
		OnKey(func(ev ui.KeyEvent) bool {
			return reg.HandleRecordingKey(ev)
		}).
		Style(rootStyle...).
		Children(func() {
			if !opts.HideSearch {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Shrink(0)).Children(func() {
					var searchInp *ui.TextInputElement
					ui.Row().
						OnClick(func() {
							if searchInp != nil {
								searchInp.Focus()
							}
						}).
						Style(
							s.Grow(1), s.Basis(0), s.MinWidth(0), s.Height(26),
							s.Padding(0, 8), s.Gap(6), s.Align(s.Center), rad(5),
							s.Background(s.Palette.Background),
							s.BorderWidth(1), s.BorderColor(s.Palette.Border),
							s.FocusWithin(s.BorderColor(s.Palette.Accent)),
						).Children(func() {
						ui.Icon(svgSearch).KeepFocus().Style(s.Width(11.5), s.Height(11.5), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						searchInp = ui.TextInputBase(filterSig).
							Search().
							Placeholder(searchPh).
							OnTextKey(func(tk ui.TextKey) bool {
								if tk.Key == ui.KeyEscape && filterSig.Peek() != "" {
									tk.SetText("")
									filterSig.Set("")
									return true
								}
								return false
							})
						searchInp.Style(
							s.Grow(1), s.Basis(0), s.MinWidth(0), s.FontSize(11), s.TextColor(s.Palette.Text),
							s.BorderWidth(0), s.Background(s.Transparent), s.Padding(2, 0),
						)
						searchInp.FocusRing(false)
					})
					ui.Dynamic(func() {
						overrides := reg.Overrides.Get()
						custom := len(overrides)
						lbl := fmt.Sprintf("%d Actions", len(reg.Specs))
						if custom > 0 {
							lbl = fmt.Sprintf("%d Custom / %d", custom, len(reg.Specs))
						}
						ui.Text(lbl).Style(
							s.Font("monospace"), s.FontSize(10),
							s.TextColor(s.Palette.TextMuted), s.Shrink(0),
						)
					})
				})
			}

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

			scrollStyle := []s.Attr{
				s.Width(s.Fill),
				s.Padding(6, 10, 6, 6),
				rad(5),
				s.Background(s.Palette.Background),
				s.BorderWidth(1),
				s.BorderColor(s.Palette.Border),
			}
			if opts.FillHeight {
				scrollStyle = append(scrollStyle, s.Height(0), s.Grow(1), s.MinHeight(0))
			} else {
				scrollStyle = append(scrollStyle, s.Height(listH))
			}

			ui.ScrollView().Style(scrollStyle...).Children(func() {
				ui.Dynamic(func() {
					q := strings.ToLower(strings.TrimSpace(filterSig.Get()))
					_ = reg.Overrides.Get()

					ui.Column().Style(s.Gap(5), s.Width(s.Fill)).Children(func() {
						shown := 0
						for _, specItem := range reg.Specs {
							spec := specItem
							curBind := reg.Binding(spec.ID)
							if q != "" {
								hay := strings.ToLower(spec.ID + " " + spec.Label + " " + spec.Description + " " + curBind)
								if !strings.Contains(hay, q) {
									continue
								}
							}
							shown++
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
								rad(4),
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

								// Stably mounted Record button: updates text/border reactively in place
								// and keeps keyboard focus inside the studio subtree so HandleRecordingKey
								// captures the very next chord reliably!
								var recBtn ui.Element
								recBtn = ui.ButtonBase().
									Label("record:"+spec.ID).
									Tooltip("Capture live key combination").
									OnKey(func(ev ui.KeyEvent) bool {
										return reg.HandleRecordingKey(ev)
									}).
									OnClick(func() {
										if reg.RecordingID.Peek() == spec.ID {
											reg.RecordingID.Set("")
										} else {
											reg.RecordingID.Set(spec.ID)
											recBtn.Focus()
										}
									}).
									Style(
										s.Height(24), s.Padding(0, 8), rad(4),
										s.Align(s.Center), s.Justify(s.Center),
										s.BorderWidth(1),
										s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
										s.Cursor(s.CursorPointer), s.Shrink(0),
										s.Dynamic(func() s.Attr {
											if reg.RecordingID.Get() == spec.ID {
												return s.Of(
													s.Background(s.Palette.Accent.Alpha(0.16)),
													s.BorderColor(s.Palette.Accent),
												)
											}
											return s.Of(
												s.Background(s.Palette.Background),
												s.BorderColor(s.Palette.Border),
											)
										}),
									).
									Children(func() {
										ui.Text(func() string {
											if reg.RecordingID.Get() == spec.ID {
												return pressLbl
											}
											return recLbl
										}).Style(
											s.FontSize(11),
											s.SingleLine(true),
											s.Dynamic(func() s.Attr {
												if reg.RecordingID.Get() == spec.ID {
													return s.Of(s.FontWeight(s.Semibold), s.TextColor(s.Palette.Accent))
												}
												return s.Of(s.FontWeight(s.Regular), s.TextColor(s.Palette.Text))
											}),
										)
									})

								inp := ui.TextInputBase(sig).
									OnSubmit(func() { _ = reg.Set(spec.ID, sig.Peek()) })
								inp.Style(
									s.Font("monospace"), s.FontSize(11), s.TextColor(s.Palette.Text),
									s.Width(145), s.Height(24),
									s.Padding(0, 8), rad(4),
									s.Background(s.Palette.Background),
									s.BorderWidth(1), s.BorderColor(s.Palette.Border),
									s.Focused(s.BorderColor(s.Palette.Accent)),
								)
								inp.FocusRing(false)

								studioChip(saveLbl, "Apply shortcut", false, func() {
									_ = reg.Set(spec.ID, sig.Peek())
								})
								studioChip(defLbl, "Restore default ("+spec.DefaultBinding+")", false, func() {
									_ = reg.Reset(spec.ID)
								})
							})
						}
						if shown == 0 {
							ui.Row().Style(s.Width(s.Fill), s.Padding(16), s.Justify(s.Center)).Children(func() {
								ui.Text("No shortcuts match current filter.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
							})
						}
					})
				})
			})

			ui.Row().Style(s.Justify(s.End), s.Width(s.Fill), s.Shrink(0)).Children(func() {
				studioDangerBtn(resetLbl, func() {
					reg.ResetAll()
				})
			})
		})
}

func studioChip(text, tip string, active bool, onClick func()) ui.Element {
	fg := s.Palette.Text
	bg := s.Palette.Background
	border := s.Palette.Border
	weight := s.Regular
	if active {
		fg = s.Palette.Accent
		bg = s.Palette.SurfaceHover
		border = s.Palette.Accent
		weight = s.Semibold
	}
	return ui.ButtonBase().
		Label(text).
		Tooltip(tip).
		OnClick(onClick).
		Style(
			s.Height(24), s.Padding(0, 8), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(border),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorPointer), s.Shrink(0),
		).
		Children(func() {
			ui.Text(text).Style(s.FontSize(11), s.FontWeight(weight), s.TextColor(fg), s.SingleLine(true))
		})
}

func studioDangerBtn(label string, onClick func()) ui.Element {
	return ui.ButtonBase().
		Label(label).
		OnClick(onClick).
		Style(
			s.Height(24), s.Padding(0, 9), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(s.Hex("#DC2626")),
			s.BorderWidth(1), s.BorderColor(s.Hex("#DC2626")),
			s.TextColor(s.Hex("#FFFFFF")),
			s.Hover(s.Opacity(0.88)),
			s.Cursor(s.CursorPointer), s.Shrink(0),
		).
		Children(func() {
			ui.Text(label).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.SingleLine(true))
		})
}
