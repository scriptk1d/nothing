// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package inspector provides atomic, zero-sibling-dependency developer inspection
// widgets for MyGo applications: Unified & Side-by-Side DiffViewer (pure-Go LCS),
// interactive collapsible JSONTree explorer, and categorized PropertyGrid.
package inspector

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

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

	// Guard DP size for large inputs by anchoring common prefix/suffix first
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

// DiffOptions configures a DiffViewer widget.
type DiffOptions struct {
	Title     string
	SplitView bool
	MaxHeight float32
}

// DiffViewer renders a GitHub/VS Code-style diff viewer with a live Unified / Split
// toggle button, +added / -deleted stats pills, and color-coded gutters.
func DiffViewer(oldText, newText string, opts DiffOptions) ui.Element {
	splitSig := ui.NewSignal(opts.SplitView)
	lines := ComputeLineDiff(oldText, newText)
	added, deleted := DiffStats(lines)
	maxH := opts.MaxHeight
	if maxH <= 0 {
		maxH = 230
	}
	title := opts.Title
	if title == "" {
		title = "Configuration Diff"
	}

	return ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(7),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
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
		).Children(func() {
			ui.Row().Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(title).Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
				ui.Text(fmt.Sprintf("+%d", added)).Style(
					s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Bold),
					s.TextColor(s.Hex("#34d399")), s.Background(s.Hex("#34d399").Alpha(0.14)),
					s.Padding(1, 5), s.Radius(3),
				)
				ui.Text(fmt.Sprintf("-%d", deleted)).Style(
					s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Bold),
					s.TextColor(s.Hex("#f87171")), s.Background(s.Hex("#f87171").Alpha(0.14)),
					s.Padding(1, 5), s.Radius(3),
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
							s.Height(20), s.Padding(0, 7), s.Radius(4),
							s.Align(s.Center), s.Background(bg), s.TextColor(fg),
							s.Cursor(s.CursorPointer),
						).
						Children(func() {
							ui.Text(lbl).Style(s.FontSize(10), s.FontWeight(s.Medium))
						})
				}
				ui.Row().Style(s.Gap(2), s.Align(s.Center)).Children(func() {
					modeBtn("Unified", !isSplit, func() { splitSig.Set(false) })
					modeBtn("Split", isSplit, func() { splitSig.Set(true) })
				})
			})
		})

		// Body: Unified or Side-by-Side Split
		ui.Dynamic(func() {
			isSplit := splitSig.Get()
			ui.Column().Style(
				s.Width(s.Fill),
				s.MaxHeight(maxH),
				s.Overflow(s.Scroll),
			).Children(func() {
				if !isSplit {
					for _, item := range lines {
						dl := item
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
							oldNo = fmt.Sprintf("%2d", dl.OldLine)
						}
						if dl.NewLine > 0 {
							newNo = fmt.Sprintf("%2d", dl.NewLine)
						}
						ui.Row().Style(
							s.Width(s.Fill), s.Height(20), s.Padding(0, 8), s.Gap(6),
							s.Align(s.Center), s.Background(bg),
						).Children(func() {
							ui.Text(oldNo).Style(s.Width(18), s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted.Alpha(0.6)), s.Shrink(0))
							ui.Text(newNo).Style(s.Width(18), s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted.Alpha(0.6)), s.Shrink(0))
							ui.Text(prefix).Style(s.Width(10), s.Font("monospace"), s.FontSize(10.5), s.FontWeight(s.Bold), s.TextColor(fg), s.Shrink(0))
							ui.Text(dl.Text).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(fg), s.SingleLine(true))
						})
					}
					return
				}

				// Side-by-side Split mode: pair contiguous Delete and Insert hunks row-for-row
				renderSplitPair := func(l *DiffLine, r *DiffLine) {
					leftTxt, rightTxt := "", ""
					leftNo, rightNo := "", ""
					leftBg, rightBg := s.Color{}, s.Color{}
					leftFg, rightFg := s.Palette.Text, s.Palette.Text
					if l != nil {
						leftNo = fmt.Sprintf("%2d", l.OldLine)
						if l.Op == DiffDelete {
							leftTxt = "- " + l.Text
							leftBg = s.Hex("#f87171").Alpha(0.13)
							leftFg = s.Hex("#f87171")
						} else {
							leftTxt = "  " + l.Text
						}
					}
					if r != nil {
						rightNo = fmt.Sprintf("%2d", r.NewLine)
						if r.Op == DiffInsert {
							rightTxt = "+ " + r.Text
							rightBg = s.Hex("#34d399").Alpha(0.13)
							rightFg = s.Hex("#34d399")
						} else {
							rightTxt = "  " + r.Text
						}
					}
					ui.Row().Style(s.Width(s.Fill), s.Height(20)).Children(func() {
						ui.Row().Style(
							s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Padding(0, 6), s.Gap(6),
							s.Align(s.Center), s.Background(leftBg),
							s.BorderWidth(0, 1, 0, 0), s.BorderColor(s.Palette.Border), s.MinWidth(0),
						).Children(func() {
							ui.Text(leftNo).Style(s.Width(18), s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted.Alpha(0.6)), s.Shrink(0))
							ui.Text(leftTxt).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(leftFg), s.SingleLine(true))
						})
						ui.Row().Style(
							s.Grow(1), s.Basis(0), s.Height(s.Fill), s.Padding(0, 6), s.Gap(6),
							s.Align(s.Center), s.Background(rightBg), s.MinWidth(0),
						).Children(func() {
							ui.Text(rightNo).Style(s.Width(18), s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted.Alpha(0.6)), s.Shrink(0))
							ui.Text(rightTxt).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(rightFg), s.SingleLine(true))
						})
					})
				}

				idx := 0
				for idx < len(lines) {
					if lines[idx].Op == DiffEqual {
						eq := lines[idx]
						renderSplitPair(&eq, &eq)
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
							lp = &dels[k]
						}
						if k < len(ins) {
							rp = &ins[k]
						}
						renderSplitPair(lp, rp)
					}
				}
			})
		})
	})
}

// JSONTreeOptions configures a collapsible JSONTree explorer.
type JSONTreeOptions struct {
	Title     string
	MaxHeight float32
}

// JSONTree parses rawJSON and renders an interactive collapsible JSON tree with
// type-colored keys, strings, numbers, booleans, null, and Expand/Collapse All buttons.
func JSONTree(rawJSON string, opts JSONTreeOptions) ui.Element {
	var parsed any
	parseErr := json.Unmarshal([]byte(rawJSON), &parsed)

	// Collect default expanded paths (root + top-level objects/arrays)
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
			initOpen["$."+k] = true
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

	var renderVal func(path, keyLabel string, val any, depth int, openMap map[string]bool)
	renderVal = func(path, keyLabel string, val any, depth int, openMap map[string]bool) {
		indent := float32(depth) * 14
		switch node := val.(type) {
		case map[string]any:
			keys := make([]string, 0, len(node))
			for k := range node {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			isOpen := openMap[path]
			chev := svgChevronRight
			if isOpen {
				chev = svgChevronDown
			}
			ui.ButtonBase().
				Label("Toggle "+path).
				OnClick(func() { togglePath(path) }).
				Style(
					s.Width(s.Fill), s.Height(21), s.Padding(0, 6, 0, 6+indent), s.Gap(5),
					s.Align(s.Center), s.Justify(s.Start), s.Radius(3),
					s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
				).
				Children(func() {
					ui.Icon(chev).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
					if keyLabel != "" {
						ui.Text(keyLabel+":").Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Hex("#60a5fa")))
					}
					ui.Text(fmt.Sprintf("{%d keys}", len(keys))).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
			if isOpen {
				for _, k := range keys {
					renderVal(path+"."+k, fmt.Sprintf("%q", k), node[k], depth+1, openMap)
				}
			}
		case []any:
			isOpen := openMap[path]
			chev := svgChevronRight
			if isOpen {
				chev = svgChevronDown
			}
			ui.ButtonBase().
				Label("Toggle "+path).
				OnClick(func() { togglePath(path) }).
				Style(
					s.Width(s.Fill), s.Height(21), s.Padding(0, 6, 0, 6+indent), s.Gap(5),
					s.Align(s.Center), s.Justify(s.Start), s.Radius(3),
					s.Hover(s.Background(s.Palette.SurfaceHover)), s.Cursor(s.CursorPointer),
				).
				Children(func() {
					ui.Icon(chev).Style(s.Width(10), s.Height(10), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
					if keyLabel != "" {
						ui.Text(keyLabel+":").Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Hex("#60a5fa")))
					}
					ui.Text(fmt.Sprintf("[%d items]", len(node))).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted))
				})
			if isOpen {
				for idx, elem := range node {
					renderVal(fmt.Sprintf("%s[%d]", path, idx), fmt.Sprintf("[%d]", idx), elem, depth+1, openMap)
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
			ui.Row().Style(
				s.Width(s.Fill), s.Height(20), s.Padding(0, 6, 0, 21+indent), s.Gap(6),
				s.Align(s.Center),
			).Children(func() {
				if keyLabel != "" {
					ui.Text(keyLabel+":").Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(s.Hex("#60a5fa")), s.Shrink(0))
				}
				ui.Text(valTxt).Style(s.Font("monospace"), s.FontSize(10.5), s.TextColor(valCol), s.SingleLine(true))
			})
		}
	}

	return ui.Column().Style(
		s.Width(s.Fill),
		s.Radius(7),
		s.Background(s.Palette.Background),
		s.BorderWidth(1),
		s.BorderColor(s.Palette.Border),
		s.Overflow(s.Clip),
	).Children(func() {
		ui.Row().Style(
			s.Width(s.Fill), s.Height(28), s.Padding(0, 10),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Surface),
			s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
		).Children(func() {
			ui.Text(title).Style(s.Font("monospace"), s.FontSize(11), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text))
			ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
				hdrBtn := func(lbl string, fn func()) {
					ui.ButtonBase().
						Label(lbl).
						OnClick(fn).
						Style(
							s.Height(20), s.Padding(0, 6), s.Radius(4),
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

		ui.Column().Style(
			s.Width(s.Fill), s.MaxHeight(maxH), s.Padding(6), s.Overflow(s.Scroll),
		).Children(func() {
			if parseErr != nil {
				ui.Text("Invalid JSON: "+parseErr.Error()).Style(s.FontSize(11), s.TextColor(s.Palette.Danger))
				return
			}
			ui.Dynamic(func() {
				openMap := openSig.Get()
				renderVal("$", "root", parsed, 0, openMap)
			})
		})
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
		s.Radius(7),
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
