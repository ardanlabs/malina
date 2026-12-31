Copyright 2025-2026 Ardan Labs

hello@ardanlabs.com

# Malina

This project lets you use Go for hardware accelerated local image and video generation with [stable-diffusion.cpp](https://github.com/leejet/stable-diffusion.cpp) directly integrated into your applications. Malina maps the safe public `stable-diffusion.h` API plus pure-Go PNG/JPEG I/O and Motion-JPEG AVI muxing.

Malina is the image-generation sibling of [ardanlabs/bucky](https://github.com/ardanlabs/bucky) (which binds whisper.cpp) and [hybridgroup/yzma](https://github.com/hybridgroup/yzma) (which binds llama.cpp). The end goal is to give [Kronk](https://github.com/ardanlabs/kronk) a native, OpenAI-compatible `POST /v1/images/generations` endpoint without the CGo toolchain.

> Malina is the Russian word for "raspberry" — a small, dense, fast-growing
> fruit. Naming a stable-diffusion binding after a fast little thing that
> sprouts colorful pictures is just good taste.

To install malina, fetch the stable-diffusion.cpp shared libraries, and generate the bundled cat sample:

```shell
$ go install github.com/ardanlabs/malina@latest

$ malina install -u
$ malina model pull sd-1.5
$ go run ./examples/hello "a lovely cat"
```

## Project Status

[![Go Reference](https://pkg.go.dev/badge/github.com/ardanlabs/malina.svg)](https://pkg.go.dev/github.com/ardanlabs/malina)
[![go.mod Go version](https://img.shields.io/github/go-mod/go-version/ardanlabs/malina)](https://github.com/ardanlabs/malina)
[![stable-diffusion.cpp Release](https://img.shields.io/github/v/release/leejet/stable-diffusion.cpp?label=stable-diffusion.cpp)](https://github.com/leejet/stable-diffusion.cpp/releases)

[![Linux](https://github.com/ardanlabs/malina/actions/workflows/linux.yml/badge.svg)](https://github.com/ardanlabs/malina/actions/workflows/linux.yml)
[![Windows](https://github.com/ardanlabs/malina/actions/workflows/windows.yml/badge.svg)](https://github.com/ardanlabs/malina/actions/workflows/windows.yml)

Sometimes there are breaking changes to stable-diffusion.cpp that require an update to malina. Here are the known compatible versions:

| stable-diffusion.cpp | malina | Upstream Linux build environment              |
| -------------------- | ------ | --------------------------------------------- |
| master-1352-400a530  | 1.3.1  | CPU/CUDA 12/Vulkan/ROCm: Ubuntu 24.04 builds |
| master-1288-addada6  | 1.3.0  | CPU/Vulkan/ROCm: Ubuntu 24.04 builds         |
| master-1288-addada6  | 1.2.9  | CPU/Vulkan/ROCm: Ubuntu 24.04 builds         |

```shell
$ go install github.com/ardanlabs/malina@v1.3.1
$ malina install -u -lib ./lib
```

## Owner Information

```
Name:     Bill Kennedy
Company:  Ardan Labs
Title:    Managing Partner
Email:    bill@ardanlabs.com
BlueSky:  https://bsky.app/profile/goinggo.net
LinkedIn: www.linkedin.com/in/william-kennedy-5b318778/
Twitter:  https://x.com/goinggodotnet
```

## Install Malina

The fastest way to install on any supported platform is with Go:

```shell
$ go install github.com/ardanlabs/malina@latest

$ malina --help
```

Then fetch the compatible stable-diffusion.cpp libraries:

```shell
$ malina install
$ malina system
```

Malina verifies the downloaded libraries automatically. Use `malina install -u`
to refresh them after upgrading Malina.

When reusing a `-lib` directory, `malina install` checks any `-p` or `-os`
you specify against the installed backend. Use `-u` to switch, for example
`malina install -lib ./lib -u -p cpu`. Malina removes obsolete libraries
from the previous backend and stops if one has been modified. Pass `-p`
when upgrading to a new version to keep a non-default backend.

Then pull a model bundle from the catalog:

```shell
$ malina model list
$ malina model pull sd-1.5
$ malina model info -m ~/.kronk/malina-models/sd-1.5/v1-5-pruned-emaonly.safetensors
```

## Issues/Features

Here is the existing [Issues/Features](https://github.com/ardanlabs/malina/issues) for the project and the things being worked on or things that would be nice to have.

If you are interested in helping in any way, please send an email to [Bill Kennedy](mailto:bill@ardanlabs.com).

## Architecture

Malina calls stable-diffusion.cpp through [purego](https://github.com/ebitengine/purego)
and [JupiterRider/ffi](https://github.com/JupiterRider/ffi), without CGo.
Native options copy strings and arrays and retain input tensors. Malina copies
result pixels, audio, and generation metadata into Go-owned values before
releasing the native result with its matching library allocator.
The Go API supports image and video generation, image editing, ControlNet,
upscaling, and explicit DGL workflows for face refinement and AnimateDiff.
After loading the library, `sd.ReadMediaMetadata(encoded, includeRaw)` returns
JSON describing an image or video, including any embedded DGL source, without
loading a model or executing the source. Treat embedded programs as untrusted.
Older libraries without this reader return `sd.ErrUnsupportedAPI` wrapped in an error.
See the [API reference](https://pkg.go.dev/github.com/ardanlabs/malina/pkg/sd)
for integration details.

## Models

Start with a curated bundle: Malina downloads the files needed for each
workflow and keeps them together. Download sizes below are approximate and
do not represent runtime memory requirements.

| Bundle                           | Use                                                                        | Download |
| -------------------------------- | -------------------------------------------------------------------------- | -------: |
| `sd-1.5`                         | General-purpose image generation; a good starting point                    |   4.3 GB |
| `sdxl-base-1.0`                  | Higher-quality image generation with Stable Diffusion XL                   |   6.9 GB |
| `controlnet-union-sdxl`          | SDXL base with multi-task ControlNet Union; set `ImgGenParams.ControlType` |   9.5 GB |
| `z-image-turbo`                  | Fast text-to-image generation                                              |   6.7 GB |
| `mage-flow-turbo`                | Four-step text-to-image with Mage-Flow INT8 and Qwen3-VL 4B                |   7.0 GB |
| `mage-flow-edit-turbo`           | Four-step editing with one or more reference images                        |   7.8 GB |
| `minit2i-b-16`                   | Text-to-image with MiniT2I B/16 and FLAN-T5 Large                          |   4.2 GB |
| `moss-image-sft`                 | Text-to-image generation with MOSS-Image                                   |   9.4 GB |
| `moss-image-edit-hq`             | Instruction-based MOSS SFT image editing with armV5 LoRA and vision        |  10.8 GB |
| `llada-image-turbo`              | Text-to-image generation and image editing                                 |  20.2 GB |
| `nucleus-image`                  | Sparse MoE text-to-image; Q5_1 diffusion and Qwen3-VL encoder; Apache-2.0  |  18.0 GB |
| `flux2-klein-4b`                 | Four-step FLUX generation and reference-image editing; Apache-2.0          |   5.3 GB |
| `flux2-klein-base-4b`            | Undistilled FLUX generation and reference-image editing; Apache-2.0        |   5.3 GB |
| `controlnet-canny-sd1.5`         | Guide image generation with Canny edges                                    |   2.3 GB |
| `z-image-turbo-controlnet-union` | Guide Z-Image generation with supplied control maps                        |  13.4 GB |
| `realesrgan-x4-anime`            | Enlarge anime-style images 4×                                              |    18 MB |
| `kandinsky-imagesr-2.0`          | ImageSR 4B for 1× enhancement and 2×/4× upscaling; MIT                     |   8.1 GB |
| `kandinsky-imagesr-2.0-int8`     | ImageSR 4B INT8 for 1× enhancement and 2×/4× upscaling; MIT                |  4.17 GB |
| `kandinsky-imagesr-2.0-flash`    | ImageSR Flash 2B INT8 for 1× enhancement and 2×/4× upscaling; MIT          |  2.25 GB |
| `adetailer-face-yolov8n`         | Detect and refine faces                                                    |   1.6 GB |
| `animatediff-sd1.5`              | Generate video with AnimateDiff                                            |   2.4 GB |
| `wan2.1-t2v-1.3b`                | Text-to-video with Wan2.1 1.3B and a quantized UMT5 encoder; Apache-2.0    |  6.75 GB |
| `wan2.2-s2v-14b`                 | Audio-conditioned video generation                                         |  18.4 GB |
| `fastwan2.2-ti2v-5b`             | Three-step text/image-to-video with Wan2.2 TI2V; Apache-2.0                |  15.1 GB |

List the catalog and download a bundle:

```shell
$ malina model list
$ malina model pull sd-1.5
```

Make download commands:

| Command                               | Bundles                                                                                                                                       |
| ------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `make download-model-mage-flow-turbo` | One bundle by name. Replace `mage-flow-turbo` with any catalog name.                                                                          |
| `make download-models`                | All 9 test fixtures: SD 1.5, SDXL, ControlNet Canny, SDXL ControlNet Union, Real-ESRGAN, ADetailer, AnimateDiff, MOSS HQ editing, and ImageSR |
| `make download-models-all`            | All 24 catalog bundles, including the test fixtures; a large download                                                                         |

After `make download-models`, `make test` and `make test-race` configure all
nine fixtures automatically. `make pull-test-assets` installs the native
libraries as well as these test bundles. The bulk targets reuse existing
complete downloads.

For release validation on a Mac with enough memory and disk, run:

```sh
make download-models-all
make test-all MALINA_LIB="$PWD/lib"
make bench-all MALINA_LIB="$PWD/lib" BENCHTIME=1x
```

`test-all` runs the nine core fixtures plus real image and video generation
for the other fifteen bundles. Missing fixtures fail the run. `bench-all` adds
those fifteen workloads to the three historical `make bench` measurements.

GitHub Actions keeps the primary checks model-free. Linux runs separate CPU
jobs for ControlNet Canny, Real-ESRGAN, ADetailer, and AnimateDiff. Windows
runs only Real-ESRGAN and ControlNet Canny on CPU.

Malina stores bundles under `~/.kronk/malina-models/<bundle>/`. To use another
directory, pass the same `MODELS_DIR` to the Make download and test targets.
All catalog bundles are ungated. Check `malina model info <name>` for each
bundle's license before use.

On macOS, upgrade the library with `malina install -u`. Metal runs
[batched CFG](https://github.com/leejet/stable-diffusion.cpp/issues/2149) and
both [Wan S2V encoders](https://github.com/leejet/stable-diffusion.cpp/issues/2629)
by default. To reproduce the old settings, set `ContextParams.BatchedCFG = false`
and, for Wan S2V, `ContextParams.Backend = "te=cpu"`. The `te` assignment
controls both T5 and Wav2Vec2. Older builds can crash without the CPU override.

To check model loading before serving requests, call `sd.PreloadModels(ctx)`
after `sd.NewContext` or `sd.SetContextModelOptions`. It fills the component
cache without sampling. Use an idle context with `run_once` off. `EagerLoad`
and the RAM and VRAM budgets still control weight placement.

To estimate memory before generating an image or video, set
`p.Options = sd.Options{"dry_run": true}` before `sd.NewContext(p)` and run
the request with its actual dimensions and inputs. Use `sd.SetLogCallback`
to read the native memory estimates. For upscaling, use
`sd.NewUpscalerContextWithOptions(sd.Options{"model_path": path, "dry_run": true})`.
A successful dry run returns no media and no error: `GenerateImage` returns
the zero image, batches and videos have no images or frames, and `RunDGL`
returns no tensors. Create a normal context to render the output.

`ContextParams.Options` also accepts `"segmented_compute"` with `"auto"`
(the default), `"on"` or `"off"`. It overrides `DisableSegmentedCompute`,
which remains supported. For img2img, set `ImgGenParams.ExtraSampleArgs` to
`"strength_as_noise_level=true,force_first_sigma=true"` to start at the
target noise level instead of selecting a fraction of the sampling steps.

Set `ContextParams.AttnType` to `sd.AttnAuto`, `sd.AttnFlash` or `sd.AttnOff`
to select attention for generation. Diffusion also supports `sd.AttnSage`,
`sd.AttnSage1`, `sd.AttnSage2`, `sd.AttnSage2PlusPlus`, `sd.AttnSage3`,
`sd.AttnInt8`, `sd.AttnSol` and `sd.AttnSpark` on compatible hardware.
For per-module selection, use `p.AttnType = "auto,diffusion=sage2,vae=off"`.
Leaving `AttnType` empty preserves the legacy Flash and Sage settings.
An explicit mode takes precedence over those settings, and
`Options["attn_type"]` overrides the typed field.

For both Klein bundles, set `DiffusionModelPath`, `LLMPath` and `VAEPath`
from the manifest. Use four Euler steps and CFG 1 for `flux2-klein-4b`,
or 20 Euler steps and CFG 4 for the undistilled `flux2-klein-base-4b`.
For editing, pass references through `sd.ImgGenParams.RefImages` rather than
`InitImage`. If you installed the old gated Klein bundle, run `malina model
pull flux2-klein-4b` again to get `flux2-vae.safetensors` and a new manifest.
Each bundle stores its own copy of the encoder and VAE.

For `mage-flow-turbo` and `mage-flow-edit-turbo`, set `DiffusionModelPath`,
`LLMPath`, and `VAEPath` from the manifest. Start with four Euler steps, CFG 1,
and dimensions divisible by 16. For editing, also set `LLMVisionPath` and
pass one or more images in `ImgGenParams.RefImages`. The two bundles store
separate copies of the same Qwen3-VL encoder and Mage VAE.

For `minit2i-b-16`, set `DiffusionModelPath` and point `T5XXLPath` at the
FLAN-T5 Large encoder. Leave `VAEPath` empty. Upstream recommends 512×512,
100 Euler steps and CFG 6. The small download does not imply fast generation.

`kandinsky-imagesr-2.0` and `kandinsky-imagesr-2.0-int8` both use the standard
`sd.UpscaleKandinskyImage` workflow. The INT8 bundle uses a quantized 4B
transformer with the same FLUX VAE. See the [ImageSR example](examples/kandinsky-imagesr/main.go).
This is a diffusion upscaler, not a Real-ESRGAN-style model for
`NewUpscalerContext` or `GenerateImage`.

For the smaller `kandinsky-imagesr-2.0-flash` bundle, pass its `diffusion`
and `vae` paths to `sd.UpscaleKandinskyFlashImage` using the same parameters
as the ImageSR example. Flash uses one shared latent and restores colors
from the input. Both workflows support 1× enhancement and creativity levels 0–8.

For `wan2.1-t2v-1.3b`, set `DiffusionModelPath`, `T5XXLPath` and `VAEPath`
from its manifest. In `VideoGenParams`, set `Sample.Method = sd.SampleEuler`,
`Sample.Steps = 20`, `Sample.Guidance.TextCFG = 6` and `Sample.FlowShift = 3`.
Use the bundled Wan2.1 VAE and leave `Sample.CustomSigmas` empty.

`nucleus-image` and `fastwan2.2-ti2v-5b` pin complete Apache-2.0 component sets
to immutable upstream revisions and use existing diffusion/encoder/VAE roles.
They are opt-in outside `make download-models-all`. Nucleus uses `DiffusionModelPath`,
`LLMPath`, and `VAEPath`; upstream demonstrates 24 Euler steps and CFG 4.5.
FastWan uses `DiffusionModelPath`, `T5XXLPath`, and `VAEPath`. In `VideoGenParams`,
set `Sample.Method = SampleLCM`, `Sample.Steps = 3`,
`Sample.Guidance.TextCFG = 1`, and `Sample.CustomSigmas = []float32{1, .757, .522, 0}`.
Use Wan2.2's flow prediction and VAE, not the Wan2.1 VAE. Ideogram 4.6 dev was
reviewed but not curated because its official weights require Hugging Face
access-term acceptance and custom licensing. No gated model was used for
tests or benchmarks.

Comfy Tatami stays a custom DGL workflow. Its five material maps require
five LoRAs, three VAEs and matching conditioning tensors that the catalog's
single-file roles cannot represent.

The Krea2 reference and identity templates require specific LoRAs and
Qwen3-VL conditioning. Pika H3 Flex pairs each adapter with a matching
MiniMax-H3 transformer and separate audio and video VAEs. Malina has no
embedded workflows for those templates or bundle role for the audio VAE.

Earlier upstream candidates were reviewed but not curated: MiniMax-H3
ClipProj variants are experimental, encoder-specific adapters rather than a
self-contained bundle; pi-H3 audio/video generation needs custom DGL weight
overrides and a separate audio VAE with no existing bundle role. Both require
large matching MiniMax-H3 component sets. They remain custom upstream workflows,
not newly advertised Malina generation bundles.

TAEF2 and Tiny Klein 3 are optional autoencoders for FLUX.2-compatible
latents, not standalone generation models. Use `ContextParams.TAESDPath`
with your own weights. The existing Klein bundles retain the full VAE;
the [Tiny Klein 3 model card](https://huggingface.co/Patil/tiny-flux-klien-3-vae)
lists its license as `other`.

You can also supply your own `.safetensors` or `.gguf` models and their
required components through the Go API. Supported families include Stable
Diffusion, SDXL, SD3, and FLUX, among others supported by the compatible
stable-diffusion.cpp library. See the [upstream model guides](https://github.com/leejet/stable-diffusion.cpp/tree/master/docs)
for requirements beyond the curated catalog.

## Support

Malina installs prebuilt libraries from [stable-diffusion.cpp](https://github.com/leejet/stable-diffusion.cpp/releases)
for these platforms:

| OS      | CPU   | Backends                |
| ------- | ----- | ----------------------- |
| macOS   | arm64 | Metal                   |
| Windows | amd64 | CPU, CUDA, Vulkan, ROCm |
| Linux   | amd64 | CPU, CUDA, Vulkan, ROCm |

Linux defaults to CPU. For NVIDIA GPUs, run `malina install -u -p cuda -lib ./lib`
and `malina system -lib ./lib`. The Linux CUDA 12 archive includes the runtime
and cuBLAS. On Windows the installer fetches those DLLs from a second archive
in the same release. Both require a compatible NVIDIA driver. Vulkan requires
the system Vulkan loader, and ROCm requires hipBLAS and hipBLASLt on the host.

**Ubuntu 26.04 is the minimum supported Ubuntu release starting with Malina 1.3.0.**
Upstream builds the libraries on Ubuntu 24.04, but that release's glibc
can crash when Go calls Malina's private GGML instance from another OS thread.

Use the compatible library listed in the grid above. The installer selects
the default for your Malina installation; you do not need to choose an
upstream archive manually.

## API Examples

There are examples in the [examples/](./examples) directory. They load
verified libraries and models from Malina's default locations under
`~/.kronk`. All examples run without arguments. Edit the local variables
in each example's `main` function to change paths, prompts or other settings;
sampling parameters are assigned directly in the code. Install the libraries
and the required bundle before running:

```shell
$ malina install -u
$ malina model pull sd-1.5
```

[SYSTEM](examples/system/main.go) — the smallest possible malina program: load libstable-diffusion and print the library version, system info, and GGML backend device count. No model required.

```shell
$ make example-system
```

[HELLO](examples/hello/main.go) — load a stable-diffusion model, generate one image from a text prompt, and save it as `hello.png`.

```shell
$ make example-hello
```

[KLEIN](examples/klein/main.go) generates a 512×512 sailboat image in four
Euler steps, then asks Klein to change the sail to yellow. The second call
passes the first image in `RefImages` and reuses the same context. Compare
`klein.png` with `klein-edit.png`.

```shell
$ make download-model-flux2-klein-4b
$ make example-klein
```

[CONCURRENT](examples/concurrent/main.go) — compare serial generation with concurrent generation on independent native contexts. Contexts cannot be shared concurrently, and each independent context loads another copy of the model weights.

The example sets `AttnType` to `sd.AttnAuto` and calls `sd.PreloadModels`
on each idle context before warming up the sampler. Change `attention` to
`sd.AttnOff` to compare the same workload without optimized attention.

```shell
$ make example-concurrent
```

[IMG2IMG](examples/img2img/main.go) — image-to-image: load a source PNG or JPEG, hand it to stable-diffusion as the starting latent, and let the prompt repaint it. By default it repaints the included `samples/frames/image1.jpg` in oil-painting style.

```shell
$ make example-img2img     # writes img2img.png
```

[CONTROLNET](examples/controlnet/main.go) — derive Canny edges from an input image and use them to constrain the generated image's composition.

```shell
$ malina model pull controlnet-canny-sd1.5
$ make example-controlnet
```

[MOSS IMAGE EDIT HQ](examples/moss-image-edit/main.go) — edit a reference PNG/JPEG
with an instruction. The bundle includes all six pinned files (Apache-2.0,
ungated); no external DGL file or LoRA prompt tag is needed.

```shell
$ malina model pull moss-image-edit-hq
$ make example-moss-image-edit
```

The Go API is `sd.EditMOSSImage(ctx, image, params)`, starting with
`sd.MOSSImageEditParamsInit()`. Defaults are 512×512, 20 Euler steps, CFG 3,
LoRA weight 1, and a random seed. Supply the six component paths from the bundle
manifest, including `download.RoleLora` and `download.RoleLLMVision`. Output
dimensions must be positive multiples of 16. The reference latent is resized
to a maximum 1024-pixel long edge and aligned to multiples of 16; input pixels
are not changed. This wrapper accepts one reference and retains replayable
source in `GenerationInfo`. It supports the same context-local progress and
cooperative cancellation as the other bundled workflows. Download size is not runtime RAM.

This bundle is included in `make download-models` and its test is configured
by both Make test targets. To run its model-backed regression test directly:

```shell
$ MALINA_LIB="$PWD/lib" MALINA_MOSS_EDIT_TEST_DIR="$HOME/.kronk/malina-models/moss-image-edit-hq" go test -count=1 -tags=malina_model_tests ./pkg/sd -run '^TestEditMOSSImage$'
```

[UPSCALE](examples/upscale/main.go) — enlarge an image 4× with the compact Real-ESRGAN anime model.

```shell
$ malina model pull realesrgan-x4-anime
$ make example-upscale
```

[KANDINSKY IMAGESR](examples/kandinsky-imagesr/main.go) — enhance a PNG/JPEG
at its original size or enlarge it 2× or 4×. The workflow is embedded; no DGL editing
or external script is required.

```shell
$ malina model pull kandinsky-imagesr-2.0
$ make example-kandinsky-imagesr
```

The default example uses the included 512×512 sample, 2× scaling and creativity
level 4. To try the smaller bundles, pull each one and select it by name:

```shell
$ malina model pull kandinsky-imagesr-2.0-int8
$ go run ./examples/kandinsky-imagesr -bundle kandinsky-imagesr-2.0-int8 -scale 1 -creativity 0
$ malina model pull kandinsky-imagesr-2.0-flash
$ go run ./examples/kandinsky-imagesr -bundle kandinsky-imagesr-2.0-flash -scale 2 -creativity 6
```

Edit `inPath` and `outPath` in `main` to change the input and output files.
To use the repository-local verified native install, set
`libDir := "./lib"` in the example instead of `download.DefaultLibrariesDir()`.

In Go, start with `sd.KandinskyImageSRParamsInit()` (2×), set
`DiffusionModelPath` and `VAEPath` from the bundle manifest's `diffusion` and
`vae` roles, and call `sd.UpscaleKandinskyImage(ctx, image, params)`. Set
`params.Scale = 1` for same-size enhancement or `params.Scale = 4` for 4×.
Leave `Creativity` nil for level 4. Use `params.Creativity = new(0)` for the
most faithful result or `new(8)` for the most creative. The context supplies
execution settings and caches. Inputs are unchanged, and the result owns
its RGB pixels and replayable `GenerationInfo`.

The workflow uses overlapping 1024×1024 output tiles, one calibrated Euler
step per tile, and edge padding cropped to the exact requested dimensions.
Input sizes need not be square or divisible by a tile size. It supports the
same context-local progress/cancellation as the other embedded workflows.
The full-resolution float accumulator still must fit the native 1 GiB
per-tensor limit; download size is not runtime RAM. The 8.1 GB bundle is
included in `make download-models` and configured by both Make test targets.

After pulling the bundle, run the real-model regression tests explicitly:

```shell
$ MALINA_LIB="$PWD/lib" MALINA_IMAGESR_TEST_DIR="$HOME/.kronk/malina-models/kandinsky-imagesr-2.0" go test -count=1 -tags=malina_model_tests ./pkg/sd -run '^TestUpscaleKandinskyImage$'
```

[ADETAILER](examples/adetailer/main.go) — detect faces with YOLOv8n and refine each detected region with an explicit DGL inpainting program.

```shell
$ malina model pull adetailer-face-yolov8n
$ make example-adetailer
```

[ANIMATEDIFF](examples/animatediff/main.go) — run an explicit DGL program with an AnimateDiff motion module and save its temporally conditioned frames as an AVI.

```shell
$ malina model pull animatediff-sd1.5
$ make example-animatediff
```

[WAN](examples/wan/main.go) generates a short video from a text prompt with
Wan2.1 T2V 1.3B. It saves 33 frames at 432×256 to `wan.avi` using the frame
rate returned by `sd.GenerateVideoWithInfo`. For a longer clip, increase
`VideoFrames` in increments of four.

```shell
$ make download-model-wan2.1-t2v-1.3b
$ make example-wan
```

[SD-ENCODE](examples/sd-encode/main.go) — mux a directory of PNG / JPEG frames into a Motion-JPEG AVI. No model is loaded; this is the pure-Go encoder built on top of `pkg/sd`'s `SaveAVI` helper.

```shell
$ make example-sd-encode
```

## Sample API Program — Hello Example

```go
// hello is the smallest possible malina example: load a stable-diffusion
// model, generate one image from a text prompt, and save it as PNG.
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
	prompt := "a lovely cat"
	outPath := "hello.png"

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

	fmt.Println("generating image for prompt:", prompt)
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
```

This example produces the following output:

```shell
$ make example-hello
go run ./examples/hello
loading model from /Users/bill/.kronk/malina-models/sd-1.5/v1-5-pruned-emaonly.safetensors ...
generating image for prompt: a lovely cat
wrote hello.png (512x512, 3 channels) in 6.842s
```

## License

Apache-2.0 — see [LICENSE](./LICENSE).
