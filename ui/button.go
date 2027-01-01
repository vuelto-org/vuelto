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
	"fmt"

	"vuelto.pp.ua/internal/gl"
	"vuelto.pp.ua/internal/gl/ushaders"
	vuelto "vuelto.pp.ua/pkg"
)

var defaultButtonColor = [4]int{70, 70, 70, 255}

type Button struct {
	Size         *vuelto.Vector2D
	Label        *Label
	Color        [4]int
	HoverColor   [4]int
	PressedColor [4]int
	OnClick      func()

	coordinates *vuelto.Vector2D
	anchor      Anchor
	context     *Context

	buffer   *gl.Buffer
	indices  []uint16
	program  *gl.Program
	colorLoc *gl.Location
	vertices [12]float32
	lastPos  vuelto.Vector2D
	lastSize vuelto.Vector2D

	hovered    bool
	pressed    bool
	wasPressed bool
	clicked    bool
}

func quadVertices(pos, size vuelto.Vector2D) [12]float32 {
	x, y := pos.Pos()
	w, h := size.Pos()
	return [12]float32{
		x, y, 0.0,
		x, y - h, 0.0,
		x + w, y - h, 0.0,
		x + w, y, 0.0,
	}
}

func setColor(loc *gl.Location, c [4]int) error {
	return loc.Set(
		float32(c[0])/255,
		float32(c[1])/255,
		float32(c[2])/255,
		float32(c[3])/255,
	)
}

func (b *Button) Hovered() bool {
	return b.hovered
}

func (b *Button) Pressed() bool {
	return b.pressed
}

func (b *Button) Clicked() bool {
	return b.clicked
}

func (b *Button) loadButton(coordSize vuelto.Vector2D) error {
	if b.Label != nil {
		b.Label.coordinates = vuelto.NewVector2D(0, 0)
		b.Label.anchor = AnchorNone
		b.Label.context = b.context
		if err := b.Label.loadFont(); err != nil {
			return fmt.Errorf("ui.Button.loadButton: %w", err)
		}
	}

	if b.Size == nil {
		if coordSize.X > 0 || coordSize.Y > 0 {
			b.Size = vuelto.NewVector2D(coordSize.X, coordSize.Y)
		} else if b.Label != nil && b.Label.shapeSize != nil {
			b.Size = vuelto.NewVector2D(b.Label.shapeSize.X+0.06, b.Label.shapeSize.Y+0.04)
		} else {
			return fmt.Errorf("ui.Button.loadButton: button size is required when no label is provided")
		}
	}

	if b.Size.X <= 0 || b.Size.Y <= 0 {
		return fmt.Errorf("ui.Button.loadButton: invalid button size (%v, %v)", b.Size.X, b.Size.Y)
	}

	if b.Color == ([4]int{}) {
		b.Color = defaultButtonColor
	}
	if b.HoverColor == ([4]int{}) {
		b.HoverColor = adjustButtonColor(b.Color, 25)
	}
	if b.PressedColor == ([4]int{}) {
		b.PressedColor = adjustButtonColor(b.Color, -25)
	}

	b.context.Window.SetCurrent()
	defer b.context.Window.UnsetCurrent()

	vertexShader, err := gl.NewShader(gl.VertexShader{
		WebShader:     ushaders.WebVShader,
		DesktopShader: ushaders.DesktopVShader,
	})
	if err != nil {
		return fmt.Errorf("ui.Button.loadButton: create vertex shader: %w", err)
	}
	defer vertexShader.Delete()

	fragmentShader, err := gl.NewShader(gl.FragmentShader{
		WebShader:     ushaders.WebFShader,
		DesktopShader: ushaders.DesktopFShader,
	})
	if err != nil {
		return fmt.Errorf("ui.Button.loadButton: create fragment shader: %w", err)
	}
	defer fragmentShader.Delete()

	if err := vertexShader.Compile(); err != nil {
		return fmt.Errorf("ui.Button.loadButton: compile vertex shader: %w", err)
	}
	if err := fragmentShader.Compile(); err != nil {
		return fmt.Errorf("ui.Button.loadButton: compile fragment shader: %w", err)
	}

	program := gl.NewProgram(*vertexShader, *fragmentShader)
	if err := program.Link(); err != nil {
		return fmt.Errorf("ui.Button.loadButton: link shader program: %w", err)
	}
	program.Use()
	defer program.UnUse()

	cleanup := true
	defer func() {
		if cleanup {
			program.Delete()
		}
	}()

	colorLoc, err := program.UniformLocation("uniformColor")
	if err != nil {
		return fmt.Errorf("ui.Button.loadButton: look up uniform: %w", err)
	}
	if err := setColor(colorLoc, b.Color); err != nil {
		return fmt.Errorf("ui.Button.loadButton: set uniform \"uniformColor\": %w", err)
	}

	useTexLoc, err := program.UniformLocation("useTexture")
	if err != nil {
		return fmt.Errorf("ui.Button.loadButton: look up uniform: %w", err)
	}
	useTexLoc.SetBool(false)

	pos := b.position()
	size := *b.Size
	vertices := quadVertices(pos, size)
	indices := []uint16{
		0, 1, 3,
		1, 2, 3,
	}

	buffer := gl.GenBuffers(vertices[:], indices)
	if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		return fmt.Errorf("ui.Button.loadButton: %w", err)
	}

	buffer.Data()
	gl.SetupVertexAttrib(program)
	_ = buffer.UnBind(gl.VA, gl.VBO, gl.EBO)
	cleanup = false

	b.buffer = buffer
	b.indices = indices
	b.program = program
	b.colorLoc = colorLoc
	b.vertices = vertices
	b.lastPos = pos
	b.lastSize = size

	if b.Label != nil {
		b.centerLabel(pos)
	}

	return nil
}

func (b *Button) position() vuelto.Vector2D {
	return (Coordinates{
		Coordinates: *b.coordinates,
		Anchor:      b.anchor,
	}).position(*b.Size)
}

func (b *Button) centerLabel(pos vuelto.Vector2D) {
	if b.Label == nil || b.Label.shapeSize == nil {
		return
	}
	lw, lh := b.Label.shapeSize.Pos()
	bw, bh := b.Size.Pos()
	b.Label.coordinates.X = pos.X + (bw-lw)/2
	b.Label.coordinates.Y = pos.Y - (bh-lh)/2
}

func (b *Button) updateState(pos vuelto.Vector2D) {
	if b.context == nil || b.context.Window == nil {
		b.clicked = false
		return
	}
	mouse := b.context.Window.MousePos()
	winW, winH := b.context.Window.GetSize()
	mouseDown := b.context.Window.MousePressed(vuelto.MouseLeft)
	b.updateInteraction(pos, *mouse, winW, winH, mouseDown)
}

func (b *Button) updateInteraction(pos, mouse vuelto.Vector2D, winW, winH int, mouseDown bool) {
	b.clicked = false

	var hovered bool
	if winW > 0 && winH > 0 {
		ndcX := mouse.X/float32(winW)*2 - 1
		ndcY := 1 - mouse.Y/float32(winH)*2
		hovered = ndcX >= pos.X && ndcX <= pos.X+b.Size.X &&
			ndcY <= pos.Y && ndcY >= pos.Y-b.Size.Y
	}
	b.hovered = hovered

	if mouseDown {
		if !b.wasPressed && hovered {
			b.pressed = true
		}
	} else {
		if b.pressed && hovered {
			b.clicked = true
			if b.OnClick != nil {
				b.OnClick()
			}
		}
		b.pressed = false
	}
	b.wasPressed = mouseDown
}

func (b *Button) currentColor() [4]int {
	if b.pressed && b.hovered {
		return b.PressedColor
	}
	if b.hovered {
		return b.HoverColor
	}
	return b.Color
}

func (b *Button) draw() {
	pos := b.position()
	b.updateState(pos)

	size := *b.Size
	color := b.currentColor()

	b.context.Renderer.Window.SetCurrent()
	b.program.Use()
	_ = setColor(b.colorLoc, color)
	_ = b.buffer.Bind(gl.VA, gl.VBO, gl.EBO)
	if pos != b.lastPos || size != b.lastSize {
		b.vertices = quadVertices(pos, size)
		b.buffer.Update(b.vertices[:])
		b.lastPos = pos
		b.lastSize = size
		b.centerLabel(pos)
	}
	gl.DrawElements(b.indices)
	_ = b.buffer.UnBind(gl.VA, gl.VBO, gl.EBO)
	b.program.UnUse()
	b.context.Renderer.Window.UnsetCurrent()

	if b.Label != nil {
		b.Label.draw()
	}
}

func adjustButtonColor(c [4]int, delta int) [4]int {
	return [4]int{
		min(max(c[0]+delta, 0), 255),
		min(max(c[1]+delta, 0), 255),
		min(max(c[2]+delta, 0), 255),
		c[3],
	}
}
