// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package code provides atomic, zero-sibling-dependency multi-line Textarea editors,
// encapsulated GPU code/text editors (Editor / TextEditor backed by MyGo ui/editor),
// virtualized multi-language syntax-highlighted CodeBlock viewers, and O(visible)
// VirtualList log/record streams for MyGo applications.
package code

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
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
	svgCopy = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M5.75 2A1.75 1.75 0 0 0 4 3.75v6.5C4 11.22 4.78 12 5.75 12h6.5A1.75 1.75 0 0 0 14 10.25v-6.5A1.75 1.75 0 0 0 12.25 2zm-.25 1.75c0-.14.11-.25.25-.25h6.5c.14 0 .25.11.25.25v6.5a.25.25 0 0 1-.25.25h-6.5a.25.25 0 0 1-.25-.25zM2.5 5.25v6.5c0 1.52 1.23 2.75 2.75 2.75h6.5v-1.5h-6.5c-.69 0-1.25-.56-1.25-1.25v-6.5z"/></svg>`))
	svgCheck = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5L6.5 11.5L12.5 4.5"/></svg>`))
)

// copyWithFeedback writes text to the OS clipboard (via ui.Current().WriteClipboard),
// invokes optional onCopy, marks copied = true, and automatically resets copied back
// to false after 1.5 seconds on the UI clock.
func copyWithFeedback(text string, copied *ui.Signal[bool], seq *uint64, onCopy func(string)) {
	if c := ui.Current(); c != nil {
		c.WriteClipboard(text)
	}
	if onCopy != nil {
		onCopy(text)
	}
	if copied == nil {
		return
	}
	*seq++
	ticket := *seq
	copied.Set(true)
	if c := ui.Current(); c != nil {
		c.After(1500*time.Millisecond, func() {
			if *seq == ticket {
				copied.Set(false)
			}
		})
	}
}

// TextareaOptions configures a multi-line Textarea editor.
type TextareaOptions struct {
	Placeholder string
	Label       string
	Height      float32
	FillHeight  bool
	Monospace   bool
	NoWrap      bool
	TabIndents  bool
	ReadOnly    bool
	Disabled    bool
	ShowMetrics bool
	OnChange    func()
	OnCopy      func(text string)
}

// CountLinesAndRunes returns the 1-based line count and character count of text.
func CountLinesAndRunes(text string) (lines, chars int) {
	if text == "" {
		return 1, 0
	}
	return strings.Count(text, "\n") + 1, len([]rune(text))
}

// Textarea renders an encapsulated multi-line text editor backed by ui.TextAreaBase with
// outer click-to-focus, optional Tab indentation, FillHeight elastic sizing, real clipboard
// Copy with auto-reset feedback, and a KeepFocus status footer.
func Textarea(value *ui.Signal[string], opts TextareaOptions) ui.Element {
	if value == nil {
		value = ui.NewSignal("")
	}
	h := opts.Height
	if h <= 0 {
		h = 110
	}
	copied := ui.NewSignal(false)
	var copySeq uint64
	var ta *ui.TextAreaElement

	outerAttrs := []s.Attr{
		s.Width(s.Fill),
		rad(6),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Hover(s.BorderColor(s.Palette.BorderStrong)),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		s.Overflow(s.Clip),
	}
	if opts.FillHeight {
		outerAttrs = append(outerAttrs, s.Height(0), s.Grow(1), s.MinHeight(0))
	}

	col := ui.Column().
		OnClick(func() {
			if ta != nil && !opts.Disabled {
				ta.Focus()
			}
		}).
		Style(outerAttrs...)
	if opts.Disabled {
		col.Disabled(true).Style(s.Opacity(0.5))
	}

	return col.Children(func() {
		ta = ui.TextAreaBase(value)
		if opts.Label != "" {
			ta.Label(opts.Label)
		}
		if opts.Placeholder != "" {
			ta.Placeholder(opts.Placeholder)
		}
		if opts.TabIndents {
			ta.OnTextKey(func(tk ui.TextKey) bool {
				if tk.Key == ui.KeyTab && tk.Mods == 0 && !opts.ReadOnly {
					a, b := ta.TextSelection()
					if a > b {
						a, b = b, a
					}
					ta.ReplaceText(a, b, "\t")
					ta.SetTextSelection(a+1, a+1)
					if opts.OnChange != nil {
						opts.OnChange()
					}
					return true
				}
				return false
			})
		}
		if opts.ReadOnly {
			ta.ReadOnly(true)
		}
		if opts.Disabled {
			ta.Disabled(true)
		}
		if opts.OnChange != nil {
			ta.OnChange(opts.OnChange)
		}

		attrs := []s.Attr{
			s.Width(s.Fill),
			s.MinWidth(0),
			s.MinHeight(0),
			s.Padding(8, 10),
			s.FontSize(11.5),
			s.LineHeight(1.45),
			s.TextColor(s.Palette.Text),
		}
		if opts.FillHeight {
			attrs = append(attrs, s.Height(0), s.Grow(1))
		} else {
			attrs = append(attrs, s.Height(h))
		}
		if opts.Monospace {
			attrs = append(attrs, s.Font("monospace"))
		}
		if opts.NoWrap {
			attrs = append(attrs, s.NoWrap(true))
		}
		ta.Style(attrs...)
		ta.FocusRing(false)

		if opts.ShowMetrics || opts.OnCopy != nil {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(24),
				s.Padding(0, 8),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Background(s.Palette.Surface),
				s.BorderWidth(1, 0, 0, 0),
				s.BorderColor(s.Palette.Border),
				s.Shrink(0),
			).Children(func() {
				ui.Text(func() string {
					ln, ch := CountLinesAndRunes(value.Get())
					return fmt.Sprintf("%d lines · %d chars", ln, ch)
				}).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))

				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					ui.ButtonBase().
						KeepFocus().
						Label("Copy").
						OnClick(func() {
							copyWithFeedback(value.Peek(), copied, &copySeq, opts.OnCopy)
						}).
						Style(
							s.Height(18), s.Padding(0, 6), rad(3),
							s.Align(s.Center), s.Gap(4),
							s.Hover(s.Background(s.Palette.SurfaceHover)),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Dynamic(func() {
								if copied.Get() {
									ui.Icon(svgCheck).Style(s.Width(10), s.Height(10), s.TextColor(s.Hex("#34d399")))
									ui.Text("Copied").Style(s.FontSize(10), s.TextColor(s.Hex("#34d399")))
								} else {
									ui.Icon(svgCopy).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted))
									ui.Text("Copy").Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted))
								}
							})
						})

					if !opts.ReadOnly && !opts.Disabled {
						ui.ButtonBase().
							KeepFocus().
							Label("Clear").
							OnClick(func() {
								if ta != nil {
									ta.ReplaceText(0, math.MaxInt, "")
								} else {
									value.Set("")
								}
								if opts.OnChange != nil {
									opts.OnChange()
								}
							}).
							Style(
								s.Height(18), s.Padding(0, 6), rad(3),
								s.Align(s.Center),
								s.TextColor(s.Palette.TextMuted),
								s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Text("Clear").Style(s.FontSize(10))
							})
					}
				})
			})
		}
	})
}

// TokenKind classifies lexical tokens for syntax highlighting.
type TokenKind uint8

const (
	TokenPlain TokenKind = iota
	TokenKeyword
	TokenTypeOrConst
	TokenString
	TokenNumber
	TokenComment
	TokenKey
)

// Token represents one lexed slice of a source code line.
type Token struct {
	Text string
	Kind TokenKind
}

var (
	codeKeywords = map[string]bool{
		"package": true, "import": true, "func": true, "return": true, "var": true, "const": true,
		"type": true, "struct": true, "interface": true, "if": true, "else": true, "for": true,
		"range": true, "switch": true, "case": true, "default": true, "defer": true, "go": true,
		"select": true, "break": true, "continue": true, "map": true, "chan": true,
		"let": true, "async": true, "await": true, "export": true, "from": true, "class": true,
		"SELECT": true, "FROM": true, "WHERE": true, "INSERT": true, "UPDATE": true, "JOIN": true,
		"ORDER": true, "BY": true, "LIMIT": true, "AND": true, "OR": true,
	}
	codeTypesAndConsts = map[string]bool{
		"string": true, "int": true, "int64": true, "uint64": true, "float32": true, "float64": true,
		"bool": true, "byte": true, "rune": true, "error": true, "any": true,
		"true": true, "false": true, "nil": true, "null": true, "undefined": true,
	}
)

// TokenizeLine performs fast, zero-dependency lexical tokenization on one line of code
// (supporting Go, JSON, YAML/TOML, Shell, SQL, and JS/TS idioms).
func TokenizeLine(line, lang string) []Token {
	if line == "" {
		return nil
	}
	lowLang := strings.ToLower(strings.TrimSpace(lang))
	hashComments := lowLang == "yaml" || lowLang == "yml" || lowLang == "toml" || lowLang == "sh" || lowLang == "bash" || lowLang == "py" || lowLang == "python"
	sqlComments := lowLang == "sql"

	var out []Token
	emit := func(txt string, kind TokenKind) {
		if txt == "" {
			return
		}
		if n := len(out); n > 0 && out[n-1].Kind == kind && kind == TokenPlain {
			out[n-1].Text += txt
			return
		}
		out = append(out, Token{Text: txt, Kind: kind})
	}

	i := 0
	n := len(line)
	for i < n {
		if i+1 < n && line[i] == '/' && line[i+1] == '/' {
			emit(line[i:], TokenComment)
			break
		}
		if hashComments && line[i] == '#' {
			emit(line[i:], TokenComment)
			break
		}
		if sqlComments && i+1 < n && line[i] == '-' && line[i+1] == '-' {
			emit(line[i:], TokenComment)
			break
		}

		if line[i] == '"' || line[i] == '\'' || line[i] == '`' {
			quote := line[i]
			j := i + 1
			for j < n {
				if line[j] == '\\' && quote != '`' && j+1 < n {
					j += 2
					continue
				}
				if line[j] == quote {
					j++
					break
				}
				j++
			}
			tokText := line[i:j]
			k := j
			for k < n && (line[k] == ' ' || line[k] == '\t') {
				k++
			}
			if k < n && line[k] == ':' && (lowLang == "json" || lowLang == "yaml" || lowLang == "yml") {
				emit(tokText, TokenKey)
			} else {
				emit(tokText, TokenString)
			}
			i = j
			continue
		}

		if line[i] >= '0' && line[i] <= '9' {
			j := i + 1
			isHex := line[i] == '0' && j < n && (line[j] == 'x' || line[j] == 'X')
			if isHex {
				j++
				for j < n && ((line[j] >= '0' && line[j] <= '9') || (line[j] >= 'a' && line[j] <= 'f') || (line[j] >= 'A' && line[j] <= 'F') || line[j] == '_') {
					j++
				}
			} else {
				for j < n && ((line[j] >= '0' && line[j] <= '9') || line[j] == '.' || line[j] == '_') {
					j++
				}
			}
			emit(line[i:j], TokenNumber)
			i = j
			continue
		}

		r, rSize := utf8.DecodeRuneInString(line[i:])
		if unicode.IsLetter(r) || r == '_' {
			j := i + rSize
			for j < n {
				nr, ns := utf8.DecodeRuneInString(line[j:])
				if unicode.IsLetter(nr) || unicode.IsDigit(nr) || nr == '_' || nr == '-' {
					j += ns
				} else {
					break
				}
			}
			word := line[i:j]
			k := j
			for k < n && (line[k] == ' ' || line[k] == '\t') {
				k++
			}
			if k < n && (line[k] == ':' || line[k] == '=') && (lowLang == "yaml" || lowLang == "yml" || lowLang == "toml") {
				emit(word, TokenKey)
			} else if codeKeywords[word] {
				emit(word, TokenKeyword)
			} else if codeTypesAndConsts[word] {
				emit(word, TokenTypeOrConst)
			} else {
				emit(word, TokenPlain)
			}
			i = j
			continue
		}

		emit(line[i:i+1], TokenPlain)
		i++
	}
	return out
}

func tokenColor(kind TokenKind) s.Color {
	isDark := true
	if c := ui.Current(); c != nil {
		if th := c.Theme(); th != nil {
			isDark = th.Dark
		}
	}
	if !isDark {
		switch kind {
		case TokenKeyword:
			return s.Hex("#7c3aed")
		case TokenTypeOrConst:
			return s.Hex("#0284c7")
		case TokenString:
			return s.Hex("#059669")
		case TokenNumber:
			return s.Hex("#d97706")
		case TokenComment:
			return s.Palette.TextMuted
		case TokenKey:
			return s.Hex("#2563eb")
		default:
			return s.Palette.Text
		}
	}
	switch kind {
	case TokenKeyword:
		return s.Hex("#c084fc")
	case TokenTypeOrConst:
		return s.Hex("#38bdf8")
	case TokenString:
		return s.Hex("#34d399")
	case TokenNumber:
		return s.Hex("#fbbf24")
	case TokenComment:
		return s.Palette.TextMuted
	case TokenKey:
		return s.Hex("#60a5fa")
	default:
		return s.Palette.Text
	}
}

// CodeBlockOptions configures a virtualized syntax-highlighted CodeBlock viewer.
// Highlighter abstracts custom syntax tokenization for CodeBlock.
type Highlighter interface {
	TokenizeLine(line, lang string) []Token
}

type CodeBlockOptions struct {
	Language    string
	Title       string
	LineNumbers bool
	MaxHeight   float32
	FillHeight  bool
	HideCopy    bool
	OnCopy      func(code string)
	Highlighter Highlighter
}

type virtualCodeLine struct {
	Index int
	Raw   string
}

// LineNumberGutterWidth computes the dynamic gutter width (in DIPs) required to fit
// totalLines without overflowing or misaligning on 1,000+ or 100,000+ line files.
func LineNumberGutterWidth(totalLines int) float32 {
	if totalLines < 10 {
		totalLines = 10
	}
	digits := len(strconv.Itoa(totalLines))
	return float32(digits)*7.6 + 8
}

// CodeBlock renders a virtualized, syntax-highlighted monospace code viewer with optional
// titlebar, language pill, auto-sizing line-number gutter, FillHeight flex support, and
// real OS clipboard Copy with 1.5s auto-reset feedback.
// Backed by ui.List so 10,000+ line files materialize only visible rows at 60+ FPS.
func CodeBlock(src string, opts CodeBlockOptions) ui.Element {
	copied := ui.NewSignal(false)
	var copySeq uint64
	lang := opts.Language
	if lang == "" {
		lang = "go"
	}
	rawLines := strings.Split(strings.TrimRight(src, "\n"), "\n")
	if len(rawLines) == 0 {
		rawLines = []string{""}
	}
	vLines := make([]virtualCodeLine, len(rawLines))
	for i, l := range rawLines {
		vLines[i] = virtualCodeLine{Index: i, Raw: strings.ReplaceAll(l, "\t", "    ")}
	}

	const rowH float32 = 19
	gutterW := LineNumberGutterWidth(len(vLines))

	outerAttrs := []s.Attr{
		s.Width(s.Fill),
		rad(7),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	}
	if opts.FillHeight || opts.MaxHeight < 0 {
		outerAttrs = append(outerAttrs, s.Height(0), s.Grow(1), s.MinHeight(0))
	}

	return ui.Column().Style(outerAttrs...).Children(func() {
		// Top bar: filename/title + language pill + Copy button
		ui.Row().Style(
			s.Width(s.Fill),
			s.Height(28),
			s.Padding(0, 10),
			s.Align(s.Center),
			s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0),
			s.BorderColor(s.Palette.Border),
			s.Shrink(0),
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8), s.MinWidth(0)).Children(func() {
				if opts.Title != "" {
					ui.Text(opts.Title).Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
				}
				ui.Text(strings.ToUpper(lang)).Style(
					s.Font("monospace"),
					s.FontSize(9.5),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Accent),
					s.Background(s.Palette.Accent.Alpha(0.14)),
					s.Padding(1, 5),
					rad(3),
					s.Shrink(0),
				)
			})

			if !opts.HideCopy {
				ui.ButtonBase().
					Label("Copy code").
					OnClick(func() {
						copyWithFeedback(src, copied, &copySeq, opts.OnCopy)
					}).
					Style(
						s.Height(20), s.Padding(0, 7), s.Gap(4), rad(4),
						s.Align(s.Center),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						s.Cursor(s.CursorPointer),
						s.Shrink(0),
					).
					Children(func() {
						ui.Dynamic(func() {
							isCopied := copied.Get()
							ic := svgCopy
							lbl := "Copy"
							fg := s.Palette.TextMuted
							if isCopied {
								ic = svgCheck
								lbl = "Copied"
								fg = s.Hex("#34d399")
							}
							ui.Icon(ic).Style(s.Width(10), s.Height(10), s.TextColor(fg))
							ui.Text(lbl).Style(s.FontSize(10), s.FontWeight(s.Medium), s.TextColor(fg))
						})
					})
			}
		})

		renderLine := func(vl virtualCodeLine) {
			lineNo := vl.Index + 1
			toks := TokenizeLine(vl.Raw, lang)
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(rowH),
				s.Padding(0, 10),
				s.Gap(10),
				s.Align(s.Center),
			).Children(func() {
				if opts.LineNumbers {
					ui.Text(strconv.Itoa(lineNo)).Style(
						s.Width(gutterW),
						s.TextAlign(s.End),
						s.Font("monospace"),
						s.FontSize(11),
						s.TextColor(s.Palette.TextMuted.Alpha(0.6)),
						s.SingleLine(true),
						s.Shrink(0),
					)
				}
				if len(toks) == 0 {
					ui.Text(" ").Style(s.Font("monospace"), s.FontSize(11))
					return
				}
				ui.RichText(func() {
					for _, tk := range toks {
						ui.Text(tk.Text).Style(s.TextColor(tokenColor(tk.Kind)))
					}
				}).Style(s.Font("monospace"), s.FontSize(11), s.NoWrap(true))
			})
		}

		if opts.FillHeight || opts.MaxHeight < 0 {
			ui.List(vLines, func(l virtualCodeLine) int { return l.Index }, func(l virtualCodeLine, _ ui.ListRow) {
				renderLine(l)
			}).
				RowHeight(rowH).
				Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0), s.Padding(4, 0))
			return
		}

		maxH := opts.MaxHeight
		if maxH <= 0 {
			maxH = 240
		}
		naturalH := float32(len(vLines))*rowH + 10
		bodyH := min(maxH, max(rowH+10, naturalH))
		ui.List(vLines, func(l virtualCodeLine) int { return l.Index }, func(l virtualCodeLine, _ ui.ListRow) {
			renderLine(l)
		}).
			RowHeight(rowH).
			Style(s.Width(s.Fill), s.Height(bodyH), s.Padding(4, 0))
	})
}

// VirtualListOptions configures an O(visible) virtualized list or log stream viewer.
type VirtualListOptions[T any, K comparable] struct {
	Title      string
	Height     float32
	FillHeight bool
	RowHeight  float32
	FollowEnd  bool
	Selected   *ui.Signal[K]
	OnActivate func(item T)
	RenderRow  func(item T, index int, selected bool)
}

// VirtualList mounts a high-throughput virtualized scroll viewer backed by MyGo's ui.List,
// materializing only visible rows so 10,000+ log lines or records render at 60+ FPS.
// Set FillHeight: true (or Height < 0) to stretch elastically inside flex/split containers.
func VirtualList[T any, K comparable](items []T, key func(T) K, opts VirtualListOptions[T, K]) ui.Element {
	rowH := opts.RowHeight
	if rowH <= 0 {
		rowH = 24
	}
	outerAttrs := []s.Attr{
		s.Width(s.Fill),
		rad(7),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	}
	if opts.FillHeight || opts.Height < 0 {
		outerAttrs = append(outerAttrs, s.Height(0), s.Grow(1), s.MinHeight(0))
	} else {
		h := opts.Height
		if h <= 0 {
			h = 200
		}
		outerAttrs = append(outerAttrs, s.Height(h))
	}

	return ui.Column().Style(outerAttrs...).Children(func() {
		if opts.Title != "" {
			ui.Row().Style(
				s.Width(s.Fill),
				s.Height(26),
				s.Padding(0, 10),
				s.Align(s.Center),
				s.Justify(s.SpaceBetween),
				s.Background(s.Palette.Surface),
				s.BorderWidth(0, 0, 1, 0),
				s.BorderColor(s.Palette.Border),
				s.Shrink(0),
			).Children(func() {
				ui.Text(opts.Title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
				ui.Text(fmt.Sprintf("%d rows (virtualized)", len(items))).Style(
					s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.Accent), s.Shrink(0),
				)
			})
		}

		list := ui.List(items, key, func(item T, r ui.ListRow) {
			if opts.RenderRow != nil {
				opts.RenderRow(item, r.Index(), r.Selected())
			}
		}).
			RowHeight(rowH).
			SelectionColor(s.Palette.Accent.Alpha(0.18)).
			Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0))

		if opts.FollowEnd {
			list.FollowEnd()
		}
		if opts.Selected != nil {
			list.Select(opts.Selected)
		}
		if opts.OnActivate != nil {
			list.OnActivate(opts.OnActivate)
		}
	})
}
