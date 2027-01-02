package loader

import (
	"debug/elf"
	"fmt"
	"path/filepath"
	"runtime"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/jupiterrider/ffi"
)

func load(filename string) (ffi.Lib, error) {
	open, err := namespaceLoader()
	if err != nil {
		return ffi.Lib{}, err
	}
	return open(filename)
}

// Other engines can ship incompatible GGML libraries with identical SONAMEs.
// Keep this SDK and its companion libraries in one private glibc namespace.
var namespaceLoader = sync.OnceValues(func() (func(string) (ffi.Lib, error), error) {
	addr, err := purego.Dlsym(purego.RTLD_DEFAULT, "dlmopen")
	if err != nil {
		// Linux libcs without linker namespaces retain the standard loader.
		return ffi.Load, nil
	}

	var dlmopen func(int, string, int32) uintptr
	var dlinfo func(uintptr, int32, *int) int32
	var dlerror func() string
	purego.RegisterFunc(&dlmopen, addr)
	purego.RegisterLibFunc(&dlinfo, purego.RTLD_DEFAULT, "dlinfo")
	purego.RegisterLibFunc(&dlerror, purego.RTLD_DEFAULT, "dlerror")

	open := func(id int, filename string) (ffi.Lib, error) {
		// dlerror reports the last failure on the calling thread.
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()

		// Library constructors run on this thread too.
		initThread()

		handle := dlmopen(id, filename, purego.RTLD_NOW|purego.RTLD_LOCAL)
		if handle == 0 {
			return ffi.Lib{}, fmt.Errorf("dlmopen %s: %s", filename, dlerror())
		}
		return ffi.Lib{Addr: handle}, nil
	}

	// Hold one libc reference for the process lifetime. The namespace stays
	// valid even if callers close every library or the first load fails.
	const lmIDNewLM = -1
	anchor, err := open(lmIDNewLM, "libc.so.6")
	if err != nil {
		return nil, err
	}

	// Before 2.42, glibc leaves the ctype tables of a dlmopen'd libc unset on
	// threads that libc did not create (glibc bug 32483), and the first
	// tolower or strtod there crashes. Selecting the global locale sets them.
	uselocale, err := purego.Dlsym(anchor.Addr, "uselocale")
	if err != nil {
		return nil, err
	}
	const lcGlobalLocale = ^uintptr(0)
	initThread = func() { purego.SyscallN(uselocale, lcGlobalLocale) }

	const rtldDILMID = 1
	var id int
	if dlinfo(anchor.Addr, rtldDILMID, &id) != 0 {
		return nil, fmt.Errorf("dlinfo: unable to identify private linker namespace")
	}

	return func(filename string) (ffi.Lib, error) {
		// Some archives ship libggml.so as a copy, not a symlink. Reuse
		// the versioned dependency so we don't create a second registry.
		if name := ggmlSONAME(filename); name != "" {
			const rtldNoLoad = 4
			if handle := dlmopen(id, name, purego.RTLD_NOW|rtldNoLoad); handle != 0 {
				return ffi.Lib{Addr: handle}, nil
			}
		}
		return open(id, filename)
	}, nil
})

func ggmlSONAME(filename string) string {
	base := filepath.Base(filename)
	if base != "libggml.so" && base != "libggml-base.so" {
		return ""
	}

	f, err := elf.Open(filename)
	if err != nil {
		return ""
	}
	defer f.Close()

	names, err := f.DynString(elf.DT_SONAME)
	if err != nil || len(names) != 1 {
		return ""
	}
	return names[0]
}
