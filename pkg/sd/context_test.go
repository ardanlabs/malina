package sd

import (
	"errors"
	"runtime"
	"strings"
	"testing"
)

func TestMetalOverrides(t *testing.T) {
	for _, tc := range []struct {
		name       string
		darwin     bool
		params     ContextParams
		backend    string
		disableCFG bool
	}{
		{"Wan default", true, ContextParams{AudioEncoderPath: "encoder"}, "te=cpu", true},
		{"other platforms", false, ContextParams{AudioEncoderPath: "encoder"}, "", false},
		{"audio VAE only", true, ContextParams{AudioVAEPath: "vae"}, "", true},
		{"CPU default", true, ContextParams{AudioEncoderPath: "encoder", Backend: "cpu"}, "", false},
		{"Metal diffusion only", true, ContextParams{AudioEncoderPath: "encoder", Backend: "all=cpu,dit=MTL0"}, "", true},
		{"CPU diffusion only", true, ContextParams{AudioEncoderPath: "encoder", Backend: "unet=cpu,vae=MTL0"}, "unet=cpu,vae=MTL0,te=cpu", false},
		{"Metal default", true, ContextParams{AudioEncoderPath: "encoder", Backend: "MTL0,vae=cpu"}, "MTL0,vae=cpu,te=cpu", true},
		{"explicit CPU", true, ContextParams{AudioEncoderPath: "encoder", Backend: "te=cpu"}, "", true},
		{"explicit Metal", true, ContextParams{AudioEncoderPath: "encoder", Backend: "TE=MTL0"}, "", true},
		{"alias", true, ContextParams{AudioEncoderPath: "encoder", Backend: "vae=cpu, Text_Encoder = metal"}, "", true},
		{"options override", true, ContextParams{Backend: "te=cpu", Options: Options{"audio_encoder_path": "encoder", "backend": "vae=cpu"}}, "vae=cpu,te=cpu", true},
		{"unset encoder", true, ContextParams{AudioEncoderPath: "encoder", Options: Options{"audio_encoder_path": nil}}, "", true},
		{"unset backend", true, ContextParams{AudioEncoderPath: "encoder", Backend: "cpu", Options: Options{"backend": nil}}, "te=cpu", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			backend, disableCFG := metalOverrides(tc.params, tc.darwin)
			if backend != tc.backend || disableCFG != tc.disableCFG {
				t.Errorf("backend override, disable batched CFG: got %q, %t, want %q, %t", backend, disableCFG, tc.backend, tc.disableCFG)
			}
		})
	}
}

func TestWanEncoderWarning(t *testing.T) {
	testSetup(t)
	p := ContextParamsInit()
	p.AudioEncoderPath = "encoder"
	var warnings int
	SetLogCallback(func(level LogLevel, text string) {
		if level == LogWarn && strings.Contains(text, "te=cpu") {
			warnings++
		}
	})
	defer SetLogCallback(nil)
	ctx, err := NewContext(p)
	if err != nil {
		t.Fatal(err)
	}
	defer FreeContext(ctx)
	want := 0
	if runtime.GOOS == "darwin" {
		want = 1
	}
	if warnings != want {
		t.Fatalf("NewContext warnings: got %d, want %d", warnings, want)
	}
	for _, backend := range []string{"te=cpu", ""} {
		warnings = 0
		p.Backend = backend
		if err := SetContextModelOptions(ctx, p); err != nil {
			t.Fatal(err)
		}
		if backend == "te=cpu" && warnings != 0 || backend == "" && warnings != want {
			t.Errorf("SetContextModelOptions backend %q: unexpected warning count %d", backend, warnings)
		}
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
