package sd

import (
	"errors"
	"strings"
	"testing"
)

func TestPreloadModelsRejectsRunOnce(t *testing.T) {
	testSetup(t)
	p := ContextParamsInit()
	p.Options = Options{"run_once": true}
	ctx, err := NewContext(p)
	if err != nil {
		t.Fatal(err)
	}
	defer FreeContext(ctx)
	err = PreloadModels(ctx)
	var native *NativeError
	if !errors.As(err, &native) || native.Status != StatusInvalidArgument || !strings.Contains(native.Message, "run_once") {
		t.Fatalf("PreloadModels: got %v, want native run_once rejection", err)
	}
}

func TestEmptyContextGenerationFails(t *testing.T) {
	testSetup(t)
	ctx, err := NewContext(ContextParamsInit())
	if err != nil {
		t.Fatal(err)
	}
	defer FreeContext(ctx)
	_, err = GenerateImage(ctx, ImgGenParamsInit())
	var native *NativeError
	if !errors.As(err, &native) || native.Message == "" {
		t.Fatalf("GenerateImage: got %v, want diagnostic NativeError", err)
	}
}

func TestContextAttention(t *testing.T) {
	testSetup(t)
	p := ContextParamsInit()
	for _, mode := range []AttnType{
		AttnAuto, AttnFlash, AttnOff, AttnSage, AttnSage1, AttnSage2,
		AttnSage2PlusPlus, AttnSage3, AttnInt8, AttnSol, AttnSpark,
		"auto,diffusion=sage2,vae=off",
	} {
		p.AttnType = mode
		ctx, err := NewContext(p)
		if err != nil {
			t.Fatalf("attention %q: %v", mode, err)
		}
		FreeContext(ctx)
	}
	p.AttnType = "vae=sage3"
	ctx, err := NewContext(p)
	defer FreeContext(ctx)
	var native *NativeError
	if !errors.As(err, &native) || !strings.Contains(native.Message, "attn_type") {
		t.Fatalf("diffusion-only mode on VAE: got %v, want native attn_type error", err)
	}
}

func TestContextOptionValidation(t *testing.T) {
	testSetup(t)
	for _, tc := range []struct {
		name    string
		options Options
		status  Status
		key     string
	}{
		{"unknown", Options{"not_a_key": 1}, StatusUnknownKey, "not_a_key"},
		{"type", Options{"n_threads": "eight"}, StatusTypeMismatch, "n_threads"},
		{"range", Options{"n_threads": int64(1) << 40}, StatusOutOfRange, "n_threads"},
		{"purpose", Options{"prompt": "test"}, StatusUnsupported, "prompt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := ContextParamsInit()
			p.Options = tc.options
			ctx, err := NewContext(p)
			defer FreeContext(ctx)
			var native *NativeError
			if !errors.As(err, &native) || native.Status != tc.status || !strings.Contains(native.Message, tc.key) {
				t.Fatalf("NewContext: got %v, want status %d and key %q", err, tc.status, tc.key)
			}
		})
	}
}
