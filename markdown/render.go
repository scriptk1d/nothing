// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package markdown

import (
	"fmt"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func radPx(base float32) float32 {
	c := ui.Current()
	if c == nil {
		return base
	}
	th := c.Theme()
	if th == nil {
		return base
	}
	if th.Radius <= 0 {
		return 0
	}
	return max(0, base*(th.Radius/4.0))
}

func rad(base float32) s.Attr {
	return s.Dynamic(func() s.Attr {
		return s.Radius(radPx(base))
	})
}

var (
	svgDoc = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round"><path d="M4 2h5.5L13 5.5V13a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1V3a1 1 0 0 1 1-1z"/><path d="M9 2v4h4"/><path d="M5.5 8.5h5M5.5 11h3.5"/></svg>`))
	svgCheck = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5L6.5 11.5L12.5 4.5"/></svg>`))
	svgCopy = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M5.75 2A1.75 1.75 0 0 0 4 3.75v6.5C4 11.22 4.78 12 5.75 12h6.5A1.75 1.75 0 0 0 14 10.25v-6.5A1.75 1.75 0 0 0 12.25 2zm-.25 1.75c0-.14.11-.25.25-.25h6.5c.14 0 .25.11.25.25v6.5a.25.25 0 0 1-.25.25h-6.5a.25.25 0 0 1-.25-.25zM2.5 5.25v6.5c0 1.52 1.23 2.75 2.75 2.75h6.5v-1.5h-6.5c-.69 0-1.25-.56-1.25-1.25v-6.5z"/></svg>`))
	svgInfo = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><circle cx="8" cy="8" r="6"/><path d="M8 7.5v3.5M8 5h.01"/></svg>`))
	svgAlert = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.5" stroke-linecap="round" stroke-linejoin="round"><path d="M8 2.5L14 13H2L8 2.5z"/><path d="M8 6.5v3M8 11.2h.01"/></svg>`))
)

// ViewMode selects which panes are visible in Markdown Studio.
type ViewMode string

const (
	ModeEdit    ViewMode = "edit"
	ModeSplit   ViewMode = "split"
	ModePreview ViewMode = "preview"
)

// ViewOptions configures the standalone read-only / interactive GFM Markdown viewer.
type ViewOptions struct {
	// Chromeless omits the outer ScrollView, border, and corner radius so the rendered
	// Markdown blocks can be embedded seamlessly inside a caller's own card or scroll container.
	Chromeless       bool
	EmptyPlaceholder string
	CodeActionLabel  string
	HideCodeCopy     bool
	OnCodeCopy       func(code, language string)
	OnCodeAction     func(code, language string, index int)
	OnLinkClick      func(url, title string)
	OnToggleTask     func(sourceLine int, nextChecked bool)
}

// DocumentItem represents one selectable Markdown document in the Studio explorer.
type DocumentItem struct {
	ID        string
	Title     string
	Folder    string
	UpdatedAt string
	Content   string
}

// StudioState holds all reactive state for a split-pane Markdown Studio.
type StudioState struct {
	Mode         *ui.Signal[ViewMode]
	ExplorerOpen *ui.Signal[bool]
	OutlineOpen  *ui.Signal[bool]
	SearchQuery  *ui.Signal[string]
	Documents    *ui.Signal[[]DocumentItem]
	ActiveDocID  *ui.Signal[string]
	Title        *ui.Signal[string]
	Folder       *ui.Signal[string]
	Revision     *ui.Signal[uint64]
	Editor       *editor.State
	nextSeq      int
}

// StudioOptions configures callbacks and visible chrome for RenderStudio.
type StudioOptions struct {
	ShowExplorer    bool
	ShowToolbar     bool
	ShowOutline     bool
	ShowFooter      bool
	CodeActionLabel string
	OnSave          func(doc DocumentItem)
	OnChange        func(markdown string)
	OnCodeCopy      func(code, language string)
	OnCodeAction    func(code, language string, index int)
	OnLinkClick     func(url, title string)
}

// DefaultStudioOptions returns recommended defaults for a full desktop Markdown Studio.
func DefaultStudioOptions() StudioOptions {
	return StudioOptions{
		ShowExplorer: true,
		ShowToolbar:  true,
		ShowOutline:  true,
		ShowFooter:   true,
	}
}

// NewStudioState creates a StudioState initialized with a single Markdown document.
func NewStudioState(initialMarkdown string) *StudioState {
	doc := DocumentItem{
		ID:        "doc-1",
		Title:     "Untitled Document",
		Folder:    "General",
		UpdatedAt: "Just now",
		Content:   initialMarkdown,
	}
	if headings := ExtractHeadings(initialMarkdown); len(headings) > 0 && headings[0].Text != "" {
		doc.Title = headings[0].Text
	}
	return NewStudioStateWithDocs([]DocumentItem{doc}, doc.ID)
}

// NewStudioStateWithDocs creates a StudioState seeded with multiple selectable documents.
func NewStudioStateWithDocs(docs []DocumentItem, activeID string) *StudioState {
	copied := make([]DocumentItem, len(docs))
	copy(copied, docs)
	if len(copied) == 0 {
		copied = []DocumentItem{{
			ID:      "doc-1",
			Title:   "Untitled Document",
			Folder:  "General",
			Content: "",
		}}
	}
	activeIdx := 0
	for i, d := range copied {
		if d.ID == activeID {
			activeIdx = i
			break
		}
	}
	active := copied[activeIdx]

	buf := editor.NewBuffer(active.Content)
	if lang := editor.LanguageFor("document.md"); lang != nil {
		buf.SetLanguage(lang)
	}
	buf.MarkSaved()

	st := &StudioState{
		Mode:         ui.NewSignal(ModeSplit),
		ExplorerOpen: ui.NewSignal(len(copied) > 1),
		OutlineOpen:  ui.NewSignal(true),
		SearchQuery:  ui.NewSignal(""),
		Documents:    ui.NewSignalFunc(copied, nil),
		ActiveDocID:  ui.NewSignal(active.ID),
		Title:        ui.NewSignal(active.Title),
		Folder:       ui.NewSignal(active.Folder),
		Revision:     ui.NewSignal(uint64(1)),
		Editor: &editor.State{
			Buffer:      buf,
			Font:        editor.Font{Size: 12},
			LineHeight:  1.45,
			TabSize:     2,
			SoftWrap:    true,
			SmoothCaret: true,
			NoAutoClose: true,
			Label:       "markdown-studio-editor",
		},
		nextSeq: len(copied) + 1,
	}
	return st
}

// IsDirty reports whether the active Markdown buffer has unsaved modifications (UI5-5/UI5-6).
func (st *StudioState) IsDirty() bool {
	if st == nil || st.Editor == nil || st.Editor.Buffer == nil {
		return false
	}
	return st.Editor.Buffer.Modified()
}

// Text returns the live Markdown text currently in the editor buffer.
func (st *StudioState) Text() string {
	if st == nil || st.Editor == nil || st.Editor.Buffer == nil {
		return ""
	}
	return st.Editor.Buffer.String()
}

// SetText replaces the live Markdown text in the editor buffer (preserving Undo history)
// and bumps Revision so preview panes refresh immediately.
func (st *StudioState) SetText(md string) {
	if st == nil || st.Editor == nil || st.Editor.Buffer == nil {
		return
	}
	st.Editor.Buffer.Set(md)
	st.bump()
}

func (st *StudioState) bump() {
	if st != nil {
		st.Revision.Set(st.Revision.Peek() + 1)
	}
}

// SaveActiveDocument writes the active editor buffer, Title, and Folder back into st.Documents.
func (st *StudioState) SaveActiveDocument() DocumentItem {
	if st == nil {
		return DocumentItem{}
	}
	activeID := st.ActiveDocID.Peek()
	txt := st.Text()
	title := strings.TrimSpace(st.Title.Peek())
	if title == "" {
		title = "Untitled Document"
		st.Title.Set(title)
	}
	folder := strings.TrimSpace(st.Folder.Peek())
	if folder == "" {
		folder = "General"
		st.Folder.Set(folder)
	}
	cur := st.Documents.Peek()
	next := make([]DocumentItem, len(cur))
	copy(next, cur)
	var saved DocumentItem
	found := false
	for i := range next {
		if next[i].ID == activeID {
			next[i].Title = title
			next[i].Folder = folder
			next[i].Content = txt
			if next[i].UpdatedAt == "" {
				next[i].UpdatedAt = "Saved"
			}
			saved = next[i]
			found = true
			break
		}
	}
	if !found && activeID != "" {
		saved = DocumentItem{
			ID:        activeID,
			Title:     title,
			Folder:    folder,
			UpdatedAt: "Saved",
			Content:   txt,
		}
		next = append(next, saved)
	}
	st.Documents.Set(next)
	if st.Editor != nil && st.Editor.Buffer != nil {
		st.Editor.Buffer.MarkSaved()
	}
	st.bump()
	return saved
}

// SelectDocument saves the current document buffer and loads document id into the editor.
func (st *StudioState) SelectDocument(id string) bool {
	if st == nil || id == "" {
		return false
	}
	if st.ActiveDocID.Peek() == id {
		return true
	}
	st.SaveActiveDocument()
	for _, d := range st.Documents.Peek() {
		if d.ID == id {
			st.ActiveDocID.Set(d.ID)
			st.Title.Set(d.Title)
			st.Folder.Set(d.Folder)
			st.Editor.Buffer.Reset(d.Content)
			st.Editor.Buffer.MarkSaved()
			st.bump()
			return true
		}
	}
	return false
}

// CreateDocument appends a new document and makes it active in the editor.
func (st *StudioState) CreateDocument(title, folder, content string) string {
	if st == nil {
		return ""
	}
	st.SaveActiveDocument()
	st.nextSeq++
	id := fmt.Sprintf("doc-%d", st.nextSeq)
	if strings.TrimSpace(title) == "" {
		title = fmt.Sprintf("Untitled %d", st.nextSeq)
	}
	if strings.TrimSpace(folder) == "" {
		folder = "General"
	}
	doc := DocumentItem{
		ID:        id,
		Title:     title,
		Folder:    folder,
		UpdatedAt: "Draft",
		Content:   content,
	}
	cur := st.Documents.Peek()
	next := append(append([]DocumentItem{}, cur...), doc)
	st.Documents.Set(next)
	st.ActiveDocID.Set(id)
	st.Title.Set(doc.Title)
	st.Folder.Set(doc.Folder)
	st.Editor.Buffer.Reset(doc.Content)
	st.Editor.Buffer.MarkSaved()
	st.bump()
	return id
}

// DeleteDocument removes document id when more than one document exists and selects a neighbor.
func (st *StudioState) DeleteDocument(id string) bool {
	if st == nil || id == "" {
		return false
	}
	cur := st.Documents.Peek()
	if len(cur) <= 1 {
		return false
	}
	next := make([]DocumentItem, 0, len(cur)-1)
	removed := false
	for _, d := range cur {
		if d.ID == id {
			removed = true
			continue
		}
		next = append(next, d)
	}
	if !removed {
		return false
	}
	st.Documents.Set(next)
	if st.ActiveDocID.Peek() == id {
		first := next[0]
		st.ActiveDocID.Set(first.ID)
		st.Title.Set(first.Title)
		st.Folder.Set(first.Folder)
		st.Editor.Buffer.Reset(first.Content)
		st.Editor.Buffer.MarkSaved()
	}
	st.bump()
	return true
}

// ToggleTaskAtLine toggles a `- [ ]` / `- [x]` checkbox at 0-based sourceLine in the live editor buffer.
func (st *StudioState) ToggleTaskAtLine(sourceLine int) bool {
	if st == nil {
		return false
	}
	updated, ok := ToggleTaskLine(st.Text(), sourceLine)
	if !ok {
		return false
	}
	st.SetText(updated)
	return true
}

// InsertSnippet inserts snippet at the active editor caret (or appends to the buffer if unfocused).
func (st *StudioState) InsertSnippet(snippet string) {
	if st == nil || st.Editor == nil || st.Editor.Buffer == nil || snippet == "" {
		return
	}
	if st.Editor.Focused() {
		st.Editor.Insert(snippet)
	} else {
		cur := st.Text()
		if cur != "" && !strings.HasSuffix(cur, "\n") {
			cur += "\n"
		}
		st.Editor.Buffer.Set(cur + snippet)
	}
	st.bump()
}

// WrapSelection wraps the currently selected editor text with prefix and suffix (or inserts
// prefix + placeholder + suffix when no selection is active).
func (st *StudioState) WrapSelection(prefix, suffix, placeholder string) {
	if st == nil || st.Editor == nil || st.Editor.Buffer == nil {
		return
	}
	if st.Editor.Focused() {
		if sel := st.Editor.SelectedText(); sel != "" {
			st.Editor.Insert(prefix + sel + suffix)
			st.bump()
			return
		}
		st.Editor.Insert(prefix + placeholder + suffix)
		st.bump()
		return
	}
	st.InsertSnippet(prefix + placeholder + suffix)
}

// RenderView mounts a rich CommonMark + GFM Markdown preview surface.
// Set opts.Chromeless = true to omit the outer ScrollView, border, and corner radius
// when embedding inside a parent scroll view or custom card.
func RenderView(src string, opts ViewOptions) ui.Element {
	blocks := Parse(src)
	emptyText := opts.EmptyPlaceholder
	if emptyText == "" {
		emptyText = "Nothing to preview yet. Type Markdown in the editor to render live."
	}

	renderBlocks := func() ui.Element {
		padAttr := s.Padding(14, 16)
		if opts.Chromeless {
			padAttr = s.Padding(0)
		}
		return ui.Column().Style(
			s.Width(s.Fill),
			padAttr,
			s.Gap(10),
		).Children(func() {
			if len(blocks) == 0 {
				ui.Text(emptyText).Style(
					s.FontSize(11.5),
					s.TextColor(s.Palette.TextMuted),
					s.Width(s.Fill),
				)
				return
			}

			for _, blkItem := range blocks {
				blk := blkItem
				renderBlock(blk, opts)
			}
		})
	}

	if opts.Chromeless {
		return renderBlocks().Label("markdown-preview")
	}

	return ui.ScrollView().Label("markdown-preview").Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.Grow(1),
		s.MinHeight(0),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		rad(6),
		s.Background(s.Palette.Background),
	).Children(func() {
		renderBlocks()
	})
}

func renderBlock(blk Block, opts ViewOptions) {
	switch blk.Kind {
	case BlockHeading:
		fsz := float32(12)
		showRule := false
		switch blk.Level {
		case 1:
			fsz = 18
			showRule = true
		case 2:
			fsz = 15
			showRule = true
		case 3:
			fsz = 13.5
		case 4:
			fsz = 12.5
		case 5:
			fsz = 11.8
		default:
			fsz = 11.2
		}
		ui.Column().Style(s.Width(s.Fill), s.Gap(5), s.Padding(4, 0, 0, 0)).Children(func() {
			spans := blk.Spans
			if len(spans) == 0 {
				spans = []InlineSpan{{Text: blk.Text}}
			}
			col := s.Palette.Text
			if blk.Level == 6 {
				col = s.Palette.TextMuted
			}
			renderInlineSpans(spans, fsz, col, true, AlignLeft, opts)
			if showRule {
				ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Background(s.Palette.Border))
			}
		})

	case BlockRule:
		ui.Box().Style(s.Width(s.Fill), s.Height(1), s.Margin(4, 0), s.Background(s.Palette.Border))

	case BlockCallout:
		accent, icon := calloutTone(blk.Callout)
		ui.Column().Style(
			s.Width(s.Fill),
			s.Padding(9, 12),
			s.Gap(5),
			rad(6),
			s.Background(accent.Alpha(0.09)),
			s.BorderWidth(1, 1, 1, 3.5),
			s.BorderColor(accent.Alpha(0.65)),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Icon(icon).Style(s.Width(13), s.Height(13), s.TextColor(accent), s.Shrink(0))
				ui.Text(blk.CalloutTitle).Style(
					s.FontSize(11.5),
					s.FontWeight(s.Bold),
					s.TextColor(accent),
					s.SingleLine(true),
				)
			})
			if len(blk.Spans) > 0 {
				renderInlineSpans(blk.Spans, 11.5, s.Palette.Text, false, AlignLeft, opts)
			}
		})

	case BlockQuote:
		depth := blk.IndentLevel
		if depth < 1 {
			depth = 1
		} else if depth > 5 {
			depth = 5
		}
		var renderNestedQuote func(rem int)
		renderNestedQuote = func(rem int) {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Padding(7, 11),
				rad(5),
				s.Background(s.Palette.Surface),
				s.BorderWidth(0, 0, 0, 3),
				s.BorderColor(s.Palette.Accent),
			).Children(func() {
				if rem > 1 {
					renderNestedQuote(rem - 1)
					return
				}
				spans := blk.Spans
				if len(spans) == 0 {
					spans = []InlineSpan{{Text: blk.Text}}
				}
				renderInlineSpans(spans, 11.5, s.Palette.TextMuted, false, AlignLeft, opts)
			})
		}
		renderNestedQuote(depth)

	case BlockTaskItem:
		indent := blk.IndentLevel
		if indent < 0 {
			indent = 0
		} else if indent > 6 {
			indent = 6
		}
		leftPad := float32(indent) * 16
		lineNum := blk.SourceLine
		isChecked := blk.Checked
		fgCol := s.Palette.Text
		if isChecked {
			fgCol = s.Palette.TextMuted
		}

		ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Align(s.Start), s.Padding(1, 0, 1, leftPad)).Children(func() {
			box := ui.ButtonBase().
				Label(fmt.Sprintf("md-task:%d", lineNum)).
				Style(
					s.Width(15),
					s.Height(15),
					s.Margin(2, 0, 0, 0),
					rad(3.5),
					s.Align(s.Center),
					s.Justify(s.Center),
					s.Shrink(0),
				)
			if isChecked {
				box.Style(
					s.Background(s.Palette.Accent),
					s.BorderWidth(1),
					s.BorderColor(s.Palette.Accent),
				)
			} else {
				box.Style(
					s.Background(s.Palette.Surface),
					s.BorderWidth(1.2),
					s.BorderColor(s.Palette.BorderStrong),
					s.Hover(s.BorderColor(s.Palette.Accent)),
				)
			}
			if opts.OnToggleTask != nil {
				box.Style(s.Cursor(s.CursorPointer)).OnClick(func() {
					opts.OnToggleTask(lineNum, !isChecked)
				})
			}
			box.Children(func() {
				if isChecked {
					ui.Icon(svgCheck).Style(s.Width(10.5), s.Height(10.5), s.TextColor(s.Palette.AccentText))
				}
			})

			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				spans := blk.Spans
				if len(spans) == 0 {
					spans = []InlineSpan{{Text: blk.Text}}
				}
				if isChecked {
					struck := make([]InlineSpan, len(spans))
					copy(struck, spans)
					for i := range struck {
						struck[i].Strike = true
					}
					spans = struck
				}
				renderInlineSpans(spans, 11.5, fgCol, false, AlignLeft, opts)
			})
		})

	case BlockListItem:
		indent := blk.IndentLevel
		if indent < 0 {
			indent = 0
		} else if indent > 6 {
			indent = 6
		}
		leftPad := float32(indent) * 16
		ui.Row().Style(s.Width(s.Fill), s.Gap(7), s.Align(s.Start), s.Padding(0, 0, 0, leftPad)).Children(func() {
			if blk.Bullet == "-" || blk.Bullet == "+" || blk.Bullet == "*" {
				baseRad := float32(2.5)
				if blk.Bullet == "+" {
					baseRad = 1
				}
				ui.Box().Style(
					s.Width(5), s.Height(5), rad(baseRad),
					s.Margin(6.5, 2, 0, 2),
					s.Background(s.Palette.Accent),
					s.Shrink(0),
				)
			} else {
				ui.Text(blk.Bullet).Style(
					s.Font("monospace"),
					s.FontSize(11),
					s.FontWeight(s.Bold),
					s.TextColor(s.Palette.Accent),
					s.Shrink(0),
				)
			}
			ui.Box().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
				spans := blk.Spans
				if len(spans) == 0 {
					spans = []InlineSpan{{Text: blk.Text}}
				}
				renderInlineSpans(spans, 11.5, s.Palette.Text, false, AlignLeft, opts)
			})
		})

	case BlockTable:
		renderTableBlock(blk, opts)

	case BlockCode:
		renderCodeBlock(blk, opts)

	default:
		spans := blk.Spans
		if len(spans) == 0 {
			spans = []InlineSpan{{Text: blk.Text}}
		}
		renderInlineSpans(spans, 11.5, s.Palette.Text, false, AlignLeft, opts)
	}
}

func calloutTone(kind CalloutKind) (s.Color, *ui.SVG) {
	switch kind {
	case CalloutTip:
		return s.Hex("#34d399"), svgInfo
	case CalloutImportant:
		return s.Hex("#a78bfa"), svgInfo
	case CalloutWarning:
		return s.Hex("#fbbf24"), svgAlert
	case CalloutCaution:
		return s.Hex("#f43f5e"), svgAlert
	default:
		return s.Hex("#3b82f6"), svgInfo
	}
}

func renderCodeBlock(blk Block, opts ViewOptions) {
	langTag := blk.Language
	if langTag == "" {
		langTag = "code"
	}
	codeBody := blk.Code
	blockIdx := blk.CodeIndex
	copied := ui.NewSignal(false)
	var copySeq uint64

	ui.Column().Style(
		s.Width(s.Fill),
		rad(6),
		s.Overflow(s.Clip),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(26),
			s.Padding(0, 9),
			s.Justify(s.SpaceBetween),
			s.Align(s.Center),
			s.Background(s.Palette.Background),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(strings.ToUpper(langTag)).Style(
				s.Font("monospace"),
				s.FontSize(9.5),
				s.FontWeight(s.Bold),
				s.TextColor(s.Palette.Accent),
				s.SingleLine(true),
			)

			ui.Row().Style(s.Gap(5), s.Align(s.Center)).Children(func() {
				if !opts.HideCodeCopy {
					ui.ButtonBase().
						Label(fmt.Sprintf("md-copy:%d", blockIdx)).
						OnClick(func() {
							if c := ui.Current(); c != nil {
								c.WriteClipboard(codeBody)
							}
							if opts.OnCodeCopy != nil {
								opts.OnCodeCopy(codeBody, blk.Language)
							}
							copySeq++
							ticket := copySeq
							copied.Set(true)
							if c := ui.Current(); c != nil {
								c.After(1500*time.Millisecond, func() {
									if copySeq == ticket {
										copied.Set(false)
									}
								})
							}
						}).
						Style(
							s.Height(19),
							s.Padding(0, 7),
							rad(3.5),
							s.Align(s.Center),
							s.Gap(4),
							s.Background(s.Palette.Surface),
							s.BorderWidth(1),
							s.BorderColor(s.Palette.Border),
							s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Dynamic(func() {
								if copied.Get() {
									ui.Icon(svgCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Hex("#34d399")))
									ui.Text("Copied").Style(s.FontSize(9.5), s.TextColor(s.Hex("#34d399")), s.SingleLine(true))
								} else {
									ui.Icon(svgCopy).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
									ui.Text("Copy").Style(s.FontSize(9.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
								}
							})
						})
				}

				if opts.OnCodeAction != nil {
					actLbl := opts.CodeActionLabel
					if actLbl == "" {
						actLbl = "Run"
					}
					ui.ButtonBase().
						Label(fmt.Sprintf("md-action:%d", blockIdx)).
						OnClick(func() {
							opts.OnCodeAction(codeBody, blk.Language, blockIdx)
						}).
						Style(
							s.Height(19),
							s.Padding(0, 7),
							rad(3.5),
							s.Align(s.Center),
							s.Background(s.Palette.Accent.Alpha(0.14)),
							s.BorderWidth(1),
							s.BorderColor(s.Palette.Accent.Alpha(0.6)),
							s.Hover(s.Background(s.Palette.Accent.Alpha(0.24))),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Text(actLbl).Style(
								s.FontSize(9.5),
								s.FontWeight(s.Semibold),
								s.TextColor(s.Palette.Accent),
								s.SingleLine(true),
							)
						})
				}
			})
		})

		ui.Box().Style(s.Width(s.Fill), s.Padding(9, 11)).Children(func() {
			ui.Text(codeBody).Style(
				s.Font("monospace"),
				s.FontSize(11),
				s.LineHeight(1.45),
				s.TextColor(s.Palette.Text),
				s.Width(s.Fill),
			)
		})
	})
}

func renderTableBlock(blk Block, opts ViewOptions) {
	numCols := len(blk.TableHeader)
	if numCols == 0 {
		return
	}
	cellJustify := func(col int) s.Alignment {
		if col < len(blk.TableAligns) {
			switch blk.TableAligns[col] {
			case AlignCenter:
				return s.Center
			case AlignRight:
				return s.End
			}
		}
		return s.Start
	}
	colAlignOf := func(col int) TableAlign {
		if col < len(blk.TableAligns) {
			return blk.TableAligns[col]
		}
		return AlignLeft
	}

	ui.Column().Style(
		s.Width(s.Fill),
		rad(6),
		s.Overflow(s.Clip),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Background(s.Palette.Background),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.BorderStrong),
		).Children(func() {
			for cIdx, hCell := range blk.TableHeader {
				rightBorder := float32(1)
				if cIdx == numCols-1 {
					rightBorder = 0
				}
				spans := ParseInline(hCell, blk.RefLinks)
				if len(spans) == 0 {
					spans = []InlineSpan{{Text: hCell}}
				}
				ui.Row().Style(
					s.Grow(1),
					s.Basis(0),
					s.MinWidth(42),
					s.Padding(6, 9),
					s.Align(s.Center),
					s.Justify(cellJustify(cIdx)),
					s.BorderWidth(0, rightBorder, 0, 0),
					s.BorderColor(s.Palette.Border),
				).Children(func() {
					renderInlineSpans(spans, 11, s.Palette.Text, true, colAlignOf(cIdx), opts)
				})
			}
		})

		for rIdx, rowCells := range blk.TableRows {
			rowBg := s.Palette.Background
			if rIdx%2 == 1 {
				rowBg = s.Palette.Surface.Alpha(0.45)
			}
			bottomBorder := float32(1)
			if rIdx == len(blk.TableRows)-1 {
				bottomBorder = 0
			}
			ui.Row().Style(
				s.Width(s.Fill),
				s.Background(rowBg),
				s.BorderWidth(0, 0, bottomBorder, 0),
				s.BorderColor(s.Palette.Border),
			).Children(func() {
				for cIdx := 0; cIdx < numCols; cIdx++ {
					val := ""
					if cIdx < len(rowCells) {
						val = rowCells[cIdx]
					}
					rightBorder := float32(1)
					if cIdx == numCols-1 {
						rightBorder = 0
					}
					spans := ParseInline(val, blk.RefLinks)
					ui.Row().Style(
						s.Grow(1),
						s.Basis(0),
						s.MinWidth(42),
						s.Padding(5, 9),
						s.Align(s.Center),
						s.Justify(cellJustify(cIdx)),
						s.BorderWidth(0, rightBorder, 0, 0),
						s.BorderColor(s.Palette.Border),
					).Children(func() {
						renderInlineSpans(spans, 11, s.Palette.Text, false, colAlignOf(cIdx), opts)
					})
				}
			})
		}
	})
}

func renderInlineSpans(spans []InlineSpan, baseSize float32, baseColor s.Color, forceBold bool, textAlign TableAlign, opts ViewOptions) {
	if len(spans) == 0 {
		return
	}
	if len(spans) == 1 && !spans[0].Code && !spans[0].IsImage && spans[0].LinkURL == "" && !spans[0].LineBreak {
		sp := spans[0]
		attrs := []s.Attr{
			s.FontSize(baseSize),
			s.TextColor(baseColor),
			s.LineHeight(1.45),
			s.Width(s.Fill),
		}
		if forceBold || sp.Bold {
			attrs = append(attrs, s.FontWeight(s.Bold))
		}
		if sp.Italic {
			attrs = append(attrs, s.Italic(true))
		}
		if sp.Strike {
			attrs = append(attrs, s.Strikethrough(true))
		}
		switch textAlign {
		case AlignCenter:
			attrs = append(attrs, s.TextAlign(s.Center))
		case AlignRight:
			attrs = append(attrs, s.TextAlign(s.End))
		}
		ui.Text(sp.Text).Style(attrs...)
		return
	}

	var lines [][]InlineSpan
	var cur []InlineSpan
	for _, sp := range spans {
		if sp.LineBreak {
			lines = append(lines, cur)
			cur = nil
			continue
		}
		cur = append(cur, sp)
	}
	if len(cur) > 0 || len(lines) == 0 {
		lines = append(lines, cur)
	}

	justify := s.Start
	switch textAlign {
	case AlignCenter:
		justify = s.Center
	case AlignRight:
		justify = s.End
	}

	ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
		for _, lnSpans := range lines {
			if len(lnSpans) == 0 {
				ui.Box().Style(s.Height(baseSize * 0.6))
				continue
			}
			ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Align(s.Center), s.Justify(justify), s.Gap(3.5)).Children(func() {
				for _, spItem := range lnSpans {
					sp := spItem
					if sp.IsImage {
						targetURL := sp.LinkURL
						targetTitle := sp.LinkTitle
						tip := targetURL
						if targetTitle != "" {
							tip = targetTitle + " (" + targetURL + ")"
						}
						ui.ButtonBase().
							Label("md-img:"+sp.Text).
							Tooltip(tip).
							OnClick(func() {
								if opts.OnLinkClick != nil {
									opts.OnLinkClick(targetURL, targetTitle)
								}
							}).
							Style(
								s.Padding(2, 7),
								rad(4),
								s.Align(s.Center),
								s.Gap(4),
								s.Background(s.Palette.Accent.Alpha(0.12)),
								s.BorderWidth(1),
								s.BorderColor(s.Palette.Accent.Alpha(0.55)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Text("IMG").Style(s.Font("monospace"), s.FontSize(9), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent))
								ui.Text(sp.Text).Style(s.FontSize(baseSize-0.5), s.FontWeight(s.Medium), s.TextColor(s.Palette.Text), s.SingleLine(true))
							})
						continue
					}
					if sp.Code {
						codeFontSize := baseSize - 0.5
						if codeFontSize < 10 {
							codeFontSize = 10
						}
						ui.Box().Style(
							s.Padding(1, 5),
							rad(3.5),
							s.Background(s.Palette.Surface),
							s.BorderWidth(1),
							s.BorderColor(s.Palette.Border),
						).Children(func() {
							ui.Text(sp.Text).Style(
								s.Font("monospace"),
								s.FontSize(codeFontSize),
								s.TextColor(s.Palette.Accent),
							)
						})
						continue
					}

					fg := baseColor
					if sp.LinkURL != "" {
						fg = s.Palette.Accent
					}
					tAttrs := []s.Attr{
						s.FontSize(baseSize),
						s.LineHeight(1.45),
						s.TextColor(fg),
					}
					if forceBold || sp.Bold {
						tAttrs = append(tAttrs, s.FontWeight(s.Bold))
					}
					if sp.Italic {
						tAttrs = append(tAttrs, s.Italic(true))
					}
					if sp.Strike {
						tAttrs = append(tAttrs, s.Strikethrough(true))
					}
					if sp.LinkURL != "" {
						tAttrs = append(tAttrs, s.Underline(true))
						targetURL := sp.LinkURL
						targetTitle := sp.LinkTitle
						tip := targetURL
						if targetTitle != "" {
							tip = targetTitle + " (" + targetURL + ")"
						}
						ui.ButtonBase().
							Label("md-link:"+sp.Text).
							Tooltip(tip).
							OnClick(func() {
								if opts.OnLinkClick != nil {
									opts.OnLinkClick(targetURL, targetTitle)
								}
							}).
							Style(s.Padding(0, 1), s.Cursor(s.CursorPointer)).
							Children(func() {
								ui.Text(sp.Text).Style(tAttrs...)
							})
						continue
					}

					for _, word := range strings.Fields(sp.Text) {
						ui.Text(word).Style(tAttrs...)
					}
				}
			})
		}
	})
}

func deriveStudioEditorTheme(th *ui.Theme) *editor.Theme {
	if th == nil {
		th = ui.DarkTheme()
	}
	et := editor.DefaultTheme(th)
	et.Background = th.Resolve(th.Background)
	et.Text = th.Resolve(th.Text)
	et.LineNumber = th.Resolve(th.TextMuted).Alpha(0.65)
	et.ActiveLineNumber = th.Resolve(th.Accent)
	et.ActiveLine = th.Resolve(th.SurfaceHover).Alpha(0.55)
	et.GutterBorder = th.Resolve(th.Border).Alpha(0.6)
	et.Cursor = th.Resolve(th.Accent)
	et.Selection = th.Resolve(th.Selection)
	return et
}

func studioTextField(sig *ui.Signal[string], placeholder string, boxAttrs ...s.Attr) {
	var inp *ui.TextInputElement
	base := []s.Attr{
		s.Height(26),
		s.Padding(0, 8),
		rad(4),
		s.Align(s.Center),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Hover(s.BorderColor(s.Palette.BorderStrong)),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		s.Cursor(s.CursorText),
	}
	row := ui.Row().
		OnClick(func() {
			if inp != nil {
				inp.Focus()
			}
		}).
		Style(base...)
	if len(boxAttrs) > 0 {
		row.Style(boxAttrs...)
	}
	row.Children(func() {
		inp = ui.TextInputBase(sig).Placeholder(placeholder)
		inp.Style(
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
			s.FontSize(11),
			s.TextColor(s.Palette.Text),
			s.Overflow(s.Clip),
		)
		inp.FocusRing(false)
	})
}

// RenderStudio mounts the full desktop Markdown Studio: Document Explorer sidebar,
// KeepFocus formatting toolbar, Edit | Split | Preview mode switcher, OKLab-themed MyGo
// GPU markdown editor (`NoAutoClose: true`), live synced GFM preview with interactive
// task checkboxes, clickable Heading Outline rail, and live Ln/Col + metrics footer.
func RenderStudio(st *StudioState, opts StudioOptions) ui.Element {
	if st == nil {
		st = NewStudioState("")
	}
	st.Editor.NoAutoClose = true
	if st.Editor.Font.Size <= 0 {
		st.Editor.Font.Size = 12
	}

	if opts.OnChange != nil && st.Editor != nil && st.Editor.Buffer != nil {
		off := st.Editor.Buffer.OnEdit(func(_, next editor.Snapshot, _ []editor.Change) {
			opts.OnChange(next.String())
		})
		ui.OnCleanup(off)
	}

	ui.Effect(func() {
		if c := ui.Current(); c != nil {
			st.Editor.Theme = deriveStudioEditorTheme(c.Theme())
			st.Editor.Refresh()
		}
	})

	return ui.Column().Label("markdown-studio").Style(
		s.Width(s.Fill),
		s.Height(s.Fill),
		s.MinHeight(0),
		s.Gap(8),
		s.Background(s.Palette.Background),
	).Children(func() {
		if opts.ShowToolbar {
			renderStudioToolbar(st, opts)
		}

		ui.Dynamic(func() {
			mode := st.Mode.Get()
			if mode != ModeEdit && mode != ModePreview {
				mode = ModeSplit
			}
			showExplorer := opts.ShowExplorer && st.ExplorerOpen.Get()
			showOutline := opts.ShowOutline && st.OutlineOpen.Get()

			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(0),
				s.Grow(1),
				s.MinHeight(0),
				s.Gap(8),
			).Children(func() {
				if showExplorer {
					renderExplorerSidebar(st)
				}

				if mode == ModeEdit || mode == ModeSplit {
					ui.Box().Style(
						s.Width(0),
						s.Height(s.Fill),
						s.Grow(1),
						s.MinWidth(0),
						s.MinHeight(0),
						rad(6),
						s.Overflow(s.Clip),
						s.Background(s.Palette.Background),
						s.BorderWidth(1),
						s.BorderColor(s.Palette.Border),
						s.FocusWithin(s.BorderColor(s.Palette.Accent)),
					).Children(func() {
						editor.View(st.Editor).Style(s.Width(s.Fill), s.Height(s.Fill))
					})
				}

				if mode == ModePreview || mode == ModeSplit {
					ui.Box().Style(
						s.Width(0),
						s.Height(s.Fill),
						s.Grow(1),
						s.MinWidth(0),
						s.MinHeight(0),
					).Children(func() {
						ui.Dynamic(func() {
							_ = st.Editor.Version()
							_ = st.Revision.Get()
							txt := st.Text()
							RenderView(txt, ViewOptions{
								CodeActionLabel: opts.CodeActionLabel,
								OnCodeCopy:      opts.OnCodeCopy,
								OnCodeAction:    opts.OnCodeAction,
								OnLinkClick:     opts.OnLinkClick,
								OnToggleTask: func(sourceLine int, _ bool) {
									st.ToggleTaskAtLine(sourceLine)
								},
							})
						})
					})
				}

				if showOutline {
					renderOutlineSidebar(st)
				}
			})
		})

		if opts.ShowFooter {
			renderStudioFooter(st, opts)
		}
	})
}

func renderStudioToolbar(st *StudioState, opts StudioOptions) {
	ui.Column().Style(
		s.Width(s.Fill),
		s.Gap(6),
		s.Padding(8, 10),
		rad(6),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shrink(0),
	).Children(func() {
		// Row 1: Explorer toggle, Title & Folder inputs, Mode switcher (Edit | Split | Preview), Outline toggle
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(6), s.Grow(1), s.MinWidth(0)).Children(func() {
				if opts.ShowExplorer {
					ui.Dynamic(func() {
						open := st.ExplorerOpen.Get()
						mdPillBtn("Docs", "md-toggle-explorer", open, false, func() {
							st.ExplorerOpen.Set(!st.ExplorerOpen.Peek())
						})
					})
				}

				studioTextField(st.Title, "Document title...", s.Grow(2), s.MinWidth(110))
				studioTextField(st.Folder, "Folder", s.Width(108))
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Shrink(0)).Children(func() {
				ui.Dynamic(func() {
					mode := st.Mode.Get()
					mdPillBtn("Edit", "md-mode:edit", mode == ModeEdit, false, func() {
						st.Mode.Set(ModeEdit)
					})
					mdPillBtn("Split", "md-mode:split", mode == ModeSplit, false, func() {
						st.Mode.Set(ModeSplit)
					})
					mdPillBtn("Preview", "md-mode:preview", mode == ModePreview, false, func() {
						st.Mode.Set(ModePreview)
					})
				})

				if opts.ShowOutline {
					ui.Box().Style(s.Width(1), s.Height(16), s.Margin(0, 2), s.Background(s.Palette.Border))
					ui.Dynamic(func() {
						open := st.OutlineOpen.Get()
						mdPillBtn("Outline", "md-toggle-outline", open, false, func() {
							st.OutlineOpen.Set(!st.OutlineOpen.Peek())
						})
					})
				}
			})
		})

		// Row 2: KeepFocus Quick Formatting Bar + Find + Undo/Redo
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(6), s.Wrap(true)).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(4), s.Wrap(true)).Children(func() {
				insertBtn := func(label, aria, snippet string) {
					mdFormatBtn(label, aria, true, func() {
						st.InsertSnippet(snippet)
					})
				}
				wrapBtn := func(label, aria, prefix, suffix, ph string) {
					mdFormatBtn(label, aria, true, func() {
						st.WrapSelection(prefix, suffix, ph)
					})
				}
				insertBtn("H1", "md-fmt:h1", "\n# Heading 1\n")
				insertBtn("H2", "md-fmt:h2", "\n## Heading 2\n")
				wrapBtn("Bold", "md-fmt:bold", "**", "**", "bold")
				wrapBtn("Italic", "md-fmt:italic", "*", "*", "italic")
				wrapBtn("Code", "md-fmt:code", "`", "`", "code")
				insertBtn("Fence", "md-fmt:fence", "\n```go\nfunc main() {}\n```\n")
				insertBtn("Task", "md-fmt:task", "\n- [ ] Action item\n")
				insertBtn("Callout", "md-fmt:callout", "\n> [!NOTE]\n> Key architectural note.\n")
				insertBtn("Table", "md-fmt:table", "\n| Column | Type | Status |\n| :--- | :---: | ---: |\n| alpha | core | ready |\n")
				insertBtn("Rule", "md-fmt:rule", "\n---\n")
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(4)).Children(func() {
				mdFormatBtn("Find", "md-find", true, func() {
					if st.Editor != nil {
						st.Editor.Run(editor.Find)
					}
				})
				mdFormatBtn("Undo", "md-undo", true, func() {
					if st.Editor != nil {
						if st.Editor.Run(editor.Undo) || (st.Editor.Buffer != nil && st.Editor.Buffer.Undo()) {
							st.bump()
						}
					}
				})
				mdFormatBtn("Redo", "md-redo", true, func() {
					if st.Editor != nil {
						if st.Editor.Run(editor.Redo) || (st.Editor.Buffer != nil && st.Editor.Buffer.Redo()) {
							st.bump()
						}
					}
				})
			})
		})
	})
}

func renderExplorerSidebar(st *StudioState) {
	ui.Column().Style(
		s.Width(178),
		s.Height(s.Fill),
		s.Shrink(0),
		s.Padding(8),
		s.Gap(6),
		rad(6),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(4)).Children(func() {
			ui.Text("DOCUMENTS").Style(
				s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted),
			)
			ui.Row().Style(s.Gap(4)).Children(func() {
				mdPillBtn("+ New", "md-doc-new", true, false, func() {
					st.CreateDocument("", "General", "# New Note\n\n- [ ] First item\n")
				})
				ui.Dynamic(func() {
					if len(st.Documents.Get()) > 1 {
						mdFormatBtn("Delete", "md-doc-delete", false, func() {
							st.DeleteDocument(st.ActiveDocID.Peek())
						})
					}
				})
			})
		})

		studioTextField(st.SearchQuery, "Filter documents...", s.Width(s.Fill), s.Height(25))

		ui.ScrollView().Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				q := strings.ToLower(strings.TrimSpace(st.SearchQuery.Get()))
				docs := st.Documents.Get()
				activeID := st.ActiveDocID.Get()

				ui.Column().Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					matched := 0
					for _, docItem := range docs {
						d := docItem
						if q != "" {
							hay := strings.ToLower(d.Title + " " + d.Folder + " " + d.Content)
							if !strings.Contains(hay, q) {
								continue
							}
						}
						matched++
						isSel := d.ID == activeID
						bg := s.Palette.Background
						bd := s.Palette.Border
						titleCol := s.Palette.Text
						if isSel {
							bg = s.Palette.Accent.Alpha(0.14)
							bd = s.Palette.Accent
							titleCol = s.Palette.Accent
						}
						previewLine := firstNonEmptyDocLine(d.Content)

						ui.ButtonBase().
							Label("md-doc:"+d.ID).
							OnClick(func() {
								st.SelectDocument(d.ID)
							}).
							Style(
								s.Width(s.Fill),
								s.Padding(6, 8),
								rad(5),
								s.Background(bg),
								s.BorderWidth(1),
								s.BorderColor(bd),
								s.Hover(s.BorderColor(s.Palette.Accent)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Column().Style(s.Width(s.Fill), s.Gap(2), s.MinWidth(0)).Children(func() {
									ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(4)).Children(func() {
										ui.Row().Style(s.Align(s.Center), s.Gap(5), s.MinWidth(0), s.Grow(1)).Children(func() {
											ui.Icon(svgDoc).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.Accent), s.Shrink(0))
											ui.Text(d.Title).Style(
												s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(titleCol),
												s.SingleLine(true), s.Overflow(s.Clip),
											)
										})
										if d.Folder != "" {
											ui.Text(d.Folder).Style(
												s.Font("monospace"), s.FontSize(9), s.TextColor(s.Palette.TextMuted), s.Shrink(0),
											)
										}
									})
									if previewLine != "" {
										ui.Text(previewLine).Style(
											s.FontSize(10), s.TextColor(s.Palette.TextMuted),
											s.SingleLine(true), s.Overflow(s.Clip), s.Width(s.Fill),
										)
									}
								})
							})
					}
					if matched == 0 {
						ui.Text("No matching documents.").Style(s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.Padding(4))
					}
				})
			})
		})
	})
}

func renderOutlineSidebar(st *StudioState) {
	ui.Column().Style(
		s.Width(154),
		s.Height(s.Fill),
		s.Shrink(0),
		s.Padding(8),
		s.Gap(6),
		rad(6),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Text("OUTLINE").Style(
			s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted),
		)
		ui.ScrollView().Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0)).Children(func() {
			ui.Dynamic(func() {
				_ = st.Editor.Version()
				_ = st.Revision.Get()
				headings := ExtractHeadings(st.Text())
				ui.Column().Style(s.Width(s.Fill), s.Gap(3)).Children(func() {
					if len(headings) == 0 {
						ui.Text("Add # headings to populate the outline.").Style(
							s.FontSize(10.5), s.TextColor(s.Palette.TextMuted),
						)
						return
					}
					for _, hItem := range headings {
						h := hItem
						indent := float32(h.Level-1) * 10
						if indent < 0 {
							indent = 0
						} else if indent > 40 {
							indent = 40
						}
						fw := s.Regular
						col := s.Palette.TextMuted
						if h.Level <= 2 {
							fw = s.Semibold
							col = s.Palette.Text
						}
						ui.ButtonBase().
							KeepFocus().
							Label(fmt.Sprintf("md-outline:%d", h.SourceLine)).
							OnClick(func() {
								if st.Editor != nil {
									st.Editor.ScrollTo(h.SourceLine)
								}
							}).
							Style(
								s.Width(s.Fill),
								s.Padding(4, 6, 4, 6+indent),
								rad(4),
								s.Align(s.Center),
								s.Hover(s.Background(s.Palette.SurfaceHover)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Text(h.Text).Style(
									s.FontSize(10.8),
									s.FontWeight(fw),
									s.TextColor(col),
									s.SingleLine(true),
									s.Overflow(s.Clip),
									s.Width(s.Fill),
								)
							})
					}
				})
			})
		})
	})
}

func renderStudioFooter(st *StudioState, opts StudioOptions) {
	ui.Row().Style(
		s.Width(s.Fill),
		s.Height(28),
		s.Padding(0, 10),
		rad(6),
		s.Align(s.Center),
		s.Justify(s.SpaceBetween),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Shrink(0),
	).Children(func() {
		ui.Text(func() string {
			_ = st.Editor.Version()
			_ = st.Revision.Get()
			pos := st.Editor.CursorPos()
			stats := ComputeStats(st.Text())
			summary := fmt.Sprintf("Ln %d, Col %d · %d lines · %d words · %d chars · %d blocks",
				pos.Line+1, pos.Col+1, stats.Lines, stats.Words, stats.Chars, stats.Blocks)
			if stats.TasksTotal > 0 {
				summary += fmt.Sprintf(" · Tasks %d/%d", stats.TasksDone, stats.TasksTotal)
			}
			if st.IsDirty() {
				summary += " · Unsaved"
			}
			return summary
		}).Style(
			s.Font("monospace"),
			s.FontSize(10.5),
			s.TextColor(s.Palette.TextMuted),
			s.SingleLine(true),
		)

		ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
			mdPillBtn("Save Document", "md-save", true, true, func() {
				saved := st.SaveActiveDocument()
				if opts.OnSave != nil {
					opts.OnSave(saved)
				}
			})
		})
	})
}

func firstNonEmptyDocLine(src string) string {
	for _, raw := range strings.Split(src, "\n") {
		tr := strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(raw), "#>-*+ "))
		if tr != "" && !strings.HasPrefix(tr, "[!") && !strings.HasPrefix(tr, "```") {
			return tr
		}
	}
	return ""
}

func mdPillBtn(text, label string, active, keepFocus bool, onClick func()) {
	bg := s.Palette.Background
	bd := s.Palette.Border
	fg := s.Palette.TextMuted
	fw := s.Medium
	if active {
		bg = s.Palette.Accent.Alpha(0.16)
		bd = s.Palette.Accent
		fg = s.Palette.Accent
		fw = s.Semibold
	}
	btn := ui.ButtonBase().
		Label(label).
		OnClick(onClick).
		Style(
			s.Height(23),
			s.Padding(0, 8),
			rad(4),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(bg),
			s.BorderWidth(1),
			s.BorderColor(bd),
			s.Hover(s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer),
		)
	if keepFocus {
		btn.KeepFocus()
	}
	btn.Children(func() {
		ui.Text(text).Style(s.FontSize(10.5), s.FontWeight(fw), s.TextColor(fg), s.SingleLine(true))
	})
}

func mdFormatBtn(text, label string, keepFocus bool, onClick func()) {
	btn := ui.ButtonBase().
		Label(label).
		OnClick(onClick).
		Style(
			s.Height(21),
			s.Padding(0, 7),
			rad(3.5),
			s.Align(s.Center),
			s.Justify(s.Center),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.Background(s.Palette.SurfaceHover), s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorPointer),
		)
	if keepFocus {
		btn.KeepFocus()
	}
	btn.Children(func() {
		ui.Text(text).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.Text), s.SingleLine(true))
	})
}

// SampleDocuments returns a multi-document CommonMark + GFM workspace demonstrating
// headings, callouts, interactive checklists, aligned GFM tables, and code blocks.
func SampleDocuments() []DocumentItem {
	return []DocumentItem{
		{
			ID:        "release-plan",
			Title:     "Architecture & v0.5 Plan",
			Folder:    "Specs",
			UpdatedAt: "2m ago",
			Content: strings.Join([]string{
				"# Nothing UI v0.5 Architecture",
				"",
				"> [!NOTE] Zero-Coupled Atomic Design",
				"> Every component package compiles with `CGO_ENABLED=0` and imports **zero** sibling packages.",
				"",
				"## Release Checklist",
				"",
				"- [x] Layered Sugiyama DAG & hierarchical auto-layout in `topology`",
				"- [x] Keyed `ui.For` floating window layer with 8-edge resize & Aero Snap",
				"- [ ] Encapsulated GPU `code.Editor`, virtualized viewers & global corner-radius tokens",
				"",
				"## Package Capability Matrix",
				"",
				"| Package | Surface | Coupling | Status |",
				"| :--- | :--- | :---: | ---: |",
				"| `markdown` | AST + GFM Preview + Split Studio | `0` | **Ready** |",
				"| `code` | GPU Editor + Virtualized CodeBlock | `0` | **Ready** |",
				"| `window` | 8-Edge Resize + Aero Snap + OS Detach | `0` | **Ready** |",
				"",
				"## Quick Embed Snippet",
				"",
				"```go",
				"st := markdown.NewStudioStateWithDocs(markdown.SampleDocuments(), \"release-plan\")",
				"markdown.RenderStudio(st, markdown.DefaultStudioOptions())",
				"```",
			}, "\n"),
		},
		{
			ID:        "incident-playbook",
			Title:     "Incident Response Playbook",
			Folder:    "Ops",
			UpdatedAt: "1h ago",
			Content: strings.Join([]string{
				"# Edge Latency Playbook",
				"",
				"> [!WARNING] Traffic Shift Guardrail",
				"> Drain regional ingress pools gradually (`25% -> 50% -> 100%`) while monitoring p99 error budgets.",
				"",
				"## Triage Steps",
				"",
				"1. Inspect regional health metrics in `chart.LineChart`.",
				"2. Verify route fanout and active endpoints in `topology.Render`.",
				"3. Record post-mortem action items below:",
				"",
				"- [x] Capture baseline latency histogram",
				"- [ ] Rotate upstream TLS session ticket keys",
			}, "\n"),
		},
		{
			ID:        "syntax-guide",
			Title:     "GFM Syntax Reference",
			Folder:    "Docs",
			UpdatedAt: "1d ago",
			Content: strings.Join([]string{
				"# CommonMark & GFM Reference",
				"",
				"Supports **bold**, *italic*, ***bold-italic***, ~~strikethrough~~, `inline_code_with_underscores`, and [Nothing Repo][repo].",
				"",
				"> [!TIP]",
				"> Click any `- [ ]` checkbox in the Preview pane to toggle its state directly in the live editor buffer.",
				"",
				"[repo]: https://github.com/scriptk1d/nothing \"Nothing UI Repository\"",
			}, "\n"),
		},
	}
}
