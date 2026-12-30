//go:build js || wasm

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

package gl

import (
	"fmt"
	"strings"
	"syscall/js"

	"vuelto.pp.ua/internal/font"
	"vuelto.pp.ua/internal/gl/webgl"
	"vuelto.pp.ua/internal/image"
)

type Arguments struct {
	Arg *js.Value
}

type Shader struct {
	WebShader     string
	DesktopShader string

	Type   js.Value
	Shader js.Value
}

type Program struct {
	Program js.Value

	VertexShader   js.Value
	FragmentShader js.Value
}

type Buffer struct {
	Vao js.Value
	Vbo js.Value
	Ebo js.Value

	Vertices []float32
	Indices  []uint16
}

type Location struct {
	UniformLocation js.Value
}

type Texture struct {
	Texture js.Value
}

var TEXTURE_2D = &Arguments{&webgl.TEXTURE_2D}
var BLEND = &Arguments{&webgl.BLEND}
var LINEAR = &Arguments{&webgl.LINEAR}
var NEAREST = &Arguments{&webgl.NEAREST}
var VBO = &Arguments{&webgl.ARRAY_BUFFER}
var EBO = &Arguments{&webgl.ELEMENT_ARRAY_BUFFER}
var VA = &Arguments{&webgl.VERTEX_ARRAY}

func NewShader(shaderType any) (*Shader, error) {
	shader := &Shader{}

	switch userShader := shaderType.(type) {
	case FragmentShader:
		shader.Type = webgl.FRAGMENT_SHADER
		shader.DesktopShader = userShader.DesktopShader
		shader.WebShader = userShader.WebShader
	case VertexShader:
		shader.Type = webgl.VERTEX_SHADER
		shader.DesktopShader = userShader.DesktopShader
		shader.WebShader = userShader.WebShader
	default:
		return nil, fmt.Errorf("detect shader type: unsupported shader type %T", shaderType)
	}

	shader.Shader = webgl.CreateShader(shader.Type)
	webgl.ShaderSource(shader.Shader, shader.WebShader)

	return shader, nil
}

func (s *Shader) Compile() error {
	webgl.CompileShader(s.Shader)
	if !webgl.GetShaderParameter(s.Shader, webgl.COMPILE_STATUS).Bool() {
		return fmt.Errorf("compile shader: %s", strings.TrimSpace(webgl.GetShaderInfoLog(s.Shader)))
	}
	return nil
}

func (s *Shader) Delete() {
	webgl.DeleteShader(s.Shader)
}

func NewProgram(vertexShader, fragmentShader Shader) *Program {
	return &Program{
		VertexShader:   vertexShader.Shader,
		FragmentShader: fragmentShader.Shader,
		Program:        webgl.CreateProgram(),
	}
}

func (p *Program) Link() error {
	webgl.AttachShader(p.Program, p.VertexShader)
	webgl.AttachShader(p.Program, p.FragmentShader)
	webgl.LinkProgram(p.Program)
	if !webgl.GetProgramParameter(p.Program, webgl.LINK_STATUS).Bool() {
		return fmt.Errorf("link program: %s", strings.TrimSpace(webgl.GetProgramInfoLog(p.Program)))
	}
	return nil
}

func (p *Program) Use() {
	webgl.UseProgram(p.Program)
}

func (p *Program) UnUse() {
	webgl.UseProgram(js.Null())
}

func (p *Program) Delete() {
	webgl.DeleteProgram(p.Program)
}

func (p *Program) UniformLocation(location string) (*Location, error) {
	loc := webgl.GetUniformLocation(p.Program, location)
	if loc.IsUndefined() || loc.IsNull() {
		return nil, fmt.Errorf("uniform %q not found", location)
	}
	return &Location{
		UniformLocation: loc,
	}, nil
}

func (l *Location) SetBool(value bool) {
	var uniformValue int32
	if value {
		uniformValue = 1
	}
	webgl.Uniform1i(l.UniformLocation, uniformValue)
}

func (l *Location) Set(arg ...float32) error {
	switch len(arg) {
	case 1:
		webgl.Uniform1f(l.UniformLocation, arg[0])
	case 2:
		webgl.Uniform2f(l.UniformLocation, arg[0], arg[1])
	case 3:
		webgl.Uniform3f(l.UniformLocation, arg[0], arg[1], arg[2])
	case 4:
		webgl.Uniform4f(l.UniformLocation, arg[0], arg[1], arg[2], arg[3])
	default:
		return fmt.Errorf("unsupported uniform length %d", len(arg))
	}
	return nil
}

func GenBuffers(vertices []float32, indices []uint16) *Buffer {
	vao := webgl.CreateVertexArray()
	vbo := webgl.CreateBuffer()
	ebo := webgl.CreateBuffer()

	webgl.BindBuffer(webgl.ARRAY_BUFFER, vbo)
	webgl.BufferData(webgl.ARRAY_BUFFER, webgl.NewFloat32Array(vertices), webgl.STATIC_DRAW)

	webgl.BindBuffer(webgl.ELEMENT_ARRAY_BUFFER, ebo)
	webgl.BufferData(webgl.ELEMENT_ARRAY_BUFFER, webgl.NewUint16Array(indices), webgl.STATIC_DRAW)

	return &Buffer{
		Vao:      vao,
		Vbo:      vbo,
		Ebo:      ebo,
		Vertices: vertices,
		Indices:  indices,
	}
}

func (b *Buffer) Bind(args ...*Arguments) error {
	for _, arg := range args {
		switch arg {
		case VA:
			webgl.BindVertexArray(b.Vao)
		case VBO:
			webgl.BindBuffer(webgl.ARRAY_BUFFER, b.Vbo)
		case EBO:
			webgl.BindBuffer(webgl.ELEMENT_ARRAY_BUFFER, b.Ebo)
		default:
			return fmt.Errorf("bind buffer: unknown argument %#v", arg)
		}
	}
	return nil
}

func (b *Buffer) UnBind(args ...*Arguments) error {
	for _, arg := range args {
		switch arg {
		case VA:
			webgl.BindVertexArray(js.Null())
		case VBO:
			webgl.BindBuffer(webgl.ARRAY_BUFFER, js.Null())
		case EBO:
			webgl.BindBuffer(webgl.ELEMENT_ARRAY_BUFFER, js.Null())
		default:
			return fmt.Errorf("unbind buffer: unknown argument %#v", arg)
		}
	}
	return nil
}

func (b *Buffer) Data() {
	webgl.BufferData(webgl.ARRAY_BUFFER, webgl.NewFloat32Array(b.Vertices), webgl.STATIC_DRAW)
	webgl.BufferData(webgl.ELEMENT_ARRAY_BUFFER, webgl.NewUint16Array(b.Indices), webgl.STATIC_DRAW)
}

func (b *Buffer) Update(data []float32) {
	webgl.BufferData(webgl.ARRAY_BUFFER, webgl.NewFloat32Array(data), webgl.DYNAMIC_DRAW)
}

func (b *Buffer) Delete(args ...*Arguments) error {
	for _, arg := range args {
		switch arg {
		case VA:
			webgl.DeleteVertexArray(b.Vao)
		case VBO:
			webgl.DeleteBuffer(b.Vbo)
		case EBO:
			webgl.DeleteBuffer(b.Ebo)
		default:
			return fmt.Errorf("delete buffer: unknown argument %#v", arg)
		}
	}
	return nil
}

func GenTexture() *Texture {
	return &Texture{Texture: webgl.CreateTexture()}
}

func (t *Texture) Bind() {
	webgl.ActiveTexture(webgl.TEXTURE0)
	webgl.BindTexture(webgl.TEXTURE_2D, t.Texture)
}

func (t *Texture) UnBind() {
	webgl.BindTexture(webgl.TEXTURE_2D, js.Null())
}

func (t *Texture) Configure(inputImage any, filter *Arguments) error {

	switch outputImage := inputImage.(type) {
	case *image.Image:
		webgl.TexImage2D(webgl.TEXTURE_2D, 0, webgl.RGBA, outputImage.Width, outputImage.Height, 0, webgl.RGBA, webgl.UNSIGNED_BYTE, outputImage.Texture)
	case *font.Font:
		webgl.TexImage2D(webgl.TEXTURE_2D, 0, webgl.RGBA, outputImage.Widthbound, outputImage.Heightbound, 0, webgl.RGBA, webgl.UNSIGNED_BYTE, outputImage.Texture)
	default:
		return fmt.Errorf("unknown texture type %T", inputImage)
	}

	webgl.TexParameteri(webgl.TEXTURE_2D, webgl.TEXTURE_MIN_FILTER, *filter.Arg)
	webgl.TexParameteri(webgl.TEXTURE_2D, webgl.TEXTURE_MAG_FILTER, *filter.Arg)
	webgl.TexParameteri(webgl.TEXTURE_2D, webgl.TEXTURE_WRAP_S, webgl.CLAMP_TO_EDGE)
	webgl.TexParameteri(webgl.TEXTURE_2D, webgl.TEXTURE_WRAP_T, webgl.CLAMP_TO_EDGE)

	return nil
}

func (t *Texture) Delete() {
	webgl.DeleteTexture(t.Texture)
}

func SetupVertexAttrib(program *Program) {
	useTexture := webgl.GetUniform(program.Program, webgl.GetUniformLocation(program.Program, "useTexture")).Bool()
	if useTexture == true {
		webgl.EnableVertexAttribArray(1)
		webgl.VertexAttribPointer(0, 3, webgl.FLOAT, false, 5*4, 0)
		webgl.EnableVertexAttribArray(0)

		webgl.VertexAttribPointer(1, 2, webgl.FLOAT, false, 5*4, 3*4)
		webgl.EnableVertexAttribArray(0)
	} else {
		webgl.VertexAttribPointer(0, 3, webgl.FLOAT, false, 3*4, 0)
		webgl.EnableVertexAttribArray(0)
	}
}

func DrawElements(indices []uint16) {
	if len(indices) == 2 {
		webgl.DrawElements(webgl.LINES, len(indices), webgl.UNSIGNED_SHORT, 0)
	} else {
		webgl.DrawElements(webgl.TRIANGLES, len(indices), webgl.UNSIGNED_SHORT, 0)
	}
}

func DrawArrays(verticesCount int) {
	webgl.DrawArrays(webgl.TRIANGLE_FAN, 0, verticesCount)
}

func Clear() {
	webgl.Clear(webgl.COLOR_BUFFER_BIT)
	webgl.Clear(webgl.DEPTH_BUFFER_BIT)
}

func ClearColor(r, g, b, a float32) {
	webgl.ClearColor(r, g, b, a)
}

func Enable(args ...*Arguments) {
	for _, capability := range args {
		webgl.Enable(*capability.Arg)
	}
}

func EnableBlend() {
	webgl.BlendFunc(webgl.SRC_ALPHA, webgl.ONE_MINUS_SRC_ALPHA)
}

func Viewport(x, y, width, height int) {
	webgl.Viewport(x, y, width, height)
}

func Init() error {
	return webgl.InitWebGL()
}
