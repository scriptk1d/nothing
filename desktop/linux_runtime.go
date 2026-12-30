// SPDX-License-Identifier: MIT AND LicenseRef-MITNC-1.0
// Copyright (c) 2026 scriptk1d

//go:build linux && !android && (amd64 || arm64 || loong64)

package desktop

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"
)

// LinuxDesktopEntryOptions optionally configures automatic user .desktop file creation
// and canonical desktop identity registration during PrepareLinuxRuntime.
type LinuxDesktopEntryOptions struct {
	Slug        string
	Name        string
	GenericName string
	Comment     string
	Categories  string
}

type waylandTarget struct {
	x         int
	y         int
	width     int
	height    int
	keepAbove bool
	valid     bool
}

type waylandAppliedRule struct {
	pluginName string
	dragPath   string
	x          int
	y          int
	keepAbove  bool
	valid      bool
}

type waylandWindowActor struct {
	title   string
	mu      sync.Mutex
	execMu  sync.Mutex
	desired waylandTarget
	applied waylandAppliedRule
	pending bool
	running bool
	dragCb  func(x, y int)
}

type kwinWaiter struct {
	doneCh chan struct{}
	mu     sync.Mutex
	px, py int
	hasPt  bool
}

func (w *kwinWaiter) finish() {
	select {
	case w.doneCh <- struct{}{}:
	default:
	}
}

var (
	linuxRuntimeOnce sync.Once
	kwinScriptSeq    atomic.Uint64

	layerShellOnce      sync.Once
	layerShellSupported bool

	compositorMoveOnce      sync.Once
	compositorMoveSupported bool

	glibPrgOnce   sync.Once
	fnGSetPrgname func(name *byte)

	gdbusOnce        sync.Once
	gdbusOK          bool
	gdbusMu          sync.Mutex
	gdbusConn        uintptr
	gdbusUniqueName  string
	kwinOwnerChecked bool
	kwinHasOwner     bool
	gdbusFilterCB    uintptr

	kwinWaitersMu sync.Mutex
	kwinWaiters   = map[string]*kwinWaiter{}

	waylandActorsMu   sync.Mutex
	waylandActors     = map[string]*waylandWindowActor{}
	kwinDragPathsMu   sync.Mutex
	kwinDragPathTitle = map[string]string{}

	cursorCacheMu sync.Mutex
	cursorCacheX  int
	cursorCacheY  int
	cursorCacheOK bool
	cursorCacheAt time.Time

	gtkIconOnce                 sync.Once
	fnGdkDisplayGetDefault      func() uintptr
	fnGtkIconThemeGetForDisplay func(display uintptr) uintptr
	fnGtkIconThemeAddSearchPath func(theme uintptr, path *byte)
	fnGtkWindowSetDefaultIcon   func(name *byte)
	fnGtkWindowSetIconName      func(win uintptr, name *byte)

	fnGBusGetSync             func(busType int32, cancellable, gerr uintptr) uintptr
	fnGDBusAddrGetForBusSync  func(busType int32, cancellable, gerr uintptr) uintptr
	fnGDBusConnNewForAddrSync func(addr *byte, flags int32, observer, cancellable, gerr uintptr) uintptr
	fnGDBusConnGetUniqueName  func(conn uintptr) uintptr
	fnGDBusConnCallSync       func(conn uintptr, busName, objPath, iface, method *byte, params, replyType uintptr, flags, timeoutMsec int32, cancellable, gerr uintptr) uintptr
	fnGDBusConnAddFilter      func(conn, filterFn, userData, freeFn uintptr) uint32
	fnGDBusConnSendMessage    func(conn, msg uintptr, flags int32, outSerial, gerr uintptr) int32
	fnGDBusMsgGetType         func(msg uintptr) int32
	fnGDBusMsgGetPath         func(msg uintptr) uintptr
	fnGDBusMsgGetMember       func(msg uintptr) uintptr
	fnGDBusMsgGetBody         func(msg uintptr) uintptr
	fnGDBusMsgNewMethodReply  func(msg uintptr) uintptr
	fnGVariantNewString       func(s *byte) uintptr
	fnGVariantNewTuple        func(children *uintptr, n uintptr) uintptr
	fnGVariantNChildren       func(v uintptr) uintptr
	fnGVariantGetChildValue   func(v, index uintptr) uintptr
	fnGVariantGetBoolean      func(v uintptr) int32
	fnGVariantGetInt32        func(v uintptr) int32
	fnGVariantGetString       func(v, length uintptr) uintptr
	fnGVariantUnref           func(v uintptr)
	fnGErrorFree              func(e uintptr)
	fnGFree                   func(mem uintptr)
	fnGObjectUnref            func(o uintptr)
)

var virtualOrDisplayOnlyDRMDrivers = map[string]bool{
	"simpledrm":          true,
	"simple-framebuffer": true,
	"bochs":              true,
	"bochs-drm":          true,
	"cirrus":             true,
	"cirrus-qemu":        true,
	"vboxvideo":          true,
	"vmwgfx":             true,
	"virtio_gpu":         true,
	"virtio-pci":         true,
	"qxl":                true,
	"hyperv_drm":         true,
	"xen_drm_front":      true,
	"ast":                true,
	"mgag200":            true,
	"udl":                true,
	"vkms":               true,
	"evdi":               true,
}

func cStrBytes(s string) []byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return b
}

func cPtrStr(p uintptr) string {
	if p == 0 {
		return ""
	}
	base := *(*unsafe.Pointer)(unsafe.Pointer(&p))
	n := 0
	for *(*byte)(unsafe.Add(base, n)) != 0 {
		n++
	}
	return string(unsafe.Slice((*byte)(base), n))
}

func setLinuxPrgname(slug string) {
	slug = strings.TrimSpace(slug)
	if slug == "" {
		return
	}
	glibPrgOnce.Do(func() {
		glib, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil || glib == 0 {
			return
		}
		if addr, sErr := purego.Dlsym(glib, "g_set_prgname"); sErr == nil && addr != 0 {
			purego.RegisterFunc(&fnGSetPrgname, addr)
		}
	})
	if fnGSetPrgname != nil {
		buf := cStrBytes(slug)
		fnGSetPrgname(&buf[0])
		runtime.KeepAlive(buf)
	}
}

// PrepareLinuxRuntime configures the Linux GTK4 runtime prior to App.Run:
// canonicalizes the application's XDG desktop entry identity and cleans up stale
// mixed-case duplicate shortcut components, selects Cairo rendering cleanly on
// virtualized software-only displays without a hardware Vulkan ICD, and filters
// benign GTK3-era user stylesheet stderr warnings.
func PrepareLinuxRuntime(entry ...LinuxDesktopEntryOptions) {
	linuxRuntimeOnce.Do(func() {
		if len(entry) > 0 && strings.TrimSpace(entry[0].Slug) != "" {
			ensureUserDesktopEntry(entry[0])
		}
		if os.Getenv("GSK_RENDERER") == "" && os.Getenv("GDK_DISABLE") == "" && os.Getenv("GDK_DEBUG") == "" {
			if !hasHardwareVulkanCapableGPU() {
				_ = os.Setenv("GSK_RENDERER", "cairo")
				_ = os.Setenv("GDK_DISABLE", "gl,vulkan")
			}
		}
		installLinuxGTKStderrWarningFilter()
	})
}

// IsWaylandSession reports whether the active Linux display session runs on Wayland.
func IsWaylandSession() bool {
	if backend := strings.ToLower(strings.TrimSpace(os.Getenv("GDK_BACKEND"))); backend != "" {
		if strings.HasPrefix(backend, "x11") {
			return false
		}
		if strings.HasPrefix(backend, "wayland") {
			return true
		}
	}
	return strings.TrimSpace(os.Getenv("WAYLAND_DISPLAY")) != "" ||
		strings.EqualFold(strings.TrimSpace(os.Getenv("XDG_SESSION_TYPE")), "wayland")
}

// HasWaylandLayerShell reports whether gtk4-layer-shell (zwlr_layer_shell_v1)
// is active for panel windows in the current Wayland session.
func HasWaylandLayerShell() bool {
	if !IsWaylandSession() {
		return false
	}
	layerShellOnce.Do(func() {
		sym, err := purego.Dlsym(purego.RTLD_DEFAULT, "gtk_layer_is_supported")
		if err != nil || sym == 0 {
			return
		}
		var isSupported func() bool
		purego.RegisterFunc(&isSupported, sym)
		layerShellSupported = isSupported()
	})
	return layerShellSupported
}

// NeedsWaylandCompositorMove reports whether panel windows run as Wayland
// xdg_toplevel surfaces (without gtk4-layer-shell) on a compositor supporting
// deterministic programmatic placement (KDE Plasma KWin, Hyprland, or Sway).
func NeedsWaylandCompositorMove() bool {
	if !IsWaylandSession() || HasWaylandLayerShell() {
		return false
	}
	compositorMoveOnce.Do(func() {
		if hasKWinCompositor() || hasHyprlandIPC() || hasSwayIPC() {
			compositorMoveSupported = true
		}
	})
	return compositorMoveSupported
}

// UseFixedPanelCanvas reports whether the active Linux Wayland session lacks both
// gtk4-layer-shell and compositor placement APIs (such as unmanaged Mutter Wayland),
// requiring a fixed transparent canvas height paired with input-region clipping.
func UseFixedPanelCanvas() bool {
	if !IsWaylandSession() {
		return false
	}
	if HasWaylandLayerShell() || NeedsWaylandCompositorMove() {
		return false
	}
	return true
}

// RegisterLinuxIconTheme registers iconsRoot with the active GTK4 display icon theme
// and sets iconName as the default window icon name. Safe to call from any goroutine.
func RegisterLinuxIconTheme(iconsRoot, iconName string) {
	RunOnMain(func() {
		ensureGTK4IconBindings()
		if iconsRoot != "" && fnGdkDisplayGetDefault != nil && fnGtkIconThemeGetForDisplay != nil && fnGtkIconThemeAddSearchPath != nil {
			if disp := fnGdkDisplayGetDefault(); disp != 0 {
				if theme := fnGtkIconThemeGetForDisplay(disp); theme != 0 {
					pBuf := cStrBytes(iconsRoot)
					fnGtkIconThemeAddSearchPath(theme, &pBuf[0])
					runtime.KeepAlive(pBuf)
				}
			}
		}
		if iconName != "" && fnGtkWindowSetDefaultIcon != nil {
			nameBuf := cStrBytes(iconName)
			fnGtkWindowSetDefaultIcon(&nameBuf[0])
			runtime.KeepAlive(nameBuf)
		}
	})
}

// SetWindowIconName binds a named XDG icon to a top-level GTK4 window on Linux.
func SetWindowIconName(win *Window, iconName string) {
	if win == nil || iconName == "" {
		return
	}
	RunOnMain(func() {
		if win.IsDestroyed() {
			return
		}
		ensureGTK4IconBindings()
		h := win.NativeHandle()
		if h != 0 && fnGtkWindowSetIconName != nil {
			nameBuf := cStrBytes(iconName)
			fnGtkWindowSetIconName(h, &nameBuf[0])
			runtime.KeepAlive(nameBuf)
		}
	})
}

func ensureGTK4IconBindings() {
	gtkIconOnce.Do(func() {
		lib, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil || lib == 0 {
			return
		}
		bindOpt := func(fnPtr any, sym string) {
			if addr, sErr := purego.Dlsym(lib, sym); sErr == nil && addr != 0 {
				purego.RegisterFunc(fnPtr, addr)
			}
		}
		bindOpt(&fnGdkDisplayGetDefault, "gdk_display_get_default")
		bindOpt(&fnGtkIconThemeGetForDisplay, "gtk_icon_theme_get_for_display")
		bindOpt(&fnGtkIconThemeAddSearchPath, "gtk_icon_theme_add_search_path")
		bindOpt(&fnGtkWindowSetDefaultIcon, "gtk_window_set_default_icon_name")
		bindOpt(&fnGtkWindowSetIconName, "gtk_window_set_icon_name")
	})
}

func ensureGDBusBindings() bool {
	gdbusOnce.Do(func() {
		gio, err1 := purego.Dlopen("libgio-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		glib, err2 := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		gobj, err3 := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err1 != nil || err2 != nil || err3 != nil || gio == 0 || glib == 0 || gobj == 0 {
			return
		}
		bindSym := func(lib uintptr, fnPtr any, sym string) bool {
			addr, err := purego.Dlsym(lib, sym)
			if err != nil || addr == 0 {
				return false
			}
			purego.RegisterFunc(fnPtr, addr)
			return true
		}
		// Optional private-connection symbols; fall back to g_bus_get_sync if unavailable.
		_ = bindSym(gio, &fnGDBusAddrGetForBusSync, "g_dbus_address_get_for_bus_sync")
		_ = bindSym(gio, &fnGDBusConnNewForAddrSync, "g_dbus_connection_new_for_address_sync")
		_ = bindSym(glib, &fnGFree, "g_free")

		ok := bindSym(gio, &fnGBusGetSync, "g_bus_get_sync") &&
			bindSym(gio, &fnGDBusConnGetUniqueName, "g_dbus_connection_get_unique_name") &&
			bindSym(gio, &fnGDBusConnCallSync, "g_dbus_connection_call_sync") &&
			bindSym(gio, &fnGDBusConnAddFilter, "g_dbus_connection_add_filter") &&
			bindSym(gio, &fnGDBusConnSendMessage, "g_dbus_connection_send_message") &&
			bindSym(gio, &fnGDBusMsgGetType, "g_dbus_message_get_message_type") &&
			bindSym(gio, &fnGDBusMsgGetPath, "g_dbus_message_get_path") &&
			bindSym(gio, &fnGDBusMsgGetMember, "g_dbus_message_get_member") &&
			bindSym(gio, &fnGDBusMsgGetBody, "g_dbus_message_get_body") &&
			bindSym(gio, &fnGDBusMsgNewMethodReply, "g_dbus_message_new_method_reply") &&
			bindSym(glib, &fnGVariantNewString, "g_variant_new_string") &&
			bindSym(glib, &fnGVariantNewTuple, "g_variant_new_tuple") &&
			bindSym(glib, &fnGVariantNChildren, "g_variant_n_children") &&
			bindSym(glib, &fnGVariantGetChildValue, "g_variant_get_child_value") &&
			bindSym(glib, &fnGVariantGetBoolean, "g_variant_get_boolean") &&
			bindSym(glib, &fnGVariantGetInt32, "g_variant_get_int32") &&
			bindSym(glib, &fnGVariantGetString, "g_variant_get_string") &&
			bindSym(glib, &fnGVariantUnref, "g_variant_unref") &&
			bindSym(glib, &fnGErrorFree, "g_error_free") &&
			bindSym(gobj, &fnGObjectUnref, "g_object_unref")
		if !ok {
			return
		}
		gdbusFilterCB = purego.NewCallback(onGDBusFilterMessage)
		gdbusOK = true
	})
	return gdbusOK
}

func onGDBusFilterMessage(conn, msg, incoming, _ uintptr) uintptr {
	if incoming == 0 || msg == 0 {
		return msg
	}
	// G_DBUS_MESSAGE_TYPE_METHOD_CALL == 1
	if fnGDBusMsgGetType(msg) != 1 {
		return msg
	}
	path := cPtrStr(fnGDBusMsgGetPath(msg))
	if strings.HasPrefix(path, "/io/nothing/KWinDrag_") {
		member := cPtrStr(fnGDBusMsgGetMember(msg))
		if member == "ReportDrag" {
			var sx, sy string
			if body := fnGDBusMsgGetBody(msg); body != 0 {
				c0 := fnGVariantGetChildValue(body, 0)
				c1 := fnGVariantGetChildValue(body, 1)
				if c0 != 0 {
					sx = cPtrStr(fnGVariantGetString(c0, 0))
					fnGVariantUnref(c0)
				}
				if c1 != 0 {
					sy = cPtrStr(fnGVariantGetString(c1, 0))
					fnGVariantUnref(c1)
				}
			}
			if reply := fnGDBusMsgNewMethodReply(msg); reply != 0 {
				fnGDBusConnSendMessage(conn, reply, 0, 0, 0)
				fnGObjectUnref(reply)
			}
			fnGObjectUnref(msg)
			px, errX := strconv.Atoi(strings.TrimSpace(sx))
			py, errY := strconv.Atoi(strings.TrimSpace(sy))
			if errX == nil && errY == nil {
				dispatchKWinUserDrag(path, px, py)
			}
			return 0
		}
		return msg
	}
	if !strings.HasPrefix(path, "/io/nothing/KWinCb_") {
		return msg
	}
	kwinWaitersMu.Lock()
	waiter := kwinWaiters[path]
	kwinWaitersMu.Unlock()
	if waiter == nil {
		return msg
	}

	member := cPtrStr(fnGDBusMsgGetMember(msg))
	switch member {
	case "ReportPoint":
		if body := fnGDBusMsgGetBody(msg); body != 0 {
			c0 := fnGVariantGetChildValue(body, 0)
			c1 := fnGVariantGetChildValue(body, 1)
			var sx, sy string
			if c0 != 0 {
				sx = cPtrStr(fnGVariantGetString(c0, 0))
				fnGVariantUnref(c0)
			}
			if c1 != 0 {
				sy = cPtrStr(fnGVariantGetString(c1, 0))
				fnGVariantUnref(c1)
			}
			px, errX := strconv.Atoi(strings.TrimSpace(sx))
			py, errY := strconv.Atoi(strings.TrimSpace(sy))
			if errX == nil && errY == nil {
				waiter.mu.Lock()
				waiter.px, waiter.py, waiter.hasPt = px, py, true
				waiter.mu.Unlock()
			}
		}
		waiter.finish()
	case "Done":
		waiter.finish()
	default:
		return msg
	}

	if reply := fnGDBusMsgNewMethodReply(msg); reply != 0 {
		fnGDBusConnSendMessage(conn, reply, 0, 0, 0)
		fnGObjectUnref(reply)
	}
	fnGObjectUnref(msg)
	return 0
}

func gdbusCallStrings(conn uintptr, busName, objPath, iface, method string, args ...string) (uintptr, bool) {
	var params uintptr
	var argBufs [][]byte
	if len(args) > 0 {
		children := make([]uintptr, len(args))
		argBufs = make([][]byte, len(args))
		for i, a := range args {
			argBufs[i] = cStrBytes(a)
			children[i] = fnGVariantNewString(&argBufs[i][0])
		}
		params = fnGVariantNewTuple(&children[0], uintptr(len(children)))
		runtime.KeepAlive(children)
	}
	bBus := cStrBytes(busName)
	bPath := cStrBytes(objPath)
	bIface := cStrBytes(iface)
	bMethod := cStrBytes(method)
	var gerr uintptr
	res := fnGDBusConnCallSync(conn, &bBus[0], &bPath[0], &bIface[0], &bMethod[0], params, 0, 0, 400, 0, uintptr(unsafe.Pointer(&gerr)))
	runtime.KeepAlive(argBufs)
	runtime.KeepAlive(bBus)
	runtime.KeepAlive(bPath)
	runtime.KeepAlive(bIface)
	runtime.KeepAlive(bMethod)
	if gerr != 0 {
		fnGErrorFree(gerr)
	}
	if res == 0 {
		return 0, false
	}
	return res, true
}

func gdbusHasNameOwner(conn uintptr, serviceName string) bool {
	if conn == 0 || serviceName == "" {
		return false
	}
	res, callOK := gdbusCallStrings(conn, "org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "NameHasOwner", serviceName)
	if !callOK || res == 0 {
		return false
	}
	c0 := fnGVariantGetChildValue(res, 0)
	has := c0 != 0 && fnGVariantGetBoolean(c0) != 0
	if c0 != 0 {
		fnGVariantUnref(c0)
	}
	fnGVariantUnref(res)
	return has
}

// getSessionGDBus opens or returns a private dedicated GDBusConnection to the session
// message bus so message filters and synchronous compositor calls remain isolated from
// the application host's default shared session bus connection.
func getSessionGDBus() (conn uintptr, uniqueName string, ok bool) {
	if !ensureGDBusBindings() {
		return 0, "", false
	}
	gdbusMu.Lock()
	defer gdbusMu.Unlock()

	if gdbusConn != 0 && gdbusUniqueName != "" {
		return gdbusConn, gdbusUniqueName, true
	}

	var c uintptr
	// Prefer a private session bus connection (G_BUS_TYPE_SESSION == 2,
	// AUTHENTICATION_CLIENT | MESSAGE_BUS_CONNECTION == 3).
	if fnGDBusAddrGetForBusSync != nil && fnGDBusConnNewForAddrSync != nil {
		var addrErr uintptr
		addrPtr := fnGDBusAddrGetForBusSync(2, 0, uintptr(unsafe.Pointer(&addrErr)))
		if addrErr != 0 {
			fnGErrorFree(addrErr)
		}
		if addrPtr != 0 {
			addr := cPtrStr(addrPtr)
			if fnGFree != nil {
				fnGFree(addrPtr)
			}
			if addr != "" {
				addrBuf := cStrBytes(addr)
				var connErr uintptr
				c = fnGDBusConnNewForAddrSync(&addrBuf[0], 3, 0, 0, uintptr(unsafe.Pointer(&connErr)))
				runtime.KeepAlive(addrBuf)
				if connErr != 0 {
					fnGErrorFree(connErr)
				}
			}
		}
	}
	if c == 0 {
		var gerr uintptr
		c = fnGBusGetSync(2, 0, uintptr(unsafe.Pointer(&gerr)))
		if gerr != 0 {
			fnGErrorFree(gerr)
		}
	}
	if c == 0 {
		return 0, "", false
	}
	uname := cPtrStr(fnGDBusConnGetUniqueName(c))
	if uname == "" {
		fnGObjectUnref(c)
		return 0, "", false
	}
	fnGDBusConnAddFilter(c, gdbusFilterCB, 0, 0)
	gdbusConn = c
	gdbusUniqueName = uname
	return gdbusConn, gdbusUniqueName, true
}

func getKWinGDBus() (conn uintptr, uniqueName string, ok bool) {
	c, uname, sOK := getSessionGDBus()
	if !sOK || c == 0 {
		return 0, "", false
	}
	gdbusMu.Lock()
	if !kwinOwnerChecked {
		kwinHasOwner = gdbusHasNameOwner(c, "org.kde.KWin")
		kwinOwnerChecked = true
	}
	has := kwinHasOwner
	gdbusMu.Unlock()
	if !has {
		return 0, "", false
	}
	return c, uname, true
}

func hasKWinCompositor() bool {
	_, _, ok := getKWinGDBus()
	return ok
}

func hasHyprlandIPC() bool {
	if os.Getenv("HYPRLAND_INSTANCE_SIGNATURE") == "" {
		return false
	}
	_, err := exec.LookPath("hyprctl")
	return err == nil
}

func hasSwayIPC() bool {
	if os.Getenv("SWAYSOCK") == "" {
		return false
	}
	_, err := exec.LookPath("swaymsg")
	return err == nil
}

// isStaleMixedCaseComponentID reports whether uniqueName is a non-canonical mixed-case
// variant of canonicalSlug (or canonicalSlug+".desktop") left behind by an earlier
// release, while returning false for the canonical lowercase identifiers and all
// unrelated desktop components.
func isStaleMixedCaseComponentID(uniqueName, canonicalSlug string) bool {
	canonicalSlug = strings.ToLower(strings.TrimSpace(canonicalSlug))
	uniqueName = strings.TrimSpace(uniqueName)
	if canonicalSlug == "" || uniqueName == "" {
		return false
	}
	canonicalDesktop := canonicalSlug + ".desktop"
	if uniqueName == canonicalSlug || uniqueName == canonicalDesktop {
		return false
	}
	return strings.EqualFold(uniqueName, canonicalSlug) || strings.EqualFold(uniqueName, canonicalDesktop)
}

func gvariantTupleString(res uintptr) string {
	if res == 0 {
		return ""
	}
	c0 := fnGVariantGetChildValue(res, 0)
	if c0 == 0 {
		return ""
	}
	defer fnGVariantUnref(c0)
	return cPtrStr(fnGVariantGetString(c0, 0))
}

// cleanupStaleKDEGlobalAccelComponents removes inactive mixed-case duplicate shortcut
// components (such as "SampleApp" vs canonical "sampleapp") from org.kde.kglobalaccel
// so stale entries neither duplicate the application in KDE System Settings nor hold
// global shortcut chords hostage across upgrades.
func cleanupStaleKDEGlobalAccelComponents(canonicalSlug string) {
	canonicalSlug = strings.ToLower(strings.TrimSpace(canonicalSlug))
	if canonicalSlug == "" {
		return
	}
	conn, _, ok := getSessionGDBus()
	if !ok || conn == 0 || !gdbusHasNameOwner(conn, "org.kde.kglobalaccel") {
		return
	}
	res, callOK := gdbusCallStrings(conn, "org.kde.kglobalaccel", "/kglobalaccel", "org.kde.KGlobalAccel", "allComponents")
	if !callOK || res == 0 {
		return
	}
	defer fnGVariantUnref(res)

	arr := fnGVariantGetChildValue(res, 0)
	if arr == 0 {
		return
	}
	defer fnGVariantUnref(arr)

	pathToken := strings.NewReplacer("-", "_", ".", "_").Replace(canonicalSlug)
	n := fnGVariantNChildren(arr)
	for i := uintptr(0); i < n; i++ {
		elem := fnGVariantGetChildValue(arr, i)
		if elem == 0 {
			continue
		}
		compPath := cPtrStr(fnGVariantGetString(elem, 0))
		fnGVariantUnref(elem)
		if compPath == "" || !strings.Contains(strings.ToLower(compPath), pathToken) {
			continue
		}

		uRes, uOK := gdbusCallStrings(conn, "org.kde.kglobalaccel", compPath, "org.kde.kglobalaccel.Component", "uniqueName")
		if !uOK || uRes == 0 {
			continue
		}
		uniqueName := gvariantTupleString(uRes)
		fnGVariantUnref(uRes)
		if !isStaleMixedCaseComponentID(uniqueName, canonicalSlug) {
			continue
		}

		if aRes, aOK := gdbusCallStrings(conn, "org.kde.kglobalaccel", compPath, "org.kde.kglobalaccel.Component", "isActive"); aOK && aRes != 0 {
			c0 := fnGVariantGetChildValue(aRes, 0)
			active := c0 != 0 && fnGVariantGetBoolean(c0) != 0
			if c0 != 0 {
				fnGVariantUnref(c0)
			}
			fnGVariantUnref(aRes)
			if active {
				continue
			}
		}

		if sRes, sOK := gdbusCallStrings(conn, "org.kde.kglobalaccel", compPath, "org.kde.kglobalaccel.Component", "shortcutNames"); sOK && sRes != 0 {
			if sArr := fnGVariantGetChildValue(sRes, 0); sArr != 0 {
				sn := fnGVariantNChildren(sArr)
				for j := uintptr(0); j < sn; j++ {
					sElem := fnGVariantGetChildValue(sArr, j)
					if sElem == 0 {
						continue
					}
					scName := cPtrStr(fnGVariantGetString(sElem, 0))
					fnGVariantUnref(sElem)
					if scName != "" {
						if unregRes, unregOK := gdbusCallStrings(conn, "org.kde.kglobalaccel", "/kglobalaccel", "org.kde.KGlobalAccel", "unregister", uniqueName, scName); unregOK && unregRes != 0 {
							fnGVariantUnref(unregRes)
						}
					}
				}
				fnGVariantUnref(sArr)
			}
			fnGVariantUnref(sRes)
		}

		if cRes, cOK := gdbusCallStrings(conn, "org.kde.kglobalaccel", compPath, "org.kde.kglobalaccel.Component", "cleanUp"); cOK && cRes != 0 {
			fnGVariantUnref(cRes)
		}
	}
}

// ResetLinuxPortalShortcut clears a single shortcutID from the desktop's persistent
// shortcut store when the user explicitly records a replacement chord inside the
// application's own settings UI on Linux Wayland, allowing the subsequent portal
// BindShortcuts call to apply the new preferred_trigger cleanly.
func ResetLinuxPortalShortcut(slug, shortcutID string) {
	if !IsWaylandSession() {
		return
	}
	slug = strings.ToLower(strings.TrimSpace(slug))
	shortcutID = strings.TrimSpace(shortcutID)
	if slug == "" || shortcutID == "" {
		return
	}
	conn, _, ok := getSessionGDBus()
	if !ok || conn == 0 || !gdbusHasNameOwner(conn, "org.kde.kglobalaccel") {
		return
	}
	for _, comp := range []string{slug, slug + ".desktop"} {
		if res, cOK := gdbusCallStrings(conn, "org.kde.kglobalaccel", "/kglobalaccel", "org.kde.KGlobalAccel", "unregister", comp, shortcutID); cOK && res != 0 {
			fnGVariantUnref(res)
		}
	}
}

func getWaylandActor(windowTitle string) *waylandWindowActor {
	waylandActorsMu.Lock()
	defer waylandActorsMu.Unlock()
	act := waylandActors[windowTitle]
	if act == nil {
		act = &waylandWindowActor{title: windowTitle}
		waylandActors[windowTitle] = act
	}
	return act
}

func dispatchKWinUserDrag(dragPath string, x, y int) {
	kwinDragPathsMu.Lock()
	title, ok := kwinDragPathTitle[dragPath]
	kwinDragPathsMu.Unlock()
	if !ok || title == "" {
		return
	}
	act := getWaylandActor(title)
	act.mu.Lock()
	if act.applied.dragPath != dragPath {
		act.mu.Unlock()
		return
	}
	act.applied.x = x
	act.applied.y = y
	act.desired.x = x
	act.desired.y = y
	cb := act.dragCb
	act.mu.Unlock()
	if cb != nil {
		RunOnMain(func() {
			cb(x, y)
		})
	}
}

// OnWaylandPanelDragged registers a callback invoked on the main UI thread when the user
// finishes an interactive window drag on a Wayland compositor-managed panel surface.
func OnWaylandPanelDragged(windowTitle string, fn func(x, y int)) {
	if windowTitle == "" {
		return
	}
	act := getWaylandActor(windowTitle)
	act.mu.Lock()
	act.dragCb = fn
	act.mu.Unlock()
}

// EnsureWaylandPanelRule synchronously guarantees that the Wayland compositor holds an
// active windowAdded placement rule matching (x, y, keepAbove) BEFORE a hidden panel
// window maps, returning in nanoseconds when the active rule already matches.
func EnsureWaylandPanelRule(windowTitle string, x, y, width, height int, keepAbove bool) {
	if !NeedsWaylandCompositorMove() || windowTitle == "" {
		return
	}
	act := getWaylandActor(windowTitle)
	act.mu.Lock()
	if !act.pending && act.applied.valid && act.applied.x == x && act.applied.y == y && act.applied.keepAbove == keepAbove {
		act.mu.Unlock()
		return
	}
	target := waylandTarget{
		x:         x,
		y:         y,
		width:     max(width, 1),
		height:    max(height, 1),
		keepAbove: keepAbove,
		valid:     true,
	}
	act.desired = target
	act.pending = false
	act.mu.Unlock()

	done := make(chan struct{}, 1)
	go func() {
		act.execMu.Lock()
		act.applyTargetLocked(target)
		act.execMu.Unlock()
		done <- struct{}{}
	}()
	select {
	case <-done:
	case <-time.After(350 * time.Millisecond):
	}
}

// UpdateWaylandPanelPosition coalesces live panel coordinate updates (such as interactive
// Settings slider drags or position mode switches) through a single ordered worker per
// window so intermediate ticks never backlog D-Bus or race out of order.
func UpdateWaylandPanelPosition(windowTitle string, x, y, width, height int, keepAbove bool) {
	if !NeedsWaylandCompositorMove() || windowTitle == "" {
		return
	}
	act := getWaylandActor(windowTitle)
	act.mu.Lock()
	if !act.pending && !act.running && act.applied.valid && act.applied.x == x && act.applied.y == y && act.applied.keepAbove == keepAbove {
		act.mu.Unlock()
		return
	}
	act.desired = waylandTarget{
		x:         x,
		y:         y,
		width:     max(width, 1),
		height:    max(height, 1),
		keepAbove: keepAbove,
		valid:     true,
	}
	act.pending = true
	if act.running {
		act.mu.Unlock()
		return
	}
	act.running = true
	act.mu.Unlock()

	go func() {
		for {
			act.mu.Lock()
			if !act.pending {
				act.running = false
				act.mu.Unlock()
				return
			}
			target := act.desired
			act.pending = false
			act.mu.Unlock()

			act.execMu.Lock()
			act.applyTargetLocked(target)
			act.execMu.Unlock()
		}
	}()
}

func (act *waylandWindowActor) applyTargetLocked(target waylandTarget) {
	if !target.valid {
		return
	}
	act.mu.Lock()
	prevPlugin := act.applied.pluginName
	prevDragPath := act.applied.dragPath
	act.mu.Unlock()

	if plugin, dragPath, ok := installKWinPanelRule(act.title, prevPlugin, prevDragPath, target); ok {
		act.mu.Lock()
		// Only record as applied if a newer EnsureWaylandPanelRule has not already superseded us.
		act.applied = waylandAppliedRule{
			pluginName: plugin,
			dragPath:   dragPath,
			x:          target.x,
			y:          target.y,
			keepAbove:  target.keepAbove,
			valid:      true,
		}
		act.mu.Unlock()
		return
	}

	if applyHyprlandPlacement(act.title, target) || applySwayPlacement(act.title, target) {
		act.mu.Lock()
		act.applied = waylandAppliedRule{
			x:         target.x,
			y:         target.y,
			keepAbove: target.keepAbove,
			valid:     true,
		}
		act.mu.Unlock()
	}
}

// PrimeWaylandPlacementRule synchronously primes the compositor windowAdded rule for (x, y).
func PrimeWaylandPlacementRule(windowTitle string, x, y int, keepAbove bool) {
	EnsureWaylandPanelRule(windowTitle, x, y, 720, 56, keepAbove)
}

// SyncWaylandPlacementRule asynchronously updates or primes the compositor placement rule for (x, y).
func SyncWaylandPlacementRule(windowTitle string, x, y int, keepAbove bool) {
	UpdateWaylandPanelPosition(windowTitle, x, y, 720, 56, keepAbove)
}

// PlaceWaylandWindowAsync updates the compositor placement rule for (x, y) and invokes onReady.
func PlaceWaylandWindowAsync(windowTitle string, x, y int, keepAbove bool, onReady func()) {
	if !NeedsWaylandCompositorMove() || windowTitle == "" {
		if onReady != nil {
			onReady()
		}
		return
	}
	go func() {
		EnsureWaylandPanelRule(windowTitle, x, y, 720, 56, keepAbove)
		if onReady != nil {
			onReady()
		}
	}()
}

// MoveWaylandWindow moves a mapped Wayland xdg_toplevel window to global screen coordinates (x, y).
func MoveWaylandWindow(windowTitle string, x, y int) {
	UpdateWaylandPanelPosition(windowTitle, x, y, 720, 56, true)
}

// CleanupWaylandPlacement unloads any persistent compositor placement scripts registered
// by this process before application shutdown.
func CleanupWaylandPlacement() {
	waylandActorsMu.Lock()
	var plugins []string
	for k, act := range waylandActors {
		act.mu.Lock()
		if act.applied.pluginName != "" {
			plugins = append(plugins, act.applied.pluginName)
		}
		if act.applied.dragPath != "" {
			kwinDragPathsMu.Lock()
			delete(kwinDragPathTitle, act.applied.dragPath)
			kwinDragPathsMu.Unlock()
		}
		act.applied = waylandAppliedRule{}
		act.mu.Unlock()
		delete(waylandActors, k)
	}
	waylandActorsMu.Unlock()

	if len(plugins) == 0 {
		return
	}
	if conn, _, ok := getKWinGDBus(); ok && conn != 0 {
		for _, p := range plugins {
			if res, cOK := gdbusCallStrings(conn, "org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting", "unloadScript", p); cOK && res != 0 {
				fnGVariantUnref(res)
			}
		}
	}
}

func applyHyprlandPlacement(windowTitle string, target waylandTarget) bool {
	if !hasHyprlandIPC() {
		return false
	}
	bin, err := exec.LookPath("hyprctl")
	if err != nil {
		return false
	}
	esc := regexpEscape(windowTitle)
	batch := fmt.Sprintf(
		"keyword windowrulev2 float,title:^%s$ ; keyword windowrulev2 move exact %d %d,title:^%s$",
		esc, target.x, target.y, esc,
	)
	if target.keepAbove {
		batch += fmt.Sprintf(" ; keyword windowrulev2 pin,title:^%s$", esc)
	}
	batch += fmt.Sprintf(" ; dispatch movewindowpixel exact %d %d,title:^%s$", target.x, target.y, esc)
	ctx, cancel := context.WithTimeout(context.Background(), 220*time.Millisecond)
	_ = exec.CommandContext(ctx, bin, "--batch", batch).Run()
	cancel()
	return true
}

func applySwayPlacement(windowTitle string, target waylandTarget) bool {
	if !hasSwayIPC() {
		return false
	}
	bin, err := exec.LookPath("swaymsg")
	if err != nil {
		return false
	}
	stickyMode := "disable"
	if target.keepAbove {
		stickyMode = "enable"
	}
	ruleCmd := fmt.Sprintf(`for_window [title=%q] floating enable, sticky %s, move position %d px %d px`, windowTitle, stickyMode, target.x, target.y)
	ctx1, cancel1 := context.WithTimeout(context.Background(), 180*time.Millisecond)
	_ = exec.CommandContext(ctx1, bin, ruleCmd).Run()
	cancel1()

	moveCmd := fmt.Sprintf(`[title=%q] floating enable, sticky %s, move position %d px %d px`, windowTitle, stickyMode, target.x, target.y)
	ctx2, cancel2 := context.WithTimeout(context.Background(), 180*time.Millisecond)
	_ = exec.CommandContext(ctx2, bin, moveCmd).Run()
	cancel2()
	return true
}

// SetWaylandWindowKeepAbove applies compositor-level always-on-top ("keepAbove" / "pin")
// on Wayland compositors (KDE Plasma KWin 5/6, Hyprland, Sway) when gtk4-layer-shell is absent.
func SetWaylandWindowKeepAbove(windowTitle string, keepAbove bool) {
	if !NeedsWaylandCompositorMove() || windowTitle == "" {
		return
	}
	go func() {
		if setKWinKeepAbove(windowTitle, keepAbove) {
			return
		}
		if hasHyprlandIPC() {
			if bin, err := exec.LookPath("hyprctl"); err == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
				defer cancel()
				_ = exec.CommandContext(ctx, bin, "dispatch", "pin", "title:^"+regexpEscape(windowTitle)+"$").Run()
				return
			}
		}
		if hasSwayIPC() {
			if bin, err := exec.LookPath("swaymsg"); err == nil {
				ctx, cancel := context.WithTimeout(context.Background(), 250*time.Millisecond)
				defer cancel()
				mode := "disable"
				if keepAbove {
					mode = "enable"
					_ = exec.CommandContext(ctx, bin, fmt.Sprintf(`[title=%q] floating enable`, windowTitle)).Run()
				}
				_ = exec.CommandContext(ctx, bin, fmt.Sprintf(`[title=%q] sticky %s`, windowTitle, mode)).Run()
			}
		}
	}()
}

// QueryWaylandWindowPos reads the current global screen coordinates of a Wayland xdg_toplevel
// window after an interactive compositor move.
func QueryWaylandWindowPos(windowTitle string) (int, int, bool) {
	if !NeedsWaylandCompositorMove() || windowTitle == "" {
		return 0, 0, false
	}
	if x, y, ok := queryKWinWindowPos(windowTitle); ok {
		return x, y, true
	}
	if hasHyprlandIPC() {
		if bin, err := exec.LookPath("hyprctl"); err == nil {
			if x, y, ok := queryHyprlandWindowPos(bin, windowTitle); ok {
				return x, y, true
			}
		}
	}
	if hasSwayIPC() {
		if bin, err := exec.LookPath("swaymsg"); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 220*time.Millisecond)
			defer cancel()
			out, err := exec.CommandContext(ctx, bin, "-t", "get_tree").Output()
			if err == nil {
				var root swayTreeNode
				if json.Unmarshal(out, &root) == nil {
					if x, y, ok := findSwayWindowPos(&root, os.Getpid(), windowTitle); ok {
						return x, y, true
					}
				}
			}
		}
	}
	return 0, 0, false
}

func queryHyprlandWindowPos(bin, windowTitle string) (int, int, bool) {
	ctx, cancel := context.WithTimeout(context.Background(), 220*time.Millisecond)
	defer cancel()
	out, err := exec.CommandContext(ctx, bin, "clients", "-j").Output()
	if err != nil {
		return 0, 0, false
	}
	var clients []struct {
		PID   int    `json:"pid"`
		Title string `json:"title"`
		At    [2]int `json:"at"`
	}
	if json.Unmarshal(out, &clients) != nil {
		return 0, 0, false
	}
	selfPID := os.Getpid()
	for _, cl := range clients {
		if (cl.PID == 0 || cl.PID == selfPID) && cl.Title == windowTitle {
			return cl.At[0], cl.At[1], true
		}
	}
	return 0, 0, false
}

// QueryWaylandCursorPos queries the global pointer position from the Wayland compositor,
// caching results briefly so rapid layout passes stay fast.
func QueryWaylandCursorPos() (int, int, bool) {
	if !IsWaylandSession() {
		return 0, 0, false
	}
	cursorCacheMu.Lock()
	if !cursorCacheAt.IsZero() && time.Since(cursorCacheAt) < 60*time.Millisecond {
		x, y, ok := cursorCacheX, cursorCacheY, cursorCacheOK
		cursorCacheMu.Unlock()
		return x, y, ok
	}
	cursorCacheMu.Unlock()
	return QueryWaylandCursorPosFresh()
}

// QueryWaylandCursorPosFresh queries the live global pointer position from the Wayland
// compositor bypassing the short-lived cache, and refreshes the cache with the result.
func QueryWaylandCursorPosFresh() (int, int, bool) {
	if !IsWaylandSession() {
		return 0, 0, false
	}
	x, y, ok := queryWaylandCursorPosUncached()
	cursorCacheMu.Lock()
	cursorCacheX, cursorCacheY, cursorCacheOK = x, y, ok
	cursorCacheAt = time.Now()
	cursorCacheMu.Unlock()
	return x, y, ok
}

func queryWaylandCursorPosUncached() (int, int, bool) {
	if x, y, ok := queryKWinCursorPos(); ok {
		return x, y, true
	}
	if hasHyprlandIPC() {
		if bin, err := exec.LookPath("hyprctl"); err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 180*time.Millisecond)
			defer cancel()
			out, err := exec.CommandContext(ctx, bin, "cursorpos").Output()
			if err == nil {
				parts := strings.Split(strings.TrimSpace(string(out)), ",")
				if len(parts) == 2 {
					px, errX := strconv.Atoi(strings.TrimSpace(parts[0]))
					py, errY := strconv.Atoi(strings.TrimSpace(parts[1]))
					if errX == nil && errY == nil {
						return px, py, true
					}
				}
			}
		}
	}
	return 0, 0, false
}

type swayTreeNode struct {
	PID           int            `json:"pid"`
	Name          string         `json:"name"`
	Rect          swayRect       `json:"rect"`
	Nodes         []swayTreeNode `json:"nodes"`
	FloatingNodes []swayTreeNode `json:"floating_nodes"`
}

type swayRect struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func findSwayWindowPos(n *swayTreeNode, pid int, title string) (int, int, bool) {
	if n == nil {
		return 0, 0, false
	}
	if (n.PID == pid || (n.PID == 0 && len(n.Nodes) == 0 && len(n.FloatingNodes) == 0)) && n.Name == title {
		return n.Rect.X, n.Rect.Y, true
	}
	for i := range n.FloatingNodes {
		if x, y, ok := findSwayWindowPos(&n.FloatingNodes[i], pid, title); ok {
			return x, y, true
		}
	}
	for i := range n.Nodes {
		if x, y, ok := findSwayWindowPos(&n.Nodes[i], pid, title); ok {
			return x, y, true
		}
	}
	return 0, 0, false
}

const kwinKeepAboveJSTemplate = `(function () {
  var SERVICE = %q;
  var PATH = %q;
  var IFACE = %q;
  var SELF_PID = %d;
  var TARGET_TITLE = %q;
  var KEEP_ABOVE = %v;
  var list = workspace.stackingOrder;
  if (!list) {
    list = workspace.windowList ? workspace.windowList() : (workspace.clientList ? workspace.clientList() : []);
  }
  for (var i = list.length - 1; i >= 0; i--) {
    var w = list[i];
    if (!w || w.deleted) continue;
    if (typeof w.pid === "number" && w.pid > 0 && w.pid !== SELF_PID) continue;
    var cap = String(w.caption || "");
    if (cap === TARGET_TITLE || cap.indexOf(TARGET_TITLE + " <") === 0) {
      try { w.keepAbove = KEEP_ABOVE; } catch (e) {}
      break;
    }
  }
  callDBus(SERVICE, PATH, IFACE, "Done");
})();
`

const kwinPanelRuleJSTemplate = `(function () {
  var SERVICE = %q;
  var CB_PATH = %q;
  var DRAG_PATH = %q;
  var IFACE = %q;
  var SELF_PID = %d;
  var TARGET_TITLE = %q;
  var state = { x: %d, y: %d, w: %d, h: %d, keepAbove: %v };

  function matchesTarget(w) {
    if (!w || w.deleted) return false;
    if (w.moveable === false || w.specialWindow === true) return false;
    if (typeof w.pid === "number" && w.pid > 0 && w.pid !== SELF_PID) return false;
    var cap = String(w.caption || "");
    return cap === TARGET_TITLE || cap.indexOf(TARGET_TITLE + " <") === 0;
  }

  function applyFlags(w) {
    try { w.skipTaskbar = true; } catch (e) {}
    try { w.skipPager = true; } catch (e) {}
    try { w.skipSwitcher = true; } catch (e) {}
    try { w.onAllDesktops = true; } catch (e) {}
    try { w.keepAbove = state.keepAbove; } catch (e) {}
  }

  function snapWindow(w) {
    applyFlags(w);
    var fg = w.frameGeometry || w.geometry;
    var curW = (fg && fg.width > 1) ? fg.width : state.w;
    var curH = (fg && fg.height > 1) ? fg.height : state.h;
    if (!(curW > 1 && curH > 1)) return false;
    try {
      if (!fg || Math.round(fg.x) !== state.x || Math.round(fg.y) !== state.y) {
        var rect = { x: state.x, y: state.y, width: curW, height: curH };
        try {
          w.frameGeometry = rect;
        } catch (e1) {
          w.geometry = rect;
        }
      }
    } catch (e) {}
    return true;
  }

  function bindDragReporter(w) {
    if (w.interactiveMoveResizeFinished && w.interactiveMoveResizeFinished.connect) {
      w.interactiveMoveResizeFinished.connect(function () {
        if (!w || w.deleted) return;
        var fg = w.frameGeometry || w.geometry;
        if (fg && typeof fg.x === "number" && typeof fg.y === "number") {
          state.x = Math.round(fg.x);
          state.y = Math.round(fg.y);
          callDBus(SERVICE, DRAG_PATH, IFACE, "ReportDrag", String(state.x), String(state.y));
        }
      });
    }
  }

  var placed = 0;
  var list = workspace.stackingOrder;
  if (!list) {
    list = workspace.windowList ? workspace.windowList() : (workspace.clientList ? workspace.clientList() : []);
  }
  for (var i = list.length - 1; i >= 0; i--) {
    var existing = list[i];
    if (matchesTarget(existing)) {
      if (snapWindow(existing)) {
        placed = 1;
      }
      bindDragReporter(existing);
    }
  }

  var onAdded = function (w) {
    if (!w || w.deleted) return;
    if (typeof w.pid === "number" && w.pid > 0 && w.pid !== SELF_PID) return;

    var guardUntil = Date.now() + 260;
    var dragging = false;
    var guarding = false;
    var dragBound = false;

    var disconnectGuard = function () {
      try { if (w.frameGeometryChanged && w.frameGeometryChanged.disconnect) w.frameGeometryChanged.disconnect(enforce); } catch (e) {}
      try { if (w.bufferGeometryChanged && w.bufferGeometryChanged.disconnect) w.bufferGeometryChanged.disconnect(enforce); } catch (e) {}
      try { if (w.captionChanged && w.captionChanged.disconnect) w.captionChanged.disconnect(enforce); } catch (e) {}
    };

    var enforce = function () {
      if (guarding || !w || w.deleted) return;
      if (dragging || w.move || Date.now() > guardUntil) {
        disconnectGuard();
        return;
      }
      if (!matchesTarget(w)) return;
      if (!dragBound) {
        dragBound = true;
        if (w.interactiveMoveResizeStarted && w.interactiveMoveResizeStarted.connect) {
          w.interactiveMoveResizeStarted.connect(function () {
            dragging = true;
            disconnectGuard();
          });
        }
        bindDragReporter(w);
      }
      guarding = true;
      try {
        snapWindow(w);
      } finally {
        guarding = false;
      }
    };

    if (w.frameGeometryChanged && w.frameGeometryChanged.connect) {
      w.frameGeometryChanged.connect(enforce);
    }
    if (w.bufferGeometryChanged && w.bufferGeometryChanged.connect) {
      w.bufferGeometryChanged.connect(enforce);
    }
    if (w.captionChanged && w.captionChanged.connect) {
      w.captionChanged.connect(enforce);
    }
    enforce();
  };

  if (workspace.windowAdded && workspace.windowAdded.connect) {
    workspace.windowAdded.connect(onAdded);
  } else if (workspace.clientAdded && workspace.clientAdded.connect) {
    workspace.clientAdded.connect(onAdded);
  }
  callDBus(SERVICE, CB_PATH, IFACE, "ReportPoint", String(placed), "0");
})();
`

const kwinQueryWindowPosJSTemplate = `(function () {
  var SERVICE = %q;
  var PATH = %q;
  var IFACE = %q;
  var SELF_PID = %d;
  var TARGET_TITLE = %q;
  var list = workspace.stackingOrder;
  if (!list) {
    list = workspace.windowList ? workspace.windowList() : (workspace.clientList ? workspace.clientList() : []);
  }
  for (var i = list.length - 1; i >= 0; i--) {
    var w = list[i];
    if (!w || w.deleted) continue;
    if (w.moveable === false || w.specialWindow === true) continue;
    if (typeof w.pid === "number" && w.pid > 0 && w.pid !== SELF_PID) continue;
    var cap = String(w.caption || "");
    if (cap === TARGET_TITLE || cap.indexOf(TARGET_TITLE + " <") === 0) {
      var fg = w.frameGeometry || w.geometry;
      if (fg && typeof fg.x === "number" && typeof fg.y === "number") {
        callDBus(SERVICE, PATH, IFACE, "ReportPoint", String(Math.round(fg.x)), String(Math.round(fg.y)));
        return;
      }
      break;
    }
  }
  callDBus(SERVICE, PATH, IFACE, "Done");
})();
`

const kwinQueryCursorPosJSTemplate = `(function () {
  var SERVICE = %q;
  var PATH = %q;
  var IFACE = %q;
  var p = workspace.cursorPos;
  if (p && typeof p.x === "number" && typeof p.y === "number") {
    callDBus(SERVICE, PATH, IFACE, "ReportPoint", String(Math.round(p.x)), String(Math.round(p.y)));
    return;
  }
  callDBus(SERVICE, PATH, IFACE, "Done");
})();
`

func execKWinScript(pluginName string, unloadAfter bool, unloadPrev string, buildJS func(service, path, iface string) string) (x, y int, hasPoint bool, ok bool) {
	conn, uniqueName, hasKWin := getKWinGDBus()
	if !hasKWin || conn == 0 || uniqueName == "" {
		return 0, 0, false, false
	}

	if unloadPrev != "" {
		if res, cOK := gdbusCallStrings(conn, "org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting", "unloadScript", unloadPrev); cOK && res != 0 {
			fnGVariantUnref(res)
		}
	}

	seq := kwinScriptSeq.Add(1)
	cbPath := fmt.Sprintf("/io/nothing/KWinCb_%d", seq)
	const cbIface = "io.nothing.KWinCallback"
	if pluginName == "" {
		pluginName = fmt.Sprintf("nothing_tmp_%d_%d", os.Getpid(), seq)
	}

	waiter := &kwinWaiter{doneCh: make(chan struct{}, 1)}
	kwinWaitersMu.Lock()
	kwinWaiters[cbPath] = waiter
	kwinWaitersMu.Unlock()
	defer func() {
		kwinWaitersMu.Lock()
		delete(kwinWaiters, cbPath)
		kwinWaitersMu.Unlock()
	}()

	js := buildJS(uniqueName, cbPath, cbIface)
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	f, err := os.CreateTemp(dir, "nothing-kwin-*.js")
	if err != nil {
		f, err = os.CreateTemp(os.TempDir(), "nothing-kwin-*.js")
		if err != nil {
			return 0, 0, false, false
		}
	}
	scriptPath := f.Name()
	_, _ = f.WriteString(js)
	_ = f.Close()
	defer os.Remove(scriptPath)

	res, loadOK := gdbusCallStrings(conn, "org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting", "loadScript", scriptPath, pluginName)
	if !loadOK || res == 0 {
		return 0, 0, false, false
	}
	c0 := fnGVariantGetChildValue(res, 0)
	var scriptID int32 = -1
	if c0 != 0 {
		scriptID = fnGVariantGetInt32(c0)
		fnGVariantUnref(c0)
	}
	fnGVariantUnref(res)
	if scriptID < 0 {
		return 0, 0, false, false
	}

	if unloadAfter {
		defer func() {
			if uRes, uOK := gdbusCallStrings(conn, "org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting", "unloadScript", pluginName); uOK && uRes != 0 {
				fnGVariantUnref(uRes)
			}
		}()
	}

	runRes, runOK := gdbusCallStrings(conn, "org.kde.KWin", fmt.Sprintf("/Scripting/Script%d", scriptID), "org.kde.kwin.Script", "run")
	if !runOK {
		runRes, runOK = gdbusCallStrings(conn, "org.kde.KWin", fmt.Sprintf("/%d", scriptID), "org.kde.kwin.Script", "run")
	}
	if runRes != 0 {
		fnGVariantUnref(runRes)
	}
	if !runOK {
		if !unloadAfter {
			if uRes, uOK := gdbusCallStrings(conn, "org.kde.KWin", "/Scripting", "org.kde.kwin.Scripting", "unloadScript", pluginName); uOK && uRes != 0 {
				fnGVariantUnref(uRes)
			}
		}
		return 0, 0, false, false
	}

	select {
	case <-waiter.doneCh:
	case <-time.After(220 * time.Millisecond):
	}
	waiter.mu.Lock()
	px, py, got := waiter.px, waiter.py, waiter.hasPt
	waiter.mu.Unlock()
	return px, py, got, true
}

func runKWinScript(tag string, buildJS func(service, path, iface string) string) (x, y int, hasPoint bool, ok bool) {
	plugin := fmt.Sprintf("nothing_%s_%d_%d", tag, os.Getpid(), kwinScriptSeq.Add(1))
	return execKWinScript(plugin, true, "", buildJS)
}

func installKWinPanelRule(windowTitle, prevPlugin, prevDragPath string, target waylandTarget) (pluginName, dragPath string, ok bool) {
	seq := kwinScriptSeq.Add(1)
	newPlugin := fmt.Sprintf("nothing_rule_%d_%d", os.Getpid(), seq)
	newDragPath := fmt.Sprintf("/io/nothing/KWinDrag_%d", seq)

	kwinDragPathsMu.Lock()
	if prevDragPath != "" {
		delete(kwinDragPathTitle, prevDragPath)
	}
	kwinDragPathTitle[newDragPath] = windowTitle
	kwinDragPathsMu.Unlock()

	_, _, _, runOK := execKWinScript(newPlugin, false, prevPlugin, func(service, cbPath, iface string) string {
		return fmt.Sprintf(
			kwinPanelRuleJSTemplate,
			service, cbPath, newDragPath, iface,
			os.Getpid(), windowTitle,
			target.x, target.y, max(target.width, 1), max(target.height, 1), target.keepAbove,
		)
	})
	if !runOK {
		kwinDragPathsMu.Lock()
		delete(kwinDragPathTitle, newDragPath)
		kwinDragPathsMu.Unlock()
		return "", "", false
	}
	return newPlugin, newDragPath, true
}

func setKWinKeepAbove(windowTitle string, keepAbove bool) bool {
	_, _, _, ok := runKWinScript("pin", func(service, path, iface string) string {
		return fmt.Sprintf(kwinKeepAboveJSTemplate, service, path, iface, os.Getpid(), windowTitle, keepAbove)
	})
	return ok
}

func queryKWinWindowPos(windowTitle string) (int, int, bool) {
	px, py, got, _ := runKWinScript("wpos", func(service, path, iface string) string {
		return fmt.Sprintf(kwinQueryWindowPosJSTemplate, service, path, iface, os.Getpid(), windowTitle)
	})
	return px, py, got
}

func queryKWinCursorPos() (int, int, bool) {
	px, py, got, _ := runKWinScript("cpos", func(service, path, iface string) string {
		return fmt.Sprintf(kwinQueryCursorPosJSTemplate, service, path, iface)
	})
	return px, py, got
}

func regexpEscape(s string) string {
	var out []byte
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', '.', '+', '*', '?', '(', ')', '|', '[', ']', '{', '}', '^', '$':
			out = append(out, '\\', c)
		default:
			out = append(out, c)
		}
	}
	return string(out)
}

func hasHardwareVulkanCapableGPU() bool {
	if os.Getenv("MYGO_GPU") == "0" {
		return false
	}
	var hwDrivers []string
	if m, _ := filepath.Glob("/dev/nvidia*"); len(m) > 0 {
		hwDrivers = append(hwDrivers, "nvidia")
	}
	nodes, _ := filepath.Glob("/sys/class/drm/renderD*")
	for _, node := range nodes {
		target, err := os.Readlink(filepath.Join(node, "device", "driver"))
		if err != nil {
			continue
		}
		drv := strings.ToLower(filepath.Base(target))
		if drv == "" || virtualOrDisplayOnlyDRMDrivers[drv] {
			continue
		}
		hwDrivers = append(hwDrivers, drv)
	}
	if _, err := os.Stat("/dev/dxg"); err == nil && os.Getenv("GALLIUM_DRIVER") == "d3d12" {
		hwDrivers = append(hwDrivers, "d3d12")
	}
	if len(hwDrivers) == 0 {
		return false
	}
	return hasInstalledHardwareVulkanICD(hwDrivers)
}

func hasInstalledHardwareVulkanICD(hwDrivers []string) bool {
	for _, envKey := range []string{"VK_DRIVER_FILES", "VK_ICD_FILENAMES"} {
		if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
			for _, p := range filepath.SplitList(v) {
				if p != "" && !strings.Contains(strings.ToLower(filepath.Base(p)), "lvp") {
					if _, err := os.Stat(p); err == nil {
						return true
					}
				}
			}
		}
	}
	icdDirs := []string{
		"/usr/share/vulkan/icd.d",
		"/etc/vulkan/icd.d",
		"/usr/local/share/vulkan/icd.d",
	}
	var icdNames []string
	for _, dir := range icdDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(strings.ToLower(e.Name()), ".json") {
				continue
			}
			lower := strings.ToLower(e.Name())
			if strings.Contains(lower, "lvp") || strings.Contains(lower, "lavapipe") {
				continue
			}
			icdNames = append(icdNames, lower)
		}
	}
	if len(icdNames) == 0 {
		return false
	}
	for _, drv := range hwDrivers {
		for _, icd := range icdNames {
			switch {
			case drv == "nvidia" && strings.Contains(icd, "nvidia"):
				return true
			case (drv == "i915" || drv == "xe") && strings.Contains(icd, "intel"):
				return true
			case (drv == "amdgpu" || drv == "radeon") && (strings.Contains(icd, "radeon") || strings.Contains(icd, "amd")):
				return true
			case drv == "nouveau" && (strings.Contains(icd, "nouveau") || strings.Contains(icd, "nvk")):
				return true
			case drv == "d3d12" && strings.Contains(icd, "dzn"):
				return true
			case !strings.Contains(icd, "intel") && !strings.Contains(icd, "radeon") && !strings.Contains(icd, "nvidia"):
				return true
			}
		}
	}
	return false
}

func isBenignLinuxGTKStartupWarning(line string) bool {
	return strings.Contains(line, `No property named "-gtk-icon-effect"`) ||
		strings.Contains(line, `No property named "-gtk-icon-source"`) ||
		strings.Contains(line, `No property named "-gtk-icon-shadow"`) ||
		strings.Contains(line, `No property named "-gtk-outline-radius"`)
}

func installLinuxGTKStderrWarningFilter() {
	if os.Getenv("NOTHING_RAW_GTK_STDERR") == "1" {
		return
	}
	origFD, err := unix.Dup(2)
	if err != nil || origFD < 0 {
		return
	}
	rPipe, wPipe, err := os.Pipe()
	if err != nil {
		_ = unix.Close(origFD)
		return
	}
	if err := unix.Dup2(int(wPipe.Fd()), 2); err != nil {
		_ = rPipe.Close()
		_ = wPipe.Close()
		_ = unix.Close(origFD)
		return
	}
	_ = wPipe.Close()
	origOut := os.NewFile(uintptr(origFD), "stderr-real")

	go func() {
		defer origOut.Close()
		defer rPipe.Close()
		br := bufio.NewReaderSize(rPipe, 16*1024)
		skipBlank := false
		for {
			line, rErr := br.ReadString('\n')
			if len(line) > 0 {
				if isBenignLinuxGTKStartupWarning(line) {
					skipBlank = true
				} else if skipBlank && strings.TrimSpace(line) == "" {
					skipBlank = false
				} else {
					skipBlank = false
					_, _ = io.WriteString(origOut, line)
				}
			}
			if rErr != nil {
				return
			}
		}
	}()
}

func sanitizeSingleLine(s string) string {
	return strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == 0 || (r < 0x20 && r != '\t') {
			return -1
		}
		return r
	}, s)
}

func quoteExecPath(execPath, fallback string) string {
	clean := sanitizeSingleLine(strings.TrimSpace(execPath))
	if clean == "" {
		return fallback
	}
	pct := strings.ReplaceAll(clean, "%", "%%")
	const reserved = " \t\"'\\><~|&;$*?#()`"
	if !strings.ContainsAny(clean, reserved) {
		return pct
	}
	escaped := strings.NewReplacer(`\`, `\\`, `"`, `\"`, "`", "\\`", `$`, `\$`).Replace(pct)
	return `"` + escaped + `"`
}

func desktopFileMatchesExecutable(desktopPath, exe string) bool {
	raw, err := os.ReadFile(desktopPath)
	if err != nil || len(raw) == 0 {
		return false
	}
	quoted := quoteExecPath(exe, "")
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "Exec=") {
			continue
		}
		val := strings.TrimSpace(strings.TrimPrefix(line, "Exec="))
		if val == exe || val == quoted || strings.HasPrefix(val, exe+" ") || strings.HasPrefix(val, quoted+" ") {
			return true
		}
	}
	return false
}

// syncCanonicalUserDesktopEntry removes stale mixed-case .desktop duplicates in
// dataHome/applications, avoids shadowing an already-installed system .desktop
// entry pointing to exe, and otherwise ensures a single canonical <slug>.desktop
// entry with StartupWMClass=<slug>.
func syncCanonicalUserDesktopEntry(dataHome, exe string, sysAppsDirs []string, opts LinuxDesktopEntryOptions) string {
	slug := strings.ToLower(sanitizeSingleLine(strings.TrimSpace(opts.Slug)))
	if slug == "" || exe == "" {
		return ""
	}
	base := filepath.Base(exe)
	if base == "" || strings.HasSuffix(base, ".test") {
		return ""
	}
	canonicalFilename := slug + ".desktop"

	appsDir := ""
	if strings.TrimSpace(dataHome) != "" {
		appsDir = filepath.Join(strings.TrimSpace(dataHome), "applications")
	}

	removedAny := false
	if appsDir != "" {
		if entries, err := os.ReadDir(appsDir); err == nil {
			for _, ent := range entries {
				if ent.IsDir() {
					continue
				}
				entName := ent.Name()
				if isStaleMixedCaseComponentID(entName, slug) {
					if os.Remove(filepath.Join(appsDir, entName)) == nil {
						removedAny = true
					}
				}
			}
		}
	}

	for _, sysDir := range sysAppsDirs {
		sysPath := filepath.Join(sysDir, canonicalFilename)
		if desktopFileMatchesExecutable(sysPath, exe) {
			if appsDir != "" {
				userCopy := filepath.Join(appsDir, canonicalFilename)
				if os.Remove(userCopy) == nil {
					removedAny = true
				}
				if removedAny {
					now := time.Now()
					_ = os.Chtimes(appsDir, now, now)
				}
			}
			return sysPath
		}
	}

	if appsDir == "" {
		return ""
	}
	if err := os.MkdirAll(appsDir, 0o755); err != nil {
		return ""
	}

	name := sanitizeSingleLine(strings.TrimSpace(opts.Name))
	if name == "" {
		name = slug
	}
	cats := sanitizeSingleLine(strings.TrimSpace(opts.Categories))
	if cats == "" {
		cats = "Utility;"
	}
	lines := []string{
		"[Desktop Entry]",
		"Type=Application",
		"Version=1.0",
		"Name=" + name,
	}
	if gen := sanitizeSingleLine(strings.TrimSpace(opts.GenericName)); gen != "" {
		lines = append(lines, "GenericName="+gen)
	}
	if com := sanitizeSingleLine(strings.TrimSpace(opts.Comment)); com != "" {
		lines = append(lines, "Comment="+com)
	}
	lines = append(lines,
		"Exec="+quoteExecPath(exe, slug),
		"Icon="+slug,
		"Terminal=false",
		"Categories="+cats,
		"StartupWMClass="+slug,
		"",
	)
	content := []byte(strings.Join(lines, "\n"))
	canonicalPath := filepath.Join(appsDir, canonicalFilename)
	changed := removedAny
	if existing, rErr := os.ReadFile(canonicalPath); rErr != nil || !bytes.Equal(existing, content) {
		if os.WriteFile(canonicalPath, content, 0o644) == nil {
			changed = true
		}
	}
	if changed {
		now := time.Now()
		_ = os.Chtimes(appsDir, now, now)
	}
	return canonicalPath
}

func shouldOverrideLaunchedDesktopEnv(curEnv, canonicalSlug string) bool {
	curEnv = strings.TrimSpace(curEnv)
	if curEnv == "" {
		return true
	}
	if _, err := os.Stat(curEnv); err != nil {
		return true
	}
	return isStaleMixedCaseComponentID(filepath.Base(curEnv), canonicalSlug)
}

func ensureUserDesktopEntry(opts LinuxDesktopEntryOptions) {
	slug := strings.ToLower(sanitizeSingleLine(strings.TrimSpace(opts.Slug)))
	if slug == "" {
		return
	}
	setLinuxPrgname(slug)

	exe, err := os.Executable()
	if err != nil || exe == "" {
		return
	}
	if resolved, rErr := filepath.EvalSymlinks(exe); rErr == nil && resolved != "" {
		exe = resolved
	}
	base := filepath.Base(exe)
	if base == "" || strings.HasSuffix(base, ".test") {
		return
	}
	dataHome := strings.TrimSpace(os.Getenv("XDG_DATA_HOME"))
	if dataHome == "" {
		if home, hErr := os.UserHomeDir(); hErr == nil && home != "" {
			dataHome = filepath.Join(home, ".local", "share")
		}
	}

	sysDirs := []string{"/usr/share/applications", "/usr/local/share/applications"}
	canonicalPath := syncCanonicalUserDesktopEntry(dataHome, exe, sysDirs, opts)
	if canonicalPath != "" && shouldOverrideLaunchedDesktopEnv(os.Getenv("GIO_LAUNCHED_DESKTOP_FILE"), slug) {
		_ = os.Setenv("GIO_LAUNCHED_DESKTOP_FILE", canonicalPath)
		_ = os.Setenv("GIO_LAUNCHED_DESKTOP_FILE_PID", strconv.Itoa(os.Getpid()))
	}

	cleanupStaleKDEGlobalAccelComponents(slug)
}
