// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package lockscreen

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestLockScreenSetupCooldownUnlockIdleAndHeadlessOverlay(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	st := NewState()
	st.nowFn = func() time.Time { return now }

	// First lock without password enters StageSetup
	st.Lock()
	if !st.Locked.Peek() || st.Stage.Peek() != StageSetup {
		t.Fatalf("expected StageSetup on first lock, got locked=%v stage=%q", st.Locked.Peek(), st.Stage.Peek())
	}

	st.PasswordInput.Set("secret99")
	st.ConfirmInput.Set("secret99")
	if !st.SubmitSetup() || st.Stage.Peek() != StageLocked {
		t.Fatal("expected SubmitSetup to transition to StageLocked")
	}

	// 3 wrong attempts trigger 5s exponential cooldown
	for i := 0; i < 3; i++ {
		if st.Unlock("wrong") {
			t.Fatal("wrong password must not unlock")
		}
	}
	if rem := st.RemainingCooldownSeconds(); rem != 5 {
		t.Fatalf("expected 5s cooldown after 3 failures, got %ds", rem)
	}
	if st.Unlock("secret99") {
		t.Fatal("unlock must be blocked during active cooldown")
	}

	// Advance clock past cooldown and unlock
	now = now.Add(6 * time.Second)
	if !st.Unlock("secret99") || st.Locked.Peek() {
		t.Fatal("expected unlock after cooldown elapsed")
	}

	// Idle timeout re-locks automatically
	now = now.Add(10 * time.Minute)
	if !st.CheckIdleTimeout(5*time.Minute) || !st.Locked.Peek() {
		t.Fatal("expected idle timeout to engage lock")
	}

	// Headless GPU overlay render
	tester := ui.NewTester(func() {
		Render(st, Options{Title: "Session Protected"})
	}, 640, 400)
	defer tester.Close()

	if !tester.HasText("Session Protected") || !tester.HasText("Unlock") {
		t.Fatal("expected lock overlay title and Unlock button")
	}
}
