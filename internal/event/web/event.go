//go:build js || wasm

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

package web

import (
	"syscall/js"

	windowing "vuelto.pp.ua/internal/window"
	webapi "vuelto.pp.ua/internal/window/web"
)

type Event struct {
	Window         *windowing.Window
	IgnoreWarnings bool
}

type State struct {
	State string
}

type Key struct {
	Key string
}

type Setting struct {
	Mode  int
	True  int
	False int
}

var (
	STICKY_KEYS = Setting{
		Mode:  0,
		True:  0,
		False: 0,
	}
	DISABLE_CURSOR = Setting{
		Mode:  0,
		True:  0,
		False: 0,
	}

	PRESSED  = State{"keydown"}
	RELEASED = State{"keyup"}

	keyPressed   = make(map[string]bool)
	mousePressed = make(map[int]bool)
	mouseCords   = [2]float32{0, 0}
)

func Init(window *windowing.Window) *Event {
	webapi.Document.AddEventListener("keydown", func(this js.Value, p []js.Value) any {
		event := p[0]
		key := event.Get("key").String()

		keyPressed[key] = true

		return nil
	})

	webapi.Document.AddEventListener("keyup", func(this js.Value, p []js.Value) any {
		event := p[0]
		key := event.Get("key").String()

		keyPressed[key] = false

		return nil
	})

	webapi.Document.AddEventListener("mousemove", func(this js.Value, p []js.Value) any {
		event := p[0]

		x := event.Get("clientX").Float()
		y := event.Get("clientY").Float()

		if window != nil && !window.JSCanvas.IsNull() && !window.JSCanvas.JSCanvas.IsUndefined() {
			rect := window.JSCanvas.JSCanvas.Call("getBoundingClientRect")
			x -= rect.Get("left").Float()
			y -= rect.Get("top").Float()

			if rectW := rect.Get("width").Float(); rectW > 0 {
				x *= window.JSCanvas.Get("width").Float() / rectW
			}
			if rectH := rect.Get("height").Float(); rectH > 0 {
				y *= window.JSCanvas.Get("height").Float() / rectH
			}
		}

		mouseCords[0] = float32(x)
		mouseCords[1] = float32(y)

		return nil
	})

	webapi.Document.AddEventListener("mousedown", func(this js.Value, p []js.Value) any {
		mousePressed[mapJSButton(p[0].Get("button").Int())] = true
		return nil
	})

	webapi.Document.AddEventListener("mouseup", func(this js.Value, p []js.Value) any {
		mousePressed[mapJSButton(p[0].Get("button").Int())] = false
		return nil
	})

	return &Event{
		Window: window,
	}
}

func mapJSButton(btn int) int {
	switch btn {
	case 1:
		return 2
	case 2:
		return 1
	default:
		return btn
	}
}

func (e *Event) SetSetting(setting Setting, value bool) {
	webapi.Console.Warn("WARNING: SetSetting IS NOT WORKING IN WEB BUILDS!")
}

func (e *Event) Key(key Key) State {
	if keyPressed[key.Key] {
		return PRESSED
	}
	return RELEASED
}

func (e *Event) MousePos() (float32, float32) {
	return mouseCords[0], mouseCords[1]
}

func (e *Event) MouseButton(button int) State {
	if mousePressed[button] {
		return PRESSED
	}
	return RELEASED
}
