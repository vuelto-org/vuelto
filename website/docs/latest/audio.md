# 🔊 Audio docs

Features for playing audio files, supporting `mp3` and `wav`.

## 📜 Usage

First, open a file with `OpenAudioFile()`. This func takes one arg, the file path to your audio file. Returns an `AudioPlayer` struct.

```go
myAudioFile, err := OpenAudioFile("path/to/audio.mp3")
```

You can now call the `Start()` and `Stop()` methods passing your audio player.

```go
// play!
if err := myAudioFile.Start(); err != nil {
    log.Fatal(err)
}

// ...

// stop.
if err := myAudioFile.Stop(); err != nil {
    log.Fatal(err)
}
```

`Start()` initializes the audio output once, rewinds the stream, and returns an error if playback cannot be initialized. `Stop()` stops playback, rewinds the stream, and returns any stream rewind error. Check the returned errors so audio failures are not silent.

If you don't need the audio anymore, call `myAudioFile.Close()` (which returns an `error`) to close the file:

```go
if err := myAudioFile.Close(); err != nil {
    log.Fatal(err)
}
```
