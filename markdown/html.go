// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

package markdown

import (
	"fmt"
	"html"
	"strings"
)

// ExportHTML converts CommonMark + GFM Markdown source into clean, standards-compliant,
// XSS-escaped semantic HTML5 (headings with slug IDs, GFM alert callouts, task lists,
// aligned pipe tables, fenced code blocks, blockquotes, lists, links, and inline images).
func ExportHTML(src string) string {
	blocks := Parse(src)
	if len(blocks) == 0 {
		return ""
	}
	var b strings.Builder
	for i := 0; i < len(blocks); i++ {
		blk := blocks[i]
		switch blk.Kind {
		case BlockHeading:
			lvl := blk.Level
			if lvl < 1 {
				lvl = 1
			} else if lvl > 6 {
				lvl = 6
			}
			slug := slugifyHeading(blk.Text)
			if slug != "" {
				fmt.Fprintf(&b, "<h%d id=%q>%s</h%d>\n", lvl, slug, renderSpansHTML(blk.Spans), lvl)
			} else {
				fmt.Fprintf(&b, "<h%d>%s</h%d>\n", lvl, renderSpansHTML(blk.Spans), lvl)
			}

		case BlockRule:
			b.WriteString("<hr />\n")

		case BlockCallout:
			cls := strings.ToLower(string(blk.Callout))
			fmt.Fprintf(&b, "<div class=\"markdown-alert markdown-alert-%s\">\n", html.EscapeString(cls))
			fmt.Fprintf(&b, "  <p class=\"markdown-alert-title\">%s</p>\n", html.EscapeString(blk.CalloutTitle))
			if len(blk.Spans) > 0 {
				fmt.Fprintf(&b, "  <p>%s</p>\n", renderSpansHTML(blk.Spans))
			}
			b.WriteString("</div>\n")

		case BlockQuote:
			depth := blk.IndentLevel
			if depth < 1 {
				depth = 1
			}
			for d := 0; d < depth; d++ {
				b.WriteString("<blockquote>")
			}
			fmt.Fprintf(&b, "<p>%s</p>", renderSpansHTML(blk.Spans))
			for d := 0; d < depth; d++ {
				b.WriteString("</blockquote>")
			}
			b.WriteByte('\n')

		case BlockTaskItem:
			b.WriteString("<ul class=\"contains-task-list\">\n")
			for ; i < len(blocks) && blocks[i].Kind == BlockTaskItem; i++ {
				tb := blocks[i]
				chk := ""
				if tb.Checked {
					chk = " checked"
				}
				fmt.Fprintf(&b, "  <li class=\"task-list-item\"><input type=\"checkbox\" disabled%s /> %s</li>\n",
					chk, renderSpansHTML(tb.Spans))
			}
			i--
			b.WriteString("</ul>\n")

		case BlockListItem:
			ordered := len(blk.Bullet) > 1 && (strings.HasSuffix(blk.Bullet, ".") || strings.HasSuffix(blk.Bullet, ")"))
			tag := "ul"
			if ordered {
				tag = "ol"
			}
			fmt.Fprintf(&b, "<%s>\n", tag)
			for ; i < len(blocks) && blocks[i].Kind == BlockListItem; i++ {
				lb := blocks[i]
				isOrd := len(lb.Bullet) > 1 && (strings.HasSuffix(lb.Bullet, ".") || strings.HasSuffix(lb.Bullet, ")"))
				if isOrd != ordered {
					break
				}
				fmt.Fprintf(&b, "  <li>%s</li>\n", renderSpansHTML(lb.Spans))
			}
			i--
			fmt.Fprintf(&b, "</%s>\n", tag)

		case BlockCode:
			if blk.Language != "" {
				fmt.Fprintf(&b, "<pre><code class=\"language-%s\">%s</code></pre>\n",
					html.EscapeString(blk.Language), html.EscapeString(blk.Code))
			} else {
				fmt.Fprintf(&b, "<pre><code>%s</code></pre>\n", html.EscapeString(blk.Code))
			}

		case BlockTable:
			b.WriteString("<table>\n  <thead>\n    <tr>\n")
			for cIdx, hCell := range blk.TableHeader {
				alignAttr := tableAlignStyleAttr(blk.TableAligns, cIdx)
				spans := ParseInline(hCell, blk.RefLinks)
				fmt.Fprintf(&b, "      <th%s>%s</th>\n", alignAttr, renderSpansHTML(spans))
			}
			b.WriteString("    </tr>\n  </thead>\n")
			if len(blk.TableRows) > 0 {
				b.WriteString("  <tbody>\n")
				for _, row := range blk.TableRows {
					b.WriteString("    <tr>\n")
					for cIdx := 0; cIdx < len(blk.TableHeader); cIdx++ {
						val := ""
						if cIdx < len(row) {
							val = row[cIdx]
						}
						alignAttr := tableAlignStyleAttr(blk.TableAligns, cIdx)
						spans := ParseInline(val, blk.RefLinks)
						fmt.Fprintf(&b, "      <td%s>%s</td>\n", alignAttr, renderSpansHTML(spans))
					}
					b.WriteString("    </tr>\n")
				}
				b.WriteString("  </tbody>\n")
			}
			b.WriteString("</table>\n")

		default:
			fmt.Fprintf(&b, "<p>%s</p>\n", renderSpansHTML(blk.Spans))
		}
	}
	return b.String()
}

func tableAlignStyleAttr(aligns []TableAlign, col int) string {
	if col < len(aligns) {
		switch aligns[col] {
		case AlignCenter:
			return ` style="text-align: center"`
		case AlignRight:
			return ` style="text-align: right"`
		}
	}
	return ""
}

func renderSpansHTML(spans []InlineSpan) string {
	var b strings.Builder
	for _, sp := range spans {
		if sp.LineBreak {
			b.WriteString("<br />\n")
			continue
		}
		if sp.IsImage {
			titleAttr := ""
			if sp.LinkTitle != "" {
				titleAttr = fmt.Sprintf(" title=%q", sp.LinkTitle)
			}
			fmt.Fprintf(&b, "<img src=%q alt=%q%s />", sanitizeHTMLURL(sp.LinkURL), sp.Text, titleAttr)
			continue
		}
		if sp.Code {
			fmt.Fprintf(&b, "<code>%s</code>", html.EscapeString(sp.Text))
			continue
		}
		inner := html.EscapeString(sp.Text)
		if sp.Bold {
			inner = "<strong>" + inner + "</strong>"
		}
		if sp.Italic {
			inner = "<em>" + inner + "</em>"
		}
		if sp.Strike {
			inner = "<del>" + inner + "</del>"
		}
		if sp.LinkURL != "" {
			titleAttr := ""
			if sp.LinkTitle != "" {
				titleAttr = fmt.Sprintf(" title=%q", sp.LinkTitle)
			}
			inner = fmt.Sprintf("<a href=%q%s>%s</a>", sanitizeHTMLURL(sp.LinkURL), titleAttr, inner)
		}
		b.WriteString(inner)
	}
	return b.String()
}

func sanitizeHTMLURL(raw string) string {
	trimmed := strings.TrimSpace(raw)
	low := strings.ToLower(trimmed)
	if strings.HasPrefix(low, "javascript:") || strings.HasPrefix(low, "vbscript:") || strings.HasPrefix(low, "data:text/html") {
		return "#"
	}
	return trimmed
}
