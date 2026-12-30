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

type Font struct {
	size float32
	text string
	file any

	coordinates *vuelto.Vector2D
	shapeSize   *vuelto.Vector2D
	anchor      Anchor

	buffer  *gl.Buffer
	texture *gl.Texture
	indices []uint16
	program *gl.Program

	context *Context
}

func (f *Font) loadFont() error {
	var file *font.Font
	var err error
	switch fontFile := f.file.(type) {
	case string:
		file, err = font.Load(f.context.Window.Width, f.context.Window.Height, fontFile, f.text, f.size)
	case FontPath:
		file, err = font.Load(f.context.Window.Width, f.context.Window.Height, fontFile.Path, f.text, f.size)
	case FontEmbed:
		file, err = font.LoadAsEmbed(f.context.Window.Width, f.context.Window.Height, fontFile.Filesystem, fontFile.Font, f.text, f.size)
	case FontHTTP:
		file, err = font.LoadAsHTTP(f.context.Window.Width, f.context.Window.Height, fontFile.Url, f.text, f.size)
	default:
		return fmt.Errorf("ui.Font.loadFont: unsupported source type %T (expected string, FontPath, FontEmbed, or FontHTTP)", f.file)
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

	position := (Coordinates{
		Coordinates: *f.coordinates,
		Anchor:      f.anchor,
	}).position(*vuelto.NewVector2D(file.Width, file.Height))
	x, y := position.Pos()

	vertices := []float32{
		x, y, 0.0, 0.0, 1.0,
		x, y - file.Height, 0.0, 0.0, 0.0,
		x + file.Width, y - file.Height, 0.0, 1.0, 0.0,
		x + file.Width, y, 0.0, 1.0, 1.0,
	}

	buffer := gl.GenBuffers(vertices, indices)
	if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		texture.Delete()
		return fmt.Errorf("ui.Font.loadFont: %w", err)
	}

	buffer.Data()
	gl.SetupVertexAttrib(program)
	cleanup = false

	f.buffer = buffer
	f.texture = texture
	f.indices = indices
	f.program = program
	f.shapeSize = vuelto.NewVector2D(file.Width, file.Height)

	return nil
}

func (f *Font) draw() {
	f.context.Renderer.Window.SetCurrent()

	width, height := f.shapeSize.Pos()
	position := (Coordinates{
		Coordinates: *f.coordinates,
		Anchor:      f.anchor,
	}).position(*f.shapeSize)
	x, y := position.Pos()

	vertices := []float32{
		x, y, 0.0, 0.0, 1.0,
		x, y - height, 0.0, 0.0, 0.0,
		x + width, y - height, 0.0, 1.0, 0.0,
		x + width, y, 0.0, 1.0, 1.0,
	}

	f.program.Use()
	f.buffer.Bind(gl.VA, gl.VBO, gl.EBO)
	f.buffer.Update(vertices)

	f.texture.Bind()
	gl.DrawElements(f.indices)
	f.texture.UnBind()

	f.buffer.UnBind(gl.VA, gl.VBO, gl.EBO)
	f.program.UnUse()

	f.context.Renderer.Window.UnsetCurrent()
}
