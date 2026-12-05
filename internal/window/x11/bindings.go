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
	"sync"
	"unsafe"
)

var (
	x11Mu          sync.Mutex
	x11Initialized bool

	cXInitThreads       func() int32
	cXOpenDisplay       func(displayName *uint8) XDisplay
	cXCloseDisplay      func(display XDisplay) int32
	cXDefaultScreen     func(display XDisplay) int32
	cXDefaultRootWindow func(display XDisplay) XWindow
	cXRootWindow        func(display XDisplay, screenNumber int32) XWindow
	cXDefaultVisual     func(display XDisplay, screenNumber int32) uintptr
	cXDefaultDepth      func(display XDisplay, screenNumber int32) int32
	cXDefaultColormap   func(display XDisplay, screenNumber int32) XColormap
	cXDisplayWidth      func(display XDisplay, screenNumber int32) int32
	cXDisplayHeight     func(display XDisplay, screenNumber int32) int32
	cXFlush             func(display XDisplay) int32
	cXSync              func(display XDisplay, discard int32) int32
	cXFree              func(data uintptr) int32
	cXSetErrorHandler   func(handler uintptr) uintptr
	cXGetErrorText      func(display XDisplay, code int32, bufferReturn *uint8, length int32) int32

	cXMatchVisualInfo func(display XDisplay, screen, depth, class int32, vinfoReturn *XVisualInfo) int32
	cXGetVisualInfo   func(display XDisplay, vinfoMask int, vinfoTemplate *XVisualInfo, nitemsReturn *int32) *XVisualInfo
	cXCreateColormap  func(display XDisplay, w XWindow, visual uintptr, alloc int32) XColormap
	cXFreeColormap    func(display XDisplay, colormap XColormap) int32

	cXCreateWindow           func(display XDisplay, parent XWindow, x, y int32, width, height, borderWidth uint32, depth int32, class uint32, visual uintptr, valuemask XMask, attributes *XSetWindowAttributes) XWindow
	cXCreateSimpleWindow     func(display XDisplay, parent XWindow, x, y int32, width, height, borderWidth uint32, border, background uint) XWindow
	cXDestroyWindow          func(display XDisplay, w XWindow) int32
	cXMapWindow              func(display XDisplay, w XWindow) int32
	cXMapRaised              func(display XDisplay, w XWindow) int32
	cXUnmapWindow            func(display XDisplay, w XWindow) int32
	cXRaiseWindow            func(display XDisplay, w XWindow) int32
	cXResizeWindow           func(display XDisplay, w XWindow, width, height uint32) int32
	cXMoveResizeWindow       func(display XDisplay, w XWindow, x, y int32, width, height uint32) int32
	cXGetWindowAttributes    func(display XDisplay, w XWindow, windowAttributesReturn *XWindowAttributes) int32
	cXGetGeometry            func(display XDisplay, d XDrawable, rootReturn *XWindow, xReturn, yReturn *int32, widthReturn, heightReturn, borderWidthReturn, depthReturn *uint32) int32
	cXChangeWindowAttributes func(display XDisplay, w XWindow, valuemask XMask, attributes *XSetWindowAttributes) int32

	cXInternAtom                 func(display XDisplay, atomName *uint8, onlyIfExists int32) XAtom
	cXStoreName                  func(display XDisplay, w XWindow, windowName *uint8) int32
	cXSetIconName                func(display XDisplay, w XWindow, iconName *uint8) int32
	cXSetWMName                  func(display XDisplay, w XWindow, textProp *XTextProperty)
	cXStringListToTextProperty   func(list **uint8, count int32, textPropReturn *XTextProperty) int32
	cXutf8TextListToTextProperty func(display XDisplay, list **uint8, count int32, style int32, textPropReturn *XTextProperty) int32
	cXutf8SetWMProperties        func(display XDisplay, w XWindow, windowName, iconName *uint8, argv **uint8, argc int32, normalHints *XSizeHints, wmHints *XWMHints, classHints *XClassHint)
	cXSetWMProperties            func(display XDisplay, w XWindow, windowName, iconName *XTextProperty, argv **uint8, argc int32, normalHints *XSizeHints, wmHints *XWMHints, classHints *XClassHint)
	cXAllocSizeHints             func() *XSizeHints
	cXGetWMNormalHints           func(display XDisplay, w XWindow, hintsReturn *XSizeHints, suppliedReturn *int) int32
	cXSetWMNormalHints           func(display XDisplay, w XWindow, hints *XSizeHints)
	cXAllocWMHints               func() *XWMHints
	cXSetWMHints                 func(display XDisplay, w XWindow, wmHints *XWMHints) int32
	cXAllocClassHint             func() *XClassHint
	cXSetClassHint               func(display XDisplay, w XWindow, classHints *XClassHint) int32
	cXSetWMProtocols             func(display XDisplay, w XWindow, protocols *XAtom, count int32) int32
	cXGetWMProtocols             func(display XDisplay, w XWindow, protocolsReturn **XAtom, countReturn *int32) int32
	cXChangeProperty             func(display XDisplay, w XWindow, property, propType XAtom, format, mode int32, data unsafe.Pointer, nelements int32) int32
	cXGetWindowProperty          func(display XDisplay, w XWindow, property XAtom, longOffset, longLength int, deleteProp int32, reqType XAtom, actualTypeReturn *XAtom, actualFormatReturn *int32, nitemsReturn, bytesAfterReturn *uint, propReturn *unsafe.Pointer) int32
	cXDeleteProperty             func(display XDisplay, w XWindow, property XAtom) int32

	cXSelectInput           func(display XDisplay, w XWindow, eventMask int) int32
	cXCreateBitmapFromData  func(display XDisplay, drawable XDrawable, data *uint8, width, height uint32) XPixmap
	cXCreatePixmapCursor    func(display XDisplay, source, mask XPixmap, foreground, background *XColor, x, y uint32) XCursor
	cXFreePixmap            func(display XDisplay, pixmap XPixmap) int32
	cXFreeCursor            func(display XDisplay, cursor XCursor) int32
	cXDefineCursor          func(display XDisplay, w XWindow, cursor XCursor) int32
	cXUndefineCursor        func(display XDisplay, w XWindow) int32
	cXGrabPointer           func(display XDisplay, w XWindow, ownerEvents int32, eventMask uint32, pointerMode, keyboardMode int32, confineTo XWindow, cursor XCursor, time XTime) int32
	cXUngrabPointer         func(display XDisplay, time XTime) int32
	cXKeysymToKeycode       func(display XDisplay, keysym uintptr) uint8
	cXQueryKeymap           func(display XDisplay, keysReturn *[32]uint8) uintptr
	cXQueryPointer          func(display XDisplay, w XWindow, rootReturn, childReturn *XWindow, rootXReturn, rootYReturn, winXReturn, winYReturn *int32, maskReturn *uint32) int32
	cXPending               func(display XDisplay) int32
	cXEventsQueued          func(display XDisplay, mode int32) int32
	cXNextEvent             func(display XDisplay, eventReturn *XEvent) int32
	cXPeekEvent             func(display XDisplay, eventReturn *XEvent) int32
	cXCheckWindowEvent      func(display XDisplay, w XWindow, eventMask int, eventReturn *XEvent) int32
	cXCheckTypedEvent       func(display XDisplay, eventType int32, eventReturn *XEvent) int32
	cXCheckTypedWindowEvent func(display XDisplay, w XWindow, eventType int32, eventReturn *XEvent) int32
	cXCheckMaskEvent        func(display XDisplay, eventMask int, eventReturn *XEvent) int32
	cXSendEvent             func(display XDisplay, w XWindow, propagate int32, eventMask int, eventSend *XEvent) int32
	cXFilterEvent           func(event *XEvent, w XWindow) int32
	cXConnectionNumber      func(display XDisplay) int32

	cGLXQueryExtension          func(dpy XDisplay, errorBase, eventBase *int32) int32
	cGLXQueryVersion            func(dpy XDisplay, major, minor *int32) int32
	cGLXQueryExtensionsString   func(dpy XDisplay, screen int32) *uint8
	cGLXGetClientString         func(dpy XDisplay, name int32) *uint8
	cGLXQueryServerString       func(dpy XDisplay, screen, name int32) *uint8
	cGLXGetProcAddress          func(procName *uint8) uintptr
	cGLXGetProcAddressARB       func(procName *uint8) uintptr
	cGLXChooseVisual            func(dpy XDisplay, screen int32, attribList *int32) *XVisualInfo
	cGLXGetConfig               func(dpy XDisplay, vis *XVisualInfo, attrib int32, value *int32) int32
	cGLXChooseFBConfig          func(dpy XDisplay, screen int32, attribList *int32, nitems *int32) *GLXFBConfig
	cGLXGetFBConfigs            func(dpy XDisplay, screen int32, nelements *int32) *GLXFBConfig
	cGLXGetFBConfigAttrib       func(dpy XDisplay, config GLXFBConfig, attribute int32, value *int32) int32
	cGLXGetVisualFromFBConfig   func(dpy XDisplay, config GLXFBConfig) *XVisualInfo
	cGLXCreateWindow            func(dpy XDisplay, config GLXFBConfig, win XWindow, attribList *int32) GLXWindow
	cGLXDestroyWindow           func(dpy XDisplay, win GLXWindow)
	cGLXCreateContext           func(dpy XDisplay, vis *XVisualInfo, shareList GLXContext, direct int32) GLXContext
	cGLXCreateNewContext        func(dpy XDisplay, config GLXFBConfig, renderType int32, shareList GLXContext, direct int32) GLXContext
	cGLXCreateContextAttribsARB func(dpy XDisplay, config GLXFBConfig, shareContext GLXContext, direct int32, attribList *int32) GLXContext
	cGLXDestroyContext          func(dpy XDisplay, ctx GLXContext)
	cGLXMakeCurrent             func(dpy XDisplay, drawable GLXDrawable, ctx GLXContext) int32
	cGLXMakeContextCurrent      func(dpy XDisplay, draw, read GLXDrawable, ctx GLXContext) int32
	cGLXGetCurrentContext       func() GLXContext
	cGLXGetCurrentDrawable      func() GLXDrawable
	cGLXGetCurrentReadDrawable  func() GLXDrawable
	cGLXGetCurrentDisplay       func() XDisplay
	cGLXIsDirect                func(dpy XDisplay, ctx GLXContext) int32
	cGLXSwapBuffers             func(dpy XDisplay, drawable GLXDrawable)
	cGLXWaitGL                  func()
	cGLXWaitX                   func()
	cGLXSwapIntervalEXT         func(dpy XDisplay, drawable GLXDrawable, interval int32)
	cGLXSwapIntervalMESA        func(interval uint32) int32
	cGLXSwapIntervalSGI         func(interval int32) int32
)
