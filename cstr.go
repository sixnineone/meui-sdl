package sdl

import (
	"runtime"
	"unsafe"
)

func toCString(s string) (uintptr, []byte) {
	b := make([]byte, len(s)+1)
	copy(b, s)
	return uintptr(unsafe.Pointer(&b[0])), b
}

func keepAlive(b []byte) { runtime.KeepAlive(b) }
