// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package code

import (
	"fmt"
	"strings"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestCodeBlockRealClipboardCopyAutoResetFillHeightAnd10KVirtualization(t *testing.T) {
	var sb strings.Builder
	for i := 1; i <= 10500; i++ {
		fmt.Fprintf(&sb, "func handler%05d() int { return %d }\n", i, i)
	}
	bigSource := sb.String()

	if gw := LineNumberGutterWidth(10500); gw <= 28 {
		t.Fatalf("expected 5-digit line number gutter > 28px, got %.1f", gw)
	}

	var hostCtx *ui.Context
	tester := ui.NewTester(func() {
		hostCtx = ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
			CodeBlock(bigSource, CodeBlockOptions{
				Language:    "go",
				Title:       "big.go",
				LineNumbers: true,
				FillHeight:  true,
				// Intentionally leave OnCopy == nil to verify built-in OS clipboard copy!
			})
		})
	}, 760, 560)
	defer tester.Close()

	// 1. Verify FillHeight stretches CodeBlock well past the old 240px MaxHeight cap!
	headerRect, ok1 := tester.Find("big.go")
	row20Rect, ok2 := tester.Find("20")
	if !ok1 || !ok2 {
		t.Fatalf("expected big.go header and line 20 visible in 560px FillHeight container (header=%v row20=%v)", ok1, ok2)
	}
	if row20Rect.Y-headerRect.Y < 320 {
		t.Fatalf("expected FillHeight CodeBlock to stretch beyond 240px cap, got line 20 delta %.1fpx", row20Rect.Y-headerRect.Y)
	}
	// Verify O(visible) virtualization: line 9999 must NOT be mounted while scrolled at top!
	if tester.HasExactText("9999") {
		t.Fatal("expected 10,500-line CodeBlock virtualized via ui.List (line 9999 must not be mounted at top)")
	}

	// 2. Click Copy with OnCopy == nil -> writes OS clipboard, shows "Copied", and resets to "Copy" after 1.5s!
	if err := tester.Click("Copy"); err != nil {
		t.Fatalf("click Copy failed: %v", err)
	}
	if hostCtx == nil || !strings.HasPrefix(hostCtx.Clipboard().Text(), "func handler00001()") {
		t.Fatalf("expected Copy button to write source to OS clipboard when OnCopy==nil, got %q", hostCtx.Clipboard().Text())
	}
	if !tester.HasExactText("Copied") {
		t.Fatal("expected Copy button label to switch to Copied")
	}
	tester.Advance(1600 * time.Millisecond)
	if tester.HasExactText("Copied") || !tester.HasExactText("Copy") {
		t.Fatal("expected Copy button label to reset from Copied back to Copy after 1.5s")
	}
}

func TestEncapsulatedCodeEditorTwoWaySignalAndKeepFocusToolbar(t *testing.T) {
	srcSig := ui.NewSignal("package demo\n")
	var hostCtx *ui.Context

	tester := ui.NewTester(func() {
		hostCtx = ui.Current()
		ui.Column().Style(s.Width(s.Fill), s.Height(s.Fill), s.Padding(8)).Children(func() {
			opts := DefaultEditorOptions("go")
			opts.Title = "demo.go"
			opts.FillHeight = true
			opts.ShowMinimap = true
			TextEditor(srcSig, opts)
		})
	}, 820, 500)
	defer tester.Close()

	// External signal mutation updates the editor buffer cleanly.
	srcSig.Set("package demo\n\nfunc main() {}\n")
	tester.Frame()

	// Copy button copies current editor buffer to OS clipboard and auto-resets after 1.5s.
	if err := tester.Click("Copy"); err != nil {
		t.Fatalf("click editor Copy failed: %v", err)
	}
	if got := hostCtx.Clipboard().Text(); got != "package demo\n\nfunc main() {}\n" {
		t.Fatalf("expected editor Copy to write buffer to clipboard, got %q", got)
	}
	if !tester.HasExactText("Copied") {
		t.Fatal("expected editor Copy label Copied")
	}
	tester.Advance(1600 * time.Millisecond)
	if !tester.HasExactText("Copy") {
		t.Fatal("expected editor Copy label reset to Copy")
	}

	// Toolbar Wrap / Lines / Map toggles work cleanly.
	if err := tester.Click("Toggle Soft Wrap"); err != nil {
		t.Fatalf("toggle wrap failed: %v", err)
	}
	if err := tester.Click("Toggle Line Numbers"); err != nil {
		t.Fatalf("toggle line numbers failed: %v", err)
	}
	if err := tester.Click("Toggle Minimap"); err != nil {
		t.Fatalf("toggle minimap failed: %v", err)
	}
}
