//go:build malina_model_tests

package sd

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/ardanlabs/malina/pkg/download"
)

// The core tests exercise nine workflows with their own fixture variables.
// Run the rest serially so only one model context owns GPU memory at a time.
func extraBundles() []download.Bundle {
	return slices.DeleteFunc(download.Catalog(), func(b download.Bundle) bool {
		switch b.Name {
		case "sd-1.5", "sdxl-base-1.0", "controlnet-canny-sd1.5", "controlnet-union-sdxl",
			"realesrgan-x4-anime", "adetailer-face-yolov8n", "animatediff-sd1.5",
			"moss-image-edit-hq", "kandinsky-imagesr-2.0":
			return true
		}
		return false
	})
}

func catalogContext(t testing.TB, bundle download.Bundle) ContextParams {
	t.Helper()
	dir := filepath.Join(os.Getenv("MALINA_ALL_MODELS_DIR"), bundle.Name)
	m, err := download.LoadManifest(dir)
	if err != nil {
		t.Fatalf("%v; run make download-model-%s", err, bundle.Name)
	}
	if m.Bundle != bundle.Name {
		t.Fatalf("manifest bundle: got %q, want %q", m.Bundle, bundle.Name)
	}
	c := ContextParamsInit()
	for _, f := range bundle.Files {
		path := m.Files[string(f.Role)]
		if path != filepath.Join(dir, f.Filename) {
			t.Fatalf("%s: got %q, want %q", f.Role, path, filepath.Join(dir, f.Filename))
		}
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if !info.Mode().IsRegular() || info.Size() == 0 {
			t.Fatalf("expected a nonempty model file at %s", path)
		}
		switch f.Role {
		case download.RoleDiffusion:
			c.DiffusionModelPath = path
		case download.RoleLLM:
			c.LLMPath = path
		case download.RoleLLMVision:
			c.LLMVisionPath = path
		case download.RoleVAE:
			c.VAEPath = path
		case download.RoleT5XXL:
			c.T5XXLPath = path
		case download.RoleTokenizer:
			c.Tokenizer = path
		case download.RoleEmbeddingsConn:
			c.EmbeddingsConnectorsPath = path
		case download.RoleControlNet:
			c.ControlNetPath = path
		case download.RoleAudioEncoder:
			c.AudioEncoderPath = path
		default:
			t.Fatalf("unhandled model role %q", f.Role)
		}
	}
	return c
}

func catalogImageParams(t testing.TB, name string) ImgGenParams {
	t.Helper()
	p := ImgGenParamsInit()
	p.Prompt, p.Seed = "a red sailboat on a blue lake", 73
	p.Sampler = SampleEuler
	switch name {
	case "mage-flow-turbo", "mage-flow-edit-turbo", "llada-image-turbo", "flux2-klein-4b":
		p.Steps, p.CFGScale = 4, 1
		if name == "mage-flow-edit-turbo" {
			p.Prompt = "Add a red sailboat to the scene."
			p.RefImages = []SDImage{makeGradient(384, 256, 37)}
		}
	case "minit2i-b-16":
		p.Steps, p.CFGScale = 100, 6
	case "z-image-turbo", "z-image-turbo-controlnet-union":
		p.Steps, p.CFGScale = 8, 1
		if name == "z-image-turbo-controlnet-union" {
			p.ControlImage = makeGradient(int(p.Width), int(p.Height), 37)
		}
	case "moss-image-sft":
		p.Steps, p.CFGScale = 20, 3
	case "nucleus-image":
		p.Steps, p.CFGScale = 24, 4.5
	case "flux2-klein-base-4b":
		p.Steps, p.CFGScale = 20, 4
	default:
		t.Fatalf("no generation recipe for %s", name)
	}
	return p
}

func catalogVideoParams(t testing.TB, name string) VideoGenParams {
	t.Helper()
	p, err := VideoGenParamsInit()
	if err != nil {
		t.Fatal(err)
	}
	p.Width, p.Height, p.VideoFrames, p.Seed = 192, 128, 9, 73
	p.Prompt = "a red sailboat crossing a blue lake"
	switch name {
	case "wan2.1-t2v-1.3b":
		p.Sample.Method, p.Sample.Steps, p.Sample.Guidance.TextCFG = SampleEuler, 20, 6
		p.Sample.FlowShift = 3
	case "fastwan2.2-ti2v-5b":
		p.Sample.Method, p.Sample.Steps, p.Sample.Guidance.TextCFG = SampleLCM, 3, 1
		p.Sample.CustomSigmas = []float32{1, .757, .522, 0}
	case "wan2.2-s2v-14b":
		p.Prompt = "a person talking"
		p.FPS = 24 // S2V overrides the requested rate with 16 fps.
		p.Sample.Method, p.Sample.Steps, p.Sample.Guidance.TextCFG = SampleEuler, 2, 6
		p.Sample.FlowShift = 3
		p.InitImage, err = LoadPNG(filepath.Join("..", "..", "samples", "adetailer-face.png"))
		if err != nil {
			t.Fatal(err)
		}
		audio := Audio{SampleRate: 16000, Channels: 1, Data: make([]float32, 16000)}
		for i := range audio.Data {
			audio.Data[i] = float32(.25 * math.Sin(2*math.Pi*440*float64(i)/16000))
		}
		p.RefAudios = []Audio{audio}
	default:
		t.Fatalf("no video recipe for %s", name)
	}
	return p
}

func catalogEnhancer(name string) func(Context, SDImage, KandinskyImageSRParams) (SDImage, error) {
	if name == "kandinsky-imagesr-2.0-flash" {
		return UpscaleKandinskyFlashImage
	}
	return UpscaleKandinskyImage
}

func catalogUpscaler(t testing.TB, name string, c ContextParams) func(int32) SDImage {
	t.Helper()
	enhance := catalogEnhancer(name)
	ctx, err := NewContext(ContextParamsInit())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { FreeContext(ctx) })
	input := makeGradient(137, 93, 37)
	p := KandinskyImageSRParamsInit()
	p.DiffusionModelPath, p.VAEPath = c.DiffusionModelPath, c.VAEPath
	return func(scale int32) SDImage {
		p.Scale = scale
		img, err := enhance(ctx, input, p)
		if err != nil {
			t.Fatal(err)
		}
		return img
	}
}

func TestCatalogGeneration(t *testing.T) {
	if os.Getenv("MALINA_ALL_MODELS_DIR") == "" {
		t.Skip("run make test-all for extended model coverage")
	}
	testSetup(t)
	for _, bundle := range extraBundles() {
		t.Run(bundle.Name, func(t *testing.T) {
			c := catalogContext(t, bundle)
			switch bundle.Name {
			case "kandinsky-imagesr-2.0-flash", "kandinsky-imagesr-2.0-int8":
				p := KandinskyImageSRParamsInit()
				p.DiffusionModelPath, p.VAEPath = c.DiffusionModelPath, c.VAEPath
				checkKandinskyEnhancement(t, p, catalogEnhancer(bundle.Name))
				upscale := catalogUpscaler(t, bundle.Name, c)
				for _, scale := range []int32{2, 4} {
					img := upscale(scale)
					w, h := uint32(scale*137), uint32(scale*93)
					if img.Width != w || img.Height != h || img.Channel != 3 || len(img.Data) != int(w*h*3) {
						t.Fatalf("ImageSR: got %dx%dx%d, %d bytes, want %dx%dx3", img.Width, img.Height, img.Channel, len(img.Data), w, h)
					}
					if bytes.Equal(img.Data[3:], img.Data[:len(img.Data)-3]) {
						t.Fatal("ImageSR returned uniform pixels")
					}
				}
			case "wan2.1-t2v-1.3b", "wan2.2-s2v-14b", "fastwan2.2-ti2v-5b":
				p := catalogVideoParams(t, bundle.Name)
				if bundle.Name == "wan2.1-t2v-1.3b" {
					t.Run("dry run", func(t *testing.T) {
						params := c
						params.Options = Options{"dry_run": true}
						ctx, err := NewContext(params)
						if err != nil {
							t.Fatal(err)
						}
						defer FreeContext(ctx)
						video, err := GenerateVideoWithInfo(ctx, p)
						if err != nil || len(video.Frames) != 0 || video.FPS != 0 || video.GenerationInfo != "" {
							t.Fatalf("dry run: got %d frames at %d fps, error %v", len(video.Frames), video.FPS, err)
						}
					})
				}
				if bundle.Name == "wan2.2-s2v-14b" {
					requireMetalExecution(t, nil, "wav2vec2", "t5")
				}
				ctx, err := NewContext(c)
				if err != nil {
					t.Fatal(err)
				}
				defer FreeContext(ctx)
				result, err := GenerateVideoWithInfo(ctx, p)
				if err != nil {
					t.Fatal(err)
				}
				if len(result.Frames) != int(p.VideoFrames) || result.FPS != 16 {
					t.Fatalf("got %d frames at %d fps, want %d at 16 fps", len(result.Frames), result.FPS, p.VideoFrames)
				}
				for i, frame := range result.Frames {
					if frame.Width != uint32(p.Width) || frame.Height != uint32(p.Height) || frame.Channel != 3 || len(frame.Data) != int(p.Width*p.Height*3) {
						t.Fatalf("frame %d: got %dx%dx%d, %d bytes", i, frame.Width, frame.Height, frame.Channel, len(frame.Data))
					}
				}
				if bytes.Equal(result.Frames[0].Data, result.Frames[len(result.Frames)-1].Data) {
					t.Error("first and last frames are identical")
				}
			default:
				p := catalogImageParams(t, bundle.Name)
				assertGenerateSmoke(t, c, p)
				if bundle.Name == "flux2-klein-4b" {
					p.Prompt = "Add a red sailboat to the scene."
					p.RefImages = []SDImage{makeGradient(384, 256, 37)}
					assertGenerateSmoke(t, c, p)
				}
			}
		})
	}
}

func BenchmarkCatalogGeneration(b *testing.B) {
	if os.Getenv("MALINA_ALL_MODELS_DIR") == "" {
		b.Skip("run make bench-all for extended model benchmarks")
	}
	benchSetup(b)
	for _, bundle := range extraBundles() {
		b.Run(bundle.Name, func(b *testing.B) {
			c := catalogContext(b, bundle)
			switch bundle.Name {
			case "kandinsky-imagesr-2.0-flash", "kandinsky-imagesr-2.0-int8":
				upscale := catalogUpscaler(b, bundle.Name, c)
				upscale(2)
				for b.Loop() {
					upscale(2)
				}
				b.ReportMetric(b.Elapsed().Seconds()/float64(b.N), "s/img")
			case "wan2.1-t2v-1.3b", "wan2.2-s2v-14b", "fastwan2.2-ti2v-5b":
				p := catalogVideoParams(b, bundle.Name)
				ctx, err := NewContext(c)
				if err != nil {
					b.Fatal(err)
				}
				defer FreeContext(ctx)
				if _, err := GenerateVideoWithInfo(ctx, p); err != nil {
					b.Fatalf("video warmup: %v", err)
				}
				for b.Loop() {
					if _, err := GenerateVideoWithInfo(ctx, p); err != nil {
						b.Fatal(err)
					}
				}
				b.ReportMetric(b.Elapsed().Seconds()/float64(b.N), "s/video")
			default:
				runGenerateBench(b, c, catalogImageParams(b, bundle.Name))
			}
		})
	}
}
