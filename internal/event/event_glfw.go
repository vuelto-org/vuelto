//go:build (windows || linux || darwin || freebsd || netbsd) && !x11 && !wayland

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

package event

import (
	backend "vuelto.pp.ua/internal/event/glfw"
	windowing "vuelto.pp.ua/internal/window"
)

type Event = backend.Event
type State = backend.State
type Key = backend.Key
type Setting = backend.Setting

var (
	KeyMap         = backend.KeyMap
	STICKY_KEYS    = backend.STICKY_KEYS
	DISABLE_CURSOR = backend.DISABLE_CURSOR
	PRESSED        = backend.PRESSED
	RELEASED       = backend.RELEASED
)

func Init(window *windowing.Window) *Event {
	return backend.Init(window)
}
