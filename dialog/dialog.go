// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package dialog provides atomic, zero-sibling-dependency modal dialog styling and
// declarative modal overlays built on MyGo's native ui.DialogBase (providing Escape
// dismiss, backdrop dismiss, modal focus trapping, and focus restoration).
package dialog

import (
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

// BackdropAlpha is the standardized backdrop scrim opacity for modal dialogs.
const BackdropAlpha = 0.60

var svgClose = ui.MustParseSVG([]byte(
	`<svg viewBox="0 0 16 16"><path d="M4.28 3.22a.75.75 0 0 0-1.06 1.06L6.94 8l-3.72 3.72a.75.75 0 1 0 1.06 1.06L8 9.06l3.72 3.72a.75.75 0 1 0 1.06-1.06L9.06 8l3.72-3.72a.75.75 0 0 0-1.06-1.06L8 6.94z"/></svg>`))

// BackdropColor returns the unified modal backdrop scrim color.
func BackdropColor() s.Color {
	return s.RGBA(0, 0, 0, BackdropAlpha)
}

// ApplyPanelStyle applies standardized chrome to compact alert or form modals.
func ApplyPanelStyle(panel ui.Element, preferredW float32) {
	w := preferredW
	if w <= 0 {
		w = 460
	}
	panel.Role(ui.RoleDialog).Style(
		s.Width(w),
		s.MinWidth(0),
		s.MaxWidth(s.Percent(95)),
		s.MaxHeight(s.Percent(92)),
		s.Padding(16, 20),
		rad(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.BorderStrong),
		s.Shadow(s.BoxShadow{Y: 10, Blur: 28, Color: s.RGBA(0, 0, 0, 0.42)}),
		s.Overflow(s.Clip),
	)
}

// Config configures a declarative Modal dialog mounted via Render.
type Config struct {
	Open         *ui.Signal[bool]
	Title        string
	Subtitle     string
	CloseTooltip string
	Width        float32
	Body         func()
	Footer       func()
}

// Render mounts a reactive modal overlay bound to cfg.Open using ui.DialogBase,
// handling Escape key dismiss, backdrop click dismiss, Tab focus trapping, and
// automatic trigger focus restoration.
func Render(cfg Config) {
	if cfg.Open == nil {
		return
	}
	ui.DialogBase(cfg.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Padding(16),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(BackdropColor()),
		)
		panel.Style(s.Gap(12))
		ApplyPanelStyle(panel, cfg.Width)

		if cfg.Title != "" || cfg.Subtitle != "" {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
				ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
					if cfg.Title != "" {
						ui.Text(cfg.Title).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					}
					if cfg.Subtitle != "" {
						ui.Text(cfg.Subtitle).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
					}
				})
				closeTip := cfg.CloseTooltip
				if closeTip == "" {
					closeTip = "Close (Esc)"
				}
				ui.ButtonBase().
					Label(closeTip).
					Tooltip(closeTip).
					OnClick(func() { cfg.Open.Set(false) }).
					Style(
						s.Width(24), s.Height(24), rad(4),
						s.Align(s.Center), s.Justify(s.Center),
						s.TextColor(s.Palette.TextMuted),
						s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
						s.Cursor(s.CursorPointer), s.Shrink(0),
					).
					Children(func() {
						ui.Icon(svgClose).Style(s.Width(12), s.Height(12))
					})
			})
		}
		if cfg.Body != nil {
			cfg.Body()
		}
		if cfg.Footer != nil {
			ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8)).Children(cfg.Footer)
		}
	})
}

// Severity classifies the consequence level of a confirmation dialog (UI2-4).
type Severity string

const (
	SeverityInfo    Severity = "info"
	SeverityWarning Severity = "warning"
	SeverityDanger  Severity = "danger"
)

// ConfirmConfig configures a consequence-aware confirmation modal (UI2-1, UI2-4, UI2-5).
// For SeverityDanger, Cancel receives initial focus and Enter never executes the
// destructive action; RequireTypedText gates confirmation behind an explicit phrase.
type ConfirmConfig struct {
	Open                   *ui.Signal[bool]
	Title                  string
	Message                string
	Impact                 string
	Severity               Severity
	ConfirmLabel           string
	CancelLabel            string
	TypedPromptLabel       string
	TypedDisabledReason    string
	CloseTooltip           string
	RequireTypedText       string
	PreventBackdropDismiss bool
	Width                  float32
	OnConfirm              func()
	OnCancel               func()
}

// Confirm mounts a severity-graded confirmation dialog with safe-default focus
// and optional typed-phrase protection for irreversible actions.
func Confirm(cfg ConfirmConfig) {
	if cfg.Open == nil {
		return
	}
	sev := cfg.Severity
	if sev == "" {
		sev = SeverityInfo
	}
	confirmLbl := cfg.ConfirmLabel
	if confirmLbl == "" {
		if sev == SeverityDanger {
			confirmLbl = "Delete"
		} else {
			confirmLbl = "Confirm"
		}
	}
	cancelLbl := cfg.CancelLabel
	if cancelLbl == "" {
		cancelLbl = "Cancel"
	}
	required := strings.TrimSpace(cfg.RequireTypedText)
	typedSig := ui.NewSignal("")
	closeTip := cfg.CloseTooltip
	if closeTip == "" {
		closeTip = "Close (Esc)"
	}

	explicitClose := false
	cancelDispatched := false
	ui.Watch(cfg.Open.Get, func(on, was bool) {
		if on {
			explicitClose = false
			cancelDispatched = false
			return
		}
		typedSig.Set("")
		if was && !on && !explicitClose && !cancelDispatched {
			cancelDispatched = true
			if cfg.OnCancel != nil {
				cfg.OnCancel()
			}
		}
	})

	dismiss := func() {
		explicitClose = true
		already := cancelDispatched
		cancelDispatched = true
		cfg.Open.Set(false)
		if !already && cfg.OnCancel != nil {
			cfg.OnCancel()
		}
	}

	ui.DialogBase(cfg.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Padding(16),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(BackdropColor()),
		)
		if cfg.PreventBackdropDismiss {
			backdrop.OnClick(func() {})
		}
		panel.Style(s.Gap(12))
		ApplyPanelStyle(panel, cfg.Width)

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Shrink(0)).Children(func() {
			titleCol := s.Palette.Text
			if sev == SeverityDanger {
				titleCol = s.Palette.Danger
			} else if sev == SeverityWarning {
				titleCol = s.Palette.Warning
			}
			ui.Text(cfg.Title).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(titleCol), s.Grow(1), s.MinWidth(0))
			ui.ButtonBase().
				Label(closeTip).
				Tooltip(closeTip).
				OnClick(dismiss).
				Style(
					s.Width(24), s.Height(24), rad(4),
					s.Align(s.Center), s.Justify(s.Center),
					s.TextColor(s.Palette.TextMuted),
					s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
					s.Cursor(s.CursorPointer), s.Shrink(0),
				).
				Children(func() {
					ui.Icon(svgClose).Style(s.Width(12), s.Height(12))
				})
		})

		if cfg.Message != "" {
			ui.Text(cfg.Message).Style(s.FontSize(11.5), s.TextColor(s.Palette.Text))
		}
		if cfg.Impact != "" {
			accent := s.Palette.Accent
			if sev == SeverityDanger {
				accent = s.Palette.Danger
			} else if sev == SeverityWarning {
				accent = s.Palette.Warning
			}
			ui.Box().Style(
				s.Width(s.Fill), s.Padding(8, 10), rad(5),
				s.Background(accent.Alpha(0.12)),
				s.BorderWidth(1, 1, 1, 3), s.BorderColor(accent.Alpha(0.55)),
			).Children(func() {
				ui.Text(cfg.Impact).Style(s.FontSize(11), s.TextColor(s.Palette.Text))
			})
		}
		if required != "" {
			promptLbl := cfg.TypedPromptLabel
			if promptLbl == "" {
				promptLbl = "Type " + required + " to confirm:"
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				ui.Text(promptLbl).Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted))
				ui.TextInputBase(typedSig).
					Placeholder(required).
					Style(
						s.Width(s.Fill), s.Height(28), s.Padding(4, 8), rad(5),
						s.Background(s.Palette.Background),
						s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
						s.FontSize(11.5), s.TextColor(s.Palette.Text),
					)
			})
		}

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8)).Children(func() {
			cancelBtn := ui.ButtonBase().
				Label(cancelLbl).
				OnClick(dismiss).
				Style(
					s.Height(28), s.Padding(0, 12), rad(5),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(s.Palette.SurfaceHover),
					s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
					s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text),
					s.Hover(s.Background(s.Palette.Border)),
					s.Cursor(s.CursorPointer),
				)
			if sev == SeverityDanger {
				cancelBtn.AutoFocus()
			}
			cancelBtn.Children(func() {
				ui.Text(cancelLbl).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			})

			ui.Dynamic(func() {
				ready := required == "" || strings.TrimSpace(typedSig.Get()) == required
				bg := s.Palette.Accent
				fg := s.Palette.AccentText
				if sev == SeverityDanger {
					bg = s.Hex("#dc2626")
					fg = s.Hex("#ffffff")
				} else if sev == SeverityWarning {
					bg = s.Hex("#d97706")
					fg = s.Hex("#ffffff")
				}
				btn := ui.ButtonBase().
					Label(confirmLbl).
					Disabled(!ready)
				if !ready {
					disTip := cfg.TypedDisabledReason
					if disTip == "" {
						disTip = "Type " + required + " to enable this action"
					}
					btn.Tooltip(disTip)
				} else {
					btn.OnClick(func() {
						explicitClose = true
						cancelDispatched = true
						cfg.Open.Set(false)
						if cfg.OnConfirm != nil {
							cfg.OnConfirm()
						}
					})
				}
				op := float32(1.0)
				cur := s.CursorPointer
				if !ready {
					op = 0.45
					cur = s.CursorDefault
				}
				btn.Style(
					s.Height(28), s.Padding(0, 14), rad(5),
					s.Align(s.Center), s.Justify(s.Center),
					s.Background(bg), s.TextColor(fg), s.Opacity(op),
					s.Cursor(cur),
				).Children(func() {
					ui.Text(confirmLbl).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(fg))
				})
			})
		})
	})
}
