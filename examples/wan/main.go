// wan generates a short video from text with Wan2.1 and saves a Motion-JPEG AVI.
//
// Run from the repository root after `malina model pull wan2.1-t2v-1.3b`:
//
//	make example-wan
package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"

	"github.com/ardanlabs/malina/pkg/download"
	"github.com/ardanlabs/malina/pkg/sd"
)

func main() {
	prompt := "Wide landscape shot of a single sailboat sailing on a calm alpine lake. The entire boat and its white sails are in the center of the frame. Pine forests and snow-capped mountains in the distance. Gentle waves ripple in the foreground. Natural sunlight, realistic travel footage."
	outPath := "wan.avi"

	bundleDir := filepath.Join(download.DefaultModelsDir(), "wan2.1-t2v-1.3b")
	manifest, err := download.LoadManifest(bundleDir)
	if err != nil {
		log.Fatalf("load model bundle: %v (run `malina model pull wan2.1-t2v-1.3b` first)", err)
	}

	libDir := download.DefaultLibrariesDir()
	if err := download.VerifyDefaultInstall(context.Background(), libDir); err != nil {
		log.Fatalf("verify default libraries: %v (did you run `malina install -u`?)", err)
	}
	if err := sd.Load(libDir); err != nil {
		log.Fatalf("sd.Load: %v", err)
	}
	if err := sd.Init(libDir); err != nil {
		log.Fatalf("sd.Init: %v", err)
	}

	cparams := sd.ContextParamsInit()
	cparams.DiffusionModelPath = manifest.Files[string(download.RoleDiffusion)]
	cparams.T5XXLPath = manifest.Files[string(download.RoleT5XXL)]
	cparams.VAEPath = manifest.Files[string(download.RoleVAE)]
	ctx, err := sd.NewContext(cparams)
	if err != nil {
		log.Fatalf("create Wan context: %v", err)
	}
	defer sd.FreeContext(ctx)

	params, err := sd.VideoGenParamsInit()
	if err != nil {
		log.Fatalf("initialize video parameters: %v", err)
	}
	params.Prompt = prompt
	params.NegativePrompt = "oversaturated, overexposed, blurry, cropped, distorted, painting, text, watermark"
	params.Width, params.Height = 432, 256
	params.VideoFrames = 33 // Wan encodes the first frame, then groups of four.
	params.Seed = 42
	params.Sample.Method = sd.SampleEuler
	params.Sample.Steps = 20
	params.Sample.Guidance.TextCFG = 6
	params.Sample.FlowShift = 3

	video, err := sd.GenerateVideoWithInfo(ctx, params)
	if err != nil {
		log.Fatalf("generate video: %v", err)
	}
	if err := sd.SaveAVI(outPath, video.Frames, int(video.FPS), 90); err != nil {
		log.Fatalf("save AVI: %v", err)
	}
	fmt.Printf("wrote %s (%d frames, %dx%d @ %d fps)\n", outPath, len(video.Frames), params.Width, params.Height, video.FPS)
}
