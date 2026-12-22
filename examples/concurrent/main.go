// concurrent measures image generation on independent stable-diffusion
// contexts. It intentionally does not call GenerateImage concurrently on one
// context because the native context contains mutable, unsynchronized state.
//
// Run it from the repo root with:
//
//	make download-stable-diffusion.cpp
//	go run . model pull -y sd-1.5
//	make example-concurrent
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ardanlabs/malina/pkg/download"
	"github.com/ardanlabs/malina/pkg/sd"
)

type generation struct {
	image   sd.SDImage
	elapsed time.Duration
	err     error
}

func main() {
	// Edit these values to customize the example.
	workers := 2             // Each worker loads an independent native context and model.
	attention := sd.AttnAuto // Try sd.AttnOff to disable optimized attention.
	steps := int32(10)
	size := int32(512)
	prompt := "two red sailboats crossing a calm mountain lake at sunrise"
	output := "concurrent-output"

	if workers < 2 {
		log.Fatal("workers must be at least 2 to test concurrency")
	}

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

	sd.SetProgressCallback(func(int, int, float32) {})
	if err := sd.Init(libPath); err != nil {
		log.Fatalf("sd.Init: %v", err)
	}

	fmt.Printf("loading %d independent contexts (model memory scales with this count)\n", workers)
	contexts := make([]sd.Context, workers)
	for i := range contexts {
		params := sd.ContextParamsInit()
		params.ModelPath = modelPath
		params.AttnType = attention

		started := time.Now()
		ctx, err := sd.NewContext(params)
		if err != nil {
			log.Fatalf("sd.NewContext %d: %v", i, err)
		}
		contexts[i] = ctx
		defer sd.FreeContext(ctx)
		if err := sd.PreloadModels(ctx); err != nil {
			log.Fatalf("preload context %d: %v", i, err)
		}
		fmt.Printf("context %d loaded in %s\n", i, time.Since(started).Round(time.Millisecond))
	}

	// Preloading fills the model cache. Warm up sampling separately before timing.
	warmParams := sd.ImgGenParamsInit()
	warmParams.Prompt = prompt
	warmParams.Width = 64
	warmParams.Height = 64
	warmParams.Steps = 1

	for i, ctx := range contexts {
		fmt.Printf("warming context %d\n", i)
		if _, err := sd.GenerateImage(ctx, warmParams); err != nil {
			log.Fatalf("warm context %d: %v", i, err)
		}
	}

	params := sd.ImgGenParamsInit()
	params.Prompt = prompt
	params.Width = size
	params.Height = size
	params.Steps = steps
	params.Seed = 42

	serial, serialWall := runBatch(contexts, params, false)

	parallel, parallelWall := runBatch(contexts, params, true)
	if err := os.MkdirAll(output, 0o755); err != nil {
		log.Fatalf("create output directory: %v", err)
	}

	writeResults(output, "serial", serial)
	writeResults(output, "parallel", parallel)

	fmt.Printf("\nserial wall time:   %s\n", serialWall.Round(time.Millisecond))

	printDurations(serial)

	fmt.Printf("parallel wall time: %s\n", parallelWall.Round(time.Millisecond))

	printDurations(parallel)

	fmt.Printf("wall-time speedup:  %.2fx\n", serialWall.Seconds()/parallelWall.Seconds())
	fmt.Println("Both independent-context calls were in flight together and completed successfully.")
	fmt.Println("A speedup above 1x indicates the backend executed useful work concurrently; a lower speedup may indicate GPU saturation or internal serialization.")
}

func runBatch(contexts []sd.Context, params sd.ImgGenParams, parallel bool) ([]generation, time.Duration) {
	results := make([]generation, len(contexts))
	started := time.Now()
	if !parallel {
		for i, ctx := range contexts {
			results[i] = generate(ctx, params, i)
		}
		return results, time.Since(started)
	}

	start := make(chan struct{})
	var ready sync.WaitGroup
	var done sync.WaitGroup
	ready.Add(len(contexts))
	done.Add(len(contexts))
	for i, ctx := range contexts {
		go func() {
			defer done.Done()
			ready.Done()
			<-start
			results[i] = generate(ctx, params, i)
		}()
	}
	ready.Wait()
	started = time.Now()
	close(start)
	done.Wait()

	return results, time.Since(started)
}

func generate(ctx sd.Context, params sd.ImgGenParams, worker int) generation {
	params.Seed += int64(worker)
	started := time.Now()
	image, err := sd.GenerateImage(ctx, params)

	return generation{
		image:   image,
		elapsed: time.Since(started),
		err:     err,
	}
}

func writeResults(output string, batch string, results []generation) {
	for i, result := range results {
		if result.err != nil {
			log.Fatalf("%s generation %d: %v", batch, i, result.err)
		}
		path := filepath.Join(output, fmt.Sprintf("%s-%02d.png", batch, i))
		if err := result.image.SavePNG(path); err != nil {
			log.Fatalf("save %s: %v", path, err)
		}
	}
}

func printDurations(results []generation) {
	for i, result := range results {
		fmt.Printf("  context %d: %s\n", i, result.elapsed.Round(time.Millisecond))
	}
}
