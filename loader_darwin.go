//go:build darwin && !ios

package sdl

import (
	"strings"

	"github.com/ebitengine/purego"
)

// macOS SDL3 is normally installed as a dylib. The callers use the Unix ".so"
// names, so try both spellings and Homebrew's versioned path.
func openLibrary(name string) (uintptr, error) {
	candidates := []string{name}
	if strings.HasSuffix(name, ".so") {
		base := strings.TrimSuffix(name, ".so")
		candidates = append(candidates, base+".dylib", base+".0.dylib")
	}
	if name == "libSDL3.so" {
		candidates = append(candidates, "/opt/homebrew/lib/libSDL3.dylib", "/usr/local/lib/libSDL3.dylib")
	}
	var last error
	for _, candidate := range candidates {
		h, err := purego.Dlopen(candidate, purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err == nil {
			return h, nil
		}
		last = err
	}
	return 0, last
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
