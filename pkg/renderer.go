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

	"vuelto.pp.ua/internal/gl"
	"vuelto.pp.ua/internal/gl/ushaders"
)

type Renderer2D struct {
	Window *Window
}

// compileProgram compiles and links the default vertex/fragment shader pair.
// The returned program is ready to use; callers own it and must delete it.
func compileProgram(label string) (*gl.Program, error) {
	vertexShader, err := gl.NewShader(gl.VertexShader{
		WebShader:     ushaders.WebVShader,
		DesktopShader: ushaders.DesktopVShader,
	})
	if err != nil {
		return nil, fmt.Errorf("create vertex shader for %s: %w", label, err)
	}
	defer vertexShader.Delete()

	fragmentShader, err := gl.NewShader(gl.FragmentShader{
		WebShader:     ushaders.WebFShader,
		DesktopShader: ushaders.DesktopFShader,
	})
	if err != nil {
		return nil, fmt.Errorf("create fragment shader for %s: %w", label, err)
	}
	defer fragmentShader.Delete()

	if err := vertexShader.Compile(); err != nil {
		return nil, fmt.Errorf("compile vertex shader for %s: %w", label, err)
	}
	if err := fragmentShader.Compile(); err != nil {
		return nil, fmt.Errorf("compile fragment shader for %s: %w", label, err)
	}

	program := gl.NewProgram(*vertexShader, *fragmentShader)
	if err := program.Link(); err != nil {
		return nil, fmt.Errorf("link shader program for %s: %w", label, err)
	}

	return program, nil
}

// Creates a new renderer thats connected to the window.
func (w *Window) NewRenderer2D() *Renderer2D {
	return &Renderer2D{
		Window: w,
	}
}
