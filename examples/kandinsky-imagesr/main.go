// kandinsky-imagesr enlarges a PNG or JPEG using the embedded ImageSR workflow.
//
// Run from the repository root after `malina model pull kandinsky-imagesr-2.0`:
//
//	make example-kandinsky-imagesr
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
	// Edit these values to customize the example.
	inPath := "samples/adetailer-face.png"
	outPath := "kandinsky-imagesr.png"
	libDir := download.DefaultLibrariesDir()
	scale := int32(2) // Supported upscale factors: 2 or 4.
	if scale != 2 && scale != 4 {
		log.Fatal("scale must be 2 or 4")
	}
	bundleDir := filepath.Join(download.DefaultModelsDir(), "kandinsky-imagesr-2.0")
	manifest, err := download.LoadManifest(bundleDir)
	if err != nil {
		log.Fatalf("load model bundle: %v (run `malina model pull kandinsky-imagesr-2.0` first)", err)
	}
	if err := download.VerifyDefaultInstall(context.Background(), libDir); err != nil {
		log.Fatalf("verify native libraries: %v", err)
	}
	if err := sd.Load(libDir); err != nil {
		log.Fatalf("sd.Load: %v", err)
	}
	if err := sd.Init(libDir); err != nil {
		log.Fatalf("sd.Init: %v", err)
	}
	input, err := sd.LoadImage(inPath)
	if err != nil {
		log.Fatalf("load input image: %v", err)
	}
	ctx, err := sd.NewContext(sd.ContextParamsInit())
	if err != nil {
		log.Fatalf("create ImageSR context: %v", err)
	}
	defer sd.FreeContext(ctx)
	params := sd.KandinskyImageSRParamsInit()
	params.DiffusionModelPath = manifest.Files[string(download.RoleDiffusion)]
	params.VAEPath = manifest.Files[string(download.RoleVAE)]
	params.Scale = scale
	result, err := sd.UpscaleKandinskyImage(ctx, input, params)
	if err != nil {
		log.Fatalf("upscale image: %v", err)
	}
	if err := result.SavePNG(outPath); err != nil {
		log.Fatalf("save output: %v", err)
	}
	fmt.Printf("wrote %s (%dx%d, %dx upscale)\n", outPath, result.Width, result.Height, params.Scale)
}
