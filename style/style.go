// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package style provides atomic, zero-sibling-dependency layout, typography,
// color, border, shadow, and theme palette styling primitives for nothing applications.
package style

import (
	upstyle "github.com/egoist/mygo/style"
)

// Type aliases.
type Alignment = upstyle.Alignment
type AlignmentValue = upstyle.AlignmentValue
type Anchor = upstyle.Anchor
type Attachment = upstyle.Attachment
type Attr = upstyle.Attr
type AttrValue = upstyle.AttrValue
type Axis = upstyle.Axis
type AxisValue = upstyle.AxisValue
type BoolValue = upstyle.BoolValue
type BoxShadow = upstyle.BoxShadow
type Color = upstyle.Color
type ColorValue = upstyle.ColorValue
type Colors = upstyle.Colors
type Corners = upstyle.Corners
type CornersValue = upstyle.CornersValue
type CursorShape = upstyle.CursorShape
type CursorValue = upstyle.CursorValue
type Edges = upstyle.Edges
type EdgesValue = upstyle.EdgesValue
type Fraction = upstyle.Fraction
type GridFlow = upstyle.GridFlow
type GridFlowValue = upstyle.GridFlowValue
type Inset = upstyle.Inset
type InsetValue = upstyle.InsetValue
type IntValue = upstyle.IntValue
type Length = upstyle.Length
type LengthValue = upstyle.LengthValue
type LineStyle = upstyle.LineStyle
type LineStyleValue = upstyle.LineStyleValue
type NumberValue = upstyle.NumberValue
type OverflowMode = upstyle.OverflowMode
type OverflowValue = upstyle.OverflowValue
type PositionMode = upstyle.PositionMode
type PositionValue = upstyle.PositionValue
type Resolved = upstyle.Resolved
type Rule = upstyle.Rule
type ShadowValue = upstyle.ShadowValue
type Snap = upstyle.Snap
type StringValue = upstyle.StringValue
type TextEdge = upstyle.TextEdge
type TextEdgeValue = upstyle.TextEdgeValue
type TextEdges = upstyle.TextEdges
type TextTrim = upstyle.TextTrim
type TextTrimValue = upstyle.TextTrimValue
type Track = upstyle.Track
type TrackKind = upstyle.TrackKind
type TrackList = upstyle.TrackList
type TrackRepeat = upstyle.TrackRepeat
type TracksValue = upstyle.TracksValue
type Transform = upstyle.Transform
type TransformValue = upstyle.TransformValue
type Weight = upstyle.Weight
type WeightValue = upstyle.WeightValue

// Constants.
const (
	Absolute           = upstyle.Absolute
	AnchorBottom       = upstyle.AnchorBottom
	AnchorBottomEnd    = upstyle.AnchorBottomEnd
	AnchorBottomLeft   = upstyle.AnchorBottomLeft
	AnchorBottomRight  = upstyle.AnchorBottomRight
	AnchorBottomStart  = upstyle.AnchorBottomStart
	AnchorCenter       = upstyle.AnchorCenter
	AnchorEnd          = upstyle.AnchorEnd
	AnchorLeft         = upstyle.AnchorLeft
	AnchorRight        = upstyle.AnchorRight
	AnchorStart        = upstyle.AnchorStart
	AnchorTop          = upstyle.AnchorTop
	AnchorTopEnd       = upstyle.AnchorTopEnd
	AnchorTopLeft      = upstyle.AnchorTopLeft
	AnchorTopRight     = upstyle.AnchorTopRight
	AnchorTopStart     = upstyle.AnchorTopStart
	Auto               = upstyle.Auto
	AutoMargin         = upstyle.AutoMargin
	Baseline           = upstyle.Baseline
	Black              = upstyle.Black
	Bold               = upstyle.Bold
	Center             = upstyle.Center
	Clip               = upstyle.Clip
	ClipX              = upstyle.ClipX
	ClipY              = upstyle.ClipY
	CursorAlias        = upstyle.CursorAlias
	CursorAllScroll    = upstyle.CursorAllScroll
	CursorCell         = upstyle.CursorCell
	CursorContextMenu  = upstyle.CursorContextMenu
	CursorCopy         = upstyle.CursorCopy
	CursorCrosshair    = upstyle.CursorCrosshair
	CursorDefault      = upstyle.CursorDefault
	CursorGrab         = upstyle.CursorGrab
	CursorGrabbing     = upstyle.CursorGrabbing
	CursorHelp         = upstyle.CursorHelp
	CursorMove         = upstyle.CursorMove
	CursorNoDrop       = upstyle.CursorNoDrop
	CursorNone         = upstyle.CursorNone
	CursorNotAllowed   = upstyle.CursorNotAllowed
	CursorPointer      = upstyle.CursorPointer
	CursorProgress     = upstyle.CursorProgress
	CursorResizeColumn = upstyle.CursorResizeColumn
	CursorResizeE      = upstyle.CursorResizeE
	CursorResizeEW     = upstyle.CursorResizeEW
	CursorResizeN      = upstyle.CursorResizeN
	CursorResizeNESW   = upstyle.CursorResizeNESW
	CursorResizeNS     = upstyle.CursorResizeNS
	CursorResizeNWSE   = upstyle.CursorResizeNWSE
	CursorResizeRow    = upstyle.CursorResizeRow
	CursorResizeS      = upstyle.CursorResizeS
	CursorResizeW      = upstyle.CursorResizeW
	CursorText         = upstyle.CursorText
	CursorVerticalText = upstyle.CursorVerticalText
	CursorWait         = upstyle.CursorWait
	CursorZoomIn       = upstyle.CursorZoomIn
	CursorZoomOut      = upstyle.CursorZoomOut
	Dashed             = upstyle.Dashed
	EdgeAlphabetic     = upstyle.EdgeAlphabetic
	EdgeCap            = upstyle.EdgeCap
	EdgeEx             = upstyle.EdgeEx
	EdgeIdeographic    = upstyle.EdgeIdeographic
	EdgeText           = upstyle.EdgeText
	End                = upstyle.End
	Fill               = upstyle.Fill
	Fit                = upstyle.Fit
	FlowColumn         = upstyle.FlowColumn
	FlowColumnDense    = upstyle.FlowColumnDense
	FlowRow            = upstyle.FlowRow
	FlowRowDense       = upstyle.FlowRowDense
	Horizontal         = upstyle.Horizontal
	Light              = upstyle.Light
	MaxContent         = upstyle.MaxContent
	Medium             = upstyle.Medium
	MinContent         = upstyle.MinContent
	Regular            = upstyle.Regular
	Relative           = upstyle.Relative
	RepeatFill         = upstyle.RepeatFill
	RepeatFit          = upstyle.RepeatFit
	RepeatNone         = upstyle.RepeatNone
	Scroll             = upstyle.Scroll
	ScrollBoth         = upstyle.ScrollBoth
	ScrollX            = upstyle.ScrollX
	Semibold           = upstyle.Semibold
	SnapMandatory      = upstyle.SnapMandatory
	SnapPaged          = upstyle.SnapPaged
	SnapProximity      = upstyle.SnapProximity
	Solid              = upstyle.Solid
	SpaceAround        = upstyle.SpaceAround
	SpaceBetween       = upstyle.SpaceBetween
	SpaceEvenly        = upstyle.SpaceEvenly
	Stacked            = upstyle.Stacked
	Start              = upstyle.Start
	Sticky             = upstyle.Sticky
	Stretch            = upstyle.Stretch
	Thin               = upstyle.Thin
	TrackFit           = upstyle.TrackFit
	TrackFixed         = upstyle.TrackFixed
	TrackFr            = upstyle.TrackFr
	TrackPercent       = upstyle.TrackPercent
	TrimBoth           = upstyle.TrimBoth
	TrimEnd            = upstyle.TrimEnd
	TrimNone           = upstyle.TrimNone
	TrimStart          = upstyle.TrimStart
	Unbounded          = upstyle.Unbounded
	Vertical           = upstyle.Vertical
	Visible            = upstyle.Visible
)

// Variables and singletons.
var (
	Palette     = upstyle.Palette
	Transparent = upstyle.Transparent
)

// Functions.
func Align[V AlignmentValue](v V) Attr                    { return upstyle.Align[V](v) }
func AlignContent[V AlignmentValue](v V) Attr             { return upstyle.AlignContent[V](v) }
func AlignSelf[V AlignmentValue](v V) Attr                { return upstyle.AlignSelf[V](v) }
func AspectRatio[V NumberValue](v V) Attr                 { return upstyle.AspectRatio[V](v) }
func Attach(at, self Anchor) Attr                         { return upstyle.Attach(at, self) }
func AutoColumns[V TracksValue](v V) Attr                 { return upstyle.AutoColumns[V](v) }
func AutoFlow[V GridFlowValue](v V) Attr                  { return upstyle.AutoFlow[V](v) }
func AutoRows[V TracksValue](v V) Attr                    { return upstyle.AutoRows[V](v) }
func BackfaceHidden[V BoolValue](v V) Attr                { return upstyle.BackfaceHidden[V](v) }
func Background[V ColorValue](v V) Attr                   { return upstyle.Background[V](v) }
func Balance[V BoolValue](v V) Attr                       { return upstyle.Balance[V](v) }
func BaselineShift[V NumberValue](v V) Attr               { return upstyle.BaselineShift[V](v) }
func Basis[V LengthValue](v V) Attr                       { return upstyle.Basis[V](v) }
func Blur[V NumberValue](v V) Attr                        { return upstyle.Blur[V](v) }
func BorderColor[V ColorValue](v V) Attr                  { return upstyle.BorderColor[V](v) }
func BorderStyle[V LineStyleValue](v V) Attr              { return upstyle.BorderStyle[V](v) }
func BorderWidth[V EdgesValue](v V, more ...float32) Attr { return upstyle.BorderWidth[V](v, more...) }
func Bottom[V LengthValue](v V) Attr                      { return upstyle.Bottom[V](v) }
func BreakAll[V BoolValue](v V) Attr                      { return upstyle.BreakAll[V](v) }
func CaretColor[V ColorValue](v V) Attr                   { return upstyle.CaretColor[V](v) }
func CaretWidth[V NumberValue](v V) Attr                  { return upstyle.CaretWidth[V](v) }
func Checked(attrs ...Attr) Attr                          { return upstyle.Checked(attrs...) }
func ClipInset[V InsetValue](v V) Attr                    { return upstyle.ClipInset[V](v) }
func Collapse[V BoolValue](v V) Attr                      { return upstyle.Collapse[V](v) }
func ColumnSpan[V IntValue](v V) Attr                     { return upstyle.ColumnSpan[V](v) }
func ColumnStart[V IntValue](v V) Attr                    { return upstyle.ColumnStart[V](v) }
func Columns[V TracksValue](v V) Attr                     { return upstyle.Columns[V](v) }
func Cursor[V CursorValue](v V) Attr                      { return upstyle.Cursor[V](v) }
func DecorationColor[V ColorValue](v V) Attr              { return upstyle.DecorationColor[V](v) }
func DecorationThickness[V NumberValue](v V) Attr         { return upstyle.DecorationThickness[V](v) }
func Direction[V AxisValue](v V) Attr                     { return upstyle.Direction[V](v) }
func Disabled(attrs ...Attr) Attr                         { return upstyle.Disabled(attrs...) }
func DottedUnderline[V BoolValue](v V) Attr               { return upstyle.DottedUnderline[V](v) }
func Dynamic[V AttrValue](v V) Attr                       { return upstyle.Dynamic[V](v) }
func Ellipsis[V StringValue](v V) Attr                    { return upstyle.Ellipsis[V](v) }
func Enter(attrs ...Attr) Attr                            { return upstyle.Enter(attrs...) }
func Exit(attrs ...Attr) Attr                             { return upstyle.Exit(attrs...) }
func FitContent() Track                                   { return upstyle.FitContent() }
func Fixed(v float32) Track                               { return upstyle.Fixed(v) }
func FixedLineHeight[V NumberValue](v V) Attr             { return upstyle.FixedLineHeight[V](v) }
func FocusVisible(attrs ...Attr) Attr                     { return upstyle.FocusVisible(attrs...) }
func FocusWithin(attrs ...Attr) Attr                      { return upstyle.FocusWithin(attrs...) }
func Focused(attrs ...Attr) Attr                          { return upstyle.Focused(attrs...) }
func Font[V StringValue](v V) Attr                        { return upstyle.Font[V](v) }
func FontFeatures[V StringValue](v V) Attr                { return upstyle.FontFeatures[V](v) }
func FontSize[V NumberValue](v V) Attr                    { return upstyle.FontSize[V](v) }
func FontWeight[V WeightValue](v V) Attr                  { return upstyle.FontWeight[V](v) }
func Fr(f float32) Track                                  { return upstyle.Fr(f) }
func Frac(v float32) Fraction                             { return upstyle.Frac(v) }
func Gap[V NumberValue](v V) Attr                         { return upstyle.Gap[V](v) }
func GapX[V NumberValue](v V) Attr                        { return upstyle.GapX[V](v) }
func GapY[V NumberValue](v V) Attr                        { return upstyle.GapY[V](v) }
func GroupFocusWithin(attrs ...Attr) Attr                 { return upstyle.GroupFocusWithin(attrs...) }
func GroupHover(attrs ...Attr) Attr                       { return upstyle.GroupHover(attrs...) }
func GroupPressed(attrs ...Attr) Attr                     { return upstyle.GroupPressed(attrs...) }
func Grow[V NumberValue](v V) Attr                        { return upstyle.Grow[V](v) }
func Height[V LengthValue](v V) Attr                      { return upstyle.Height[V](v) }
func Hex(s string) Color                                  { return upstyle.Hex(s) }
func HitSlop[V EdgesValue](v V, more ...float32) Attr     { return upstyle.HitSlop[V](v, more...) }
func HitSlopBottom[V NumberValue](v V) Attr               { return upstyle.HitSlopBottom[V](v) }
func HitSlopEnd[V NumberValue](v V) Attr                  { return upstyle.HitSlopEnd[V](v) }
func HitSlopLeft[V NumberValue](v V) Attr                 { return upstyle.HitSlopLeft[V](v) }
func HitSlopRight[V NumberValue](v V) Attr                { return upstyle.HitSlopRight[V](v) }
func HitSlopStart[V NumberValue](v V) Attr                { return upstyle.HitSlopStart[V](v) }
func HitSlopTop[V NumberValue](v V) Attr                  { return upstyle.HitSlopTop[V](v) }
func HitSlopX[V NumberValue](v V) Attr                    { return upstyle.HitSlopX[V](v) }
func HitSlopY[V NumberValue](v V) Attr                    { return upstyle.HitSlopY[V](v) }
func Hover(attrs ...Attr) Attr                            { return upstyle.Hover(attrs...) }
func InsetEnd[V LengthValue](v V) Attr                    { return upstyle.InsetEnd[V](v) }
func InsetStart[V LengthValue](v V) Attr                  { return upstyle.InsetStart[V](v) }
func Insets[V LengthValue](v V, more ...float32) Attr     { return upstyle.Insets[V](v, more...) }
func Invalid(attrs ...Attr) Attr                          { return upstyle.Invalid(attrs...) }
func Invisible[V BoolValue](v V) Attr                     { return upstyle.Invisible[V](v) }
func IsAutoMargin(v float32) bool                         { return upstyle.IsAutoMargin(v) }
func Italic[V BoolValue](v V) Attr                        { return upstyle.Italic[V](v) }
func Justify[V AlignmentValue](v V) Attr                  { return upstyle.Justify[V](v) }
func JustifyItems[V AlignmentValue](v V) Attr             { return upstyle.JustifyItems[V](v) }
func JustifySelf[V AlignmentValue](v V) Attr              { return upstyle.JustifySelf[V](v) }
func Left[V LengthValue](v V) Attr                        { return upstyle.Left[V](v) }
func LetterSpacing[V NumberValue](v V) Attr               { return upstyle.LetterSpacing[V](v) }
func LightDark(light, dark Color) Color                   { return upstyle.LightDark(light, dark) }
func LineHeight[V NumberValue](v V) Attr                  { return upstyle.LineHeight[V](v) }
func Margin[V EdgesValue](v V, more ...float32) Attr      { return upstyle.Margin[V](v, more...) }
func MarginBottom[V NumberValue](v V) Attr                { return upstyle.MarginBottom[V](v) }
func MarginEnd[V NumberValue](v V) Attr                   { return upstyle.MarginEnd[V](v) }
func MarginLeft[V NumberValue](v V) Attr                  { return upstyle.MarginLeft[V](v) }
func MarginRight[V NumberValue](v V) Attr                 { return upstyle.MarginRight[V](v) }
func MarginStart[V NumberValue](v V) Attr                 { return upstyle.MarginStart[V](v) }
func MarginTop[V NumberValue](v V) Attr                   { return upstyle.MarginTop[V](v) }
func MarginX[V NumberValue](v V) Attr                     { return upstyle.MarginX[V](v) }
func MarginY[V NumberValue](v V) Attr                     { return upstyle.MarginY[V](v) }
func MaxHeight[V LengthValue](v V) Attr                   { return upstyle.MaxHeight[V](v) }
func MaxLines[V IntValue](v V) Attr                       { return upstyle.MaxLines[V](v) }
func MaxWidth[V LengthValue](v V) Attr                    { return upstyle.MaxWidth[V](v) }
func MinHeight[V LengthValue](v V) Attr                   { return upstyle.MinHeight[V](v) }
func MinWidth[V LengthValue](v V) Attr                    { return upstyle.MinWidth[V](v) }
func NoShrink[V BoolValue](v V) Attr                      { return upstyle.NoShrink[V](v) }
func NoWrap[V BoolValue](v V) Attr                        { return upstyle.NoWrap[V](v) }
func Of(attrs ...Attr) Attr                               { return upstyle.Of(attrs...) }
func Offset(v float32) Length                             { return upstyle.Offset(v) }
func Oklch(l, c, h float32) Color                         { return upstyle.Oklch(l, c, h) }
func Opacity[V NumberValue](v V) Attr                     { return upstyle.Opacity[V](v) }
func Order[V IntValue](v V) Attr                          { return upstyle.Order[V](v) }
func Origin(x, y float32) Attr                            { return upstyle.Origin(x, y) }
func Overflow[V OverflowValue](v V) Attr                  { return upstyle.Overflow[V](v) }
func P3(r, g, b float32) Color                            { return upstyle.P3(r, g, b) }
func Pad(v ...float32) Edges                              { return upstyle.Pad(v...) }
func Padding[V EdgesValue](v V, more ...float32) Attr     { return upstyle.Padding[V](v, more...) }
func PaddingBottom[V NumberValue](v V) Attr               { return upstyle.PaddingBottom[V](v) }
func PaddingEnd[V NumberValue](v V) Attr                  { return upstyle.PaddingEnd[V](v) }
func PaddingLeft[V NumberValue](v V) Attr                 { return upstyle.PaddingLeft[V](v) }
func PaddingRight[V NumberValue](v V) Attr                { return upstyle.PaddingRight[V](v) }
func PaddingStart[V NumberValue](v V) Attr                { return upstyle.PaddingStart[V](v) }
func PaddingTop[V NumberValue](v V) Attr                  { return upstyle.PaddingTop[V](v) }
func PaddingX[V NumberValue](v V) Attr                    { return upstyle.PaddingX[V](v) }
func PaddingY[V NumberValue](v V) Attr                    { return upstyle.PaddingY[V](v) }
func ParseHex(s string) (Color, error)                    { return upstyle.ParseHex(s) }
func Percent(p float32) Length                            { return upstyle.Percent(p) }
func PercentTrack(p float32) Track                        { return upstyle.PercentTrack(p) }
func Perspective[V NumberValue](v V) Attr                 { return upstyle.Perspective[V](v) }
func PlaceholderColor[V ColorValue](v V) Attr             { return upstyle.PlaceholderColor[V](v) }
func Pose[V TransformValue](v V) Attr                     { return upstyle.Pose[V](v) }
func Position[V PositionValue](v V) Attr                  { return upstyle.Position[V](v) }
func Pressed(attrs ...Attr) Attr                          { return upstyle.Pressed(attrs...) }
func Pretty[V BoolValue](v V) Attr                        { return upstyle.Pretty[V](v) }
func Px(v float32) Length                                 { return upstyle.Px(v) }
func RGB(r, g, b uint8) Color                             { return upstyle.RGB(r, g, b) }
func RGBA(r, g, b uint8, alpha float32) Color             { return upstyle.RGBA(r, g, b, alpha) }
func Radius[V CornersValue](v V, more ...float32) Attr    { return upstyle.Radius[V](v, more...) }
func Repeat(n int, t Track) TrackList                     { return upstyle.Repeat(n, t) }
func RepeatAutoFill(t Track) TrackList                    { return upstyle.RepeatAutoFill(t) }
func RepeatAutoFit(t Track) TrackList                     { return upstyle.RepeatAutoFit(t) }
func Resolve(attrs ...Attr) Resolved                      { return upstyle.Resolve(attrs...) }
func Reverse[V BoolValue](v V) Attr                       { return upstyle.Reverse[V](v) }
func Right[V LengthValue](v V) Attr                       { return upstyle.Right[V](v) }
func Rotate[V NumberValue](v V) Attr                      { return upstyle.Rotate[V](v) }
func RotateX[V NumberValue](v V) Attr                     { return upstyle.RotateX[V](v) }
func RotateY[V NumberValue](v V) Attr                     { return upstyle.RotateY[V](v) }
func Round(r ...float32) Corners                          { return upstyle.Round(r...) }
func RowSpan[V IntValue](v V) Attr                        { return upstyle.RowSpan[V](v) }
func RowStart[V IntValue](v V) Attr                       { return upstyle.RowStart[V](v) }
func Rows[V TracksValue](v V) Attr                        { return upstyle.Rows[V](v) }
func Scale[V NumberValue](v V) Attr                       { return upstyle.Scale[V](v) }
func ScaleX[V NumberValue](v V) Attr                      { return upstyle.ScaleX[V](v) }
func ScaleY[V NumberValue](v V) Attr                      { return upstyle.ScaleY[V](v) }
func SelectionColor[V ColorValue](v V) Attr               { return upstyle.SelectionColor[V](v) }
func Shadow[V ShadowValue](v V, more ...BoxShadow) Attr   { return upstyle.Shadow[V](v, more...) }
func Shrink[V NumberValue](v V) Attr                      { return upstyle.Shrink[V](v) }
func SingleLine[V BoolValue](v V) Attr                    { return upstyle.SingleLine[V](v) }
func Size[V LengthValue](w V, h ...Length) Attr           { return upstyle.Size[V](w, h...) }
func Skew(x, y float32) Attr                              { return upstyle.Skew(x, y) }
func SnapAlign[V AlignmentValue](v V) Attr                { return upstyle.SnapAlign[V](v) }
func SnapAlignX[V AlignmentValue](v V) Attr               { return upstyle.SnapAlignX[V](v) }
func SnapAlignY[V AlignmentValue](v V) Attr               { return upstyle.SnapAlignY[V](v) }
func Strikethrough[V BoolValue](v V) Attr                 { return upstyle.Strikethrough[V](v) }
func TabSize[V NumberValue](v V) Attr                     { return upstyle.TabSize[V](v) }
func TextAlign[V AlignmentValue](v V) Attr                { return upstyle.TextAlign[V](v) }
func TextBackground[V ColorValue](v V) Attr               { return upstyle.TextBackground[V](v) }
func TextBoxEdge[V TextEdgeValue](over V, under ...TextEdge) Attr {
	return upstyle.TextBoxEdge[V](over, under...)
}
func TextBoxTrim[V TextTrimValue](v V) Attr        { return upstyle.TextBoxTrim[V](v) }
func TextColor[V ColorValue](v V) Attr             { return upstyle.TextColor[V](v) }
func Top[V LengthValue](v V) Attr                  { return upstyle.Top[V](v) }
func Tracks(tracks ...Track) TrackList             { return upstyle.Tracks(tracks...) }
func Translate(x, y float32) Attr                  { return upstyle.Translate(x, y) }
func TranslatePercent(x, y float32) Attr           { return upstyle.TranslatePercent(x, y) }
func TranslateZ[V NumberValue](v V) Attr           { return upstyle.TranslateZ[V](v) }
func Underline[V BoolValue](v V) Attr              { return upstyle.Underline[V](v) }
func UnderlineOffset[V NumberValue](v V) Attr      { return upstyle.UnderlineOffset[V](v) }
func WavyUnderline[V BoolValue](v V) Attr          { return upstyle.WavyUnderline[V](v) }
func When[C BoolValue](cond C, attrs ...Attr) Attr { return upstyle.When[C](cond, attrs...) }
func Width[V LengthValue](v V) Attr                { return upstyle.Width[V](v) }
func Wrap[V BoolValue](v V) Attr                   { return upstyle.Wrap[V](v) }
func WrapReverse[V BoolValue](v V) Attr            { return upstyle.WrapReverse[V](v) }
func X[V NumberValue](v V) Attr                    { return upstyle.X[V](v) }
func Y[V NumberValue](v V) Attr                    { return upstyle.Y[V](v) }
func ZIndex[V IntValue](v V) Attr                  { return upstyle.ZIndex[V](v) }
