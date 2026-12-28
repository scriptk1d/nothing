// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package main

import (
	"fmt"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/scriptk1d/nothing/badge"
	"github.com/scriptk1d/nothing/button"
	"github.com/scriptk1d/nothing/card"
	"github.com/scriptk1d/nothing/feedback"
	"github.com/scriptk1d/nothing/icons"
	"github.com/scriptk1d/nothing/input"
	"github.com/scriptk1d/nothing/loading"
)

func (a *showcaseState) renderLoadingDemo() {
	specs := loading.All()

	ui.Column().Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Padding(12, 16),
		s.Gap(10),
		s.Overflow(s.Scroll),
	).Children(func() {
		// Row 1: 12 GPU Vector Loading Indicators Gallery with live Tone, Size & Play/Pause controls
		card.Card(func() {
			card.Header(
				icons.Refresh,
				"GPU Vector Loading Animations (nothing/loading)",
				"12 zero-layout vsync paint-clock indicators (p.Now + p.AnimationFrame) with ReduceMotion & phase-exact Pause/Resume",
				func() {
					ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
						input.Segmented([]input.SegmentOption{
							{Key: string(loading.ToneAccent), Label: "Accent"},
							{Key: string(loading.ToneSuccess), Label: "Success"},
							{Key: string(loading.ToneWarning), Label: "Warning"},
							{Key: string(loading.ToneDanger), Label: "Danger"},
							{Key: string(loading.ToneNeutral), Label: "Neutral"},
						}, a.loaderTone, func(v string) {
							a.statusToast.Set("Switched loading indicator tone to " + v)
						})

						input.Segmented([]input.SegmentOption{
							{Key: "22", Label: "22px"},
							{Key: "30", Label: "30px"},
							{Key: "38", Label: "38px"},
						}, a.loaderSize, nil)

						ui.Dynamic(func() {
							paused := a.loaderPaused.Get()
							label := "Pause Motion"
							if paused {
								label = "Resume Motion"
							}
							button.Chip(label, "Freeze or resume all indicators at exact phase", paused, func() {
								a.loaderPaused.Update(func(v bool) bool { return !v })
							})
						})
					})
				},
			)

			// 4x3 Showcase Grid of all 12 vector animations
			ui.Dynamic(func() {
				tone := loading.Tone(a.loaderTone.Get())
				size := float32(30)
				switch a.loaderSize.Get() {
				case "22":
					size = 22
				case "38":
					size = 38
				}
				selectedVariant := a.loaderSelected.Get()

				for row := 0; row < 3; row++ {
					rIdx := row
					ui.Row().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						for col := 0; col < 4; col++ {
							idx := rIdx*4 + col
							if idx >= len(specs) {
								continue
							}
							sp := specs[idx]
							isSel := selectedVariant == string(sp.Variant)
							borderCol := s.Palette.Border
							bgCol := s.Palette.Background
							if isSel {
								borderCol = s.Palette.Accent
								bgCol = s.Palette.Accent.Alpha(0.08)
							}

							ui.Column().
								Label("Variant "+sp.Name).
								OnClick(func() {
									a.loaderSelected.Set(string(sp.Variant))
									a.statusToast.Set(fmt.Sprintf("Selected loading.Render(%q) for overlay preview", sp.Variant))
								}).
								Style(
									s.Grow(1),
									s.Basis(0),
									s.MinWidth(0),
									s.Padding(10, 10),
									s.Gap(6),
									showcaseRad(6),
									s.Align(s.Center),
									s.Background(bgCol),
									s.BorderWidth(1),
									s.BorderColor(borderCol),
									s.Hover(s.BorderColor(s.Palette.Accent), s.Background(s.Palette.SurfaceHover)),
									s.Cursor(s.CursorPointer),
								).
								Children(func() {
									ui.Box().Style(
										s.Width(s.Fill),
										s.Height(44),
										s.Align(s.Center),
										s.Justify(s.Center),
									).Children(func() {
										sp.New(loading.Options{
											Size:   size,
											Tone:   tone,
											Label:  sp.Name,
											Paused: a.loaderPaused.Get,
										})
									})
									ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
										ui.Text(sp.Name).Style(
											s.FontSize(11.5),
											s.FontWeight(s.Semibold),
											s.TextColor(s.Palette.Text),
											s.SingleLine(true),
										)
										ui.Text(string(sp.Variant)).Style(
											s.Font("monospace"),
											s.FontSize(9.5),
											s.TextColor(s.Palette.TextMuted),
											s.SingleLine(true),
										)
									})
									ui.Text(sp.Description).Style(
										s.FontSize(10),
										s.TextColor(s.Palette.TextMuted),
										s.SingleLine(true),
										s.Overflow(s.Clip),
									)
								})
						}
					})
				}
			})
		})

		// Row 2: 3 Columns — Loading Buttons & Inline | Indeterminate & Shimmer Bars + Skeletons | Interactive Container Overlay
		ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Stretch)).Children(func() {
			// Column 1: Busy/Loading Buttons & Inline Status Rows
			card.Card(func() {
				card.Header(
					icons.Bolt,
					"Loading Buttons & Inline Status",
					"Zero-coupled button.Options{Loading: true} & loading.Inline",
					func() {
						ui.Dynamic(func() {
							busy := a.loaderBtnBusy.Get()
							lbl := "Set Idle"
							if !busy {
								lbl = "Set Busy"
							}
							button.SecondarySM(lbl, func() {
								a.loaderBtnBusy.Update(func(v bool) bool { return !v })
							})
						})
					},
				)

				ui.Dynamic(func() {
					busy := a.loaderBtnBusy.Get()
					ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Wrap(true)).Children(func() {
						button.Render(button.Options{
							Label:        "Deploy Cluster",
							LoadingLabel: "Deploying...",
							Variant:      button.VariantPrimary,
							Size:         button.SizeMD,
							Loading:      busy,
							OnClick: func() {
								a.loaderBtnBusy.Set(true)
								a.statusToast.Set("Triggered busy state on Deploy Cluster button")
							},
						})
						button.Render(button.Options{
							Label:        "Sync Index",
							LoadingLabel: "Syncing...",
							Variant:      button.VariantSecondary,
							Size:         button.SizeMD,
							Loading:      busy,
							OnClick: func() {
								a.loaderBtnBusy.Set(true)
							},
						})
						button.Render(button.Options{
							Label:        "Purge Cache",
							LoadingLabel: "Purging...",
							Variant:      button.VariantDanger,
							Size:         button.SizeSM,
							Loading:      busy,
							OnClick: func() {
								a.loaderBtnBusy.Set(true)
							},
						})
					})
				})

				card.Divider("INLINE STATUS ROWS")
				ui.Column().Style(s.Width(s.Fill), s.Gap(7)).Children(func() {
					loading.InlineVariant(loading.VariantConic, "Compiling SPIR-V pipeline shaders...", loading.Options{
						Size:   14,
						Tone:   loading.ToneAccent,
						Paused: a.loaderPaused.Get,
					})
					loading.InlineVariant(loading.VariantDotsBounce, "Streaming workspace diagnostics", loading.Options{
						Size:   12,
						Tone:   loading.ToneSuccess,
						Paused: a.loaderPaused.Get,
					})
					loading.InlineVariant(loading.VariantBarsWave, "Sampling audio & frame telemetry", loading.Options{
						Size:   14,
						Tone:   loading.ToneWarning,
						Paused: a.loaderPaused.Get,
					})
				})
			}, s.Grow(1), s.Basis(0))

			// Column 2: Indeterminate Shuttle Bars, Shimmer Progress & Shimmer Skeletons
			card.Card(func() {
				card.Header(
					icons.Cpu,
					"Shuttle Bars & Shimmer Skeletons",
					"loading.Bar (indeterminate & shimmer) + loading.SkeletonCard",
					nil,
				)
				loading.Bar(loading.BarOptions{
					Indeterminate: true,
					Tone:          loading.ToneAccent,
					Label:         "Indeterminate Shuttle Track",
					Paused:        a.loaderPaused.Get,
				})
				loading.Bar(loading.BarOptions{
					Percent:   74,
					Shimmer:   true,
					ShowValue: true,
					Tone:      loading.ToneSuccess,
					Label:     "Determinate Progress + Specular Shimmer",
					Paused:    a.loaderPaused.Get,
				})
				loading.SkeletonCard(2, a.loaderPaused.Get)
			}, s.Grow(1), s.Basis(0))

			// Column 3: Container-Scoped Scrim Loading Overlay
			card.Card(func() {
				card.Header(
					icons.Shield,
					"Container Loading Overlay",
					"Blocks pointer input inside any Relative pane until dismissed",
					func() {
						ui.Dynamic(func() {
							active := a.loaderOverlay.Get()
							lbl := "Show Overlay"
							if active {
								lbl = "Hide Overlay"
							}
							button.PrimarySM(lbl, func() {
								a.loaderOverlay.Update(func(v bool) bool { return !v })
							})
						})
					},
				)

				ui.Box().Style(
					s.Width(s.Fill),
					s.Height(176),
					s.Position(s.Relative),
					showcaseRad(6),
					s.Padding(12),
					s.Background(s.Palette.Background),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Border),
					s.Overflow(s.Clip),
				).Children(func() {
					ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
						ui.Row().Style(s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center)).Children(func() {
							ui.Text("Shard Snapshot Inspector").Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
							badge.Status("READY", badge.ToneSuccess)
						})
						ui.Text("Underlying interactive controls remain visible beneath the translucent scrim while pointer hits are intercepted.").
							Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Width(s.Fill))
						button.SecondarySM("Run Underlying Action", func() {
							a.toastMgr.Push("Action Executed", "Underlying pane is unlocked and interactive.", feedback.ToneSuccess)
							a.statusToast.Set("Executed underlying pane action")
						})
					})

					ui.Dynamic(func() {
						variant := loading.Variant(a.loaderSelected.Get())
						tone := loading.Tone(a.loaderTone.Get())
						loading.Overlay(a.loaderOverlay.Get, "Rebuilding Graph Index...", loading.OverlayOptions{
							Variant:     variant,
							Tone:        tone,
							Size:        28,
							Subtitle:    "Using variant: " + string(variant),
							CancelLabel: "Cancel Task",
							Paused:      a.loaderPaused.Get,
							OnCancel: func() {
								a.loaderOverlay.Set(false)
								a.statusToast.Set("Cancelled container loading overlay task")
							},
						})
					})
				})
			}, s.Grow(1), s.Basis(0))
		})
	})
}
