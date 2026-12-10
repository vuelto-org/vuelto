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
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	xkbContextNoFlags       = 0
	xkbKeymapFormatTextV1   = 1
	xkbKeymapCompileNoFlags = 0
)

var (
	xkbAvailable bool

	cXkbContextNew          func(flags uint32) uintptr
	cXkbContextUnref        func(ctx uintptr)
	cXkbKeymapNewFromString func(ctx uintptr, str *byte, format uint32, flags uint32) uintptr
	cXkbKeymapUnref         func(keymap uintptr)
	cXkbStateNew            func(keymap uintptr) uintptr
	cXkbStateUnref          func(state uintptr)
	cXkbStateUpdateMask     func(state uintptr, depressedMods, latchedMods, lockedMods, depressedLayout, latchedLayout, lockedLayout uint32) uint32
	cXkbStateKeyGetOneSym   func(state uintptr, key uint32) uint32
	cXkbKeysymToLower       func(ks uint32) uint32
)

func initXkb() {
	lib, err := loadLib("libxkbcommon.so.0", "libxkbcommon.so")
	if err != nil {
		return
	}

	purego.RegisterLibFunc(&cXkbContextNew, lib, "xkb_context_new")
	purego.RegisterLibFunc(&cXkbContextUnref, lib, "xkb_context_unref")
	purego.RegisterLibFunc(&cXkbKeymapNewFromString, lib, "xkb_keymap_new_from_string")
	purego.RegisterLibFunc(&cXkbKeymapUnref, lib, "xkb_keymap_unref")
	purego.RegisterLibFunc(&cXkbStateNew, lib, "xkb_state_new")
	purego.RegisterLibFunc(&cXkbStateUnref, lib, "xkb_state_unref")
	purego.RegisterLibFunc(&cXkbStateUpdateMask, lib, "xkb_state_update_mask")
	purego.RegisterLibFunc(&cXkbStateKeyGetOneSym, lib, "xkb_state_key_get_one_sym")
	purego.RegisterLibFunc(&cXkbKeysymToLower, lib, "xkb_keysym_to_lower")

	xkbAvailable = true
}

func XkbAvailable() bool {
	return xkbAvailable
}

func XkbContextNew() uintptr {
	if !xkbAvailable {
		return 0
	}
	return cXkbContextNew(xkbContextNoFlags)
}

func XkbContextUnref(ctx uintptr) {
	if xkbAvailable && ctx != 0 {
		cXkbContextUnref(ctx)
	}
}

func XkbKeymapNewFromString(ctx uintptr, str *byte) uintptr {
	if !xkbAvailable || ctx == 0 || str == nil {
		return 0
	}
	return cXkbKeymapNewFromString(ctx, str, xkbKeymapFormatTextV1, xkbKeymapCompileNoFlags)
}

func XkbKeymapUnref(keymap uintptr) {
	if xkbAvailable && keymap != 0 {
		cXkbKeymapUnref(keymap)
	}
}

func XkbStateNew(keymap uintptr) uintptr {
	if !xkbAvailable || keymap == 0 {
		return 0
	}
	return cXkbStateNew(keymap)
}

func XkbStateUnref(state uintptr) {
	if xkbAvailable && state != 0 {
		cXkbStateUnref(state)
	}
}

func XkbStateUpdateMask(state uintptr, depressed, latched, locked, group uint32) {
	if xkbAvailable && state != 0 {
		cXkbStateUpdateMask(state, depressed, latched, locked, 0, 0, group)
	}
}

func XkbStateKeyGetOneSym(state uintptr, evdevKey uint32) uint32 {
	if xkbAvailable && state != 0 {
		sym := cXkbStateKeyGetOneSym(state, evdevKey+8)
		if sym != 0 {
			return cXkbKeysymToLower(sym)
		}
	}
	return evdevToKeysym(evdevKey)
}

func XkbKeymapFromBytes(ctx uintptr, data []byte) uintptr {
	if len(data) == 0 {
		return 0
	}
	return XkbKeymapNewFromString(ctx, (*byte)(unsafe.Pointer(&data[0])))
}

func evdevToKeysym(code uint32) uint32 {
	if sym, ok := evdevFallbackMap[code]; ok {
		return sym
	}
	return 0
}

var evdevFallbackMap = map[uint32]uint32{
	1:   0xff1b,
	2:   0x31,
	3:   0x32,
	4:   0x33,
	5:   0x34,
	6:   0x35,
	7:   0x36,
	8:   0x37,
	9:   0x38,
	10:  0x39,
	11:  0x30,
	15:  0xff09,
	16:  0x71,
	17:  0x77,
	18:  0x65,
	19:  0x72,
	20:  0x74,
	21:  0x79,
	22:  0x75,
	23:  0x69,
	24:  0x6f,
	25:  0x70,
	28:  0xff0d,
	29:  0xffe3,
	30:  0x61,
	31:  0x73,
	32:  0x64,
	33:  0x66,
	34:  0x67,
	35:  0x68,
	36:  0x6a,
	37:  0x6b,
	38:  0x6c,
	42:  0xffe1,
	44:  0x7a,
	45:  0x78,
	46:  0x63,
	47:  0x76,
	48:  0x62,
	49:  0x6e,
	50:  0x6d,
	54:  0xffe1,
	56:  0xffe9,
	57:  0x20,
	59:  0xffbe,
	60:  0xffbf,
	61:  0xffc0,
	62:  0xffc1,
	63:  0xffc2,
	64:  0xffc3,
	65:  0xffc4,
	66:  0xffc5,
	67:  0xffc6,
	68:  0xffc7,
	87:  0xffc8,
	88:  0xffc9,
	97:  0xffe3,
	100: 0xffe9,
	103: 0xff52,
	105: 0xff51,
	106: 0xff53,
	108: 0xff54,
}
