// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package markdown provides a zero-coupled CommonMark + GFM Markdown AST parser,
// rich GPU document previewer, and split-pane Markdown Studio built on MyGo.
package markdown

import (
	"strings"
	"unicode"
)

// BlockKind classifies a structural Markdown block.
type BlockKind string

const (
	BlockHeading   BlockKind = "heading"
	BlockParagraph BlockKind = "paragraph"
	BlockCode      BlockKind = "code"
	BlockListItem  BlockKind = "list"
	BlockTaskItem  BlockKind = "task"
	BlockQuote     BlockKind = "quote"
	BlockCallout   BlockKind = "callout"
	BlockRule      BlockKind = "rule"
	BlockTable     BlockKind = "table"
)

// CalloutKind classifies GitHub-flavored alert / callout blocks (`> [!NOTE]`, etc.).
type CalloutKind string

const (
	CalloutNote      CalloutKind = "NOTE"
	CalloutTip       CalloutKind = "TIP"
	CalloutImportant CalloutKind = "IMPORTANT"
	CalloutWarning   CalloutKind = "WARNING"
	CalloutCaution   CalloutKind = "CAUTION"
)

// TableAlign specifies column alignment in a GFM pipe table.
type TableAlign string

const (
	AlignLeft   TableAlign = "left"
	AlignCenter TableAlign = "center"
	AlignRight  TableAlign = "right"
)

// InlineSpan represents one styled inline run inside a Markdown block or table cell.
type InlineSpan struct {
	Text      string
	Bold      bool
	Italic    bool
	Strike    bool
	Code      bool
	LinkURL   string
	LinkTitle string
	IsImage   bool
	LineBreak bool
}

// RefLink holds a resolved `[id]: url "title"` reference link definition.
type RefLink struct {
	URL   string
	Title string
}

// Block represents one parsed structural Markdown block.
type Block struct {
	Kind         BlockKind
	Level        int          // 1..6 for headings
	IndentLevel  int          // 0..N nesting depth for lists, or 1..N for blockquotes
	SourceLine   int          // 0-based starting line index in source document
	Text         string       // Plain display text
	Spans        []InlineSpan // Styled inline runs
	Bullet       string       // "-", "*", "+", or "1." for list items
	Checked      bool         // True for `- [x]` task items
	Callout      CalloutKind  // Non-empty for BlockCallout
	CalloutTitle string       // Optional custom callout title
	Language     string       // Code block language tag (e.g. "go", "json", "sh")
	Code         string       // Raw code content for fenced or indented code blocks
	CodeIndex    int          // 1-based sequential code block index
	TableHeader  []string     // Raw Markdown cells for GFM table header
	TableAligns  []TableAlign // Per-column alignment
	TableRows    [][]string   // Raw Markdown cells per body row
	RefLinks     map[string]RefLink
}

// HeadingEntry describes a document heading extracted for Table of Contents navigation.
type HeadingEntry struct {
	Level      int
	Text       string
	Slug       string
	SourceLine int
}

// Stats summarizes document metrics for status bars.
type Stats struct {
	Lines      int
	Words      int
	Chars      int
	Blocks     int
	TasksTotal int
	TasksDone  int
}

// Parse parses a CommonMark + GFM Markdown document into structured blocks supporting:
//   - ATX (`#`..`######`) and Setext (`===` / `---`) headings
//   - Paragraphs and hard line breaks (2+ trailing spaces, trailing `\`, `<br>`)
//   - Inline emphasis (`***`, `**`, `*`, intraword-safe `__`/`_`, `~~`), multi-backtick “ `code` “,
//     backslash escapes, `[text](url "title")`, `[text][ref]`, and `<https://...>` / `<user@host>` autolinks
//   - Nested blockquotes (`>`, `>>`) and GFM callouts (`> [!NOTE]`, `[!TIP]`, `[!IMPORTANT]`, `[!WARNING]`, `[!CAUTION]`)
//   - Nested ordered (`1.`, `1)`), unordered (`-`, `*`, `+`), and interactive task (`- [ ]`, `- [x]`) lists
//   - Fenced (```` ``` ```` / `~~~`) and 4-space indented code blocks
//   - Horizontal rules (`---`, `***`, `___`)
//   - Aligned GFM pipe tables (`| A | B |` + `| :--- | :---: | ---: |`).
func Parse(src string) []Block {
	normalized := strings.ReplaceAll(src, "\r\n", "\n")
	normalized = strings.ReplaceAll(normalized, "\r", "\n")
	if strings.TrimSpace(normalized) == "" {
		return nil
	}

	rawLines := strings.Split(normalized, "\n")
	refDefs, lineIsRefDef := extractRefLinkDefinitions(rawLines)

	var blocks []Block
	codeSeq := 0

	type paraEntry struct {
		text      string
		hardBreak bool
		lineIdx   int
	}
	var paraEntries []paraEntry
	flushPara := func() {
		if len(paraEntries) == 0 {
			return
		}
		startLine := paraEntries[0].lineIdx
		var sb strings.Builder
		for idx, pe := range paraEntries {
			sb.WriteString(pe.text)
			if idx+1 < len(paraEntries) {
				if pe.hardBreak {
					sb.WriteByte('\n')
				} else {
					sb.WriteByte(' ')
				}
			}
		}
		spans := ParseInline(sb.String(), refDefs)
		blocks = append(blocks, Block{
			Kind:       BlockParagraph,
			SourceLine: startLine,
			Text:       SpansToPlainText(spans),
			Spans:      spans,
			RefLinks:   refDefs,
		})
		paraEntries = nil
	}

	var quoteDepth int
	var quoteStartLine int
	var quoteLines []string
	flushQuote := func() {
		if len(quoteLines) == 0 {
			return
		}
		if quoteDepth == 1 {
			if cKind, cTitle, ok := parseCalloutHeader(quoteLines[0]); ok {
				body := strings.TrimSpace(strings.Join(quoteLines[1:], "\n"))
				spans := ParseInline(body, refDefs)
				blocks = append(blocks, Block{
					Kind:         BlockCallout,
					SourceLine:   quoteStartLine,
					Callout:      cKind,
					CalloutTitle: cTitle,
					Text:         SpansToPlainText(spans),
					Spans:        spans,
					RefLinks:     refDefs,
				})
				quoteLines = nil
				quoteDepth = 0
				return
			}
		}
		joined := strings.Join(quoteLines, "\n")
		spans := ParseInline(joined, refDefs)
		depth := quoteDepth
		if depth < 1 {
			depth = 1
		}
		blocks = append(blocks, Block{
			Kind:        BlockQuote,
			IndentLevel: depth,
			SourceLine:  quoteStartLine,
			Text:        SpansToPlainText(spans),
			Spans:       spans,
			RefLinks:    refDefs,
		})
		quoteLines = nil
		quoteDepth = 0
	}

	for i := 0; i < len(rawLines); i++ {
		if lineIsRefDef[i] {
			flushPara()
			flushQuote()
			continue
		}
		rawLine := rawLines[i]
		trimmed := strings.TrimSpace(rawLine)

		// 1. Fenced code block (` ```lang ` or ` ~~~lang `)
		if fenceChar, fenceLen, info, ok := parseFenceOpen(trimmed); ok {
			flushPara()
			flushQuote()
			startLine := i
			var codeLines []string
			for i = i + 1; i < len(rawLines); i++ {
				if isFenceClose(strings.TrimSpace(rawLines[i]), fenceChar, fenceLen) {
					break
				}
				codeLines = append(codeLines, rawLines[i])
			}
			codeSeq++
			blocks = append(blocks, Block{
				Kind:       BlockCode,
				SourceLine: startLine,
				Language:   info,
				Code:       strings.Join(codeLines, "\n"),
				CodeIndex:  codeSeq,
			})
			continue
		}

		// 2. Setext Heading (`Heading\n=====` -> H1, `Heading\n-----` -> H2)
		if len(paraEntries) > 0 && trimmed != "" {
			if setextLvl, ok := parseSetextUnderline(trimmed); ok {
				startLine := paraEntries[0].lineIdx
				var sb strings.Builder
				for idx, pe := range paraEntries {
					if idx > 0 {
						sb.WriteByte(' ')
					}
					sb.WriteString(pe.text)
				}
				paraEntries = nil
				spans := ParseInline(sb.String(), refDefs)
				blocks = append(blocks, Block{
					Kind:       BlockHeading,
					Level:      setextLvl,
					SourceLine: startLine,
					Text:       SpansToPlainText(spans),
					Spans:      spans,
					RefLinks:   refDefs,
				})
				continue
			}
		}

		if trimmed == "" {
			flushPara()
			flushQuote()
			continue
		}

		// 3. 4-space or 1-tab Indented Code Block
		if len(paraEntries) == 0 && len(quoteLines) == 0 && isIndentedCodeLine(rawLine) && !isIndentedListLine(rawLine) {
			startLine := i
			var codeLines []string
			for i < len(rawLines) {
				ln := rawLines[i]
				if strings.TrimSpace(ln) == "" {
					nextCode := false
					for k := i + 1; k < len(rawLines); k++ {
						if strings.TrimSpace(rawLines[k]) == "" {
							continue
						}
						nextCode = isIndentedCodeLine(rawLines[k]) && !isIndentedListLine(rawLines[k])
						break
					}
					if !nextCode {
						i--
						break
					}
					codeLines = append(codeLines, "")
					i++
					continue
				}
				if !isIndentedCodeLine(ln) || isIndentedListLine(ln) {
					i--
					break
				}
				codeLines = append(codeLines, stripOneCodeIndent(ln))
				i++
			}
			codeSeq++
			blocks = append(blocks, Block{
				Kind:       BlockCode,
				SourceLine: startLine,
				Language:   "text",
				Code:       strings.TrimRight(strings.Join(codeLines, "\n"), "\n"),
				CodeIndex:  codeSeq,
			})
			continue
		}

		// 4. GFM Pipe Table
		if i+1 < len(rawLines) && !lineIsRefDef[i+1] && looksLikeTablePipeRow(trimmed) {
			if aligns, ok := parseTableDelimiterRow(strings.TrimSpace(rawLines[i+1])); ok {
				hdrCells := splitTableCells(trimmed)
				if len(hdrCells) > 0 && len(hdrCells) == len(aligns) {
					flushPara()
					flushQuote()
					startLine := i
					var bodyRows [][]string
					i += 2
					for ; i < len(rawLines); i++ {
						if lineIsRefDef[i] {
							i--
							break
						}
						rowTrim := strings.TrimSpace(rawLines[i])
						if rowTrim == "" || !looksLikeTablePipeRow(rowTrim) {
							i--
							break
						}
						if _, isFence, _, fOK := parseFenceOpen(rowTrim); fOK && isFence >= 3 {
							i--
							break
						}
						cells := splitTableCells(rowTrim)
						for len(cells) < len(hdrCells) {
							cells = append(cells, "")
						}
						if len(cells) > len(hdrCells) {
							cells = cells[:len(hdrCells)]
						}
						bodyRows = append(bodyRows, cells)
					}
					blocks = append(blocks, Block{
						Kind:        BlockTable,
						SourceLine:  startLine,
						TableHeader: hdrCells,
						TableAligns: aligns,
						TableRows:   bodyRows,
						RefLinks:    refDefs,
					})
					continue
				}
			}
		}

		// 5. Nested Blockquote or GFM Callout (`> ...`, `>> ...`)
		if qDepth, qBody, isQuote := parseBlockquoteLine(trimmed); isQuote {
			flushPara()
			if len(quoteLines) > 0 && qDepth != quoteDepth {
				flushQuote()
			}
			if len(quoteLines) == 0 {
				quoteStartLine = i
			}
			quoteDepth = qDepth
			quoteLines = append(quoteLines, qBody)
			continue
		}
		flushQuote()

		// 6. ATX Heading (`#` .. `######`)
		if lvl, hText, ok := parseATXHeading(trimmed); ok {
			flushPara()
			spans := ParseInline(hText, refDefs)
			blocks = append(blocks, Block{
				Kind:       BlockHeading,
				Level:      lvl,
				SourceLine: i,
				Text:       SpansToPlainText(spans),
				Spans:      spans,
				RefLinks:   refDefs,
			})
			continue
		}

		// 7. Horizontal Rule (`---`, `***`, `___`)
		if isHorizontalRule(trimmed) {
			flushPara()
			blocks = append(blocks, Block{
				Kind:       BlockRule,
				SourceLine: i,
			})
			continue
		}

		// 8. Task item (`- [ ] `, `- [x] `) or Unordered / Ordered List
		indentLvl := computeListIndentLevel(rawLine)
		if checked, taskTxt, isTask := parseTaskItem(trimmed); isTask {
			flushPara()
			spans := ParseInline(taskTxt, refDefs)
			blocks = append(blocks, Block{
				Kind:        BlockTaskItem,
				IndentLevel: indentLvl,
				SourceLine:  i,
				Checked:     checked,
				Text:        SpansToPlainText(spans),
				Spans:       spans,
				RefLinks:    refDefs,
			})
			continue
		}
		if bullet, itemTxt, isList := parseListItem(trimmed, indentLvl); isList {
			flushPara()
			spans := ParseInline(itemTxt, refDefs)
			blocks = append(blocks, Block{
				Kind:        BlockListItem,
				IndentLevel: indentLvl,
				SourceLine:  i,
				Bullet:      bullet,
				Text:        SpansToPlainText(spans),
				Spans:       spans,
				RefLinks:    refDefs,
			})
			continue
		}

		// 9. Paragraph line with CommonMark Hard Break detection
		pTxt, hasHardBreak := extractParagraphLineAndHardBreak(rawLine)
		paraEntries = append(paraEntries, paraEntry{text: pTxt, hardBreak: hasHardBreak, lineIdx: i})
	}

	flushPara()
	flushQuote()
	return blocks
}

// ExtractHeadings returns all headings in src in document order for outline navigation.
func ExtractHeadings(src string) []HeadingEntry {
	blocks := Parse(src)
	var out []HeadingEntry
	for _, b := range blocks {
		if b.Kind == BlockHeading {
			out = append(out, HeadingEntry{
				Level:      b.Level,
				Text:       b.Text,
				Slug:       slugifyHeading(b.Text),
				SourceLine: b.SourceLine,
			})
		}
	}
	return out
}

// ComputeStats returns line, word, character, block, and task completion counts for src.
func ComputeStats(src string) Stats {
	norm := strings.ReplaceAll(src, "\r\n", "\n")
	norm = strings.ReplaceAll(norm, "\r", "\n")
	lines := 0
	if norm != "" {
		lines = strings.Count(norm, "\n") + 1
	}
	blocks := Parse(norm)
	tasksTotal := 0
	tasksDone := 0
	for _, b := range blocks {
		if b.Kind == BlockTaskItem {
			tasksTotal++
			if b.Checked {
				tasksDone++
			}
		}
	}
	return Stats{
		Lines:      lines,
		Words:      len(strings.Fields(norm)),
		Chars:      len([]rune(norm)),
		Blocks:     len(blocks),
		TasksTotal: tasksTotal,
		TasksDone:  tasksDone,
	}
}

// ToggleTaskLine flips `- [ ]` <-> `- [x]` at 0-based line sourceLine in src.
// Returns the updated document string and true when a task marker was toggled.
func ToggleTaskLine(src string, sourceLine int) (string, bool) {
	if sourceLine < 0 {
		return src, false
	}
	useCRLF := strings.Contains(src, "\r\n")
	norm := strings.ReplaceAll(src, "\r\n", "\n")
	lines := strings.Split(norm, "\n")
	if sourceLine >= len(lines) {
		return src, false
	}
	line := lines[sourceLine]
	trimmedLeft := strings.TrimLeft(line, " \t")
	lead := line[:len(line)-len(trimmedLeft)]
	for _, pfx := range []string{"- ", "* ", "+ "} {
		if !strings.HasPrefix(trimmedLeft, pfx) {
			continue
		}
		afterBullet := trimmedLeft[len(pfx):]
		wsLen := len(afterBullet) - len(strings.TrimLeft(afterBullet, " \t"))
		ws := afterBullet[:wsLen]
		rest := afterBullet[wsLen:]
		switch {
		case strings.HasPrefix(rest, "[ ]"):
			lines[sourceLine] = lead + pfx + ws + "[x]" + rest[3:]
			joined := strings.Join(lines, "\n")
			if useCRLF {
				joined = strings.ReplaceAll(joined, "\n", "\r\n")
			}
			return joined, true
		case strings.HasPrefix(rest, "[x]"), strings.HasPrefix(rest, "[X]"):
			lines[sourceLine] = lead + pfx + ws + "[ ]" + rest[3:]
			joined := strings.Join(lines, "\n")
			if useCRLF {
				joined = strings.ReplaceAll(joined, "\n", "\r\n")
			}
			return joined, true
		}
	}
	return src, false
}

// SpansToPlainText flattens styled inline spans into plain display text.
func SpansToPlainText(spans []InlineSpan) string {
	var b strings.Builder
	for _, sp := range spans {
		if sp.LineBreak {
			b.WriteByte('\n')
			continue
		}
		b.WriteString(sp.Text)
	}
	return b.String()
}

func slugifyHeading(s string) string {
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(strings.TrimSpace(s)) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
			prevDash = false
		} else if !prevDash && b.Len() > 0 {
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}

func parseCalloutHeader(firstLine string) (CalloutKind, string, bool) {
	tr := strings.TrimSpace(firstLine)
	if !strings.HasPrefix(tr, "[!") {
		return "", "", false
	}
	rb := strings.IndexByte(tr, ']')
	if rb <= 2 {
		return "", "", false
	}
	tag := strings.ToUpper(strings.TrimSpace(tr[2:rb]))
	var kind CalloutKind
	var defTitle string
	switch CalloutKind(tag) {
	case CalloutNote:
		kind, defTitle = CalloutNote, "Note"
	case CalloutTip:
		kind, defTitle = CalloutTip, "Tip"
	case CalloutImportant:
		kind, defTitle = CalloutImportant, "Important"
	case CalloutWarning:
		kind, defTitle = CalloutWarning, "Warning"
	case CalloutCaution:
		kind, defTitle = CalloutCaution, "Caution"
	default:
		return "", "", false
	}
	customTitle := strings.TrimSpace(tr[rb+1:])
	if customTitle == "" {
		customTitle = defTitle
	}
	return kind, customTitle, true
}

func extractRefLinkDefinitions(lines []string) (map[string]RefLink, []bool) {
	defs := make(map[string]RefLink)
	flags := make([]bool, len(lines))
	inFence := false
	var fenceChar byte
	var fenceLen int

	for i, raw := range lines {
		tr := strings.TrimSpace(raw)
		if !inFence {
			if fc, fl, _, ok := parseFenceOpen(tr); ok {
				inFence = true
				fenceChar = fc
				fenceLen = fl
				continue
			}
		} else {
			if isFenceClose(tr, fenceChar, fenceLen) {
				inFence = false
			}
			continue
		}
		if isIndentedCodeLine(raw) || !strings.HasPrefix(tr, "[") {
			continue
		}
		rb := strings.Index(tr, "]:")
		if rb <= 1 {
			continue
		}
		id := strings.ToLower(strings.TrimSpace(tr[1:rb]))
		if id == "" || strings.ContainsAny(id, "[]") {
			continue
		}
		rest := strings.TrimSpace(tr[rb+2:])
		if rest == "" {
			continue
		}
		urlPart, titlePart := splitLinkDestAndTitle(rest)
		if urlPart == "" {
			continue
		}
		if _, exists := defs[id]; !exists {
			defs[id] = RefLink{URL: urlPart, Title: titlePart}
		}
		flags[i] = true
	}
	return defs, flags
}

func splitLinkDestAndTitle(rest string) (string, string) {
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return "", ""
	}
	if strings.HasPrefix(rest, "<") {
		if gt := strings.IndexByte(rest, '>'); gt > 1 {
			u := rest[1:gt]
			t := extractOptionalQuotedTitle(strings.TrimSpace(rest[gt+1:]))
			return u, t
		}
	}
	sp := strings.IndexAny(rest, " \t")
	if sp < 0 {
		return rest, ""
	}
	u := strings.TrimSpace(rest[:sp])
	t := extractOptionalQuotedTitle(strings.TrimSpace(rest[sp+1:]))
	return u, t
}

func extractOptionalQuotedTitle(s string) string {
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') || (s[0] == '(' && s[len(s)-1] == ')') {
			return s[1 : len(s)-1]
		}
	}
	return ""
}

func parseSetextUnderline(trimmed string) (int, bool) {
	if len(trimmed) < 2 {
		return 0, false
	}
	ch := trimmed[0]
	if ch != '=' && ch != '-' {
		return 0, false
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] != ch {
			return 0, false
		}
	}
	if ch == '=' {
		return 1, true
	}
	return 2, true
}

func isIndentedCodeLine(raw string) bool {
	if strings.HasPrefix(raw, "\t") {
		return true
	}
	spaces := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == ' ' {
			spaces++
			if spaces >= 4 {
				return true
			}
		} else {
			break
		}
	}
	return false
}

func stripOneCodeIndent(raw string) string {
	if strings.HasPrefix(raw, "\t") {
		return raw[1:]
	}
	if strings.HasPrefix(raw, "    ") {
		return raw[4:]
	}
	return strings.TrimLeft(raw, " ")
}

func isIndentedListLine(raw string) bool {
	tr := strings.TrimSpace(raw)
	if _, _, ok := parseTaskItem(tr); ok {
		return true
	}
	_, _, ok := parseListItem(tr, 0)
	return ok
}

func computeListIndentLevel(raw string) int {
	cols := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == ' ' {
			cols++
		} else if raw[i] == '\t' {
			cols += 2
		} else {
			break
		}
	}
	return cols / 2
}

func parseBlockquoteLine(trimmed string) (int, string, bool) {
	if !strings.HasPrefix(trimmed, ">") {
		return 0, "", false
	}
	depth := 0
	cur := trimmed
	for strings.HasPrefix(cur, ">") {
		depth++
		cur = strings.TrimSpace(cur[1:])
	}
	return depth, cur, true
}

func extractParagraphLineAndHardBreak(raw string) (string, bool) {
	trimmedRight := strings.TrimRight(raw, "\r")
	trailSpaces := 0
	for i := len(trimmedRight) - 1; i >= 0 && trimmedRight[i] == ' '; i-- {
		trailSpaces++
	}
	clean := strings.TrimSpace(trimmedRight)
	if trailSpaces >= 2 {
		return clean, true
	}
	if strings.HasSuffix(clean, `\`) && !strings.HasSuffix(clean, `\\`) {
		return strings.TrimSpace(clean[:len(clean)-1]), true
	}
	return clean, false
}

func looksLikeTablePipeRow(trimmed string) bool {
	inTicks := 0
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] == '\\' && i+1 < len(trimmed) {
			i++
			continue
		}
		if trimmed[i] == '`' {
			n := 1
			for i+n < len(trimmed) && trimmed[i+n] == '`' {
				n++
			}
			if inTicks == 0 {
				inTicks = n
			} else if inTicks == n {
				inTicks = 0
			}
			i += n - 1
			continue
		}
		if inTicks == 0 && trimmed[i] == '|' {
			return true
		}
	}
	return false
}

func splitTableCells(trimmed string) []string {
	s := strings.TrimSpace(trimmed)
	if strings.HasPrefix(s, "|") {
		s = s[1:]
	}
	if strings.HasSuffix(s, "|") && !strings.HasSuffix(s, `\|`) {
		s = s[:len(s)-1]
	}
	var cells []string
	var cur strings.Builder
	inTicks := 0
	for i := 0; i < len(s); i++ {
		ch := s[i]
		if ch == '\\' && i+1 < len(s) {
			if s[i+1] == '|' && inTicks == 0 {
				cur.WriteByte('|')
			} else {
				cur.WriteByte(ch)
				cur.WriteByte(s[i+1])
			}
			i++
			continue
		}
		if ch == '`' {
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			for k := 0; k < n; k++ {
				cur.WriteByte('`')
			}
			if inTicks == 0 {
				inTicks = n
			} else if inTicks == n {
				inTicks = 0
			}
			i += n - 1
			continue
		}
		if ch == '|' && inTicks == 0 {
			cells = append(cells, strings.TrimSpace(cur.String()))
			cur.Reset()
			continue
		}
		cur.WriteByte(ch)
	}
	cells = append(cells, strings.TrimSpace(cur.String()))
	return cells
}

func parseTableDelimiterRow(trimmed string) ([]TableAlign, bool) {
	if !looksLikeTablePipeRow(trimmed) {
		return nil, false
	}
	cells := splitTableCells(trimmed)
	if len(cells) == 0 {
		return nil, false
	}
	aligns := make([]TableAlign, 0, len(cells))
	for _, cell := range cells {
		c := strings.TrimSpace(cell)
		if c == "" {
			return nil, false
		}
		leftColon := strings.HasPrefix(c, ":")
		rightColon := strings.HasSuffix(c, ":")
		core := strings.TrimSuffix(strings.TrimPrefix(c, ":"), ":")
		if len(core) < 3 {
			return nil, false
		}
		for i := 0; i < len(core); i++ {
			if core[i] != '-' {
				return nil, false
			}
		}
		switch {
		case leftColon && rightColon:
			aligns = append(aligns, AlignCenter)
		case rightColon:
			aligns = append(aligns, AlignRight)
		default:
			aligns = append(aligns, AlignLeft)
		}
	}
	return aligns, true
}

func parseFenceOpen(trimmed string) (fenceChar byte, fenceLen int, lang string, ok bool) {
	if len(trimmed) < 3 {
		return 0, 0, "", false
	}
	ch := trimmed[0]
	if ch != '`' && ch != '~' {
		return 0, 0, "", false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	if n < 3 {
		return 0, 0, "", false
	}
	rest := strings.TrimSpace(trimmed[n:])
	if ch == '`' && strings.ContainsRune(rest, '`') {
		return 0, 0, "", false
	}
	if fields := strings.Fields(rest); len(fields) > 0 {
		lang = strings.ToLower(strings.TrimSpace(fields[0]))
	}
	return ch, n, lang, true
}

func isFenceClose(trimmed string, ch byte, minLen int) bool {
	if len(trimmed) < minLen {
		return false
	}
	n := 0
	for n < len(trimmed) && trimmed[n] == ch {
		n++
	}
	return n >= minLen && strings.TrimSpace(trimmed[n:]) == ""
}

func parseATXHeading(trimmed string) (int, string, bool) {
	n := 0
	for n < len(trimmed) && n < 6 && trimmed[n] == '#' {
		n++
	}
	if n == 0 {
		return 0, "", false
	}
	if n == len(trimmed) {
		return n, "", true
	}
	if trimmed[n] != ' ' && trimmed[n] != '\t' {
		return 0, "", false
	}
	txt := strings.TrimSpace(trimmed[n:])
	if end := strings.TrimRight(txt, "#"); len(end) < len(txt) && (end == "" || strings.HasSuffix(end, " ") || strings.HasSuffix(end, "\t")) {
		txt = strings.TrimSpace(end)
	}
	return n, txt, true
}

func isHorizontalRule(trimmed string) bool {
	if len(trimmed) < 3 {
		return false
	}
	ch := trimmed[0]
	if ch != '-' && ch != '*' && ch != '_' {
		return false
	}
	cnt := 0
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] == ch {
			cnt++
		} else if trimmed[i] != ' ' && trimmed[i] != '\t' {
			return false
		}
	}
	return cnt >= 3
}

func parseTaskItem(trimmed string) (checked bool, text string, ok bool) {
	for _, pfx := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(trimmed, pfx) {
			rest := strings.TrimSpace(trimmed[len(pfx):])
			if strings.HasPrefix(rest, "[ ] ") || rest == "[ ]" {
				return false, strings.TrimSpace(strings.TrimPrefix(rest, "[ ]")), true
			}
			if strings.HasPrefix(rest, "[x] ") || strings.HasPrefix(rest, "[X] ") || rest == "[x]" || rest == "[X]" {
				return true, strings.TrimSpace(rest[3:]), true
			}
		}
	}
	return false, "", false
}

func parseListItem(trimmed string, indentLvl int) (bullet, text string, ok bool) {
	ulBullet := "-"
	switch indentLvl % 3 {
	case 1:
		ulBullet = "+"
	case 2:
		ulBullet = "*"
	}
	for _, pfx := range []string{"- ", "* ", "+ "} {
		if strings.HasPrefix(trimmed, pfx) {
			return ulBullet, strings.TrimSpace(trimmed[len(pfx):]), true
		}
	}
	sepIdx := -1
	for i := 0; i < len(trimmed) && i <= 9; i++ {
		if trimmed[i] == '.' || trimmed[i] == ')' {
			sepIdx = i
			break
		}
		if trimmed[i] < '0' || trimmed[i] > '9' {
			break
		}
	}
	if sepIdx > 0 && sepIdx+1 < len(trimmed) && (trimmed[sepIdx+1] == ' ' || trimmed[sepIdx+1] == '\t') {
		return trimmed[:sepIdx+1], strings.TrimSpace(trimmed[sepIdx+2:]), true
	}
	return "", "", false
}

func isASCIIPunctEscapable(b byte) bool {
	return strings.ContainsRune(`\!#$%&'()*+,-./:;<=>?@[\]^_`+"`"+`{|}~"`, rune(b))
}

func isAlnumWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func prevRuneBefore(s string, idx int) (rune, bool) {
	if idx <= 0 {
		return 0, false
	}
	var last rune
	for _, r := range s[:idx] {
		last = r
	}
	return last, true
}

func nextRuneAt(s string, idx int) (rune, bool) {
	if idx >= len(s) {
		return 0, false
	}
	for _, r := range s[idx:] {
		return r, true
	}
	return 0, false
}

// ParseInline parses CommonMark + GFM inline elements: backslash escapes, `<br>` hard breaks,
// multi-backtick “ `code` “, `<https://...>` and `<user@host>` autolinks, `[text](url "title")`
// and `[text][ref]` links, `***bold italic***`, `**bold**`, `*italic*`, intraword-safe `__`/`_`,
// and `~~strikethrough~~`.
func ParseInline(src string, refDefs map[string]RefLink) []InlineSpan {
	return parseInlineSpansStyled(src, refDefs, false, false, false)
}

func parseInlineSpansStyled(src string, refDefs map[string]RefLink, bold, italic, strike bool) []InlineSpan {
	if src == "" {
		return nil
	}
	var out []InlineSpan
	var lit strings.Builder
	flushLit := func() {
		if lit.Len() == 0 {
			return
		}
		out = append(out, InlineSpan{
			Text:   lit.String(),
			Bold:   bold,
			Italic: italic,
			Strike: strike,
		})
		lit.Reset()
	}

	for i := 0; i < len(src); {
		ch := src[i]

		// 1. Explicit newline or `<br>` / `<br/>` / `<br />` hard break
		if ch == '\n' {
			flushLit()
			out = append(out, InlineSpan{LineBreak: true})
			i++
			continue
		}
		if ch == '<' {
			lowerRem := strings.ToLower(src[i:])
			for _, brTag := range []string{"<br>", "<br/>", "<br />"} {
				if strings.HasPrefix(lowerRem, brTag) {
					flushLit()
					out = append(out, InlineSpan{LineBreak: true})
					i += len(brTag)
					goto nextChar
				}
			}
			// Autolink `<https://...>` or `<user@example.com>`
			if gt := strings.IndexByte(src[i+1:], '>'); gt > 3 && gt < 240 {
				inner := src[i+1 : i+1+gt]
				if !strings.ContainsAny(inner, " \t\n<>") {
					if strings.HasPrefix(inner, "http://") || strings.HasPrefix(inner, "https://") || strings.HasPrefix(inner, "mailto:") {
						flushLit()
						disp := strings.TrimPrefix(inner, "mailto:")
						out = append(out, InlineSpan{
							Text:    disp,
							Bold:    bold,
							Italic:  italic,
							Strike:  strike,
							LinkURL: inner,
						})
						i += gt + 2
						continue
					}
					if at := strings.IndexByte(inner, '@'); at > 0 && strings.Contains(inner[at+1:], ".") {
						flushLit()
						out = append(out, InlineSpan{
							Text:    inner,
							Bold:    bold,
							Italic:  italic,
							Strike:  strike,
							LinkURL: "mailto:" + inner,
						})
						i += gt + 2
						continue
					}
				}
			}
		}

		// 2. Backslash escape (`\*`, `` \` ``, `\|`, `\\`, etc.)
		if ch == '\\' && i+1 < len(src) && isASCIIPunctEscapable(src[i+1]) {
			lit.WriteByte(src[i+1])
			i += 2
			continue
		}

		// 3. Multi-backtick inline code span
		if ch == '`' {
			ticks := 1
			for i+ticks < len(src) && src[i+ticks] == '`' {
				ticks++
			}
			closePos := findMatchingBacktickRun(src, i+ticks, ticks)
			if closePos >= 0 {
				flushLit()
				codeContent := src[i+ticks : closePos]
				if len(codeContent) >= 2 && codeContent[0] == ' ' && codeContent[len(codeContent)-1] == ' ' && strings.TrimSpace(codeContent) != "" {
					codeContent = codeContent[1 : len(codeContent)-1]
				}
				out = append(out, InlineSpan{
					Text: codeContent,
					Code: true,
				})
				i = closePos + ticks
				continue
			}
			for k := 0; k < ticks; k++ {
				lit.WriteByte('`')
			}
			i += ticks
			continue
		}

		// 3b. Inline image `![alt](url "title")`
		if ch == '!' && i+1 < len(src) && src[i+1] == '[' {
			if lblEnd := findClosingBracket(src, i+2); lblEnd >= i+2 && lblEnd+1 < len(src) && src[lblEnd+1] == '(' {
				if parenEnd := findClosingLinkParen(src, lblEnd+2); parenEnd >= lblEnd+2 {
					dest, title := splitLinkDestAndTitle(src[lblEnd+2 : parenEnd])
					alt := strings.TrimSpace(src[i+2 : lblEnd])
					if alt == "" {
						alt = dest
					}
					flushLit()
					out = append(out, InlineSpan{
						Text:      alt,
						LinkURL:   dest,
						LinkTitle: title,
						IsImage:   true,
					})
					i = parenEnd + 1
					continue
				}
			}
		}

		// 4. Inline link `[label](url "title")` or Reference link `[label][id]` / `[label]`
		if ch == '[' {
			if lblEnd := findClosingBracket(src, i+1); lblEnd > i {
				labelRaw := src[i+1 : lblEnd]
				if lblEnd+1 < len(src) && src[lblEnd+1] == '(' {
					if parenEnd := findClosingLinkParen(src, lblEnd+2); parenEnd >= lblEnd+2 {
						dest, title := splitLinkDestAndTitle(src[lblEnd+2 : parenEnd])
						flushLit()
						childSpans := parseInlineSpansStyled(labelRaw, refDefs, bold, italic, strike)
						if len(childSpans) == 0 {
							childSpans = []InlineSpan{{Text: dest, Bold: bold, Italic: italic, Strike: strike}}
						}
						for idx := range childSpans {
							childSpans[idx].LinkURL = dest
							childSpans[idx].LinkTitle = title
						}
						out = append(out, childSpans...)
						i = parenEnd + 1
						continue
					}
				}
				if lblEnd+1 < len(src) && src[lblEnd+1] == '[' && len(refDefs) > 0 {
					if refEnd := findClosingBracket(src, lblEnd+2); refEnd >= lblEnd+2 {
						refKey := strings.ToLower(strings.TrimSpace(src[lblEnd+2 : refEnd]))
						if refKey == "" {
							refKey = strings.ToLower(strings.TrimSpace(labelRaw))
						}
						if def, ok := refDefs[refKey]; ok {
							flushLit()
							childSpans := parseInlineSpansStyled(labelRaw, refDefs, bold, italic, strike)
							for idx := range childSpans {
								childSpans[idx].LinkURL = def.URL
								childSpans[idx].LinkTitle = def.Title
							}
							out = append(out, childSpans...)
							i = refEnd + 1
							continue
						}
					}
				}
				if len(refDefs) > 0 {
					if def, ok := refDefs[strings.ToLower(strings.TrimSpace(labelRaw))]; ok {
						flushLit()
						childSpans := parseInlineSpansStyled(labelRaw, refDefs, bold, italic, strike)
						for idx := range childSpans {
							childSpans[idx].LinkURL = def.URL
							childSpans[idx].LinkTitle = def.Title
						}
						out = append(out, childSpans...)
						i = lblEnd + 1
						continue
					}
				}
			}
		}

		// 5. Strikethrough `~~text~~`
		if ch == '~' && i+1 < len(src) && src[i+1] == '~' {
			if closeIdx := findEmphasisClose(src, i+2, "~~", false); closeIdx > i+2 {
				flushLit()
				out = append(out, parseInlineSpansStyled(src[i+2:closeIdx], refDefs, bold, italic, true)...)
				i = closeIdx + 2
				continue
			}
		}

		// 6. Emphasis (`***`, `**`, `*`, `___`, `__`, `_` with intraword underscore guard)
		if ch == '*' || ch == '_' {
			isUnderscore := ch == '_'
			canOpen := true
			if isUnderscore {
				if prevR, hasPrev := prevRuneBefore(src, i); hasPrev && isAlnumWordRune(prevR) {
					canOpen = false
				}
			}
			if canOpen {
				runLen := 1
				for i+runLen < len(src) && src[i+runLen] == ch && runLen < 3 {
					runLen++
				}
				for tryLen := runLen; tryLen >= 1; tryLen-- {
					if nextR, ok := nextRuneAt(src, i+tryLen); !ok || unicode.IsSpace(nextR) {
						continue
					}
					delim := strings.Repeat(string(ch), tryLen)
					if closeIdx := findEmphasisClose(src, i+tryLen, delim, isUnderscore); closeIdx > i+tryLen {
						flushLit()
						nextBold := bold || tryLen >= 2
						nextItal := italic || tryLen == 1 || tryLen == 3
						out = append(out, parseInlineSpansStyled(src[i+tryLen:closeIdx], refDefs, nextBold, nextItal, strike)...)
						i = closeIdx + tryLen
						goto nextChar
					}
				}
			}
		}

		lit.WriteByte(ch)
		i++
	nextChar:
	}

	flushLit()
	return out
}

func findMatchingBacktickRun(s string, start, count int) int {
	for i := start; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		n := 1
		for i+n < len(s) && s[i+n] == '`' {
			n++
		}
		if n == count {
			return i
		}
		i += n
	}
	return -1
}

func findClosingBracket(s string, start int) int {
	depth := 1
	inTicks := 0
	for i := start; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if s[i] == '`' {
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			if inTicks == 0 {
				inTicks = n
			} else if inTicks == n {
				inTicks = 0
			}
			i += n - 1
			continue
		}
		if inTicks > 0 {
			continue
		}
		if s[i] == '[' {
			depth++
		} else if s[i] == ']' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func findClosingLinkParen(s string, start int) int {
	depth := 1
	inQuote := byte(0)
	for i := start; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if inQuote != 0 {
			if s[i] == inQuote {
				inQuote = 0
			}
			continue
		}
		if s[i] == '"' || s[i] == '\'' {
			inQuote = s[i]
			continue
		}
		if s[i] == '(' {
			depth++
		} else if s[i] == ')' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func findEmphasisClose(s string, start int, delim string, checkUnderscoreBoundary bool) int {
	dLen := len(delim)
	ch := delim[0]
	inTicks := 0
	for i := start; i+dLen <= len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
			continue
		}
		if s[i] == '`' {
			n := 1
			for i+n < len(s) && s[i+n] == '`' {
				n++
			}
			if inTicks == 0 {
				inTicks = n
			} else if inTicks == n {
				inTicks = 0
			}
			i += n - 1
			continue
		}
		if inTicks > 0 || s[i] != ch {
			continue
		}
		if s[i:i+dLen] != delim {
			continue
		}
		if prevR, ok := prevRuneBefore(s, i); !ok || unicode.IsSpace(prevR) {
			continue
		}
		if checkUnderscoreBoundary {
			if nextR, hasNext := nextRuneAt(s, i+dLen); hasNext && isAlnumWordRune(nextR) {
				continue
			}
		}
		return i
	}
	return -1
}
