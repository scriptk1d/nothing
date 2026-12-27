// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package code

import (
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestTokenizeLineAndHeadlessRender(t *testing.T) {
	toks := TokenizeLine(`func Add(a int) string { return "ok" } // sum`, "go")
	var hasKw, hasType, hasStr, hasComment bool
	for _, tk := range toks {
		switch tk.Kind {
		case TokenKeyword:
			hasKw = true
		case TokenTypeOrConst:
			hasType = true
		case TokenString:
			hasStr = true
		case TokenComment:
			hasComment = true
		}
	}
	if !hasKw || !hasType || !hasStr || !hasComment {
		t.Fatalf("expected keyword, type, string, comment tokens, got %+v", toks)
	}

	jsonToks := TokenizeLine(`  "port": 8080,`, "json")
	var hasKey, hasNum bool
	for _, tk := range jsonToks {
		if tk.Kind == TokenKey {
			hasKey = true
		}
		if tk.Kind == TokenNumber {
			hasNum = true
		}
	}
	if !hasKey || !hasNum {
		t.Fatalf("expected JSON key and number tokens, got %+v", jsonToks)
	}

	ln, ch := CountLinesAndRunes("alpha\nbeta\ngamma")
	if ln != 3 || ch != 16 {
		t.Fatalf("unexpected CountLinesAndRunes: lines=%d chars=%d", ln, ch)
	}

	type logRow struct {
		ID   int
		Line string
	}
	logs := make([]logRow, 5000)
	for i := range logs {
		logs[i] = logRow{ID: i + 1, Line: fmt.Sprintf("event-%05d worker healthy", i+1)}
	}
	noteSig := ui.NewSignal("line 1\nline 2")
	selLog := ui.NewSignal(1)

	img := ui.Render(func() {
		ui.Column().Children(func() {
			Textarea(noteSig, TextareaOptions{Height: 80, Monospace: true, ShowMetrics: true})
			CodeBlock("package main\nfunc main() {\n\tprintln(42)\n}", CodeBlockOptions{
				Language:    "go",
				Title:       "main.go",
				LineNumbers: true,
			})
			VirtualList(logs, func(r logRow) int { return r.ID }, VirtualListOptions[logRow, int]{
				Title:     "Live Stream",
				Height:    140,
				RowHeight: 22,
				Selected:  selLog,
				RenderRow: func(item logRow, _ int, _ bool) {
					ui.Text(item.Line)
				},
			})
		})
	}, 520, 480, 1.0)
	if img == nil || img.Bounds().Dx() != 520 {
		t.Fatal("code headless render failed")
	}
}
