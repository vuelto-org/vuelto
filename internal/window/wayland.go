//go:build (linux || freebsd || netbsd) && wayland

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

package windowing

import (
	"encoding/binary"
	"fmt"
	"image"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/unix"

	wl "vuelto.pp.ua/internal/window/wayland"
)

type waylandIconResource struct {
	icon   wl.WlProxy
	buffer wl.WlProxy
	memory []byte
}

const (
	wlBtnLeft   uint32 = 0x110
	wlBtnRight  uint32 = 0x111
	wlBtnMiddle uint32 = 0x112
)

func mouseButtonBit(button uint32) uint8 {
	switch button {
	case wlBtnLeft:
		return 1 << 0
	case wlBtnRight:
		return 1 << 1
	case wlBtnMiddle:
		return 1 << 2
	default:
		return 0
	}
}

type Window struct {
	Resizable bool

	GlfwGLMajor int
	GlfwGLMinor int

	Title        string
	Width        int
	Height       int
	Transparency bool

	id uintptr

	display    wl.WlDisplay
	registry   wl.WlProxy
	compositor wl.WlProxy
	wmBase     wl.WlProxy
	seat       wl.WlProxy
	keyboard   wl.WlProxy
	pointer    wl.WlProxy

	surface       wl.WlProxy
	xdgSurface    wl.WlProxy
	xdgToplevel   wl.WlProxy
	shm           wl.WlProxy
	iconManager   wl.WlProxy
	iconResources []waylandIconResource

	eglDisplay wl.EGLDisplay
	eglConfig  wl.EGLConfig
	eglContext wl.EGLContext
	eglWindow  wl.WlEglWindow
	eglSurface wl.EGLSurface

	xkbCtx    uintptr
	xkbKeymap uintptr
	xkbState  uintptr

	configured      bool
	shouldClose     bool
	swapIntervalSet bool
	pendingWidth    int
	pendingHeight   int
	resizeCallback  func(*Window, int, int)

	pressedKeys    map[uint32]uint32
	pressedSyms    map[uint32]int
	pressedButtons uint8
	stickyKeys     bool
	stickyPressed  map[uint32]bool

	pointerX           float32
	pointerY           float32
	pointerEnterSerial uint32
	cursorDisabled     bool
}

var (
	waylandBackendInit bool
	windowRegistryMu   sync.RWMutex
	windowRegistry     = make(map[uintptr]*Window)
	nextWindowID       atomic.Uintptr

	listenersOnce       sync.Once
	registryListener    []uintptr
	wmBaseListener      []uintptr
	xdgSurfaceListener  []uintptr
	xdgToplevelListener []uintptr
	seatListener        []uintptr
	keyboardListener    []uintptr
	pointerListener     []uintptr
	iconManagerListener []uintptr
)

func registerWindow(w *Window) uintptr {
	id := nextWindowID.Add(1)
	windowRegistryMu.Lock()
	windowRegistry[id] = w
	windowRegistryMu.Unlock()
	w.id = id
	return id
}

func unregisterWindow(id uintptr) {
	windowRegistryMu.Lock()
	delete(windowRegistry, id)
	windowRegistryMu.Unlock()
}

func lookupWindow(id uintptr) *Window {
	windowRegistryMu.RLock()
	w := windowRegistry[id]
	windowRegistryMu.RUnlock()
	return w
}

func initListeners() {
	listenersOnce.Do(func() {
		registryListener = []uintptr{
			purego.NewCallback(func(data uintptr, registry wl.WlProxy, name uint32, iface *byte, version uint32) {
				w := lookupWindow(data)
				if w == nil {
					return
				}
				ifaceName := wl.GoStr(iface)
				switch ifaceName {
				case "wl_compositor":
					v := version
					if v > 4 {
						v = 4
					}
					w.compositor = wl.WlRegistryBind(registry, name, wl.WlCompositorInterface, v)
				case "xdg_wm_base":
					v := version
					if v > 5 {
						v = 5
					}
					w.wmBase = wl.WlRegistryBind(registry, name, wl.XdgWmBaseInterface, v)
					if w.wmBase != 0 {
						wl.WlProxyAddListener(w.wmBase, wmBaseListener, w.id)
					}
				case "wl_seat":
					v := version
					if v > 5 {
						v = 5
					}
					w.seat = wl.WlRegistryBind(registry, name, wl.WlSeatInterface, v)
					if w.seat != 0 {
						wl.WlProxyAddListener(w.seat, seatListener, w.id)
					}
				case "wl_shm":
					w.shm = wl.WlRegistryBind(registry, name, wl.WlShmInterface, 1)
				case "xdg_toplevel_icon_manager_v1":
					w.iconManager = wl.WlRegistryBind(registry, name, wl.XdgToplevelIconManagerInterface, 1)
					if w.iconManager != 0 {
						wl.WlProxyAddListener(w.iconManager, iconManagerListener, w.id)
					}
				}
			}),
			purego.NewCallback(func(data uintptr, registry wl.WlProxy, name uint32) {
			}),
		}

		wmBaseListener = []uintptr{
			purego.NewCallback(func(data uintptr, wmBase wl.WlProxy, serial uint32) {
				wl.XdgWmBasePong(wmBase, serial)
			}),
		}

		xdgSurfaceListener = []uintptr{
			purego.NewCallback(func(data uintptr, xdgSurface wl.WlProxy, serial uint32) {
				w := lookupWindow(data)
				if w == nil {
					return
				}
				wl.XdgSurfaceAckConfigure(xdgSurface, serial)
				w.configured = true

				if w.pendingWidth > 0 && w.pendingHeight > 0 {
					newW, newH := w.pendingWidth, w.pendingHeight
					w.pendingWidth = 0
					w.pendingHeight = 0
					if w.Resizable && (newW != w.Width || newH != w.Height) {
						w.Width = newW
						w.Height = newH
						if w.eglWindow != 0 {
							wl.WlEglWindowResize(w.eglWindow, int32(newW), int32(newH), 0, 0)
						}
						if w.resizeCallback != nil {
							w.resizeCallback(w, newW, newH)
						}
					}
				}
			}),
		}

		xdgToplevelListener = []uintptr{
			purego.NewCallback(func(data uintptr, toplevel wl.WlProxy, width, height int32, states *wl.WlArray) {
				w := lookupWindow(data)
				if w == nil {
					return
				}
				if width > 0 && height > 0 {
					w.pendingWidth = int(width)
					w.pendingHeight = int(height)
				}
			}),
			purego.NewCallback(func(data uintptr, toplevel wl.WlProxy) {
				w := lookupWindow(data)
				if w != nil {
					w.shouldClose = true
				}
			}),
			purego.NewCallback(func(data uintptr, toplevel wl.WlProxy, width, height int32) {
			}),
			purego.NewCallback(func(data uintptr, toplevel wl.WlProxy, capabilities *wl.WlArray) {
			}),
		}

		seatListener = []uintptr{
			purego.NewCallback(func(data uintptr, seat wl.WlProxy, caps uint32) {
				w := lookupWindow(data)
				if w == nil {
					return
				}
				if caps&wl.WlSeatCapabilityKeyboard != 0 && w.keyboard == 0 {
					w.keyboard = wl.WlSeatGetKeyboard(seat)
					if w.keyboard != 0 {
						wl.WlProxyAddListener(w.keyboard, keyboardListener, w.id)
					}
				} else if caps&wl.WlSeatCapabilityKeyboard == 0 && w.keyboard != 0 {
					wl.WlKeyboardRelease(w.keyboard)
					w.keyboard = 0
				}

				if caps&wl.WlSeatCapabilityPointer != 0 && w.pointer == 0 {
					w.pointer = wl.WlSeatGetPointer(seat)
					if w.pointer != 0 {
						wl.WlProxyAddListener(w.pointer, pointerListener, w.id)
					}
				} else if caps&wl.WlSeatCapabilityPointer == 0 && w.pointer != 0 {
					wl.WlPointerRelease(w.pointer)
					w.pointer = 0
				}
			}),
			purego.NewCallback(func(data uintptr, seat wl.WlProxy, name *byte) {
			}),
		}

		keyboardListener = []uintptr{
			purego.NewCallback(func(data uintptr, keyboard wl.WlProxy, format uint32, fd int32, size uint32) {
				defer syscall.Close(int(fd))
				w := lookupWindow(data)
				if w == nil || format != wl.WlKeyboardKeymapFormatXkbV1 || size == 0 || !wl.XkbAvailable() {
					return
				}
				mapped, err := syscall.Mmap(int(fd), 0, int(size), syscall.PROT_READ, syscall.MAP_PRIVATE)
				if err != nil {
					return
				}
				defer syscall.Munmap(mapped)

				if w.xkbCtx == 0 {
					w.xkbCtx = wl.XkbContextNew()
				}
				if w.xkbCtx == 0 {
					return
				}
				keymap := wl.XkbKeymapFromBytes(w.xkbCtx, mapped)
				if keymap == 0 {
					return
				}
				state := wl.XkbStateNew(keymap)
				if state == 0 {
					wl.XkbKeymapUnref(keymap)
					return
				}
				if w.xkbState != 0 {
					wl.XkbStateUnref(w.xkbState)
				}
				if w.xkbKeymap != 0 {
					wl.XkbKeymapUnref(w.xkbKeymap)
				}
				w.xkbKeymap = keymap
				w.xkbState = state
			}),
			purego.NewCallback(func(data uintptr, keyboard wl.WlProxy, serial uint32, surface wl.WlProxy, keys *wl.WlArray) {
			}),
			purego.NewCallback(func(data uintptr, keyboard wl.WlProxy, serial uint32, surface wl.WlProxy) {
				w := lookupWindow(data)
				if w == nil {
					return
				}
				clear(w.pressedKeys)
				clear(w.pressedSyms)
			}),
			purego.NewCallback(func(data uintptr, keyboard wl.WlProxy, serial, time, key, state uint32) {
				w := lookupWindow(data)
				if w == nil {
					return
				}
				if state == wl.WlKeyboardKeyStatePressed {
					sym := wl.XkbStateKeyGetOneSym(w.xkbState, key)
					if sym == 0 {
						return
					}
					if prev, ok := w.pressedKeys[key]; ok {
						if w.pressedSyms[prev] > 0 {
							w.pressedSyms[prev]--
						}
					}
					w.pressedKeys[key] = sym
					w.pressedSyms[sym]++
					if w.stickyKeys {
						w.stickyPressed[sym] = true
					}
				} else if state == wl.WlKeyboardKeyStateReleased {
					if sym, ok := w.pressedKeys[key]; ok {
						delete(w.pressedKeys, key)
						if w.pressedSyms[sym] > 1 {
							w.pressedSyms[sym]--
						} else {
							delete(w.pressedSyms, sym)
						}
					}
				}
			}),
			purego.NewCallback(func(data uintptr, keyboard wl.WlProxy, serial, modsDepressed, modsLatched, modsLocked, group uint32) {
				w := lookupWindow(data)
				if w != nil && w.xkbState != 0 {
					wl.XkbStateUpdateMask(w.xkbState, modsDepressed, modsLatched, modsLocked, group)
				}
			}),
			purego.NewCallback(func(data uintptr, keyboard wl.WlProxy, rate, delay int32) {
			}),
		}

		pointerListener = []uintptr{
			purego.NewCallback(func(data uintptr, pointer wl.WlProxy, serial uint32, surface wl.WlProxy, sx, sy int32) {
				w := lookupWindow(data)
				if w == nil {
					return
				}
				w.pointerEnterSerial = serial
				w.pointerX = float32(sx) / 256.0
				w.pointerY = float32(sy) / 256.0
				if w.cursorDisabled {
					wl.WlPointerSetCursor(pointer, serial, 0, 0, 0)
				}
			}),
			purego.NewCallback(func(data uintptr, pointer wl.WlProxy, serial uint32, surface wl.WlProxy) {
			}),
			purego.NewCallback(func(data uintptr, pointer wl.WlProxy, time uint32, sx, sy int32) {
				w := lookupWindow(data)
				if w == nil {
					return
				}
				w.pointerX = float32(sx) / 256.0
				w.pointerY = float32(sy) / 256.0
			}),
			purego.NewCallback(func(data uintptr, pointer wl.WlProxy, serial, time, button, state uint32) {
				w := lookupWindow(data)
				if w == nil {
					return
				}
				bit := mouseButtonBit(button)
				if state == 1 {
					w.pressedButtons |= bit
				} else {
					w.pressedButtons &^= bit
				}
			}),
			purego.NewCallback(func(data uintptr, pointer wl.WlProxy, time, axis uint32, value int32) {
			}),
			purego.NewCallback(func(data uintptr, pointer wl.WlProxy) {
			}),
			purego.NewCallback(func(data uintptr, pointer wl.WlProxy, axisSource uint32) {
			}),
			purego.NewCallback(func(data uintptr, pointer wl.WlProxy, time, axis uint32) {
			}),
			purego.NewCallback(func(data uintptr, pointer wl.WlProxy, axis uint32, discrete int32) {
			}),
		}

		iconManagerListener = []uintptr{
			purego.NewCallback(func(data uintptr, manager wl.WlProxy, size int32) {
			}),
			purego.NewCallback(func(data uintptr, manager wl.WlProxy) {
			}),
		}
	})
}

func InitWindow() (*Window, error) {
	if !waylandBackendInit {
		runtime.LockOSThread()

		if err := wl.InitWayland(); err != nil {
			return nil, err
		}
		initListeners()
		waylandBackendInit = true
	}

	display := wl.WlDisplayConnect("")
	if display == 0 {
		return nil, fmt.Errorf("failed to connect to Wayland display")
	}

	w := &Window{
		display:       display,
		pressedKeys:   make(map[uint32]uint32),
		pressedSyms:   make(map[uint32]int),
		stickyPressed: make(map[uint32]bool),
	}
	id := registerWindow(w)

	w.registry = wl.WlDisplayGetRegistry(display)
	if w.registry == 0 {
		w.Destroy()
		return nil, fmt.Errorf("failed to get Wayland registry")
	}

	wl.WlProxyAddListener(w.registry, registryListener, id)
	wl.WlDisplayRoundtrip(display)
	wl.WlDisplayRoundtrip(display)

	if w.compositor == 0 {
		w.Destroy()
		return nil, fmt.Errorf("Wayland compositor does not advertise wl_compositor")
	}
	if w.wmBase == 0 {
		w.Destroy()
		return nil, fmt.Errorf("Wayland compositor does not advertise xdg_wm_base")
	}

	return w, nil
}

func (w *Window) Create() error {
	if w.display == 0 {
		return fmt.Errorf("Wayland display not initialized")
	}

	width := w.Width
	if width <= 0 {
		width = 1
		w.Width = 1
	}
	height := w.Height
	if height <= 0 {
		height = 1
		w.Height = 1
	}

	w.surface = wl.WlCompositorCreateSurface(w.compositor)
	if w.surface == 0 {
		return fmt.Errorf("failed to create wl_surface")
	}

	w.xdgSurface = wl.XdgWmBaseGetXdgSurface(w.wmBase, w.surface)
	if w.xdgSurface == 0 {
		return fmt.Errorf("failed to create xdg_surface")
	}
	wl.WlProxyAddListener(w.xdgSurface, xdgSurfaceListener, w.id)

	w.xdgToplevel = wl.XdgSurfaceGetToplevel(w.xdgSurface)
	if w.xdgToplevel == 0 {
		return fmt.Errorf("failed to create xdg_toplevel")
	}
	wl.WlProxyAddListener(w.xdgToplevel, xdgToplevelListener, w.id)

	w.SetTitle(w.Title)
	w.SetResizable(w.Resizable)
	wl.WlSurfaceCommit(w.surface)

	for i := 0; i < 10 && !w.configured; i++ {
		wl.WlDisplayRoundtrip(w.display)
	}

	w.eglDisplay = wl.EglGetDisplay(w.display)
	if w.eglDisplay == 0 {
		return fmt.Errorf("failed to get EGL display")
	}
	if !wl.EglInitialize(w.eglDisplay) {
		return fmt.Errorf("failed to initialize EGL")
	}
	if !wl.EglBindAPI(wl.EGLOpenglAPI) {
		return fmt.Errorf("failed to bind OpenGL API in EGL")
	}

	alphaSize := wl.EGLint(0)
	if w.Transparency {
		alphaSize = 8
	}

	cfgAttribs := []wl.EGLint{
		wl.EGLSurfaceType, wl.EGLWindowBit,
		wl.EGLRenderableType, wl.EGLOpenglBit,
		wl.EGLRedSize, 8,
		wl.EGLGreenSize, 8,
		wl.EGLBlueSize, 8,
		wl.EGLAlphaSize, alphaSize,
		wl.EGLDepthSize, 24,
		wl.EGLNone,
	}

	cfg, ok := wl.EglChooseConfig(w.eglDisplay, cfgAttribs)
	if !ok {
		return fmt.Errorf("failed to choose EGL config")
	}
	w.eglConfig = cfg

	if w.GlfwGLMajor != 0 || w.GlfwGLMinor != 0 {
		ctxAttribs := []wl.EGLint{}
		if w.GlfwGLMajor != 0 {
			ctxAttribs = append(ctxAttribs, wl.EGLContextMajorVers, wl.EGLint(w.GlfwGLMajor))
		}
		if w.GlfwGLMinor != 0 {
			ctxAttribs = append(ctxAttribs, wl.EGLContextMinorVers, wl.EGLint(w.GlfwGLMinor))
		}
		if w.GlfwGLMajor >= 3 {
			ctxAttribs = append(ctxAttribs, wl.EGLContextOpenglProfileMask, wl.EGLContextOpenglCompatBit)
		}
		ctxAttribs = append(ctxAttribs, wl.EGLNone)
		w.eglContext = wl.EglCreateContext(w.eglDisplay, w.eglConfig, ctxAttribs)
	}
	if w.eglContext == 0 {
		w.eglContext = wl.EglCreateContext(w.eglDisplay, w.eglConfig, []wl.EGLint{wl.EGLNone})
	}
	if w.eglContext == 0 {
		return fmt.Errorf("failed to create EGL context")
	}

	w.eglWindow = wl.WlEglWindowCreate(w.surface, int32(w.Width), int32(w.Height))
	if w.eglWindow == 0 {
		return fmt.Errorf("failed to create wl_egl_window")
	}

	w.eglSurface = wl.EglCreateWindowSurface(w.eglDisplay, w.eglConfig, w.eglWindow)
	if w.eglSurface == 0 {
		return fmt.Errorf("failed to create EGL window surface")
	}

	wl.WlDisplayFlush(w.display)
	return nil
}

func (w *Window) ResizingCallback(inputFunc func(*Window, int, int)) {
	w.resizeCallback = inputFunc
}

func (w *Window) SetResizable(resizable bool) {
	w.Resizable = resizable
	if w.xdgToplevel == 0 {
		return
	}
	if resizable {
		wl.XdgToplevelSetMinSize(w.xdgToplevel, 0, 0)
		wl.XdgToplevelSetMaxSize(w.xdgToplevel, 0, 0)
	} else {
		wl.XdgToplevelSetMinSize(w.xdgToplevel, int32(w.Width), int32(w.Height))
		wl.XdgToplevelSetMaxSize(w.xdgToplevel, int32(w.Width), int32(w.Height))
	}
	if w.surface != 0 {
		wl.WlSurfaceCommit(w.surface)
	}
	if w.display != 0 {
		wl.WlDisplayFlush(w.display)
	}
}

func (w *Window) SetTransparency(opacity float32) {
}

func (w *Window) SetTitle(title string) {
	w.Title = title
	if w.xdgToplevel == 0 {
		return
	}
	wl.XdgToplevelSetTitle(w.xdgToplevel, title)
	if w.display != 0 {
		wl.WlDisplayFlush(w.display)
	}
}

func (w *Window) SetIcon(icon image.Image) {
	if icon == nil || w.iconManager == 0 || w.shm == 0 || w.xdgToplevel == 0 || w.surface == 0 {
		return
	}

	width, height, rgba := iconPixels(icon)
	if width == 0 || height == 0 {
		return
	}
	size := width
	if height > size {
		size = height
	}
	maxInt := int(^uint(0) >> 1)
	maxInt32 := int(^uint32(0) >> 1)
	if size > maxInt/4/size || size > maxInt32/4/size {
		return
	}

	squareRGBA := make([]byte, size*size*4)
	offsetX, offsetY := (size-width)/2, (size-height)/2
	for y := 0; y < height; y++ {
		src := y * width * 4
		dst := ((y+offsetY)*size + offsetX) * 4
		copy(squareRGBA[dst:dst+width*4], rgba[src:src+width*4])
	}

	argb := make([]byte, len(squareRGBA))
	for i := 0; i < len(squareRGBA); i += 4 {
		r, g, b, a := squareRGBA[i], squareRGBA[i+1], squareRGBA[i+2], squareRGBA[i+3]
		binary.NativeEndian.PutUint32(argb[i:], uint32(a)<<24|uint32(r)<<16|uint32(g)<<8|uint32(b))
	}

	buffer, memory, err := wl.WlShmCreateBuffer(w.shm, int32(size), int32(size), argb)
	if err != nil {
		return
	}
	iconProxy := wl.WlXdgToplevelIconManagerCreateIcon(w.iconManager)
	if iconProxy == 0 {
		wl.WlBufferDestroy(buffer)
		wl.WlDisplayRoundtrip(w.display)
		syscall.Munmap(memory)
		return
	}

	wl.WlXdgToplevelIconAddBuffer(iconProxy, buffer, 1)
	wl.WlXdgToplevelIconManagerSetIcon(w.iconManager, w.xdgToplevel, iconProxy)
	wl.WlSurfaceCommit(w.surface)
	w.iconResources = append(w.iconResources, waylandIconResource{
		icon:   iconProxy,
		buffer: buffer,
		memory: memory,
	})
	wl.WlDisplayFlush(w.display)
	if len(w.iconResources) > 1 {
		wl.WlDisplayRoundtrip(w.display)
		previous := w.iconResources[:len(w.iconResources)-1]
		current := w.iconResources[len(w.iconResources)-1]
		for _, resource := range previous {
			wl.WlXdgToplevelIconDestroy(resource.icon)
			wl.WlBufferDestroy(resource.buffer)
		}
		wl.WlDisplayFlush(w.display)
		wl.WlDisplayRoundtrip(w.display)
		for _, resource := range previous {
			syscall.Munmap(resource.memory)
		}
		w.iconResources = []waylandIconResource{current}
	}
}

func (w *Window) SetSize(width, height int) {
	w.Width = width
	w.Height = height
	if w.display == 0 {
		return
	}
	if !w.Resizable {
		w.SetResizable(false)
	}
	if w.eglWindow != 0 {
		wl.WlEglWindowResize(w.eglWindow, int32(width), int32(height), 0, 0)
	}
	if w.surface != 0 {
		wl.WlSurfaceCommit(w.surface)
	}
	wl.WlDisplayFlush(w.display)
}

func (w *Window) GetSize() (int, int) {
	return w.Width, w.Height
}

func (w *Window) KeyDown(keysym uintptr) bool {
	if w.display == 0 || keysym == 0 {
		return false
	}
	sym := uint32(keysym)
	if w.pressedSyms[sym] > 0 {
		if w.stickyKeys {
			delete(w.stickyPressed, sym)
		}
		return true
	}
	if w.stickyKeys && w.stickyPressed[sym] {
		delete(w.stickyPressed, sym)
		return true
	}
	return false
}

func (w *Window) CursorPosition() (int32, int32) {
	return int32(w.pointerX), int32(w.pointerY)
}

func (w *Window) MouseButtonDown(button int) bool {
	if button < 0 || button > 2 {
		return false
	}
	return w.pressedButtons&(1<<button) != 0
}

func (w *Window) SetStickyKeys(enabled bool) {
	w.stickyKeys = enabled
	if !enabled {
		clear(w.stickyPressed)
	}
}

func (w *Window) SetCursorDisabled(disabled bool) {
	w.cursorDisabled = disabled
	if w.pointer == 0 || w.pointerEnterSerial == 0 {
		return
	}
	if disabled {
		wl.WlPointerSetCursor(w.pointer, w.pointerEnterSerial, 0, 0, 0)
		wl.WlDisplayFlush(w.display)
	}
}

func (w *Window) Close() bool {
	return w.shouldClose
}

func (w *Window) HandleEvents() {
	if w.display == 0 {
		return
	}

	for wl.WlDisplayPrepareRead(w.display) != 0 {
		if wl.WlDisplayDispatchPending(w.display) < 0 {
			w.shouldClose = true
			return
		}
	}

	wl.WlDisplayFlush(w.display)

	fd := wl.WlDisplayGetFd(w.display)
	pfd := []unix.PollFd{{Fd: fd, Events: unix.POLLIN}}
	n, err := unix.Poll(pfd, 0)
	if err == nil && n > 0 && pfd[0].Revents&unix.POLLIN != 0 {
		if wl.WlDisplayReadEvents(w.display) < 0 {
			w.shouldClose = true
			return
		}
		if wl.WlDisplayDispatchPending(w.display) < 0 {
			w.shouldClose = true
			return
		}
	} else {
		wl.WlDisplayCancelRead(w.display)
	}
}

// DispatchFirstFrameEvent is a no-op outside the browser.
func DispatchFirstFrameEvent() {}

func (w *Window) UpdateBuffers() {
	if w.eglDisplay != 0 && w.eglSurface != 0 {
		wl.EglSwapBuffers(w.eglDisplay, w.eglSurface)
	}
}

func (w *Window) ShouldClearAfterPresent() bool {
	return true
}

func (w *Window) ContextCurrent() {
	if w.eglDisplay != 0 && w.eglSurface != 0 && w.eglContext != 0 {
		wl.EglMakeCurrent(w.eglDisplay, w.eglSurface, w.eglSurface, w.eglContext)
		if !w.swapIntervalSet {
			w.swapIntervalSet = true
			wl.EglSwapInterval(w.eglDisplay, 0)
		}
	}
}

func (w *Window) UnsetContext() {
	if w.eglDisplay != 0 {
		wl.EglMakeCurrent(w.eglDisplay, 0, 0, 0)
	}
}

func (w *Window) Destroy() {
	if w.id != 0 {
		unregisterWindow(w.id)
		w.id = 0
	}
	if w.iconManager != 0 && w.xdgToplevel != 0 && w.surface != 0 {
		wl.WlXdgToplevelIconManagerSetIcon(w.iconManager, w.xdgToplevel, 0)
		wl.WlSurfaceCommit(w.surface)
		wl.WlDisplayRoundtrip(w.display)
	}
	for _, resource := range w.iconResources {
		wl.WlXdgToplevelIconDestroy(resource.icon)
		wl.WlBufferDestroy(resource.buffer)
	}
	if len(w.iconResources) > 0 {
		wl.WlDisplayFlush(w.display)
		wl.WlDisplayRoundtrip(w.display)
		for _, resource := range w.iconResources {
			syscall.Munmap(resource.memory)
		}
		w.iconResources = nil
	}
	if w.iconManager != 0 {
		wl.WlXdgToplevelIconManagerDestroy(w.iconManager)
		w.iconManager = 0
	}
	if w.shm != 0 {
		wl.WlProxyDestroy(w.shm)
		w.shm = 0
	}
	if w.eglDisplay != 0 {
		wl.EglMakeCurrent(w.eglDisplay, 0, 0, 0)
		if w.eglSurface != 0 {
			wl.EglDestroySurface(w.eglDisplay, w.eglSurface)
			w.eglSurface = 0
		}
		if w.eglContext != 0 {
			wl.EglDestroyContext(w.eglDisplay, w.eglContext)
			w.eglContext = 0
		}
		wl.EglTerminate(w.eglDisplay)
		w.eglDisplay = 0
	}
	if w.eglWindow != 0 {
		wl.WlEglWindowDestroy(w.eglWindow)
		w.eglWindow = 0
	}
	if w.xdgToplevel != 0 {
		wl.XdgToplevelDestroy(w.xdgToplevel)
		w.xdgToplevel = 0
	}
	if w.xdgSurface != 0 {
		wl.XdgSurfaceDestroy(w.xdgSurface)
		w.xdgSurface = 0
	}
	if w.surface != 0 {
		wl.WlSurfaceDestroy(w.surface)
		w.surface = 0
	}
	if w.keyboard != 0 {
		wl.WlKeyboardRelease(w.keyboard)
		w.keyboard = 0
	}
	if w.pointer != 0 {
		wl.WlPointerRelease(w.pointer)
		w.pointer = 0
	}
	if w.seat != 0 {
		wl.WlSeatRelease(w.seat)
		w.seat = 0
	}
	if w.wmBase != 0 {
		wl.XdgWmBaseDestroy(w.wmBase)
		w.wmBase = 0
	}
	if w.compositor != 0 {
		wl.WlProxyDestroy(w.compositor)
		w.compositor = 0
	}
	if w.registry != 0 {
		wl.WlProxyDestroy(w.registry)
		w.registry = 0
	}
	if w.xkbState != 0 {
		wl.XkbStateUnref(w.xkbState)
		w.xkbState = 0
	}
	if w.xkbKeymap != 0 {
		wl.XkbKeymapUnref(w.xkbKeymap)
		w.xkbKeymap = 0
	}
	if w.xkbCtx != 0 {
		wl.XkbContextUnref(w.xkbCtx)
		w.xkbCtx = 0
	}
	if w.display != 0 {
		wl.WlDisplayDisconnect(w.display)
		w.display = 0
	}
}
