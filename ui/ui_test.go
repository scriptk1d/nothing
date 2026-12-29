// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package ui

import "testing"

func TestReactiveSignalsLayoutAndHeadlessTester(t *testing.T) {
	count := NewSignal(1)
	doubled := NewMemo(func() int { return count.Get() * 2 })
	if doubled.Peek() != 2 {
		t.Fatalf("expected initial memo=2, got %d", doubled.Peek())
	}

	ks, err := ParseKeyShortcut("Alt+Space")
	if err != nil || ks.Mods != Alt || ks.Key != KeySpace {
		t.Fatalf("ParseKeyShortcut(Alt+Space) = %+v, err=%v", ks, err)
	}

	tester := NewTester(func() {
		Column().Children(func() {
			Button("Increment").OnClick(func() {
				count.Set(count.Peek() + 1)
			})
			Show(func() bool { return doubled.Get() >= 4 }, func() {
				Text("Reached Four")
			})
		})
	}, 420, 240)
	defer tester.Close()

	if tester.HasExactText("Reached Four") {
		t.Fatal("expected conditional text hidden before click")
	}
	if err := tester.Click("Increment"); err != nil {
		t.Fatalf("tester.Click failed: %v", err)
	}
	if count.Peek() != 2 || doubled.Peek() != 4 {
		t.Fatalf("expected count=2 doubled=4, got %d / %d", count.Peek(), doubled.Peek())
	}
	if !tester.HasExactText("Reached Four") {
		t.Fatal("expected conditional text visible after click")
	}
}
