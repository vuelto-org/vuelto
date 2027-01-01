package main

import (
	"embed"
	"image"
	"image/color"
	"log"
	"os"
	"time"

	"vuelto.pp.ua/internal/event"
	"vuelto.pp.ua/internal/font"
	"vuelto.pp.ua/internal/gl"
	"vuelto.pp.ua/internal/gl/ushaders"
	backendimage "vuelto.pp.ua/internal/image"
	windowing "vuelto.pp.ua/internal/window"
)

//go:embed testdata/*
var backendAssets embed.FS

func main() {
	window, err := windowing.InitWindow()
	if err != nil {
		log.Fatal(err)
	}
	window.Title = "Vuelto backend API rundown"
	window.Width, window.Height = 900, 600
	window.Resizable = true
	window.GlfwGLMajor, window.GlfwGLMinor = 3, 3
	if err := window.Create(); err != nil {
		log.Fatal(err)
	}
	defer window.Destroy()

	window.ResizingCallback(func(resized *windowing.Window, width, height int) {
		resized.Width, resized.Height = width, height
		gl.Viewport(0, 0, width, height)
	})
	if width, height := window.GetSize(); width > 0 && height > 0 {
		log.Printf("native window size: %dx%d", width, height)
	}
	window.ContextCurrent()
	if err := gl.Init(); err != nil {
		log.Fatal(err)
	}
	gl.Enable(gl.BLEND, gl.TEXTURE_2D)
	gl.EnableBlend()
	gl.Viewport(0, 0, window.Width, window.Height)

	input := event.Init(window)
	input.SetSetting(event.STICKY_KEYS, false)
	input.SetSetting(event.DISABLE_CURSOR, false)
	log.Println("backend initialized; Escape closes, arrows move the panel, mouse buttons log & tint, C toggles cursor, K toggles sticky keys")

	vertexShader, err := gl.NewShader(gl.VertexShader{
		WebShader:     ushaders.WebVShader,
		DesktopShader: ushaders.DesktopVShader,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := vertexShader.Compile(); err != nil {
		log.Fatal(err)
	}
	fragmentShader, err := gl.NewShader(gl.FragmentShader{
		WebShader:     ushaders.WebFShader,
		DesktopShader: ushaders.DesktopFShader,
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := fragmentShader.Compile(); err != nil {
		log.Fatal(err)
	}
	program := gl.NewProgram(*vertexShader, *fragmentShader)
	if err := program.Link(); err != nil {
		log.Fatal(err)
	}
	vertexShader.Delete()
	fragmentShader.Delete()
	defer program.Delete()

	program.Use()
	colorLocation, err := program.UniformLocation("uniformColor")
	if err != nil {
		log.Fatal(err)
	}
	if err := colorLocation.Set(0.12, 0.62, 0.82, 1); err != nil {
		log.Fatal(err)
	}
	textureMode, err := program.UniformLocation("useTexture")
	if err != nil {
		log.Fatal(err)
	}
	if err := textureMode.Set(0); err != nil {
		log.Fatal(err)
	}
	program.UnUse()

	vertices := []float32{
		-0.35, 0.35, 0,
		-0.35, -0.35, 0,
		0.35, -0.35, 0,
		0.35, 0.35, 0,
	}
	indices := []uint16{0, 1, 2, 0, 2, 3}
	buffer := gl.GenBuffers(vertices, indices)
	if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
		log.Fatal(err)
	}
	buffer.Data()
	gl.SetupVertexAttrib(program)
	if err := buffer.UnBind(gl.VA, gl.VBO, gl.EBO); err != nil {
		log.Fatal(err)
	}
	defer buffer.Delete(gl.VA, gl.VBO, gl.EBO)

	checker := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < checker.Bounds().Dy(); y++ {
		for x := 0; x < checker.Bounds().Dx(); x++ {
			if (x/4+y/4)%2 == 0 {
				checker.SetRGBA(x, y, color.RGBA{R: 245, G: 180, B: 70, A: 255})
			} else {
				checker.SetRGBA(x, y, color.RGBA{R: 35, G: 55, B: 85, A: 255})
			}
		}
	}
	texture := gl.GenTexture()
	texture.Bind()
	if err := texture.Configure(backendimage.LoadRGBA(checker), gl.NEAREST); err != nil {
		log.Fatal(err)
	}
	texture.UnBind()
	defer texture.Delete()

	fontData, err := backendAssets.ReadFile("testdata/goregular.ttf")
	if err != nil {
		log.Fatal(err)
	}
	fontFile, err := os.CreateTemp("", "vuelto-backend-goregular-*.ttf")
	if err != nil {
		log.Fatal(err)
	}
	fontPath := fontFile.Name()
	if err := fontFile.Close(); err != nil {
		log.Fatal(err)
	}
	defer os.Remove(fontPath)
	if err := os.WriteFile(fontPath, fontData, 0o600); err != nil {
		log.Fatal(err)
	}
	fontTextureData, err := font.Load(window.Width, window.Height, fontPath, "backend font rasterizer", 28)
	if err != nil {
		log.Fatal(err)
	}
	fontTexture := gl.GenTexture()
	fontTexture.Bind()
	if err := fontTexture.Configure(fontTextureData, gl.LINEAR); err != nil {
		log.Fatal(err)
	}
	fontTexture.UnBind()
	defer fontTexture.Delete()

	pressedLastFrame := make(map[string]bool, len(event.KeyMap))
	pressedThisFrame := make(map[string]bool, len(event.KeyMap))
	keyDownThisFrame := make(map[string]bool, len(event.KeyMap))
	mouseButtons := []struct {
		name   string
		button event.MouseButton
	}{
		{"Left", event.MouseLeft},
		{"Right", event.MouseRight},
		{"Middle", event.MouseMiddle},
	}
	mouseLastFrame := make(map[event.MouseButton]bool, len(mouseButtons))
	stickyKeys := false
	cursorDisabled := false
	wide := false
	panelX, panelY := float32(0), float32(0)
	panelColor := [4]float32{0.12, 0.62, 0.82, 1}
	baseX := [4]float32{-0.35, -0.35, 0.35, 0.35}
	baseY := [4]float32{0.35, -0.35, -0.35, 0.35}
	lastFrame := time.Now()
	for {
		window.HandleEvents()
		if window.Close() {
			break
		}

		delta := float32(time.Since(lastFrame).Seconds())
		lastFrame = time.Now()
		for name, key := range event.KeyMap {
			down := input.Key(key) == event.PRESSED
			keyDownThisFrame[name] = down
			pressedThisFrame[name] = down && !pressedLastFrame[name]
			if pressedThisFrame[name] {
				log.Printf("backend key pressed: %s", name)
			}
			pressedLastFrame[name] = down
		}
		if pressedThisFrame["Escape"] {
			break
		}
		if pressedThisFrame["C"] {
			cursorDisabled = !cursorDisabled
			input.SetSetting(event.DISABLE_CURSOR, cursorDisabled)
			log.Printf("cursor disabled: %t", cursorDisabled)
		}
		if pressedThisFrame["K"] {
			stickyKeys = !stickyKeys
			input.SetSetting(event.STICKY_KEYS, stickyKeys)
			log.Printf("sticky keys: %t", stickyKeys)
		}
		if pressedThisFrame["T"] {
			window.SetTitle("Vuelto internal backend — title changed")
		}
		if pressedThisFrame["R"] {
			window.SetResizable(!window.Resizable)
			log.Printf("window resizable: %t", window.Resizable)
		}
		if pressedThisFrame["W"] {
			wide = !wide
			if wide {
				window.SetSize(1100, 720)
			} else {
				window.SetSize(900, 600)
			}
			log.Printf("window size change requested: wide=%t", wide)
		}
		if pressedThisFrame["P"] {
			mouseX, mouseY := input.MousePos()
			log.Printf("backend mouse position: %.0f, %.0f", mouseX, mouseY)
		}
		for _, mb := range mouseButtons {
			down := input.MouseButton(int(mb.button)) == event.PRESSED
			if down && !mouseLastFrame[mb.button] {
				mouseX, mouseY := input.MousePos()
				log.Printf("backend mouse button pressed: %s at %.0f, %.0f", mb.name, mouseX, mouseY)
			}
			mouseLastFrame[mb.button] = down
		}

		moveSpeed := delta * 0.8
		if keyDownThisFrame["Left"] {
			panelX -= moveSpeed
		}
		if keyDownThisFrame["Right"] {
			panelX += moveSpeed
		}
		if keyDownThisFrame["Up"] {
			panelY += moveSpeed
		}
		if keyDownThisFrame["Down"] {
			panelY -= moveSpeed
		}
		if keyDownThisFrame["Space"] || mouseLastFrame[event.MouseLeft] {
			panelColor = [4]float32{0.9, 0.35, 0.22, 1}
		} else {
			panelColor = [4]float32{0.12, 0.62, 0.82, 1}
		}

		for i := 0; i < len(vertices); i += 3 {
			vertex := i / 3
			vertices[i] = baseX[vertex] + panelX
			vertices[i+1] = baseY[vertex] + panelY
		}

		gl.ClearColor(0.04, 0.06, 0.1, 1)
		gl.Clear()
		program.Use()
		if err := colorLocation.Set(panelColor[:]...); err != nil {
			log.Printf("set panel color: %v", err)
		}
		if err := buffer.Bind(gl.VA, gl.VBO, gl.EBO); err != nil {
			log.Printf("bind panel buffer: %v", err)
		}
		buffer.Update(vertices)
		gl.DrawElements(indices)
		gl.DrawArrays(4)
		if err := buffer.UnBind(gl.VA, gl.VBO, gl.EBO); err != nil {
			log.Printf("unbind panel buffer: %v", err)
		}
		program.UnUse()

		window.UpdateBuffers()
		time.Sleep(time.Second / 120)
	}

	if cursorDisabled {
		input.SetSetting(event.DISABLE_CURSOR, false)
	}
	if stickyKeys {
		input.SetSetting(event.STICKY_KEYS, false)
	}
	log.Println("backend rundown closed")
}
