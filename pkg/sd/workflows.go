package sd

import (
	"embed"
	"encoding/binary"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"math"
	"math/rand/v2"
	"strings"
)

//go:embed workflows
var workflowFiles embed.FS

// FaceRefinementParams configures the bundled SD 1.5 ADetailer workflow.
// ModelPath is a complete SD 1.5 checkpoint; DetectorPath is a YOLO detector.
// Inpainting dimensions must be positive multiples of 64.
// Start with FaceRefinementParamsInit. A negative Seed selects a random seed.
type FaceRefinementParams struct {
	ModelPath      string
	DetectorPath   string
	Prompt         string
	NegativePrompt string
	InpaintWidth   int32
	InpaintHeight  int32
	Steps          int32
	Strength       float32
	CFGScale       float32
	Seed           int64
	Confidence     float32
	InputSize      int32
	TopK           int32
	Padding        int32
	MaskBlur       float32
}

// FaceRefinementParamsInit returns default face-refinement settings.
func FaceRefinementParamsInit() FaceRefinementParams {
	return FaceRefinementParams{InpaintWidth: 64, InpaintHeight: 64, Steps: 20, Strength: .75, CFGScale: 7, Seed: -1, Confidence: .3, InputSize: 640, TopK: 4, Padding: 32, MaskBlur: 4}
}

// RefineFaces detects and refines faces using Malina's embedded DGL workflow.
// The context supplies execution settings and caches; params supplies model paths.
// It returns a Go-owned final image with the executed source in GenerationInfo.
// No external DGL file is needed. Like RunDGL, this is a synchronous context call.
func RefineFaces(ctx Context, image SDImage, params FaceRefinementParams) (SDImage, error) {
	if ctx == 0 {
		return SDImage{}, errors.New("refine faces: nil context")
	}
	if err := validateImage(image); err != nil {
		return SDImage{}, err
	}
	if params.ModelPath == "" || params.DetectorPath == "" {
		return SDImage{}, errors.New("refine faces: checkpoint and detector paths are required")
	}
	if params.InpaintWidth <= 0 || params.InpaintHeight <= 0 || params.InpaintWidth%64 != 0 || params.InpaintHeight%64 != 0 || params.Steps <= 0 || !(params.Strength > 0 && params.Strength <= 1) || !finiteFloat(params.CFGScale) || !(params.Confidence >= 0 && params.Confidence <= 1) || params.InputSize <= 0 || params.TopK <= 0 || params.Padding < 0 || !(params.MaskBlur >= 0) || !finiteFloat(params.MaskBlur) {
		return SDImage{}, errors.New("refine faces: invalid sampling or region settings")
	}
	if params.Seed < 0 {
		params.Seed = rand.Int64()
	}
	source, err := workflowSource("workflows/adetailer.dgl", params.ModelPath, params.DetectorPath, params.Prompt, params.NegativePrompt, params.InpaintWidth, params.InpaintHeight, params.Steps, params.Strength, params.CFGScale, params.Seed, params.Confidence, params.InputSize, params.TopK, params.Padding, params.MaskBlur)
	if err != nil {
		return SDImage{}, fmt.Errorf("loading face refinement workflow: %w", err)
	}
	outputs, err := RunDGL(ctx, source, map[string]SDImage{"image": image})
	if err != nil || len(outputs) == 0 {
		return SDImage{}, err
	}
	images, err := outputs["image"].Images()
	if err != nil {
		return SDImage{}, err
	}
	result := images[0]
	result.GenerationInfo = source
	return result, nil
}

// AnimateDiffParams configures the bundled SD 1.5 text-to-video workflow.
// ModelPath is a complete SD 1.5 checkpoint; MotionModulePath is an AnimateDiff
// motion module. Start with AnimateDiffParamsInit. A negative Seed is random.
// Width and Height must be positive multiples of 64.
// FPS controls playback, not diffusion. Image/audio conditioning requires custom DGL.
type AnimateDiffParams struct {
	ModelPath        string
	MotionModulePath string
	Prompt           string
	NegativePrompt   string
	Width            int32
	Height           int32
	Frames           int32
	Steps            int32
	Seed             int64
	CFGScale         float32
	FPS              int32
}

// AnimateDiffParamsInit returns conservative text-to-video defaults.
func AnimateDiffParamsInit() AnimateDiffParams {
	return AnimateDiffParams{Width: 128, Height: 128, Frames: 4, Steps: 4, Seed: -1, CFGScale: 7, FPS: 1}
}

// GenerateAnimateDiff generates video using Malina's embedded DGL workflow.
// The context supplies execution settings and caches; params supplies model paths.
// Frames and metadata are Go-owned. No external DGL file is needed.
// Like RunDGL, this is a synchronous context call; audio is not generated.
func GenerateAnimateDiff(ctx Context, params AnimateDiffParams) (VideoGenerationResult, error) {
	if ctx == 0 {
		return VideoGenerationResult{}, errors.New("generate AnimateDiff: nil context")
	}
	if params.ModelPath == "" || params.MotionModulePath == "" {
		return VideoGenerationResult{}, errors.New("generate AnimateDiff: checkpoint and motion-module paths are required")
	}
	if params.Width <= 0 || params.Height <= 0 || params.Width%64 != 0 || params.Height%64 != 0 || params.Frames <= 0 || params.Steps <= 0 || params.FPS <= 0 || !finiteFloat(params.CFGScale) {
		return VideoGenerationResult{}, errors.New("generate AnimateDiff: invalid dimensions or sampling settings")
	}
	if params.Seed < 0 {
		params.Seed = rand.Int64()
	}
	source, err := workflowSource("workflows/animatediff.dgl", params.ModelPath, params.MotionModulePath, params.Prompt, params.Width, params.Height, params.Frames, params.Steps, params.NegativePrompt, params.Seed, params.CFGScale, params.FPS)
	if err != nil {
		return VideoGenerationResult{}, fmt.Errorf("loading AnimateDiff workflow: %w", err)
	}
	outputs, err := RunDGL(ctx, source, nil)
	if err != nil || len(outputs) == 0 {
		return VideoGenerationResult{}, err
	}
	frames, err := outputs["video"].Images()
	if err != nil {
		return VideoGenerationResult{}, err
	}
	fps := outputs["fps"]
	if fps.Type != 3 || len(fps.Data) != 8 {
		return VideoGenerationResult{}, errors.New("generate AnimateDiff: expected native I64 FPS")
	}
	for i := range frames {
		frames[i].GenerationInfo = source
	}
	result := VideoGenerationResult{Frames: frames, FPS: int32(binary.LittleEndian.Uint64(fps.Data)), GenerationInfo: source}
	return result, nil
}

// MOSSImageEditParams configures the bundled MOSS-Image Edit HQ workflow.
// Supply MOSS SFT diffusion weights, a Qwen3.5 text encoder and vision projector,
// its tokenizer, the FLUX.2 VAE and the armV5 editing LoRA. Output dimensions
// must be positive multiples of 16. A negative Seed selects a random seed.
type MOSSImageEditParams struct {
	DiffusionModelPath string
	LLMPath            string
	LLMVisionPath      string
	TokenizerPath      string
	VAEPath            string
	LoraPath           string
	LoraWeight         float32
	Prompt             string
	NegativePrompt     string
	Width              int32
	Height             int32
	Steps              int32
	CFGScale           float32
	Seed               int64
}

// MOSSImageEditParamsInit returns the upstream HQ editing defaults.
func MOSSImageEditParamsInit() MOSSImageEditParams {
	return MOSSImageEditParams{LoraWeight: 1, Width: 512, Height: 512, Steps: 20, CFGScale: 3, Seed: -1}
}

// EditMOSSImage edits one RGB reference using Malina's embedded HQ workflow.
// The reference latent is aligned to multiples of 16 and capped at a 1024-pixel
// long edge. The input is not mutated. The result owns its pixels and retains
// replayable DGL source in GenerationInfo. Like RunDGL, this is synchronous;
// the context supplies execution settings and caches, not model paths.
func EditMOSSImage(ctx Context, image SDImage, params MOSSImageEditParams) (SDImage, error) {
	if ctx == 0 {
		return SDImage{}, errors.New("edit MOSS image: nil context")
	}
	if err := validateImage(image); err != nil {
		return SDImage{}, err
	}
	if params.DiffusionModelPath == "" || params.LLMPath == "" || params.LLMVisionPath == "" || params.TokenizerPath == "" || params.VAEPath == "" || params.LoraPath == "" {
		return SDImage{}, errors.New("edit MOSS image: diffusion, text encoder, vision projector, tokenizer, VAE and LoRA paths are required")
	}
	if params.Width <= 0 || params.Height <= 0 || params.Width%16 != 0 || params.Height%16 != 0 || params.Steps <= 0 || !finiteFloat(params.CFGScale) || !finiteFloat(params.LoraWeight) {
		return SDImage{}, errors.New("edit MOSS image: invalid dimensions or sampling settings")
	}
	if params.Seed < 0 {
		params.Seed = rand.Int64()
	}
	source, err := workflowSource("workflows/moss-image-edit-hq.dgl", params.DiffusionModelPath, params.LLMPath, params.LLMVisionPath, params.TokenizerPath, params.VAEPath, params.LoraPath, params.LoraWeight, params.Prompt, params.NegativePrompt, params.Width, params.Height, params.Steps, params.CFGScale, params.Seed)
	if err != nil {
		return SDImage{}, fmt.Errorf("loading MOSS image editing workflow: %w", err)
	}
	outputs, err := RunDGL(ctx, source, map[string]SDImage{"image": image})
	if err != nil || len(outputs) == 0 {
		return SDImage{}, err
	}
	images, err := outputs["result"].Images()
	if err != nil {
		return SDImage{}, err
	}
	result := images[0]
	result.GenerationInfo = source
	return result, nil
}

// KandinskyImageSRParams configures the standard and Flash ImageSR workflows.
// Supply the bundle's diffusion transformer and matching FLUX VAE paths.
// Start with KandinskyImageSRParamsInit.
type KandinskyImageSRParams struct {
	DiffusionModelPath string
	VAEPath            string
	Scale              int32 // 1 enhances at the original size; 2 and 4 enlarge.
	Creativity         *int  // 0–8, from faithful to creative. Nil preserves level 4.
}

// KandinskyImageSRParamsInit returns the default 2x super-resolution settings.
func KandinskyImageSRParamsInit() KandinskyImageSRParams {
	return KandinskyImageSRParams{Scale: 2}
}

// UpscaleKandinskyImage enhances or enlarges an RGB image using the embedded ImageSR workflow.
// It applies one calibrated Euler step per overlapping 1024x1024 output tile,
// blends tile edges and crops padding to exactly Scale times the input size.
// Input pixels are not mutated; output pixels and GenerationInfo are Go-owned.
// Like RunDGL, this is synchronous. The context supplies execution settings and
// caches, not model paths. Native per-tensor memory limits apply to the full
// output accumulator; tiling does not remove that limit.
func UpscaleKandinskyImage(ctx Context, image SDImage, params KandinskyImageSRParams) (SDImage, error) {
	return upscaleKandinsky(ctx, image, params, "workflows/kandinsky-imagesr.dgl")
}

// UpscaleKandinskyFlashImage uses the ImageSR Flash transformer with a tiled
// FLUX VAE and restores low-frequency colors from the original RGB image.
func UpscaleKandinskyFlashImage(ctx Context, image SDImage, params KandinskyImageSRParams) (SDImage, error) {
	return upscaleKandinsky(ctx, image, params, "workflows/kandinsky-imagesr-flash.dgl")
}

func upscaleKandinsky(ctx Context, image SDImage, params KandinskyImageSRParams, path string) (SDImage, error) {
	if ctx == 0 {
		return SDImage{}, errors.New("upscale Kandinsky image: nil context")
	}
	if err := validateImage(image); err != nil {
		return SDImage{}, err
	}
	if params.DiffusionModelPath == "" || params.VAEPath == "" {
		return SDImage{}, errors.New("upscale Kandinsky image: diffusion and VAE paths are required")
	}
	// Both upstream ImageSR templates calibrate the Euler step by scale and level.
	level := 4
	if params.Creativity != nil {
		level = *params.Creativity
	}
	if level < 0 || level > 8 {
		return SDImage{}, errors.New("upscale Kandinsky image: creativity must be between 0 and 8")
	}
	var timesteps [9]float64
	switch params.Scale {
	case 1:
		timesteps = [9]float64{.005, .015, .025, .035, .05, .07, .086, .10, .118}
	case 2:
		timesteps = [9]float64{.07, .086, .118, .134, .15, .18, .21, .27, .30}
	case 4:
		timesteps = [9]float64{.17, .1885, .207, .2255, .244, .278, .312, .346, .38}
	default:
		return SDImage{}, errors.New("upscale Kandinsky image: scale must be 1, 2 or 4")
	}
	source, err := workflowSource(path, params.DiffusionModelPath, params.VAEPath, params.Scale, timesteps[level])
	if err != nil {
		return SDImage{}, fmt.Errorf("loading Kandinsky ImageSR workflow: %w", err)
	}
	outputs, err := RunDGL(ctx, source, map[string]SDImage{"image": image})
	if err != nil || len(outputs) == 0 {
		return SDImage{}, err
	}
	images, err := outputs["result"].Images()
	if err != nil {
		return SDImage{}, err
	}
	result := images[0]
	result.GenerationInfo = source
	return result, nil
}

// workflowSource fills in an embedded workflow. DGL strings are JSON literals,
// so string arguments need JSON escapes: Go's \v, \x1b and \U000e0067 are invalid.
func workflowSource(path string, args ...any) (string, error) {
	workflow, err := workflowFiles.ReadFile(path)
	if err != nil {
		return "", err
	}
	for i, arg := range args {
		text, ok := arg.(string)
		if !ok {
			continue
		}
		if strings.ContainsRune(text, 0) {
			return "", errors.New("workflow string contains NUL")
		}
		quoted, err := jsontext.AppendQuote(nil, text)
		if err != nil {
			return "", fmt.Errorf("quoting workflow string: %w", err)
		}
		args[i] = quoted
	}
	return fmt.Sprintf(string(workflow), args...), nil
}

func finiteFloat(value float32) bool {
	return !math.IsNaN(float64(value)) && !math.IsInf(float64(value), 0)
}
