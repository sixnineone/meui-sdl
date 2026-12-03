//go:build ios

package sdl

import "github.com/ebitengine/purego"

// iOS links SDL3 into the app; there is no shared library to dlopen. Resolve
// symbols from the main program handle instead.
func openLibrary(name string) (uintptr, error) {
	return purego.Dlopen("", purego.RTLD_NOW|purego.RTLD_GLOBAL)
}

func librarySymbol(handle uintptr, name string) uintptr {
	p, err := purego.Dlsym(handle, name)
	if err != nil {
		return 0
	}
	return p
}

func registerLibFunc(fn any, handle uintptr, name string) {
	if p := librarySymbol(handle, name); p != 0 {
		purego.RegisterFunc(fn, p)
	}
}
