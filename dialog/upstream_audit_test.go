// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package dialog

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestConfirmEscapeInvokesOnCancelAndCustomTypedPrompt(t *testing.T) {
	open := ui.NewSignal(true)
	cancelCount := 0

	tt := ui.NewTester(func() {
		Confirm(ConfirmConfig{
			Open:             open,
			Title:            "Destroy Instance",
			Severity:         SeverityDanger,
			RequireTypedText: "vm-100",
			TypedPromptLabel: "Enter vm-100 below:",
			OnCancel:         func() { cancelCount++ },
		})
	}, 640, 420)
	defer tt.Close()

	if !tt.HasText("Enter vm-100 below:") {
		t.Fatal("expected custom TypedPromptLabel rendered")
	}
	tt.Key(0, ui.KeyEscape)
	if open.Peek() {
		t.Fatal("expected Escape to close Confirm dialog")
	}
	if cancelCount != 1 {
		t.Fatalf("expected Escape to invoke OnCancel once, got %d", cancelCount)
	}
}

func TestCredentialPromptTwoModeValidationAndSubmit(t *testing.T) {
	open := ui.NewSignal(true)
	mode := ui.NewSignal("su")
	acc := ui.NewSignal("")
	pw := ui.NewSignal("secret")
	var got CredentialResult

	tt := ui.NewTester(func() {
		CredentialPrompt(CredentialConfig{
			Open:           open,
			Mode:           mode,
			Account:        acc,
			Password:       pw,
			Title:          "Privilege Escalation",
			TargetSummary:  "prod-node-01",
			CommandPreview: "pvesh get /cluster/resources",
			Modes: []CredentialMode{
				{ID: "sudo", Label: "Sudo Password"},
				{ID: "su", Label: "Root Account (su)"},
			},
			OnSubmit: func(r CredentialResult) { got = r },
		})
	}, 640, 480)
	defer tt.Close()

	// Empty account in su mode must block submit and stay open
	_ = tt.Click("Authorize")
	if !open.Peek() {
		t.Fatal("expected empty su account to block submit")
	}
	acc.Set("root")
	tt.Frame()
	_ = tt.Click("Authorize")
	if open.Peek() || got.Mode != "su" || got.Account != "root" || got.Password != "secret" {
		t.Fatalf("unexpected credential submit result: open=%v got=%+v", open.Peek(), got)
	}
}
