//go:build windows

package sdl

import (
	"strings"
	"syscall"

	"github.com/ebitengine/purego"
)

func openLibrary(name string) (uintptr, error) {
	switch {
	case strings.HasSuffix(name, "SDL3.so"):
		name = "SDL3.dll"
	case strings.HasSuffix(name, "SDL2.so"):
		name = "SDL2.dll"
	}
	h, err := syscall.LoadLibrary(name)
	return uintptr(h), err
}

func librarySymbol(handle uintptr, name string) uintptr {
	p, err := syscall.GetProcAddress(syscall.Handle(handle), name)
	if err != nil {
		return 0
	}
	return uintptr(p)
}

func registerLibFunc(fn any, handle uintptr, name string) {
	if p := librarySymbol(handle, name); p != 0 {
		purego.RegisterFunc(fn, p)
	}
}
