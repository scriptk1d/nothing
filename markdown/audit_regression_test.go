// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package markdown

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMarkdownRenderViewRealClipboardCopyAutoResetAndChromeless(t *testing.T) {
	md := "# Guide\n\n```go\nfmt.Println(\"hello\")\n```\n"
	var hostCtx *ui.Context

	tester := ui.NewTester(func() {
		hostCtx = ui.Current()
		RenderView(md, ViewOptions{
			Chromeless: true,
			// Intentionally leave OnCodeCopy == nil to test built-in clipboard copy!
		})
	}, 640, 360)
	defer tester.Close()

	if err := tester.Click("Copy"); err != nil {
		t.Fatalf("click Copy failed: %v", err)
	}
	if hostCtx == nil || !strings.Contains(hostCtx.Clipboard().Text(), `fmt.Println("hello")`) {
		t.Fatalf("expected Markdown code block Copy to write to OS clipboard when OnCodeCopy==nil, got %q",
			hostCtx.Clipboard().Text())
	}
	if !tester.HasExactText("Copied") {
		t.Fatal("expected Copy button to transition to Copied")
	}
	tester.Advance(1600 * time.Millisecond)
	if tester.HasExactText("Copied") || !tester.HasExactText("Copy") {
		t.Fatal("expected Markdown Copy button to reset back to Copy after 1.5s")
	}
}
