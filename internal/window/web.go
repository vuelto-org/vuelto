//go:build js || wasm
// +build js wasm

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

package windowing

import (
	"bytes"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"os"
	"syscall/js"
	"time"

	"vuelto.pp.ua/internal/gl"
	"vuelto.pp.ua/internal/window/web"
)

type Window struct {
	Resizable bool

	JSCanvas web.Canvas

	GlfwGLMajor int
	GlfwGLMinor int

	Title        string
	Width        int
	Height       int
	Transparency bool

	lastTime  time.Time
	deltaTime float32
}

var initialized bool

func InitWindow() (*Window, error) {
	if _, enabled := os.LookupEnv("VUELTO_DISABLE_WEB_BUILD_ERRORS"); enabled == false && initialized {
		return nil, errors.New("Vuelto does NOT support having multiple windows for WASM deployment.")
	} else if !initialized {
		initialized = true
	}

	w := &Window{
		lastTime: time.Now(),
	}

	w.JSCanvas = web.Document.GetElementById("vuelto")
	if w.JSCanvas.IsNull() {
		w.JSCanvas = web.Document.CreateCanvasElement()
		w.JSCanvas.Set("id", "vuelto")
		web.Document.Body.AppendCanvasChild(w.JSCanvas)
	}

	if w.JSCanvas.IsNull() {
		return nil, errors.New("Failed to create or fetch canvas")
	}

	return w, nil
}

func (w *Window) Create() error {
	web.Document.DocumentElement.Style.Set("overflow", "hidden")
	web.Document.Body.Style.Set("overflow", "hidden")

	if w.Resizable {
		w.JSCanvas.Set("width", web.Document.DocumentElement.ClientWidth())
		w.JSCanvas.Set("height", web.Document.DocumentElement.ClientHeight())

		web.Window.AddEventListener("resize", func(this js.Value, p []js.Value) any {
			w.JSCanvas.Set("width", web.Document.DocumentElement.ClientWidth())
			w.JSCanvas.Set("height", web.Document.DocumentElement.ClientHeight())

			w.Width = web.Document.DocumentElement.ClientWidth()
			w.Height = web.Document.DocumentElement.ClientHeight()
			return nil
		})
	} else {
		w.JSCanvas.Set("width", w.Width)
		w.JSCanvas.Set("height", w.Height)
	}

	if _, enabled := os.LookupEnv("VUELTO_DISABLE_WEB_BUILD_ERRORS"); enabled == false && w.Transparency {
		return errors.New("Web doesn't support transparent windows!")
	}

	return nil
}

func (w *Window) ResizingCallback(inputFunc func(*Window, int, int)) {
	web.Window.AddEventListener("resize", func(this js.Value, p []js.Value) any {
		newWidth := web.Document.DocumentElement.ClientWidth()
		newHeight := web.Document.DocumentElement.ClientHeight()

		w.JSCanvas.Set("width", newWidth)
		w.JSCanvas.Set("height", newHeight)

		gl.Viewport(0, 0, newWidth, newHeight)

		inputFunc(w, newWidth, newHeight)
		return nil
	})
}

// DispatchFirstFrameEvent notifies browser integrations that Vuelto presented its first frame.
func DispatchFirstFrameEvent() {
	event := js.Global().Get("CustomEvent").New("vuelto:first-frame")
	js.Global().Get("window").Call("dispatchEvent", event)
}

func (w *Window) UpdateBuffers() {}

// ShouldClearAfterPresent leaves WebGL's drawing buffer intact until the browser composites it.
func (w *Window) ShouldClearAfterPresent() bool {
	return false
}

func (w *Window) SetResizable(resizable bool) {
	if resizable {
		w.JSCanvas.Set("width", web.Document.DocumentElement.ClientWidth())
		w.JSCanvas.Set("height", web.Document.DocumentElement.ClientHeight())

		web.Window.AddEventListener("resize", func(this js.Value, p []js.Value) any {
			w.JSCanvas.Set("width", web.Document.DocumentElement.ClientWidth())
			w.JSCanvas.Set("height", web.Document.DocumentElement.ClientHeight())
			return nil
		})
	} else {
		web.Window.RemoveEventListener("resize")
		w.JSCanvas.Set("width", w.Width)
		w.JSCanvas.Set("height", w.Height)
	}
}

func (w *Window) SetTransparency(alpha float32) {
	if _, enabled := os.LookupEnv("VUELTO_DISABLE_WEB_BUILD_ERRORS"); enabled == false {
		panic("SetTransparency() is not supported on web!")
	}
}

func (w *Window) SetTitle(title string) {
	web.Document.Set("title", title)
}

func (w *Window) SetIcon(icon image.Image) {
	if icon == nil || icon.Bounds().Dx() <= 0 || icon.Bounds().Dy() <= 0 {
		return
	}

	var encoded bytes.Buffer
	if err := png.Encode(&encoded, icon); err != nil {
		return
	}
	iconURL := "data:image/png;base64," + base64.StdEncoding.EncodeToString(encoded.Bytes())
	document := js.Global().Get("document")
	head := document.Get("head")
	if head.IsNull() || head.IsUndefined() {
		return
	}
	link := document.Call("querySelector", "link[rel~='icon']")
	if link.IsNull() || link.IsUndefined() {
		link = document.Call("createElement", "link")
		link.Set("rel", "icon")
		head.Call("appendChild", link)
	}
	link.Set("type", "image/png")
	link.Set("href", iconURL)
}

func (w *Window) SetSize(width, height int) {
	w.JSCanvas.Set("width", width)
	w.JSCanvas.Set("height", height)
}

func (w *Window) GetSize() (int, int) {
	return w.JSCanvas.Get("width").Int(), w.JSCanvas.Get("height").Int()
}

func (w *Window) Close() bool {
	return false
}

func (w *Window) ContextCurrent() {}

func (w *Window) UnsetContext() {}

func (w *Window) Destroy() {}

func (w *Window) HandleEvents() {
	now := time.Now()
	w.deltaTime = float32(now.Sub(w.lastTime).Seconds())
	w.lastTime = now
}

func (w *Window) GetDeltaTime() float32 {
	return w.deltaTime
}
