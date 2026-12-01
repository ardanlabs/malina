// img2img demonstrates image-to-image generation: load a stable-diffusion
// model, encode a source image (PNG or JPEG) as the starting latent,
// then denoise it using the supplied text prompt and save the result as
// PNG.
//
// Run it from the repo root with:
//
//	make download-stable-diffusion.cpp   # one-time: install the default libraries
//	go run . model pull -y sd-1.5        # one-time: install the default SD 1.5 model
//	make example-img2img               # uses samples/frames/image1.jpg + a default prompt
//
// Edit the variables at the start of main to change the image, prompt or strength.
//
// Strength controls how much of the source survives: lower values
// (0.2-0.4) keep the composition mostly intact, higher values (0.7-0.9)
// let the prompt take over.
package main

import (
	"context"
	"fmt"
	"log"
	"path/filepath"
	"time"

	"github.com/ardanlabs/malina/pkg/download"
	"github.com/ardanlabs/malina/pkg/sd"
)

func main() {
	// Edit these values to customize the example.
	var (
		inPath   = "samples/frames/image1.jpg"
		outPath  = "img2img.png"
		prompt   = "produce an oil painting of the fields you see in the provided image."
		strength = float32(0.6) // Lower values preserve more of the source.
		steps    = int32(20)
		seed     = int64(-1) // Negative selects a random seed.
	)

	libPath := download.DefaultLibrariesDir()
	bundleDir := filepath.Join(download.DefaultModelsDir(), "sd-1.5")
	manifest, err := download.LoadManifest(bundleDir)
	if err != nil {
		log.Fatalf("load model bundle from %s: %v (did you run `malina model pull sd-1.5`?)", bundleDir, err)
	}
	modelPath := manifest.Files[string(download.RoleModel)]

	if err := download.VerifyDefaultInstall(context.Background(), libPath); err != nil {
		log.Fatalf("verify default libraries: %v (did you run `malina install -u`?)", err)
	}

	if err := sd.Load(libPath); err != nil {
		log.Fatalf("sd.Load: %v", err)
	}

	if err := sd.Init(libPath); err != nil {
		log.Fatalf("sd.Init: %v", err)
	}

	fmt.Println("loading source image from", inPath, "...")

	src, err := sd.LoadImage(inPath)
	if err != nil {
		log.Fatalf("sd.LoadImage: %v", err)
	}
	fmt.Printf("source image: %dx%d (%d channels)\n", src.Width, src.Height, src.Channel)

	cparams := sd.ContextParamsInit()
	cparams.ModelPath = modelPath

	fmt.Println("loading model from", modelPath, "...")
	ctx, err := sd.NewContext(cparams)
	if err != nil {
		log.Fatalf("sd.NewContext: %v", err)
	}
	defer sd.FreeContext(ctx)

	params := sd.ImgGenParamsInit()
	params.Prompt = prompt
	params.Width = int32(src.Width)
	params.Height = int32(src.Height)
	params.Steps = steps
	params.Strength = strength
	params.Seed = seed
	params.InitImage = src

	fmt.Printf("generating from prompt %q (strength=%.2f, steps=%d) ...\n", prompt, strength, steps)
	start := time.Now()

	img, err := sd.GenerateImage(ctx, params)
	if err != nil {
		log.Fatalf("sd.GenerateImage: %v", err)
	}

	elapsed := time.Since(start)

	if err := img.SavePNG(outPath); err != nil {
		log.Fatalf("SavePNG: %v", err)
	}

	fmt.Printf("wrote %s (%dx%d, %d channels) in %s\n", outPath, img.Width, img.Height, img.Channel, elapsed.Round(time.Millisecond))
}
