// kandinsky-imagesr enhances or enlarges a PNG or JPEG with ImageSR.
//
// Run from the repository root after `malina model pull kandinsky-imagesr-2.0`:
//
//	make example-kandinsky-imagesr
package main

import (
	"context"
	"flag"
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
	bundle := flag.String("bundle", "kandinsky-imagesr-2.0", "installed ImageSR bundle (standard, -int8 or -flash)")
	scale := flag.Int("scale", 2, "1 keeps the original size; 2 and 4 enlarge it")
	creativity := flag.Int("creativity", 4, "detail changes from 0 (most faithful) to 8 (most creative)")
	flag.Parse()

	enhance := sd.UpscaleKandinskyImage
	switch *bundle {
	case "kandinsky-imagesr-2.0", "kandinsky-imagesr-2.0-int8":
		// Both 4B models use the standard workflow.
	case "kandinsky-imagesr-2.0-flash":
		enhance = sd.UpscaleKandinskyFlashImage
	default:
		log.Fatalf("unknown ImageSR bundle %q", *bundle)
	}
	if *scale != 1 && *scale != 2 && *scale != 4 {
		log.Fatal("scale must be 1, 2 or 4")
	}
	bundleDir := filepath.Join(download.DefaultModelsDir(), *bundle)
	manifest, err := download.LoadManifest(bundleDir)
	if err != nil {
		log.Fatalf("load model bundle: %v (run `malina model pull %s` first)", err, *bundle)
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
	params.Scale = int32(*scale)
	params.Creativity = creativity
	result, err := enhance(ctx, input, params)
	if err != nil {
		log.Fatalf("upscale image: %v", err)
	}
	if err := result.SavePNG(outPath); err != nil {
		log.Fatalf("save output: %v", err)
	}
	fmt.Printf("wrote %s (%dx%d, %dx, creativity %d)\n", outPath, result.Width, result.Height, params.Scale, *creativity)
}
