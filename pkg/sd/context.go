package sd

import (
	"errors"
	"runtime"
	"strings"
	"unsafe"

	"github.com/ardanlabs/malina/pkg/utils"
	"github.com/jupiterrider/ffi"
)

// ContextParams configures model loading. Start with ContextParamsInit.
// Fields equal to its defaults are left unset in native options, allowing model
// recipes to choose defaults. Options explicitly overrides fields, including
// default-looking values; a nil option value requests native unset.
type ContextParams struct {
	ModelPath                   string
	ClipLPath                   string
	ClipGPath                   string
	ClipVisionPath              string
	T5XXLPath                   string
	LLMPath                     string
	LLMVisionPath               string
	DiffusionModelPath          string
	HighNoiseDiffusionModelPath string
	UncondDiffusionModelPath    string
	EmbeddingsConnectorsPath    string
	VAEPath                     string
	AudioVAEPath                string
	AudioEncoderPath            string // Wan S2V uses CPU text and audio encoding by default on Metal.
	TAESDPath                   string
	ControlNetPath              string
	Embeddings                  []Embedding
	TensorTypeRules             string
	NThreads                    int32
	Wtype                       SDType
	RngType                     RngType
	SamplerRngType              RngType
	Prediction                  Prediction
	LoraApplyMode               LoraApplyMode
	EnableMmap                  bool
	FlashAttn                   bool
	DiffusionFlashAttn          bool
	TaePreviewOnly              bool
	DiffusionConvDirect         bool
	VAEConvDirect               bool
	ForceSDXLVAEConvScale       bool
	VaeFormat                   SDVaeFormat
	MaxVram                     string
	MaxRAM                      string
	DisablePrefetch             bool
	EagerLoad                   bool
	DisableSegmentedCompute     bool
	Backend                     string
	ParamsBackend               string
	SplitMode                   string
	AutoFit                     bool
	RPCServers                  string
	ModelArgs                   string
	LinearScale                 float32
	AttnScale                   float32
	Tokenizer                   string
	SageAttn                    bool
	ConditioningCacheSize       int32
	// BatchedCFG is forced off for Metal until upstream's batched group
	// normalization is correct. This also overrides Options["batched_cfg"].
	BatchedCFG     bool
	FlashAttnMode  string
	ConvDirectMode string
	Options        Options
}

// cEmbedding mirrors the live sd_embedding_t descriptor.
type cEmbedding struct{ Name, Path uintptr }

var newSDCtxFunc, freeSDCtxFunc, setModelOptionsFunc ffi.Fun

func loadContextFuncs(lib ffi.Lib) error {
	var err error
	if err = loadOptionFuncs(lib); err != nil {
		return err
	}
	if newSDCtxFunc, err = lib.Prep("sd_ctx_create", &ffi.TypeSint32, &ffi.TypePointer, &ffi.TypePointer); err != nil {
		return loadError("sd_ctx_create", err)
	}
	if freeSDCtxFunc, err = lib.Prep("sd_ctx_free", &ffi.TypeVoid, &ffi.TypePointer); err != nil {
		return loadError("sd_ctx_free", err)
	}
	if setModelOptionsFunc, err = lib.Prep("sd_ctx_set_model_options", &ffi.TypeSint32, &ffi.TypePointer, &ffi.TypePointer); err != nil {
		return loadError("sd_ctx_set_model_options", err)
	}
	return nil
}

// ContextParamsInit returns Go compatibility defaults. Native options, rather
// than removed public C parameter layouts, own inference defaults.
func ContextParamsInit() ContextParams {
	return ContextParams{NThreads: NumPhysicalCores(), Wtype: SDTypeCount, RngType: RngCuda, SamplerRngType: RngTypeCount, Prediction: PredictionCount, VaeFormat: SDVaeFormatAuto, AutoFit: true, ConditioningCacheSize: 4, BatchedCFG: true}
}

// NewContext retains model configuration; weights load on first generation.
// Model errors may surface during capability queries or generation.
// Release the returned handle with FreeContext.
func NewContext(params ContextParams) (Context, error) {
	clearLastLog()
	o, err := newOptions("ctx")
	if err != nil {
		return 0, err
	}
	defer o.free()
	if err := o.contextFields(params); err != nil {
		return 0, err
	}
	var handle Context
	out := &handle
	if err := statusCall(newSDCtxFunc, unsafe.Pointer(&o.ptr), unsafe.Pointer(&out)); err != nil {
		return 0, err
	}
	return handle, nil
}

func (o *nativeOptions) contextFields(params ContextParams) error {
	if err := o.fields(params, ContextParamsInit(), ""); err != nil {
		return err
	}
	backend, disableBatchedCFG := metalOverrides(params, runtime.GOOS == "darwin")
	// https://github.com/leejet/stable-diffusion.cpp/issues/2149
	if disableBatchedCFG {
		if err := o.set("batched_cfg", false); err != nil {
			return err
		}
	}
	if backend != "" {
		if err := o.set("backend", backend); err != nil {
			return err
		}
		dispatchLog(LogWarn, "Wan S2V: using CPU text and audio encoding (te=cpu) to avoid a Metal crash in Wav2Vec2 (stable-diffusion.cpp #2629)")
	}
	return nil
}

// metalOverrides returns only the backend assignment to replace, if any.
func metalOverrides(params ContextParams, darwin bool) (string, bool) {
	assignment, audioEncoder := params.Backend, params.AudioEncoderPath
	if v, ok := params.Options["backend"]; ok {
		assignment, _ = v.(string) // nil explicitly unsets the field.
	}
	if v, ok := params.Options["audio_encoder_path"]; ok {
		audioEncoder, _ = v.(string)
	}
	var fallback, diffusion string
	var explicitTE bool
	for part := range strings.SplitSeq(strings.ToLower(assignment), ",") {
		key, value, found := strings.Cut(part, "=")
		if !found {
			if name := strings.TrimSpace(part); name != "" {
				fallback = name
			}
			continue
		}
		key = strings.ReplaceAll(strings.ReplaceAll(strings.TrimSpace(key), "-", ""), "_", "")
		switch key {
		case "all", "default", "*":
			fallback = strings.TrimSpace(value)
		case "diffusion", "model", "unet", "dit":
			diffusion = strings.TrimSpace(value)
		case "te", "clip", "text", "textencoder", "textencoders", "conditioner", "cond", "llm", "t5", "t5xxl":
			explicitTE = true
		}
	}
	if diffusion == "" {
		diffusion = fallback
	}
	isMetal := func(device string) bool {
		switch device {
		case "", "auto", "default", "gpu":
			return darwin
		default:
			return strings.HasPrefix(device, "metal") || strings.HasPrefix(device, "mtl")
		}
	}
	// Only Wan S2V uses audio_encoder_path. Its Wav2Vec2 loader follows TE,
	// not the audio backend: https://github.com/leejet/stable-diffusion.cpp/issues/2629
	if !darwin || audioEncoder == "" || explicitTE || !isMetal(fallback) {
		return "", isMetal(diffusion)
	}
	if assignment != "" {
		assignment += ","
	}
	return assignment + "te=cpu", isMetal(diffusion)
}

// SetContextModelOptions replaces an idle context's complete model configuration,
// including ControlNetPath. Execution settings, callbacks and cached components
// stay with the existing context. Model validity is checked lazily on use.
func SetContextModelOptions(ctx Context, params ContextParams) error {
	if ctx == 0 {
		return errors.New("SetContextModelOptions: nil context")
	}
	o, err := newOptions("ctx")
	if err != nil {
		return err
	}
	defer o.free()
	if err := o.contextFields(params); err != nil {
		return err
	}
	return statusCall(setModelOptionsFunc, unsafe.Pointer(&ctx), unsafe.Pointer(&o.ptr))
}

// FreeContext releases a context. Zero is ignored.
func FreeContext(ctx Context) {
	if ctx == 0 {
		return
	}
	freeSDCtxFunc.Call(nil, unsafe.Pointer(&ctx))
	clearPromptImage(ctx)
	progressMu.Lock()
	delete(generationProgressHandlers, ctx)
	delete(generationProgressOptions, ctx)
	progressMu.Unlock()
}

type cStringRefs struct{ keep []*byte }

func (r *cStringRefs) add(s string) (uintptr, error) {
	p, err := r.addPointer(s)
	return uintptr(unsafe.Pointer(p)), err
}

func (r *cStringRefs) addPointer(s string) (*byte, error) {
	if s == "" {
		return nil, nil
	}
	p, err := utils.BytePtrFromString(s)
	if err != nil {
		return nil, err
	}
	r.keep = append(r.keep, p)
	return p, nil
}

func boolToU8(b bool) uint8 {
	if b {
		return 1
	}
	return 0
}
