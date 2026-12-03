package sdl

import (
	"runtime"
	"testing"
)

func TestGL33ContextRequest(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs a local GL display")
	}
	SetGLContextVersion(3, 3, GLProfileCompatibility)
	defer SetGLContextVersion(2, 1, 0)
	w := InitWindow(160, 120)
	if w == nil {
		t.Skipf("no GL 3.3 window: %v", InitWindowError())
	}
	Shutdown()
}
