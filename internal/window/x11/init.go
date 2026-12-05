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

package x11

import (
	"fmt"
	"github.com/ebitengine/purego"
	"os"
	"unsafe"
)

func xStr(s string) *uint8 {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return &b[0]
}

func xGoString(p *uint8) string {
	if p == nil {
		return ""
	}
	length := 0
	for ptr := p; *ptr != 0; ptr = (*uint8)(unsafe.Pointer(uintptr(unsafe.Pointer(ptr)) + 1)) {
		length++
	}
	return unsafe.String(p, length)
}

func openFirstLibrary(envVars []string, defaults []string) (uintptr, error) {
	for _, env := range envVars {
		if path := os.Getenv(env); path != "" {
			if _, err := os.Stat(path); err != nil {
				return 0, fmt.Errorf("%s set to %s, but file does not exist: %w", env, path, err)
			}
			return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		}
	}

	var lastErr error
	for _, candidate := range defaults {
		handle, err := purego.Dlopen(candidate, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return handle, nil
		}
		lastErr = err
	}
	return 0, lastErr
}

func resolveGLXProc(libGL uintptr, name string) uintptr {
	cname := xStr(name)
	if cGLXGetProcAddressARB != nil {
		if ptr := cGLXGetProcAddressARB(cname); ptr != 0 {
			return ptr
		}
	}
	if cGLXGetProcAddress != nil {
		if ptr := cGLXGetProcAddress(cname); ptr != 0 {
			return ptr
		}
	}
	if ptr, err := purego.Dlsym(libGL, name); err == nil {
		return ptr
	}
	return 0
}

func InitX11() error {
	x11Mu.Lock()
	defer x11Mu.Unlock()

	if x11Initialized {
		return nil
	}

	libX11, err := openFirstLibrary(
		[]string{"VUELTO_X11_PATH"},
		[]string{"libX11.so.6", "libX11.so"},
	)
	if err != nil {
		return fmt.Errorf("failed to load X11 library: %w", err)
	}

	libGL, err := openFirstLibrary(
		[]string{"VUELTO_GLX_PATH", "VUELTO_OPENGL_PATH"},
		[]string{"libGL.so.1", "libGLX.so.0", "libGL.so"},
	)
	if err != nil {
		return fmt.Errorf("failed to load GLX/OpenGL library: %w", err)
	}

	registerX11Funcs(libX11)
	registerGLXFuncs(libGL)

	x11Initialized = true
	return nil
}

func registerX11Funcs(libX11 uintptr) {
	purego.RegisterLibFunc(&cXInitThreads, libX11, "XInitThreads")
	purego.RegisterLibFunc(&cXOpenDisplay, libX11, "XOpenDisplay")
	purego.RegisterLibFunc(&cXCloseDisplay, libX11, "XCloseDisplay")
	purego.RegisterLibFunc(&cXDefaultScreen, libX11, "XDefaultScreen")
	purego.RegisterLibFunc(&cXDefaultRootWindow, libX11, "XDefaultRootWindow")
	purego.RegisterLibFunc(&cXRootWindow, libX11, "XRootWindow")
	purego.RegisterLibFunc(&cXDefaultVisual, libX11, "XDefaultVisual")
	purego.RegisterLibFunc(&cXDefaultDepth, libX11, "XDefaultDepth")
	purego.RegisterLibFunc(&cXDefaultColormap, libX11, "XDefaultColormap")
	purego.RegisterLibFunc(&cXDisplayWidth, libX11, "XDisplayWidth")
	purego.RegisterLibFunc(&cXDisplayHeight, libX11, "XDisplayHeight")
	purego.RegisterLibFunc(&cXFlush, libX11, "XFlush")
	purego.RegisterLibFunc(&cXSync, libX11, "XSync")
	purego.RegisterLibFunc(&cXFree, libX11, "XFree")
	purego.RegisterLibFunc(&cXSetErrorHandler, libX11, "XSetErrorHandler")
	purego.RegisterLibFunc(&cXGetErrorText, libX11, "XGetErrorText")

	purego.RegisterLibFunc(&cXMatchVisualInfo, libX11, "XMatchVisualInfo")
	purego.RegisterLibFunc(&cXGetVisualInfo, libX11, "XGetVisualInfo")
	purego.RegisterLibFunc(&cXCreateColormap, libX11, "XCreateColormap")
	purego.RegisterLibFunc(&cXFreeColormap, libX11, "XFreeColormap")

	purego.RegisterLibFunc(&cXCreateWindow, libX11, "XCreateWindow")
	purego.RegisterLibFunc(&cXCreateSimpleWindow, libX11, "XCreateSimpleWindow")
	purego.RegisterLibFunc(&cXDestroyWindow, libX11, "XDestroyWindow")
	purego.RegisterLibFunc(&cXMapWindow, libX11, "XMapWindow")
	purego.RegisterLibFunc(&cXMapRaised, libX11, "XMapRaised")
	purego.RegisterLibFunc(&cXUnmapWindow, libX11, "XUnmapWindow")
	purego.RegisterLibFunc(&cXRaiseWindow, libX11, "XRaiseWindow")
	purego.RegisterLibFunc(&cXResizeWindow, libX11, "XResizeWindow")
	purego.RegisterLibFunc(&cXMoveResizeWindow, libX11, "XMoveResizeWindow")
	purego.RegisterLibFunc(&cXGetWindowAttributes, libX11, "XGetWindowAttributes")
	purego.RegisterLibFunc(&cXGetGeometry, libX11, "XGetGeometry")
	purego.RegisterLibFunc(&cXChangeWindowAttributes, libX11, "XChangeWindowAttributes")

	purego.RegisterLibFunc(&cXInternAtom, libX11, "XInternAtom")
	purego.RegisterLibFunc(&cXStoreName, libX11, "XStoreName")
	purego.RegisterLibFunc(&cXSetIconName, libX11, "XSetIconName")
	purego.RegisterLibFunc(&cXSetWMName, libX11, "XSetWMName")
	purego.RegisterLibFunc(&cXStringListToTextProperty, libX11, "XStringListToTextProperty")
	purego.RegisterLibFunc(&cXutf8TextListToTextProperty, libX11, "Xutf8TextListToTextProperty")
	purego.RegisterLibFunc(&cXutf8SetWMProperties, libX11, "Xutf8SetWMProperties")
	purego.RegisterLibFunc(&cXSetWMProperties, libX11, "XSetWMProperties")
	purego.RegisterLibFunc(&cXAllocSizeHints, libX11, "XAllocSizeHints")
	purego.RegisterLibFunc(&cXGetWMNormalHints, libX11, "XGetWMNormalHints")
	purego.RegisterLibFunc(&cXSetWMNormalHints, libX11, "XSetWMNormalHints")
	purego.RegisterLibFunc(&cXAllocWMHints, libX11, "XAllocWMHints")
	purego.RegisterLibFunc(&cXSetWMHints, libX11, "XSetWMHints")
	purego.RegisterLibFunc(&cXAllocClassHint, libX11, "XAllocClassHint")
	purego.RegisterLibFunc(&cXSetClassHint, libX11, "XSetClassHint")
	purego.RegisterLibFunc(&cXSetWMProtocols, libX11, "XSetWMProtocols")
	purego.RegisterLibFunc(&cXGetWMProtocols, libX11, "XGetWMProtocols")
	purego.RegisterLibFunc(&cXChangeProperty, libX11, "XChangeProperty")
	purego.RegisterLibFunc(&cXGetWindowProperty, libX11, "XGetWindowProperty")
	purego.RegisterLibFunc(&cXDeleteProperty, libX11, "XDeleteProperty")

	purego.RegisterLibFunc(&cXSelectInput, libX11, "XSelectInput")
	purego.RegisterLibFunc(&cXCreateBitmapFromData, libX11, "XCreateBitmapFromData")
	purego.RegisterLibFunc(&cXCreatePixmapCursor, libX11, "XCreatePixmapCursor")
	purego.RegisterLibFunc(&cXFreePixmap, libX11, "XFreePixmap")
	purego.RegisterLibFunc(&cXFreeCursor, libX11, "XFreeCursor")
	purego.RegisterLibFunc(&cXDefineCursor, libX11, "XDefineCursor")
	purego.RegisterLibFunc(&cXUndefineCursor, libX11, "XUndefineCursor")
	purego.RegisterLibFunc(&cXGrabPointer, libX11, "XGrabPointer")
	purego.RegisterLibFunc(&cXUngrabPointer, libX11, "XUngrabPointer")
	purego.RegisterLibFunc(&cXKeysymToKeycode, libX11, "XKeysymToKeycode")
	purego.RegisterLibFunc(&cXQueryKeymap, libX11, "XQueryKeymap")
	purego.RegisterLibFunc(&cXQueryPointer, libX11, "XQueryPointer")
	purego.RegisterLibFunc(&cXPending, libX11, "XPending")
	purego.RegisterLibFunc(&cXEventsQueued, libX11, "XEventsQueued")
	purego.RegisterLibFunc(&cXNextEvent, libX11, "XNextEvent")
	purego.RegisterLibFunc(&cXPeekEvent, libX11, "XPeekEvent")
	purego.RegisterLibFunc(&cXCheckWindowEvent, libX11, "XCheckWindowEvent")
	purego.RegisterLibFunc(&cXCheckTypedEvent, libX11, "XCheckTypedEvent")
	purego.RegisterLibFunc(&cXCheckTypedWindowEvent, libX11, "XCheckTypedWindowEvent")
	purego.RegisterLibFunc(&cXCheckMaskEvent, libX11, "XCheckMaskEvent")
	purego.RegisterLibFunc(&cXSendEvent, libX11, "XSendEvent")
	purego.RegisterLibFunc(&cXFilterEvent, libX11, "XFilterEvent")
	purego.RegisterLibFunc(&cXConnectionNumber, libX11, "XConnectionNumber")
}

func registerGLXFuncs(libGL uintptr) {
	purego.RegisterLibFunc(&cGLXQueryExtension, libGL, "glXQueryExtension")
	purego.RegisterLibFunc(&cGLXQueryVersion, libGL, "glXQueryVersion")
	purego.RegisterLibFunc(&cGLXQueryExtensionsString, libGL, "glXQueryExtensionsString")
	purego.RegisterLibFunc(&cGLXGetClientString, libGL, "glXGetClientString")
	purego.RegisterLibFunc(&cGLXQueryServerString, libGL, "glXQueryServerString")
	purego.RegisterLibFunc(&cGLXGetProcAddress, libGL, "glXGetProcAddress")
	purego.RegisterLibFunc(&cGLXGetProcAddressARB, libGL, "glXGetProcAddressARB")
	purego.RegisterLibFunc(&cGLXChooseVisual, libGL, "glXChooseVisual")
	purego.RegisterLibFunc(&cGLXGetConfig, libGL, "glXGetConfig")
	purego.RegisterLibFunc(&cGLXChooseFBConfig, libGL, "glXChooseFBConfig")
	purego.RegisterLibFunc(&cGLXGetFBConfigs, libGL, "glXGetFBConfigs")
	purego.RegisterLibFunc(&cGLXGetFBConfigAttrib, libGL, "glXGetFBConfigAttrib")
	purego.RegisterLibFunc(&cGLXGetVisualFromFBConfig, libGL, "glXGetVisualFromFBConfig")
	purego.RegisterLibFunc(&cGLXCreateWindow, libGL, "glXCreateWindow")
	purego.RegisterLibFunc(&cGLXDestroyWindow, libGL, "glXDestroyWindow")
	purego.RegisterLibFunc(&cGLXCreateContext, libGL, "glXCreateContext")
	purego.RegisterLibFunc(&cGLXCreateNewContext, libGL, "glXCreateNewContext")
	purego.RegisterLibFunc(&cGLXDestroyContext, libGL, "glXDestroyContext")
	purego.RegisterLibFunc(&cGLXMakeCurrent, libGL, "glXMakeCurrent")
	purego.RegisterLibFunc(&cGLXMakeContextCurrent, libGL, "glXMakeContextCurrent")
	purego.RegisterLibFunc(&cGLXGetCurrentContext, libGL, "glXGetCurrentContext")
	purego.RegisterLibFunc(&cGLXGetCurrentDrawable, libGL, "glXGetCurrentDrawable")
	purego.RegisterLibFunc(&cGLXGetCurrentReadDrawable, libGL, "glXGetCurrentReadDrawable")
	purego.RegisterLibFunc(&cGLXGetCurrentDisplay, libGL, "glXGetCurrentDisplay")
	purego.RegisterLibFunc(&cGLXIsDirect, libGL, "glXIsDirect")
	purego.RegisterLibFunc(&cGLXSwapBuffers, libGL, "glXSwapBuffers")
	purego.RegisterLibFunc(&cGLXWaitGL, libGL, "glXWaitGL")
	purego.RegisterLibFunc(&cGLXWaitX, libGL, "glXWaitX")

	if ptr := resolveGLXProc(libGL, "glXCreateContextAttribsARB"); ptr != 0 {
		purego.RegisterFunc(&cGLXCreateContextAttribsARB, ptr)
	}
	if ptr := resolveGLXProc(libGL, "glXSwapIntervalEXT"); ptr != 0 {
		purego.RegisterFunc(&cGLXSwapIntervalEXT, ptr)
	}
	if ptr := resolveGLXProc(libGL, "glXSwapIntervalMESA"); ptr != 0 {
		purego.RegisterFunc(&cGLXSwapIntervalMESA, ptr)
	}
	if ptr := resolveGLXProc(libGL, "glXSwapIntervalSGI"); ptr != 0 {
		purego.RegisterFunc(&cGLXSwapIntervalSGI, ptr)
	}
}
