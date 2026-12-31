// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package updater

import "testing"

func TestHCICancelCheckResetsCheckingState(t *testing.T) {
	ctrl := NewController("0.8.2", Config{Owner: "scriptk1d", Repo: "nothing"})
	ctrl.Checking.Set(true)
	ctrl.CancelCheck()
	if ctrl.Checking.Peek() {
		t.Fatalf("expected Checking=false after CancelCheck")
	}
}
