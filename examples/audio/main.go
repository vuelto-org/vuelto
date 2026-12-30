package main

import (
	"log"

	exampleicon "vuelto.pp.ua/examples/internal/exampleicon"
	vuelto "vuelto.pp.ua/pkg"
)

func main() {
	w, err := vuelto.NewWindow("Audio Example - Vuelto", 800, 600, true, false)
	if err != nil {
		log.Fatal(err)
	}
	w.SetIcon(exampleicon.Image())

	player, err := vuelto.OpenAudioFile("examples/audio/tone.wav")
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if err := player.Close(); err != nil {
			log.Printf("could not close audio: %v", err)
		}
	}()

	playing := false
	r := w.NewRenderer2D()
	for !w.Close() {
		r.ClearColor([4]int{35, 40, 55, 255})

		if w.KeyPressedOnce(vuelto.Keys["S"]) {
			if err := player.Start(); err != nil {
				log.Printf("could not start audio: %v", err)
			} else {
				playing = true
			}
		}
		if w.KeyPressedOnce(vuelto.Keys["T"]) {
			if err := player.Stop(); err != nil {
				log.Printf("could not stop audio: %v", err)
			} else {
				playing = false
			}
		}

		select {
		case <-player.Done:
			playing = false
		default:
		}

		color := [4]int{120, 180, 220, 255}
		if playing {
			color = [4]int{120, 220, 160, 255}
		}
		if err := r.DrawRect(-0.15, 0.15, 0.3, 0.3, color); err != nil {
			log.Fatal(err)
		}

		w.Refresh()
	}
}
