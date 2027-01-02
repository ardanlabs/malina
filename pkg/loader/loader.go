package loader

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/jupiterrider/ffi"
)

// LoadLibrary loads a stable-diffusion.cpp shared library by short name.
// The path can be an empty string to use the location set by the MALINA_LIB
// env variable. The lib should be the "short name" for the library, for
// example: stable-diffusion, ggml, ggml-base, ggml-cpu.
func LoadLibrary(path, lib string) (ffi.Lib, error) {
	if path == "" && os.Getenv("MALINA_LIB") != "" {
		path = os.Getenv("MALINA_LIB")
	}

	// Ensure the library path is set.
	if path == "" {
		return ffi.Lib{}, fmt.Errorf("library path not specified and MALINA_LIB env variable not set")
	}

	filename := GetLibraryFilename(path, lib)

	return load(filename)
}

// initThread prepares the calling OS thread for native code. It is replaced
// when the libraries live in a private libc namespace.
var initThread = func() {}

// Call invokes a function from a library opened by LoadLibrary. Go can run a
// goroutine on any OS thread, including threads the library's libc has never
// initialized, so every native call must go through here.
func Call(fn ffi.Fun, ret any, args ...any) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	initThread()
	fn.Call(ret, args...)
}

// GetLibraryFilename returns the full path to the library file for the given
// path and library name. The library name should be the "short name" (e.g.,
// "stable-diffusion", "ggml", "ggml-cpu"). The function returns the appropriate
// filename based on the current OS:
//   - Linux/FreeBSD: lib<name>.so
//   - Windows: <name>.dll
//   - Darwin: lib<name>.dylib
func GetLibraryFilename(path, lib string) string {
	switch runtime.GOOS {
	case "linux", "freebsd":
		return filepath.Join(path, fmt.Sprintf("lib%s.so", lib))
	case "windows":
		return filepath.Join(path, fmt.Sprintf("%s.dll", lib))
	case "darwin":
		return filepath.Join(path, fmt.Sprintf("lib%s.dylib", lib))
	default:
		return filepath.Join(path, lib)
	}
}
