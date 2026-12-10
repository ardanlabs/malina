package sd

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/jupiterrider/ffi"
)

// ProgressCallback receives sampling progress. SecondsPerStep is the native
// time for the completed step. Loading events use GenerationProgressCallback.
type ProgressCallback func(step int, steps int, secondsPerStep float32)

// GenerationProgress is a Go-owned context-local event. Total == 0 means
// unknown. SamplePass counts from one per request, including batch images.
// Sampling carries step timing and optional preview frames; counted loading
// carries bytes processed and elapsed time. Unrecognized stages have no payload.
type GenerationProgress struct {
	Stage, Detail, Unit string
	SamplePass          int32
	Completed, Total    int64
	StepSeconds         float32
	Denoised, Noisy     []SDImage
	BytesProcessed      uint64
	ElapsedSeconds      float32
}

// GenerationProgressCallback receives synchronous events. It must not panic
// or reenter its context except to request cancellation.
type GenerationProgressCallback func(GenerationProgress)

// ProgressOptions configures context-local previews and terminal output.
// Interval > 0 selects every Nth logical step; < 0 selects step -N;
// zero selects the first sampling pass's final step.
type ProgressOptions struct {
	ConsoleProgress bool
	PreviewMode     PreviewMode
	Interval        int32
	Denoised, Noisy bool
}

type cGenerationProgress struct {
	Stage, Detail, Unit *byte
	Completed, Total    int64
	StageData           unsafe.Pointer
}

type cProgressFrames struct {
	Count  int32
	_      [4]byte
	Frames *uintptr
}

type cSamplingProgress struct {
	SamplePass      int32
	StepSeconds     float32
	Denoised, Noisy cProgressFrames
}

type cLoadingProgress struct {
	BytesProcessed uint64
	ElapsedSeconds float32
	_              [4]byte
}

type cPreviewOptions struct {
	Mode            *byte
	Interval        int32
	Denoised, Noisy uint8
	_               [2]byte
}

type cProgressOptions struct {
	ConsoleProgress uint8
	_               [7]byte
	Preview         cPreviewOptions
}

var (
	progressMu                 sync.Mutex
	progressUserHandler        ProgressCallback
	setGenerationProgressFunc  ffi.Fun
	generationProgressCif      ffi.Cif
	generationProgressClosure  *ffi.Closure
	generationProgressCode     unsafe.Pointer
	generationProgressFun      uintptr
	generationProgressHandlers map[Context]GenerationProgressCallback
	generationProgressOptions  map[Context]ProgressOptions
)

func loadProgressFuncs(lib ffi.Lib) error {
	fn, err := lib.Prep("sd_ctx_set_progress_callback", &ffi.TypeSint32,
		&ffi.TypePointer, &ffi.TypePointer, &ffi.TypePointer, &ffi.TypePointer)
	if err != nil {
		return loadError("sd_ctx_set_progress_callback", err)
	}
	setGenerationProgressFunc = fn
	if generationProgressClosure == nil {
		if status := ffi.PrepCif(&generationProgressCif, ffi.DefaultAbi, 2, &ffi.TypeVoid,
			&ffi.TypePointer, &ffi.TypePointer); status != ffi.OK {
			return fmt.Errorf("PrepCif sd_generation_progress_cb_t: %v", status)
		}
		closure, code, callback, err := allocateCallbackClosure("sd_generation_progress_cb_t", &generationProgressCif, generationProgressTrampoline)
		if err != nil {
			return err
		}
		generationProgressClosure, generationProgressCode, generationProgressFun = closure, code, callback
	}
	return nil
}

// SetProgressCallback configures a compatibility sampling handler applied to
// subsequent GenerateImage, GenerateVideo and RunDGL calls. Configure it while
// generation is idle. The handler may run concurrently on separate contexts.
func SetProgressCallback(callback ProgressCallback) {
	progressMu.Lock()
	defer progressMu.Unlock()
	progressUserHandler = callback
}

// SetGenerationProgressCallback installs a context-local callback with previews
// disabled. Register/clear only while ctx is idle. FreeContext releases it.
func SetGenerationProgressCallback(ctx Context, callback GenerationProgressCallback) error {
	return SetGenerationProgressCallbackWithOptions(ctx, callback, ProgressOptions{})
}

// SetGenerationProgressCallbackWithOptions installs a context-local callback
// with copied preview/output settings. Frames are copied before delivery.
// Pass nil to clear the callback. Register/clear only while ctx is idle.
func SetGenerationProgressCallbackWithOptions(ctx Context, callback GenerationProgressCallback, options ProgressOptions) error {
	return setContextProgress(setGenerationProgressFunc, ctx, callback, options)
}

func setContextProgress(fn ffi.Fun, ctx Context, callback GenerationProgressCallback, options ProgressOptions) error {
	if ctx == 0 {
		return errors.New("SetGenerationProgressCallback: nil context")
	}
	if _, err := PreviewModeName(options.PreviewMode); err != nil {
		return err
	}
	progressMu.Lock()
	defer progressMu.Unlock()
	if err := registerProgress(fn, ctx, callback != nil, options); err != nil {
		return err
	}
	if generationProgressHandlers == nil {
		generationProgressHandlers = make(map[Context]GenerationProgressCallback)
		generationProgressOptions = make(map[Context]ProgressOptions)
	}
	if callback == nil {
		delete(generationProgressHandlers, ctx)
		delete(generationProgressOptions, ctx)
	} else {
		generationProgressHandlers[ctx] = callback
		generationProgressOptions[ctx] = options
	}
	return nil
}

func registerProgress(fn ffi.Fun, ctx Context, enabled bool, options ProgressOptions) error {
	if fn == (ffi.Fun{}) {
		return unsupported("context progress callback")
	}
	name, err := PreviewModeName(options.PreviewMode)
	if err != nil {
		return err
	}
	var refs cStringRefs
	mode, err := refs.addPointer(name)
	if err != nil {
		return err
	}
	raw := cProgressOptions{ConsoleProgress: boolToU8(options.ConsoleProgress), Preview: cPreviewOptions{
		Mode: mode, Interval: options.Interval, Denoised: boolToU8(options.Denoised), Noisy: boolToU8(options.Noisy)}}
	p := &raw
	var code unsafe.Pointer
	if enabled {
		code = generationProgressCode
	}
	data := uintptr(ctx)
	err = statusCall(fn, unsafe.Pointer(&ctx), unsafe.Pointer(&code), unsafe.Pointer(&data), unsafe.Pointer(&p))
	runtime.KeepAlive(refs)
	runtime.KeepAlive(generationProgressFun)
	return err
}

// applyContextProgress bridges the legacy global handlers without binding the
// removed native globals. Context-local options take precedence over globals.
func applyContextProgress(ctx Context) error {
	progressMu.Lock()
	defer progressMu.Unlock()
	callbacksMu.Lock()
	defer callbacksMu.Unlock()
	options, local := generationProgressOptions[ctx]
	if !local {
		options = previewOptions
	}
	return registerProgress(setGenerationProgressFunc, ctx, local || progressUserHandler != nil || previewUserHandler != nil, options)
}

func copyProgressFrames(raw cProgressFrames) []SDImage {
	if raw.Count <= 0 || raw.Frames == nil {
		return nil
	}
	frames := make([]SDImage, 0, raw.Count)
	for _, tensor := range unsafe.Slice(raw.Frames, int(raw.Count)) {
		image, err := imageFromTensor(tensor)
		if err != nil {
			return nil
		}
		frames = append(frames, image)
	}
	return frames
}

func generationProgressTrampoline(_ *ffi.Cif, _ unsafe.Pointer, args *unsafe.Pointer, _ unsafe.Pointer) uintptr {
	arguments := (*[2]unsafe.Pointer)(unsafe.Pointer(args))
	raw := *(**cGenerationProgress)(arguments[0])
	ctx := Context(*(*uintptr)(arguments[1]))
	if raw == nil {
		return 0
	}
	event := GenerationProgress{Stage: cString(raw.Stage), Detail: cString(raw.Detail), Unit: cString(raw.Unit), Completed: raw.Completed, Total: raw.Total}
	if raw.StageData != nil {
		switch event.Stage {
		case "sampling":
			payload := (*cSamplingProgress)(raw.StageData)
			event.SamplePass, event.StepSeconds = payload.SamplePass, payload.StepSeconds
			event.Denoised, event.Noisy = copyProgressFrames(payload.Denoised), copyProgressFrames(payload.Noisy)
		case "loading":
			payload := (*cLoadingProgress)(raw.StageData)
			event.BytesProcessed, event.ElapsedSeconds = payload.BytesProcessed, payload.ElapsedSeconds
		}
	}
	progressMu.Lock()
	handler, legacy := generationProgressHandlers[ctx], progressUserHandler
	progressMu.Unlock()
	if handler != nil {
		handler(event)
	}
	if event.Stage == "sampling" {
		if legacy != nil {
			legacy(int(event.Completed), int(event.Total), event.StepSeconds)
		}
		callbacksMu.Lock()
		preview := previewUserHandler
		previewInfo = PreviewInfo{SamplePass: event.SamplePass, TotalSteps: int32(event.Total)}
		callbacksMu.Unlock()
		if preview != nil {
			if len(event.Denoised) > 0 {
				preview(int(event.Completed), event.Denoised, false)
			}
			if len(event.Noisy) > 0 {
				preview(int(event.Completed), event.Noisy, true)
			}
		}
	}
	return 0
}
