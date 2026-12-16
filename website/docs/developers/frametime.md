# Frametime in Vuelto

Vuelto tracks and limits frame timing through a window. In this implementation, frametime is the time spent by one iteration of the application's loop, and framerate is the resulting number of frames per second.

## Default timing

A window starts with a target of **60 FPS**. On native builds, this target is stored in `Window.FPS`; in web builds, it is stored as `desiredFPS` and converted to a `frameDuration`.

The target can be changed with `SetFPS`:

```go
w.SetFPS(144)
```

`SetFPS` only accepts a value greater than zero. Passing `0` or a negative value leaves the current target unchanged. In a multi-window application, only the primary window paces the shared loop; the other windows refresh without duplicate pacing or low-framerate warnings.

To read the configured target:

```go
fps := w.GetFPS()
```

This returns the target FPS setting, not a real-time measurement of the application's current FPS.

## Frame pacing

The application loop should call `Refresh()` at the end of each frame, except when using multiple windows:

```go
for !w.Close() {
    // Update and draw.

    w.Refresh()
}
```

At the end of native `Refresh`, Vuelto calculates:

```text
elapsed = time since the previous Refresh
expected frame time = 1 second / configured FPS
remaining sleep time = expected frame time - elapsed
```

If the remaining sleep time is positive, Vuelto sleeps for that duration. If elapsed time is already greater than or equal to the expected frame time, Vuelto does not sleep.

The browser implementation uses the same pacing concept in `internal/window/web.go`: it measures the elapsed time from `lastTime` and sleeps for the part of the configured frame duration that remains.

Frame pacing is therefore an upper-target mechanism. Vuelto can keep a loop close to the requested frame time when work finishes quickly, but it cannot force the loop to reach the target when rendering or application work takes longer than that frame time.

## Delta time

Vuelto also measures the actual time between frames for use in movement and animation calculations:

```go
delta := w.GetDeltaTime()
```

On native builds, `GetDeltaTime` returns the actual seconds elapsed between the start of the previous frame and the current frame, including any pacing sleep. On web builds, it returns the elapsed seconds measured by the browser window implementation.

Delta time is useful because it represents real elapsed time rather than the configured FPS:

```go
positionX += movementPerSecond * w.GetDeltaTime()
```

The return value is a `float32` measured in seconds.

## Low-framerate warnings

Native builds warn after the first completed loop when the frame takes longer than the configured target and no sleep is performed. The warning indicates that the application is running below the requested FPS. Each window emits the warning immediately on the first over-budget frame, then at most once every five seconds while the slowdown continues.

The first loop is excluded so that initialization work does not immediately trigger a warning. To disable these native warnings, set:

```text
VUELTO_DISABLE_FRAMERATE_WARNINGS
```

The environment variable is detected by presence; it does not require a particular value.

## Notes

- `SetFPS` does not add a busy wait or repeatedly freeze a completed frame. It calculates and applies only the remaining time in the frame.
- Sleeping does not guarantee exact timing. OS scheduling and the time spent in application code can make actual frametimes longer or shorter.
- Use `GetDeltaTime` for frame-rate-independent movement.
- Use `GetFPS`/`SetFPS` for the configured pacing target, not for measuring an observed frame rate.
