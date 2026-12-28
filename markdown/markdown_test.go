// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package markdown

import (
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestParseCommonMarkAndGFMBlocks(t *testing.T) {
	doc := strings.Join([]string{
		"# Release Overview",
		"",
		"Setext Subtitle",
		"---------------",
		"",
		"> [!WARNING] Breaking Guard",
		"> Always keep **zero** sibling imports across `atomic_packages`.",
		"",
		"- [x] Complete `topology` Sugiyama DAG layout",
		"- [ ] Ship `markdown` Studio",
		"  - Nested bullet item",
		"1. Ordered item one",
		"",
		"| Name | Align | Score |",
		"| :--- | :---: | ---: |",
		"| Alpha | `mid` | 99 |",
		"| Beta | \\|pipe | 100 |",
		"",
		"```go",
		"fmt.Println(\"ok\")",
		"```",
		"",
		"---",
		"",
		"Check [Docs][docs] and <https://example.com> with foo_bar_baz intact.",
		"",
		"[docs]: https://example.com/docs \"Documentation\"",
	}, "\n")

	blocks := Parse(doc)
	if len(blocks) < 10 {
		t.Fatalf("expected >= 10 blocks, got %d", len(blocks))
	}
	if blocks[0].Kind != BlockHeading || blocks[0].Level != 1 || blocks[0].Text != "Release Overview" {
		t.Fatalf("unexpected H1 block: %+v", blocks[0])
	}
	if blocks[1].Kind != BlockHeading || blocks[1].Level != 2 || blocks[1].Text != "Setext Subtitle" {
		t.Fatalf("unexpected Setext H2 block: %+v", blocks[1])
	}
	if blocks[2].Kind != BlockCallout || blocks[2].Callout != CalloutWarning || blocks[2].CalloutTitle != "Breaking Guard" {
		t.Fatalf("unexpected GFM callout block: %+v", blocks[2])
	}

	var foundTable, foundCode, foundRule, foundRefLink bool
	for _, b := range blocks {
		switch b.Kind {
		case BlockTable:
			foundTable = true
			if len(b.TableHeader) != 3 || b.TableAligns[1] != AlignCenter || b.TableAligns[2] != AlignRight {
				t.Fatalf("unexpected GFM table header/aligns: %+v / %+v", b.TableHeader, b.TableAligns)
			}
			if len(b.TableRows) != 2 || b.TableRows[1][1] != "|pipe" {
				t.Fatalf("unexpected GFM table rows (escaped pipe): %+v", b.TableRows)
			}
		case BlockCode:
			foundCode = true
			if b.Language != "go" || !strings.Contains(b.Code, "Println") {
				t.Fatalf("unexpected code block: %+v", b)
			}
		case BlockRule:
			foundRule = true
		case BlockParagraph:
			if !strings.Contains(b.Text, "foo_bar_baz") {
				t.Fatalf("intraword underscores were mangled: %q", b.Text)
			}
			for _, sp := range b.Spans {
				if sp.Text == "Docs" && sp.LinkURL == "https://example.com/docs" && sp.LinkTitle == "Documentation" {
					foundRefLink = true
				}
			}
		}
	}
	if !foundTable || !foundCode || !foundRule || !foundRefLink {
		t.Fatalf("missing expected blocks: table=%v code=%v rule=%v refLink=%v",
			foundTable, foundCode, foundRule, foundRefLink)
	}

	headings := ExtractHeadings(doc)
	if len(headings) != 2 || headings[0].Slug != "release-overview" {
		t.Fatalf("unexpected headings: %+v", headings)
	}

	stats := ComputeStats(doc)
	if stats.TasksTotal != 2 || stats.TasksDone != 1 {
		t.Fatalf("expected 1/2 tasks done, got %+v", stats)
	}
}

func TestToggleTaskLineAndInteractiveStudio(t *testing.T) {
	st := NewStudioStateWithDocs(SampleDocuments(), "release-plan")
	opts := DefaultStudioOptions()
	var copiedCode string
	var savedDoc DocumentItem
	opts.OnCodeCopy = func(code, _ string) { copiedCode = code }
	opts.OnSave = func(doc DocumentItem) { savedDoc = doc }

	tester := ui.NewTester(func() {
		RenderStudio(st, opts)
	}, 1220, 760)
	defer tester.Close()

	// 1. Verify initial task count is 2/3 done, then click the unchecked task checkbox in Preview!
	beforeStats := ComputeStats(st.Text())
	if beforeStats.TasksDone != 2 || beforeStats.TasksTotal != 3 {
		t.Fatalf("expected initial 2/3 tasks done, got %+v", beforeStats)
	}

	// Find the unchecked task line index dynamically from parsed blocks.
	uncheckedLine := -1
	for _, b := range Parse(st.Text()) {
		if b.Kind == BlockTaskItem && !b.Checked {
			uncheckedLine = b.SourceLine
			break
		}
	}
	if uncheckedLine < 0 {
		t.Fatal("failed to find unchecked task block")
	}
	if err := tester.Click("md-task:" + strings.TrimSpace(itoaTest(uncheckedLine))); err != nil {
		t.Fatalf("failed to click interactive task checkbox: %v", err)
	}
	afterStats := ComputeStats(st.Text())
	if afterStats.TasksDone != 3 {
		t.Fatalf("expected clicking task checkbox in Preview to update editor buffer to 3/3 done, got %+v", afterStats)
	}

	// 2. Scroll Preview pane down to the embedded code block and click Copy.
	prevRect, ok := tester.Find("markdown-preview")
	if !ok {
		t.Fatal("failed to locate markdown-preview")
	}
	tester.Scroll(ui.Point{X: prevRect.X + prevRect.W*0.5, Y: prevRect.Y + prevRect.H*0.5}, 0, 320)
	if err := tester.Click("md-copy:1"); err != nil {
		t.Fatalf("failed to click md-copy:1: %v", err)
	}
	if !strings.Contains(copiedCode, "RenderStudio") {
		t.Fatalf("expected code copy callback to receive Go snippet, got %q", copiedCode)
	}

	// 3. Click formatting button "Callout" and verify snippet insertion + Undo.
	lenBefore := len(st.Text())
	if err := tester.Click("md-fmt:callout"); err != nil {
		t.Fatalf("failed to click md-fmt:callout: %v", err)
	}
	if len(st.Text()) <= lenBefore || !strings.Contains(st.Text(), "Key architectural note.") {
		t.Fatal("expected md-fmt:callout to insert callout snippet into buffer")
	}

	// 4. Switch view modes (Preview -> Edit -> Split) via real button clicks.
	if err := tester.Click("md-mode:preview"); err != nil {
		t.Fatalf("click md-mode:preview: %v", err)
	}
	if st.Mode.Peek() != ModePreview {
		t.Fatalf("expected ModePreview, got %s", st.Mode.Peek())
	}
	if err := tester.Click("md-mode:split"); err != nil {
		t.Fatalf("click md-mode:split: %v", err)
	}

	// 5. Switch active document in Explorer sidebar & click Save Document.
	if err := tester.Click("md-doc:incident-playbook"); err != nil {
		t.Fatalf("click md-doc:incident-playbook: %v", err)
	}
	if st.ActiveDocID.Peek() != "incident-playbook" || !strings.Contains(st.Text(), "Edge Latency Playbook") {
		t.Fatalf("expected Explorer click to load incident-playbook, got active=%q", st.ActiveDocID.Peek())
	}
	if err := tester.Click("md-save"); err != nil {
		t.Fatalf("click md-save: %v", err)
	}
	if savedDoc.ID != "incident-playbook" {
		t.Fatalf("expected Save Document to persist incident-playbook, got %+v", savedDoc)
	}
}

func itoaTest(n int) string {
	if n == 0 {
		return "0"
	}
	var digits [20]byte
	i := len(digits)
	for n > 0 {
		i--
		digits[i] = byte('0' + n%10)
		n /= 10
	}
	return string(digits[i:])
}

func TestInlineImagesAndExportHTML(t *testing.T) {
	src := strings.Join([]string{
		"# Safe <script> Title",
		"",
		`Status ![CI Badge](https://example.com/ci.svg "CI") and [Evil](javascript:alert(1)).`,
		"",
		"> [!TIP] Speed",
		"> Use `ExportHTML`.",
		"",
		"- [x] Done",
		"- [ ] Pending",
	}, "\n")

	out := ExportHTML(src)
	if !strings.Contains(out, `<h1 id="safe-script-title">Safe &lt;script&gt; Title</h1>`) {
		t.Fatalf("expected XSS-escaped heading with slug id, got:\n%s", out)
	}
	if !strings.Contains(out, `<img src="https://example.com/ci.svg" alt="CI Badge" title="CI" />`) {
		t.Fatalf("expected rendered <img> tag, got:\n%s", out)
	}
	if strings.Contains(out, "javascript:") {
		t.Fatalf("expected javascript: URI to be sanitized, got:\n%s", out)
	}
	if !strings.Contains(out, `markdown-alert-tip`) || !strings.Contains(out, `type="checkbox" disabled checked`) {
		t.Fatalf("expected GFM callout and task list HTML, got:\n%s", out)
	}
}
