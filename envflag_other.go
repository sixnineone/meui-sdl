//go:build !android

package sdl

import "os"

func envFlag(name string) string { return os.Getenv(name) }
