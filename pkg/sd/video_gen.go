package sd

import (
	"errors"
	"fmt"
	"runtime"
	"unsafe"

	"github.com/ardanlabs/malina/pkg/loader"
	"github.com/jupiterrider/ffi"
)

// cAudio and cVideo mirror the live sd_audio_t and sd_video_t descriptors.
type cAudio struct {
	SampleRate uint32
	_          [4]byte
	Data       uintptr
}
type cVideo struct {
	Data  uintptr
	FPS   int32
	_     [4]byte
	Audio cAudio
}

// VideoGenerationResult owns frame pixels, audio, effective FPS and metadata.
type VideoGenerationResult struct {
	Frames         []SDImage
	Audio          Audio
	FPS            int32
	GenerationInfo string
}

// HighNoiseSampleParams configures the high-noise step count. Other overrides
// require an explicit DGL program.
type HighNoiseSampleParams struct {
	Steps int32
}

// VideoGenParams configures video generation. Start with VideoGenParamsInit.
// Unchanged compatibility fields are unset; Options supplies explicit overrides.
type VideoGenParams struct {
	Loras           []Lora
	Prompt          string
	NegativePrompt  string
	ClipSkip        int32
	InitImage       SDImage
	EndImage        SDImage
	RefImages       []SDImage
	RefVideos       []RefVideo
	RefAudios       []Audio
	ControlFrames   []SDImage
	Width           int32
	Height          int32
	Sample          SampleParams
	HighNoiseSample HighNoiseSampleParams
	MoeBoundary     float32
	Strength        float32
	Seed            int64
	VideoFrames     int32
	FPS             int32
	VaceStrength    float32
	VAETiling       TilingParams `sd:"vae_tiling"`
	Cache           CacheParams
	Hires           HiresParams
	CircularX       bool
	CircularY       bool
	Options         Options
}

var generateVideoFunc, videoFrameCountFunc, videoDecodeFunc ffi.Fun

func loadVideoFuncs(lib ffi.Lib) {
	generateVideoFunc = prepOptional(lib, "sd_generate_video", &ffi.TypeSint32, &ffi.TypePointer, &ffi.TypePointer, &ffi.TypePointer)
	videoFrameCountFunc = prepOptional(lib, "sd_ctx_get_video_frame_count", &ffi.TypeSint32, &ffi.TypePointer, &ffi.TypePointer, &ffi.TypeSint32)
	videoDecodeFunc = prepOptional(lib, "sd_video_decode", &ffi.TypeSint32, &ffi.TypePointer, &ffi.TypeUint64, &ffi.TypeSint32, &ffi.TypeUint64, &ffi.TypePointer, &ffi.TypePointer, &ffi.TypePointer)
}

// VideoFrameCount returns the model's effective frame count, which may differ
// from requested (Wan aligns 6 to 9). A nil model uses ctx's configuration;
// otherwise model is probed without changing ctx. Keep ctx idle during the call.
func VideoFrameCount(ctx Context, model *ContextParams, requested int32) (int32, error) {
	if ctx == 0 {
		return 0, errors.New("VideoFrameCount: nil context")
	}
	if videoFrameCountFunc == (ffi.Fun{}) {
		return 0, unsupported("sd_ctx_get_video_frame_count")
	}
	var ptr uintptr
	if model != nil {
		o, err := newOptions("ctx")
		if err != nil {
			return 0, err
		}
		defer o.free()
		if err := o.fields(*model, ContextParamsInit(), ""); err != nil {
			return 0, err
		}
		ptr = o.ptr
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var result ffi.Arg
	loader.Call(videoFrameCountFunc, &result, unsafe.Pointer(&ctx), unsafe.Pointer(&ptr), unsafe.Pointer(&requested))
	if int32(result) == 0 {
		return 0, fmt.Errorf("video frame count: %s", nativeDiagnostic())
	}
	return int32(result), nil
}

// DecodeVideo decodes an in-memory AVI, animated WebP, independent-frame VP8
// WebM, or another format when native FFmpeg fallback is available. Zero fps
// keeps the source rate; zero maxFrames keeps all frames. Pixels and soundtrack
// samples are Go-owned. No soundtrack returns a zero Audio.
func DecodeVideo(data []byte, fps int32, maxFrames uint64) ([]SDImage, Audio, error) {
	if videoDecodeFunc == (ffi.Fun{}) {
		return nil, Audio{}, unsupported("sd_video_decode")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p, size := unsafe.SliceData(data), uint64(len(data))
	var frames, samples uintptr
	var rate uint32
	framesOut, samplesOut, rateOut := &frames, &samples, &rate
	err := statusCall(videoDecodeFunc, unsafe.Pointer(&p), unsafe.Pointer(&size), unsafe.Pointer(&fps), unsafe.Pointer(&maxFrames), unsafe.Pointer(&framesOut), unsafe.Pointer(&samplesOut), unsafe.Pointer(&rateOut))
	runtime.KeepAlive(data)
	defer freeTensor(frames)
	defer freeTensor(samples)
	if err != nil {
		return nil, Audio{}, err
	}
	shape, err := tensorShape(frames, 1, 4)
	if err != nil {
		return nil, Audio{}, err
	}
	bytes, err := tensorBytes(frames)
	if err != nil {
		return nil, Audio{}, err
	}
	images, err := (DGLTensor{Type: 1, Shape: shape, Data: bytes}).Images()
	if err != nil {
		return nil, Audio{}, err
	}
	audio, err := audioFromC(&cAudio{SampleRate: rate, Data: samples})
	return images, audio, err
}

// VideoGenParamsInit returns Go compatibility defaults, not a native layout.
func VideoGenParamsInit() (VideoGenParams, error) {
	s := SampleParamsInit()
	return VideoGenParams{ClipSkip: -1, Width: 512, Height: 512, Sample: s, HighNoiseSample: HighNoiseSampleParams{Steps: -1}, MoeBoundary: .875, Strength: .75, Seed: -1, VideoFrames: 6, FPS: 16, VaceStrength: 1, VAETiling: TilingParams{TargetOverlap: .5}, Cache: CacheParamsInit(), Hires: HiresParamsInit()}, nil
}

func audioToC(audio Audio, field string) (cAudio, error) {
	if audio.Channels == 0 {
		return cAudio{}, fmt.Errorf("%s: zero channels", field)
	}
	if len(audio.Data)%int(audio.Channels) != 0 {
		return cAudio{}, fmt.Errorf("%s: incomplete sample frame", field)
	}
	t, err := createTensor(4, []int64{int64(audio.Channels), int64(audio.SampleCount())}, unsafe.Pointer(unsafe.SliceData(audio.Data)), uint64(len(audio.Data))*4)
	runtime.KeepAlive(audio)
	return cAudio{SampleRate: audio.SampleRate, Data: t}, err
}

func audioFromC(raw *cAudio) (Audio, error) {
	if raw == nil || raw.Data == 0 {
		return Audio{}, nil
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	shape, err := tensorShape(raw.Data, 4, 2)
	if err != nil {
		return Audio{}, err
	}
	var data *float32
	loader.Call(tensorDataFunc, unsafe.Pointer(&data), unsafe.Pointer(&raw.Data))
	if data == nil {
		return Audio{}, fmt.Errorf("reading audio tensor: %s", nativeDiagnostic())
	}
	out := Audio{SampleRate: raw.SampleRate, Channels: uint32(shape[0]), Data: append([]float32(nil), unsafe.Slice(data, int(shape[0]*shape[1]))...)}
	return out, nil
}

// GenerateVideo returns Go-owned frame and audio copies.
func GenerateVideo(ctx Context, params VideoGenParams) ([]SDImage, Audio, error) {
	frames, audio, _, err := GenerateVideoWithFPS(ctx, params)
	return frames, audio, err
}

// GenerateVideoWithFPS additionally returns the actual native frame rate.
func GenerateVideoWithFPS(ctx Context, params VideoGenParams) ([]SDImage, Audio, int32, error) {
	r, err := GenerateVideoWithInfo(ctx, params)
	if err != nil {
		return nil, Audio{}, 0, err
	}
	return r.Frames, r.Audio, r.FPS, nil
}

// GenerateVideoWithInfo returns all native outputs, independently owned by Go.
// A successful dry run returns the zero result and no error.
func GenerateVideoWithInfo(ctx Context, params VideoGenParams) (VideoGenerationResult, error) {
	if ctx == 0 {
		return VideoGenerationResult{}, errors.New("GenerateVideo: nil context")
	}
	if generateVideoFunc == (ffi.Fun{}) {
		return VideoGenerationResult{}, unsupported("sd_generate_video")
	}
	o, err := newOptions("vid_gen")
	if err != nil {
		return VideoGenerationResult{}, err
	}
	defer o.free()
	defaults, err := VideoGenParamsInit()
	if err != nil {
		return VideoGenerationResult{}, err
	}
	if err := o.fields(params, defaults, ""); err != nil {
		return VideoGenerationResult{}, err
	}
	if err := applyContextProgress(ctx); err != nil {
		return VideoGenerationResult{}, err
	}
	result, err := callResult(generateVideoFunc, unsafe.Pointer(&ctx), unsafe.Pointer(&o.ptr))
	if err != nil {
		return VideoGenerationResult{}, err
	}
	defer loader.Call(resultFreeFunc, nil, unsafe.Pointer(&result))
	frames, err := resultImages(result)
	if err != nil || len(frames) == 0 {
		return VideoGenerationResult{}, err
	}
	var raw *cAudio
	loader.Call(resultAudioFunc, unsafe.Pointer(&raw), unsafe.Pointer(&result))
	audio, err := audioFromC(raw)
	if err != nil {
		return VideoGenerationResult{}, err
	}
	var fps ffi.Arg
	loader.Call(resultFPSFunc, &fps, unsafe.Pointer(&result))
	out := VideoGenerationResult{Frames: frames, Audio: audio, FPS: int32(fps), GenerationInfo: frames[0].GenerationInfo}
	return out, nil
}
