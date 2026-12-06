//go:build linux || freebsd || netbsd

/*
 * Copyright (C) 2026 vuelto-org
 *
 * This file is part of the Vuelto project, licensed under the VL-Cv1.1 License.
 * Primary License: GNU GPLv3 or later (see <https://www.gnu.org/licenses/>).
 * If unmaintained, this software defaults to the MIT License as per Vuelto License V1.1,
 * at which point the copyright no longer applies.
 *
 * Distributed WITHOUT ANY WARRANTY; without even the implied warranty of
 * MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.
 */

package wayland

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type (
	WlDisplay   uintptr
	WlProxy     uintptr
	WlEglWindow uintptr
	EGLDisplay  uintptr
	EGLConfig   uintptr
	EGLContext  uintptr
	EGLSurface  uintptr
	EGLBoolean  uint32
	EGLint      int32
	EGLenum     uint32
	WlArgument  uint64
)

const (
	WlMarshalFlagDestroy = 1

	WlSeatCapabilityPointer  = 1
	WlSeatCapabilityKeyboard = 2

	WlKeyboardKeyStateReleased = 0
	WlKeyboardKeyStatePressed  = 1

	WlKeyboardKeymapFormatNoKeymap = 0
	WlKeyboardKeymapFormatXkbV1    = 1

	EGLFalse = 0
	EGLTrue  = 1

	EGLNone                     = 0x3038
	EGLRedSize                  = 0x3024
	EGLGreenSize                = 0x3023
	EGLBlueSize                 = 0x3022
	EGLAlphaSize                = 0x3021
	EGLDepthSize                = 0x3025
	EGLSurfaceType              = 0x3033
	EGLWindowBit                = 0x0004
	EGLRenderableType           = 0x3040
	EGLOpenglBit                = 0x0008
	EGLOpenglAPI                = 0x30A2
	EGLContextMajorVers         = 0x3098
	EGLContextMinorVers         = 0x30FB
	EGLContextOpenglProfileMask = 0x30FD
	EGLContextOpenglCompatBit   = 0x00000002
)

type wlMessage struct {
	Name      *byte
	Signature *byte
	Types     **wlInterface
}

type wlInterface struct {
	Name        *byte
	Version     int32
	MethodCount int32
	Methods     *wlMessage
	EventCount  int32
	Events      *wlMessage
}

type WlArray struct {
	Size  uintptr
	Alloc uintptr
	Data  uintptr
}

var (
	cWlDisplayConnect         func(name *byte) WlDisplay
	cWlDisplayDisconnect      func(display WlDisplay)
	cWlDisplayFlush           func(display WlDisplay) int32
	cWlDisplayDispatch        func(display WlDisplay) int32
	cWlDisplayDispatchPending func(display WlDisplay) int32
	cWlDisplayRoundtrip       func(display WlDisplay) int32
	cWlDisplayPrepareRead     func(display WlDisplay) int32
	cWlDisplayReadEvents      func(display WlDisplay) int32
	cWlDisplayCancelRead      func(display WlDisplay)
	cWlDisplayGetFd           func(display WlDisplay) int32

	cWlProxyMarshalArrayFlags func(proxy WlProxy, opcode uint32, iface *wlInterface, version uint32, flags uint32, args *WlArgument) WlProxy
	cWlProxyAddListener       func(proxy WlProxy, impl uintptr, data uintptr) int32
	cWlProxyDestroy           func(proxy WlProxy)
	cWlProxyGetVersion        func(proxy WlProxy) uint32
)

var (
	cWlEglWindowCreate  func(surface WlProxy, width, height int32) WlEglWindow
	cWlEglWindowDestroy func(eglWindow WlEglWindow)
	cWlEglWindowResize  func(eglWindow WlEglWindow, width, height, dx, dy int32)
)

var (
	cEglGetDisplay          func(displayID uintptr) EGLDisplay
	cEglInitialize          func(dpy EGLDisplay, major, minor *EGLint) EGLBoolean
	cEglBindAPI             func(api EGLenum) EGLBoolean
	cEglChooseConfig        func(dpy EGLDisplay, attribList *EGLint, configs *EGLConfig, configSize EGLint, numConfig *EGLint) EGLBoolean
	cEglCreateContext       func(dpy EGLDisplay, config EGLConfig, shareContext EGLContext, attribList *EGLint) EGLContext
	cEglCreateWindowSurface func(dpy EGLDisplay, config EGLConfig, win uintptr, attribList *EGLint) EGLSurface
	cEglMakeCurrent         func(dpy EGLDisplay, draw, read EGLSurface, ctx EGLContext) EGLBoolean
	cEglSwapBuffers         func(dpy EGLDisplay, surface EGLSurface) EGLBoolean
	cEglSwapInterval        func(dpy EGLDisplay, interval EGLint) EGLBoolean
	cEglDestroySurface      func(dpy EGLDisplay, surface EGLSurface) EGLBoolean
	cEglDestroyContext      func(dpy EGLDisplay, ctx EGLContext) EGLBoolean
	cEglTerminate           func(dpy EGLDisplay) EGLBoolean
)

var (
	WlRegistryInterface   *wlInterface
	WlCompositorInterface *wlInterface
	WlSurfaceInterface    *wlInterface
	WlSeatInterface       *wlInterface
	WlKeyboardInterface   *wlInterface
	WlPointerInterface    *wlInterface
)

var (
	XdgWmBaseInterface   *wlInterface
	XdgSurfaceInterface  *wlInterface
	XdgToplevelInterface *wlInterface
)

var (
	waylandMu          sync.Mutex
	waylandInitialized bool
)

func cStr(s string) *byte {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

func GoStr(p *byte) string {
	if p == nil {
		return ""
	}
	var n int
	for *(*byte)(unsafe.Add(unsafe.Pointer(p), n)) != 0 {
		n++
	}
	return unsafe.String(p, n)
}

func loadLib(names ...string) (uintptr, error) {
	var lastErr error
	for _, name := range names {
		h, err := purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return h, nil
		}
		lastErr = err
	}
	return 0, lastErr
}

func loadInterface(lib uintptr, name string) *wlInterface {
	sym, err := purego.Dlsym(lib, name)
	if err != nil {
		return nil
	}
	return *(*(*wlInterface))(unsafe.Pointer(&sym))
}

func initXdgInterfaces() {
	nullTypes := make([]*wlInterface, 8)

	xdgToplevelDestroyName := cStr("destroy")
	xdgToplevelSetParentName := cStr("set_parent")
	xdgToplevelSetTitleName := cStr("set_title")
	xdgToplevelSetAppIDName := cStr("set_app_id")
	xdgToplevelShowWindowMenuName := cStr("show_window_menu")
	xdgToplevelMoveName := cStr("move")
	xdgToplevelResizeName := cStr("resize")
	xdgToplevelSetMaxSizeName := cStr("set_max_size")
	xdgToplevelSetMinSizeName := cStr("set_min_size")
	xdgToplevelSetMaximizedName := cStr("set_maximized")
	xdgToplevelUnsetMaximizedName := cStr("unset_maximized")
	xdgToplevelSetFullscreenName := cStr("set_fullscreen")
	xdgToplevelUnsetFullscreenName := cStr("unset_fullscreen")
	xdgToplevelSetMinimizedName := cStr("set_minimized")

	xdgToplevelConfigureName := cStr("configure")
	xdgToplevelCloseName := cStr("close")
	xdgToplevelConfigureBoundsName := cStr("configure_bounds")
	xdgToplevelWmCapabilitiesName := cStr("wm_capabilities")

	xdgToplevelMethods := []wlMessage{
		{Name: xdgToplevelDestroyName, Signature: cStr(""), Types: &nullTypes[0]},
		{Name: xdgToplevelSetParentName, Signature: cStr("?o"), Types: &nullTypes[0]},
		{Name: xdgToplevelSetTitleName, Signature: cStr("s"), Types: &nullTypes[0]},
		{Name: xdgToplevelSetAppIDName, Signature: cStr("s"), Types: &nullTypes[0]},
		{Name: xdgToplevelShowWindowMenuName, Signature: cStr("ouii"), Types: &nullTypes[0]},
		{Name: xdgToplevelMoveName, Signature: cStr("ou"), Types: &nullTypes[0]},
		{Name: xdgToplevelResizeName, Signature: cStr("ouu"), Types: &nullTypes[0]},
		{Name: xdgToplevelSetMaxSizeName, Signature: cStr("ii"), Types: &nullTypes[0]},
		{Name: xdgToplevelSetMinSizeName, Signature: cStr("ii"), Types: &nullTypes[0]},
		{Name: xdgToplevelSetMaximizedName, Signature: cStr(""), Types: &nullTypes[0]},
		{Name: xdgToplevelUnsetMaximizedName, Signature: cStr(""), Types: &nullTypes[0]},
		{Name: xdgToplevelSetFullscreenName, Signature: cStr("?o"), Types: &nullTypes[0]},
		{Name: xdgToplevelUnsetFullscreenName, Signature: cStr(""), Types: &nullTypes[0]},
		{Name: xdgToplevelSetMinimizedName, Signature: cStr(""), Types: &nullTypes[0]},
	}
	xdgToplevelEvents := []wlMessage{
		{Name: xdgToplevelConfigureName, Signature: cStr("iia"), Types: &nullTypes[0]},
		{Name: xdgToplevelCloseName, Signature: cStr(""), Types: &nullTypes[0]},
		{Name: xdgToplevelConfigureBoundsName, Signature: cStr("4ii"), Types: &nullTypes[0]},
		{Name: xdgToplevelWmCapabilitiesName, Signature: cStr("5a"), Types: &nullTypes[0]},
	}
	XdgToplevelInterface = &wlInterface{
		Name:        cStr("xdg_toplevel"),
		Version:     5,
		MethodCount: int32(len(xdgToplevelMethods)),
		Methods:     &xdgToplevelMethods[0],
		EventCount:  int32(len(xdgToplevelEvents)),
		Events:      &xdgToplevelEvents[0],
	}

	xdgSurfaceGetToplevelTypes := []*wlInterface{XdgToplevelInterface}
	xdgSurfaceMethods := []wlMessage{
		{Name: cStr("destroy"), Signature: cStr(""), Types: &nullTypes[0]},
		{Name: cStr("get_toplevel"), Signature: cStr("n"), Types: &xdgSurfaceGetToplevelTypes[0]},
		{Name: cStr("get_popup"), Signature: cStr("n?oo"), Types: &nullTypes[0]},
		{Name: cStr("set_window_geometry"), Signature: cStr("iiii"), Types: &nullTypes[0]},
		{Name: cStr("ack_configure"), Signature: cStr("u"), Types: &nullTypes[0]},
	}
	xdgSurfaceEvents := []wlMessage{
		{Name: cStr("configure"), Signature: cStr("u"), Types: &nullTypes[0]},
	}
	XdgSurfaceInterface = &wlInterface{
		Name:        cStr("xdg_surface"),
		Version:     5,
		MethodCount: int32(len(xdgSurfaceMethods)),
		Methods:     &xdgSurfaceMethods[0],
		EventCount:  int32(len(xdgSurfaceEvents)),
		Events:      &xdgSurfaceEvents[0],
	}

	xdgWmBaseGetXdgSurfaceTypes := []*wlInterface{XdgSurfaceInterface, WlSurfaceInterface}
	xdgWmBaseMethods := []wlMessage{
		{Name: cStr("destroy"), Signature: cStr(""), Types: &nullTypes[0]},
		{Name: cStr("create_positioner"), Signature: cStr("n"), Types: &nullTypes[0]},
		{Name: cStr("get_xdg_surface"), Signature: cStr("no"), Types: &xdgWmBaseGetXdgSurfaceTypes[0]},
		{Name: cStr("pong"), Signature: cStr("u"), Types: &nullTypes[0]},
	}
	xdgWmBaseEvents := []wlMessage{
		{Name: cStr("ping"), Signature: cStr("u"), Types: &nullTypes[0]},
	}
	XdgWmBaseInterface = &wlInterface{
		Name:        cStr("xdg_wm_base"),
		Version:     5,
		MethodCount: int32(len(xdgWmBaseMethods)),
		Methods:     &xdgWmBaseMethods[0],
		EventCount:  int32(len(xdgWmBaseEvents)),
		Events:      &xdgWmBaseEvents[0],
	}
}

func InitWayland() error {
	waylandMu.Lock()
	defer waylandMu.Unlock()

	if waylandInitialized {
		return nil
	}

	wlLib, err := loadLib("libwayland-client.so.0", "libwayland-client.so")
	if err != nil {
		return fmt.Errorf("failed to load libwayland-client: %w", err)
	}

	wlEglLib, err := loadLib("libwayland-egl.so.1", "libwayland-egl.so")
	if err != nil {
		return fmt.Errorf("failed to load libwayland-egl: %w", err)
	}

	eglLib, err := loadLib("libEGL.so.1", "libEGL.so")
	if err != nil {
		return fmt.Errorf("failed to load libEGL: %w", err)
	}

	purego.RegisterLibFunc(&cWlDisplayConnect, wlLib, "wl_display_connect")
	purego.RegisterLibFunc(&cWlDisplayDisconnect, wlLib, "wl_display_disconnect")
	purego.RegisterLibFunc(&cWlDisplayFlush, wlLib, "wl_display_flush")
	purego.RegisterLibFunc(&cWlDisplayDispatch, wlLib, "wl_display_dispatch")
	purego.RegisterLibFunc(&cWlDisplayDispatchPending, wlLib, "wl_display_dispatch_pending")
	purego.RegisterLibFunc(&cWlDisplayRoundtrip, wlLib, "wl_display_roundtrip")
	purego.RegisterLibFunc(&cWlDisplayPrepareRead, wlLib, "wl_display_prepare_read")
	purego.RegisterLibFunc(&cWlDisplayReadEvents, wlLib, "wl_display_read_events")
	purego.RegisterLibFunc(&cWlDisplayCancelRead, wlLib, "wl_display_cancel_read")
	purego.RegisterLibFunc(&cWlDisplayGetFd, wlLib, "wl_display_get_fd")

	purego.RegisterLibFunc(&cWlProxyMarshalArrayFlags, wlLib, "wl_proxy_marshal_array_flags")
	purego.RegisterLibFunc(&cWlProxyAddListener, wlLib, "wl_proxy_add_listener")
	purego.RegisterLibFunc(&cWlProxyDestroy, wlLib, "wl_proxy_destroy")
	purego.RegisterLibFunc(&cWlProxyGetVersion, wlLib, "wl_proxy_get_version")

	WlRegistryInterface = loadInterface(wlLib, "wl_registry_interface")
	WlCompositorInterface = loadInterface(wlLib, "wl_compositor_interface")
	WlSurfaceInterface = loadInterface(wlLib, "wl_surface_interface")
	WlSeatInterface = loadInterface(wlLib, "wl_seat_interface")
	WlKeyboardInterface = loadInterface(wlLib, "wl_keyboard_interface")
	WlPointerInterface = loadInterface(wlLib, "wl_pointer_interface")

	initXdgInterfaces()

	purego.RegisterLibFunc(&cWlEglWindowCreate, wlEglLib, "wl_egl_window_create")
	purego.RegisterLibFunc(&cWlEglWindowDestroy, wlEglLib, "wl_egl_window_destroy")
	purego.RegisterLibFunc(&cWlEglWindowResize, wlEglLib, "wl_egl_window_resize")

	purego.RegisterLibFunc(&cEglGetDisplay, eglLib, "eglGetDisplay")
	purego.RegisterLibFunc(&cEglInitialize, eglLib, "eglInitialize")
	purego.RegisterLibFunc(&cEglBindAPI, eglLib, "eglBindAPI")
	purego.RegisterLibFunc(&cEglChooseConfig, eglLib, "eglChooseConfig")
	purego.RegisterLibFunc(&cEglCreateContext, eglLib, "eglCreateContext")
	purego.RegisterLibFunc(&cEglCreateWindowSurface, eglLib, "eglCreateWindowSurface")
	purego.RegisterLibFunc(&cEglMakeCurrent, eglLib, "eglMakeCurrent")
	purego.RegisterLibFunc(&cEglSwapBuffers, eglLib, "eglSwapBuffers")
	purego.RegisterLibFunc(&cEglSwapInterval, eglLib, "eglSwapInterval")
	purego.RegisterLibFunc(&cEglDestroySurface, eglLib, "eglDestroySurface")
	purego.RegisterLibFunc(&cEglDestroyContext, eglLib, "eglDestroyContext")
	purego.RegisterLibFunc(&cEglTerminate, eglLib, "eglTerminate")

	initXkb()

	waylandInitialized = true
	return nil
}

func WlDisplayConnect(name string) WlDisplay {
	if name == "" {
		return cWlDisplayConnect(nil)
	}
	b := cStr(name)
	dpy := cWlDisplayConnect(b)
	runtime.KeepAlive(b)
	return dpy
}

func WlDisplayDisconnect(dpy WlDisplay) {
	if dpy != 0 {
		cWlDisplayDisconnect(dpy)
	}
}

func WlDisplayFlush(dpy WlDisplay) int32 {
	return cWlDisplayFlush(dpy)
}

func WlDisplayDispatch(dpy WlDisplay) int32 {
	return cWlDisplayDispatch(dpy)
}

func WlDisplayDispatchPending(dpy WlDisplay) int32 {
	return cWlDisplayDispatchPending(dpy)
}

func WlDisplayRoundtrip(dpy WlDisplay) int32 {
	return cWlDisplayRoundtrip(dpy)
}

func WlDisplayPrepareRead(dpy WlDisplay) int32 {
	return cWlDisplayPrepareRead(dpy)
}

func WlDisplayReadEvents(dpy WlDisplay) int32 {
	return cWlDisplayReadEvents(dpy)
}

func WlDisplayCancelRead(dpy WlDisplay) {
	cWlDisplayCancelRead(dpy)
}

func WlDisplayGetFd(dpy WlDisplay) int32 {
	return cWlDisplayGetFd(dpy)
}

func WlProxyAddListener(proxy WlProxy, callbacks []uintptr, data uintptr) int32 {
	if len(callbacks) == 0 {
		return -1
	}
	return cWlProxyAddListener(proxy, uintptr(unsafe.Pointer(&callbacks[0])), data)
}

func WlProxyDestroy(proxy WlProxy) {
	if proxy != 0 {
		cWlProxyDestroy(proxy)
	}
}

func WlProxyGetVersion(proxy WlProxy) uint32 {
	return cWlProxyGetVersion(proxy)
}

func WlDisplayGetRegistry(dpy WlDisplay) WlProxy {
	args := [1]WlArgument{0}
	return cWlProxyMarshalArrayFlags(WlProxy(dpy), 1, WlRegistryInterface, 1, 0, &args[0])
}

func WlRegistryBind(registry WlProxy, name uint32, iface *wlInterface, version uint32) WlProxy {
	args := [4]WlArgument{
		WlArgument(name),
		WlArgument(uintptr(unsafe.Pointer(iface.Name))),
		WlArgument(version),
		0,
	}
	return cWlProxyMarshalArrayFlags(registry, 0, iface, version, 0, &args[0])
}

func WlCompositorCreateSurface(compositor WlProxy) WlProxy {
	args := [1]WlArgument{0}
	return cWlProxyMarshalArrayFlags(compositor, 0, WlSurfaceInterface, cWlProxyGetVersion(compositor), 0, &args[0])
}

func WlSurfaceCommit(surface WlProxy) {
	cWlProxyMarshalArrayFlags(surface, 6, nil, cWlProxyGetVersion(surface), 0, nil)
}

func WlSurfaceDestroy(surface WlProxy) {
	cWlProxyMarshalArrayFlags(surface, 0, nil, cWlProxyGetVersion(surface), WlMarshalFlagDestroy, nil)
}

func WlSeatGetPointer(seat WlProxy) WlProxy {
	args := [1]WlArgument{0}
	return cWlProxyMarshalArrayFlags(seat, 0, WlPointerInterface, cWlProxyGetVersion(seat), 0, &args[0])
}

func WlSeatGetKeyboard(seat WlProxy) WlProxy {
	args := [1]WlArgument{0}
	return cWlProxyMarshalArrayFlags(seat, 1, WlKeyboardInterface, cWlProxyGetVersion(seat), 0, &args[0])
}

func WlSeatRelease(seat WlProxy) {
	if seat != 0 {
		if cWlProxyGetVersion(seat) >= 5 {
			cWlProxyMarshalArrayFlags(seat, 3, nil, cWlProxyGetVersion(seat), WlMarshalFlagDestroy, nil)
		} else {
			cWlProxyDestroy(seat)
		}
	}
}

func WlPointerRelease(pointer WlProxy) {
	if pointer != 0 {
		if cWlProxyGetVersion(pointer) >= 3 {
			cWlProxyMarshalArrayFlags(pointer, 1, nil, cWlProxyGetVersion(pointer), WlMarshalFlagDestroy, nil)
		} else {
			cWlProxyDestroy(pointer)
		}
	}
}

func WlKeyboardRelease(keyboard WlProxy) {
	if keyboard != 0 {
		if cWlProxyGetVersion(keyboard) >= 3 {
			cWlProxyMarshalArrayFlags(keyboard, 0, nil, cWlProxyGetVersion(keyboard), WlMarshalFlagDestroy, nil)
		} else {
			cWlProxyDestroy(keyboard)
		}
	}
}

func WlPointerSetCursor(pointer WlProxy, serial uint32, surface WlProxy, hotspotX, hotspotY int32) {
	args := [4]WlArgument{
		WlArgument(serial),
		WlArgument(surface),
		WlArgument(uint32(hotspotX)),
		WlArgument(uint32(hotspotY)),
	}
	cWlProxyMarshalArrayFlags(pointer, 0, nil, cWlProxyGetVersion(pointer), 0, &args[0])
}

func XdgWmBaseGetXdgSurface(wmBase, surface WlProxy) WlProxy {
	args := [2]WlArgument{0, WlArgument(surface)}
	return cWlProxyMarshalArrayFlags(wmBase, 2, XdgSurfaceInterface, cWlProxyGetVersion(wmBase), 0, &args[0])
}

func XdgWmBasePong(wmBase WlProxy, serial uint32) {
	args := [1]WlArgument{WlArgument(serial)}
	cWlProxyMarshalArrayFlags(wmBase, 3, nil, cWlProxyGetVersion(wmBase), 0, &args[0])
}

func XdgWmBaseDestroy(wmBase WlProxy) {
	if wmBase != 0 {
		cWlProxyMarshalArrayFlags(wmBase, 0, nil, cWlProxyGetVersion(wmBase), WlMarshalFlagDestroy, nil)
	}
}

func XdgSurfaceGetToplevel(xdgSurface WlProxy) WlProxy {
	args := [1]WlArgument{0}
	return cWlProxyMarshalArrayFlags(xdgSurface, 1, XdgToplevelInterface, cWlProxyGetVersion(xdgSurface), 0, &args[0])
}

func XdgSurfaceAckConfigure(xdgSurface WlProxy, serial uint32) {
	args := [1]WlArgument{WlArgument(serial)}
	cWlProxyMarshalArrayFlags(xdgSurface, 4, nil, cWlProxyGetVersion(xdgSurface), 0, &args[0])
}

func XdgSurfaceDestroy(xdgSurface WlProxy) {
	cWlProxyMarshalArrayFlags(xdgSurface, 0, nil, cWlProxyGetVersion(xdgSurface), WlMarshalFlagDestroy, nil)
}

func XdgToplevelSetTitle(toplevel WlProxy, title string) {
	b := cStr(title)
	args := [1]WlArgument{WlArgument(uintptr(unsafe.Pointer(b)))}
	cWlProxyMarshalArrayFlags(toplevel, 2, nil, cWlProxyGetVersion(toplevel), 0, &args[0])
	runtime.KeepAlive(b)
}

func XdgToplevelSetMinSize(toplevel WlProxy, width, height int32) {
	args := [2]WlArgument{WlArgument(uint32(width)), WlArgument(uint32(height))}
	cWlProxyMarshalArrayFlags(toplevel, 8, nil, cWlProxyGetVersion(toplevel), 0, &args[0])
}

func XdgToplevelSetMaxSize(toplevel WlProxy, width, height int32) {
	args := [2]WlArgument{WlArgument(uint32(width)), WlArgument(uint32(height))}
	cWlProxyMarshalArrayFlags(toplevel, 7, nil, cWlProxyGetVersion(toplevel), 0, &args[0])
}

func XdgToplevelDestroy(toplevel WlProxy) {
	cWlProxyMarshalArrayFlags(toplevel, 0, nil, cWlProxyGetVersion(toplevel), WlMarshalFlagDestroy, nil)
}

func WlEglWindowCreate(surface WlProxy, width, height int32) WlEglWindow {
	return cWlEglWindowCreate(surface, width, height)
}

func WlEglWindowDestroy(eglWindow WlEglWindow) {
	if eglWindow != 0 {
		cWlEglWindowDestroy(eglWindow)
	}
}

func WlEglWindowResize(eglWindow WlEglWindow, width, height, dx, dy int32) {
	if eglWindow != 0 {
		cWlEglWindowResize(eglWindow, width, height, dx, dy)
	}
}

func EglGetDisplay(dpy WlDisplay) EGLDisplay {
	return cEglGetDisplay(uintptr(dpy))
}

func EglInitialize(dpy EGLDisplay) bool {
	var major, minor EGLint
	return cEglInitialize(dpy, &major, &minor) == EGLTrue
}

func EglBindAPI(api EGLenum) bool {
	return cEglBindAPI(api) == EGLTrue
}

func EglChooseConfig(dpy EGLDisplay, attribs []EGLint) (EGLConfig, bool) {
	var cfg EGLConfig
	var num EGLint
	if cEglChooseConfig(dpy, &attribs[0], &cfg, 1, &num) != EGLTrue || num == 0 {
		return 0, false
	}
	return cfg, true
}

func EglCreateContext(dpy EGLDisplay, cfg EGLConfig, attribs []EGLint) EGLContext {
	return cEglCreateContext(dpy, cfg, 0, &attribs[0])
}

func EglCreateWindowSurface(dpy EGLDisplay, cfg EGLConfig, win WlEglWindow) EGLSurface {
	return cEglCreateWindowSurface(dpy, cfg, uintptr(win), nil)
}

func EglMakeCurrent(dpy EGLDisplay, draw, read EGLSurface, ctx EGLContext) bool {
	return cEglMakeCurrent(dpy, draw, read, ctx) == EGLTrue
}

func EglSwapBuffers(dpy EGLDisplay, surface EGLSurface) bool {
	return cEglSwapBuffers(dpy, surface) == EGLTrue
}

func EglSwapInterval(dpy EGLDisplay, interval EGLint) bool {
	return cEglSwapInterval(dpy, interval) == EGLTrue
}

func EglDestroySurface(dpy EGLDisplay, surface EGLSurface) {
	if dpy != 0 && surface != 0 {
		cEglDestroySurface(dpy, surface)
	}
}

func EglDestroyContext(dpy EGLDisplay, ctx EGLContext) {
	if dpy != 0 && ctx != 0 {
		cEglDestroyContext(dpy, ctx)
	}
}

func EglTerminate(dpy EGLDisplay) {
	if dpy != 0 {
		cEglTerminate(dpy)
	}
}
