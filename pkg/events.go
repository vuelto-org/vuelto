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

package vuelto

import "vuelto.pp.ua/internal/event"

type MouseButton = event.MouseButton

const (
	MouseLeft   = event.MouseLeft
	MouseRight  = event.MouseRight
	MouseMiddle = event.MouseMiddle
)

var (
	Keys             = event.KeyMap
	keyState         = make(map[event.Key]bool)
	mouseButtonState = make(map[MouseButton]bool)
)

func (w *Window) KeyPressed(key event.Key) bool {
	return w.Event.Key(key) == event.PRESSED
}

func (w *Window) KeyReleased(key event.Key) bool {
	return w.Event.Key(key) == event.RELEASED
}

func (w *Window) KeyPressedOnce(key event.Key) bool {
	if pressed := w.KeyPressed(key); pressed && !keyState[key] {
		keyState[key] = true
		return true
	} else if !pressed {
		keyState[key] = false
	}
	return false
}

func (w *Window) MousePos() *Vector2D {
	return NewVector2D(w.Event.MousePos())
}

func (w *Window) MousePressed(button MouseButton) bool {
	return w.Event.MouseButton(int(button)) == event.PRESSED
}

func (w *Window) MouseReleased(button MouseButton) bool {
	return w.Event.MouseButton(int(button)) == event.RELEASED
}

func (w *Window) MousePressedOnce(button MouseButton) bool {
	if !w.MousePressed(button) {
		mouseButtonState[button] = false
		return false
	}
	if mouseButtonState[button] {
		return false
	}
	mouseButtonState[button] = true
	return true
}
