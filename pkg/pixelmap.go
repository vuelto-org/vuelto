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

	program, err := compileProgram("pixelmap")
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
		return nil, fmt.Errorf("create pixelmap: find uniformColor location: %w", err)
	}
	location.Set(0, 0, 0, 1.0)

	location, err = program.UniformLocation("useTexture")
	if err != nil {
		return nil, fmt.Errorf("create pixelmap: find useTexture location: %w", err)
	}
	location.SetBool(true)

	indices := []uint16{
		0, 1, 3,
		1, 2, 3,
	}

	texture := gl.GenTexture()
	texture.Bind()
	if err := texture.Configure(image.LoadPixelmap(nil, r.Window.Width, r.Window.Height), gl.NEAREST); err != nil {
		texture.UnBind()
		texture.Delete()
		return nil, fmt.Errorf("create pixelmap: configure texture: %w", err)
	}
	texture.UnBind()

	buffer := gl.GenBuffers(vertices, indices)
	if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		texture.Delete()
		return nil, fmt.Errorf("create pixelmap: bind buffers: %w", err)
	}
	buffer.Data()
	gl.SetupVertexAttrib(program)
	buffer.UnBind(gl.VA, gl.VBO, gl.EBO)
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
func (p *Pixelmap) Draw() {
	p.Renderer.Window.SetCurrent()

	p.program.Use()

	p.texture.Bind()
	if err := p.texture.Configure(image.LoadPixelmap(p.Texture, p.Renderer.Window.Width, p.Renderer.Window.Height), gl.NEAREST); err != nil {
		p.texture.UnBind()
		p.Renderer.Window.UnsetCurrent()
		return
	}
	p.texture.UnBind()

	p.buffer.Bind(gl.VA, gl.VBO, gl.EBO)
	p.buffer.Update(p.vertices)

	p.texture.Bind()
	gl.DrawElements(p.indices)
	p.texture.UnBind()

	p.buffer.UnBind(gl.VA, gl.VBO, gl.EBO)
	p.program.UnUse()

	p.Renderer.Window.UnsetCurrent()
}
