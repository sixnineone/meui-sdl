//go:build !windows && !darwin && !ios

package sdl

import "github.com/ebitengine/purego"

func openLibrary(name string) (uintptr, error) {
	return purego.Dlopen(name, purego.RTLD_NOW|purego.RTLD_GLOBAL)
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
