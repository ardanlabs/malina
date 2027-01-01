package sd

import (
	"encoding/json/jsontext"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

// TestWorkflowStrings runs each bundled workflow without model files. A source
// that parses gets as far as loading the missing model and fails there.
func TestWorkflowStrings(t *testing.T) {
	testSetup(t)
	ctx, err := NewContext(ContextParamsInit())
	if err != nil {
		t.Fatal(err)
	}
	defer FreeContext(ctx)
	image := makeGradient(64, 64, 1)
	dir := t.TempDir()

	run := map[string]func(path, prompt string) error{
		"RefineFaces": func(path, prompt string) error {
			p := FaceRefinementParamsInit()
			p.ModelPath, p.DetectorPath, p.Prompt, p.NegativePrompt = path, path, prompt, prompt
			_, err := RefineFaces(ctx, image, p)
			return err
		},
		"GenerateAnimateDiff": func(path, prompt string) error {
			p := AnimateDiffParamsInit()
			p.ModelPath, p.MotionModulePath, p.Prompt, p.NegativePrompt = path, path, prompt, prompt
			_, err := GenerateAnimateDiff(ctx, p)
			return err
		},
		"EditMOSSImage": func(path, prompt string) error {
			p := MOSSImageEditParamsInit()
			p.DiffusionModelPath, p.LLMPath, p.LLMVisionPath, p.TokenizerPath, p.VAEPath, p.LoraPath = path, path, path, path, path, path
			p.Prompt, p.NegativePrompt = prompt, prompt
			_, err := EditMOSSImage(ctx, image, p)
			return err
		},
		"UpscaleKandinskyImage": func(path, _ string) error {
			p := KandinskyImageSRParamsInit()
			p.DiffusionModelPath, p.VAEPath = path, path
			_, err := UpscaleKandinskyImage(ctx, image, p)
			return err
		},
		"UpscaleKandinskyFlashImage": func(path, _ string) error {
			p := KandinskyImageSRParamsInit()
			p.DiffusionModelPath, p.VAEPath = path, path
			_, err := UpscaleKandinskyFlashImage(ctx, image, p)
			return err
		},
	}
	for name, call := range run {
		for _, text := range []string{
			"\"quoted\" <b>\n\t",
			"\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F", // flag of Scotland
			"\a\v\x1b\x7f",
		} {
			err := call(filepath.Join(dir, "missing"+text), text)
			var native *NativeError
			if !errors.As(err, &native) || native.Status != StatusLoadFailed || !strings.Contains(native.Message, text) {
				t.Errorf("%s with %q: got %v, want status %d for the missing model", name, text, err, StatusLoadFailed)
			}
		}
		for _, text := range []string{"caf\xe9", "embedded\x00NUL"} {
			var native *NativeError
			if err := call(filepath.Join(dir, text), "a red fox"); err == nil || errors.As(err, &native) {
				t.Errorf("%s with path %q: got %v, want an error before native execution", name, text, err)
			}
		}
	}

	for _, tc := range []struct {
		name, path, prompt, negative string
		invalidUTF8                  bool
	}{
		{"prompt", "model", "private-prompt\x00", "", false},
		{"negative prompt", "model", "", "private-negative\xff", true},
		{"model path", "/private-model/\xff", "", "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := AnimateDiffParamsInit()
			p.ModelPath, p.MotionModulePath = tc.path, "motion"
			p.Prompt, p.NegativePrompt = tc.prompt, tc.negative
			_, err := GenerateAnimateDiff(ctx, p)
			if _, native := errors.AsType[*NativeError](err); err == nil || native {
				t.Fatal("expected a validation error before native execution")
			}
			if strings.Contains(err.Error(), "private-") {
				t.Error("workflow error exposed private input")
			}
			if _, ok := errors.AsType[*jsontext.SyntacticError](err); tc.invalidUTF8 && !ok {
				t.Error("invalid UTF-8 error lost its JSON cause")
			}
		})
	}
}
