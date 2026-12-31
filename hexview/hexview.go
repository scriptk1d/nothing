// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package hexview provides a zero-coupled virtualized 16-byte/row binary Hex + ASCII
// inspector with glitch-free drag byte-range selection, hex/ASCII pattern search, offset
// jump, horizontal overflow scroll for narrow panes, and a live Little-Endian / Big-Endian
// numeric & UTF-8 data interpreter for MyGo applications.
package hexview

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"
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

// DecodedValues holds multi-width integer, floating-point, binary, and UTF-8 interpretations
// of the bytes starting at a selected offset.
type DecodedValues struct {
	Offset    int
	ByteVal   uint8
	Int8Val   int8
	Binary8   string
	Uint16LE  uint16
	Uint16BE  uint16
	Has16     bool
	Uint32LE  uint32
	Uint32BE  uint32
	Float32LE float32
	Has32     bool
	Uint64LE  uint64
	Uint64BE  uint64
	Float64LE float64
	Has64     bool
	UTF8Rune  string
}

// DecodeAt decodes numeric and UTF-8 representations starting at offset in data.
func DecodeAt(data []byte, offset int) (DecodedValues, bool) {
	if offset < 0 || offset >= len(data) {
		return DecodedValues{}, false
	}
	rem := data[offset:]
	b0 := rem[0]
	out := DecodedValues{
		Offset:  offset,
		ByteVal: b0,
		Int8Val: int8(b0),
		Binary8: fmt.Sprintf("%08b", b0),
	}
	if len(rem) >= 2 {
		out.Has16 = true
		out.Uint16LE = binary.LittleEndian.Uint16(rem[:2])
		out.Uint16BE = binary.BigEndian.Uint16(rem[:2])
	}
	if len(rem) >= 4 {
		out.Has32 = true
		out.Uint32LE = binary.LittleEndian.Uint32(rem[:4])
		out.Uint32BE = binary.BigEndian.Uint32(rem[:4])
		out.Float32LE = math.Float32frombits(out.Uint32LE)
	}
	if len(rem) >= 8 {
		out.Has64 = true
		out.Uint64LE = binary.LittleEndian.Uint64(rem[:8])
		out.Uint64BE = binary.BigEndian.Uint64(rem[:8])
		out.Float64LE = math.Float64frombits(out.Uint64LE)
	}
	r, sz := utf8.DecodeRune(rem)
	if r != utf8.RuneError && sz > 0 && r >= 0x20 {
		out.UTF8Rune = fmt.Sprintf("%q (U+%04X, %dB)", r, r, sz)
	} else if b0 < 0x20 || b0 == 0x7f {
		out.UTF8Rune = fmt.Sprintf("CTRL (0x%02X)", b0)
	} else {
		out.UTF8Rune = fmt.Sprintf("0x%02X", b0)
	}
	return out, true
}

// ParseOffset parses a hex (`0x1A0`, `1a0h`) or decimal (`416`) byte offset string.
func ParseOffset(raw string) (int, bool) {
	tr := strings.TrimSpace(strings.ToLower(raw))
	if tr == "" {
		return 0, false
	}
	if strings.HasPrefix(tr, "0x") {
		v, err := strconv.ParseInt(tr[2:], 16, 64)
		return int(v), err == nil && v >= 0
	}
	if strings.HasSuffix(tr, "h") {
		v, err := strconv.ParseInt(tr[:len(tr)-1], 16, 64)
		return int(v), err == nil && v >= 0
	}
	v, err := strconv.ParseInt(tr, 10, 64)
	if err == nil && v >= 0 {
		return int(v), true
	}
	vHex, errHex := strconv.ParseInt(tr, 16, 64)
	return int(vHex), errHex == nil && vHex >= 0
}

// FindPattern searches data for query (interpreted as space-optional hex bytes when
// hexMode is true, e.g. `"89 50 4E 47"` or `"deadbeef"`, otherwise literal UTF-8 text)
// and returns all matching start byte offsets.
func FindPattern(data []byte, query string, hexMode bool) []int {
	if len(data) == 0 || strings.TrimSpace(query) == "" {
		return nil
	}
	var needle []byte
	if hexMode {
		clean := strings.Map(func(r rune) rune {
			if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F') {
				return r
			}
			return -1
		}, query)
		if len(clean) < 2 || len(clean)%2 != 0 {
			return nil
		}
		decoded, err := hex.DecodeString(clean)
		if err != nil || len(decoded) == 0 {
			return nil
		}
		needle = decoded
	} else {
		needle = []byte(query)
	}
	if len(needle) == 0 || len(needle) > len(data) {
		return nil
	}
	var matches []int
	start := 0
	for start <= len(data)-len(needle) {
		idx := bytes.Index(data[start:], needle)
		if idx < 0 {
			break
		}
		pos := start + idx
		matches = append(matches, pos)
		start = pos + 1
		if len(matches) >= 512 {
			break
		}
	}
	return matches
}

// State holds reactive buffer, cursor/selection range, search query, and scroll row state.
type State struct {
	Data         *ui.Signal[[]byte]
	CursorOffset *ui.Signal[int]
	SelectEnd    *ui.Signal[int]
	OffsetInput  *ui.Signal[string]
	SearchQuery  *ui.Signal[string]
	SearchHex    *ui.Signal[bool]
	Matches      *ui.Signal[[]int]
	MatchIndex   *ui.Signal[int]
	TopRow       *ui.Signal[int]

	scrollSeq   *ui.Signal[uint64]
	visSpanRows int
}

// NewState initializes a HexView State over initial bytes.
func NewState(initial []byte) *State {
	cp := make([]byte, len(initial))
	copy(cp, initial)
	return &State{
		Data:         ui.NewSignalFunc(cp, nil),
		CursorOffset: ui.NewSignal(0),
		SelectEnd:    ui.NewSignal(0),
		OffsetInput:  ui.NewSignal(""),
		SearchQuery:  ui.NewSignal(""),
		SearchHex:    ui.NewSignal(true),
		Matches:      ui.NewSignalFunc([]int(nil), nil),
		MatchIndex:   ui.NewSignal(0),
		TopRow:       ui.NewSignal(0),
		scrollSeq:    ui.NewSignal(uint64(0)),
		visSpanRows:  14,
	}
}

// SetData replaces the inspected byte slice and resets cursor/scroll bounds safely.
func (st *State) SetData(b []byte) {
	if st == nil {
		return
	}
	cp := make([]byte, len(b))
	copy(cp, b)
	st.Data.Set(cp)
	st.CursorOffset.Set(0)
	st.SelectEnd.Set(0)
	st.TopRow.Set(0)
	st.scrollSeq.Set(st.scrollSeq.Peek() + 1)
	st.RunSearch()
}

// JumpToOffset moves CursorOffset and scrolls the virtualized row viewport so offset is visible,
// adapting dynamically to the actual rendered viewport row span rather than a hardcoded constant.
func (st *State) JumpToOffset(offset int) bool {
	if st == nil {
		return false
	}
	n := len(st.Data.Peek())
	if n == 0 {
		return false
	}
	if offset < 0 {
		offset = 0
	} else if offset >= n {
		offset = n - 1
	}
	st.CursorOffset.Set(offset)
	st.SelectEnd.Set(offset)
	row := offset / 16
	span := st.visSpanRows
	if span < 4 {
		span = 14
	}
	curTop := st.TopRow.Peek()
	if row < curTop || row >= curTop+span {
		st.TopRow.Set(max(0, row-min(3, span/3)))
	}
	if st.scrollSeq != nil {
		st.scrollSeq.Set(st.scrollSeq.Peek() + 1)
	}
	return true
}

// RunSearch recomputes Matches for SearchQuery and jumps to the first hit if found.
func (st *State) RunSearch() int {
	if st == nil {
		return 0
	}
	hits := FindPattern(st.Data.Peek(), st.SearchQuery.Peek(), st.SearchHex.Peek())
	st.Matches.Set(hits)
	st.MatchIndex.Set(0)
	if len(hits) > 0 {
		st.JumpToOffset(hits[0])
	}
	return len(hits)
}

// NextMatch advances to the next (delta=+1) or previous (delta=-1) search match.
func (st *State) NextMatch(delta int) bool {
	if st == nil {
		return false
	}
	hits := st.Matches.Peek()
	if len(hits) == 0 {
		return false
	}
	idx := (st.MatchIndex.Peek() + delta) % len(hits)
	if idx < 0 {
		idx += len(hits)
	}
	st.MatchIndex.Set(idx)
	return st.JumpToOffset(hits[idx])
}

// SelectionRange returns ordered `[lo, hi]` selected byte offsets.
func (st *State) SelectionRange() (int, int) {
	a := st.CursorOffset.Peek()
	b := st.SelectEnd.Peek()
	if a <= b {
		return a, b
	}
	return b, a
}

// Options configures visible panels and optional sizing for Render.
type Options struct {
	ShowInspector bool
	// VisibleRows sets an optional fallback page-step size when headless (default 14);
	// the live grid itself always fills its flex container height dynamically via ui.List.
	VisibleRows  int
	Height       float32
	FillHeight   bool
	OnSelectByte func(offset int, val byte)
}

// DefaultOptions returns standard HexView configuration with the endian Data Inspector open.
func DefaultOptions() Options {
	return Options{
		ShowInspector: true,
		VisibleRows:   14,
		FillHeight:    true,
	}
}

func hexToolbarField(sig *ui.Signal[string], placeholder string, width float32, onChange, onSubmit func()) {
	var inp *ui.TextInputElement
	ui.Row().
		OnClick(func() {
			if inp != nil {
				inp.Focus()
			}
		}).
		Style(
			s.Width(width),
			s.Height(24),
			s.Padding(0, 6),
			rad(4),
			s.Align(s.Center),
			s.Background(s.Palette.Background),
			s.BorderWidth(1),
			s.BorderColor(s.Palette.Border),
			s.Hover(s.BorderColor(s.Palette.BorderStrong)),
			s.FocusWithin(s.BorderColor(s.Palette.Accent)),
			s.Cursor(s.CursorText),
		).
		Children(func() {
			inp = ui.TextInputBase(sig).Placeholder(placeholder)
			if onChange != nil {
				inp.OnChange(onChange)
			}
			if onSubmit != nil {
				inp.OnSubmit(onSubmit)
			}
			inp.Style(
				s.Width(s.Fill),
				s.MinWidth(0),
				s.MinHeight(0),
				s.Font("monospace"),
				s.FontSize(10.5),
				s.TextColor(s.Palette.Text),
				s.Overflow(s.Clip),
			)
			inp.FocusRing(false)
		})
}

// Render mounts the dynamically virtualized 16-byte/row Hex + ASCII viewer, search/offset bar,
// horizontal scroll fallback for narrow panes, and Endian Data Inspector.
func Render(st *State, opts Options) ui.Element {
	if st == nil {
		st = NewState(SampleBinaryPayload())
	}
	if st.scrollSeq == nil {
		st.scrollSeq = ui.NewSignal(uint64(0))
	}
	pageRows := opts.VisibleRows
	if pageRows < 4 {
		pageRows = 14
	}
	st.visSpanRows = pageRows

	rootAttrs := []s.Attr{
		s.Width(s.Fill),
		s.MinWidth(0),
		s.MinHeight(0),
		s.Gap(8),
	}
	if opts.Height > 0 && !opts.FillHeight {
		rootAttrs = append(rootAttrs, s.Height(opts.Height))
	} else {
		rootAttrs = append(rootAttrs, s.Height(s.Fill), s.Grow(1))
	}

	return ui.Column().Label("hexview-root").Style(rootAttrs...).Children(func() {
		// Toolbar: Offset Jump + Hex/ASCII Pattern Search + Match Navigator
		ui.Row().Style(
			s.Width(s.Fill), s.MinHeight(36), s.Padding(4, 10), s.Gap(8), rad(6),
			s.Wrap(true),
			s.Align(s.Center), s.Justify(s.SpaceBetween),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
			s.Shrink(0),
		).Children(func() {
			jumpFn := func() {
				if off, ok := ParseOffset(st.OffsetInput.Peek()); ok {
					st.JumpToOffset(off)
				}
			}
			ui.Row().Style(s.Align(s.Center), s.Gap(5)).Children(func() {
				ui.Text("Offset:").Style(s.FontSize(10.5), s.FontWeight(s.Semibold), s.TextColor(s.Palette.TextMuted))
				hexToolbarField(st.OffsetInput, "0x0020", 78, nil, jumpFn)
				hexBtn("Go", "hex-go-offset", true, jumpFn)
			})

			ui.Row().Style(s.Align(s.Center), s.Gap(5), s.Wrap(true)).Children(func() {
				ui.Dynamic(func() {
					isHex := st.SearchHex.Get()
					hexBtn("HEX", "hex-mode-hex", isHex, func() {
						st.SearchHex.Set(true)
						st.RunSearch()
					})
					hexBtn("ASCII", "hex-mode-ascii", !isHex, func() {
						st.SearchHex.Set(false)
						st.RunSearch()
					})
				})
				hexToolbarField(st.SearchQuery, "Find bytes or text...", 144, func() { st.RunSearch() }, func() { st.NextMatch(1) })
				hexBtn("Prev", "hex-match-prev", false, func() { st.NextMatch(-1) })
				hexBtn("Next", "hex-match-next", false, func() { st.NextMatch(1) })
				ui.Dynamic(func() {
					hits := st.Matches.Get()
					idx := st.MatchIndex.Get()
					lbl := "0 hits"
					if len(hits) > 0 {
						lbl = fmt.Sprintf("%d/%d", idx+1, len(hits))
					}
					ui.Text(lbl).Style(s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.Accent))
				})
			})
		})

		renderHexGrid(st, pageRows, opts)
		if opts.ShowInspector {
			renderDataInspector(st)
		}
	})
}

func renderHexGrid(st *State, fallbackPageRows int, opts Options) {
	var selecting bool
	var origCursor, origEnd int
	const rowH float32 = 21
	const minGridW float32 = 548

	hitSetMemo := ui.NewMemoFunc(func() map[int]bool {
		m := make(map[int]bool)
		for _, hPos := range st.Matches.Get() {
			m[hPos] = true
		}
		return m
	}, nil)

	rowIndicesMemo := ui.NewMemoFunc(func() []int {
		n := len(st.Data.Get())
		total := (n + 15) / 16
		out := make([]int, total)
		for i := range out {
			out[i] = i
		}
		return out
	}, nil)

	var listEl *ui.ListElement[int, int]

	syncVisibleSpan := func() int {
		if listEl != nil {
			first, last := listEl.Visible()
			if last > first {
				span := last - first
				st.visSpanRows = span
				return span
			}
		}
		return max(4, fallbackPageRows)
	}

	ui.Column().
		Label("hexview-grid").
		OnPointer(func(ev ui.PointerEvent) {
			if ev.Kind == ui.PointerRelease || ev.Kind == ui.PointerCancel {
				selecting = false
			}
		}).
		OnHover(func(in bool) {
			// Preserve drag capture inside grid; container OnPointer handles release even outside cell
			_ = in
		}).
		Style(
			s.Grow(1), s.Width(s.Fill), s.Height(0), s.MinWidth(0), s.MinHeight(0),
			rad(8), s.Overflow(s.Clip),
			s.Background(s.Palette.Surface),
			s.BorderWidth(1), s.BorderColor(s.Palette.Border),
		).
		Children(func() {
			// Horizontal scroll wrapper so narrow panes scroll smoothly instead of clipping the ASCII column
			ui.Column().Style(
				s.Width(s.Fill),
				s.Height(0),
				s.Grow(1),
				s.MinWidth(0),
				s.MinHeight(0),
				s.Overflow(s.ScrollX),
			).Children(func() {
				ui.Column().Style(
					s.Width(s.Fill),
					s.MinWidth(minGridW),
					s.Height(0),
					s.Grow(1),
					s.MinHeight(0),
				).Children(func() {
					// Column ruler: Offset | 00..0F | ASCII
					ui.Row().Style(
						s.Width(s.Fill), s.Height(26), s.Padding(0, 10), s.Gap(8),
						s.Align(s.Center),
						s.Background(s.Palette.Background),
						s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border),
						s.Shrink(0),
					).Children(func() {
						ui.Text("OFFSET").Style(s.Width(64), s.Font("monospace"), s.FontSize(9.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
						ui.Row().Style(s.Gap(2), s.Shrink(0)).Children(func() {
							for col := 0; col < 16; col++ {
								if col == 8 {
									ui.Box().Style(s.Width(5))
								}
								ui.Text(fmt.Sprintf("%02X", col)).Style(
									s.Width(19), s.Font("monospace"), s.FontSize(9.5), s.FontWeight(s.Bold),
									s.TextColor(s.Palette.Accent), s.TextAlign(s.Center),
								)
							}
						})
						ui.Spacer()
						ui.Text("ASCII").Style(s.Width(122), s.Font("monospace"), s.FontSize(9.5), s.FontWeight(s.Bold), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
					})

					ui.Show(func() bool { return len(st.Data.Get()) == 0 }, func() {
						ui.Text("Empty byte buffer (0 bytes).").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted), s.Padding(12))
					})

					ui.Show(func() bool { return len(st.Data.Get()) > 0 }, func() {
						listEl = ui.List(rowIndicesMemo.Get, func(r int) int { return r }, func(row int, _ ui.ListRow) {
							data := st.Data.Peek()
							rowBase := row * 16

							ui.Row().Style(
								s.Width(s.Fill), s.Height(rowH), s.Padding(0, 10), s.Gap(8), s.Align(s.Center),
							).Children(func() {
								ui.Text(fmt.Sprintf("%08X", rowBase)).Style(
									s.Width(64), s.Font("monospace"), s.FontSize(10),
									s.TextColor(s.Palette.TextMuted), s.Shrink(0),
								)

								// 16 Hex byte cells — stably mounted! Selection highlights update via s.Dynamic without remounting!
								ui.Row().Style(s.Gap(2), s.Shrink(0), s.Align(s.Center)).Children(func() {
									for col := 0; col < 16; col++ {
										if col == 8 {
											ui.Box().Style(s.Width(5))
										}
										byteIdx := rowBase + col
										if byteIdx >= len(data) {
											ui.Box().Style(s.Width(19), s.Height(18))
											continue
										}
										bVal := data[byteIdx]

										ui.Box().
											Label(fmt.Sprintf("hex-byte:%d", byteIdx)).
											OnPointer(func(ev ui.PointerEvent) {
												switch ev.Kind {
												case ui.PointerPress:
													if ev.Button == 0 {
														origCursor = st.CursorOffset.Peek()
														origEnd = st.SelectEnd.Peek()
														selecting = true
														st.CursorOffset.Set(byteIdx)
														st.SelectEnd.Set(byteIdx)
														if opts.OnSelectByte != nil {
															opts.OnSelectByte(byteIdx, bVal)
														}
													}
												case ui.PointerMove:
													if selecting {
														curData := st.Data.Peek()
														if len(curData) > 0 {
															pressRow := byteIdx / 16
															pressCol := byteIdx % 16
															pressColX := float32(pressCol) * 21
															if pressCol >= 8 {
																pressColX += 7
															}
															rowRelX := pressColX + ev.X
															bestCol := 0
															bestDist := float32(1e9)
															for c := 0; c < 16; c++ {
																cx := float32(c)*21 + 9.5
																if c >= 8 {
																	cx += 7
																}
																d := rowRelX - cx
																if d < 0 {
																	d = -d
																}
																if d < bestDist {
																	bestDist = d
																	bestCol = c
																}
															}
															dRow := int(math.Floor(float64(1.0+ev.Y) / float64(rowH)))
															targetIdx := (pressRow+dRow)*16 + bestCol
															if targetIdx < 0 {
																targetIdx = 0
															} else if targetIdx >= len(curData) {
																targetIdx = len(curData) - 1
															}
															if st.SelectEnd.Peek() != targetIdx {
																st.SelectEnd.Set(targetIdx)
															}
														}
													}
												case ui.PointerRelease:
													selecting = false
												case ui.PointerCancel:
													if selecting {
														st.CursorOffset.Set(origCursor)
														st.SelectEnd.Set(origEnd)
													}
													selecting = false
												}
											}).
											OnHover(func(in bool) {
												if in && selecting {
													st.SelectEnd.Set(byteIdx)
												}
											}).
											Style(
												s.Width(19), s.Height(18), rad(3),
												s.Align(s.Center), s.Justify(s.Center),
												s.Dynamic(func() s.Attr {
													curOff := st.CursorOffset.Get()
													endOff := st.SelectEnd.Get()
													lo, hi := curOff, endOff
													if lo > hi {
														lo, hi = hi, lo
													}
													hits := hitSetMemo.Get()
													if byteIdx == curOff {
														return s.Background(s.Palette.Accent)
													}
													if byteIdx >= lo && byteIdx <= hi {
														return s.Background(s.Palette.Accent.Alpha(0.24))
													}
													if hits[byteIdx] {
														return s.Background(s.Hex("#fbbf24").Alpha(0.24))
													}
													return s.Background(s.Color{})
												}),
												s.Hover(s.Background(s.Palette.SurfaceHover)),
												s.Cursor(s.CursorPointer),
											).
											Children(func() {
												ui.Text(fmt.Sprintf("%02X", bVal)).Style(
													s.Font("monospace"),
													s.FontSize(10),
													s.Dynamic(func() s.Attr {
														curOff := st.CursorOffset.Get()
														endOff := st.SelectEnd.Get()
														lo, hi := curOff, endOff
														if lo > hi {
															lo, hi = hi, lo
														}
														hits := hitSetMemo.Get()
														if byteIdx == curOff {
															return s.TextColor(s.Palette.AccentText)
														}
														if byteIdx >= lo && byteIdx <= hi {
															return s.TextColor(s.Palette.Text)
														}
														if hits[byteIdx] {
															return s.TextColor(s.Hex("#fbbf24"))
														}
														return s.TextColor(byteClassColor(bVal))
													}),
												)
											})
									}
								})

								ui.Spacer()

								// 16-char ASCII mirror column
								var ascii strings.Builder
								for col := 0; col < 16; col++ {
									idx := rowBase + col
									if idx >= len(data) {
										ascii.WriteByte(' ')
										continue
									}
									b := data[idx]
									if b >= 0x20 && b <= 0x7e {
										ascii.WriteByte(b)
									} else {
										ascii.WriteByte('.')
									}
								}
								ui.Text(ascii.String()).Style(
									s.Width(122), s.Font("monospace"), s.FontSize(10.5),
									s.TextColor(s.Palette.Text), s.SingleLine(true), s.Shrink(0),
								)
							})
						}).
							RowHeight(rowH).
							Style(s.Width(s.Fill), s.Height(0), s.Grow(1), s.MinHeight(0), s.Padding(2, 0))

						ui.Effect(func() {
							top := st.TopRow.Get()
							_ = st.scrollSeq.Get()
							if listEl != nil {
								syncVisibleSpan()
								listEl.ScrollTo(max(0, top), s.Start)
							}
						})
					})
				})
			})

			// Footer status bar
			ui.Row().Style(
				s.Width(s.Fill), s.Height(24), s.Padding(0, 10),
				s.Align(s.Center), s.Justify(s.SpaceBetween),
				s.Background(s.Palette.Background),
				s.BorderWidth(1, 0, 0, 0), s.BorderColor(s.Palette.Border),
				s.Shrink(0),
			).Children(func() {
				ui.Text(func() string {
					data := st.Data.Get()
					c := st.CursorOffset.Get()
					e := st.SelectEnd.Get()
					lo, hi := c, e
					if lo > hi {
						lo, hi = hi, lo
					}
					selLen := 0
					if len(data) > 0 {
						selLen = hi - lo + 1
					}
					return fmt.Sprintf("Buffer: %d bytes · Offset: 0x%04X (%d) · Selected: %d B",
						len(data), c, c, selLen)
				}).Style(
					s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.SingleLine(true),
				)

				ui.Dynamic(func() {
					totalRows := (len(st.Data.Get()) + 15) / 16
					top := st.TopRow.Get()
					curRow := st.CursorOffset.Get() / 16
					ui.Row().Style(s.Gap(4), s.Align(s.Center)).Children(func() {
						hexBtn("PgUp", "hex-pgup", false, func() {
							span := syncVisibleSpan()
							next := max(0, st.TopRow.Peek()-span)
							st.TopRow.Set(next)
							st.scrollSeq.Set(st.scrollSeq.Peek() + 1)
						})
						shownRow := curRow + 1
						if top > curRow {
							shownRow = top + 1
						}
						ui.Text(fmt.Sprintf("Row %d/%d", min(max(1, totalRows), shownRow), max(1, totalRows))).Style(
							s.Font("monospace"), s.FontSize(9.5), s.TextColor(s.Palette.TextMuted),
						)
						hexBtn("PgDn", "hex-pgdn", false, func() {
							span := syncVisibleSpan()
							maxTop := max(0, totalRows-span)
							next := min(maxTop, st.TopRow.Peek()+span)
							st.TopRow.Set(next)
							st.scrollSeq.Set(st.scrollSeq.Peek() + 1)
						})
					})
				})
			})
		})
}

func renderDataInspector(st *State) {
	ui.Column().Style(
		s.Width(s.Fill), s.Shrink(0),
		s.Padding(8, 12), s.Gap(6), rad(8),
		s.Background(s.Palette.Surface),
		s.BorderWidth(1), s.BorderColor(s.Palette.Border),
	).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween)).Children(func() {
			ui.Text("DATA INTERPRETER (LITTLE / BIG ENDIAN & UTF-8)").Style(
				s.FontSize(10), s.FontWeight(s.Bold), s.TextColor(s.Palette.Accent),
			)
			ui.Text(func() string {
				off := st.CursorOffset.Get()
				return fmt.Sprintf("Cursor: 0x%04X (%d)", off, off)
			}).Style(
				s.Font("monospace"), s.FontSize(10), s.TextColor(s.Palette.TextMuted),
			)
		})

		ui.Dynamic(func() {
			data := st.Data.Get()
			off := st.CursorOffset.Get()
			dec, ok := DecodeAt(data, off)
			if !ok {
				ui.Text("Select a byte to decode.").Style(s.FontSize(11), s.TextColor(s.Palette.TextMuted))
				return
			}

			kv := func(k, v string) {
				ui.Row().Style(
					s.Width(s.Fill), s.Justify(s.SpaceBetween), s.Align(s.Center), s.Gap(6),
					s.Padding(2, 0),
					s.BorderWidth(0, 0, 1, 0), s.BorderColor(s.Palette.Border.Alpha(0.45)),
				).Children(func() {
					ui.Text(k).Style(s.FontSize(10), s.TextColor(s.Palette.TextMuted), s.Shrink(0))
					ui.Text(v).Style(s.Font("monospace"), s.FontSize(10), s.FontWeight(s.Semibold), s.TextColor(s.Palette.Text), s.SingleLine(true), s.Overflow(s.Clip))
				})
			}

			ui.Row().Style(s.Width(s.Fill), s.Gap(16), s.Align(s.Start), s.Wrap(true)).Children(func() {
				ui.Column().Style(s.Grow(1), s.Basis(140), s.MinWidth(120), s.Gap(1)).Children(func() {
					kv("uint8 / int8", fmt.Sprintf("%d / %d", dec.ByteVal, dec.Int8Val))
					kv("Binary", dec.Binary8)
					kv("UTF-8 / Char", dec.UTF8Rune)
				})
				ui.Column().Style(s.Grow(1), s.Basis(140), s.MinWidth(120), s.Gap(1)).Children(func() {
					if dec.Has16 {
						kv("uint16 LE", fmt.Sprintf("%d (0x%04X)", dec.Uint16LE, dec.Uint16LE))
						kv("uint16 BE", fmt.Sprintf("%d (0x%04X)", dec.Uint16BE, dec.Uint16BE))
					}
					if dec.Has32 {
						kv("uint32 LE", fmt.Sprintf("%d", dec.Uint32LE))
					}
				})
				ui.Column().Style(s.Grow(1), s.Basis(140), s.MinWidth(120), s.Gap(1)).Children(func() {
					if dec.Has32 {
						kv("uint32 BE", fmt.Sprintf("%d", dec.Uint32BE))
						kv("float32 LE", fmt.Sprintf("%.5g", dec.Float32LE))
					}
					if dec.Has64 {
						kv("uint64 LE", fmt.Sprintf("0x%016X", dec.Uint64LE))
					}
				})
			})
		})
	})
}

func byteClassColor(b byte) s.Color {
	switch {
	case b == 0x00:
		return s.Palette.TextMuted.Alpha(0.55)
	case b >= 0x20 && b <= 0x7e:
		return s.Palette.Text
	case b == '\n' || b == '\r' || b == '\t':
		return s.Hex("#34d399")
	default:
		return s.Hex("#38bdf8")
	}
}

func hexBtn(text, label string, active bool, onClick func()) {
	bg := s.Palette.Background
	bd := s.Palette.Border
	fg := s.Palette.TextMuted
	if active {
		bg = s.Palette.Accent.Alpha(0.16)
		bd = s.Palette.Accent
		fg = s.Palette.Accent
	}
	ui.ButtonBase().
		Label(label).
		OnClick(onClick).
		Style(
			s.Height(22), s.Padding(0, 7), rad(4),
			s.Align(s.Center), s.Justify(s.Center),
			s.Background(bg), s.BorderWidth(1), s.BorderColor(bd),
			s.Hover(s.BorderColor(s.Palette.Accent), s.TextColor(s.Palette.Text)),
			s.Cursor(s.CursorPointer), s.Shrink(0),
		).
		Children(func() {
			ui.Text(text).Style(s.Font("monospace"), s.FontSize(9.5), s.FontWeight(s.Bold), s.TextColor(fg), s.SingleLine(true))
		})
}

// SampleBinaryPayload builds a structured 320-byte binary frame header + JSON/UTF-8
// payload + IEEE-754 float table for demos and unit tests.
func SampleBinaryPayload() []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'N', 'T', 'H', 0x00, 0x04, 0x00, 0x01})
	var hdr [8]byte
	binary.LittleEndian.PutUint32(hdr[0:4], 0x20261228)
	binary.BigEndian.PutUint32(hdr[4:8], 320)
	buf.Write(hdr[:])
	buf.WriteString("NOTHING/0.4 BINARY FRAME INSPECTOR\n")
	buf.WriteString(`{"cluster":"edge-ap-southeast-1","tls":"TLS1.3","ok":true}` + "\n")
	var num [12]byte
	binary.LittleEndian.PutUint32(num[0:4], math.Float32bits(3.1415927))
	binary.LittleEndian.PutUint64(num[4:12], 0x0102030405060708)
	buf.Write(num[:])
	for i := 0; buf.Len() < 320; i++ {
		buf.WriteByte(byte((i * 17) & 0xff))
	}
	return buf.Bytes()
}
