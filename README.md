# meui-sdl

The SDL3 window, input and lifecycle layer for MeUI. It owns **no GL drawing**;
a renderer installs the context hooks.

```text
window.go             Window state, event queue, run loop
sdl3_window.go        SDL3 loading, primary window and GL context
sdl3_multiwindow.go   multi-window creation and presentation
sdl_window.go         legacy SDL2 path
clipboard.go          SDL clipboard
cursor.go             system cursors
textinput.go          IME/text-input geometry
safearea.go           safe-area query
hooks.go              renderer/GL hooks installed by a backend
loader_unix.go        dlopen on Linux/BSD
loader_darwin.go      dylib lookup on macOS
loader_ios.go         main-program handle lookup on iOS
loader_windows.go     LoadLibrary on Windows
```

## Current state

- Extracted from the old `mobilegles` window pump; `mobilegles` no longer owns
  the live window/input path for the current stack.
- Used by `meui-gl` (SDL3 + OpenGL) and `meui-render-sdlgpu` (SDL3 GPU).
- Desktop builds are purego and work with `CGO_ENABLED=0`. iOS uses the cgo
  c-archive path and resolves SDL symbols from the main program handle.
- SDL3 3.4.x is the supported runtime.
- Current release: **v0.1.12**. Android windows are created without
  `SDL_WINDOW_FULLSCREEN` so the system bars stay visible (edge-to-edge
  is the shell's job); text input starts lazily on Android with a
  clamped non-degenerate IME area.

## Renderer hooks

A renderer installs these before the first frame:

```go
InvalidateGLStateCache
ApplyBaseContextState
FlushBatches
GLFinish
GLGetIntegerv
LoadGL3Functions
LoadGLFunctions
SetScreenSize
```

The hooks keep window/event ownership here and GPU ownership in the renderer.

## Build

```sh
CGO_ENABLED=0 go build ./...
CGO_ENABLED=0 go test ./...
```

The windowed tests need SDL3 and a display/GL driver; tests that need them skip
otherwise.

MIT.
