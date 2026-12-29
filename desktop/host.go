// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

// Package desktop provides atomic, zero-sibling-dependency desktop application
// lifecycle, native windows, zero-flash floating launcher panels, system tray,
// global shortcuts, clipboard, display geometry, shell integration, and native
// file dialogs for nothing applications.
package desktop

import (
	"context"
	upmygo "github.com/egoist/mygo"
	ext_transfer "github.com/egoist/mygo/transfer"
	uptransfer "github.com/egoist/mygo/transfer"
	"io/fs"
)

// Type aliases.
type AboutPanelOptions = upmygo.AboutPanelOptions
type ActivationPolicy = upmygo.ActivationPolicy
type Application = upmygo.Application
type AuthRequest = upmygo.AuthRequest
type AuthResponse = upmygo.AuthResponse
type Autoplay = upmygo.Autoplay
type Autosave = upmygo.Autosave
type BackgroundThrottling = upmygo.BackgroundThrottling
type BadgeAlignment = upmygo.BadgeAlignment
type BadgeShape = upmygo.BadgeShape
type BarItem = upmygo.BarItem
type BarStyle = upmygo.BarStyle
type BatteryStatus = upmygo.BatteryStatus
type CallInfo = upmygo.CallInfo
type CaptureKind = upmygo.CaptureKind
type CaptureState = upmygo.CaptureState
type CertificateError = upmygo.CertificateError
type Channel[T any] = upmygo.Channel[T]
type ClientCertificate = upmygo.ClientCertificate
type ClientCertificateRequest = upmygo.ClientCertificateRequest
type ClientCertificateResponse = upmygo.ClientCertificateResponse
type ClipboardModule = upmygo.ClipboardModule
type ClipboardOptions = upmygo.ClipboardOptions
type CloseEvent = upmygo.CloseEvent
type ConsoleLevel = upmygo.ConsoleLevel
type ConsoleMessage = upmygo.ConsoleMessage
type Content = upmygo.Content
type ContentRules = upmygo.ContentRules
type ContextMenuEvent = upmygo.ContextMenuEvent
type Cookie = upmygo.Cookie
type CookieFilter = upmygo.CookieFilter
type CookieSameSite = upmygo.CookieSameSite
type CookiesModule = upmygo.CookiesModule
type DMABUFRenderer = upmygo.DMABUFRenderer
type DevTools = upmygo.DevTools
type DialogModule = upmygo.DialogModule
type Display = upmygo.Display
type Dock = upmygo.Dock
type Document[T any] = upmygo.Document[T]
type DocumentService[T any] = upmygo.DocumentService[T]
type DocumentState = upmygo.DocumentState
type DocumentType = upmygo.DocumentType
type Documents[T any] = upmygo.Documents[T]
type DocumentsOptions[T any] = upmygo.DocumentsOptions[T]
type Download = upmygo.Download
type DownloadControl = upmygo.DownloadControl
type DownloadEvent = upmygo.DownloadEvent
type DragOptions = upmygo.DragOptions
type DragResult = upmygo.DragResult
type EvalError = upmygo.EvalError
type Event[T any] = upmygo.Event[T]
type FileChooser = upmygo.FileChooser
type FileDragOptions = upmygo.FileDragOptions
type FileDropEvent = upmygo.FileDropEvent
type FileEvent = upmygo.FileEvent
type FileFilter = upmygo.FileFilter
type FileOp = upmygo.FileOp
type FileWatchOptions = upmygo.FileWatchOptions
type FileWatcher = upmygo.FileWatcher
type FindOptions = upmygo.FindOptions
type FindResult = upmygo.FindResult
type FlyoutOptions = upmygo.FlyoutOptions
type GlobalShortcutModule = upmygo.GlobalShortcutModule
type GlobalShortcutOptions = upmygo.GlobalShortcutOptions
type HapticsModule = upmygo.HapticsModule
type IncomingShare = upmygo.IncomingShare
type InstalledApp = upmygo.InstalledApp
type JumpList = upmygo.JumpList
type JumpListTask = upmygo.JumpListTask
type LaunchOptions = upmygo.LaunchOptions
type LoadError = upmygo.LoadError
type Margins = upmygo.Margins
type MediaCommand = upmygo.MediaCommand
type MediaPlayer = upmygo.MediaPlayer
type MemoryTarget = upmygo.MemoryTarget
type Menu = upmygo.Menu
type MenuIcon = upmygo.MenuIcon
type MenuItem = upmygo.MenuItem
type MenuItemType = upmygo.MenuItemType
type MenuRole = upmygo.MenuRole
type MessageOptions = upmygo.MessageOptions
type MessageResult = upmygo.MessageResult
type MessageType = upmygo.MessageType
type Middleware = upmygo.Middleware
type NativeError = upmygo.NativeError
type NativePlugin = upmygo.NativePlugin
type NavigateEvent = upmygo.NavigateEvent
type NetworkModule = upmygo.NetworkModule
type NetworkStatus = upmygo.NetworkStatus
type Notification = upmygo.Notification
type NotificationAction = upmygo.NotificationAction
type NotificationLevel = upmygo.NotificationLevel
type NotificationOptions = upmygo.NotificationOptions
type NotificationSender = upmygo.NotificationSender
type NowPlayingInfo = upmygo.NowPlayingInfo
type NowPlayingModule = upmygo.NowPlayingModule
type OpenDialogOptions = upmygo.OpenDialogOptions
type Orientation = upmygo.Orientation
type PDFOptions = upmygo.PDFOptions
type Page = upmygo.Page
type PageOptions = upmygo.PageOptions
type PageSize = upmygo.PageSize
type PathName = upmygo.PathName
type Permission = upmygo.Permission
type PermissionRequest = upmygo.PermissionRequest
type Placement = upmygo.Placement
type PlaybackState = upmygo.PlaybackState
type Plugin = upmygo.Plugin
type PluginView = upmygo.PluginView
type Point = upmygo.Point
type PowerModule = upmygo.PowerModule
type Preventable = upmygo.Preventable
type ProgressBar = upmygo.ProgressBar
type ProgressState = upmygo.ProgressState
type QuitEvent = upmygo.QuitEvent
type Rectangle = upmygo.Rectangle
type Region = upmygo.Region
type SVGImage = upmygo.SVGImage
type SaveDialogOptions = upmygo.SaveDialogOptions
type ScreenModule = upmygo.ScreenModule
type SecretOptions = upmygo.SecretOptions
type SecretPresence = upmygo.SecretPresence
type SecretsModule = upmygo.SecretsModule
type Session = upmygo.Session
type SessionOptions = upmygo.SessionOptions
type SessionProxyConfig = upmygo.SessionProxyConfig
type ShareOptions = upmygo.ShareOptions
type Sheet = upmygo.Sheet
type SheetOptions = upmygo.SheetOptions
type ShellModule = upmygo.ShellModule
type SiteData = upmygo.SiteData
type Size = upmygo.Size
type Source[T any] = upmygo.Source[T]
type SystemBarsModule = upmygo.SystemBarsModule
type TabItem = upmygo.TabItem
type Tabs = upmygo.Tabs
type ThemeModule = upmygo.ThemeModule
type ThemePreferences = upmygo.ThemePreferences
type ThemeSource = upmygo.ThemeSource
type ThumbButton = upmygo.ThumbButton
type TitleBarStyle = upmygo.TitleBarStyle
type TitleEvent = upmygo.TitleEvent
type Tray = upmygo.Tray
type TrayOptions = upmygo.TrayOptions
type Update = upmygo.Update
type UpdateSource = upmygo.UpdateSource
type UpdaterModule = upmygo.UpdaterModule
type Vibrancy = upmygo.Vibrancy
type WebView = upmygo.WebView
type WebViewOptions = upmygo.WebViewOptions
type Window = upmygo.Window
type WindowButtons = upmygo.WindowButtons
type WindowOpenRequest = upmygo.WindowOpenRequest
type WindowOptions = upmygo.WindowOptions
type WindowState = upmygo.WindowState
type WindowStateStore = upmygo.WindowStateStore

// Constants.
const (
	ActivationPolicyAccessory       = upmygo.ActivationPolicyAccessory
	ActivationPolicyProhibited      = upmygo.ActivationPolicyProhibited
	ActivationPolicyRegular         = upmygo.ActivationPolicyRegular
	AutoplayAllow                   = upmygo.AutoplayAllow
	AutoplayUserGesture             = upmygo.AutoplayUserGesture
	AutosaveInPlace                 = upmygo.AutosaveInPlace
	AutosaveOff                     = upmygo.AutosaveOff
	BadgeAlignCenter                = upmygo.BadgeAlignCenter
	BadgeAlignLeft                  = upmygo.BadgeAlignLeft
	BadgeAlignRight                 = upmygo.BadgeAlignRight
	BadgeShapePill                  = upmygo.BadgeShapePill
	BadgeShapeRounded               = upmygo.BadgeShapeRounded
	BadgeShapeSquare                = upmygo.BadgeShapeSquare
	BarStyleAuto                    = upmygo.BarStyleAuto
	BarStyleDark                    = upmygo.BarStyleDark
	BarStyleLight                   = upmygo.BarStyleLight
	CaptureActive                   = upmygo.CaptureActive
	CaptureCamera                   = upmygo.CaptureCamera
	CaptureDisplay                  = upmygo.CaptureDisplay
	CaptureMicrophone               = upmygo.CaptureMicrophone
	CaptureMuted                    = upmygo.CaptureMuted
	CaptureNone                     = upmygo.CaptureNone
	ConsoleDebug                    = upmygo.ConsoleDebug
	ConsoleError                    = upmygo.ConsoleError
	ConsoleInfo                     = upmygo.ConsoleInfo
	ConsoleLog                      = upmygo.ConsoleLog
	ConsoleWarn                     = upmygo.ConsoleWarn
	ContextMenuBack                 = upmygo.ContextMenuBack
	ContextMenuCopy                 = upmygo.ContextMenuCopy
	ContextMenuCopyImage            = upmygo.ContextMenuCopyImage
	ContextMenuCopyImageURL         = upmygo.ContextMenuCopyImageURL
	ContextMenuCopyLink             = upmygo.ContextMenuCopyLink
	ContextMenuCopyMediaURL         = upmygo.ContextMenuCopyMediaURL
	ContextMenuCut                  = upmygo.ContextMenuCut
	ContextMenuDelete               = upmygo.ContextMenuDelete
	ContextMenuDownloadImage        = upmygo.ContextMenuDownloadImage
	ContextMenuDownloadLink         = upmygo.ContextMenuDownloadLink
	ContextMenuDownloadMedia        = upmygo.ContextMenuDownloadMedia
	ContextMenuEmoji                = upmygo.ContextMenuEmoji
	ContextMenuForward              = upmygo.ContextMenuForward
	ContextMenuInspect              = upmygo.ContextMenuInspect
	ContextMenuLookUp               = upmygo.ContextMenuLookUp
	ContextMenuMediaControls        = upmygo.ContextMenuMediaControls
	ContextMenuMediaFullScreen      = upmygo.ContextMenuMediaFullScreen
	ContextMenuMediaLoop            = upmygo.ContextMenuMediaLoop
	ContextMenuOpenFrameInNewWindow = upmygo.ContextMenuOpenFrameInNewWindow
	ContextMenuOpenImageInNewWindow = upmygo.ContextMenuOpenImageInNewWindow
	ContextMenuOpenLink             = upmygo.ContextMenuOpenLink
	ContextMenuOpenLinkInNewWindow  = upmygo.ContextMenuOpenLinkInNewWindow
	ContextMenuOpenMediaInNewWindow = upmygo.ContextMenuOpenMediaInNewWindow
	ContextMenuPaste                = upmygo.ContextMenuPaste
	ContextMenuPasteAndMatchStyle   = upmygo.ContextMenuPasteAndMatchStyle
	ContextMenuPictureInPicture     = upmygo.ContextMenuPictureInPicture
	ContextMenuPrint                = upmygo.ContextMenuPrint
	ContextMenuRedo                 = upmygo.ContextMenuRedo
	ContextMenuReload               = upmygo.ContextMenuReload
	ContextMenuSearchWeb            = upmygo.ContextMenuSearchWeb
	ContextMenuSelectAll            = upmygo.ContextMenuSelectAll
	ContextMenuShare                = upmygo.ContextMenuShare
	ContextMenuSpellingGuess        = upmygo.ContextMenuSpellingGuess
	ContextMenuStop                 = upmygo.ContextMenuStop
	ContextMenuUndo                 = upmygo.ContextMenuUndo
	CookieSameSiteLax               = upmygo.CookieSameSiteLax
	CookieSameSiteNone              = upmygo.CookieSameSiteNone
	CookieSameSiteStrict            = upmygo.CookieSameSiteStrict
	DMABUFRendererAuto              = upmygo.DMABUFRendererAuto
	DMABUFRendererOff               = upmygo.DMABUFRendererOff
	DMABUFRendererOn                = upmygo.DMABUFRendererOn
	DevToolsAuto                    = upmygo.DevToolsAuto
	DevToolsDisabled                = upmygo.DevToolsDisabled
	DevToolsEnabled                 = upmygo.DevToolsEnabled
	FileCreate                      = upmygo.FileCreate
	FileHint                        = upmygo.FileHint
	FileRemove                      = upmygo.FileRemove
	FileRename                      = upmygo.FileRename
	FileWrite                       = upmygo.FileWrite
	MaxSecretSize                   = upmygo.MaxSecretSize
	MediaNext                       = upmygo.MediaNext
	MediaPause                      = upmygo.MediaPause
	MediaPlay                       = upmygo.MediaPlay
	MediaPrevious                   = upmygo.MediaPrevious
	MediaSeek                       = upmygo.MediaSeek
	MediaStop                       = upmygo.MediaStop
	MemoryLow                       = upmygo.MemoryLow
	MemoryNormal                    = upmygo.MemoryNormal
	MenuItemCheckbox                = upmygo.MenuItemCheckbox
	MenuItemNormal                  = upmygo.MenuItemNormal
	MenuItemRadio                   = upmygo.MenuItemRadio
	MenuItemSeparator               = upmygo.MenuItemSeparator
	MenuItemSubmenu                 = upmygo.MenuItemSubmenu
	MessageError                    = upmygo.MessageError
	MessageInfo                     = upmygo.MessageInfo
	MessageNone                     = upmygo.MessageNone
	MessageQuestion                 = upmygo.MessageQuestion
	MessageWarning                  = upmygo.MessageWarning
	NotificationActive              = upmygo.NotificationActive
	NotificationPassive             = upmygo.NotificationPassive
	NotificationTimeSensitive       = upmygo.NotificationTimeSensitive
	OrientationAny                  = upmygo.OrientationAny
	OrientationLandscape            = upmygo.OrientationLandscape
	OrientationLandscapeLeft        = upmygo.OrientationLandscapeLeft
	OrientationLandscapeRight       = upmygo.OrientationLandscapeRight
	OrientationPortrait             = upmygo.OrientationPortrait
	OrientationPortraitUpsideDown   = upmygo.OrientationPortraitUpsideDown
	PathAppData                     = upmygo.PathAppData
	PathCache                       = upmygo.PathCache
	PathDesktop                     = upmygo.PathDesktop
	PathDocuments                   = upmygo.PathDocuments
	PathDownloads                   = upmygo.PathDownloads
	PathExe                         = upmygo.PathExe
	PathHome                        = upmygo.PathHome
	PathLogs                        = upmygo.PathLogs
	PathMusic                       = upmygo.PathMusic
	PathPictures                    = upmygo.PathPictures
	PathResources                   = upmygo.PathResources
	PathTemp                        = upmygo.PathTemp
	PathUserData                    = upmygo.PathUserData
	PathVideos                      = upmygo.PathVideos
	PermissionCamera                = upmygo.PermissionCamera
	PermissionGeolocation           = upmygo.PermissionGeolocation
	PermissionMicrophone            = upmygo.PermissionMicrophone
	PermissionNotifications         = upmygo.PermissionNotifications
	PlacementBottom                 = upmygo.PlacementBottom
	PlacementBottomEnd              = upmygo.PlacementBottomEnd
	PlacementBottomStart            = upmygo.PlacementBottomStart
	PlacementLeft                   = upmygo.PlacementLeft
	PlacementLeftEnd                = upmygo.PlacementLeftEnd
	PlacementLeftStart              = upmygo.PlacementLeftStart
	PlacementRight                  = upmygo.PlacementRight
	PlacementRightEnd               = upmygo.PlacementRightEnd
	PlacementRightStart             = upmygo.PlacementRightStart
	PlacementTop                    = upmygo.PlacementTop
	PlacementTopEnd                 = upmygo.PlacementTopEnd
	PlacementTopStart               = upmygo.PlacementTopStart
	PlaybackPaused                  = upmygo.PlaybackPaused
	PlaybackPlaying                 = upmygo.PlaybackPlaying
	PlaybackStopped                 = upmygo.PlaybackStopped
	ProgressError                   = upmygo.ProgressError
	ProgressIndeterminate           = upmygo.ProgressIndeterminate
	ProgressNone                    = upmygo.ProgressNone
	ProgressNormal                  = upmygo.ProgressNormal
	ProgressPaused                  = upmygo.ProgressPaused
	RoleAbout                       = upmygo.RoleAbout
	RoleAlignCenter                 = upmygo.RoleAlignCenter
	RoleAlignLeft                   = upmygo.RoleAlignLeft
	RoleAlignRight                  = upmygo.RoleAlignRight
	RoleAppMenu                     = upmygo.RoleAppMenu
	RoleBold                        = upmygo.RoleBold
	RoleClose                       = upmygo.RoleClose
	RoleCopy                        = upmygo.RoleCopy
	RoleCut                         = upmygo.RoleCut
	RoleDelete                      = upmygo.RoleDelete
	RoleDuplicate                   = upmygo.RoleDuplicate
	RoleEditMenu                    = upmygo.RoleEditMenu
	RoleFileMenu                    = upmygo.RoleFileMenu
	RoleForceReload                 = upmygo.RoleForceReload
	RoleFormatMenu                  = upmygo.RoleFormatMenu
	RoleFront                       = upmygo.RoleFront
	RoleHelp                        = upmygo.RoleHelp
	RoleHide                        = upmygo.RoleHide
	RoleHideOthers                  = upmygo.RoleHideOthers
	RoleItalic                      = upmygo.RoleItalic
	RoleMinimize                    = upmygo.RoleMinimize
	RoleMoveTo                      = upmygo.RoleMoveTo
	RoleNew                         = upmygo.RoleNew
	RoleOpen                        = upmygo.RoleOpen
	RoleOpenRecent                  = upmygo.RoleOpenRecent
	RolePaste                       = upmygo.RolePaste
	RolePasteAndMatchStyle          = upmygo.RolePasteAndMatchStyle
	RoleQuit                        = upmygo.RoleQuit
	RoleRedo                        = upmygo.RoleRedo
	RoleReload                      = upmygo.RoleReload
	RoleRename                      = upmygo.RoleRename
	RoleResetZoom                   = upmygo.RoleResetZoom
	RoleRevert                      = upmygo.RoleRevert
	RoleSave                        = upmygo.RoleSave
	RoleSaveAs                      = upmygo.RoleSaveAs
	RoleSelectAll                   = upmygo.RoleSelectAll
	RoleServices                    = upmygo.RoleServices
	RoleStartSpeaking               = upmygo.RoleStartSpeaking
	RoleStopSpeaking                = upmygo.RoleStopSpeaking
	RoleStrikethrough               = upmygo.RoleStrikethrough
	RoleToggleDevTools              = upmygo.RoleToggleDevTools
	RoleToggleFullScreen            = upmygo.RoleToggleFullScreen
	RoleUnderline                   = upmygo.RoleUnderline
	RoleUndo                        = upmygo.RoleUndo
	RoleUnhide                      = upmygo.RoleUnhide
	RoleViewMenu                    = upmygo.RoleViewMenu
	RoleWindow                      = upmygo.RoleWindow
	RoleWindowMenu                  = upmygo.RoleWindowMenu
	RoleZoom                        = upmygo.RoleZoom
	RoleZoomIn                      = upmygo.RoleZoomIn
	RoleZoomOut                     = upmygo.RoleZoomOut
	SecretPresenceBiometry          = upmygo.SecretPresenceBiometry
	SecretPresenceNone              = upmygo.SecretPresenceNone
	SecretPresenceUser              = upmygo.SecretPresenceUser
	SiteDataAll                     = upmygo.SiteDataAll
	SiteDataCaches                  = upmygo.SiteDataCaches
	SiteDataCookies                 = upmygo.SiteDataCookies
	SiteDataIndexedDB               = upmygo.SiteDataIndexedDB
	SiteDataLocalStorage            = upmygo.SiteDataLocalStorage
	SiteDataServiceWorkers          = upmygo.SiteDataServiceWorkers
	ThemeDark                       = upmygo.ThemeDark
	ThemeLight                      = upmygo.ThemeLight
	ThemeSystem                     = upmygo.ThemeSystem
	ThrottlingOff                   = upmygo.ThrottlingOff
	ThrottlingOn                    = upmygo.ThrottlingOn
	TitleBarDefault                 = upmygo.TitleBarDefault
	TitleBarHidden                  = upmygo.TitleBarHidden
	TitleBarHiddenInset             = upmygo.TitleBarHiddenInset
	Version                         = upmygo.Version
	VibrancyAcrylic                 = upmygo.VibrancyAcrylic
	VibrancyContent                 = upmygo.VibrancyContent
	VibrancyFullScreenUI            = upmygo.VibrancyFullScreenUI
	VibrancyGlass                   = upmygo.VibrancyGlass
	VibrancyGlassClear              = upmygo.VibrancyGlassClear
	VibrancyHUD                     = upmygo.VibrancyHUD
	VibrancyHeader                  = upmygo.VibrancyHeader
	VibrancyMenu                    = upmygo.VibrancyMenu
	VibrancyMica                    = upmygo.VibrancyMica
	VibrancyNone                    = upmygo.VibrancyNone
	VibrancyPopover                 = upmygo.VibrancyPopover
	VibrancySelection               = upmygo.VibrancySelection
	VibrancySheet                   = upmygo.VibrancySheet
	VibrancySidebar                 = upmygo.VibrancySidebar
	VibrancyTabbed                  = upmygo.VibrancyTabbed
	VibrancyTitlebar                = upmygo.VibrancyTitlebar
	VibrancyTooltip                 = upmygo.VibrancyTooltip
	VibrancyUnderPage               = upmygo.VibrancyUnderPage
	VibrancyUnderWindow             = upmygo.VibrancyUnderWindow
	VibrancyWindow                  = upmygo.VibrancyWindow
)

// Variables and singletons.
var (
	App                     = upmygo.App
	Clipboard               = upmygo.Clipboard
	Cookies                 = upmygo.Cookies
	Dialog                  = upmygo.Dialog
	ErrCanceled             = upmygo.ErrCanceled
	ErrChannelClosed        = upmygo.ErrChannelClosed
	ErrClipboardChanged     = upmygo.ErrClipboardChanged
	ErrClipboardPersistence = upmygo.ErrClipboardPersistence
	ErrClipboardReentrant   = upmygo.ErrClipboardReentrant
	ErrDocumentChanged      = upmygo.ErrDocumentChanged
	ErrDownloadCanceled     = upmygo.ErrDownloadCanceled
	ErrNoWindow             = upmygo.ErrNoWindow
	ErrNotificationsDenied  = upmygo.ErrNotificationsDenied
	ErrSecretCanceled       = upmygo.ErrSecretCanceled
	ErrSecretInvalidated    = upmygo.ErrSecretInvalidated
	ErrSecretNotFound       = upmygo.ErrSecretNotFound
	ErrSourceClosed         = upmygo.ErrSourceClosed
	ErrUpdatesDisabled      = upmygo.ErrUpdatesDisabled
	ErrWatchLimit           = upmygo.ErrWatchLimit
	GlobalShortcut          = upmygo.GlobalShortcut
	Haptics                 = upmygo.Haptics
	Network                 = upmygo.Network
	NowPlaying              = upmygo.NowPlaying
	PageA3                  = upmygo.PageA3
	PageA4                  = upmygo.PageA4
	PageA5                  = upmygo.PageA5
	PageLegal               = upmygo.PageLegal
	PageLetter              = upmygo.PageLetter
	PageTabloid             = upmygo.PageTabloid
	Power                   = upmygo.Power
	Screen                  = upmygo.Screen
	Secrets                 = &upmygo.Secrets
	Shell                   = upmygo.Shell
	SystemBars              = upmygo.SystemBars
	Theme                   = upmygo.Theme
	Updater                 = upmygo.Updater
)

// Functions.
func AndroidContext() uintptr                  { return upmygo.AndroidContext() }
func Bind(services ...any)                     { upmygo.Bind(services...) }
func BindAs(name string, service any)          { upmygo.BindAs(name, service) }
func BindWindowControls()                      { upmygo.BindWindowControls() }
func CallerPage(ctx context.Context) *Page     { return upmygo.CallerPage(ctx) }
func CallerWindow(ctx context.Context) *Window { return upmygo.CallerWindow(ctx) }
func ClearNotifications()                      { upmygo.ClearNotifications() }
func CompareUpdateVersions(a, b string) int    { return upmygo.CompareUpdateVersions(a, b) }
func CompileContentRules(id, rules string) (*ContentRules, error) {
	return upmygo.CompileContentRules(id, rules)
}
func ControlDownload(e *DownloadEvent) *DownloadControl          { return upmygo.ControlDownload(e) }
func CurrentWindow() *Window                                     { return upmygo.CurrentWindow() }
func DefaultSession() *Session                                   { return upmygo.DefaultSession() }
func EvalAs[T any](p *Page, code string) (T, error)              { return upmygo.EvalAs[T](p, code) }
func FocusedWindow() *Window                                     { return upmygo.FocusedWindow() }
func GenerateTypeScript() ([]byte, error)                        { return upmygo.GenerateTypeScript() }
func Intercept(ms ...Middleware)                                 { upmygo.Intercept(ms...) }
func IsDev() bool                                                { return upmygo.IsDev() }
func JavaVM() uintptr                                            { return upmygo.JavaVM() }
func KeepState(v any)                                            { upmygo.KeepState(v) }
func Native(id string) *NativePlugin                             { return upmygo.Native(id) }
func NewDocuments[T any](opts DocumentsOptions[T]) *Documents[T] { return upmygo.NewDocuments[T](opts) }
func NewEphemeralSession() *Session                              { return upmygo.NewEphemeralSession() }
func NewEvent[T any](name string) *Event[T]                      { return upmygo.NewEvent[T](name) }
func NewFlyout(opts FlyoutOptions) *Window                       { return upmygo.NewFlyout(opts) }
func NewMenu(items []*MenuItem) *Menu                            { return upmygo.NewMenu(items) }
func NewMenuIcon(data []byte, template bool) (*MenuIcon, error) {
	return upmygo.NewMenuIcon(data, template)
}
func NewMenuIconSVG(s SVGImage, template bool) (*MenuIcon, error) {
	return upmygo.NewMenuIconSVG(s, template)
}
func NewNotification(opts NotificationOptions) *Notification { return upmygo.NewNotification(opts) }
func NewPluginView(w *Window, viewType string, args any) (*PluginView, error) {
	return upmygo.NewPluginView(w, viewType, args)
}
func NewSession(name string) *Session { return upmygo.NewSession(name) }
func NewSessionWithOptions(opts SessionOptions) (*Session, error) {
	return upmygo.NewSessionWithOptions(opts)
}
func NewTabs(items ...TabItem) (*Tabs, error) { return upmygo.NewTabs(items...) }
func NewTray(opts TrayOptions) (*Tray, error) { return upmygo.NewTray(opts) }
func NewWindow(opts WindowOptions) *Window    { return upmygo.NewWindow(opts) }
func NotificationSendersSupported() bool      { return upmygo.NotificationSendersSupported() }
func NotificationsSupported() bool            { return upmygo.NotificationsSupported() }
func PresentSheet(parent, child *Window, opts SheetOptions) *Sheet {
	return upmygo.PresentSheet(parent, child, opts)
}
func RunOnMain(fn func())                     { upmygo.RunOnMain(fn) }
func Separator() *MenuItem                    { return upmygo.Separator() }
func SetBarItems(w *Window, items ...BarItem) { upmygo.SetBarItems(w, items...) }
func SetFrontend(fsys fs.FS)                  { upmygo.SetFrontend(fsys) }
func SetOrientations(o Orientation)           { upmygo.SetOrientations(o) }
func Share(o ShareOptions) error              { return upmygo.Share(o) }
func StartFileDrag(ctx context.Context, w *Window, files []ext_transfer.FilePromise, options FileDragOptions) error {
	return upmygo.StartFileDrag(ctx, w, files, options)
}
func StatIdentity(info fs.FileInfo) fs.FileInfo { return upmygo.StatIdentity(info) }
func Use(ps ...Plugin)                          { upmygo.Use(ps...) }
func WatchFiles(ctx context.Context, path string, opts FileWatchOptions) (*FileWatcher, error) {
	return upmygo.WatchFiles(ctx, path, opts)
}
func WebViewAvailable() bool            { return upmygo.WebViewAvailable() }
func WindowByID(id int) *Window         { return upmygo.WindowByID(id) }
func Windows() []*Window                { return upmygo.Windows() }
func WriteTypeScript(path string) error { return upmygo.WriteTypeScript(path) }

// Type aliases.
type Data = uptransfer.Data
type Drop = uptransfer.Drop
type DropOptions = uptransfer.DropOptions
type FilePromise = uptransfer.FilePromise
type Format = uptransfer.Format
type Item = uptransfer.Item
type Offer = uptransfer.Offer
type Operation = uptransfer.Operation
type Representation = uptransfer.Representation
type Result = uptransfer.Result

// Constants.
const (
	Copy     = uptransfer.Copy
	FileList = uptransfer.FileList
	HTML     = uptransfer.HTML
	Markdown = uptransfer.Markdown
	Move     = uptransfer.Move
	None     = uptransfer.None
	PNG      = uptransfer.PNG
	Text     = uptransfer.Text
	URIList  = uptransfer.URIList
)

// Variables and singletons.
var (
	ErrFormat        = uptransfer.ErrFormat
	ErrProviderPanic = uptransfer.ErrProviderPanic
)

// Functions.
func Bytes(format Format, b []byte) Representation { return uptransfer.Bytes(format, b) }
func FileData(paths ...string) (Data, error)       { return uptransfer.FileData(paths...) }
func Lazy(format Format, provider func() ([]byte, error)) Representation {
	return uptransfer.Lazy(format, provider)
}
func Negotiate(source, destination, suggested Operation) Operation {
	return uptransfer.Negotiate(source, destination, suggested)
}
func New(items ...Item) Data              { return uptransfer.New(items...) }
func NewItem(reps ...Representation) Item { return uptransfer.NewItem(reps...) }
func PreferredFormat(offered []Format, preferred ...Format) (Format, bool) {
	return uptransfer.PreferredFormat(offered, preferred...)
}
func TextData(text string) Data        { return uptransfer.TextData(text) }
func URLData(raw string) (Data, error) { return uptransfer.URLData(raw) }
