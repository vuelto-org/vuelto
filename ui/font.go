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

package ui

import (
	"embed"
	"fmt"

	"vuelto.pp.ua/internal/font"
	"vuelto.pp.ua/internal/gl"
	"vuelto.pp.ua/internal/gl/ushaders"
	vuelto "vuelto.pp.ua/pkg"
)

type FontEmbed struct {
	Filesystem embed.FS
	Font       string
}

type FontHTTP struct {
	Url string
}

type FontPath struct {
	Path string
}

type Label struct {
	Size float32
	Text string
	File any

	coordinates *vuelto.Vector2D
	shapeSize   *vuelto.Vector2D
	anchor      Anchor

	buffer   *gl.Buffer
	texture  *gl.Texture
	indices  []uint16
	program  *gl.Program
	vertices [20]float32
	lastPos  vuelto.Vector2D

	context *Context
}

func texturedQuadVertices(pos, size vuelto.Vector2D) [20]float32 {
	x, y := pos.Pos()
	w, h := size.Pos()
	return [20]float32{
		x, y, 0.0, 0.0, 1.0,
		x, y - h, 0.0, 0.0, 0.0,
		x + w, y - h, 0.0, 1.0, 0.0,
		x + w, y, 0.0, 1.0, 1.0,
	}
}

func (f *Label) loadFont() error {
	var file *font.Font
	var err error
	winW, winH := f.context.Window.Width, f.context.Window.Height
	switch fontFile := f.File.(type) {
	case string:
		file, err = font.Load(winW, winH, fontFile, f.Text, f.Size)
	case FontPath:
		file, err = font.Load(winW, winH, fontFile.Path, f.Text, f.Size)
	case FontEmbed:
		file, err = font.LoadAsEmbed(winW, winH, fontFile.Filesystem, fontFile.Font, f.Text, f.Size)
	case FontHTTP:
		file, err = font.LoadAsHTTP(winW, winH, fontFile.Url, f.Text, f.Size)
	default:
		return fmt.Errorf("ui.Font.loadFont: unsupported source type %T (expected string, FontPath, FontEmbed, or FontHTTP)", f.File)
	}
	if err != nil {
		return fmt.Errorf("ui.Font.loadFont: load source: %w", err)
	}

	f.context.Window.SetCurrent()
	defer f.context.Window.UnsetCurrent()

	vertexShader, err := gl.NewShader(gl.VertexShader{
		WebShader:     ushaders.WebVShader,
		DesktopShader: ushaders.DesktopVShader,
	})
	if err != nil {
		return fmt.Errorf("ui.Font.loadFont: create vertex shader: %w", err)
	}
	defer vertexShader.Delete()

	fragmentShader, err := gl.NewShader(gl.FragmentShader{
		WebShader:     ushaders.WebFShader,
		DesktopShader: ushaders.DesktopFShader,
	})
	if err != nil {
		return fmt.Errorf("ui.Font.loadFont: create fragment shader: %w", err)
	}
	defer fragmentShader.Delete()

	if err := vertexShader.Compile(); err != nil {
		return fmt.Errorf("ui.Font.loadFont: compile vertex shader: %w", err)
	}
	if err := fragmentShader.Compile(); err != nil {
		return fmt.Errorf("ui.Font.loadFont: compile fragment shader: %w", err)
	}

	program := gl.NewProgram(*vertexShader, *fragmentShader)
	if err := program.Link(); err != nil {
		return fmt.Errorf("ui.Font.loadFont: link shader program: %w", err)
	}
	program.Use()
	defer program.UnUse()

	cleanup := true
	defer func() {
		if cleanup {
			program.Delete()
		}
	}()

	location, err := program.UniformLocation("uniformColor")
	if err != nil {
		return fmt.Errorf("ui.Font.loadFont: look up uniform: %w", err)
	}
	if err := location.Set(1, 1, 1, 1); err != nil {
		return fmt.Errorf("ui.Font.loadFont: set uniform \"uniformColor\": %w", err)
	}

	location, err = program.UniformLocation("useTexture")
	if err != nil {
		return fmt.Errorf("ui.Font.loadFont: look up uniform: %w", err)
	}
	location.SetBool(true)

	indices := []uint16{
		0, 1, 3,
		1, 2, 3,
	}

	texture := gl.GenTexture()
	texture.Bind()
	if err := texture.Configure(file, gl.NEAREST); err != nil {
		texture.UnBind()
		texture.Delete()
		return fmt.Errorf("ui.Font.loadFont: configure texture: %w", err)
	}
	texture.UnBind()

	size := vuelto.Vector2D{X: file.Width, Y: file.Height}
	pos := (Coordinates{
		Coordinates: *f.coordinates,
		Anchor:      f.anchor,
	}).position(size)
	vertices := texturedQuadVertices(pos, size)

	buffer := gl.GenBuffers(vertices[:], indices)
	if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		texture.Delete()
		return fmt.Errorf("ui.Font.loadFont: %w", err)
	}

	buffer.Data()
	gl.SetupVertexAttrib(program)
	_ = buffer.UnBind(gl.VA, gl.VBO, gl.EBO)
	cleanup = false

	f.buffer = buffer
	f.texture = texture
	f.indices = indices
	f.program = program
	f.vertices = vertices
	f.lastPos = pos
	f.shapeSize = vuelto.NewVector2D(file.Width, file.Height)

	return nil
}

func (f *Label) draw() {
	f.context.Renderer.Window.SetCurrent()

	size := *f.shapeSize
	pos := (Coordinates{
		Coordinates: *f.coordinates,
		Anchor:      f.anchor,
	}).position(size)

	f.program.Use()
	f.buffer.Bind(gl.VA, gl.VBO, gl.EBO)
	if pos != f.lastPos {
		f.vertices = texturedQuadVertices(pos, size)
		f.buffer.Update(f.vertices[:])
		f.lastPos = pos
	}

	f.texture.Bind()
	gl.DrawElements(f.indices)
	f.texture.UnBind()

	f.buffer.UnBind(gl.VA, gl.VBO, gl.EBO)
	f.program.UnUse()

	f.context.Renderer.Window.UnsetCurrent()
}
