//go:build malina_model_tests

package sd

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// testEnvModelFile returns the path stored in env. The test is skipped when
// env is unset and fails when the configured file is missing. Used by the
// per-bundle smoke tests so each bundle binds to its own env var
// (MALINA_TEST_MODEL for sd-1.5, MALINA_SDXL_TEST_MODEL for sdxl-base-1.0)
// independently.
func testEnvModelFile(t *testing.T, env string) string {
	t.Helper()

	model := os.Getenv(env)
	if model == "" {
		t.Skipf("%s not set; skipping test that requires a model", env)
	}
	if _, err := os.Stat(model); err != nil {
		t.Fatalf("model file %q configured by %s is not present: %v", model, env, err)
	}
	return model
}

// testEnvBundleDir returns the bundle directory stored in env. The test is
// skipped when env is unset and fails when the configured directory or its
// manifest.json is missing. Multi-file smoke tests use the manifest to map
// bundle roles to model paths.
func testEnvBundleDir(t *testing.T, env string) string {
	t.Helper()

	dir := os.Getenv(env)
	if dir == "" {
		t.Skipf("%s not set; skipping test that requires a model bundle", env)
	}
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatalf("bundle dir %q configured by %s is not present: %v", dir, env, err)
	}
	if !info.IsDir() {
		t.Fatalf("bundle path %q configured by %s is not a directory", dir, env)
	}
	manifest := filepath.Join(dir, "manifest.json")
	if _, err := os.Stat(manifest); err != nil {
		t.Fatalf("bundle manifest %q configured by %s is not present: %v (did you run `malina model pull`?)", manifest, env, err)
	}
	return dir
}

// Output pixels alone cannot distinguish a Metal run from a CPU fallback.
// The native log callback runs on an output thread. CPU scratch buffers can
// coexist with Metal buffers, so check for positive evidence of Metal work.
func requireMetalExecution(t *testing.T, batched *bool, modules ...string) {
	t.Helper()
	if runtime.GOOS != "darwin" {
		return
	}
	var batch atomic.Bool
	seen := make([]atomic.Bool, len(modules))
	SetLogCallback(func(_ LogLevel, text string) {
		if strings.Contains(text, "batching compatible positive and negative UNet branches") {
			batch.Store(true)
		}
		if strings.Contains(text, " on MTL") {
			for i, module := range modules {
				if strings.Contains(text, module+" compute buffer size:") {
					seen[i].Store(true)
				}
			}
		}
	})
	t.Cleanup(func() {
		SetLogCallback(nil)
		if batched != nil && batch.Load() != *batched {
			t.Errorf("batched UNet execution: got %t, want %t", batch.Load(), *batched)
		}
		for i, module := range modules {
			if !seen[i].Load() {
				t.Errorf("no Metal compute buffer reported for %s", module)
			}
		}
	})
}

// TestGenerateImageSD15Smoke exercises batched CFG with both guidance branches.
// A Metal group normalization bug previously returned uniform white pixels.
//
// Requires MALINA_LIB and MALINA_TEST_MODEL. Skipped otherwise.
func TestGenerateImageSD15Smoke(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_TEST_MODEL")

	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath

	params := ImgGenParamsInit()
	params.Width, params.Height = 128, 128
	params.Steps = 4
	params.CFGScale = 7
	params.Seed = 73

	t.Run("default", func(t *testing.T) {
		requireMetalExecution(t, new(true), "unet")
		assertGenerateSmoke(t, cparams, params)
	})
	t.Run("dry run", func(t *testing.T) {
		c := cparams
		c.Options = Options{"dry_run": true, "segmented_compute": "on"}
		ctx, err := NewContext(c)
		if err != nil {
			t.Fatal(err)
		}
		defer FreeContext(ctx)

		var estimated atomic.Bool
		SetLogCallback(func(_ LogLevel, text string) {
			if strings.Contains(text, "dry run plan:") {
				estimated.Store(true)
			}
		})
		defer SetLogCallback(nil)
		p := params
		p.Prompt, p.BatchCount = "a cat", 2
		images, err := GenerateImages(ctx, p)
		if err != nil || len(images) != 0 {
			t.Fatalf("dry run: got %d images, %v, want no images and no error", len(images), err)
		}
		img, err := GenerateImage(ctx, p)
		if err != nil || len(img.Data) != 0 || img.GenerationInfo != "" || !estimated.Load() {
			t.Fatalf("dry run: got %d bytes, estimate logged %t, error %v", len(img.Data), estimated.Load(), err)
		}
	})
	if runtime.GOOS == "darwin" {
		t.Run("unbatched", func(t *testing.T) {
			requireMetalExecution(t, new(false), "unet")
			cparams.BatchedCFG = false
			assertGenerateSmoke(t, cparams, params)
		})
	}
}

// TestGenerateImagesSD15BatchSmoke verifies that Malina copies every native
// batch result before releasing the upstream result array.
func TestGenerateImagesSD15BatchSmoke(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_TEST_MODEL")

	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath
	ctx, err := NewContext(cparams)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer FreeContext(ctx)

	params := ImgGenParamsInit()
	params.Prompt = "a lovely cat"
	params.Width = 64
	params.Height = 64
	params.Steps = 1
	params.Seed = 42
	params.BatchCount = 2

	for call := range 2 {
		images, err := GenerateImages(ctx, params)
		if err != nil {
			t.Fatalf("GenerateImages call %d: %v", call, err)
		}
		if len(images) != 2 {
			t.Fatalf("GenerateImages call %d returned %d images, want 2", call, len(images))
		}
		for i, image := range images {
			if len(image.Data) != 64*64*3 {
				t.Fatalf("call %d image %d is invalid: %#v", call, i, image)
			}
			var info struct {
				Seed json.Number `json:"seed"`
			}
			metadata, err := GenerationMetadata(image.GenerationInfo)
			if err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal([]byte(metadata), &info); err != nil {
				t.Fatalf("image %d generation metadata: %v", i, err)
			}
			// The second image must report the incremented native seed,
			// not merely echo the request's starting seed.
			wantSeed := []string{"42", "43"}[i]
			if info.Seed.String() != wantSeed {
				t.Errorf("image %d metadata: got %s, want seed %s", i, metadata, wantSeed)
			}
		}
		images[0].Data[0] ^= 0xff
	}
}

func TestContextTargetAPISD15Smoke(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_TEST_MODEL")

	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath
	ctx, err := NewContext(cparams)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer FreeContext(ctx)

	if err := PreloadModels(ctx); err != nil {
		t.Fatalf("PreloadModels: %v", err)
	}
	supportsImages, err := ContextSupportsImageGeneration(ctx)
	if err != nil {
		t.Fatalf("ContextSupportsImageGeneration: %v", err)
	}
	if !supportsImages {
		t.Fatal("SD 1.5 context does not report image-generation support")
	}
	if _, err := ContextSupportsVideoGeneration(ctx); err != nil {
		t.Fatalf("ContextSupportsVideoGeneration: %v", err)
	}
	if err := CancelGeneration(ctx, CancelReset); err != nil {
		t.Fatalf("CancelGeneration reset: %v", err)
	}
}

func TestPreviewCallbackSD15Smoke(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_TEST_MODEL")

	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath
	ctx, err := NewContext(cparams)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer FreeContext(ctx)

	var callbacks atomic.Int32
	err = SetPreviewCallback(func(_ int, frames []SDImage, _ bool) {
		callbacks.Add(1)
		info, err := GetPreviewInfo()
		if err != nil {
			t.Errorf("GetPreviewInfo: %v", err)
		} else if info.SamplePass != 1 || info.TotalSteps != 4 {
			t.Errorf("preview info: got %+v, want pass 1 with 4 actual steps", info)
		}
		for i := range frames {
			if len(frames[i].Data) == 0 {
				t.Errorf("preview frame %d has no copied pixels", i)
			}
		}
	}, PreviewVAE, 1, true, false)
	if err != nil {
		t.Fatalf("SetPreviewCallback: %v", err)
	}
	if info, err := GetPreviewInfo(); err != nil || info != (PreviewInfo{}) {
		t.Fatalf("preview info before sampling: got %+v, %v, want zeros", info, err)
	}
	t.Cleanup(func() {
		if err := SetPreviewCallback(nil, PreviewNone, 1, false, false); err != nil {
			t.Errorf("disable preview callback: %v", err)
		}
	})

	params := ImgGenParamsInit()
	params.Prompt = "a cat"
	params.Width = 64
	params.Height = 64
	params.Steps = 2
	params.Seed = 42
	// The custom schedule determines the actual pass length, not Steps.
	params.CustomSigmas = []float32{14, 8, 3, 1, 0}
	if _, err := GenerateImage(ctx, params); err != nil {
		t.Fatalf("GenerateImage: %v", err)
	}
	if callbacks.Load() == 0 {
		t.Fatal("preview callback was not invoked")
	}
}

func TestGenerationProgressSD15(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_TEST_MODEL")
	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath
	ctx, err := NewContext(cparams)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer FreeContext(ctx)

	var mu sync.Mutex
	var events []GenerationProgress
	callback := func(event GenerationProgress) {
		mu.Lock()
		events = append(events, event)
		mu.Unlock()
	}
	options := ProgressOptions{PreviewMode: PreviewVAE, Interval: -2, Denoised: true}
	if err := SetGenerationProgressCallbackWithOptions(ctx, callback, options); err != nil {
		t.Fatalf("SetGenerationProgressCallback: %v", err)
	}
	params := ImgGenParamsInit()
	params.Prompt = "a blue cat"
	params.Width, params.Height = 64, 64
	params.Steps = 2
	params.Seed = 42
	params.BatchCount = 2
	// Native progress must report the four-step schedule, not echo Steps=2.
	params.CustomSigmas = []float32{14, 8, 3, 1, 0}
	for run := range 3 {
		mu.Lock()
		events = nil
		mu.Unlock()
		if _, err := GenerateImage(ctx, params); err != nil {
			t.Fatalf("GenerateImage: %v", err)
		}
		mu.Lock()
		captured := append([]GenerationProgress(nil), events...)
		mu.Unlock()
		var completed, timed, previewed, loaded bool
		var passes uint32
		for _, event := range captured {
			if event.Stage == "loading" && event.BytesProcessed > 0 && event.ElapsedSeconds > 0 {
				loaded = true
			}
			if event.Stage == "sampling" {
				if (event.SamplePass != 1 && event.SamplePass != 2) || event.Total != 4 || event.Unit != "steps" {
					t.Errorf("sampling event: got %+v, want pass 1 or 2, total 4, unit steps", event)
				}
				passes |= 1 << uint32(event.SamplePass)
				completed = completed || event.Completed == 4
				timed = timed || event.StepSeconds > 0
				if len(event.Denoised) > 0 {
					previewed = true
					if event.Completed != 2 || len(event.Noisy) != 0 || len(event.Denoised[0].Data) != 64*64*3 {
						t.Errorf("selected preview: got step %d, noisy %d, pixels %d", event.Completed, len(event.Noisy), len(event.Denoised[0].Data))
					}
				}
			}
		}
		if !completed || !timed || !previewed || passes != 6 {
			t.Fatalf("sampling results: completed %t, timed %t, previewed %t, passes mask %d", completed, timed, previewed, passes)
		}
		if run == 0 && !loaded {
			t.Fatal("missing native loading byte/timing payload")
		}
	}
	if err := SetGenerationProgressCallback(ctx, nil); err != nil {
		t.Fatalf("clear callback: %v", err)
	}
	mu.Lock()
	events = nil
	mu.Unlock()
	if _, err := GenerateImage(ctx, params); err != nil {
		t.Fatalf("GenerateImage after clear: %v", err)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(events) != 0 {
		t.Errorf("events after clear: got %d, want 0", len(events))
	}
}

func TestCancelGenerationSD15Smoke(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_TEST_MODEL")

	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath
	ctx, err := NewContext(cparams)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer FreeContext(ctx)

	started := make(chan struct{}, 1)
	SetProgressCallback(func(step int, _ int, _ float32) {
		if step > 0 {
			select {
			case started <- struct{}{}:
			default:
			}
		}
	})
	t.Cleanup(func() { SetProgressCallback(nil) })

	params := ImgGenParamsInit()
	params.Prompt = "a cat"
	params.Width = 128
	params.Height = 128
	params.Steps = 20
	params.Seed = 42
	done := make(chan error, 1)
	go func() {
		_, err := GenerateImage(ctx, params)
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(30 * time.Second):
		t.Fatal("generation did not report progress before cancellation timeout")
	}
	if err := CancelGeneration(ctx, CancelAll); err != nil {
		t.Fatalf("CancelGeneration: %v", err)
	}
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("cancelled GenerateImage returned nil error")
		}
	case <-time.After(30 * time.Second):
		t.Fatal("cancelled generation did not return")
	}
	if err := CancelGeneration(ctx, CancelReset); err != nil {
		t.Fatalf("CancelGeneration reset: %v", err)
	}
}

// TestGenerateImageSDXLSmoke mirrors the sd-1.5 test against the sdxl-
// base-1.0 bundle. SDXL's native resolution is 1024x1024 but the FFI
// happy-path is independent of denoising quality, so we still run at
// 64x64 / 1 step to keep the test fast. The point is to verify the C
// library accepts the SDXL checkpoint format through our ContextParams
// and returns a buffer of the requested shape.
//
// Requires MALINA_LIB and MALINA_SDXL_TEST_MODEL. Skipped otherwise.
func TestGenerateImageSDXLSmoke(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_SDXL_TEST_MODEL")

	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath

	params := ImgGenParamsInit()
	params.Steps = 1

	assertGenerateSmoke(t, cparams, params)
}

// TestGenerateImageImg2ImgSmoke exercises the InitImage path end-to-end:
// hand the C library a synthesized 128x128 RGB image as InitImage with a
// text prompt, and assert the returned buffer has the requested shape.
// The point is to verify the image tensor survives the FFI call and
// stable-diffusion.cpp's IMG2IMG branch runs to completion; the produced
// pixels are not validated for content quality.
//
// Requires MALINA_LIB and MALINA_TEST_MODEL. Skipped otherwise.
func TestGenerateImageImg2ImgSmoke(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_TEST_MODEL")

	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath

	ctx, err := NewContext(cparams)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer FreeContext(ctx)

	const dim = 128
	initImg := SDImage{
		Width:   dim,
		Height:  dim,
		Channel: 3,
		Data:    make([]byte, dim*dim*3),
	}
	for i := range initImg.Data {
		initImg.Data[i] = 128 // neutral grey
	}

	params := ImgGenParamsInit()
	params.Prompt = "a dog"
	params.Width = dim
	params.Height = dim
	params.Steps = 4
	params.Seed = 43
	params.Strength = 0.75
	params.InitImage = initImg

	img, err := GenerateImage(ctx, params)
	if err != nil {
		t.Fatalf("GenerateImage (img2img): %v", err)
	}
	if img.Width != uint32(params.Width) || img.Height != uint32(params.Height) {
		t.Errorf("dims: got %dx%d, want %dx%d", img.Width, img.Height, params.Width, params.Height)
	}
	if img.Channel != 3 {
		t.Errorf("Channel: got %d, want 3", img.Channel)
	}
	want := int(img.Width) * int(img.Height) * int(img.Channel)
	if len(img.Data) != want {
		t.Fatalf("Data length: got %d, want %d", len(img.Data), want)
	}
}

// TestImagePreprocessRulesSD15 verifies native image preprocessing changes a
// real img2img result instead of Malina silently dropping the rule string.
func TestImagePreprocessRulesSD15(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_TEST_MODEL")

	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath
	ctx, err := NewContext(cparams)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer FreeContext(ctx)

	const dim = 64
	initImage := SDImage{Width: dim, Height: dim, Channel: 3, Data: make([]byte, dim*dim*3)}
	for y := range dim {
		for x := range dim {
			offset := (y*dim + x) * 3
			initImage.Data[offset] = byte(x * 4)
			initImage.Data[offset+1] = byte(y * 4)
			initImage.Data[offset+2] = byte((x + 2*y) % 256)
		}
	}

	params := ImgGenParamsInit()
	params.Prompt = "a watercolor landscape"
	params.Width = dim
	params.Height = dim
	params.Steps = 4
	params.Seed = 91
	params.Strength = 0.5
	params.InitImage = initImage

	baseline, err := GenerateImage(ctx, params)
	if err != nil {
		t.Fatalf("GenerateImage baseline: %v", err)
	}
	params.InitImage, err = PreprocessCanny(initImage, CannyParams{HighThreshold: .08, LowThreshold: .04, Weak: .5, Strong: 1})
	if err != nil {
		t.Fatal(err)
	}
	processed, err := GenerateImage(ctx, params)
	if err != nil {
		t.Fatalf("GenerateImage with preprocessing: %v", err)
	}
	if bytes.Equal(processed.Data, baseline.Data) {
		t.Fatal("image preprocessing produced unchanged pixels")
	}
}

// TestGenerateImageImg2ImgFromJPEGSmoke walks the full path the
// example-img2img makefile target takes: write a JPEG to disk, load it
// with sd.LoadImage (which routes by extension), feed it to
// GenerateImage as InitImage, and assert the output has the requested
// shape. This is the regression test for the "make example-img2img with
// a .jpg input" failure mode.
//
// Requires MALINA_LIB and MALINA_TEST_MODEL. Skipped otherwise.
func TestGenerateImageImg2ImgFromJPEGSmoke(t *testing.T) {
	testSetup(t)
	modelPath := testEnvModelFile(t, "MALINA_TEST_MODEL")

	// Encode a neutral-grey 128x128 source as JPEG to a tempdir, then
	// load it back through sd.LoadImage so the extension-dispatch and
	// JPEG decode paths run before the FFI call.
	const dim = 128
	rgba := image.NewRGBA(image.Rect(0, 0, dim, dim))
	for i := range rgba.Pix {
		if i%4 == 3 {
			rgba.Pix[i] = 255
		} else {
			rgba.Pix[i] = 128
		}
	}
	jpegPath := filepath.Join(t.TempDir(), "src.jpg")
	f, err := os.Create(jpegPath)
	if err != nil {
		t.Fatalf("Create jpeg: %v", err)
	}
	if err := jpeg.Encode(f, rgba, &jpeg.Options{Quality: 95}); err != nil {
		f.Close()
		t.Fatalf("jpeg.Encode: %v", err)
	}
	f.Close()

	initImg, err := LoadImage(jpegPath)
	if err != nil {
		t.Fatalf("LoadImage(%s): %v", jpegPath, err)
	}
	if initImg.Channel != 3 || initImg.Width != dim || initImg.Height != dim {
		t.Fatalf("loaded source: got %dx%dx%d, want %dx%dx3", initImg.Width, initImg.Height, initImg.Channel, dim, dim)
	}

	cparams := ContextParamsInit()
	cparams.ModelPath = modelPath

	ctx, err := NewContext(cparams)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer FreeContext(ctx)

	params := ImgGenParamsInit()
	params.Prompt = "a dog"
	params.Width = dim
	params.Height = dim
	params.Steps = 4
	params.Seed = 43
	params.Strength = 0.75
	params.InitImage = initImg

	img, err := GenerateImage(ctx, params)
	if err != nil {
		t.Fatalf("GenerateImage (img2img from JPEG): %v", err)
	}
	if img.Width != uint32(params.Width) || img.Height != uint32(params.Height) || img.Channel != 3 {
		t.Errorf("output dims: got %dx%dx%d, want %dx%dx3", img.Width, img.Height, img.Channel, params.Width, params.Height)
	}
	want := int(img.Width) * int(img.Height) * int(img.Channel)
	if len(img.Data) != want {
		t.Fatalf("Data length: got %d, want %d", len(img.Data), want)
	}
}

// assertGenerateSmoke is the shared end-to-end body the per-bundle smoke
// tests delegate into. Caller supplies fully-prepared ContextParams (so
// each test wires whichever model paths its bundle needs) and the seed
// ImgGenParams; assertGenerateSmoke fills in the smoke defaults (small
// prompt, 64x64x1 if the caller didn't override, fixed seed), allocates
// a fresh Context, runs one generation, and asserts the returned image
// has the requested dimensions and survives a SavePNG / LoadPNG
// round-trip. Centralizing the body keeps the per-bundle tests focused
// on the bundle-specific configuration.
func assertGenerateSmoke(t *testing.T, cparams ContextParams, params ImgGenParams) {
	t.Helper()

	ctx, err := NewContext(cparams)
	if err != nil {
		t.Fatalf("NewContext: %v", err)
	}
	defer FreeContext(ctx)

	modelVersion, err := ModelVersionName(ctx)
	if err != nil {
		t.Fatalf("ModelVersionName: %v", err)
	}
	if modelVersion == "" || modelVersion == "Unknown" {
		t.Fatalf("ModelVersionName: got %q, want a detected model family", modelVersion)
	}

	if params.Prompt == "" {
		params.Prompt = "a cat"
	}
	if params.Width == 0 {
		params.Width = 64
	}
	if params.Height == 0 {
		params.Height = 64
	}
	if params.Steps == 0 {
		params.Steps = 1
	}
	if params.Seed == 0 {
		params.Seed = 42
	}

	img, err := GenerateImage(ctx, params)
	if err != nil {
		t.Fatalf("GenerateImage: %v", err)
	}

	if img.Width != uint32(params.Width) {
		t.Errorf("Width: got %d, want %d", img.Width, params.Width)
	}
	if img.Height != uint32(params.Height) {
		t.Errorf("Height: got %d, want %d", img.Height, params.Height)
	}
	if img.Channel != 3 {
		t.Errorf("Channel: got %d, want 3", img.Channel)
	}
	wantSize := int(img.Width) * int(img.Height) * int(img.Channel)
	if len(img.Data) != wantSize {
		t.Fatalf("Data length: got %d, want %d", len(img.Data), wantSize)
	}
	if len(img.Data) < 3 || bytes.Equal(img.Data[3:], img.Data[:len(img.Data)-3]) {
		t.Fatal("generated image has no pixel variation")
	}

	// SavePNG / LoadPNG round-trip on a real generated buffer.
	outPath := filepath.Join(t.TempDir(), "smoke.png")
	if err := img.SavePNG(outPath); err != nil {
		t.Fatalf("SavePNG: %v", err)
	}

	got, err := LoadPNG(outPath)
	if err != nil {
		t.Fatalf("LoadPNG: %v", err)
	}
	if got.Width != img.Width || got.Height != img.Height || got.Channel != img.Channel {
		t.Fatalf("round-trip dims: got %dx%dx%d, want %dx%dx%d",
			got.Width, got.Height, got.Channel,
			img.Width, img.Height, img.Channel)
	}
	if !bytes.Equal(got.Data, img.Data) {
		t.Error("round-trip pixel data: mismatch after PNG encode/decode")
	}
}
