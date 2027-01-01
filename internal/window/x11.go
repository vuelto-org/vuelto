//go:build (linux || freebsd || netbsd) && x11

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
	"fmt"
	"image"
	"runtime"
	"unsafe"

	x11 "vuelto.pp.ua/internal/window/x11"
)

type Window struct {
	Resizable bool

	GlfwGLMajor int
	GlfwGLMinor int
	GlfwWindow  x11.XWindow

	Title        string
	Width        int
	Height       int
	Transparency bool

	display         x11.XDisplay
	screen          int32
	window          x11.XWindow
	colormap        x11.XColormap
	context         x11.GLXContext
	wmDeleteWindow  x11.XAtom
	shouldClose     bool
	swapIntervalSet bool
	resizeCallback  func(*Window, int, int)
	stickyKeys      bool
	stickyPressed   map[uint8]bool
	cursorDisabled  bool
	hiddenCursor    x11.XCursor
}

var x11BackendInit bool

func InitWindow() (*Window, error) {
	if !x11BackendInit {
		runtime.LockOSThread()

		if err := x11.InitX11(); err != nil {
			return nil, err
		}
		x11.XInitThreads()
		x11BackendInit = true
	}

	display := x11.XOpenDisplay("")
	if display == 0 {
		return nil, fmt.Errorf("failed to open X11 display")
	}

	return &Window{
		display: display,
		screen:  x11.XDefaultScreen(display),
	}, nil
}

func (w *Window) Create() error {
	if w.display == 0 {
		return fmt.Errorf("X11 display not initialized")
	}

	alphaSize := int32(0)
	if w.Transparency {
		alphaSize = 8
	}

	fbAttribs := []int32{
		x11.GLX_X_RENDERABLE, x11.XTrue,
		x11.GLX_DRAWABLE_TYPE, x11.GLX_WINDOW_BIT,
		x11.GLX_RENDER_TYPE, x11.GLX_RGBA_BIT,
		x11.GLX_X_VISUAL_TYPE, x11.GLX_TRUE_COLOR,
		x11.GLX_RED_SIZE, 8,
		x11.GLX_GREEN_SIZE, 8,
		x11.GLX_BLUE_SIZE, 8,
		x11.GLX_ALPHA_SIZE, alphaSize,
		x11.GLX_DEPTH_SIZE, 24,
		x11.GLX_DOUBLEBUFFER, x11.XTrue, x11.XNone,
	}

	configs := x11.GLXChooseFBConfig(w.display, w.screen, fbAttribs)
	if len(configs) == 0 {
		return fmt.Errorf("failed to find matching GLX FBConfig")
	}

	chosenConfig := configs[0]
	var vinfo *x11.XVisualInfo
	if w.Transparency {
		for _, cfg := range configs {
			vi := x11.GLXGetVisualFromFBConfig(w.display, cfg)
			if vi != nil && vi.Depth == 32 {
				chosenConfig = cfg
				vinfo = vi
				break
			}
		}
	}
	if vinfo == nil {
		vinfo = x11.GLXGetVisualFromFBConfig(w.display, chosenConfig)
	}
	if vinfo == nil {
		return fmt.Errorf("failed to get XVisualInfo from GLX FBConfig")
	}

	root := x11.XRootWindow(w.display, w.screen)
	w.colormap = x11.XCreateColormap(w.display, root, vinfo.Visual, x11.XAllocNone)

	swa := x11.XSetWindowAttributes{
		Colormap:    w.colormap,
		BorderPixel: 0,
		EventMask: x11.XStructureNotifyMask |
			x11.XExposureMask |
			x11.XKeyPressMask |
			x11.XKeyReleaseMask |
			x11.XButtonPressMask |
			x11.XButtonReleaseMask |
			x11.XPointerMotionMask |
			x11.XFocusChangeMask,
	}

	width := uint32(w.Width)
	if width == 0 {
		width = 1
	}
	height := uint32(w.Height)
	if height == 0 {
		height = 1
	}

	w.window = x11.XCreateWindow(
		w.display,
		root,
		0, 0,
		width, height,
		0,
		vinfo.Depth,
		x11.XInputOutput,
		vinfo.Visual,
		x11.XCWBorderPixel|x11.XCWColormap|x11.XCWEventMask,
		&swa,
	)
	if w.window == 0 {
		return fmt.Errorf("failed to create X11 window")
	}

	w.wmDeleteWindow = x11.XInternAtom(w.display, "WM_DELETE_WINDOW", false)
	if w.wmDeleteWindow != 0 {
		x11.XSetWMProtocols(w.display, w.window, []x11.XAtom{w.wmDeleteWindow})
	}

	w.SetTitle(w.Title)
	w.SetResizable(w.Resizable)

	if x11.GLXHasCreateContextAttribsARB() && (w.GlfwGLMajor != 0 || w.GlfwGLMinor != 0) {
		ctxAttribs := []int32{}
		if w.GlfwGLMajor != 0 {
			ctxAttribs = append(ctxAttribs, x11.GLX_CONTEXT_MAJOR_VERSION_ARB, int32(w.GlfwGLMajor))
		}
		if w.GlfwGLMinor != 0 {
			ctxAttribs = append(ctxAttribs, x11.GLX_CONTEXT_MINOR_VERSION_ARB, int32(w.GlfwGLMinor))
		}
		if w.GlfwGLMajor >= 3 {
			ctxAttribs = append(ctxAttribs, x11.GLX_CONTEXT_PROFILE_MASK_ARB, x11.GLX_CONTEXT_COMPATIBILITY_PROFILE_BIT_ARB)
		}
		ctxAttribs = append(ctxAttribs, x11.XNone)
		w.context = x11.GLXCreateContextAttribsARB(w.display, chosenConfig, 0, true, ctxAttribs)
	}
	if w.context == 0 {
		w.context = x11.GLXCreateNewContext(w.display, chosenConfig, x11.GLX_RGBA_TYPE, 0, true)
	}
	if w.context == 0 {
		w.context = x11.GLXCreateContext(w.display, vinfo, 0, true)
	}
	if w.context == 0 {
		return fmt.Errorf("failed to create GLX context")
	}

	x11.XMapWindow(w.display, w.window)
	x11.XFlush(w.display)
	return nil
}

func (w *Window) ResizingCallback(inputFunc func(*Window, int, int)) {
	w.resizeCallback = inputFunc
}

func (w *Window) SetResizable(resizable bool) {
	w.Resizable = resizable
	if w.display == 0 || w.window == 0 {
		return
	}

	var hints x11.XSizeHints
	if !resizable {
		hints.Flags = x11.XPMinSize | x11.XPMaxSize
		hints.MinWidth = int32(w.Width)
		hints.MinHeight = int32(w.Height)
		hints.MaxWidth = int32(w.Width)
		hints.MaxHeight = int32(w.Height)
	}
	x11.XSetWMNormalHints(w.display, w.window, &hints)
	x11.XFlush(w.display)
}

func (w *Window) SetTransparency(opacity float32) {
	if w.display == 0 || w.window == 0 {
		return
	}

	atom := x11.XInternAtom(w.display, "_NET_WM_WINDOW_OPACITY", false)
	if atom == 0 {
		return
	}

	if opacity >= 1.0 {
		x11.XDeleteProperty(w.display, w.window, atom)
		x11.XFlush(w.display)
		return
	}
	if opacity < 0 {
		opacity = 0
	}

	val := uint(opacity * 0xffffffff)
	x11.XChangeProperty(w.display, w.window, atom, x11.XACardinal, 32, x11.XPropModeReplace, unsafe.Pointer(&val), 1)
	x11.XFlush(w.display)
}

func (w *Window) SetTitle(title string) {
	w.Title = title
	if w.display == 0 || w.window == 0 {
		return
	}

	x11.XStoreName(w.display, w.window, title)

	netWMName := x11.XInternAtom(w.display, "_NET_WM_NAME", false)
	utf8String := x11.XInternAtom(w.display, "UTF8_STRING", false)
	if netWMName != 0 && utf8String != 0 {
		var ptr unsafe.Pointer
		if len(title) > 0 {
			b := []byte(title)
			ptr = unsafe.Pointer(&b[0])
		}
		x11.XChangeProperty(w.display, w.window, netWMName, utf8String, 8, x11.XPropModeReplace, ptr, int32(len(title)))
	}
	x11.XFlush(w.display)
}

func (w *Window) SetIcon(icon image.Image) {
	if w.display == 0 || w.window == 0 || icon == nil {
		return
	}
	width, height, pixels := iconPixels(icon)
	if width == 0 || height == 0 {
		return
	}

	data := make([]uint, 2+width*height)
	data[0] = uint(width)
	data[1] = uint(height)
	for i := 0; i < width*height; i++ {
		r, g, b, a := pixels[i*4], pixels[i*4+1], pixels[i*4+2], pixels[i*4+3]
		data[i+2] = uint(a)<<24 | uint(r)<<16 | uint(g)<<8 | uint(b)
	}

	atom := x11.XInternAtom(w.display, "_NET_WM_ICON", false)
	if atom == 0 {
		return
	}
	x11.XChangeProperty(w.display, w.window, atom, x11.XACardinal, 32, x11.XPropModeReplace, unsafe.Pointer(&data[0]), int32(len(data)))
	runtime.KeepAlive(data)
	x11.XFlush(w.display)
}

func (w *Window) SetSize(width, height int) {
	w.Width = width
	w.Height = height
	if w.display == 0 || w.window == 0 {
		return
	}

	if !w.Resizable {
		w.SetResizable(false)
	}
	x11.XResizeWindow(w.display, w.window, uint32(width), uint32(height))
	x11.XFlush(w.display)
}

func (w *Window) GetSize() (int, int) {
	if w.display == 0 || w.window == 0 {
		return w.Width, w.Height
	}
	if attrs, ok := x11.XGetWindowAttributes(w.display, w.window); ok {
		return int(attrs.Width), int(attrs.Height)
	}
	return w.Width, w.Height
}

func (w *Window) KeyDown(keysym uintptr) bool {
	if w.display == 0 || w.window == 0 || keysym == 0 {
		return false
	}
	keycode := x11.XKeysymToKeycode(w.display, keysym)
	if keycode == 0 {
		return false
	}
	keys, ok := x11.XQueryKeymap(w.display)
	if ok && keys[keycode/8]&(1<<(keycode%8)) != 0 {
		if w.stickyKeys {
			delete(w.stickyPressed, keycode)
		}
		return true
	}
	if w.stickyKeys && w.stickyPressed[keycode] {
		delete(w.stickyPressed, keycode)
		return true
	}
	return false
}

func (w *Window) CursorPosition() (int32, int32) {
	if w.display == 0 || w.window == 0 {
		return 0, 0
	}
	_, _, _, _, x, y, _, ok := x11.XQueryPointer(w.display, w.window)
	if !ok {
		return 0, 0
	}
	return x, y
}

func (w *Window) MouseButtonDown(button int) bool {
	var bit uint32
	switch button {
	case 0:
		bit = 1 << 8
	case 1:
		bit = 1 << 10
	case 2:
		bit = 1 << 9
	default:
		return false
	}
	if w.display == 0 || w.window == 0 {
		return false
	}
	_, _, _, _, _, _, mask, ok := x11.XQueryPointer(w.display, w.window)
	return ok && mask&bit != 0
}

func (w *Window) SetStickyKeys(enabled bool) {
	w.stickyKeys = enabled
	if !enabled {
		w.stickyPressed = nil
	} else if w.stickyPressed == nil {
		w.stickyPressed = make(map[uint8]bool)
	}
}

func (w *Window) SetCursorDisabled(disabled bool) {
	if w.display == 0 || w.window == 0 || w.cursorDisabled == disabled {
		return
	}

	if disabled {
		if w.hiddenCursor == 0 {
			w.hiddenCursor = x11.XCreateInvisibleCursor(w.display, x11.XDrawable(w.window))
		}
		if w.hiddenCursor == 0 {
			return
		}
		x11.XDefineCursor(w.display, w.window, w.hiddenCursor)
		if x11.XGrabPointer(w.display, w.window, true,
			x11.XPointerMotionMask|x11.XButtonPressMask|x11.XButtonReleaseMask,
			1, 1, 0, w.hiddenCursor, 0) != x11.XGrabSuccess {
			x11.XUndefineCursor(w.display, w.window)
			x11.XFlush(w.display)
			return
		}
		w.cursorDisabled = true
	} else {
		x11.XUngrabPointer(w.display, 0)
		x11.XUndefineCursor(w.display, w.window)
		w.cursorDisabled = false
	}
	x11.XFlush(w.display)
}

func (w *Window) Close() bool {
	return w.shouldClose
}

func (w *Window) HandleEvents() {
	if w.display == 0 {
		return
	}

	var ev x11.XEvent
	for x11.XPending(w.display) > 0 {
		x11.XNextEvent(w.display, &ev)
		switch ev.Type() {
		case x11.XClientMessage:
			cm := ev.ClientMessage()
			if w.wmDeleteWindow != 0 && x11.XAtom(cm.DataL()[0]) == w.wmDeleteWindow {
				w.shouldClose = true
			}
		case x11.XConfigureNotify:
			cfg := ev.Configure()
			newW, newH := int(cfg.Width), int(cfg.Height)
			if newW != w.Width || newH != w.Height {
				w.Width = newW
				w.Height = newH
				if w.resizeCallback != nil {
					w.resizeCallback(w, newW, newH)
				}
			}
		case x11.XKeyPress:
			if w.stickyKeys {
				if w.stickyPressed == nil {
					w.stickyPressed = make(map[uint8]bool)
				}
				w.stickyPressed[uint8(ev.Key().Keycode)] = true
			}
		}
	}
}

// DispatchFirstFrameEvent is a no-op outside the browser.
func DispatchFirstFrameEvent() {}

func (w *Window) UpdateBuffers() {
	if w.display != 0 && w.window != 0 {
		x11.GLXSwapBuffers(w.display, x11.GLXDrawable(w.window))
	}
}

func (w *Window) ShouldClearAfterPresent() bool {
	return true
}

func (w *Window) ContextCurrent() {
	if w.display != 0 && w.window != 0 && w.context != 0 {
		x11.GLXMakeCurrent(w.display, x11.GLXDrawable(w.window), w.context)
		if !w.swapIntervalSet {
			w.swapIntervalSet = true
			if !x11.GLXSwapIntervalEXT(w.display, x11.GLXDrawable(w.window), 0) {
				if _, ok := x11.GLXSwapIntervalMESA(0); !ok {
					x11.GLXSwapIntervalSGI(0)
				}
			}
		}
	}
}

func (w *Window) UnsetContext() {
	if w.display != 0 {
		x11.GLXMakeCurrent(w.display, 0, 0)
	}
}

func (w *Window) Destroy() {
	if w.display == 0 {
		return
	}
	if w.cursorDisabled {
		w.SetCursorDisabled(false)
	}
	if w.hiddenCursor != 0 {
		x11.XFreeCursor(w.display, w.hiddenCursor)
		w.hiddenCursor = 0
	}
	x11.GLXMakeCurrent(w.display, 0, 0)
	if w.context != 0 {
		x11.GLXDestroyContext(w.display, w.context)
		w.context = 0
	}
	if w.window != 0 {
		x11.XDestroyWindow(w.display, w.window)
		w.window = 0
	}
	if w.colormap != 0 {
		x11.XFreeColormap(w.display, w.colormap)
		w.colormap = 0
	}
	x11.XCloseDisplay(w.display)
	w.display = 0
}
