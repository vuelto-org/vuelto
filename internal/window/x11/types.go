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

type (
	XDisplay    uintptr
	XID         uintptr
	XWindow     XID
	XDrawable   XID
	XPixmap     XID
	XColormap   XID
	XCursor     XID
	XAtom       uintptr
	XVisualID   uintptr
	XTime       uintptr
	XMask       uintptr
	GLXContext  uintptr
	GLXFBConfig uintptr
	GLXDrawable XID
	GLXWindow   XID
)
type XVisualInfo struct {
	Visual       uintptr
	VisualID     XVisualID
	Screen       int32
	Depth        int32
	Class        int32
	RedMask      uint
	GreenMask    uint
	BlueMask     uint
	ColormapSize int32
	BitsPerRGB   int32
}

type XSetWindowAttributes struct {
	BackgroundPixmap   XPixmap
	BackgroundPixel    uint
	BorderPixmap       XPixmap
	BorderPixel        uint
	BitGravity         int32
	WinGravity         int32
	BackingStore       int32
	BackingPlanes      uint
	BackingPixel       uint
	SaveUnder          int32
	EventMask          int
	DoNotPropagateMask int
	OverrideRedirect   int32
	Colormap           XColormap
	Cursor             XCursor
}

type XWindowAttributes struct {
	X                  int32
	Y                  int32
	Width              int32
	Height             int32
	BorderWidth        int32
	Depth              int32
	Visual             uintptr
	Root               XWindow
	Class              int32
	BitGravity         int32
	WinGravity         int32
	BackingStore       int32
	BackingPlanes      uint
	BackingPixel       uint
	SaveUnder          int32
	Colormap           XColormap
	MapInstalled       int32
	MapState           int32
	AllEventMasks      int
	YourEventMask      int
	DoNotPropagateMask int
	OverrideRedirect   int32
	Screen             uintptr
}

type XAspectRatio struct {
	X int32
	Y int32
}

type XSizeHints struct {
	Flags      int
	X          int32
	Y          int32
	Width      int32
	Height     int32
	MinWidth   int32
	MinHeight  int32
	MaxWidth   int32
	MaxHeight  int32
	WidthInc   int32
	HeightInc  int32
	MinAspect  XAspectRatio
	MaxAspect  XAspectRatio
	BaseWidth  int32
	BaseHeight int32
	WinGravity int32
}

type XWMHints struct {
	Flags        int
	Input        int32
	InitialState int32
	IconPixmap   XPixmap
	IconWindow   XWindow
	IconX        int32
	IconY        int32
	IconMask     XPixmap
	WindowGroup  XID
}

type XTextProperty struct {
	Value    *uint8
	Encoding XAtom
	Format   int32
	NItems   uint
}

type XClassHint struct {
	ResName  *uint8
	ResClass *uint8
}
