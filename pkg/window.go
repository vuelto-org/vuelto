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

import (
	"fmt"
	"image"
	"log"
	"os"
	"time"

	"vuelto.pp.ua/internal/event"
	"vuelto.pp.ua/internal/gl"
	windowing "vuelto.pp.ua/internal/window"
)

const framerateWarningInterval = 5 * time.Second

var primaryWindow *Window

type Window struct {
	Window               *windowing.Window
	Title                string
	Width, Height        int
	FPS                  int
	startTime            time.Time
	lastFramerateWarning time.Time
	delta                float64
	NotFirstLoop         bool
	firstFramePresented  bool
	firstFrameCallbacks  []func(*Window)

	Event *event.Event
}

func frameBufferSizeCallback(window *windowing.Window, newWidth, newHeight int) {
	gl.Viewport(0, 0, newWidth, newHeight)
}

// Creates a new window and returns a Window struct.
func NewWindow(title string, width, height int, resizable bool, transparent bool) (*Window, error) {
	window, err := windowing.InitWindow()
	if err != nil {
		return nil, fmt.Errorf("Failed to init the window module\n %s", err)
	}
	defer window.Close()

	window.GlfwGLMajor = 3
	window.GlfwGLMinor = 3

	window.Title = title
	window.Width = width
	window.Height = height

	window.Resizable = resizable
	window.Transparency = transparent

	err = window.Create()
	if err != nil {
		return nil, fmt.Errorf("Failed to create a new window\n %s", err)
	}

	window.ResizingCallback(frameBufferSizeCallback)

	window.ContextCurrent()

	events := event.Init(window)

	err = gl.Init()
	if err != nil {
		return nil, fmt.Errorf("Failed to init the GL module\n %s", err)
	}

	gl.Enable(gl.BLEND)
	gl.EnableBlend()

	w := &Window{
		Window:    window,
		Title:     title,
		Width:     width,
		Height:    height,
		Event:     events,
		FPS:       60,
		startTime: time.Now(),
	}
	if primaryWindow == nil {
		primaryWindow = w
	}

	return w, nil
}

// Set callback to the resize of the window
func (w *Window) SetResizeCallback(callback func(window *Window, newWidth, newHeight int)) {
	w.Window.ResizingCallback(func(window *windowing.Window, newWidth, newHeight int) {
		gl.Viewport(0, 0, newWidth, newHeight)
		callback(w, newWidth, newHeight)
	})
}

// Sets the resizable attribute of the window.
func (w *Window) SetResizable(resizable bool) {
	w.Window.SetResizable(resizable)
}

// Sets the title of the window.
func (w *Window) SetTitle(title string) {
	w.Window.SetTitle(title)
}

// Sets the window icon. Pass nil to leave the current icon unchanged.
// Wayland requires a compositor that supports the optional xdg_toplevel_icon_v1 protocol.
func (w *Window) SetIcon(icon image.Image) {
	w.Window.SetIcon(icon)
}

// Sets the size of the window.
func (w *Window) SetSize(width, height int) {
	w.Window.SetSize(width, height)
}

// Returns the size of the window.
func (w *Window) GetSize() (int, int) {
	return w.Window.GetSize()
}

// OnFirstFrame registers a callback that runs once after the first Refresh presents a frame.
// The callback runs during Refresh. If the first frame was already presented, the callback
// runs immediately when registered.
func (w *Window) OnFirstFrame(callback func(*Window)) {
	if callback == nil {
		return
	}

	if w.firstFramePresented {
		callback(w)
		return
	}

	w.firstFrameCallbacks = append(w.firstFrameCallbacks, callback)
}

func (w *Window) signalFirstFrame() {
	if w.firstFramePresented {
		return
	}

	w.firstFramePresented = true
	windowing.DispatchFirstFrameEvent()

	callbacks := w.firstFrameCallbacks
	w.firstFrameCallbacks = nil
	for _, callback := range callbacks {
		callback(w)
	}
}

// Function created for a loop. Returns true when being closed, and returns false when being active.
func (w *Window) Close() bool {
	for !w.Window.Close() {
		return false
	}
	return true
}

// Refreshes the window. Multi-window applications are paced once by the primary window.
func (w *Window) Refresh() {
	w.SetCurrent()

	w.Window.HandleEvents()

	elapsed := time.Since(w.startTime)

	if w == primaryWindow && w.FPS > 0 {
		expectedTime := time.Second / time.Duration(w.FPS)
		sleepTime := expectedTime - elapsed

		if sleepTime > 0 {
			time.Sleep(sleepTime)
		} else if w.NotFirstLoop {
			now := time.Now()
			if _, enabled := os.LookupEnv("VUELTO_DISABLE_FRAMERATE_WARNINGS"); !enabled &&
				(w.lastFramerateWarning.IsZero() || now.Sub(w.lastFramerateWarning) >= framerateWarningInterval) {
				log.Println("\033[33m WARNING: Application is running at a lower framerate then originally set. \033[0m")
				log.Println("\033[33m To disable these warnings, please refer to the docs. \033[0m")
				w.lastFramerateWarning = now
			}
		}
	}

	w.Window.UpdateBuffers()
	if w.Window.ShouldClearAfterPresent() {
		gl.Clear()
	}
	w.signalFirstFrame()

	if !w.NotFirstLoop {
		w.NotFirstLoop = true
	}

	now := time.Now()
	w.delta = now.Sub(w.startTime).Seconds()
	w.startTime = now
	w.UnsetCurrent()
}

// Sets the context of the window to the current context. (Only use when having multiple windows)
func (w *Window) SetCurrent() {
	w.Window.ContextCurrent()
}

// Unset the context of the window. (Only use when having multiple windows)
func (w *Window) UnsetCurrent() {
	w.Window.UnsetContext()
}

// Destroys the window and cleans up the memory.
func (w *Window) Destroy() {
	w.Window.Destroy()
}

func (w *Window) GetDeltaTime() float32 {
	return float32(w.delta)
}

func (w *Window) SetFPS(fps int) {
	if fps > 0 {
		w.FPS = fps
	}
}

func (w *Window) GetFPS() int {
	return w.FPS
}
