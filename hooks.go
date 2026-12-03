package sdl

// The SDL layer owns the window and GL context, but not the renderer. The GL
// backend installs these hooks so context creation, switches and presents can
// keep its state and batches coherent without this package importing a renderer.
var (
	InvalidateGLStateCache = func() {}
	ApplyBaseContextState  = func() {}
	FlushBatches           = func() {}
	GLFinish               = func() {}
	GLGetIntegerv          = func(pname uint32, data uintptr) {}
	LoadGL3Functions       = func() {}
	LoadGLFunctions        = func() {}
	SetScreenSize          = func(width, height float32) {}
)

// GLProcAddress returns an OpenGL entry point from the current context.
func GLProcAddress(name string) uintptr {
	if SDL3_GL_GetProcAddress == nil {
		return 0
	}
	cs, keep := toCString(name)
	p := SDL3_GL_GetProcAddress(cs)
	keepAlive(keep)
	return p
}

// Error returns SDL's last error string.
func Error() string { return sdlError() }

// Init is a compatibility entry point; the SDL library is loaded and the
// video subsystem initialized by the first InitWindow call.
func Init() error { return nil }

// OpenLibrary and Lookup expose the platform's dynamic loader so sibling
// adapters (for example meui-gl's SDL platform services) do not duplicate the
// Windows/Unix split.
func OpenLibrary(name string) (uintptr, error)   { return openLibrary(name) }
func Lookup(handle uintptr, name string) uintptr { return librarySymbol(handle, name) }
