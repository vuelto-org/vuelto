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
	"embed"
	"fmt"

	"vuelto.pp.ua/internal/gl"
	"vuelto.pp.ua/internal/image"
	"vuelto.pp.ua/internal/image/processing"
)

type Image struct {
	Pos           *Vector2D
	Width, Height float32

	buffer  *gl.Buffer
	texture *gl.Texture
	indices []uint16
	program *gl.Program

	Renderer *Renderer2D
}

type ImageEmbed struct {
	Filesystem embed.FS
	Image      string
}

type ImageHTTP struct {
	Url string
}

type ImageOptions struct {
	Blur     float64
	Contrast float64
	Sharpen  float64
	Invert   bool
}

var ImageArray []uint32

// Loads a new image and returns a Image struct. Can be later drawn using the Draw() method
func (r *Renderer2D) LoadImage(imageFile any, x, y, width, height float32, options *ImageOptions) (*Image, error) {
	// Resolve and load the source image first so we fail before touching GL state.
	var file *image.Image
	var err error
	switch userImage := imageFile.(type) {
	case string:
		file, err = image.Load(userImage)
	case ImageEmbed:
		file, err = image.LoadAsEmbed(userImage.Filesystem, userImage.Image)
	case ImageHTTP:
		file, err = image.LoadAsHTTP(userImage.Url)
	default:
		return nil, fmt.Errorf("Renderer2D.LoadImage: unsupported image source type %T (expected string, ImageEmbed, or ImageHTTP)", imageFile)
	}
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.LoadImage: load source: %w", err)
	}

	r.Window.SetCurrent()
	defer r.Window.UnsetCurrent()

	program, err := compileProgram("Renderer2D.LoadImage")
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
		x, y, 0.0, 0.0, 0.0,
		x, y - height, 0.0, 0.0, 1.0,
		x + width, y - height, 0.0, 1.0, 1.0,
		x + width, y, 0.0, 1.0, 0.0,
	}

	location, err := program.UniformLocation("uniformColor")
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.LoadImage: look up uniform: %w", err)
	}
	if err := location.Set(0, 0, 0, 1.0); err != nil {
		return nil, fmt.Errorf("Renderer2D.LoadImage: set uniform \"uniformColor\": %w", err)
	}

	location, err = program.UniformLocation("useTexture")
	if err != nil {
		return nil, fmt.Errorf("Renderer2D.LoadImage: look up uniform: %w", err)
	}
	location.SetBool(true)

	indices := []uint16{
		0, 1, 3,
		1, 2, 3,
	}

	if options != nil && file.RGBA == nil {
		return nil, fmt.Errorf("Renderer2D.LoadImage: apply image options: decoded RGBA pixel data is unavailable")
	}

	texture := gl.GenTexture()
	texture.Bind()

	var cfgErr error
	if options != nil {
		img := file.RGBA

		if options.Blur != 0 {
			img = processing.Blur(img, options.Blur)
		}
		if options.Sharpen != 0 {
			img = processing.Sharpen(img, options.Sharpen)
		}
		if options.Contrast != 0 {
			img = processing.Contrast(img, options.Contrast)
		}
		if options.Invert {
			img = processing.Invert(img)
		}

		cfgErr = texture.Configure(image.LoadRGBA(img), gl.NEAREST)
	} else {
		cfgErr = texture.Configure(file, gl.NEAREST)
	}
	texture.UnBind()
	if cfgErr != nil {
		texture.Delete()
		return nil, fmt.Errorf("Renderer2D.LoadImage: configure texture: %w", cfgErr)
	}

	buffer := gl.GenBuffers(vertices, indices)
	if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		texture.Delete()
		return nil, fmt.Errorf("Renderer2D.LoadImage: %w", err)
	}

	buffer.Data()
	gl.SetupVertexAttrib(program)
	cleanup = false

	return &Image{
		Pos:    NewVector2D(x, y),
		Width:  width,
		Height: height,

		buffer:  buffer,
		texture: texture,
		indices: indices,
		program: program,

		Renderer: r,
	}, nil
}

// Draws the image that's loaded before.
func (img *Image) Draw() error {
	img.Renderer.Window.SetCurrent()
	defer img.Renderer.Window.UnsetCurrent()

	vertices := []float32{
		img.Pos.X, img.Pos.Y, 0.0, 0.0, 0.0,
		img.Pos.X, img.Pos.Y - img.Height, 0.0, 0.0, 1.0,
		img.Pos.X + img.Width, img.Pos.Y - img.Height, 0.0, 1.0, 1.0,
		img.Pos.X + img.Width, img.Pos.Y, 0.0, 1.0, 0.0,
	}

	img.program.Use()
	defer img.program.UnUse()

	if err := img.buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return fmt.Errorf("Image.Draw: %w", err)
	}
	img.buffer.Update(vertices)

	img.texture.Bind()
	gl.DrawElements(img.indices)
	img.texture.UnBind()

	if err := img.buffer.UnBind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return fmt.Errorf("Image.Draw: %w", err)
	}

	return nil
}
