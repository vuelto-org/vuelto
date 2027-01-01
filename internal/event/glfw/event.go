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

package glfw

import (
	windowing "vuelto.pp.ua/internal/window"
	glfwlib "vuelto.pp.ua/internal/window/glfw"
)

type Event struct {
	Window *windowing.Window
}

type State struct {
	State glfwlib.Action
}

type Key struct {
	Key glfwlib.Key
}

type Setting struct {
	Mode  glfwlib.InputMode
	True  int
	False int
}

var (
	STICKY_KEYS = Setting{
		Mode:  glfwlib.StickyKeysMode,
		True:  glfwlib.True,
		False: glfwlib.False,
	}
	DISABLE_CURSOR = Setting{
		Mode:  glfwlib.CursorMode,
		True:  glfwlib.CursorDisabled,
		False: glfwlib.CursorNormal,
	}

	PRESSED  = State{glfwlib.Press}
	RELEASED = State{glfwlib.Release}
)

func Init(window *windowing.Window) *Event {
	return &Event{
		Window: window,
	}
}

func (e *Event) SetSetting(setting Setting, value bool) {
	if value {
		e.Window.GlfwWindow.SetInputMode(setting.Mode, setting.True)
	} else {
		e.Window.GlfwWindow.SetInputMode(setting.Mode, setting.False)
	}
}

func (e *Event) Key(key Key) State {
	return State{e.Window.GlfwWindow.GetKey(key.Key)}
}

func (e *Event) MousePos() (float32, float32) {
	x, y := e.Window.GlfwWindow.GetCursorPos()
	return float32(x), float32(y)
}

func (e *Event) MouseButton(button int) State {
	if e.Window != nil && e.Window.MouseButtonDown(button) {
		return PRESSED
	}
	return RELEASED
}
