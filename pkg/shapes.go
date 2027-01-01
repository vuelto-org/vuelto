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
)

type Line struct {
	Renderer *Renderer2D
	Pos1     *Vector2D
	Pos2     *Vector2D
	Color    [4]int

	buffer  *gl.Buffer
	program *gl.Program
	indices []uint16
}

type Rect struct {
	Renderer *Renderer2D
	Pos      *Vector2D
	Width    float32
	Height   float32
	Color    [4]int

	buffer  *gl.Buffer
	program *gl.Program
	indices []uint16
}

// Loads a new line and returns a Line struct. Can be later drawn using Draw() method
func (r *Renderer2D) NewLine(x1, y1, x2, y2 float32, color [4]int) (*Line, error) {
	r.Window.SetCurrent()
	defer r.Window.UnsetCurrent()

	program, err := compileProgram("Renderer2D.NewLine")
	if err != nil {
		return nil, err
	}
	program.Use()

	cleanup := true
	defer func() {
		if cleanup {
			program.Delete()
		}
	}()

	vertices := []float32{
		x1, y1, 0.0,
		x2, y2, 0.0,
	}

	location, err := program.UniformLocation("uniformColor")
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.NewLine: look up uniform: %w", err)
	}
	if err := location.Set(
		float32(color[0])/255,
		float32(color[1])/255,
		float32(color[2])/255,
		float32(color[3])/255,
	); err != nil {
		return nil, fmt.Errorf("Renderer2D.NewLine: set uniform \"uniformColor\": %w", err)
	}

	location, err = program.UniformLocation("useTexture")
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.NewLine: look up uniform: %w", err)
	}
	location.SetBool(false)

	indices := []uint16{
		0, 1,
	}

	buffer := gl.GenBuffers(vertices, indices)
	if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return nil, fmt.Errorf("Renderer2D.NewLine: %w", err)
	}

	buffer.Data()
	gl.SetupVertexAttrib(program)
	cleanup = false

	return &Line{
		Renderer: r,
		Pos1:     NewVector2D(x1, y1),
		Pos2:     NewVector2D(x2, y2),
		Color:    color,

		buffer:  buffer,
		program: program,
		indices: indices,
	}, nil
}

// Loads a new rect and returns a Rect struct. Can be later drawn using Draw() method
func (r *Renderer2D) NewRect(x, y, width, height float32, color [4]int) (*Rect, error) {
	r.Window.SetCurrent()
	defer r.Window.UnsetCurrent()

	program, err := compileProgram("Renderer2D.NewRect")
	if err != nil {
		return nil, err
	}
	program.Use()

	cleanup := true
	defer func() {
		if cleanup {
			program.Delete()
		}
	}()

	vertices := []float32{
		x, y, 0.0,
		x, y - height, 0.0,
		x + width, y - height, 0.0,
		x + width, y, 0.0,
	}

	location, err := program.UniformLocation("uniformColor")
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.NewRect: look up uniform: %w", err)
	}
	if err := location.Set(
		float32(color[0])/255,
		float32(color[1])/255,
		float32(color[2])/255,
		float32(color[3])/255,
	); err != nil {
		return nil, fmt.Errorf("Renderer2D.NewRect: set uniform \"uniformColor\": %w", err)
	}

	location, err = program.UniformLocation("useTexture")
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.NewRect: look up uniform: %w", err)
	}
	location.SetBool(false)

	indices := []uint16{
		0, 1, 3,
		1, 2, 3,
	}

	buffer := gl.GenBuffers(vertices, indices)
	if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return nil, fmt.Errorf("Renderer2D.NewRect: %w", err)
	}

	buffer.Data()
	gl.SetupVertexAttrib(program)
	cleanup = false

	return &Rect{
		Renderer: r,
		Width:    width,
		Height:   height,
		Pos:      NewVector2D(x, y),
		Color:    color,

		buffer:  buffer,
		program: program,
		indices: indices,
	}, nil
}

// Draws the line loaded previously
func (l *Line) Draw() error {
	l.Renderer.Window.SetCurrent()
	defer l.Renderer.Window.UnsetCurrent()

	vertices := []float32{
		l.Pos1.X, l.Pos1.Y, 0.0,
		l.Pos2.X, l.Pos2.Y, 0.0,
	}

	l.program.Use()
	defer l.program.UnUse()

	if err := l.buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return fmt.Errorf("Line.Draw: %w", err)
	}
	l.buffer.Update(vertices)
	gl.DrawElements(l.indices)
	if err := l.buffer.UnBind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return fmt.Errorf("Line.Draw: %w", err)
	}

	return nil
}

// Draws the rect loaded previously
func (r *Rect) Draw() error {
	r.Renderer.Window.SetCurrent()
	defer r.Renderer.Window.UnsetCurrent()

	vertices := []float32{
		r.Pos.X, r.Pos.Y, 0.0,
		r.Pos.X, r.Pos.Y - r.Height, 0.0,
		r.Pos.X + r.Width, r.Pos.Y - r.Height, 0.0,
		r.Pos.X + r.Width, r.Pos.Y, 0.0,
	}

	r.program.Use()
	defer r.program.UnUse()

	if err := r.buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return fmt.Errorf("Rect.Draw: %w", err)
	}
	r.buffer.Update(vertices)
	gl.DrawElements(r.indices)
	if err := r.buffer.UnBind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return fmt.Errorf("Rect.Draw: %w", err)
	}

	return nil
}
