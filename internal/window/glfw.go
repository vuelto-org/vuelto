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

package windowing

import (
	"image"
	"runtime"

	"vuelto.pp.ua/internal/window/glfw"
)

type Window struct {
	Resizable bool

	GlfwGLMajor int
	GlfwGLMinor int
	GlfwWindow  *glfw.Window

	Title        string
	Width        int
	Height       int
	Transparency bool
}

var glfwInit bool

func InitWindow() (*Window, error) {
	if !glfwInit {
		runtime.LockOSThread()

		if err := glfw.Init(); err != nil {
			return nil, err
		}
		glfwInit = true
	}

	return &Window{}, nil
}

func (w *Window) Create() error {
	if w.Resizable {
		glfw.WindowHint(glfw.Resizable, glfw.True)
	} else {
		glfw.WindowHint(glfw.Resizable, glfw.False)
	}

	if w.Transparency {
		glfw.WindowHint(glfw.TransparentFramebuffer, glfw.True)
	} else {
		glfw.WindowHint(glfw.TransparentFramebuffer, glfw.False)
	}

	if w.GlfwGLMajor != 0 {
		glfw.WindowHint(glfw.ContextVersionMajor, w.GlfwGLMajor)
	}
	if w.GlfwGLMinor != 0 {
		glfw.WindowHint(glfw.ContextVersionMinor, w.GlfwGLMinor)
	}

	if w.GlfwGLMajor >= 3 {
		glfw.WindowHint(glfw.OpenGLProfile, glfw.OpenGLCompatProfile)

		if runtime.GOOS == "darwin" {
			glfw.WindowHint(glfw.OpenGLForwardCompatible, glfw.True)
		}
	}

	var err error
	w.GlfwWindow, err = glfw.CreateWindow(w.Width, w.Height, w.Title, 0, 0)
	if err != nil {
		return err
	}

	return nil
}

func (w *Window) ResizingCallback(inputFunc func(*Window, int, int)) {
	w.GlfwWindow.SetFramebufferSizeCallback(func(win *glfw.Window, newWidth, newHeight int) {
		inputFunc(w, newWidth, newHeight)
	})
}

func (w *Window) SetResizable(resizable bool) {
	if resizable {
		w.GlfwWindow.SetAttrib(glfw.Resizable, glfw.True)
	} else {
		w.GlfwWindow.SetAttrib(glfw.Resizable, glfw.False)
	}
}

func (w *Window) SetTransparency(opacity float32) {
	w.GlfwWindow.SetOpacity(opacity)
}

func (w *Window) SetTitle(title string) {
	w.GlfwWindow.SetTitle(title)
}

func (w *Window) SetIcon(icon image.Image) {
	width, height, pixels := iconPixels(icon)
	w.GlfwWindow.SetIcon(width, height, pixels)
}

func (w *Window) SetSize(width, height int) {
	w.GlfwWindow.SetSize(width, height)
}

func (w *Window) MouseButtonDown(button int) bool {
	return w.GlfwWindow.GetMouseButton(button) == glfw.Press
}

func (w *Window) GetSize() (int, int) {
	return w.GlfwWindow.GetSize()
}

func (w *Window) Close() bool {
	for !w.GlfwWindow.ShouldClose() {
		return false
	}
	return true
}

func (w *Window) HandleEvents() {
	glfw.PollEvents()
}

// DispatchFirstFrameEvent is a no-op outside the browser.
func DispatchFirstFrameEvent() {}

func (w *Window) UpdateBuffers() {
	w.GlfwWindow.SwapBuffers()
}

func (w *Window) ShouldClearAfterPresent() bool {
	return true
}

func (w *Window) ContextCurrent() {
	w.GlfwWindow.MakeContextCurrent()
}

func (w *Window) UnsetContext() {
	glfw.DetachCurrentContext()
}

func (w *Window) Destroy() {
	w.GlfwWindow.Destroy()
}
