// moss-image-edit edits a reference image using Malina's embedded MOSS HQ workflow.
//
// Run from the repository root after `malina model pull moss-image-edit-hq`:
//
//	make example-moss-image-edit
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
	outPath := "moss-image-edit.png"
	prompt := "Change the person's hair to bright blue, keeping everything else the same."
	libDir := download.DefaultLibrariesDir()
	width := int32(512) // Output dimensions must be multiples of 16.
	height := int32(512)
	steps := int32(20)
	seed := int64(-1) // Negative selects a random seed.

	bundleDir := filepath.Join(download.DefaultModelsDir(), "moss-image-edit-hq")
	manifest, err := download.LoadManifest(bundleDir)
	if err != nil {
		log.Fatalf("load model bundle: %v (run `malina model pull moss-image-edit-hq` first)", err)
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
		log.Fatalf("load reference image: %v", err)
	}
	ctx, err := sd.NewContext(sd.ContextParamsInit())
	if err != nil {
		log.Fatalf("create editing context: %v", err)
	}
	defer sd.FreeContext(ctx)

	// EditMOSSImage fills and executes Malina's embedded DGL template.
	// No external .dgl file or LoRA prompt tag is required.
	params := sd.MOSSImageEditParamsInit()
	params.DiffusionModelPath = manifest.Files[string(download.RoleDiffusion)]
	params.LLMPath = manifest.Files[string(download.RoleLLM)]
	params.LLMVisionPath = manifest.Files[string(download.RoleLLMVision)]
	params.TokenizerPath = manifest.Files[string(download.RoleTokenizer)]
	params.VAEPath = manifest.Files[string(download.RoleVAE)]
	params.LoraPath = manifest.Files[string(download.RoleLora)]
	params.Prompt = prompt
	params.Width, params.Height = width, height
	params.Steps, params.Seed = steps, seed
	result, err := sd.EditMOSSImage(ctx, input, params)
	if err != nil {
		log.Fatalf("edit image: %v", err)
	}
	if err := result.SavePNG(outPath); err != nil {
		log.Fatalf("save output: %v", err)
	}
	fmt.Printf("wrote %s (%dx%d)\n", outPath, result.Width, result.Height)
}
