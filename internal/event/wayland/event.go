//go:build (linux || freebsd || netbsd) && wayland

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

import windowing "vuelto.pp.ua/internal/window"

type Event struct {
	Window *windowing.Window
}

type State struct {
	State int
}

type Key struct {
	Key uintptr
}

type Setting struct {
	Mode  int
	True  int
	False int
}

var (
	STICKY_KEYS    = Setting{Mode: settingStickyKeys, True: 1, False: 0}
	DISABLE_CURSOR = Setting{Mode: settingDisableCursor, True: 1, False: 0}

	PRESSED  = State{1}
	RELEASED = State{0}
)

const (
	settingStickyKeys = iota + 1
	settingDisableCursor
)

func Init(window *windowing.Window) *Event {
	return &Event{Window: window}
}

func (e *Event) SetSetting(setting Setting, value bool) {
	if e.Window == nil {
		return
	}

	switch setting.Mode {
	case settingStickyKeys:
		e.Window.SetStickyKeys(value)
	case settingDisableCursor:
		e.Window.SetCursorDisabled(value)
	}
}

func (e *Event) Key(key Key) State {
	if e.Window != nil && e.Window.KeyDown(key.Key) {
		return PRESSED
	}
	return RELEASED
}

func (e *Event) MousePos() (float32, float32) {
	if e.Window == nil {
		return 0, 0
	}
	x, y := e.Window.CursorPosition()
	return float32(x), float32(y)
}

func (e *Event) MouseButton(button int) State {
	if e.Window != nil && e.Window.MouseButtonDown(button) {
		return PRESSED
	}
	return RELEASED
}
