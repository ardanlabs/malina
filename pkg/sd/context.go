package sd

import (
	"errors"
	"unsafe"

	"github.com/ardanlabs/malina/pkg/utils"
	"github.com/jupiterrider/ffi"
)

// AttnType selects a native attention implementation or a module assignment
// such as "auto,diffusion=sage2,vae=off". The native library validates it.
type AttnType string

// Attention modes other than auto, flash and off apply only to diffusion.
const (
	AttnAuto          AttnType = "auto"
	AttnFlash         AttnType = "flash"
	AttnOff           AttnType = "off"
	AttnSage          AttnType = "sage"
	AttnSage1         AttnType = "sage1"
	AttnSage2         AttnType = "sage2"
	AttnSage2PlusPlus AttnType = "sage2++"
	AttnSage3         AttnType = "sage3"
	AttnInt8          AttnType = "int8"
	AttnSol           AttnType = "sol"
	AttnSpark         AttnType = "spark"
)

// ContextParams configures model loading. Start with ContextParamsInit.
// Fields equal to its defaults are left unset in native options, allowing model
// recipes to choose defaults. Options explicitly overrides fields, including
// default-looking values; a nil option value requests native unset.
// At creation, Options["dry_run"] = true logs memory estimates instead of
// producing media. Options["segmented_compute"] accepts "auto", "on" or
// "off" and takes precedence over DisableSegmentedCompute.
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
	AudioEncoderPath            string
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
	BatchedCFG                  bool
	AttnType                    AttnType // When set, overrides the legacy Flash and Sage flags.
	FlashAttnMode               string
	ConvDirectMode              string
	Options                     Options
}

// cEmbedding mirrors the live sd_embedding_t descriptor.
type cEmbedding struct{ Name, Path uintptr }

var newSDCtxFunc, freeSDCtxFunc, setModelOptionsFunc, preloadModelsFunc ffi.Fun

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
	preloadModelsFunc = prepOptional(lib, "sd_ctx_preload_models", &ffi.TypeSint32, &ffi.TypePointer)
	return nil
}

// ContextParamsInit returns Go compatibility defaults. Native options, rather
// than removed public C parameter layouts, own inference defaults.
func ContextParamsInit() ContextParams {
	return ContextParams{NThreads: NumPhysicalCores(), Wtype: SDTypeCount, RngType: RngCuda, SamplerRngType: RngTypeCount, Prediction: PredictionCount, VaeFormat: SDVaeFormatAuto, AutoFit: true, ConditioningCacheSize: 4, BatchedCFG: true}
}

// NewContext retains model configuration; weights load on first generation or PreloadModels.
// Model errors may surface during capability queries or generation.
// Release the returned handle with FreeContext.
func NewContext(params ContextParams) (Context, error) {
	clearLastLog()
	o, err := newOptions("ctx")
	if err != nil {
		return 0, err
	}
	defer o.free()
	if err := o.fields(params, ContextParamsInit(), ""); err != nil {
		return 0, err
	}
	var handle Context
	out := &handle
	if err := statusCall(newSDCtxFunc, unsafe.Pointer(&o.ptr), unsafe.Pointer(&out)); err != nil {
		return 0, err
	}
	return handle, nil
}

// PreloadModels loads an idle context's generation components without sampling.
// EagerLoad and memory budgets control placement. The run_once option must be off.
func PreloadModels(ctx Context) error {
	if ctx == 0 {
		return errors.New("PreloadModels: nil context")
	}
	if preloadModelsFunc == (ffi.Fun{}) {
		return unsupported("sd_ctx_preload_models")
	}
	return statusCall(preloadModelsFunc, unsafe.Pointer(&ctx))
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
	if err := o.fields(params, ContextParamsInit(), ""); err != nil {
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

// addNonNull passes an empty string as "" instead of null. Upstream constructs
// std::string from some parameters, such as tensor_type_rules, without a null
// check, and that aborts the process.
func (r *cStringRefs) addNonNull(s string) (uintptr, error) {
	p, err := utils.BytePtrFromString(s)
	if err != nil {
		return 0, err
	}
	r.keep = append(r.keep, p)
	return uintptr(unsafe.Pointer(p)), nil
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
