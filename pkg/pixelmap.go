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
	"vuelto.pp.ua/internal/image"
)

type Pixelmap struct {
	Texture  map[int]map[int][4]int
	Renderer *Renderer2D

	Width  int
	Height int

	vertices []float32
	indices  []uint16
	program  *gl.Program
	buffer   *gl.Buffer
	texture  *gl.Texture
}

// Loads a new pixelmap and returns a Pixelmap struct. Can be later drawn using Draw() method
func (r *Renderer2D) NewPixelmap() (*Pixelmap, error) {
	r.Window.SetCurrent()
	defer r.Window.UnsetCurrent()

	program, err := compileProgram("Renderer2D.NewPixelmap")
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
		-1, 1, 0.0, 0.0, 0.0,
		-1, -1, 0.0, 0.0, 1.0,
		1, -1, 0.0, 1.0, 1.0,
		1, 1, 0.0, 1.0, 0.0,
	}

	location, err := program.UniformLocation("uniformColor")
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.NewPixelmap: look up uniform: %w", err)
	}
	if err := location.Set(0, 0, 0, 1.0); err != nil {
		return nil, fmt.Errorf("Renderer2D.NewPixelmap: set uniform \"uniformColor\": %w", err)
	}

	location, err = program.UniformLocation("useTexture")
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.NewPixelmap: look up uniform: %w", err)
	}
	location.SetBool(true)

	indices := []uint16{
		0, 1, 3,
		1, 2, 3,
	}

	pixelImg, err := image.LoadPixelmap(nil, r.Window.Width, r.Window.Height)
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.NewPixelmap: %w", err)
	}

	texture := gl.GenTexture()
	texture.Bind()
	if err := texture.Configure(pixelImg, gl.NEAREST); err != nil {
		texture.UnBind()
		texture.Delete()
		return nil, fmt.Errorf("Renderer2D.NewPixelmap: configure texture: %w", err)
	}
	texture.UnBind()

	buffer := gl.GenBuffers(vertices, indices)
	if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		texture.Delete()
		return nil, fmt.Errorf("Renderer2D.NewPixelmap: %w", err)
	}
	buffer.Data()
	gl.SetupVertexAttrib(program)
	if err := buffer.UnBind(gl.VA, gl.VBO, gl.EBO); err != nil {
		texture.Delete()
		return nil, fmt.Errorf("Renderer2D.NewPixelmap: %w", err)
	}
	program.UnUse()
	cleanup = false

	return &Pixelmap{
		Renderer: r,
		Width:    r.Window.Width,
		Height:   r.Window.Height,

		vertices: vertices,
		indices:  indices,
		program:  program,
		buffer:   buffer,
		texture:  texture,
	}, nil
}

// SetPixel assigns an RGBA color to the (x, y) coordinate.
func (p *Pixelmap) SetPixel(x, y int, color [4]int) {
	if x < 0 || x >= p.Width || y < 0 || y >= p.Height {
		return
	}

	if p.Texture == nil {
		p.Texture = make(map[int]map[int][4]int)
	}

	if p.Texture[x] == nil {
		p.Texture[x] = make(map[int][4]int)
	}

	p.Texture[x][y] = [4]int{color[0], color[1], color[2], color[3]}
}

// Draw renders the pixelmap on the screen.
func (p *Pixelmap) Draw() error {
	p.Renderer.Window.SetCurrent()
	defer p.Renderer.Window.UnsetCurrent()

	p.program.Use()
	defer p.program.UnUse()

	pixelImg, err := image.LoadPixelmap(p.Texture, p.Renderer.Window.Width, p.Renderer.Window.Height)
	if err != nil {
		return fmt.Errorf("Pixelmap.Draw: %w", err)
	}

	p.texture.Bind()
	if err := p.texture.Configure(pixelImg, gl.NEAREST); err != nil {
		p.texture.UnBind()
		return fmt.Errorf("Pixelmap.Draw: configure texture: %w", err)
	}
	p.texture.UnBind()

	if err := p.buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return fmt.Errorf("Pixelmap.Draw: %w", err)
	}
	p.buffer.Update(p.vertices)

	p.texture.Bind()
	gl.DrawElements(p.indices)
	p.texture.UnBind()

	if err := p.buffer.UnBind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return fmt.Errorf("Pixelmap.Draw: %w", err)
	}

	return nil
}
