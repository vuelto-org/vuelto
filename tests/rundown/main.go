package main

import (
	"embed"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"

	vuelto "vuelto.pp.ua/pkg"
	"vuelto.pp.ua/ui"
)

//go:embed assets/*
var assets embed.FS

func main() {
	imageData, err := assets.ReadFile("assets/tree.png")
	if err != nil {
		log.Fatal(err)
	}
	fontData, err := assets.ReadFile("assets/goregular.ttf")
	if err != nil {
		log.Fatal(err)
	}
	audioData, err := assets.ReadFile("assets/tone.wav")
	if err != nil {
		log.Fatal(err)
	}
	mp3Data, err := assets.ReadFile("assets/tone.mp3")
	if err != nil {
		log.Fatal(err)
	}

	assetDir, err := os.MkdirTemp("", "vuelto-rundown-")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(assetDir)

	imagePath := filepath.Join(assetDir, "tree.png")
	fontPath := filepath.Join(assetDir, "goregular.ttf")
	audioPath := filepath.Join(assetDir, "tone.WAV")
	mp3Path := filepath.Join(assetDir, "tone.mp3")
	for _, file := range []struct {
		path string
		data []byte
	}{
		{imagePath, imageData},
		{fontPath, fontData},
		{audioPath, audioData},
		{mp3Path, mp3Data},
	} {
		if err := os.WriteFile(file.path, file.data, 0o600); err != nil {
			log.Fatal(err)
		}
	}

	mp3Player, err := vuelto.OpenAudioFile(mp3Path)
	if err != nil {
		log.Fatal(err)
	}
	if err := mp3Player.Close(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/tree.png", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(imageData)
	})
	mux.HandleFunc("/goregular.ttf", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "font/ttf")
		_, _ = w.Write(fontData)
	})
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	assetServer := &http.Server{Handler: mux}
	go func() {
		if err := assetServer.Serve(listener); err != nil && err != http.ErrServerClosed {
			log.Printf("asset server: %v", err)
		}
	}()
	defer assetServer.Close()
	assetURL := "http://" + listener.Addr().String()

	window, err := vuelto.NewWindow("Vuelto API rundown", 960, 640, true, false)
	if err != nil {
		log.Fatal(err)
	}
	defer window.Destroy()
	window.SetResizeCallback(func(resized *vuelto.Window, width, height int) {
		resized.Width, resized.Height = width, height
	})
	window.SetResizable(true)
	window.SetCurrent()
	window.UnsetCurrent()

	previewWindow, err := vuelto.NewWindow("Second context (transparent)", 320, 240, false, true)
	if err != nil {
		log.Fatal(err)
	}
	defer previewWindow.Destroy()
	previewWindow.SetResizeCallback(func(resized *vuelto.Window, width, height int) {
		resized.Width, resized.Height = width, height
	})
	previewWindow.SetCurrent()
	previewWindow.UnsetCurrent()
	previewRenderer := previewWindow.NewRenderer2D()
	previewRect, err := previewRenderer.NewRect(-0.8, 0.8, 1.6, 1.6, [4]int{80, 155, 210, 220})
	if err != nil {
		log.Fatal(err)
	}
	window.SetFPS(60)
	window.SetFPS(0)
	if fps := window.GetFPS(); fps != 60 {
		log.Fatalf("SetFPS/GetFPS mismatch: got %d", fps)
	}
	if width, height := window.GetSize(); width <= 0 || height <= 0 {
		log.Fatalf("invalid initial window size: %dx%d", width, height)
	}

	renderer := window.NewRenderer2D()
	box := window.NewBox()
	boxWithRenderer := window.NewBoxER(renderer)
	child := &vuelto.Box2D{Window: window, Renderer: renderer, IsChild: true}
	box.Children = append(box.Children, child)
	box.HasChildren = true
	boxWithRenderer.IsChild = true
	if box.Window != window || box.Renderer == nil || !box.HasChildren || len(box.Children) != 1 ||
		boxWithRenderer.Window != window || boxWithRenderer.Renderer != renderer || !boxWithRenderer.IsChild {
		log.Fatal("Box constructors did not preserve their window/renderer state")
	}

	vector2 := vuelto.NewVector2D(0.15, 0.1)
	vector2Sum := vuelto.AddVector2D(*vector2, *vuelto.NewVector2D(0.05, 0.05))
	vector2Difference := vuelto.SubtractVector2D(*vector2Sum, *vector2)
	vector2X, vector2Y := vector2Difference.Pos()
	if vector2X <= 0 || vector2Y <= 0 {
		log.Fatalf("2D vector operations produced an invalid result: %v", vector2Difference)
	}
	vector3 := vuelto.NewVector3D(1, 2, 3)
	vector3Sum := vuelto.AddVector3D(*vector3, *vuelto.NewVector3D(3, 2, 1))
	vector3Difference := vuelto.SubtractVector3D(*vector3Sum, *vector3)
	if vector3Difference.X != 3 || vector3Difference.Y != 2 || vector3Difference.Z != 1 {
		log.Fatalf("3D vector operations produced an invalid result: %v", vector3Difference)
	}

	immediateRect, err := renderer.NewRect(-0.88, 0.15, 0.22, 0.2, [4]int{75, 120, 210, 255})
	if err != nil {
		log.Fatal(err)
	}
	immediateLine, err := renderer.NewLine(-0.6, 0.15, -0.4, 0.35, [4]int{255, 190, 80, 255})
	if err != nil {
		log.Fatal(err)
	}

	pathImage, err := renderer.LoadImage(imagePath, -0.9, -0.12, 0.22, 0.22, nil)
	if err != nil {
		log.Fatal(err)
	}
	embeddedImage, err := renderer.LoadImage(vuelto.ImageEmbed{
		Filesystem: assets,
		Image:      "assets/tree.png",
	}, -0.62, -0.12, 0.22, 0.22, &vuelto.ImageOptions{
		Blur:     0.7,
		Contrast: 5,
		Sharpen:  2,
		Invert:   true,
	})
	if err != nil {
		log.Fatal(err)
	}
	httpImage, err := renderer.LoadImage(vuelto.ImageHTTP{Url: assetURL + "/tree.png"}, -0.34, -0.12, 0.22, 0.22, nil)
	if err != nil {
		log.Fatal(err)
	}

	pixelmap, err := renderer.NewPixelmap()
	if err != nil {
		log.Fatal(err)
	}
	pixelmap.SetPixel(-1, -1, [4]int{255, 0, 0, 255})
	pixelmap.SetPixel(pixelmap.Width, pixelmap.Height, [4]int{255, 0, 0, 255})
	for y := 300; y < 364; y++ {
		for x := 320; x < 448; x++ {
			if (x/8+y/8)%2 == 0 {
				pixelmap.SetPixel(x, y, [4]int{40, 190, 150, 255})
			} else {
				pixelmap.SetPixel(x, y, [4]int{30, 65, 90, 255})
			}
		}
	}

	context := ui.NewUIContext(window, renderer)
	labels := []struct {
		label       ui.Label
		coordinates ui.Coordinates
	}{
		{
			label: ui.Label{Text: "Vuelto pkg + ui rundown", Size: 22, File: fontPath},
			coordinates: ui.Coordinates{
				Coordinates: *vuelto.NewVector2D(-0.96, 0.94),
				Size:        *vuelto.NewVector2D(0.5, 0.1),
				Anchor:      ui.AnchorNone,
			},
		},
		{
			label: ui.Label{Text: "FontPath / left-top", Size: 18, File: ui.FontPath{Path: fontPath}},
			coordinates: ui.Coordinates{
				Coordinates: *vuelto.NewVector2D(0.04, 0.09),
				Anchor:      ui.AnchorLeftTop,
			},
		},
		{
			label: ui.Label{Text: "FontEmbed / right-top", Size: 18, File: ui.FontEmbed{Filesystem: assets, Font: "assets/goregular.ttf"}},
			coordinates: ui.Coordinates{
				Coordinates: *vuelto.NewVector2D(0.04, 0.09),
				Anchor:      ui.AnchorRightTop,
			},
		},
		{
			label: ui.Label{Text: "FontHTTP / left-bottom", Size: 18, File: ui.FontHTTP{Url: assetURL + "/goregular.ttf"}},
			coordinates: ui.Coordinates{
				Coordinates: *vuelto.NewVector2D(0.04, 0.09),
				Anchor:      ui.AnchorLeftBottom,
			},
		},
		{
			label: ui.Label{Text: "string font / right-bottom", Size: 18, File: fontPath},
			coordinates: ui.Coordinates{
				Coordinates: *vuelto.NewVector2D(0.04, 0.09),
				Anchor:      ui.AnchorRightBottom,
			},
		},
	}
	for _, item := range labels {
		if err := context.NewElement(item.label, item.coordinates); err != nil {
			log.Fatal(err)
		}
	}
	for index, text := range []string{
		"R resize | M title | W size | F FPS | I image | D draw",
		"Space input | S play audio | T stop | close either window to quit",
	} {
		if err := context.NewElement(ui.Label{Text: text, Size: 14, File: ui.FontPath{Path: fontPath}}, ui.Coordinates{
			Coordinates: *vuelto.NewVector2D(-0.96, 0.78-float32(index)*0.07),
		}); err != nil {
			log.Fatal(err)
		}
	}
	if err := context.NewElement(struct{}{}, ui.Coordinates{}); err == nil {
		log.Fatal("UI accepted an unsupported element type")
	}
	if err := context.NewElement((*ui.Button)(nil), ui.Coordinates{}); err == nil {
		log.Fatal("UI accepted a nil *ui.Button")
	}
	if err := context.NewElement(ui.Button{}, ui.Coordinates{}); err == nil {
		log.Fatal("UI accepted a zero-sized ui.Button without a label")
	}

	buttonClicks := 0
	immediateDraw := false
	rundownButton := &ui.Button{
		Size:         vuelto.NewVector2D(0.46, 0.14),
		Color:        [4]int{65, 110, 170, 255},
		HoverColor:   [4]int{85, 135, 200, 255},
		PressedColor: [4]int{45, 80, 130, 255},
		Label: &ui.Label{
			Text: "Toggle Draw (Button)",
			Size: 16,
			File: ui.FontEmbed{Filesystem: assets, Font: "assets/goregular.ttf"},
		},
		OnClick: func() {
			buttonClicks++
			immediateDraw = true
			log.Printf("UI button clicked (%d)", buttonClicks)
		},
	}
	if err := context.NewElement(rundownButton, ui.Coordinates{
		Coordinates: *vuelto.NewVector2D(0.32, 0.42),
	}); err != nil {
		log.Fatal(err)
	}

	if err := context.NewElement(ui.Button{
		Label: &ui.Label{
			Text: "Auto-sized Button",
			Size: 16,
			File: fontPath,
		},
		OnClick: func() {
			log.Println("auto-sized UI button clicked")
		},
	}, ui.Coordinates{
		Coordinates: *vuelto.NewVector2D(0.32, 0.18),
	}); err != nil {
		log.Fatal(err)
	}

	audio, err := vuelto.OpenAudioFile(audioPath)
	if err != nil {
		log.Fatal(err)
	}
	audioStarted := false
	defer func() {
		if audioStarted {
			if err := audio.Stop(); err != nil {
				log.Printf("audio stop failed: %v", err)
			}
		}
		if err := audio.Close(); err != nil {
			log.Printf("audio close failed: %v", err)
		}
	}()

	mouseMarker, err := renderer.NewRect(0, 0, 0.025, 0.025, [4]int{250, 230, 80, 255})
	if err != nil {
		log.Fatal(err)
	}

	resizable := true
	wide := false
	fast := false
	imageLarge := false
	spaceHeld := false
	playing := false
	pressedKeys := make(map[string]bool, len(vuelto.Keys))
	for !window.Close() && !previewWindow.Close() {
		renderer.ClearColor([4]int{18, 24, 36, 255})

		for name, key := range vuelto.Keys {
			pressedKeys[name] = window.KeyPressedOnce(key)
			if pressedKeys[name] {
				log.Printf("button pressed: %s", name)
			}
		}

		if pressedKeys["R"] {
			resizable = !resizable
			window.SetResizable(resizable)
			log.Printf("window resizable: %t", resizable)
		}
		if pressedKeys["M"] {
			window.SetTitle("Vuelto API rundown — window methods tested")
			log.Println("window title changed")
		}
		if pressedKeys["W"] {
			wide = !wide
			if wide {
				window.SetSize(1100, 720)
			} else {
				window.SetSize(960, 640)
			}
			log.Printf("window size set: wide=%t", wide)
		}
		if pressedKeys["F"] {
			fast = !fast
			if fast {
				window.SetFPS(120)
			} else {
				window.SetFPS(60)
			}
			log.Printf("frame-rate limit: %d FPS", window.GetFPS())
		}
		if pressedKeys["I"] {
			imageLarge = !imageLarge
			if imageLarge {
				pathImage.Width, pathImage.Height = 0.28, 0.28
			} else {
				pathImage.Width, pathImage.Height = 0.22, 0.22
			}
			log.Printf("path image size toggled: large=%t", imageLarge)
		}
		if pressedKeys["D"] {
			immediateDraw = true
			log.Println("immediate rectangle and line queued")
		}
		if pressedKeys["S"] {
			if !playing {
				if err := audio.Start(); err != nil {
					log.Printf("audio playback failed: %v", err)
				} else {
					audioStarted = true
					playing = true
					log.Println("audio playback started")
				}
			} else {
				log.Println("audio is already playing")
			}
		}
		if pressedKeys["T"] {
			if playing {
				if err := audio.Stop(); err != nil {
					log.Printf("audio stop failed: %v", err)
				} else {
					playing = false
					log.Println("audio playback stopped")
				}
			} else {
				log.Println("audio is not playing")
			}
		}
		if window.KeyPressed(vuelto.Keys["Space"]) {
			spaceHeld = true
		}
		if window.KeyReleased(vuelto.Keys["Space"]) {
			spaceHeld = false
			log.Println("button released: Space")
		}
		if window.MousePressedOnce(vuelto.MouseLeft) {
			log.Println("mouse pressed: Left")
		}
		if window.MousePressedOnce(vuelto.MouseRight) {
			log.Println("mouse pressed: Right")
		}
		if window.MousePressedOnce(vuelto.MouseMiddle) {
			log.Println("mouse pressed: Middle")
		}
		_ = window.MouseReleased(vuelto.MouseLeft)
		_ = rundownButton.Hovered()
		_ = rundownButton.Pressed()
		if rundownButton.Clicked() {
			log.Println("rundownButton.Clicked() reported true")
		}
		select {
		case <-audio.Done:
			playing = false
		default:
		}

		width, height := window.GetSize()
		mouse := window.MousePos()
		mouseMarker.Pos = vuelto.NewVector2D(
			mouse.X/float32(width)*2-1,
			1-mouse.Y/float32(height)*2,
		)
		if spaceHeld {
			mouseMarker.Pos.Y -= window.GetDeltaTime() * 0.08
		}

		if err := pixelmap.Draw(); err != nil {
			log.Fatal(err)
		}
		if err := immediateRect.Draw(); err != nil {
			log.Fatal(err)
		}
		if err := immediateLine.Draw(); err != nil {
			log.Fatal(err)
		}
		if immediateDraw {
			if err := renderer.DrawRect(-0.25, 0.2, 0.18, 0.18, [4]int{220, 90, 110, 255}); err != nil {
				log.Fatal(err)
			}
			if err := renderer.DrawLine(-0.22, 0.18, 0.02, 0.4, [4]int{245, 220, 180, 255}); err != nil {
				log.Fatal(err)
			}
			immediateDraw = false
		}
		if err := pathImage.Draw(); err != nil {
			log.Fatal(err)
		}
		if err := embeddedImage.Draw(); err != nil {
			log.Fatal(err)
		}
		if err := httpImage.Draw(); err != nil {
			log.Fatal(err)
		}
		if err := mouseMarker.Draw(); err != nil {
			log.Fatal(err)
		}
		context.Draw()

		previewRenderer.ClearColor([4]int{24, 42, 58, 150})
		if err := previewRect.Draw(); err != nil {
			log.Fatal(err)
		}
		previewWindow.Refresh()
		window.Refresh()
	}

	log.Printf("rundown finished (box children: %d, FPS setting: %d, last frame: %.4fs)", len(box.Children), window.GetFPS(), window.GetDeltaTime())
}
