package sd

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/ardanlabs/malina/pkg/loader"
	"github.com/jupiterrider/ffi"
)

// PreviewCallback receives preview images produced during generation. Each
// SDImage and its Data are copied into Go-owned memory before the callback is
// invoked and remain valid after the callback returns.
//
// The callback is process-global, can be invoked concurrently, and must be
// concurrency-safe.
type PreviewCallback func(step int, frames []SDImage, noisy bool)

// PreviewInfo identifies the current native sampling pass. Both fields are
// zero before sampling starts; SamplePass is numbered from one since the
// start of each request. TotalSteps is the actual schedule length.
type PreviewInfo struct {
	SamplePass int32
	TotalSteps int32
}

// Tensor is an opaque handle to a ggml_tensor.
//
// A Tensor passed to BackendEvalCallback is valid only for the duration of
// that callback invocation. It must not be retained or dereferenced by Go.
type Tensor uintptr

// BackendEvalCallback controls backend evaluation of a tensor. The ask value
// and callback result have the same meaning as sd_graph_eval_callback_t in
// stable-diffusion.cpp.
//
// The callback is process-global, can be invoked concurrently, and must be
// concurrency-safe. The Tensor is valid only until the callback returns.
type BackendEvalCallback func(tensor Tensor, ask bool) bool

var (
	setBackendEvalCallbackFunc ffi.Fun
	previewOptions             ProgressOptions
	previewInfo                PreviewInfo

	backendEvalCif          ffi.Cif
	backendEvalClosure      *ffi.Closure
	backendEvalCallbackCode unsafe.Pointer
	backendEvalCallbackFun  uintptr

	callbacksMu            sync.Mutex
	previewUserHandler     PreviewCallback
	backendEvalUserHandler BackendEvalCallback
)

// loadCallbacksFuncs optionally loads the callback APIs added after older
// stable-diffusion.cpp releases. Missing symbols do not prevent Load from
// succeeding.
func loadCallbacksFuncs(lib ffi.Lib) error {
	backendFn, _ := lib.Prep("sd_set_backend_eval_callback", &ffi.TypeVoid, &ffi.TypePointer, &ffi.TypePointer)

	callbacksMu.Lock()
	defer callbacksMu.Unlock()

	if backendFn != (ffi.Fun{}) {
		if err := prepareBackendEvalCallback(); err != nil {
			return err
		}
	}
	setBackendEvalCallbackFunc = backendFn

	return nil
}

// GetPreviewInfo queries native preview metadata from inside a preview
// callback. The state is process-global, not per-context; configure previews
// once and serialize preview-enabled generation. The result is a Go-owned
// value and needs no freeing. Prefer GenerationProgress for concurrent previews.
func GetPreviewInfo() (PreviewInfo, error) {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()
	return previewInfo, nil
}

func prepareBackendEvalCallback() error {
	if backendEvalClosure != nil {
		return nil
	}
	if status := ffi.PrepCif(&backendEvalCif, ffi.DefaultAbi, 3, &ffi.TypeUint8,
		&ffi.TypePointer, &ffi.TypeUint8, &ffi.TypePointer); status != ffi.OK {
		return fmt.Errorf("PrepCif sd_graph_eval_callback_t: %v", status)
	}

	closure, code, callback, err := allocateCallbackClosure("sd_graph_eval_callback_t", &backendEvalCif, backendEvalTrampoline)
	if err != nil {
		return err
	}
	backendEvalClosure = closure
	backendEvalCallbackCode = code
	backendEvalCallbackFun = callback
	return nil
}

func allocateCallbackClosure(name string, cif *ffi.Cif, callback ffi.Callback) (*ffi.Closure, unsafe.Pointer, uintptr, error) {
	var code unsafe.Pointer
	closure := ffi.ClosureAlloc(unsafe.Sizeof(ffi.Closure{}), &code)
	if closure == nil {
		return nil, nil, 0, fmt.Errorf("ffi.ClosureAlloc for %s returned nil", name)
	}

	callbackFunc := ffi.NewCallback(callback)
	if status := ffi.PrepClosureLoc(closure, cif, callbackFunc, nil, code); status != ffi.OK {
		ffi.ClosureFree(closure)
		return nil, nil, 0, fmt.Errorf("PrepClosureLoc %s: %v", name, status)
	}
	return closure, code, callbackFunc, nil
}

// SetPreviewCallback configures a compatibility preview handler for subsequent
// GenerateImage, GenerateVideo and RunDGL calls. Configure it while generation
// is idle. Context-local ProgressOptions take precedence over these settings.
// Pass nil to disable the handler.
func SetPreviewCallback(callback PreviewCallback, mode PreviewMode, interval int, denoised bool, noisy bool) error {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()

	if _, err := PreviewModeName(mode); err != nil {
		return err
	}
	previewUserHandler = callback
	previewOptions = ProgressOptions{PreviewMode: mode, Interval: int32(interval), Denoised: denoised, Noisy: noisy}
	previewInfo = PreviewInfo{}
	return nil
}

// SetBackendEvalCallback installs the process-global backend evaluation
// callback. Pass nil to remove it. It returns ErrUnsupportedAPI when the
// loaded library predates this API.
func SetBackendEvalCallback(callback BackendEvalCallback) error {
	callbacksMu.Lock()
	defer callbacksMu.Unlock()

	if setBackendEvalCallbackFunc == (ffi.Fun{}) {
		return unsupported("sd_set_backend_eval_callback")
	}

	backendEvalUserHandler = callback
	var callbackCode unsafe.Pointer
	if callback != nil {
		callbackCode = backendEvalCallbackCode
	}
	var nilData unsafe.Pointer
	loader.Call(setBackendEvalCallbackFunc, nil, unsafe.Pointer(&callbackCode), unsafe.Pointer(&nilData))
	runtime.KeepAlive(backendEvalCallbackFun)
	return nil
}

func backendEvalTrampoline(_ *ffi.Cif, ret unsafe.Pointer, args *unsafe.Pointer, _ unsafe.Pointer) uintptr {
	arguments := (*[3]unsafe.Pointer)(unsafe.Pointer(args))
	tensor := Tensor(uintptr(*(*unsafe.Pointer)(arguments[0])))
	ask := *(*uint8)(arguments[1]) != 0

	callbacksMu.Lock()
	handler := backendEvalUserHandler
	callbacksMu.Unlock()

	result := handler != nil && handler(tensor, ask)
	*(*uint8)(ret) = 0
	if result {
		*(*uint8)(ret) = 1
	}
	return 0
}
