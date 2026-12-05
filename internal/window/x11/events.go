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

type XEvent [24]int

type XColor struct {
	Pixel uint
	Red   uint16
	Green uint16
	Blue  uint16
	Flags uint8
	Pad   uint8
}

func (e *XEvent) Type() int32 {
	return *(*int32)(unsafe.Pointer(e))
}

func (e *XEvent) Any() *XAnyEvent {
	return (*XAnyEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Key() *XKeyEvent {
	return (*XKeyEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Button() *XButtonEvent {
	return (*XButtonEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Motion() *XMotionEvent {
	return (*XMotionEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Crossing() *XCrossingEvent {
	return (*XCrossingEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Focus() *XFocusChangeEvent {
	return (*XFocusChangeEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Expose() *XExposeEvent {
	return (*XExposeEvent)(unsafe.Pointer(e))
}

func (e *XEvent) DestroyWindow() *XDestroyWindowEvent {
	return (*XDestroyWindowEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Unmap() *XUnmapEvent {
	return (*XUnmapEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Map() *XMapEvent {
	return (*XMapEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Configure() *XConfigureEvent {
	return (*XConfigureEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Property() *XPropertyEvent {
	return (*XPropertyEvent)(unsafe.Pointer(e))
}

func (e *XEvent) ClientMessage() *XClientMessageEvent {
	return (*XClientMessageEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Error() *XErrorEvent {
	return (*XErrorEvent)(unsafe.Pointer(e))
}

func (e *XEvent) Generic() *XGenericEvent {
	return (*XGenericEvent)(unsafe.Pointer(e))
}

type XAnyEvent struct {
	Type      int32
	Serial    uint
	SendEvent int32
	Display   XDisplay
	Window    XWindow
}

type XKeyEvent struct {
	Type       int32
	Serial     uint
	SendEvent  int32
	Display    XDisplay
	Window     XWindow
	Root       XWindow
	Subwindow  XWindow
	Time       XTime
	X          int32
	Y          int32
	XRoot      int32
	YRoot      int32
	State      uint32
	Keycode    uint32
	SameScreen int32
}

type XButtonEvent struct {
	Type       int32
	Serial     uint
	SendEvent  int32
	Display    XDisplay
	Window     XWindow
	Root       XWindow
	Subwindow  XWindow
	Time       XTime
	X          int32
	Y          int32
	XRoot      int32
	YRoot      int32
	State      uint32
	Button     uint32
	SameScreen int32
}

type XMotionEvent struct {
	Type       int32
	Serial     uint
	SendEvent  int32
	Display    XDisplay
	Window     XWindow
	Root       XWindow
	Subwindow  XWindow
	Time       XTime
	X          int32
	Y          int32
	XRoot      int32
	YRoot      int32
	State      uint32
	IsHint     int8
	SameScreen int32
}

type XCrossingEvent struct {
	Type       int32
	Serial     uint
	SendEvent  int32
	Display    XDisplay
	Window     XWindow
	Root       XWindow
	Subwindow  XWindow
	Time       XTime
	X          int32
	Y          int32
	XRoot      int32
	YRoot      int32
	Mode       int32
	Detail     int32
	SameScreen int32
	Focus      int32
	State      uint32
}

type XFocusChangeEvent struct {
	Type      int32
	Serial    uint
	SendEvent int32
	Display   XDisplay
	Window    XWindow
	Mode      int32
	Detail    int32
}

type XExposeEvent struct {
	Type      int32
	Serial    uint
	SendEvent int32
	Display   XDisplay
	Window    XWindow
	X         int32
	Y         int32
	Width     int32
	Height    int32
	Count     int32
}

type XDestroyWindowEvent struct {
	Type      int32
	Serial    uint
	SendEvent int32
	Display   XDisplay
	Event     XWindow
	Window    XWindow
}

type XUnmapEvent struct {
	Type          int32
	Serial        uint
	SendEvent     int32
	Display       XDisplay
	Event         XWindow
	Window        XWindow
	FromConfigure int32
}

type XMapEvent struct {
	Type             int32
	Serial           uint
	SendEvent        int32
	Display          XDisplay
	Event            XWindow
	Window           XWindow
	OverrideRedirect int32
}

type XConfigureEvent struct {
	Type             int32
	Serial           uint
	SendEvent        int32
	Display          XDisplay
	Event            XWindow
	Window           XWindow
	X                int32
	Y                int32
	Width            int32
	Height           int32
	BorderWidth      int32
	Above            XWindow
	OverrideRedirect int32
}

type XPropertyEvent struct {
	Type      int32
	Serial    uint
	SendEvent int32
	Display   XDisplay
	Window    XWindow
	Atom      XAtom
	Time      XTime
	State     int32
}

type XClientMessageEvent struct {
	Type        int32
	Serial      uint
	SendEvent   int32
	Display     XDisplay
	Window      XWindow
	MessageType XAtom
	Format      int32
	Data        [5]int
}

func (e *XClientMessageEvent) DataB() *[20]byte {
	return (*[20]byte)(unsafe.Pointer(&e.Data[0]))
}

func (e *XClientMessageEvent) DataS() *[10]int16 {
	return (*[10]int16)(unsafe.Pointer(&e.Data[0]))
}

func (e *XClientMessageEvent) DataL() *[5]int {
	return &e.Data
}

type XErrorEvent struct {
	Type        int32
	Display     XDisplay
	ResourceID  XID
	Serial      uint
	ErrorCode   uint8
	RequestCode uint8
	MinorCode   uint8
}

type XGenericEvent struct {
	Type      int32
	Serial    uint
	SendEvent int32
	Display   XDisplay
	Extension int32
	EvType    int32
}

type XGenericEventCookie struct {
	Type      int32
	Serial    uint
	SendEvent int32
	Display   XDisplay
	Extension int32
	EvType    int32
	Cookie    uint32
	Data      unsafe.Pointer
}
