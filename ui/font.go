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
	"errors"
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
	f.context.Window.SetCurrent()

	vertexShader, err := gl.NewShader(gl.VertexShader{
		WebShader:     ushaders.WebVShader,
		DesktopShader: ushaders.DesktopVShader,
	})

	if err != nil {
		return fmt.Errorf("Failed to create a new VertexShader used for font\n %s", err)
	}

	fragmentShader, err := gl.NewShader(gl.FragmentShader{
		WebShader:     ushaders.WebFShader,
		DesktopShader: ushaders.DesktopFShader,
	})

	if err != nil {
		return fmt.Errorf("Failed to create a new FragmentShader used for font\n %s", err)
	}

	vertexShader.Compile()
	defer vertexShader.Delete()

	fragmentShader.Compile()
	defer fragmentShader.Delete()

	program := gl.NewProgram(*vertexShader, *fragmentShader)
	program.Link()

	program.Use()

	location, err := program.UniformLocation("uniformColor")
	location.Set(1, 1, 1, 1)
	if err != nil {
		return fmt.Errorf("Failed to find uniformColor location used for font\n %s", err)
	}

	location, err = program.UniformLocation("useTexture")
	location.SetBool(true)
	if err != nil {
		return fmt.Errorf("Failed to find useTexture location used for font\n %s", err)
	}

	indices := []uint16{
		0, 1, 3,
		1, 2, 3,
	}

	var file *font.Font
	switch fontFile := f.file.(type) {
	case string:
		file = font.Load(f.context.Window.Width, f.context.Window.Height, fontFile, f.text, f.size)
	case FontPath:
		file = font.Load(f.context.Window.Width, f.context.Window.Height, fontFile.Path, f.text, f.size)
	case FontEmbed:
		file = font.LoadAsEmbed(f.context.Window.Width, f.context.Window.Height, fontFile.Filesystem, fontFile.Font, f.text, f.size)
	case FontHTTP:
		file = font.LoadAsHTTP(f.context.Window.Width, f.context.Window.Height, fontFile.Url, f.text, f.size)
	default:
		return errors.New("Failed to detect font type")
	}

	texture := gl.GenTexture()
	texture.Bind()
	texture.Configure(file, gl.NEAREST)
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
	buffer.Bind(gl.VA, gl.VBO, gl.EBO)

	buffer.Data()
	gl.SetupVertexAttrib(program)

	f.context.Window.UnsetCurrent()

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
