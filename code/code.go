// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package code provides atomic, zero-sibling-dependency multi-line Textarea editors,
// multi-language syntax-highlighted CodeBlock viewers, and O(visible) VirtualList
// log/record streams for MyGo applications.
package code

import (
	"fmt"
	"strings"
	"unicode"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

var (
	svgCopy = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16"><path d="M5.75 2A1.75 1.75 0 0 0 4 3.75v6.5C4 11.22 4.78 12 5.75 12h6.5A1.75 1.75 0 0 0 14 10.25v-6.5A1.75 1.75 0 0 0 12.25 2zm-.25 1.75c0-.14.11-.25.25-.25h6.5c.14 0 .25.11.25.25v6.5a.25.25 0 0 1-.25.25h-6.5a.25.25 0 0 1-.25-.25zM2.5 5.25v6.5c0 1.52 1.23 2.75 2.75 2.75h6.5v-1.5h-6.5c-.69 0-1.25-.56-1.25-1.25v-6.5z"/></svg>`))
	svgCheck = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M3.5 8.5L6.5 11.5L12.5 4.5"/></svg>`))
)

// TextareaOptions configures a multi-line Textarea editor.
type TextareaOptions struct {
	Placeholder string
	Height      float32
	Monospace   bool
	NoWrap      bool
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

// Textarea renders a styled multi-line text editor backed by ui.TextArea with optional
// monospace mode, horizontal scroll (NoWrap), and a live line/character status footer.
func Textarea(value *ui.Signal[string], opts TextareaOptions) ui.Element {
	if value == nil {
		value = ui.NewSignal("")
	}
	h := opts.Height
	if h <= 0 {
		h = 110
	}
	return ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(6),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.FocusWithin(s.BorderColor(s.Palette.Accent)),
		s.Overflow(s.Clip),
	).Children(func() {
		ta := ui.TextArea(value)
		if opts.Placeholder != "" {
			ta.Placeholder(opts.Placeholder)
		}
		if opts.OnChange != nil {
			ta.OnChange(opts.OnChange)
		}
		attrs := []s.Attr{
			s.Width(s.Fill),
			s.Height(h),
			s.Padding(8, 10),
			s.FontSize(11.5),
			s.LineHeight(1.45),
			s.BorderWidth(0),
			s.Background(s.Transparent),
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
			).Children(func() {
				ui.Text(func() string {
					ln, ch := CountLinesAndRunes(value.Get())
					return fmt.Sprintf("%d lines · %d chars", ln, ch)
				}).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))

				ui.Row().Style(s.Align(s.Center), s.Gap(6)).Children(func() {
					if opts.OnCopy != nil {
						ui.ButtonBase().
							Label("Copy").
							OnClick(func() { opts.OnCopy(value.Peek()) }).
							Style(
								s.Height(18), s.Padding(0, 6), s.Radius(3),
								s.Align(s.Center), s.Gap(4),
								s.TextColor(s.Palette.TextMuted),
								s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
								s.Cursor(s.CursorPointer),
							).
							Children(func() {
								ui.Icon(svgCopy).Style(s.Width(10), s.Height(10))
								ui.Text("Copy").Style(s.FontSize(10))
							})
					}
					ui.ButtonBase().
						Label("Clear").
						OnClick(func() {
							value.Set("")
							if opts.OnChange != nil {
								opts.OnChange()
							}
						}).
						Style(
							s.Height(18), s.Padding(0, 6), s.Radius(3),
							s.Align(s.Center),
							s.TextColor(s.Palette.TextMuted),
							s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Text("Clear").Style(s.FontSize(10))
						})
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
		// Line comments: //, #, --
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

		// Quoted strings: "...", '...', `...`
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
			// In JSON/YAML, a quoted string followed by ':' is an object key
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

		// Numbers
		if line[i] >= '0' && line[i] <= '9' {
			j := i + 1
			for j < n && ((line[j] >= '0' && line[j] <= '9') || line[j] == '.' || line[j] == 'x' || line[j] == '_') {
				j++
			}
			emit(line[i:j], TokenNumber)
			i = j
			continue
		}

		// Identifiers / Keywords
		r := rune(line[i])
		if unicode.IsLetter(r) || r == '_' {
			j := i + 1
			for j < n && (unicode.IsLetter(rune(line[j])) || unicode.IsDigit(rune(line[j])) || line[j] == '_' || line[j] == '-') {
				j++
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

// CodeBlockOptions configures a syntax-highlighted CodeBlock viewer.
type CodeBlockOptions struct {
	Language    string
	Title       string
	LineNumbers bool
	MaxHeight   float32
	OnCopy      func(code string)
}

// CodeBlock renders a syntax-highlighted monospace code block with optional titlebar,
// language pill, gutter line numbers, and 1-click Copy feedback.
func CodeBlock(src string, opts CodeBlockOptions) ui.Element {
	copied := ui.NewSignal(false)
	lang := opts.Language
	if lang == "" {
		lang = "go"
	}
	lines := strings.Split(strings.TrimRight(src, "\n"), "\n")
	maxH := opts.MaxHeight
	if maxH <= 0 {
		maxH = 240
	}

	return ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(7),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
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
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				if opts.Title != "" {
					ui.Text(opts.Title).Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				}
				ui.Text(strings.ToUpper(lang)).Style(
					s.Font("monospace"),
					s.FontSize(9.5),
					s.FontWeight(s.Semibold),
					s.TextColor(s.Palette.Accent),
					s.Background(s.Palette.Accent.Alpha(0.14)),
					s.Padding(1, 5),
					s.Radius(3),
				)
			})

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
				ui.ButtonBase().
					Label("Copy code").
					OnClick(func() {
						copied.Set(true)
						if opts.OnCopy != nil {
							opts.OnCopy(src)
						}
					}).
					Style(
						s.Height(20), s.Padding(0, 7), s.Gap(4), s.Radius(4),
						s.Align(s.Center),
						s.TextColor(fg),
						s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
						s.Cursor(s.CursorPointer),
					).
					Children(func() {
						ui.Icon(ic).Style(s.Width(10), s.Height(10))
						ui.Text(lbl).Style(s.FontSize(10), s.FontWeight(s.Medium))
					})
			})
		})

		// Highlighted lines container
		ui.Column().Style(
			s.Width(s.Fill),
			s.MaxHeight(maxH),
			s.Padding(8, 10),
			s.Gap(2),
			s.Overflow(s.Scroll),
		).Children(func() {
			for idx, rawLine := range lines {
				lineNo := idx + 1
				lnText := strings.ReplaceAll(rawLine, "\t", "    ")
				toks := TokenizeLine(lnText, lang)

				ui.Row().Style(s.Width(s.Fill), s.Gap(10), s.Align(s.Start)).Children(func() {
					if opts.LineNumbers {
						ui.Text(fmt.Sprintf("%2d", lineNo)).Style(
							s.Width(22),
							s.Font("monospace"),
							s.FontSize(11),
							s.TextColor(s.Palette.TextMuted.Alpha(0.55)),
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
		})
	})
}

// VirtualListOptions configures an O(visible) virtualized list or log stream viewer.
type VirtualListOptions[T any, K comparable] struct {
	Title      string
	Height     float32
	RowHeight  float32
	FollowEnd  bool
	Selected   *ui.Signal[K]
	OnActivate func(item T)
	RenderRow  func(item T, index int, selected bool)
}

// VirtualList mounts a high-throughput virtualized scroll viewer backed by MyGo's ui.List,
// materializing only visible rows so 10,000+ log lines or records render at 60+ FPS.
func VirtualList[T any, K comparable](items []T, key func(T) K, opts VirtualListOptions[T, K]) ui.Element {
	h := opts.Height
	if h <= 0 {
		h = 200
	}
	rowH := opts.RowHeight
	if rowH <= 0 {
		rowH = 24
	}

	return ui.Column().Style(
		s.Width(s.Fill),
		s.Height(h),
		s.Radius(7),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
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
				ui.Text(opts.Title).Style(s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				ui.Text(fmt.Sprintf("%d rows (virtualized)", len(items))).Style(
					s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.Accent),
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
			Style(s.Width(s.Fill), s.Grow(1), s.MinHeight(0))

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
