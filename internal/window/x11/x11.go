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
	"unsafe"
)

func XInitThreads() bool {
	if cXInitThreads == nil {
		return false
	}
	return cXInitThreads() != 0
}

func XOpenDisplay(displayName string) XDisplay {
	if cXOpenDisplay == nil {
		return 0
	}
	var cname *uint8
	if displayName != "" {
		cname = xStr(displayName)
	}
	return cXOpenDisplay(cname)
}

func XCloseDisplay(display XDisplay) int32 {
	if cXCloseDisplay == nil || display == 0 {
		return 0
	}
	return cXCloseDisplay(display)
}

func XDefaultScreen(display XDisplay) int32 {
	if cXDefaultScreen == nil {
		return 0
	}
	return cXDefaultScreen(display)
}

func XDefaultRootWindow(display XDisplay) XWindow {
	if cXDefaultRootWindow == nil {
		return 0
	}
	return cXDefaultRootWindow(display)
}

func XRootWindow(display XDisplay, screenNumber int32) XWindow {
	if cXRootWindow == nil {
		return 0
	}
	return cXRootWindow(display, screenNumber)
}

func XDefaultVisual(display XDisplay, screenNumber int32) uintptr {
	if cXDefaultVisual == nil {
		return 0
	}
	return cXDefaultVisual(display, screenNumber)
}

func XDefaultDepth(display XDisplay, screenNumber int32) int32 {
	if cXDefaultDepth == nil {
		return 0
	}
	return cXDefaultDepth(display, screenNumber)
}

func XDefaultColormap(display XDisplay, screenNumber int32) XColormap {
	if cXDefaultColormap == nil {
		return 0
	}
	return cXDefaultColormap(display, screenNumber)
}

func XDisplayWidth(display XDisplay, screenNumber int32) int32 {
	if cXDisplayWidth == nil {
		return 0
	}
	return cXDisplayWidth(display, screenNumber)
}

func XDisplayHeight(display XDisplay, screenNumber int32) int32 {
	if cXDisplayHeight == nil {
		return 0
	}
	return cXDisplayHeight(display, screenNumber)
}

func XFlush(display XDisplay) int32 {
	if cXFlush == nil {
		return 0
	}
	return cXFlush(display)
}

func XSync(display XDisplay, discard bool) int32 {
	if cXSync == nil {
		return 0
	}
	var d int32
	if discard {
		d = XTrue
	}
	return cXSync(display, d)
}

func XFree(data uintptr) int32 {
	if cXFree == nil || data == 0 {
		return 0
	}
	return cXFree(data)
}

func XSetErrorHandler(handler uintptr) uintptr {
	if cXSetErrorHandler == nil {
		return 0
	}
	return cXSetErrorHandler(handler)
}

func XGetErrorText(display XDisplay, code int32) string {
	if cXGetErrorText == nil {
		return ""
	}
	buf := make([]byte, 256)
	cXGetErrorText(display, code, &buf[0], int32(len(buf)))
	return xGoString(&buf[0])
}

func XMatchVisualInfo(display XDisplay, screen, depth, class int32) (XVisualInfo, bool) {
	var vinfo XVisualInfo
	if cXMatchVisualInfo == nil {
		return vinfo, false
	}
	ok := cXMatchVisualInfo(display, screen, depth, class, &vinfo) != 0
	return vinfo, ok
}

func XGetVisualInfo(display XDisplay, vinfoMask int, template *XVisualInfo) []XVisualInfo {
	if cXGetVisualInfo == nil {
		return nil
	}
	var count int32
	ptr := cXGetVisualInfo(display, vinfoMask, template, &count)
	if ptr == nil || count <= 0 {
		if ptr != nil {
			XFree(uintptr(unsafe.Pointer(ptr)))
		}
		return nil
	}
	defer XFree(uintptr(unsafe.Pointer(ptr)))

	src := unsafe.Slice(ptr, int(count))
	out := make([]XVisualInfo, int(count))
	copy(out, src)
	return out
}

func XCreateColormap(display XDisplay, w XWindow, visual uintptr, alloc int32) XColormap {
	if cXCreateColormap == nil {
		return 0
	}
	return cXCreateColormap(display, w, visual, alloc)
}

func XFreeColormap(display XDisplay, colormap XColormap) int32 {
	if cXFreeColormap == nil || colormap == 0 {
		return 0
	}
	return cXFreeColormap(display, colormap)
}

func XCreateWindow(display XDisplay, parent XWindow, x, y int32, width, height, borderWidth uint32, depth int32, class uint32, visual uintptr, valuemask XMask, attributes *XSetWindowAttributes) XWindow {
	if cXCreateWindow == nil {
		return 0
	}
	return cXCreateWindow(display, parent, x, y, width, height, borderWidth, depth, class, visual, valuemask, attributes)
}

func XCreateSimpleWindow(display XDisplay, parent XWindow, x, y int32, width, height, borderWidth uint32, border, background uint) XWindow {
	if cXCreateSimpleWindow == nil {
		return 0
	}
	return cXCreateSimpleWindow(display, parent, x, y, width, height, borderWidth, border, background)
}

func XDestroyWindow(display XDisplay, w XWindow) int32 {
	if cXDestroyWindow == nil || w == 0 {
		return 0
	}
	return cXDestroyWindow(display, w)
}

func XMapWindow(display XDisplay, w XWindow) int32 {
	if cXMapWindow == nil {
		return 0
	}
	return cXMapWindow(display, w)
}

func XMapRaised(display XDisplay, w XWindow) int32 {
	if cXMapRaised == nil {
		return 0
	}
	return cXMapRaised(display, w)
}

func XUnmapWindow(display XDisplay, w XWindow) int32 {
	if cXUnmapWindow == nil {
		return 0
	}
	return cXUnmapWindow(display, w)
}

func XRaiseWindow(display XDisplay, w XWindow) int32 {
	if cXRaiseWindow == nil {
		return 0
	}
	return cXRaiseWindow(display, w)
}

func XResizeWindow(display XDisplay, w XWindow, width, height uint32) int32 {
	if cXResizeWindow == nil {
		return 0
	}
	return cXResizeWindow(display, w, width, height)
}

func XMoveResizeWindow(display XDisplay, w XWindow, x, y int32, width, height uint32) int32 {
	if cXMoveResizeWindow == nil {
		return 0
	}
	return cXMoveResizeWindow(display, w, x, y, width, height)
}

func XGetWindowAttributes(display XDisplay, w XWindow) (XWindowAttributes, bool) {
	var attrs XWindowAttributes
	if cXGetWindowAttributes == nil {
		return attrs, false
	}
	ok := cXGetWindowAttributes(display, w, &attrs) != 0
	return attrs, ok
}

func XGetGeometry(display XDisplay, d XDrawable) (root XWindow, x, y int32, width, height, borderWidth, depth uint32, ok bool) {
	if cXGetGeometry == nil {
		return 0, 0, 0, 0, 0, 0, 0, false
	}
	res := cXGetGeometry(display, d, &root, &x, &y, &width, &height, &borderWidth, &depth)
	return root, x, y, width, height, borderWidth, depth, res != 0
}

func XChangeWindowAttributes(display XDisplay, w XWindow, valuemask XMask, attributes *XSetWindowAttributes) int32 {
	if cXChangeWindowAttributes == nil {
		return 0
	}
	return cXChangeWindowAttributes(display, w, valuemask, attributes)
}

func XInternAtom(display XDisplay, atomName string, onlyIfExists bool) XAtom {
	if cXInternAtom == nil {
		return 0
	}
	var only int32
	if onlyIfExists {
		only = XTrue
	}
	return cXInternAtom(display, xStr(atomName), only)
}

func XStoreName(display XDisplay, w XWindow, windowName string) int32 {
	if cXStoreName == nil {
		return 0
	}
	return cXStoreName(display, w, xStr(windowName))
}

func XSetIconName(display XDisplay, w XWindow, iconName string) int32 {
	if cXSetIconName == nil {
		return 0
	}
	return cXSetIconName(display, w, xStr(iconName))
}

func XSetWMName(display XDisplay, w XWindow, textProp *XTextProperty) {
	if cXSetWMName != nil {
		cXSetWMName(display, w, textProp)
	}
}

func XStringListToTextProperty(strs []string) (XTextProperty, bool) {
	var prop XTextProperty
	if cXStringListToTextProperty == nil || len(strs) == 0 {
		return prop, false
	}
	cstrs := make([]*uint8, len(strs))
	for i, s := range strs {
		cstrs[i] = xStr(s)
	}
	ok := cXStringListToTextProperty(&cstrs[0], int32(len(cstrs)), &prop) != 0
	return prop, ok
}

func Xutf8TextListToTextProperty(display XDisplay, strs []string, style int32) (XTextProperty, int32) {
	var prop XTextProperty
	if cXutf8TextListToTextProperty == nil || len(strs) == 0 {
		return prop, -1
	}
	cstrs := make([]*uint8, len(strs))
	for i, s := range strs {
		cstrs[i] = xStr(s)
	}
	rc := cXutf8TextListToTextProperty(display, &cstrs[0], int32(len(cstrs)), style, &prop)
	return prop, rc
}

func Xutf8SetWMProperties(display XDisplay, w XWindow, windowName, iconName string, normalHints *XSizeHints, wmHints *XWMHints, classHints *XClassHint) {
	if cXutf8SetWMProperties == nil {
		return
	}
	var wn, in *uint8
	if windowName != "" {
		wn = xStr(windowName)
	}
	if iconName != "" {
		in = xStr(iconName)
	}
	cXutf8SetWMProperties(display, w, wn, in, nil, 0, normalHints, wmHints, classHints)
}

func XSetWMProperties(display XDisplay, w XWindow, windowName, iconName *XTextProperty, normalHints *XSizeHints, wmHints *XWMHints, classHints *XClassHint) {
	if cXSetWMProperties != nil {
		cXSetWMProperties(display, w, windowName, iconName, nil, 0, normalHints, wmHints, classHints)
	}
}

func XAllocSizeHints() *XSizeHints {
	if cXAllocSizeHints == nil {
		return nil
	}
	return cXAllocSizeHints()
}

func XGetWMNormalHints(display XDisplay, w XWindow) (XSizeHints, int, bool) {
	var hints XSizeHints
	var supplied int
	if cXGetWMNormalHints == nil {
		return hints, 0, false
	}
	ok := cXGetWMNormalHints(display, w, &hints, &supplied) != 0
	return hints, supplied, ok
}

func XSetWMNormalHints(display XDisplay, w XWindow, hints *XSizeHints) {
	if cXSetWMNormalHints != nil {
		cXSetWMNormalHints(display, w, hints)
	}
}

func XAllocWMHints() *XWMHints {
	if cXAllocWMHints == nil {
		return nil
	}
	return cXAllocWMHints()
}

func XSetWMHints(display XDisplay, w XWindow, wmHints *XWMHints) int32 {
	if cXSetWMHints == nil {
		return 0
	}
	return cXSetWMHints(display, w, wmHints)
}

func XAllocClassHint() *XClassHint {
	if cXAllocClassHint == nil {
		return nil
	}
	return cXAllocClassHint()
}

func XSetClassHint(display XDisplay, w XWindow, classHints *XClassHint) int32 {
	if cXSetClassHint == nil {
		return 0
	}
	return cXSetClassHint(display, w, classHints)
}

func XSetWMProtocols(display XDisplay, w XWindow, protocols []XAtom) bool {
	if cXSetWMProtocols == nil || len(protocols) == 0 {
		return false
	}
	return cXSetWMProtocols(display, w, &protocols[0], int32(len(protocols))) != 0
}

func XGetWMProtocols(display XDisplay, w XWindow) ([]XAtom, bool) {
	if cXGetWMProtocols == nil {
		return nil, false
	}
	var ptr *XAtom
	var count int32
	if cXGetWMProtocols(display, w, &ptr, &count) == 0 {
		return nil, false
	}
	if ptr == nil || count <= 0 {
		if ptr != nil {
			XFree(uintptr(unsafe.Pointer(ptr)))
		}
		return nil, true
	}
	defer XFree(uintptr(unsafe.Pointer(ptr)))

	src := unsafe.Slice(ptr, int(count))
	out := make([]XAtom, int(count))
	copy(out, src)
	return out, true
}

func XChangeProperty(display XDisplay, w XWindow, property, propType XAtom, format, mode int32, data unsafe.Pointer, nelements int32) int32 {
	if cXChangeProperty == nil {
		return 0
	}
	return cXChangeProperty(display, w, property, propType, format, mode, data, nelements)
}

func XGetWindowProperty(display XDisplay, w XWindow, property XAtom, longOffset, longLength int, deleteProp bool, reqType XAtom) (actualType XAtom, actualFormat int32, nitems, bytesAfter uint, prop unsafe.Pointer, status int32) {
	if cXGetWindowProperty == nil {
		return 0, 0, 0, 0, nil, -1
	}
	var del int32
	if deleteProp {
		del = XTrue
	}
	status = cXGetWindowProperty(display, w, property, longOffset, longLength, del, reqType, &actualType, &actualFormat, &nitems, &bytesAfter, &prop)
	return actualType, actualFormat, nitems, bytesAfter, prop, status
}

func XDeleteProperty(display XDisplay, w XWindow, property XAtom) int32 {
	if cXDeleteProperty == nil {
		return 0
	}
	return cXDeleteProperty(display, w, property)
}

func XSelectInput(display XDisplay, w XWindow, eventMask int) int32 {
	if cXSelectInput == nil {
		return 0
	}
	return cXSelectInput(display, w, eventMask)
}

const XGrabSuccess int32 = 0

func XCreateInvisibleCursor(display XDisplay, drawable XDrawable) XCursor {
	if cXCreateBitmapFromData == nil || cXCreatePixmapCursor == nil {
		return 0
	}
	data := [1]uint8{0}
	source := cXCreateBitmapFromData(display, drawable, &data[0], 1, 1)
	if source == 0 {
		return 0
	}
	mask := cXCreateBitmapFromData(display, drawable, &data[0], 1, 1)
	if mask == 0 {
		if cXFreePixmap != nil {
			cXFreePixmap(display, source)
		}
		return 0
	}
	var foreground, background XColor
	cursor := cXCreatePixmapCursor(display, source, mask, &foreground, &background, 0, 0)
	if cXFreePixmap != nil {
		cXFreePixmap(display, source)
		cXFreePixmap(display, mask)
	}
	return cursor
}

func XFreeCursor(display XDisplay, cursor XCursor) {
	if cXFreeCursor != nil && cursor != 0 {
		cXFreeCursor(display, cursor)
	}
}

func XDefineCursor(display XDisplay, w XWindow, cursor XCursor) {
	if cXDefineCursor != nil {
		cXDefineCursor(display, w, cursor)
	}
}

func XUndefineCursor(display XDisplay, w XWindow) {
	if cXUndefineCursor != nil {
		cXUndefineCursor(display, w)
	}
}

func XGrabPointer(display XDisplay, w XWindow, ownerEvents bool, eventMask uint32, pointerMode, keyboardMode int32, confineTo XWindow, cursor XCursor, time XTime) int32 {
	if cXGrabPointer == nil {
		return -1
	}
	var owner int32
	if ownerEvents {
		owner = XTrue
	}
	return cXGrabPointer(display, w, owner, eventMask, pointerMode, keyboardMode, confineTo, cursor, time)
}

func XUngrabPointer(display XDisplay, time XTime) {
	if cXUngrabPointer != nil {
		cXUngrabPointer(display, time)
	}
}

func XKeysymToKeycode(display XDisplay, keysym uintptr) uint8 {
	if cXKeysymToKeycode == nil {
		return 0
	}
	return cXKeysymToKeycode(display, keysym)
}

func XQueryKeymap(display XDisplay) ([32]uint8, bool) {
	var keys [32]uint8
	if cXQueryKeymap == nil || cXQueryKeymap(display, &keys) == 0 {
		return keys, false
	}
	return keys, true
}

func XQueryPointer(display XDisplay, w XWindow) (root, child XWindow, rootX, rootY, winX, winY int32, mask uint32, ok bool) {
	if cXQueryPointer == nil {
		return 0, 0, 0, 0, 0, 0, 0, false
	}
	ok = cXQueryPointer(display, w, &root, &child, &rootX, &rootY, &winX, &winY, &mask) != 0
	return
}

func XPending(display XDisplay) int32 {
	if cXPending == nil {
		return 0
	}
	return cXPending(display)
}

func XEventsQueued(display XDisplay, mode int32) int32 {
	if cXEventsQueued == nil {
		return 0
	}
	return cXEventsQueued(display, mode)
}

func XNextEvent(display XDisplay, eventReturn *XEvent) int32 {
	if cXNextEvent == nil {
		return 0
	}
	return cXNextEvent(display, eventReturn)
}

func XPeekEvent(display XDisplay, eventReturn *XEvent) int32 {
	if cXPeekEvent == nil {
		return 0
	}
	return cXPeekEvent(display, eventReturn)
}

func XCheckWindowEvent(display XDisplay, w XWindow, eventMask int, eventReturn *XEvent) bool {
	if cXCheckWindowEvent == nil {
		return false
	}
	return cXCheckWindowEvent(display, w, eventMask, eventReturn) != 0
}

func XCheckTypedEvent(display XDisplay, eventType int32, eventReturn *XEvent) bool {
	if cXCheckTypedEvent == nil {
		return false
	}
	return cXCheckTypedEvent(display, eventType, eventReturn) != 0
}

func XCheckTypedWindowEvent(display XDisplay, w XWindow, eventType int32, eventReturn *XEvent) bool {
	if cXCheckTypedWindowEvent == nil {
		return false
	}
	return cXCheckTypedWindowEvent(display, w, eventType, eventReturn) != 0
}

func XCheckMaskEvent(display XDisplay, eventMask int, eventReturn *XEvent) bool {
	if cXCheckMaskEvent == nil {
		return false
	}
	return cXCheckMaskEvent(display, eventMask, eventReturn) != 0
}

func XSendEvent(display XDisplay, w XWindow, propagate bool, eventMask int, eventSend *XEvent) int32 {
	if cXSendEvent == nil {
		return 0
	}
	var p int32
	if propagate {
		p = XTrue
	}
	return cXSendEvent(display, w, p, eventMask, eventSend)
}

func XFilterEvent(event *XEvent, w XWindow) bool {
	if cXFilterEvent == nil {
		return false
	}
	return cXFilterEvent(event, w) != 0
}

func XConnectionNumber(display XDisplay) int32 {
	if cXConnectionNumber == nil {
		return -1
	}
	return cXConnectionNumber(display)
}
