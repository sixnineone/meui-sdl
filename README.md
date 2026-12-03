# meui-sdl

The SDL3 window/input layer for MeUI, extracted from `mobilegles`.

```text
window.go             Window state, event queue, run loop
sdl3_window.go        SDL3 loading, primary window/context
sdl3_multiwindow.go   multi-window creation and presentation
sdl_window.go         legacy SDL2 path
clipboard.go          SDL clipboard
cursor.go             system cursors
textinput.go          IME/text-input geometry
safearea.go           safe-area query
hooks.go              renderer/GL hooks installed by a backend
```

The package owns **no GL drawing**. A renderer installs the context hooks:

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

This is the first stage of the split: the code now builds as its own module,
but `mobilegles` still carries a copy of the window layer while the GL backend is
rewired. Once that switch is complete, the duplicate is deleted.

MIT.
