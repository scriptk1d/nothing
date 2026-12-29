// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package ui provides atomic, zero-sibling-dependency reactive signals, memos,
// layout containers, interactive widgets, vector graphics, and headless UI testing
// primitives for nothing applications.
package ui

import (
	"context"
	ext_style "github.com/egoist/mygo/style"
	upui "github.com/egoist/mygo/ui"
	"image"
	"time"
)

// Type aliases.
type AccessChild = upui.AccessChild
type AccessCurrent = upui.AccessCurrent
type AccessInfo = upui.AccessInfo
type AccessRole = upui.AccessRole
type AccessText = upui.AccessText
type AccessTextLine = upui.AccessTextLine
type AccessTextRun = upui.AccessTextRun
type AccordionParts = upui.AccordionParts
type AlertButton = upui.AlertButton
type Animated = upui.Animated
type AnimatedColor = upui.AnimatedColor
type AnimatedPose = upui.AnimatedPose
type Animation = upui.Animation
type Async[T any] = upui.Async[T]
type AsyncSource[T any] = upui.AsyncSource[T]
type AutoComplete = upui.AutoComplete
type AutocompleteOptions = upui.AutocompleteOptions
type AutofillKind = upui.AutofillKind
type BackGesture = upui.BackGesture
type Bitmap = upui.Bitmap
type BoolValue = upui.BoolValue
type CalendarElement = upui.CalendarElement
type Canvas = upui.Canvas
type CapitalizeKind = upui.CapitalizeKind
type CellsStyle = upui.CellsStyle
type CheckState = upui.CheckState
type ChoiceElement = upui.ChoiceElement
type Clipboard = upui.Clipboard
type CollapsibleParts = upui.CollapsibleParts
type ColumnRange = upui.ColumnRange
type ComboboxParts = upui.ComboboxParts
type ConicGradient = upui.ConicGradient
type Content = upui.Content
type ContentTransition = upui.ContentTransition
type Context = upui.Context
type DateRange = upui.DateRange
type Direction = upui.Direction
type DraggableOptions = upui.DraggableOptions
type DraggedData = upui.DraggedData
type Easing = upui.Easing
type EffectBackdrop = upui.EffectBackdrop
type Element = upui.Element
type ElementEffect = upui.ElementEffect
type FieldElement = upui.FieldElement
type FillRule = upui.FillRule
type Fit = upui.Fit
type FloatValue = upui.FloatValue
type FocusOptions = upui.FocusOptions
type Font = upui.Font
type FontFamily = upui.FontFamily
type FontMetrics = upui.FontMetrics
type FontRendering = upui.FontRendering
type ForStoreValue[T any] = upui.ForStoreValue[T]
type Frame = upui.Frame
type FrameLoop = upui.FrameLoop
type Glyph = upui.Glyph
type Gradient = upui.Gradient
type GradientStop = upui.GradientStop
type GridElement[T any, K comparable] = upui.GridElement[T, K]
type HistoryMode = upui.HistoryMode
type ImageElement = upui.ImageElement
type ImageOptions = upui.ImageOptions
type ImageSource = upui.ImageSource
type ImageValue = upui.ImageValue
type InViewOptions = upui.InViewOptions
type InputEvent = upui.InputEvent
type InputKind = upui.InputKind
type Insets = upui.Insets
type Key = upui.Key
type KeyCode = upui.KeyCode
type KeyEvent = upui.KeyEvent
type KeyShortcut = upui.KeyShortcut
type KeyboardKind = upui.KeyboardKind
type Keyframe = upui.Keyframe
type KeyframeOptions = upui.KeyframeOptions
type LineCap = upui.LineCap
type LineJoin = upui.LineJoin
type LinearGradient = upui.LinearGradient
type ListElement[T any, K comparable] = upui.ListElement[T, K]
type ListRow = upui.ListRow
type ListValue[T any] = upui.ListValue[T]
type Mask = upui.Mask
type MaskBox = upui.MaskBox
type MaskComposite = upui.MaskComposite
type Material = upui.Material
type Matrix = upui.Matrix
type Memo[T any] = upui.Memo[T]
type Menu = upui.Menu
type MenuIcon = upui.MenuIcon
type MenuItem = upui.MenuItem
type MenuItemContent = upui.MenuItemContent
type MenuParts = upui.MenuParts
type MenuPresentation = upui.MenuPresentation
type MeterLevels = upui.MeterLevels
type Modifiers = upui.Modifiers
type MotionSetting = upui.MotionSetting
type MultiSelectElement = upui.MultiSelectElement
type NativeGlassSpec = upui.NativeGlassSpec
type NativeWebView = upui.NativeWebView
type NavigationEvent = upui.NavigationEvent
type NavigationKind = upui.NavigationKind
type NumberInputElement = upui.NumberInputElement
type NumberInputOptions = upui.NumberInputOptions
type OneTimeCodeElement = upui.OneTimeCodeElement
type OpacityValue = upui.OpacityValue
type OptionListElement[T comparable] = upui.OptionListElement[T]
type Orientation = upui.Orientation
type OutlineTableElement[T any, K comparable] = upui.OutlineTableElement[T, K]
type PageTransition = upui.PageTransition
type Painter = upui.Painter
type PanicError = upui.PanicError
type Path = upui.Path
type Picked[T any] = upui.Picked[T]
type Pinch = upui.Pinch
type Placement = upui.Placement
type Placer = upui.Placer
type PlatformView = upui.PlatformView
type Point = upui.Point
type PointerAccuracy = upui.PointerAccuracy
type PointerEvent = upui.PointerEvent
type PointerEventKind = upui.PointerEventKind
type PointerType = upui.PointerType
type PopoverMenuButtonOptions = upui.PopoverMenuButtonOptions
type Popup = upui.Popup
type PoseValue = upui.PoseValue
type Preferences = upui.Preferences
type PreviewCardOptions = upui.PreviewCardOptions
type RadialGradient = upui.RadialGradient
type RangeCalendarElement = upui.RangeCalendarElement
type Reader[T any] = upui.Reader[T]
type Recorder = upui.Recorder
type RecorderOptions = upui.RecorderOptions
type Rect = upui.Rect
type Remake = upui.Remake
type RemakeCause = upui.RemakeCause
type Reserved = upui.Reserved
type ReturnKeyKind = upui.ReturnKeyKind
type Route = upui.Route
type Router = upui.Router
type RuneRange = upui.RuneRange
type SVG = upui.SVG
type SVGValue = upui.SVGValue
type ScrollEvent = upui.ScrollEvent
type ScrollIntoViewOptions = upui.ScrollIntoViewOptions
type ScrollPhase = upui.ScrollPhase
type ScrollState = upui.ScrollState
type Scrollbar = upui.Scrollbar
type ScrollbarState = upui.ScrollbarState
type ScrollbarStyle = upui.ScrollbarStyle
type ScrubOptions = upui.ScrubOptions
type SegmentedParts = upui.SegmentedParts
type SelectParts[T comparable] = upui.SelectParts[T]
type SelectedText = upui.SelectedText
type Selector[K comparable] = upui.Selector[K]
type Set[K comparable] = upui.Set[K]
type ShaderInput = upui.ShaderInput
type ShortcutRecorderElement = upui.ShortcutRecorderElement
type Side = upui.Side
type SidebarAction = upui.SidebarAction
type SidebarSectionOptions = upui.SidebarSectionOptions
type Signal[T any] = upui.Signal[T]
type Size = upui.Size
type SliderOptions = upui.SliderOptions
type SortDirection = upui.SortDirection
type SortOrder = upui.SortOrder
type Span = upui.Span
type SpansValue = upui.SpansValue
type SplitButtonParts = upui.SplitButtonParts
type SplitElement = upui.SplitElement
type SplitLimits = upui.SplitLimits
type SpringOptions = upui.SpringOptions
type Stats = upui.Stats
type Store[T any] = upui.Store[T]
type StringValue = upui.StringValue
type Stripes = upui.Stripes
type TableColumn = upui.TableColumn
type TableElement[T any, K comparable] = upui.TableElement[T, K]
type TableLayout = upui.TableLayout
type TabsParts = upui.TabsParts
type TestWebView = upui.TestWebView
type Tester = upui.Tester
type TesterOptions = upui.TesterOptions
type TextAffinity = upui.TextAffinity
type TextAreaElement = upui.TextAreaElement
type TextBuffer = upui.TextBuffer
type TextCaretPosition = upui.TextCaretPosition
type TextClient = upui.TextClient
type TextHighlight = upui.TextHighlight
type TextInputClient = upui.TextInputClient
type TextInputElement = upui.TextInputElement
type TextInputOptions = upui.TextInputOptions
type TextInputRange = upui.TextInputRange
type TextInputSelection = upui.TextInputSelection
type TextInputSelectionSetter = upui.TextInputSelectionSetter
type TextInputState = upui.TextInputState
type TextKey = upui.TextKey
type TextLayout = upui.TextLayout
type TextLines = upui.TextLines
type TextRange = upui.TextRange
type TextShape = upui.TextShape
type TextSnapshot = upui.TextSnapshot
type Theme = upui.Theme
type ThemeKey[T any] = upui.ThemeKey[T]
type ThemeValue = upui.ThemeValue
type Timeline = upui.Timeline
type TimelineOptions = upui.TimelineOptions
type TitleBar = upui.TitleBar
type Toast = upui.Toast
type ToastParts = upui.ToastParts
type TokenFieldElement = upui.TokenFieldElement
type Touch = upui.Touch
type TouchPhase = upui.TouchPhase
type TransformsValue = upui.TransformsValue
type Transition = upui.Transition
type TransitionValue = upui.TransitionValue
type TreeElement[T any, K comparable] = upui.TreeElement[T, K]
type TreeRow = upui.TreeRow
type Tween = upui.Tween
type TweenPlacement = upui.TweenPlacement
type VideoDecoder = upui.VideoDecoder
type VideoEngine = upui.VideoEngine
type VideoFrame = upui.VideoFrame
type VideoPicture = upui.VideoPicture
type VideoPlayer = upui.VideoPlayer
type VideoSeeker = upui.VideoSeeker
type VideoState = upui.VideoState
type YUVFormat = upui.YUVFormat
type YUVImage = upui.YUVImage
type YUVMatrix = upui.YUVMatrix

// Constants.
const (
	Alt                  = upui.Alt
	AutoCompleteBoth     = upui.AutoCompleteBoth
	AutoCompleteInline   = upui.AutoCompleteInline
	AutoCompleteList     = upui.AutoCompleteList
	AutoCompleteNone     = upui.AutoCompleteNone
	AutofillAddress      = upui.AutofillAddress
	AutofillCreditCard   = upui.AutofillCreditCard
	AutofillEmail        = upui.AutofillEmail
	AutofillName         = upui.AutofillName
	AutofillNewPassword  = upui.AutofillNewPassword
	AutofillNone         = upui.AutofillNone
	AutofillOneTimeCode  = upui.AutofillOneTimeCode
	AutofillPassword     = upui.AutofillPassword
	AutofillPhone        = upui.AutofillPhone
	AutofillPostalCode   = upui.AutofillPostalCode
	AutofillUsername     = upui.AutofillUsername
	BT2020               = upui.BT2020
	BT601                = upui.BT601
	BT709                = upui.BT709
	BevelJoin            = upui.BevelJoin
	ButtCap              = upui.ButtCap
	CapitalizeCharacters = upui.CapitalizeCharacters
	CapitalizeDefault    = upui.CapitalizeDefault
	CapitalizeNone       = upui.CapitalizeNone
	CapitalizeSentences  = upui.CapitalizeSentences
	CapitalizeWords      = upui.CapitalizeWords
	CheckMixed           = upui.CheckMixed
	CheckOff             = upui.CheckOff
	CheckOn              = upui.CheckOn
	CodeAltLeft          = upui.CodeAltLeft
	CodeAltRight         = upui.CodeAltRight
	CodeArrowDown        = upui.CodeArrowDown
	CodeArrowLeft        = upui.CodeArrowLeft
	CodeArrowRight       = upui.CodeArrowRight
	CodeArrowUp          = upui.CodeArrowUp
	CodeAudioVolumeDown  = upui.CodeAudioVolumeDown
	CodeAudioVolumeMute  = upui.CodeAudioVolumeMute
	CodeAudioVolumeUp    = upui.CodeAudioVolumeUp
	CodeBackquote        = upui.CodeBackquote
	CodeBackslash        = upui.CodeBackslash
	CodeBackspace        = upui.CodeBackspace
	CodeBracketLeft      = upui.CodeBracketLeft
	CodeBracketRight     = upui.CodeBracketRight
	CodeCapsLock         = upui.CodeCapsLock
	CodeComma            = upui.CodeComma
	CodeContextMenu      = upui.CodeContextMenu
	CodeControlLeft      = upui.CodeControlLeft
	CodeControlRight     = upui.CodeControlRight
	CodeConvert          = upui.CodeConvert
	CodeDelete           = upui.CodeDelete
	CodeDigit0           = upui.CodeDigit0
	CodeDigit1           = upui.CodeDigit1
	CodeDigit2           = upui.CodeDigit2
	CodeDigit3           = upui.CodeDigit3
	CodeDigit4           = upui.CodeDigit4
	CodeDigit5           = upui.CodeDigit5
	CodeDigit6           = upui.CodeDigit6
	CodeDigit7           = upui.CodeDigit7
	CodeDigit8           = upui.CodeDigit8
	CodeDigit9           = upui.CodeDigit9
	CodeEnd              = upui.CodeEnd
	CodeEnter            = upui.CodeEnter
	CodeEqual            = upui.CodeEqual
	CodeEscape           = upui.CodeEscape
	CodeF1               = upui.CodeF1
	CodeF10              = upui.CodeF10
	CodeF11              = upui.CodeF11
	CodeF12              = upui.CodeF12
	CodeF13              = upui.CodeF13
	CodeF14              = upui.CodeF14
	CodeF15              = upui.CodeF15
	CodeF16              = upui.CodeF16
	CodeF17              = upui.CodeF17
	CodeF18              = upui.CodeF18
	CodeF19              = upui.CodeF19
	CodeF2               = upui.CodeF2
	CodeF20              = upui.CodeF20
	CodeF21              = upui.CodeF21
	CodeF22              = upui.CodeF22
	CodeF23              = upui.CodeF23
	CodeF24              = upui.CodeF24
	CodeF3               = upui.CodeF3
	CodeF4               = upui.CodeF4
	CodeF5               = upui.CodeF5
	CodeF6               = upui.CodeF6
	CodeF7               = upui.CodeF7
	CodeF8               = upui.CodeF8
	CodeF9               = upui.CodeF9
	CodeHome             = upui.CodeHome
	CodeInsert           = upui.CodeInsert
	CodeIntlBackslash    = upui.CodeIntlBackslash
	CodeIntlRo           = upui.CodeIntlRo
	CodeIntlYen          = upui.CodeIntlYen
	CodeKanaMode         = upui.CodeKanaMode
	CodeKeyA             = upui.CodeKeyA
	CodeKeyB             = upui.CodeKeyB
	CodeKeyC             = upui.CodeKeyC
	CodeKeyD             = upui.CodeKeyD
	CodeKeyE             = upui.CodeKeyE
	CodeKeyF             = upui.CodeKeyF
	CodeKeyG             = upui.CodeKeyG
	CodeKeyH             = upui.CodeKeyH
	CodeKeyI             = upui.CodeKeyI
	CodeKeyJ             = upui.CodeKeyJ
	CodeKeyK             = upui.CodeKeyK
	CodeKeyL             = upui.CodeKeyL
	CodeKeyM             = upui.CodeKeyM
	CodeKeyN             = upui.CodeKeyN
	CodeKeyO             = upui.CodeKeyO
	CodeKeyP             = upui.CodeKeyP
	CodeKeyQ             = upui.CodeKeyQ
	CodeKeyR             = upui.CodeKeyR
	CodeKeyS             = upui.CodeKeyS
	CodeKeyT             = upui.CodeKeyT
	CodeKeyU             = upui.CodeKeyU
	CodeKeyV             = upui.CodeKeyV
	CodeKeyW             = upui.CodeKeyW
	CodeKeyX             = upui.CodeKeyX
	CodeKeyY             = upui.CodeKeyY
	CodeKeyZ             = upui.CodeKeyZ
	CodeLang1            = upui.CodeLang1
	CodeLang2            = upui.CodeLang2
	CodeLang3            = upui.CodeLang3
	CodeLang4            = upui.CodeLang4
	CodeMinus            = upui.CodeMinus
	CodeNonConvert       = upui.CodeNonConvert
	CodeNumLock          = upui.CodeNumLock
	CodeNumpad0          = upui.CodeNumpad0
	CodeNumpad1          = upui.CodeNumpad1
	CodeNumpad2          = upui.CodeNumpad2
	CodeNumpad3          = upui.CodeNumpad3
	CodeNumpad4          = upui.CodeNumpad4
	CodeNumpad5          = upui.CodeNumpad5
	CodeNumpad6          = upui.CodeNumpad6
	CodeNumpad7          = upui.CodeNumpad7
	CodeNumpad8          = upui.CodeNumpad8
	CodeNumpad9          = upui.CodeNumpad9
	CodeNumpadAdd        = upui.CodeNumpadAdd
	CodeNumpadComma      = upui.CodeNumpadComma
	CodeNumpadDecimal    = upui.CodeNumpadDecimal
	CodeNumpadDivide     = upui.CodeNumpadDivide
	CodeNumpadEnter      = upui.CodeNumpadEnter
	CodeNumpadEqual      = upui.CodeNumpadEqual
	CodeNumpadMultiply   = upui.CodeNumpadMultiply
	CodeNumpadSubtract   = upui.CodeNumpadSubtract
	CodePageDown         = upui.CodePageDown
	CodePageUp           = upui.CodePageUp
	CodePause            = upui.CodePause
	CodePeriod           = upui.CodePeriod
	CodePower            = upui.CodePower
	CodePrintScreen      = upui.CodePrintScreen
	CodeQuote            = upui.CodeQuote
	CodeScrollLock       = upui.CodeScrollLock
	CodeSemicolon        = upui.CodeSemicolon
	CodeShiftLeft        = upui.CodeShiftLeft
	CodeShiftRight       = upui.CodeShiftRight
	CodeSlash            = upui.CodeSlash
	CodeSpace            = upui.CodeSpace
	CodeSuperLeft        = upui.CodeSuperLeft
	CodeSuperRight       = upui.CodeSuperRight
	CodeTab              = upui.CodeTab
	CodeUnknown          = upui.CodeUnknown
	Contain              = upui.Contain
	Cover                = upui.Cover
	Ctrl                 = upui.Ctrl
	CurrentDate          = upui.CurrentDate
	CurrentItem          = upui.CurrentItem
	CurrentLocation      = upui.CurrentLocation
	CurrentNone          = upui.CurrentNone
	CurrentPage          = upui.CurrentPage
	CurrentStep          = upui.CurrentStep
	CurrentTime          = upui.CurrentTime
	EvenOdd              = upui.EvenOdd
	FillBox              = upui.FillBox
	HistoryHash          = upui.HistoryHash
	HistoryMemory        = upui.HistoryMemory
	HistoryPath          = upui.HistoryPath
	Horizontal           = upui.Horizontal
	I420                 = upui.I420
	InputCommand         = upui.InputCommand
	InputCompose         = upui.InputCompose
	InputKeyDown         = upui.InputKeyDown
	InputKeyUp           = upui.InputKeyUp
	InputPointerDown     = upui.InputPointerDown
	InputPointerUp       = upui.InputPointerUp
	InputText            = upui.InputText
	Key0                 = upui.Key0
	Key1                 = upui.Key1
	Key2                 = upui.Key2
	Key3                 = upui.Key3
	Key4                 = upui.Key4
	Key5                 = upui.Key5
	Key6                 = upui.Key6
	Key7                 = upui.Key7
	Key8                 = upui.Key8
	Key9                 = upui.Key9
	KeyA                 = upui.KeyA
	KeyB                 = upui.KeyB
	KeyBack              = upui.KeyBack
	KeyBackquote         = upui.KeyBackquote
	KeyBackslash         = upui.KeyBackslash
	KeyBackspace         = upui.KeyBackspace
	KeyBracketLeft       = upui.KeyBracketLeft
	KeyBracketRight      = upui.KeyBracketRight
	KeyC                 = upui.KeyC
	KeyComma             = upui.KeyComma
	KeyContextMenu       = upui.KeyContextMenu
	KeyD                 = upui.KeyD
	KeyDelete            = upui.KeyDelete
	KeyDown              = upui.KeyDown
	KeyE                 = upui.KeyE
	KeyEnd               = upui.KeyEnd
	KeyEnter             = upui.KeyEnter
	KeyEqual             = upui.KeyEqual
	KeyEscape            = upui.KeyEscape
	KeyF                 = upui.KeyF
	KeyF1                = upui.KeyF1
	KeyF10               = upui.KeyF10
	KeyF11               = upui.KeyF11
	KeyF12               = upui.KeyF12
	KeyF2                = upui.KeyF2
	KeyF3                = upui.KeyF3
	KeyF4                = upui.KeyF4
	KeyF5                = upui.KeyF5
	KeyF6                = upui.KeyF6
	KeyF7                = upui.KeyF7
	KeyF8                = upui.KeyF8
	KeyF9                = upui.KeyF9
	KeyForward           = upui.KeyForward
	KeyG                 = upui.KeyG
	KeyH                 = upui.KeyH
	KeyHome              = upui.KeyHome
	KeyI                 = upui.KeyI
	KeyInsert            = upui.KeyInsert
	KeyJ                 = upui.KeyJ
	KeyK                 = upui.KeyK
	KeyL                 = upui.KeyL
	KeyLeft              = upui.KeyLeft
	KeyM                 = upui.KeyM
	KeyMinus             = upui.KeyMinus
	KeyN                 = upui.KeyN
	KeyO                 = upui.KeyO
	KeyP                 = upui.KeyP
	KeyPageDown          = upui.KeyPageDown
	KeyPageUp            = upui.KeyPageUp
	KeyPeriod            = upui.KeyPeriod
	KeyQ                 = upui.KeyQ
	KeyQuote             = upui.KeyQuote
	KeyR                 = upui.KeyR
	KeyRight             = upui.KeyRight
	KeyS                 = upui.KeyS
	KeySemicolon         = upui.KeySemicolon
	KeySlash             = upui.KeySlash
	KeySpace             = upui.KeySpace
	KeyT                 = upui.KeyT
	KeyTab               = upui.KeyTab
	KeyU                 = upui.KeyU
	KeyUnknown           = upui.KeyUnknown
	KeyUp                = upui.KeyUp
	KeyV                 = upui.KeyV
	KeyW                 = upui.KeyW
	KeyX                 = upui.KeyX
	KeyY                 = upui.KeyY
	KeyZ                 = upui.KeyZ
	KeyboardASCII        = upui.KeyboardASCII
	KeyboardDecimal      = upui.KeyboardDecimal
	KeyboardDefault      = upui.KeyboardDefault
	KeyboardEmail        = upui.KeyboardEmail
	KeyboardNumber       = upui.KeyboardNumber
	KeyboardPhone        = upui.KeyboardPhone
	KeyboardSearch       = upui.KeyboardSearch
	KeyboardURL          = upui.KeyboardURL
	LeftToRight          = upui.LeftToRight
	MaskAdd              = upui.MaskAdd
	MaskBorderBox        = upui.MaskBorderBox
	MaskContentBox       = upui.MaskContentBox
	MaskExclude          = upui.MaskExclude
	MaskIntersect        = upui.MaskIntersect
	MaskPaddingBox       = upui.MaskPaddingBox
	MaskSubtract         = upui.MaskSubtract
	MiterJoin            = upui.MiterJoin
	MotionFull           = upui.MotionFull
	MotionReduced        = upui.MotionReduced
	MotionSystem         = upui.MotionSystem
	NV12                 = upui.NV12
	NaturalSize          = upui.NaturalSize
	NavigateBack         = upui.NavigateBack
	NavigateForward      = upui.NavigateForward
	NavigatePush         = upui.NavigatePush
	NavigateReplace      = upui.NavigateReplace
	NonZero              = upui.NonZero
	PageAuto             = upui.PageAuto
	PageFade             = upui.PageFade
	PageMatch            = upui.PageMatch
	PageNone             = upui.PageNone
	PageSlide            = upui.PageSlide
	PageSlideFade        = upui.PageSlideFade
	PointerCancel        = upui.PointerCancel
	PointerCoarse        = upui.PointerCoarse
	PointerFine          = upui.PointerFine
	PointerMouse         = upui.PointerMouse
	PointerMove          = upui.PointerMove
	PointerNone          = upui.PointerNone
	PointerPen           = upui.PointerPen
	PointerPress         = upui.PointerPress
	PointerRelease       = upui.PointerRelease
	PointerTouch         = upui.PointerTouch
	PopoverMenus         = upui.PopoverMenus
	PopupDialog          = upui.PopupDialog
	PopupGrid            = upui.PopupGrid
	PopupListBox         = upui.PopupListBox
	PopupMenu            = upui.PopupMenu
	PopupNone            = upui.PopupNone
	PopupTree            = upui.PopupTree
	RemakeKey            = upui.RemakeKey
	RemakeMount          = upui.RemakeMount
	RemakeRead           = upui.RemakeRead
	RemakeSameKey        = upui.RemakeSameKey
	RepeatForever        = upui.RepeatForever
	ReturnDefault        = upui.ReturnDefault
	ReturnDone           = upui.ReturnDone
	ReturnGo             = upui.ReturnGo
	ReturnNext           = upui.ReturnNext
	ReturnSearch         = upui.ReturnSearch
	ReturnSend           = upui.ReturnSend
	RightToLeft          = upui.RightToLeft
	RoleAlert            = upui.RoleAlert
	RoleAlertDialog      = upui.RoleAlertDialog
	RoleArticle          = upui.RoleArticle
	RoleBanner           = upui.RoleBanner
	RoleButton           = upui.RoleButton
	RoleCell             = upui.RoleCell
	RoleCheckBox         = upui.RoleCheckBox
	RoleColorWell        = upui.RoleColorWell
	RoleColumnHeader     = upui.RoleColumnHeader
	RoleComboBox         = upui.RoleComboBox
	RoleComplementary    = upui.RoleComplementary
	RoleContentInfo      = upui.RoleContentInfo
	RoleDeletion         = upui.RoleDeletion
	RoleDialog           = upui.RoleDialog
	RoleDisclosure       = upui.RoleDisclosure
	RoleForm             = upui.RoleForm
	RoleGrid             = upui.RoleGrid
	RoleGroup            = upui.RoleGroup
	RoleHeading          = upui.RoleHeading
	RoleImage            = upui.RoleImage
	RoleInsertion        = upui.RoleInsertion
	RoleLink             = upui.RoleLink
	RoleList             = upui.RoleList
	RoleListBox          = upui.RoleListBox
	RoleListItem         = upui.RoleListItem
	RoleLog              = upui.RoleLog
	RoleMain             = upui.RoleMain
	RoleMenu             = upui.RoleMenu
	RoleMenuBar          = upui.RoleMenuBar
	RoleMenuButton       = upui.RoleMenuButton
	RoleMenuItem         = upui.RoleMenuItem
	RoleMenuItemCheckBox = upui.RoleMenuItemCheckBox
	RoleMenuItemRadio    = upui.RoleMenuItemRadio
	RoleMeter            = upui.RoleMeter
	RoleNavigation       = upui.RoleNavigation
	RoleNone             = upui.RoleNone
	RoleOption           = upui.RoleOption
	RolePopUpButton      = upui.RolePopUpButton
	RolePopup            = upui.RolePopup
	RoleProgress         = upui.RoleProgress
	RoleRadio            = upui.RoleRadio
	RoleRadioGroup       = upui.RoleRadioGroup
	RoleRegion           = upui.RoleRegion
	RoleRow              = upui.RoleRow
	RoleRowHeader        = upui.RoleRowHeader
	RoleScroll           = upui.RoleScroll
	RoleSearch           = upui.RoleSearch
	RoleSeparator        = upui.RoleSeparator
	RoleSlider           = upui.RoleSlider
	RoleSplitter         = upui.RoleSplitter
	RoleStatus           = upui.RoleStatus
	RoleStepper          = upui.RoleStepper
	RoleSwitch           = upui.RoleSwitch
	RoleTab              = upui.RoleTab
	RoleTabList          = upui.RoleTabList
	RoleTabPanel         = upui.RoleTabPanel
	RoleTable            = upui.RoleTable
	RoleText             = upui.RoleText
	RoleTextField        = upui.RoleTextField
	RoleTimer            = upui.RoleTimer
	RoleToggleButton     = upui.RoleToggleButton
	RoleToolbar          = upui.RoleToolbar
	RoleTooltip          = upui.RoleTooltip
	RoleTree             = upui.RoleTree
	RoleTreeGrid         = upui.RoleTreeGrid
	RoleTreeItem         = upui.RoleTreeItem
	RoundCap             = upui.RoundCap
	RoundJoin            = upui.RoundJoin
	ScaleDown            = upui.ScaleDown
	ScrollBegan          = upui.ScrollBegan
	ScrollCanceled       = upui.ScrollCanceled
	ScrollEnded          = upui.ScrollEnded
	ScrollMoved          = upui.ScrollMoved
	ScrollNoPhase        = upui.ScrollNoPhase
	Shift                = upui.Shift
	SideBottom           = upui.SideBottom
	SideLeft             = upui.SideLeft
	SideRight            = upui.SideRight
	SideTop              = upui.SideTop
	SortAscending        = upui.SortAscending
	SortDescending       = upui.SortDescending
	SortNone             = upui.SortNone
	SortOther            = upui.SortOther
	SquareCap            = upui.SquareCap
	Super                = upui.Super
	SystemMenus          = upui.SystemMenus
	TextDownstream       = upui.TextDownstream
	TextUpstream         = upui.TextUpstream
	TouchBegan           = upui.TouchBegan
	TouchCanceled        = upui.TouchCanceled
	TouchEnded           = upui.TouchEnded
	TouchMoved           = upui.TouchMoved
	Vertical             = upui.Vertical
	VideoBuffering       = upui.VideoBuffering
	VideoEnded           = upui.VideoEnded
	VideoFailed          = upui.VideoFailed
	VideoLoading         = upui.VideoLoading
	VideoReady           = upui.VideoReady
)

// Variables and singletons.
var (
	Bouncy   = upui.Bouncy
	Cmd      = upui.Cmd
	Identity = upui.Identity
	Smooth   = upui.Smooth
	Snappy   = upui.Snappy
)

// Functions.
func Accordion(fn func()) Element    { return upui.Accordion(fn) }
func AccordionBase() *AccordionParts { return upui.AccordionBase() }
func AccordionItem(title string, open *Signal[bool], fn func()) Element {
	return upui.AccordionItem(title, open, fn)
}
func AfterFrame(fn func())                              { upui.AfterFrame(fn) }
func AfterPrevious(offset time.Duration) TweenPlacement { return upui.AfterPrevious(offset) }
func AlertDialog[T, M StringValue](open *Signal[bool], title T, message M, buttons ...AlertButton) {
	upui.AlertDialog[T, M](open, title, message, buttons...)
}
func Animate(t *Transition) ext_style.Attr { return upui.Animate(t) }
func AnimateColorTo(target func() ext_style.Color, a Animation) *AnimatedColor {
	return upui.AnimateColorTo(target, a)
}
func AnimateTo(target func() float32, a Animation) *Animated     { return upui.AnimateTo(target, a) }
func AtLabel(name string, offset time.Duration) TweenPlacement   { return upui.AtLabel(name, offset) }
func AtTime(t time.Duration) TweenPlacement                      { return upui.AtTime(t) }
func AttachTo(target Element, place Placement, fn func(Element)) { upui.AttachTo(target, place, fn) }
func Autocomplete[V ListValue[string]](value *Signal[string], suggestions V, options ...AutocompleteOptions) *TextInputElement {
	return upui.Autocomplete[V](value, suggestions, options...)
}
func Avatar(name string, image *Bitmap) Element { return upui.Avatar(name, image) }
func BackButton(r *Router) Element              { return upui.BackButton(r) }
func Badge[V StringValue](text V) Element       { return upui.Badge[V](text) }
func BorderGradient(g Gradient) ext_style.Attr  { return upui.BorderGradient(g) }
func Bounce(ease Easing) Easing                 { return upui.Bounce(ease) }
func Box() Element                              { return upui.Box() }
func Breadcrumbs[V ListValue[string]](items V, choose func(int)) Element {
	return upui.Breadcrumbs[V](items, choose)
}
func Button[V StringValue](label V) Element                { return upui.Button[V](label) }
func ButtonBase() Element                                  { return upui.ButtonBase() }
func Calendar(date *Signal[time.Time]) *CalendarElement    { return upui.Calendar(date) }
func Checkbox(checked *Signal[bool], label string) Element { return upui.Checkbox(checked, label) }
func CheckboxBase(checked *Signal[bool]) Element           { return upui.CheckboxBase(checked) }
func CheckboxGroup(label string, fn func()) Element        { return upui.CheckboxGroup(label, fn) }
func CheckboxState(state *Signal[CheckState], label string) Element {
	return upui.CheckboxState(state, label)
}
func CheckboxStateBase(state *Signal[CheckState]) Element { return upui.CheckboxStateBase(state) }
func Collapsible(label string, open *Signal[bool], fn func()) Element {
	return upui.Collapsible(label, open, fn)
}
func CollapsibleBase(open *Signal[bool]) *CollapsibleParts { return upui.CollapsibleBase(open) }
func ColorPicker(color *Signal[ext_style.Color]) Element   { return upui.ColorPicker(color) }
func ColorWell(color *Signal[ext_style.Color]) Element     { return upui.ColorWell(color) }
func Column() Element                                      { return upui.Column() }
func Combobox[V ListValue[string]](selected *Signal[string], options V) *TextInputElement {
	return upui.Combobox[V](selected, options)
}
func ComboboxBase(text *Signal[string]) *ComboboxParts { return upui.ComboboxBase(text) }
func ContextMenuBase(target Element, open *Signal[bool]) *MenuParts {
	return upui.ContextMenuBase(target, open)
}
func CubicBezier(x1, y1, x2, y2 float32) Easing   { return upui.CubicBezier(x1, y1, x2, y2) }
func Current() *Context                           { return upui.Current() }
func DarkTheme() *Theme                           { return upui.DarkTheme() }
func DateInput(date *Signal[time.Time]) Element   { return upui.DateInput(date) }
func DateRangeInput(r *Signal[DateRange]) Element { return upui.DateRangeInput(r) }
func DecimalInput(value *Signal[string], lo, hi, step string) *NumberInputElement {
	return upui.DecimalInput(value, lo, hi, step)
}
func DecodeBitmap(data []byte) (*Bitmap, error) { return upui.DecodeBitmap(data) }
func DecodeBitmapScaled(data []byte, maxSide int) (*Bitmap, error) {
	return upui.DecodeBitmapScaled(data, maxSide)
}
func DecodeImage(data []byte) (ImageSource, error)                 { return upui.DecodeImage(data) }
func Dialog(open *Signal[bool], fn func(Element))                  { upui.Dialog(open, fn) }
func DialogBase(open *Signal[bool], fn func(Element, Element))     { upui.DialogBase(open, fn) }
func DialogFor[T comparable](item *Signal[T], fn func(T, Element)) { upui.DialogFor[T](item, fn) }
func Divider() Element                                             { return upui.Divider() }
func Dynamic(fn func())                                            { upui.Dynamic(fn) }
func DynamicOn[K comparable](key func() K, fn func(K))             { upui.DynamicOn[K](key, fn) }
func DynamicOnFunc[K any](key func() K, fn func(K), equal func(K, K) bool) {
	upui.DynamicOnFunc[K](key, fn, equal)
}
func EaseIn(t float32) float32                             { return upui.EaseIn(t) }
func EaseInOut(t float32) float32                          { return upui.EaseInOut(t) }
func EaseOut(t float32) float32                            { return upui.EaseOut(t) }
func EditableText(value *Signal[string]) Element           { return upui.EditableText(value) }
func Effect(fn func())                                     { upui.Effect(fn) }
func Errored(fallback func(error, func()), content func()) { upui.Errored(fallback, content) }
func Field(label string, fn func()) *FieldElement          { return upui.Field(label, fn) }
func Fieldset(legend string, fn func()) Element            { return upui.Fieldset(legend, fn) }
func FindBar(open *Signal[bool], query *Signal[string], matches func() int, current *Signal[int]) {
	upui.FindBar(open, query, matches, current)
}
func Flush()                     { upui.Flush() }
func FontFamilies() []FontFamily { return upui.FontFamilies() }
func For[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(T)) {
	upui.For[T, K, V](items, key, row)
}
func ForStore[T any, K comparable, V ForStoreValue[T]](items V, key func(T) K, row func(*Store[T])) {
	upui.ForStore[T, K, V](items, key, row)
}
func Form(fn func()) Element                 { return upui.Form(fn) }
func ForwardButton(r *Router) Element        { return upui.ForwardButton(r) }
func GradientFill(g Gradient) ext_style.Attr { return upui.GradientFill(g) }
func GridView[T any, K comparable, V ListValue[T]](items V, key func(T) K, cell func(T, ListRow)) *GridElement[T, K] {
	return upui.GridView[T, K, V](items, key, cell)
}
func Icon[V SVGValue](v V) Element                 { return upui.Icon[V](v) }
func Image[V ImageValue](src V) *ImageElement      { return upui.Image[V](src) }
func ImageSize(src ImageSource) (float32, float32) { return upui.ImageSize(src) }
func IsPending(fn func()) bool                     { return upui.IsPending(fn) }
func Keyframes(frames []Keyframe, options ...KeyframeOptions) *Animated {
	return upui.Keyframes(frames, options...)
}
func LightTheme() *Theme                              { return upui.LightTheme() }
func Linear(t float32) float32                        { return upui.Linear(t) }
func Link[V StringValue](label V, url string) Element { return upui.Link[V](label, url) }
func List[T any, K comparable, V ListValue[T]](items V, key func(T) K, row func(T, ListRow)) *ListElement[T, K] {
	return upui.List[T, K, V](items, key, row)
}
func LiveOpacity[V OpacityValue](v V) ext_style.Attr     { return upui.LiveOpacity[V](v) }
func LivePose[V PoseValue](v V) ext_style.Attr           { return upui.LivePose[V](v) }
func Loading(fallback func(), content func())            { upui.Loading(fallback, content) }
func Loop(period time.Duration, ease Easing) *Animated   { return upui.Loop(period, ease) }
func MenuBase(open *Signal[bool]) *MenuParts             { return upui.MenuBase(open) }
func MenuButton(label string, build func(*Menu)) Element { return upui.MenuButton(label, build) }
func Meter[V FloatValue](value V, lo, hi float64, levels *MeterLevels) Element {
	return upui.Meter[V](value, lo, hi, levels)
}
func MoveItems[T any](items []T, rows []int, to int) []T { return upui.MoveItems[T](items, rows, to) }
func MultiSelect[V ListValue[string]](selected *Signal[[]string], options V) *MultiSelectElement {
	return upui.MultiSelect[V](selected, options)
}
func MustParsePath(d string) *Path                     { return upui.MustParsePath(d) }
func MustParseSVG(data []byte) *SVG                    { return upui.MustParseSVG(data) }
func NativeView(v PlatformView) Element                { return upui.NativeView(v) }
func Nearest(points ...Point) func(Point) Point        { return upui.Nearest(points...) }
func NewAPNGDecoder(data []byte) (VideoDecoder, error) { return upui.NewAPNGDecoder(data) }
func NewAnimated(v float32, a Animation) *Animated     { return upui.NewAnimated(v, a) }
func NewAnimatedColor(c ext_style.Color, a Animation) *AnimatedColor {
	return upui.NewAnimatedColor(c, a)
}
func NewAsync[K comparable, T any](source func() K, fetch func(context.Context, K) (T, error)) *Async[T] {
	return upui.NewAsync[K, T](source, fetch)
}
func NewAsyncFunc[K, T any](source func() K, fetch func(context.Context, K) (T, error), equal func(K, K) bool) *Async[T] {
	return upui.NewAsyncFunc[K, T](source, fetch, equal)
}
func NewAsyncSource[T any]() (*Async[T], *AsyncSource[T]) { return upui.NewAsyncSource[T]() }
func NewBitmap(img image.Image) *Bitmap                   { return upui.NewBitmap(img) }
func NewCanvas(w, h int) *Canvas                          { return upui.NewCanvas(w, h) }
func NewEngineVideoPlayer(e VideoEngine) *VideoPlayer     { return upui.NewEngineVideoPlayer(e) }
func NewGIFDecoder(data []byte) (VideoDecoder, error)     { return upui.NewGIFDecoder(data) }
func NewMemo[T comparable](fn func() T) *Memo[T]          { return upui.NewMemo[T](fn) }
func NewMemoFunc[T any](fn func() T, equal func(T, T) bool) *Memo[T] {
	return upui.NewMemoFunc[T](fn, equal)
}
func NewRecorder(view func(), o RecorderOptions) *Recorder { return upui.NewRecorder(view, o) }
func NewRouter(path string) *Router                        { return upui.NewRouter(path) }
func NewScrollState() *ScrollState                         { return upui.NewScrollState() }
func NewSelector[K comparable](src Reader[K]) *Selector[K] { return upui.NewSelector[K](src) }
func NewSet[K comparable](keys ...K) *Set[K]               { return upui.NewSet[K](keys...) }
func NewSignal[T comparable](v T) *Signal[T]               { return upui.NewSignal[T](v) }
func NewSignalFunc[T any](v T, equal func(T, T) bool) *Signal[T] {
	return upui.NewSignalFunc[T](v, equal)
}
func NewStore[T any](v T) *Store[T] { return upui.NewStore[T](v) }
func NewTester(view func(), width, height float32) *Tester {
	return upui.NewTester(view, width, height)
}
func NewTesterWith(view func(), width, height float32, o TesterOptions) *Tester {
	return upui.NewTesterWith(view, width, height, o)
}
func NewTextBuffer(s string) *TextBuffer                  { return upui.NewTextBuffer(s) }
func NewThemeKey[T any]() *ThemeKey[T]                    { return upui.NewThemeKey[T]() }
func NewTimeline(o TimelineOptions) *Timeline             { return upui.NewTimeline(o) }
func NewVideoPlayer(d VideoDecoder) (*VideoPlayer, error) { return upui.NewVideoPlayer(d) }
func NumberInput(value *Signal[float64], lo, hi, step float64, options ...NumberInputOptions) *NumberInputElement {
	return upui.NumberInput(value, lo, hi, step, options...)
}
func OnCleanup(fn func())                                        { upui.OnCleanup(fn) }
func OnFrame(fn func(Frame) bool) *FrameLoop                     { return upui.OnFrame(fn) }
func OneTimeCodeInput(value *Signal[string]) *OneTimeCodeElement { return upui.OneTimeCodeInput(value) }
func OutlineTable[T any, K comparable, V ListValue[T]](roots V, key func(T) K, children func(T) []T, columns []TableColumn, cell func(T, int)) *OutlineTableElement[T, K] {
	return upui.OutlineTable[T, K, V](roots, key, children, columns, cell)
}
func Overlay(fn func())                                            { upui.Overlay(fn) }
func ParseKeyShortcut(s string) (KeyShortcut, error)               { return upui.ParseKeyShortcut(s) }
func ParsePath(d string) (*Path, error)                            { return upui.ParsePath(d) }
func ParseSVG(data []byte) (*SVG, error)                           { return upui.ParseSVG(data) }
func Pick[T any](src *Store[[]T], pick func([]T) []int) *Picked[T] { return upui.Pick[T](src, pick) }
func Popover(anchor Element, open *Signal[bool], fn func(Element), place ...Placement) {
	upui.Popover(anchor, open, fn, place...)
}
func PopoverBase(anchor Element, open *Signal[bool], fn func(Element), place ...Placement) {
	upui.PopoverBase(anchor, open, fn, place...)
}
func PopoverMenuButton(label string, build func(*Menu), options ...PopoverMenuButtonOptions) Element {
	return upui.PopoverMenuButton(label, build, options...)
}
func PreviewCard(trigger Element, fn func(Element), options ...PreviewCardOptions) {
	upui.PreviewCard(trigger, fn, options...)
}
func PreviewCardBase(trigger Element, fn func(Element), options ...PreviewCardOptions) {
	upui.PreviewCardBase(trigger, fn, options...)
}
func PrimaryButton[V StringValue](label V) Element     { return upui.PrimaryButton[V](label) }
func PrimarySplitButton(label string) SplitButtonParts { return upui.PrimarySplitButton(label) }
func ProgressBar[V FloatValue](value V) Element        { return upui.ProgressBar[V](value) }
func Project(value, velocity float32) float32          { return upui.Project(value, velocity) }
func Radio[T comparable](selected *Signal[T], value T, label string) Element {
	return upui.Radio[T](selected, value, label)
}
func RadioBase[T comparable](selected *Signal[T], value T) Element {
	return upui.RadioBase[T](selected, value)
}
func RadioGroup(fn func()) Element                             { return upui.RadioGroup(fn) }
func RangeCalendar(r *Signal[DateRange]) *RangeCalendarElement { return upui.RangeCalendar(r) }
func RangeSlider(low, high *Signal[float64], lo, hi, step float64) Element {
	return upui.RangeSlider(low, high, lo, hi, step)
}
func Rating(value *Signal[int], max int) Element { return upui.Rating(value, max) }
func Reconcile[E any, K comparable](dst *[]E, src []E, key func(E) K) {
	upui.Reconcile[E, K](dst, src, key)
}
func ReconcileByIndex[E any](dst *[]E, src []E)     { upui.ReconcileByIndex[E](dst, src) }
func Refresh[T any](a *Async[T])                    { upui.Refresh[T](a) }
func RefreshCoalesced[T any](a *Async[T])           { upui.RefreshCoalesced[T](a) }
func RegisterFont(data []byte, family string) error { return upui.RegisterFont(data, family) }
func Render(view func(), width, height int, scale float32) *image.RGBA {
	return upui.Render(view, width, height, scale)
}
func RenderDraw(width, height int, scale float32, draw func(*Painter, Rect)) *image.RGBA {
	return upui.RenderDraw(width, height, scale, draw)
}
func RichText(content func()) Element { return upui.RichText(content) }
func Rotation(degrees float32) Matrix { return upui.Rotation(degrees) }
func Row() Element                    { return upui.Row() }
func Rubberband(value, lo, hi, dimension float32) float32 {
	return upui.Rubberband(value, lo, hi, dimension)
}
func SafeToOpen(url string) bool                          { return upui.SafeToOpen(url) }
func Scaling(x, y float32) Matrix                         { return upui.Scaling(x, y) }
func ScrollView() Element                                 { return upui.ScrollView() }
func SearchField(query *Signal[string]) *TextInputElement { return upui.SearchField(query) }
func Segmented(selected *Signal[int], labels ...string) *ChoiceElement {
	return upui.Segmented(selected, labels...)
}
func SegmentedBase(selected *Signal[int]) *SegmentedParts { return upui.SegmentedBase(selected) }
func Select[V ListValue[string]](selected *Signal[string], options V) Element {
	return upui.Select[V](selected, options)
}
func SelectBase[T comparable](selected *Signal[T]) *SelectParts[T] {
	return upui.SelectBase[T](selected)
}
func SelectBaseMultiple[T comparable](selected *Signal[[]T]) *SelectParts[T] {
	return upui.SelectBaseMultiple[T](selected)
}
func SelectBaseOpen[T comparable](selected *Signal[T], open *Signal[bool]) *SelectParts[T] {
	return upui.SelectBaseOpen[T](selected, open)
}
func SelectNamed[V ListValue[string]](selected *Signal[string], options V, name func(string) string) Element {
	return upui.SelectNamed[V](selected, options, name)
}
func Shape(s string, f Font) []Glyph { return upui.Shape(s, f) }
func ShapeRichText(spans []Span, st ext_style.Attr, width float32) *TextLayout {
	return upui.ShapeRichText(spans, st, width)
}
func ShapeRichTextWith(spans []Span, st ext_style.Attr, shape TextShape) *TextLayout {
	return upui.ShapeRichTextWith(spans, st, shape)
}
func ShapeText(s string, attrs ext_style.Attr, width float32) *TextLayout {
	return upui.ShapeText(s, attrs, width)
}
func Shortcut(mods Modifiers, key Key, fn func()) { upui.Shortcut(mods, key, fn) }
func ShortcutRecorder(value *Signal[KeyShortcut]) *ShortcutRecorderElement {
	return upui.ShortcutRecorder(value)
}
func ShortcutText(mods Modifiers, key Key) string { return upui.ShortcutText(mods, key) }
func Show[V BoolValue](cond V, then func(), otherwise ...func()) {
	upui.Show[V](cond, then, otherwise...)
}
func Sidebar(selected *Signal[string], fn func()) Element { return upui.Sidebar(selected, fn) }
func SidebarItem[V StringValue](id string, icon *SVG, label V) Element {
	return upui.SidebarItem[V](id, icon, label)
}
func SidebarSection[V StringValue](title V, open *Signal[bool], fn func()) Element {
	return upui.SidebarSection[V](title, open, fn)
}
func SidebarSectionWith[V StringValue](title V, open *Signal[bool], o SidebarSectionOptions, fn func()) Element {
	return upui.SidebarSectionWith[V](title, open, o, fn)
}
func Skewing(x, y float32) Matrix                           { return upui.Skewing(x, y) }
func Slider(value *Signal[float64], lo, hi float64) Element { return upui.Slider(value, lo, hi) }
func SliderBase[L, H FloatValue](value *Signal[float64], lo L, hi H, options ...SliderOptions) Element {
	return upui.SliderBase[L, H](value, lo, hi, options...)
}
func Spacer() Element                     { return upui.Spacer() }
func Spans[V SpansValue](spans V) Element { return upui.Spans[V](spans) }
func Spinner() Element                    { return upui.Spinner() }
func Split(size *Signal[float32], first, second func()) *SplitElement {
	return upui.Split(size, first, second)
}
func SplitButton(label string) SplitButtonParts { return upui.SplitButton(label) }
func SplitPercent(size *Signal[float32], first, second func()) *SplitElement {
	return upui.SplitPercent(size, first, second)
}
func SplitVertical(size *Signal[float32], first, second func()) *SplitElement {
	return upui.SplitVertical(size, first, second)
}
func SplitVerticalPercent(size *Signal[float32], first, second func()) *SplitElement {
	return upui.SplitVerticalPercent(size, first, second)
}
func Spring(target func() float32, options ...SpringOptions) *Animated {
	return upui.Spring(target, options...)
}
func StepSlider(value *Signal[float64], lo, hi, step float64) Element {
	return upui.StepSlider(value, lo, hi, step)
}
func Stepper(value *Signal[float64], lo, hi, step float64) Element {
	return upui.Stepper(value, lo, hi, step)
}
func Switch(on *Signal[bool], label string) Element { return upui.Switch(on, label) }
func SwitchBase(on *Signal[bool]) Element           { return upui.SwitchBase(on) }
func TabPanels(selected Reader[int], panels ...func()) Element {
	return upui.TabPanels(selected, panels...)
}
func Table[T any, K comparable, V ListValue[T]](items V, key func(T) K, columns []TableColumn, cell func(T, int)) *TableElement[T, K] {
	return upui.Table[T, K, V](items, key, columns, cell)
}
func Tabs(selected *Signal[int], labels ...string) *ChoiceElement {
	return upui.Tabs(selected, labels...)
}
func TabsBase(selected *Signal[int]) *TabsParts { return upui.TabsBase(selected) }
func TakeTurn(t interface {
	Name() string
	Cleanup(func())
}) {
	upui.TakeTurn(t)
}
func Text[V StringValue](v V) Element                       { return upui.Text[V](v) }
func TextArea(value *Signal[string]) *TextAreaElement       { return upui.TextArea(value) }
func TextAreaBase(value *Signal[string]) *TextAreaElement   { return upui.TextAreaBase(value) }
func TextAreaBuffer(buf *TextBuffer) *TextAreaElement       { return upui.TextAreaBuffer(buf) }
func TextAreaBufferBase(buf *TextBuffer) *TextAreaElement   { return upui.TextAreaBufferBase(buf) }
func TextInput(value *Signal[string]) *TextInputElement     { return upui.TextInput(value) }
func TextInputBase(value *Signal[string]) *TextInputElement { return upui.TextInputBase(value) }
func TextInputBuffer(buf *TextBuffer) *TextInputElement     { return upui.TextInputBuffer(buf) }
func TextInputBufferBase(buf *TextBuffer) *TextInputElement { return upui.TextInputBufferBase(buf) }
func TextShadow(x, y, blur float32, c ext_style.Color) ext_style.Attr {
	return upui.TextShadow(x, y, blur, c)
}
func TextStroke(width float32, c ext_style.Color) ext_style.Attr { return upui.TextStroke(width, c) }
func Textf(format string, args ...any) Element                   { return upui.Textf(format, args...) }
func Themed[V ThemeValue](t V) Element                           { return upui.Themed[V](t) }
func TimeInput(tm *Signal[time.Time]) Element                    { return upui.TimeInput(tm) }
func ToastViewport(viewport func(Element))                       { upui.ToastViewport(viewport) }
func ToastViewportBase(viewport func(Element), toast func(ToastParts)) {
	upui.ToastViewportBase(viewport, toast)
}
func Toggle(on *Signal[bool], label string) Element { return upui.Toggle(on, label) }
func ToggleBase(on *Signal[bool]) Element           { return upui.ToggleBase(on) }
func ToggleGroup(fn func()) *ChoiceElement          { return upui.ToggleGroup(fn) }
func TokenField[V ListValue[string]](tokens *Signal[[]string], suggestions V) *TokenFieldElement {
	return upui.TokenField[V](tokens, suggestions)
}
func Toolbar(fn func()) Element         { return upui.Toolbar(fn) }
func ToolbarOverflow(build func(*Menu)) { upui.ToolbarOverflow(build) }
func TooltipBase[V StringValue](anchor Element, text V, fn func(Element)) {
	upui.TooltipBase[V](anchor, text, fn)
}
func Transforms[V TransformsValue](v V) ext_style.Attr { return upui.Transforms[V](v) }
func Translation(x, y float32) Matrix                  { return upui.Translation(x, y) }
func Tree[T any, K comparable, V ListValue[T]](roots V, key func(T) K, children func(T) []T, row func(T, TreeRow)) *TreeElement[T, K] {
	return upui.Tree[T, K, V](roots, key, children, row)
}
func TreeBase[T any, K comparable, V ListValue[T]](roots V, key func(T) K, children func(T) []T, row func(T, TreeRow)) *TreeElement[T, K] {
	return upui.TreeBase[T, K, V](roots, key, children, row)
}
func UTF16ByteOffset(s string, index int) int                { return upui.UTF16ByteOffset(s, index) }
func UTF16Len(s string) int                                  { return upui.UTF16Len(s) }
func Untrack[T any](fn func() T) T                           { return upui.Untrack[T](fn) }
func Video(p *VideoPlayer) *ImageElement                     { return upui.Video(p) }
func View(view func()) *Content                              { return upui.View(view) }
func Watch[T comparable](compute func() T, apply func(T, T)) { upui.Watch[T](compute, apply) }
func WatchFunc[T any](compute func() T, apply func(T, T), equal func(T, T) bool) {
	upui.WatchFunc[T](compute, apply, equal)
}
func WebView(v NativeWebView) Element                  { return upui.WebView(v) }
func WithPrevious(offset time.Duration) TweenPlacement { return upui.WithPrevious(offset) }
func ZStack() Element                                  { return upui.ZStack() }
