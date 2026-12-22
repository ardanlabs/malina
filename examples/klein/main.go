// klein generates an image, then edits it using the same FLUX.2 Klein context.
//
// Run from the repository root after `malina model pull flux2-klein-4b`:
//
//	make example-klein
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
	prompt := "A photograph of a red sailboat on a calm mountain lake, snow-capped peaks, clear blue sky, bright daylight."
	edit := "Change the red sail to bright yellow. Keep the boat, mountains and lake in the same positions."

	bundleDir := filepath.Join(download.DefaultModelsDir(), "flux2-klein-4b")
	manifest, err := download.LoadManifest(bundleDir)
	if err != nil {
		log.Fatalf("load model bundle: %v (run `malina model pull flux2-klein-4b` first)", err)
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
	cparams.LLMPath = manifest.Files[string(download.RoleLLM)]
	cparams.VAEPath = manifest.Files[string(download.RoleVAE)]
	ctx, err := sd.NewContext(cparams)
	if err != nil {
		log.Fatalf("create Klein context: %v", err)
	}
	defer sd.FreeContext(ctx)

	// The distilled model uses four steps and CFG 1, unlike Klein Base.
	params := sd.ImgGenParamsInit()
	params.Prompt = prompt
	params.Width, params.Height = 512, 512
	params.Sampler = sd.SampleEuler
	params.Steps, params.CFGScale = 4, 1
	params.Seed = 73

	img, err := sd.GenerateImage(ctx, params)
	if err != nil {
		log.Fatalf("generate image: %v", err)
	}
	if err := img.SavePNG("klein.png"); err != nil {
		log.Fatalf("save original: %v", err)
	}
	fmt.Println("wrote klein.png")

	// Klein takes the original as a reference, not an img2img starting latent.
	params.Prompt = edit
	params.RefImages = []sd.SDImage{img}
	edited, err := sd.GenerateImage(ctx, params)
	if err != nil {
		log.Fatalf("edit image: %v", err)
	}
	if err := edited.SavePNG("klein-edit.png"); err != nil {
		log.Fatalf("save edit: %v", err)
	}
	fmt.Println("wrote klein-edit.png")
}
