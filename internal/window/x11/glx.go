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

func GLXQueryExtension(dpy XDisplay) (errorBase, eventBase int32, ok bool) {
	if cGLXQueryExtension == nil {
		return 0, 0, false
	}
	res := cGLXQueryExtension(dpy, &errorBase, &eventBase)
	return errorBase, eventBase, res != 0
}

func GLXQueryVersion(dpy XDisplay) (major, minor int32, ok bool) {
	if cGLXQueryVersion == nil {
		return 0, 0, false
	}
	res := cGLXQueryVersion(dpy, &major, &minor)
	return major, minor, res != 0
}

func GLXQueryExtensionsString(dpy XDisplay, screen int32) string {
	if cGLXQueryExtensionsString == nil {
		return ""
	}
	return xGoString(cGLXQueryExtensionsString(dpy, screen))
}

func GLXGetClientString(dpy XDisplay, name int32) string {
	if cGLXGetClientString == nil {
		return ""
	}
	return xGoString(cGLXGetClientString(dpy, name))
}

func GLXQueryServerString(dpy XDisplay, screen, name int32) string {
	if cGLXQueryServerString == nil {
		return ""
	}
	return xGoString(cGLXQueryServerString(dpy, screen, name))
}

func GLXGetProcAddress(procName string) uintptr {
	if cGLXGetProcAddress == nil {
		return 0
	}
	return cGLXGetProcAddress(xStr(procName))
}

func GLXGetProcAddressARB(procName string) uintptr {
	if cGLXGetProcAddressARB == nil {
		return 0
	}
	return cGLXGetProcAddressARB(xStr(procName))
}

func GLXChooseVisual(dpy XDisplay, screen int32, attribList []int32) *XVisualInfo {
	if cGLXChooseVisual == nil || len(attribList) == 0 {
		return nil
	}
	ptr := cGLXChooseVisual(dpy, screen, &attribList[0])
	if ptr == nil {
		return nil
	}
	defer XFree(uintptr(unsafe.Pointer(ptr)))
	copyVal := *ptr
	return &copyVal
}

func GLXGetConfig(dpy XDisplay, vis *XVisualInfo, attrib int32) (int32, int32) {
	if cGLXGetConfig == nil || vis == nil {
		return 0, -1
	}
	var value int32
	rc := cGLXGetConfig(dpy, vis, attrib, &value)
	return value, rc
}

func GLXChooseFBConfig(dpy XDisplay, screen int32, attribList []int32) []GLXFBConfig {
	if cGLXChooseFBConfig == nil || len(attribList) == 0 {
		return nil
	}
	var nitems int32
	ptr := cGLXChooseFBConfig(dpy, screen, &attribList[0], &nitems)
	if ptr == nil || nitems <= 0 {
		if ptr != nil {
			XFree(uintptr(unsafe.Pointer(ptr)))
		}
		return nil
	}
	defer XFree(uintptr(unsafe.Pointer(ptr)))

	src := unsafe.Slice(ptr, int(nitems))
	out := make([]GLXFBConfig, int(nitems))
	copy(out, src)
	return out
}

func GLXGetFBConfigs(dpy XDisplay, screen int32) []GLXFBConfig {
	if cGLXGetFBConfigs == nil {
		return nil
	}
	var nitems int32
	ptr := cGLXGetFBConfigs(dpy, screen, &nitems)
	if ptr == nil || nitems <= 0 {
		if ptr != nil {
			XFree(uintptr(unsafe.Pointer(ptr)))
		}
		return nil
	}
	defer XFree(uintptr(unsafe.Pointer(ptr)))

	src := unsafe.Slice(ptr, int(nitems))
	out := make([]GLXFBConfig, int(nitems))
	copy(out, src)
	return out
}

func GLXGetFBConfigAttrib(dpy XDisplay, config GLXFBConfig, attribute int32) (int32, int32) {
	if cGLXGetFBConfigAttrib == nil {
		return 0, -1
	}
	var value int32
	rc := cGLXGetFBConfigAttrib(dpy, config, attribute, &value)
	return value, rc
}

func GLXGetVisualFromFBConfig(dpy XDisplay, config GLXFBConfig) *XVisualInfo {
	if cGLXGetVisualFromFBConfig == nil {
		return nil
	}
	ptr := cGLXGetVisualFromFBConfig(dpy, config)
	if ptr == nil {
		return nil
	}
	defer XFree(uintptr(unsafe.Pointer(ptr)))
	copyVal := *ptr
	return &copyVal
}

func GLXCreateWindow(dpy XDisplay, config GLXFBConfig, win XWindow, attribList []int32) GLXWindow {
	if cGLXCreateWindow == nil {
		return 0
	}
	var attrs *int32
	if len(attribList) > 0 {
		attrs = &attribList[0]
	}
	return cGLXCreateWindow(dpy, config, win, attrs)
}

func GLXDestroyWindow(dpy XDisplay, win GLXWindow) {
	if cGLXDestroyWindow != nil && win != 0 {
		cGLXDestroyWindow(dpy, win)
	}
}

func GLXCreateContext(dpy XDisplay, vis *XVisualInfo, shareList GLXContext, direct bool) GLXContext {
	if cGLXCreateContext == nil || vis == nil {
		return 0
	}
	var d int32
	if direct {
		d = XTrue
	}
	return cGLXCreateContext(dpy, vis, shareList, d)
}

func GLXCreateNewContext(dpy XDisplay, config GLXFBConfig, renderType int32, shareList GLXContext, direct bool) GLXContext {
	if cGLXCreateNewContext == nil {
		return 0
	}
	var d int32
	if direct {
		d = XTrue
	}
	return cGLXCreateNewContext(dpy, config, renderType, shareList, d)
}

func GLXHasCreateContextAttribsARB() bool {
	return cGLXCreateContextAttribsARB != nil
}

func GLXCreateContextAttribsARB(dpy XDisplay, config GLXFBConfig, shareContext GLXContext, direct bool, attribList []int32) GLXContext {
	if cGLXCreateContextAttribsARB == nil {
		return 0
	}
	var d int32
	if direct {
		d = XTrue
	}
	var attrs *int32
	if len(attribList) > 0 {
		attrs = &attribList[0]
	}
	return cGLXCreateContextAttribsARB(dpy, config, shareContext, d, attrs)
}

func GLXDestroyContext(dpy XDisplay, ctx GLXContext) {
	if cGLXDestroyContext != nil && ctx != 0 {
		cGLXDestroyContext(dpy, ctx)
	}
}

func GLXMakeCurrent(dpy XDisplay, drawable GLXDrawable, ctx GLXContext) bool {
	if cGLXMakeCurrent == nil {
		return false
	}
	return cGLXMakeCurrent(dpy, drawable, ctx) != 0
}

func GLXMakeContextCurrent(dpy XDisplay, draw, read GLXDrawable, ctx GLXContext) bool {
	if cGLXMakeContextCurrent == nil {
		return false
	}
	return cGLXMakeContextCurrent(dpy, draw, read, ctx) != 0
}

func GLXGetCurrentContext() GLXContext {
	if cGLXGetCurrentContext == nil {
		return 0
	}
	return cGLXGetCurrentContext()
}

func GLXGetCurrentDrawable() GLXDrawable {
	if cGLXGetCurrentDrawable == nil {
		return 0
	}
	return cGLXGetCurrentDrawable()
}

func GLXGetCurrentReadDrawable() GLXDrawable {
	if cGLXGetCurrentReadDrawable == nil {
		return 0
	}
	return cGLXGetCurrentReadDrawable()
}

func GLXGetCurrentDisplay() XDisplay {
	if cGLXGetCurrentDisplay == nil {
		return 0
	}
	return cGLXGetCurrentDisplay()
}

func GLXIsDirect(dpy XDisplay, ctx GLXContext) bool {
	if cGLXIsDirect == nil {
		return false
	}
	return cGLXIsDirect(dpy, ctx) != 0
}

func GLXSwapBuffers(dpy XDisplay, drawable GLXDrawable) {
	if cGLXSwapBuffers != nil {
		cGLXSwapBuffers(dpy, drawable)
	}
}

func GLXWaitGL() {
	if cGLXWaitGL != nil {
		cGLXWaitGL()
	}
}

func GLXWaitX() {
	if cGLXWaitX != nil {
		cGLXWaitX()
	}
}

func GLXSwapIntervalEXT(dpy XDisplay, drawable GLXDrawable, interval int32) bool {
	if cGLXSwapIntervalEXT == nil {
		return false
	}
	cGLXSwapIntervalEXT(dpy, drawable, interval)
	return true
}

func GLXSwapIntervalMESA(interval uint32) (int32, bool) {
	if cGLXSwapIntervalMESA == nil {
		return -1, false
	}
	return cGLXSwapIntervalMESA(interval), true
}

func GLXSwapIntervalSGI(interval int32) (int32, bool) {
	if cGLXSwapIntervalSGI == nil {
		return -1, false
	}
	return cGLXSwapIntervalSGI(interval), true
}
