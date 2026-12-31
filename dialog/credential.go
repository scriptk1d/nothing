// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package dialog

import (
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// CredentialMode identifies a privilege escalation or authentication tier.
type CredentialMode struct {
	ID    string
	Label string
}

// CredentialResult carries the submitted privilege escalation credential.
type CredentialResult struct {
	Mode     string
	Account  string
	Password string
	Remember bool
}

// CredentialConfig configures a non-layout-shifting privilege or credential prompt modal.
type CredentialConfig struct {
	Open                *ui.Signal[bool]
	Mode                *ui.Signal[string]
	Account             *ui.Signal[string]
	Password            *ui.Signal[string]
	Remember            *ui.Signal[bool]
	ErrorText           *ui.Signal[string]
	Title               string
	TargetSummary       string
	CommandPreview      string
	Modes               []CredentialMode
	AccountModeID       string
	AccountLabel        string
	AccountPlaceholder  string
	PasswordLabel       string
	PasswordPlaceholder string
	RememberLabel       string
	SubmitLabel         string
	CancelLabel         string
	CloseTooltip        string
	Width               float32
	OnSubmit            func(CredentialResult)
	OnCancel            func()
}

// CredentialPrompt mounts a reusable privilege escalation / credential modal (e.g. sudo -> root/su fallback)
// keeping transient authentication prompts inside a focused modal overlay instead of shifting page layout.
func CredentialPrompt(cfg CredentialConfig) {
	if cfg.Open == nil {
		return
	}
	modeSig := cfg.Mode
	if modeSig == nil {
		defMode := "sudo"
		if len(cfg.Modes) > 0 {
			defMode = cfg.Modes[0].ID
		}
		modeSig = ui.NewSignal(defMode)
	}
	accSig := cfg.Account
	if accSig == nil {
		accSig = ui.NewSignal("root")
	}
	pwSig := cfg.Password
	if pwSig == nil {
		pwSig = ui.NewSignal("")
	}
	remSig := cfg.Remember
	if remSig == nil {
		remSig = ui.NewSignal(true)
	}
	errSig := cfg.ErrorText
	if errSig == nil {
		errSig = ui.NewSignal("")
	}

	submitLbl := cfg.SubmitLabel
	if submitLbl == "" {
		submitLbl = "Authorize"
	}
	cancelLbl := cfg.CancelLabel
	if cancelLbl == "" {
		cancelLbl = "Cancel"
	}
	closeTip := cfg.CloseTooltip
	if closeTip == "" {
		closeTip = "Close (Esc)"
	}
	accModeID := cfg.AccountModeID
	if accModeID == "" {
		accModeID = "su"
	}

	explicitClose := false
	cancelDispatched := false
	ui.Watch(cfg.Open.Get, func(on, was bool) {
		if on {
			explicitClose = false
			cancelDispatched = false
			return
		}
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

	submit := func() {
		if strings.TrimSpace(pwSig.Peek()) == "" {
			errSig.Set("Password is required.")
			return
		}
		if modeSig.Peek() == accModeID && strings.TrimSpace(accSig.Peek()) == "" {
			errSig.Set("Account name is required.")
			return
		}
		res := CredentialResult{
			Mode:     modeSig.Peek(),
			Account:  strings.TrimSpace(accSig.Peek()),
			Password: pwSig.Peek(),
			Remember: remSig.Peek(),
		}
		explicitClose = true
		cancelDispatched = true
		cfg.Open.Set(false)
		if cfg.OnSubmit != nil {
			cfg.OnSubmit(res)
		}
	}

	ui.DialogBase(cfg.Open, func(backdrop, panel ui.Element) {
		backdrop.Style(
			s.Padding(16),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(BackdropColor()),
		)
		w := cfg.Width
		if w <= 0 {
			w = 460
		}
		panel.Style(s.Gap(10))
		ApplyPanelStyle(panel, w)

		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Text(cfg.Title).Style(s.FontSize(13.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text), s.Grow(1), s.MinWidth(0))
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

		if cfg.TargetSummary != "" || cfg.CommandPreview != "" {
			ui.Column().Style(
				s.Width(s.Fill), s.Padding(8, 10), rad(5), s.Gap(3),
				s.Background(s.Palette.Background),
				s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			).Children(func() {
				if cfg.TargetSummary != "" {
					ui.Text(cfg.TargetSummary).Style(s.FontSize(11), s.TextColor(s.Palette.Accent), s.SingleLine(true))
				}
				if cfg.CommandPreview != "" {
					ui.Text("$ "+cfg.CommandPreview).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
				}
			})
		}

		ui.Show(func() bool { return errSig.Get() != "" }, func() {
			ui.Text(errSig).Style(s.FontSize(11), s.TextColor(s.Palette.Danger))
		})

		if len(cfg.Modes) > 1 {
			ui.Dynamic(func() {
				cur := modeSig.Get()
				ui.Row().Role(ui.RoleTabList).Style(
					s.Width(s.Fill), s.Padding(3), rad(6), s.Gap(4),
					s.Background(s.Palette.Background),
					s.BorderWidth(1), s.BorderColor(s.Palette.Border),
				).Children(func() {
					for _, item := range cfg.Modes {
						m := item
						active := cur == m.ID
						bg := s.Transparent
						fg := s.Palette.TextMuted
						if active {
							bg = s.Palette.Accent
							fg = s.Palette.AccentText
						}
						ui.ButtonBase().
							Role(ui.RoleTab).
							Checked(active).
							Focusable().
							Label(m.Label).
							OnClick(func() { modeSig.Set(m.ID) }).
							Style(
								s.Grow(1), s.MinHeight(24), s.Padding(4, 8), rad(4),
								s.Background(bg), s.Align(s.Center), s.Justify(s.Center),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Text(m.Label).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(fg), s.SingleLine(true))
							})
					}
				})
			})
		}

		ui.Show(func() bool { return modeSig.Get() == accModeID }, func() {
			lbl := cfg.AccountLabel
			if lbl == "" {
				lbl = "Privileged Account"
			}
			ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
				ui.Text(lbl).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				ui.TextInput(accSig).Placeholder(cfg.AccountPlaceholder).Style(s.Width(s.Fill))
			})
		})

		pwLbl := cfg.PasswordLabel
		if pwLbl == "" {
			pwLbl = "Password"
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Text(pwLbl).Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
			ui.TextInput(pwSig).Password(true).Placeholder(cfg.PasswordPlaceholder).OnSubmit(submit).Style(s.Width(s.Fill))
		})

		if cfg.RememberLabel != "" {
			ui.Checkbox(remSig, cfg.RememberLabel)
		}

		ui.Row().Style(s.Width(s.Fill), s.Justify(s.End), s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.ButtonBase().Label(cancelLbl).OnClick(dismiss).Style(
				s.Height(28), s.Padding(0, 12), rad(5),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Palette.SurfaceHover),
				s.BorderWidth(1), s.BorderColor(s.Palette.BorderStrong),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Text(cancelLbl).Style(s.FontSize(11.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text))
			})

			ui.ButtonBase().Label(submitLbl).OnClick(submit).Style(
				s.Height(28), s.Padding(0, 14), rad(5),
				s.Align(s.Center), s.Justify(s.Center),
				s.Background(s.Palette.Accent),
				s.Cursor(s.CursorPointer),
			).Children(func() {
				ui.Text(submitLbl).Style(s.FontSize(11.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.AccentText))
			})
		})
	})
}
