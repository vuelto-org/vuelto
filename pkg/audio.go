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
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gopxl/beep/v2"
	"github.com/gopxl/beep/v2/mp3"
	"github.com/gopxl/beep/v2/speaker"
	"github.com/gopxl/beep/v2/wav"
)

var (
	audioSpeakerMu          sync.Mutex
	audioSpeakerInitialized bool
)

type AudioPlayer struct {
	Streamer beep.StreamSeekCloser
	Format   beep.Format
	File     *os.File
	Done     chan bool
}

// Opens a audio file. It supports two file formats: WAV and MP3.
// Plays the audio file using Start function. Stop the audio file using Stop function.
// Close the audio file using Close function.
func OpenAudioFile(filePath string) (*AudioPlayer, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("OpenAudioFile: open %q: %w", filePath, err)
	}

	var streamer beep.StreamSeekCloser
	var format beep.Format

	switch strings.ToLower(filepath.Ext(filePath)) {
	case ".wav":
		streamer, format, err = wav.Decode(f)
	case ".mp3":
		streamer, format, err = mp3.Decode(f)
	default:
		f.Close()
		return nil, fmt.Errorf("OpenAudioFile: unsupported audio format %q for %q (supported: .wav, .mp3)", filepath.Ext(filePath), filePath)
	}

	if err != nil {
		f.Close()
		return nil, fmt.Errorf("OpenAudioFile: decode %q: %w", filePath, err)
	}

	return &AudioPlayer{
		Streamer: streamer,
		Format:   format,
		File:     f,
		Done:     make(chan bool, 1),
	}, nil
}

// Starts playing the audio file from the beginning and returns errors from audio initialization or stream rewinding.
func (a *AudioPlayer) Start() error {
	audioSpeakerMu.Lock()
	if !audioSpeakerInitialized {
		if err := speaker.Init(a.Format.SampleRate, a.Format.SampleRate.N(time.Second/10)); err != nil {
			audioSpeakerMu.Unlock()
			return fmt.Errorf("AudioPlayer.Start: initialize audio output: %w", err)
		}
		audioSpeakerInitialized = true
	}
	audioSpeakerMu.Unlock()

	if err := a.Streamer.Seek(0); err != nil {
		return fmt.Errorf("AudioPlayer.Start: rewind audio stream: %w", err)
	}
	select {
	case <-a.Done:
	default:
	}

	speaker.Play(beep.Seq(a.Streamer, beep.Callback(func() {
		select {
		case a.Done <- true:
		default:
		}
	})))
	return nil
}

// Stops playing the audio file and rewinds the stream to the beginning.
func (a *AudioPlayer) Stop() error {
	speaker.Clear()
	if err := a.Streamer.Seek(0); err != nil {
		return fmt.Errorf("AudioPlayer.Stop: rewind audio stream: %w", err)
	}
	return nil
}

// Closes the audio file.
func (a *AudioPlayer) Close() error {
	if err := a.File.Close(); err != nil {
		return fmt.Errorf("AudioPlayer.Close: close audio file: %w", err)
	}
	return nil
}
