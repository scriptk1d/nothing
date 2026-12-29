// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package inspector provides atomic, zero-sibling-dependency developer inspection
// widgets for MyGo applications: virtualized Unified & Side-by-Side DiffViewer (pure-Go LCS),
// virtualized collapsible JSONTree explorer, and categorized PropertyGrid.
package inspector

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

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
	svgChevronDown = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6l4 4 4-4"/></svg>`))
	svgChevronRight = ui.MustParseSVG([]byte(
		`<svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"><path d="M6 4l4 4-4 4"/></svg>`))
)

// DiffOp classifies a line in a computed diff.
type DiffOp uint8

const (
	DiffEqual DiffOp = iota
	DiffDelete
	DiffInsert
)

// DiffLine represents one line in a unified diff between old and new text.
type DiffLine struct {
	Op      DiffOp
	OldLine int // 1-based, 0 if inserted
	NewLine int // 1-based, 0 if deleted
	Text    string
}

// ComputeLineDiff computes a clean line-by-line LCS diff between oldText and newText.
func ComputeLineDiff(oldText, newText string) []DiffLine {
	splitLines := func(txt string) []string {
		if txt == "" {
			return nil
		}
		return strings.Split(strings.TrimRight(txt, "\n"), "\n")
	}
	a := splitLines(oldText)
	b := splitLines(newText)
	m, n := len(a), len(b)

	prefix := 0
	for prefix < m && prefix < n && a[prefix] == b[prefix] {
		prefix++
	}
	suffix := 0
	for m-suffix > prefix && n-suffix > prefix && a[m-1-suffix] == b[n-1-suffix] {
		suffix++
	}

	var out []DiffLine
	for i := 0; i < prefix; i++ {
		out = append(out, DiffLine{Op: DiffEqual, OldLine: i + 1, NewLine: i + 1, Text: a[i]})
	}

	am := a[prefix : m-suffix]
	bn := b[prefix : n-suffix]
	mm, nn := len(am), len(bn)

	if mm*nn > 250000 {
		for i, ln := range am {
			out = append(out, DiffLine{Op: DiffDelete, OldLine: prefix + i + 1, Text: ln})
		}
		for j, ln := range bn {
			out = append(out, DiffLine{Op: DiffInsert, NewLine: prefix + j + 1, Text: ln})
		}
	} else {
		dp := make([][]int, mm+1)
		for i := range dp {
			dp[i] = make([]int, nn+1)
		}
		for i := mm - 1; i >= 0; i-- {
			for j := nn - 1; j >= 0; j-- {
				if am[i] == bn[j] {
					dp[i][j] = dp[i+1][j+1] + 1
				} else {
					dp[i][j] = max(dp[i+1][j], dp[i][j+1])
				}
			}
		}
		i, j := 0, 0
		for i < mm && j < nn {
			if am[i] == bn[j] {
				out = append(out, DiffLine{
					Op:      DiffEqual,
					OldLine: prefix + i + 1,
					NewLine: prefix + j + 1,
					Text:    am[i],
				})
				i++
				j++
			} else if dp[i+1][j] >= dp[i][j+1] {
				out = append(out, DiffLine{Op: DiffDelete, OldLine: prefix + i + 1, Text: am[i]})
				i++
			} else {
				out = append(out, DiffLine{Op: DiffInsert, NewLine: prefix + j + 1, Text: bn[j]})
				j++
			}
		}
		for ; i < mm; i++ {
			out = append(out, DiffLine{Op: DiffDelete, OldLine: prefix + i + 1, Text: am[i]})
		}
		for ; j < nn; j++ {
			out = append(out, DiffLine{Op: DiffInsert, NewLine: prefix + j + 1, Text: bn[j]})
		}
	}

	for k := 0; k < suffix; k++ {
		oi := m - suffix + k
		ni := n - suffix + k
		out = append(out, DiffLine{Op: DiffEqual, OldLine: oi + 1, NewLine: ni + 1, Text: a[oi]})
	}
	return out
}

// DiffStats counts added and deleted lines across a diff slice.
func DiffStats(lines []DiffLine) (added, deleted int) {
	for _, ln := range lines {
		switch ln.Op {
		case DiffInsert:
			added++
		case DiffDelete:
			deleted++
		}
	}
	return added, deleted
}

// DiffOptions configures a virtualized DiffViewer widget.
type DiffOptions struct {
	Title      string
	SplitView  bool
	MaxHeight  float32
	FillHeight bool
}

type indexedDiffLine struct {
	Index int
	Line  DiffLine
}

type splitDiffPair struct {
	Index int
	Left  *DiffLine
	Right *DiffLine
}

func buildSplitDiffPairs(lines []DiffLine) []splitDiffPair {
	var out []splitDiffPair
	idx := 0
	for idx < len(lines) {
		if lines[idx].Op == DiffEqual {
			eq := lines[idx]
			out = append(out, splitDiffPair{Index: len(out), Left: &eq, Right: &eq})
			idx++
			continue
		}
		var dels, ins []DiffLine
		for idx < len(lines) && lines[idx].Op != DiffEqual {
			if lines[idx].Op == DiffDelete {
				dels = append(dels, lines[idx])
			} else {
				ins = append(ins, lines[idx])
			}
			idx++
		}
		pairLen := max(len(dels), len(ins))
		for k := 0; k < pairLen; k++ {
			var lp, rp *DiffLine
			if k < len(dels) {
				cp := dels[k]
				lp = &cp
			}
			if k < len(ins) {
				cp := ins[k]
				rp = &cp
			}
			out = append(out, splitDiffPair{Index: len(out), Left: lp, Right: rp})
		}
	}
	return out
}

// DiffViewer renders a virtualized GitHub/VS Code-style diff viewer backed by ui.List,
// supporting live Unified / Split switching, FillHeight elastic container sizing,
// dynamic gutter widths, +added / -deleted stats pills, and Theme.Radius tokens.
func DiffViewer(oldText, newText string, opts DiffOptions) ui.Element {
	splitSig := ui.NewSignal(opts.SplitView)
	lines := ComputeLineDiff(oldText, newText)
	added, deleted := DiffStats(lines)

	unifiedItems := make([]indexedDiffLine, len(lines))
	maxLineNum := 10
	for i, dl := range lines {
		unifiedItems[i] = indexedDiffLine{Index: i, Line: dl}
		if dl.OldLine > maxLineNum {
			maxLineNum = dl.OldLine
		}
		if dl.NewLine > maxLineNum {
			maxLineNum = dl.NewLine
		}
	}
	splitPairs := buildSplitDiffPairs(lines)
	numW := float32(len(strconv.Itoa(maxLineNum)))*7.2 + 4

	title := opts.Title
	if title == "" {
		title = "Configuration Diff"
	}
	const rowH float32 = 20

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
		// Header bar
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
				ui.Text(title).Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
				ui.Text(fmt.Sprintf("+%d", added)).Style(
					s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Bold),
					s.TextColor(s.Hex("#34d399")), s.Background(s.Hex("#34d399").Alpha(0.14)),
					s.Padding(1, 5), rad(3), s.Shrink(0),
				)
				ui.Text(fmt.Sprintf("-%d", deleted)).Style(
					s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Bold),
					s.TextColor(s.Hex("#f87171")), s.Background(s.Hex("#f87171").Alpha(0.14)),
					s.Padding(1, 5), rad(3), s.Shrink(0),
				)
			})

			ui.Dynamic(func() {
				isSplit := splitSig.Get()
				modeBtn := func(lbl string, active bool, onClick func()) {
					bg := s.Color{}
					fg := s.Palette.TextMuted
					if active {
						bg = s.Palette.Accent.Alpha(0.16)
						fg = s.Palette.Accent
					}
					ui.ButtonBase().
						Label(lbl).
						OnClick(onClick).
						Style(
							s.Height(20), s.Padding(0, 7), rad(4),
							s.Align(s.Center), s.Background(bg), s.TextColor(fg),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Text(lbl).Style(s.FontSize(10), s.FontWeight(s.Medium))
						})
				}
				ui.Row().Style(s.Gap(2), s.Align(s.Center), s.Shrink(0)).Children(func() {
					modeBtn("Unified", !isSplit, func() { splitSig.Set(false) })
					modeBtn("Split", isSplit, func() { splitSig.Set(true) })
				})
			})
		})

		maxH := opts.MaxHeight
		if maxH <= 0 {
			maxH = 230
		}

		// Unified virtualized list
		ui.Show(func() bool { return !splitSig.Get() }, func() {
			listEl := ui.List(unifiedItems, func(it indexedDiffLine) int { return it.Index }, func(it indexedDiffLine, _ ui.ListRow) {
				dl := it.Line
				bg := s.Color{}
				fg := s.Palette.Text
				prefix := " "
				switch dl.Op {
				case DiffInsert:
					bg = s.Hex("#34d399").Alpha(0.13)
					fg = s.Hex("#34d399")
					prefix = "+"
				case DiffDelete:
					bg = s.Hex("#f87171").Alpha(0.13)
					fg = s.Hex("#f87171")
					prefix = "-"
				}
				oldNo, newNo := "", ""
				if dl.OldLine > 0 {
					oldNo = strconv.Itoa(dl.OldLine)
				}
				if dl.NewLine > 0 {
					newNo = strconv.Itoa(dl.NewLine)
				}
				ui.Row().Style(
					s.Width(s.Fill), s.Height(rowH), s.Padding(0, 8), s.Gap(6),
					s.Align(s.Center), s.Background(bg),
				).Children(func() {
					ui.Text(oldNo).Style(s.Width(numW), s.TextAlign(s.End), s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted.Alpha(0.6)), s.Shrink(0))
					ui.Text(newNo).Style(s.Width(numW), s.TextAlign(s.End), s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted.Alpha(0.6)), s.Shrink(0))
					ui.Text(prefix).Style(s.Width(10), s.Font("monospace"), s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(fg), s.Shrink(0))
					ui.Text(dl.Text).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(fg), s.SingleLine(true))
				})
			}).RowHeight(rowH)

			if opts.FillHeight || opts.MaxHeight < 0 {
				listEl.Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0))
			} else {
				bodyH := min(maxH, max(rowH, float32(len(unifiedItems))*rowH))
				listEl.Style(s.Width(s.Fill), s.Height(bodyH))
			}
		})

		// Split side-by-side virtualized list
		ui.Show(splitSig.Get, func() {
			listEl := ui.List(splitPairs, func(p splitDiffPair) int { return p.Index }, func(p splitDiffPair, _ ui.ListRow) {
				l, r := p.Left, p.Right
				leftTxt, rightTxt := "", ""
				leftNo, rightNo := "", ""
				leftBg, rightBg := s.Color{}, s.Color{}
				leftFg, rightFg := s.Palette.Text, s.Palette.Text
				if l != nil {
					leftNo = strconv.Itoa(l.OldLine)
					if l.Op == DiffDelete {
						leftTxt = "- " + l.Text
						leftBg = s.Hex("#f87171").Alpha(0.13)
						leftFg = s.Hex("#f87171")
					} else {
						leftTxt = "  " + l.Text
					}
				}
				if r != nil {
					rightNo = strconv.Itoa(r.NewLine)
					if r.Op == DiffInsert {
						rightTxt = "+ " + r.Text
						rightBg = s.Hex("#34d399").Alpha(0.13)
						rightFg = s.Hex("#34d399")
					} else {
						rightTxt = "  " + r.Text
					}
				}
				ui.Row().Style(s.Width(s.Fill), s.Height(rowH)).Children(func() {
					ui.Row().Style(
						s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Padding(0, 6), s.Gap(6),
						s.Align(s.Center), s.Background(leftBg),
						s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border), s.MinWidth(0),
					).Children(func() {
						ui.Text(leftNo).Style(s.Width(numW), s.TextAlign(s.End), s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted.Alpha(0.6)), s.Shrink(0))
						ui.Text(leftTxt).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(leftFg), s.SingleLine(true))
					})
					ui.Row().Style(
						s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Padding(0, 6), s.Gap(6),
						s.Align(s.Center), s.Background(rightBg), s.MinWidth(0),
					).Children(func() {
						ui.Text(rightNo).Style(s.Width(numW), s.TextAlign(s.End), s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted.Alpha(0.6)), s.Shrink(0))
						ui.Text(rightTxt).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(rightFg), s.SingleLine(true))
					})
				})
			}).RowHeight(rowH)

			if opts.FillHeight || opts.MaxHeight < 0 {
				listEl.Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0))
			} else {
				bodyH := min(maxH, max(rowH, float32(len(splitPairs))*rowH))
				listEl.Style(s.Width(s.Fill), s.Height(bodyH))
			}
		})
	})
}

// JSONTreeOptions configures a virtualized collapsible JSONTree explorer.
type JSONTreeOptions struct {
	Title      string
	MaxHeight  float32
	FillHeight bool
}

type flatJSONNode struct {
	Path        string
	KeyLabel    string
	SummaryText string
	ValueColor  s.Color
	Depth       int
	Branch      bool
	Expanded    bool
}

var jsonKeyEscaper = strings.NewReplacer("~", "~0", ".", "~1", "[", "~2", "]", "~3")

func escapeJSONKey(k string) string {
	return jsonKeyEscaper.Replace(k)
}

func flattenJSONTree(path, keyLabel string, val any, depth int, openMap map[string]bool, out *[]flatJSONNode) {
	switch node := val.(type) {
	case map[string]any:
		keys := make([]string, 0, len(node))
		for k := range node {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		isOpen := openMap[path]
		*out = append(*out, flatJSONNode{
			Path:        path,
			KeyLabel:    keyLabel,
			SummaryText: fmt.Sprintf("{%d keys}", len(keys)),
			ValueColor:  s.Palette.TextMuted,
			Depth:       depth,
			Branch:      true,
			Expanded:    isOpen,
		})
		if isOpen {
			for _, k := range keys {
				flattenJSONTree(path+"."+escapeJSONKey(k), fmt.Sprintf("%q", k), node[k], depth+1, openMap, out)
			}
		}
	case []any:
		isOpen := openMap[path]
		*out = append(*out, flatJSONNode{
			Path:        path,
			KeyLabel:    keyLabel,
			SummaryText: fmt.Sprintf("[%d items]", len(node)),
			ValueColor:  s.Palette.TextMuted,
			Depth:       depth,
			Branch:      true,
			Expanded:    isOpen,
		})
		if isOpen {
			for idx, elem := range node {
				flattenJSONTree(fmt.Sprintf("%s[%d]", path, idx), fmt.Sprintf("[%d]", idx), elem, depth+1, openMap, out)
			}
		}
	default:
		valTxt := "null"
		valCol := s.Palette.TextMuted
		switch prim := val.(type) {
		case string:
			valTxt = fmt.Sprintf("%q", prim)
			valCol = s.Hex("#34d399")
		case float64:
			valTxt = fmt.Sprintf("%v", prim)
			valCol = s.Hex("#fbbf24")
		case bool:
			valTxt = fmt.Sprintf("%v", prim)
			valCol = s.Hex("#c084fc")
		}
		*out = append(*out, flatJSONNode{
			Path:        path,
			KeyLabel:    keyLabel,
			SummaryText: valTxt,
			ValueColor:  valCol,
			Depth:       depth,
			Branch:      false,
		})
	}
}

// JSONTree parses rawJSON and renders an O(visible) virtualized collapsible JSON tree
// backed by ui.List, supporting 50,000+ node documents, FillHeight elastic containers,
// Expand/Collapse All buttons, and Theme.Radius tokens.
func JSONTree(rawJSON string, opts JSONTreeOptions) ui.Element {
	var parsed any
	parseErr := json.Unmarshal([]byte(rawJSON), &parsed)

	allPaths := make(map[string]bool)
	var collectPaths func(path string, v any)
	collectPaths = func(path string, v any) {
		switch node := v.(type) {
		case map[string]any:
			allPaths[path] = true
			for k, child := range node {
				collectPaths(path+"."+k, child)
			}
		case []any:
			allPaths[path] = true
			for idx, child := range node {
				collectPaths(fmt.Sprintf("%s[%d]", path, idx), child)
			}
		}
	}
	if parseErr == nil {
		collectPaths("$", parsed)
	}

	initOpen := map[string]bool{"$": true}
	if obj, ok := parsed.(map[string]any); ok {
		for k := range obj {
			initOpen["$."+escapeJSONKey(k)] = true
		}
	}
	openSig := ui.NewSignalFunc(initOpen, nil)

	maxH := opts.MaxHeight
	if maxH <= 0 {
		maxH = 230
	}
	title := opts.Title
	if title == "" {
		title = "JSON Inspector"
	}

	togglePath := func(path string) {
		cur := openSig.Peek()
		next := make(map[string]bool, len(cur)+1)
		for k, v := range cur {
			if v {
				next[k] = true
			}
		}
		if next[path] {
			delete(next, path)
		} else {
			next[path] = true
		}
		openSig.Set(next)
	}

	flatMemo := ui.NewMemoFunc(func() []flatJSONNode {
		if parseErr != nil {
			return nil
		}
		openMap := openSig.Get()
		var out []flatJSONNode
		flattenJSONTree("$", "root", parsed, 0, openMap, &out)
		return out
	}, nil)

	const rowH float32 = 21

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
		ui.Row().Style(
			s.Width(s.Fill), s.Height(28), s.Padding(0, 10),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
			s.Shrink(0),
		).Children(func() {
			ui.Text(title).Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true))
			ui.Row().Style(s.Gap(4), s.Align(s.Center), s.Shrink(0)).Children(func() {
				hdrBtn := func(lbl string, fn func()) {
					ui.ButtonBase().
						Label(lbl).
						OnClick(fn).
						Style(
							s.Height(20), s.Padding(0, 6), rad(4),
							s.Align(s.Center), s.TextColor(s.Palette.TextMuted),
							s.Hover(s.Background(s.Palette.SurfaceHover), s.TextColor(s.Palette.Text)),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Text(lbl).Style(s.FontSize(10))
						})
				}
				hdrBtn("Expand All", func() {
					cp := make(map[string]bool, len(allPaths))
					for k := range allPaths {
						cp[k] = true
					}
					openSig.Set(cp)
				})
				hdrBtn("Collapse", func() {
					openSig.Set(map[string]bool{"$": true})
				})
			})
		})

		if parseErr != nil {
			ui.Box().Style(s.Width(s.Fill), s.Padding(10)).Children(func() {
				ui.Text("Invalid JSON: "+parseErr.Error()).Style(s.FontSize(11), s.TextColor(s.Palette.Danger))
			})
			return
		}

		listEl := ui.List(flatMemo.Get, func(n flatJSONNode) string { return n.Path }, func(n flatJSONNode, _ ui.ListRow) {
			indent := float32(n.Depth) * 14
			if n.Branch {
				chev := svgChevronRight
				if n.Expanded {
					chev = svgChevronDown
				}
				p := n.Path
				ui.ButtonBase().
					Label("Toggle "+p).
					OnClick(func() { togglePath(p) }).
					Style(
						s.Width(s.Fill), s.Height(rowH), s.Padding(0, 8, 0, 8+indent), s.Gap(5),
						s.Align(s.Center), s.Justify(s.Start), rad(3),
						s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
					).
					Children(func() {
						ui.Icon(chev).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						if n.KeyLabel != "" {
							ui.Text(n.KeyLabel+":").Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Hex("#60a5fa")), s.Shrink(0))
						}
						ui.Text(n.SummaryText).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true))
					})
				return
			}

			ui.Row().Style(
				s.Width(s.Fill), s.Height(rowH), s.Padding(0, 8, 0, 23+indent), s.Gap(6),
				s.Align(s.Center),
			).Children(func() {
				if n.KeyLabel != "" {
					ui.Text(n.KeyLabel+":").Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Hex("#60a5fa")), s.Shrink(0))
				}
				ui.Text(n.SummaryText).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(n.ValueColor), s.SingleLine(true))
			})
		}).RowHeight(rowH)

		if opts.FillHeight || opts.MaxHeight < 0 {
			listEl.Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0), s.Padding(4, 2))
		} else {
			listEl.Style(
				s.Width(s.Fill),
				s.Padding(4, 2),
				s.Dynamic(func() s.Attr {
					cnt := len(flatMemo.Get())
					h := min(maxH, max(rowH+8, float32(cnt)*rowH+8))
					return s.Height(h)
				}),
			)
		}
	})
}

// PropertyRow describes one key-value attribute inside a PropertyGroup.
type PropertyRow struct {
	Key       string
	Value     string
	Monospace bool
	Accent    s.Color
}

// PropertyGroup groups related PropertyRow entries under a collapsible section header.
type PropertyGroup struct {
	ID    string
	Title string
	Rows  []PropertyRow
}

// PropertyGrid renders a compact 2-column collapsible property inspector table.
func PropertyGrid(groups []PropertyGroup) ui.Element {
	initOpen := make(map[string]bool, len(groups))
	for _, g := range groups {
		initOpen[g.ID] = true
	}
	openSig := ui.NewSignalFunc(initOpen, nil)

	return ui.Column().Style(
		s.Width(s.Fill),
		rad(7),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Dynamic(func() {
			openMap := openSig.Get()
			for gIdx, grp := range groups {
				g := grp
				isOpen := openMap[g.ID]
				chev := svgChevronRight
				if isOpen {
					chev = svgChevronDown
				}
				ui.ButtonBase().
					Label(g.Title).
					OnClick(func() {
						cur := openSig.Peek()
						next := make(map[string]bool, len(cur)+1)
						for k, v := range cur {
							if v {
								next[k] = true
							}
						}
						next[g.ID] = !isOpen
						openSig.Set(next)
					}).
					Style(
						s.Width(s.Fill), s.Height(26), s.Padding(0, 10), s.Gap(6),
						s.Align(s.Center), s.Justify(s.Start),
						s.Background(s.Palette.Surface),
						s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
						s.Hover(s.Background(s.Palette.SurfaceHover)),
						s.Cursor(s.CursorPointer),
					).
					Children(func() {
						ui.Icon(chev).Style(s.Width(11), s.Height(11), s.TextColor(s.Palette.TextMuted))
						ui.Text(g.Title).Style(s.FontSize(11), s.FontWeight(s.Bold), s.TextColor(s.Palette.Text))
					})

				if isOpen {
					for rIdx, item := range g.Rows {
						rw := item
						isVeryLast := gIdx == len(groups)-1 && rIdx == len(g.Rows)-1
						botBorder := float32(1)
						if isVeryLast {
							botBorder = 0
						}
						fg := s.Palette.Text
						if rw.Accent != (s.Color{}) {
							fg = rw.Accent
						}
						ui.Row().Style(
							s.Width(s.Fill), s.Height(25), s.Padding(0, 10),
							s.Align(s.Center),
							s.Background(s.Palette.Background),
							s.BorderWidth(0, 0, botBorder, 0), s.BorderColor(s.Palette.Border),
						).Children(func() {
							ui.Text(rw.Key).Style(s.Width(116), s.FontSize(10.5), s.TextColor(s.Palette.TextMuted), s.SingleLine(true), s.Shrink(0))
							valEl := ui.Text(rw.Value).Style(s.FontSize(11), s.TextColor(fg), s.SingleLine(true))
							if rw.Monospace {
								valEl.Style(s.Font("monospace"))
							}
						})
					}
				}
			}
		})
	})
}
