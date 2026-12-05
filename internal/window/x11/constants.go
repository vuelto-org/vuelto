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

const (
	XNone           = 0
	XFalse          = 0
	XTrue           = 1
	XSuccess        = 0
	XCopyFromParent = 0
	XInputOutput    = 1
	XInputOnly      = 2
	XAllocNone      = 0
	XAllocAll       = 1

	XStaticGray  = 0
	XGrayScale   = 1
	XStaticColor = 2
	XPseudoColor = 3
	XTrueColor   = 4
	XDirectColor = 5

	XPropModeReplace = 0
	XPropModePrepend = 1
	XPropModeAppend  = 2

	XQueuedAlready      = 0
	XQueuedAfterReading = 1
	XQueuedAfterFlush   = 2

	XIsUnmapped   = 0
	XIsUnviewable = 1
	XIsViewable   = 2
)

const (
	XAAtom          XAtom = 4
	XACardinal      XAtom = 6
	XAString        XAtom = 31
	XAWindow        XAtom = 33
	XAWMHints       XAtom = 35
	XAWMIconName    XAtom = 37
	XAWMName        XAtom = 39
	XAWMNormalHints XAtom = 40
	XAWMClass       XAtom = 67
)

const (
	XCWBackPixmap       XMask = 1 << 0
	XCWBackPixel        XMask = 1 << 1
	XCWBorderPixmap     XMask = 1 << 2
	XCWBorderPixel      XMask = 1 << 3
	XCWBitGravity       XMask = 1 << 4
	XCWWinGravity       XMask = 1 << 5
	XCWBackingStore     XMask = 1 << 6
	XCWBackingPlanes    XMask = 1 << 7
	XCWBackingPixel     XMask = 1 << 8
	XCWOverrideRedirect XMask = 1 << 9
	XCWSaveUnder        XMask = 1 << 10
	XCWEventMask        XMask = 1 << 11
	XCWDontPropagate    XMask = 1 << 12
	XCWColormap         XMask = 1 << 13
	XCWCursor           XMask = 1 << 14
)

const (
	XNoEventMask              = 0
	XKeyPressMask             = 1 << 0
	XKeyReleaseMask           = 1 << 1
	XButtonPressMask          = 1 << 2
	XButtonReleaseMask        = 1 << 3
	XEnterWindowMask          = 1 << 4
	XLeaveWindowMask          = 1 << 5
	XPointerMotionMask        = 1 << 6
	XPointerMotionHintMask    = 1 << 7
	XButton1MotionMask        = 1 << 8
	XButton2MotionMask        = 1 << 9
	XButton3MotionMask        = 1 << 10
	XButton4MotionMask        = 1 << 11
	XButton5MotionMask        = 1 << 12
	XButtonMotionMask         = 1 << 13
	XKeymapStateMask          = 1 << 14
	XExposureMask             = 1 << 15
	XVisibilityChangeMask     = 1 << 16
	XStructureNotifyMask      = 1 << 17
	XResizeRedirectMask       = 1 << 18
	XSubstructureNotifyMask   = 1 << 19
	XSubstructureRedirectMask = 1 << 20
	XFocusChangeMask          = 1 << 21
	XPropertyChangeMask       = 1 << 22
	XColormapChangeMask       = 1 << 23
	XOwnerGrabButtonMask      = 1 << 24
)

const (
	XKeyPress         = 2
	XKeyRelease       = 3
	XButtonPress      = 4
	XButtonRelease    = 5
	XMotionNotify     = 6
	XEnterNotify      = 7
	XLeaveNotify      = 8
	XFocusIn          = 9
	XFocusOut         = 10
	XKeymapNotify     = 11
	XExpose           = 12
	XGraphicsExpose   = 13
	XNoExpose         = 14
	XVisibilityNotify = 15
	XCreateNotify     = 16
	XDestroyNotify    = 17
	XUnmapNotify      = 18
	XMapNotify        = 19
	XMapRequest       = 20
	XReparentNotify   = 21
	XConfigureNotify  = 22
	XConfigureRequest = 23
	XGravityNotify    = 24
	XResizeRequest    = 25
	XCirculateNotify  = 26
	XCirculateRequest = 27
	XPropertyNotify   = 28
	XSelectionClear   = 29
	XSelectionRequest = 30
	XSelectionNotify  = 31
	XColormapNotify   = 32
	XClientMessage    = 33
	XMappingNotify    = 34
	XGenericEventType = 35
)

const (
	XUSPosition  = 1 << 0
	XUSSize      = 1 << 1
	XPPosition   = 1 << 2
	XPSize       = 1 << 3
	XPMinSize    = 1 << 4
	XPMaxSize    = 1 << 5
	XPResizeInc  = 1 << 6
	XPAspect     = 1 << 7
	XPBaseSize   = 1 << 8
	XPWinGravity = 1 << 9
)

const (
	XInputHint        = 1 << 0
	XStateHint        = 1 << 1
	XIconPixmapHint   = 1 << 2
	XIconWindowHint   = 1 << 3
	XIconPositionHint = 1 << 4
	XIconMaskHint     = 1 << 5
	XWindowGroupHint  = 1 << 6
	XUrgencyHint      = 1 << 8

	XWithdrawnState = 0
	XNormalState    = 1
	XIconicState    = 3
)

const (
	XVisualNoMask           = 0x0
	XVisualIDMask           = 0x1
	XVisualScreenMask       = 0x2
	XVisualDepthMask        = 0x4
	XVisualClassMask        = 0x8
	XVisualRedMaskMask      = 0x10
	XVisualGreenMaskMask    = 0x20
	XVisualBlueMaskMask     = 0x40
	XVisualColormapSizeMask = 0x80
	XVisualBitsPerRGBMask   = 0x100
	XVisualAllMask          = 0x1FF
)

const (
	XStringStyle       int32 = 0
	XCompoundTextStyle int32 = 1
	XTextStyle         int32 = 2
	XStdICCTextStyle   int32 = 3
	XUTF8StringStyle   int32 = 4
)

const (
	GLX_USE_GL           = 1
	GLX_BUFFER_SIZE      = 2
	GLX_LEVEL            = 3
	GLX_RGBA             = 4
	GLX_DOUBLEBUFFER     = 5
	GLX_STEREO           = 6
	GLX_AUX_BUFFERS      = 7
	GLX_RED_SIZE         = 8
	GLX_GREEN_SIZE       = 9
	GLX_BLUE_SIZE        = 10
	GLX_ALPHA_SIZE       = 11
	GLX_DEPTH_SIZE       = 12
	GLX_STENCIL_SIZE     = 13
	GLX_ACCUM_RED_SIZE   = 14
	GLX_ACCUM_GREEN_SIZE = 15
	GLX_ACCUM_BLUE_SIZE  = 16
	GLX_ACCUM_ALPHA_SIZE = 17

	GLX_VENDOR     = 1
	GLX_VERSION    = 2
	GLX_EXTENSIONS = 3

	GLX_CONFIG_CAVEAT           = 0x20
	GLX_DONT_CARE               = -1
	GLX_X_VISUAL_TYPE           = 0x22
	GLX_TRANSPARENT_TYPE        = 0x23
	GLX_TRANSPARENT_INDEX_VALUE = 0x24
	GLX_TRANSPARENT_RED_VALUE   = 0x25
	GLX_TRANSPARENT_GREEN_VALUE = 0x26
	GLX_TRANSPARENT_BLUE_VALUE  = 0x27
	GLX_TRANSPARENT_ALPHA_VALUE = 0x28

	GLX_WINDOW_BIT       = 0x00000001
	GLX_PIXMAP_BIT       = 0x00000002
	GLX_PBUFFER_BIT      = 0x00000004
	GLX_RGBA_BIT         = 0x00000001
	GLX_COLOR_INDEX_BIT  = 0x00000002
	GLX_NONE             = 0x8000
	GLX_SLOW_CONFIG      = 0x8001
	GLX_TRUE_COLOR       = 0x8002
	GLX_DIRECT_COLOR     = 0x8003
	GLX_PSEUDO_COLOR     = 0x8004
	GLX_STATIC_COLOR     = 0x8005
	GLX_GRAY_SCALE       = 0x8006
	GLX_STATIC_GRAY      = 0x8007
	GLX_TRANSPARENT_RGB  = 0x8008
	GLX_VISUAL_ID        = 0x800B
	GLX_SCREEN           = 0x800C
	GLX_DRAWABLE_TYPE    = 0x8010
	GLX_RENDER_TYPE      = 0x8011
	GLX_X_RENDERABLE     = 0x8012
	GLX_FBCONFIG_ID      = 0x8013
	GLX_RGBA_TYPE        = 0x8014
	GLX_COLOR_INDEX_TYPE = 0x8015
	GLX_SAMPLE_BUFFERS   = 0x186a0
	GLX_SAMPLES          = 0x186a1

	GLX_CONTEXT_DEBUG_BIT_ARB                 = 0x00000001
	GLX_CONTEXT_FORWARD_COMPATIBLE_BIT_ARB    = 0x00000002
	GLX_CONTEXT_MAJOR_VERSION_ARB             = 0x2091
	GLX_CONTEXT_MINOR_VERSION_ARB             = 0x2092
	GLX_CONTEXT_FLAGS_ARB                     = 0x2094
	GLX_CONTEXT_CORE_PROFILE_BIT_ARB          = 0x00000001
	GLX_CONTEXT_COMPATIBILITY_PROFILE_BIT_ARB = 0x00000002
	GLX_CONTEXT_PROFILE_MASK_ARB              = 0x9126
)
