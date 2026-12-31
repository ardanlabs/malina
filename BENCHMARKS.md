# Benchmarks

## Malina 1.3.1 results (December 31, 2026)

`pkg/sd` ran on an Apple M5 Max with 128 GiB RAM, macOS 27.3.1
(darwin/arm64), Go 1.27.5 and Metal. The tests and benchmarks used
automatic operator selection, native batched CFG and Metal text and audio
encoding. All 24 bundles passed the uncached tests and all 18 benchmarks
completed without skips. [Compare both previous runs](#malina-130--131-comparison).

| Artifact | SHA-256 |
| --- | --- |
| `master-1352-400a530` manifest | `ee24b751bcbb668b8b58050801a632a29bed23a40e8568b7aa20aa941f0d2ccf` |
| `sd-master-400a530-bin-Darwin-macOS-26.7.3-arm64.zip` (GitHub asset 953403875, 49,982,121 bytes) | `102e391f5a3cebfba1c31aa78d00bf3f26a6f5fcb013e5100797234af396a904` |
| `./lib/libstable-diffusion.dylib` | `15793b4214d3a717b4f0f2073972a4e7c0875955a1198a9490b8f410bbfeda11` |

Run from the release checkout. All fixtures were already present under
`~/.kronk/malina-models`; use `make download-models-all` first if needed.

```sh
make download-stable-diffusion.cpp MALINA_LIB="$PWD/lib"
make test-all MALINA_LIB="$PWD/lib"
make bench-all MALINA_LIB="$PWD/lib" BENCHTIME=1x
```

### Historical image workloads

`make bench-all` first runs the three `make bench` targets. Each workload
uses one untimed warm-up and `b.N=1`. Bytes and allocations measure only
Go memory. Img2img uses 20 configured steps at strength 0.75, or 16 actual
denoising steps.

| Benchmark | Bundle | Output | Steps | ns/op | s/img | B/op | allocs/op |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| BenchmarkGenerateImageSD15 | sd-1.5 | 512×512 | 20 | 3,183,838,750 | 3.184 | 805,320 | 296 |
| BenchmarkGenerateImageSDXL | sdxl-base-1.0 | 512×512 | 20 | 3,653,700,208 | 3.654 | 805,784 | 297 |
| BenchmarkGenerateImageImg2ImgSD15 | sd-1.5 | 512×512 | 16 | 2,935,631,875 | 2.936 | 806,072 | 317 |

### Extended images

`BenchmarkCatalogGeneration` uses the [catalog recipes](pkg/sd/catalog_test.go).
Both ImageSR variants upscale a 137×93 gradient 2×. Mage-Flow Edit uses a
384×256 reference. Both Klein variants generate from text.

| Bundle | Output | Steps | ns/op | s/img | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| kandinsky-imagesr-2.0-int8 | 274×186 | 1 | 4,944,358,042 | 4.944 | 350,776 | 234 |
| kandinsky-imagesr-2.0-flash | 274×186 | 1 | 976,356,167 | 0.9764 | 338,240 | 262 |
| mage-flow-turbo | 512×512 | 4 | 509,134,000 | 0.5091 | 802,632 | 238 |
| mage-flow-edit-turbo | 512×512 | 4 | 1,314,241,917 | 1.314 | 805,584 | 295 |
| minit2i-b-16 | 512×512 | 100 | 4,820,890,000 | 4.821 | 838,344 | 989 |
| nucleus-image | 512×512 | 24 | 58,380,441,375 | 58.38 | 814,624 | 440 |
| llada-image-turbo | 512×512 | 4 | 2,537,085,875 | 2.537 | 802,896 | 249 |
| z-image-turbo | 512×512 | 8 | 3,799,297,000 | 3.799 | 802,984 | 254 |
| moss-image-sft | 512×512 | 20 | 15,749,809,375 | 15.75 | 810,536 | 399 |
| z-image-turbo-controlnet-union | 512×512 | 8 | 6,563,548,000 | 6.564 | 807,616 | 317 |
| flux2-klein-4b | 512×512 | 4 | 1,686,875,166 | 1.687 | 802,632 | 253 |
| flux2-klein-base-4b | 512×512 | 20 | 12,657,149,167 | 12.66 | 809,728 | 402 |

### Extended video

Each operation returns nine 192×128 frames at 16 fps. Wan 2.1 and FastWan
use the same text prompt. Wan S2V uses a portrait and driving audio and
returns 16 fps despite a 24 fps request.

| Bundle | Steps | ns/op | s/video | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: |
| wan2.1-t2v-1.3b | 20 | 9,678,606,250 | 9.679 | 735,336 | 693 |
| fastwan2.2-ti2v-5b | 3 | 16,740,764,791 | 16.74 | 727,712 | 537 |
| wan2.2-s2v-14b | 2 | 10,261,092,083 | 10.26 | 786,448 | 678 |

## Malina 1.2.9 results (December 22, 2026)

Recorded on an Apple M5 Max with
128 GiB RAM (macOS 27.0.1, darwin/arm64) using the Metal backend from upstream
stable-diffusion.cpp `master-1288-addada6` artifact
`sd-master-addada6-bin-Darwin-macOS-26.7.3-arm64.zip` (SHA-256
`5c29133fd825abe38eb6056925bf39303934089e600e82925a3e6732915a03cf`,
GitHub asset ID 923308786, 48,825,507 bytes).
The Go benchmarks all run against the extracted
`./lib/libstable-diffusion.dylib` (SHA-256
`da2f58406f16276f6fe95c9be7a6c903869c671e69cc965e8235594e24e33a37`).
Malina 1.2.9 uses Go 1.27.5, automatic operator selection and the native
Metal defaults, including batched CFG and Metal text and audio encoding.

Reproduce with:

```
make download-stable-diffusion.cpp MALINA_LIB="$PWD/lib"
make download-models-all             # populates ~/.kronk/malina-models
make test-all MALINA_LIB="$PWD/lib"
make bench-all MALINA_LIB="$PWD/lib" BENCHTIME=1x
```

All 24 bundles passed the uncached test run. All 18 benchmarks completed
with one untimed warm-up and `b.N=1`. The first run covered 21 bundles and
15 benchmarks. The [full catalog rerun](#full-catalog-rerun) adds three bundles
and preserves every repeat. [Compare the three historical
workloads with v1.2.8](#malina-128--129-comparison). The extended workloads
establish a new baseline. Bytes and allocations cover Go memory only.

### Historical image workloads

| Benchmark | Bundle | Shape | Steps | ns/op | s/img | B/op | allocs/op |
| --- | --- | --- | ---: | ---: | ---: | ---: | ---: |
| BenchmarkGenerateImageSD15 | sd-1.5 | 512×512 | 20 | 3,653,945,667 | 3.654 | 804,784 | 284 |
| BenchmarkGenerateImageSDXL | sdxl-base-1.0 | 512×512 | 20 | 4,541,264,375 | 4.541 | 805,280 | 285 |
| BenchmarkGenerateImageImg2ImgSD15 | sd-1.5 | 512×512 | 16 | 3,100,208,250 | 3.100 | 805,552 | 305 |

### Extended images

`BenchmarkCatalogGeneration` uses the recipes in [catalog_test.go](pkg/sd/catalog_test.go).
Flash upscales a 137×93 gradient 2×. Mage-Flow Edit uses a 384×256 reference.

| Bundle | Output | Steps | ns/op | s/img | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| kandinsky-imagesr-2.0-flash | 274×186 | 1 | 1,001,769,583 | 1.002 | 337,888 | 254 |
| mage-flow-turbo | 512×512 | 4 | 559,937,833 | 0.5599 | 801,744 | 225 |
| mage-flow-edit-turbo | 512×512 | 4 | 1,342,173,625 | 1.342 | 804,696 | 282 |
| minit2i-b-16 | 512×512 | 100 | 4,933,611,167 | 4.934 | 837,808 | 977 |
| nucleus-image | 512×512 | 24 | 68,077,505,542 | 68.08 | 814,104 | 429 |
| llada-image-turbo | 512×512 | 4 | 2,770,661,167 | 2.771 | 802,728 | 238 |
| z-image-turbo | 512×512 | 8 | 4,161,769,083 | 4.162 | 802,464 | 242 |
| moss-image-sft | 512×512 | 20 | 16,215,905,500 | 16.22 | 809,648 | 386 |
| z-image-turbo-controlnet-union | 512×512 | 8 | 6,755,957,000 | 6.756 | 806,928 | 301 |
| flux2-klein-base-4b | 512×512 | 20 | 13,539,302,250 | 13.54 | 809,192 | 390 |

### Extended video

Each operation returns nine 192×128 frames at 16 fps. FastWan uses a text
prompt. Wan S2V uses a portrait and driving audio.

| Bundle | Steps | ns/op | s/video | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: |
| fastwan2.2-ti2v-5b | 3 | 16,810,316,917 | 16.81 | 727,512 | 526 |
| wan2.2-s2v-14b | 2 | 10,409,243,542 | 10.41 | 785,376 | 661 |

### Full catalog rerun

The same commands, hardware and settings produced these results after the
catalog expansion. Both ImageSR bundles upscale the same 137×93 gradient.
Both Klein bundles generate from text without a reference image.

| Bundle | Output | Steps | ns/op | s/img | B/op | allocs/op |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| sd-1.5 | 512×512 | 20 | 3,404,889,542 | 3.405 | 804,784 | 284 |
| sdxl-base-1.0 | 512×512 | 20 | 4,327,535,209 | 4.328 | 805,264 | 285 |
| sd-1.5 img2img | 512×512 | 16 | 3,136,594,459 | 3.137 | 805,200 | 304 |
| kandinsky-imagesr-2.0-int8 | 274×186 | 1 | 5,082,968,625 | 5.083 | 350,408 | 226 |
| kandinsky-imagesr-2.0-flash | 274×186 | 1 | 1,014,066,458 | 1.014 | 337,696 | 253 |
| mage-flow-turbo | 512×512 | 4 | 526,016,875 | 0.5260 | 802,096 | 226 |
| mage-flow-edit-turbo | 512×512 | 4 | 1,350,280,541 | 1.350 | 804,696 | 282 |
| minit2i-b-16 | 512×512 | 100 | 4,990,190,625 | 4.990 | 838,176 | 978 |
| nucleus-image | 512×512 | 24 | 64,226,396,500 | 64.23 | 814,440 | 429 |
| llada-image-turbo | 512×512 | 4 | 2,535,860,084 | 2.536 | 802,360 | 237 |
| z-image-turbo | 512×512 | 8 | 3,828,552,916 | 3.829 | 802,464 | 242 |
| moss-image-sft | 512×512 | 20 | 15,519,180,000 | 15.52 | 810,000 | 387 |
| z-image-turbo-controlnet-union | 512×512 | 8 | 6,491,860,084 | 6.492 | 807,264 | 302 |
| flux2-klein-4b | 512×512 | 4 | 1,688,801,834 | 1.689 | 802,112 | 241 |
| flux2-klein-base-4b | 512×512 | 20 | 12,660,416,667 | 12.66 | 809,544 | 391 |

Each video contains nine 192×128 frames at 16 fps. Wan2.1 and FastWan use the
same text prompt. Wan2.1 uses Euler, CFG 6 and flow shift 3.

| Bundle | Steps | ns/op | s/video | B/op | allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: |
| wan2.1-t2v-1.3b | 20 | 10,128,237,042 | 10.13 | 734,800 | 681 |
| fastwan2.2-ti2v-5b | 3 | 16,356,587,875 | 16.36 | 727,512 | 526 |
| wan2.2-s2v-14b | 2 | 10,047,948,334 | 10.05 | 785,360 | 661 |

## Metal checks on December 22, 2026

Run the matching release's `sd-cli` from the repo root, once per setting.
Use a one-second 440 Hz mono 16 kHz float32 tone in `tone.wav`.

```sh
m="$HOME/.kronk/malina-models"
for mode in on off; do
  sd-cli -m "$m/sd-1.5/v1-5-pruned-emaonly.safetensors" \
    -p 'a red sailboat on a blue lake' -i samples/adetailer-face.png \
    --cfg-scale 7 --steps 4 -W 128 -H 128 -s 73 --batched-cfg "$mode" -o "$mode.png" -v
done
w="$m/wan2.2-s2v-14b"
wan() {
  sd-cli -M vid_gen --diffusion-model "$w/Wan2.2-S2V-14B-Q4_K_M.gguf" \
    --audio-encoder "$w/wav2vec2_large_english_fp16.safetensors" \
    --vae "$w/wan_2.1_vae.safetensors" --t5xxl "$w/umt5-xxl-encoder-Q4_K_M.gguf" \
    -p 'a person talking' -i samples/adetailer-face.png --audio tone.wav \
    --cfg-scale 6 --steps 2 --sampling-method euler --flow-shift 3 -W 192 -H 128 \
    --video-frames 9 --fps 24 -s 73 --batched-cfg off -v "$@"
}
wan -o metal.avi
wan -o cpu.avi --backend te=cpu
```

Both SD 1.5 processes exited 0. The UNet ran on MTL0 and only `on` logged
batched positive and negative branches. Each decoded RGB buffer spanned
0–255 with 11,697 of 49,152 bytes at 255. Without `-i`, both runs also
exited 0 and spanned 0–255 (10,936 bytes at 255). The earlier all-white
output on `master-975-95b3090` did not recur.

Both Wan runs exited 0 and decoded to nine 192×128 frames at **16 fps**
despite the 24 fps request. First and last RGB frame SHA-256 prefixes
differed on Metal (`55adce695b19` → `7807cd38793d`) and with `te=cpu`
(`7217aadf9c2d` → `5a1a58cf711d`). Wav2Vec2 and T5 used MTL0 with small
CPU buffers by default and only CPU with the override. Wan S2V remains
the only generation recipe using `audio_encoder_path`; both loaders follow `te`.

## Methodology

- **Drivers**: `BenchmarkGenerateImageSD15`, `BenchmarkGenerateImageSDXL`, and
  `BenchmarkGenerateImageImg2ImgSD15` in
  [`pkg/sd/benchmark_test.go`](pkg/sd/benchmark_test.go). Each loads its
  bundle's checkpoint(s) once, drops one untimed warm-up iteration (so
  Metal JIT and any first-call library setup do not pollute the
  measurement), and then runs `b.N` `GenerateImage` calls reusing the
  same `Context`.
- **Default shape**: 512x512 with 20 configured steps from
  `ImgGenParamsInit` and the native opaque-options defaults. Img2img retains the
  20-step configuration and the default 0.75 strength, which executes a
  16-step denoising schedule. 512x512 keeps per-iteration wall time bounded
  on Metal — SDXL at its native 1024x1024 is ~30 s/iter.
- **`BENCHTIME` default `1x`**: a single SD/SDXL inference is on
  the order of tens of seconds on Metal, _and_ Go's testing framework
  invokes the bench body twice when N>1 (once with N=1 to validate,
  then with N=Nrequested — see
  [`testing/benchmark.go`](https://pkg.go.dev/testing) `launch`),
  which doubles the model-load cost. Override `BENCHTIME=Nx` for
  variance estimates, at the cost of an extra model load + warm-up
  pass.
- **Reported metrics**: `ns/op` (wall time per `GenerateImage` call),
  `s/img` (the same number in seconds for readability), and `px`
  (width × height of the generated image, so the bench output records
  what shape was timed).

## Malina 1.2.8 baseline (December 16, 2026)

Recorded on Apple M5 Max, Metal backend, Go 1.27.5, batched CFG off, using
`master-1254-25168e5`, `sd-master-25168e5-bin-Darwin-macOS-26.7.3-arm64.zip`
(asset 891729119, 48,621,709 bytes, SHA-256
`1ee2d16f5b5a230d06c31622d976216e113401a6d583627e5b385d43be68760b`,
dylib SHA-256 `c9102257e136aa92ee2112123b94a1da2cca492b6458f53652552987c9c0e0cc`).
All measurements used
`make bench BENCHTIME=1x` with `MALINA_LIB="$PWD/lib"`; no benchmarks skipped.

| Workload       | Model/bundle  | Shape   | Steps | b.N |         ns/op | s/img |    B/op | allocs/op |
| -------------- | ------------- | ------- | ----: | --: | ------------: | ----: | ------: | --------: |
| text-to-image  | sd-1.5        | 512x512 |    20 |   1 | 4,155,365,625 |  4.16 | 808,120 |       360 |
| text-to-image  | sdxl-base-1.0 | 512x512 |    20 |   1 | 5,777,014,167 |  5.78 | 808,600 |       361 |
| image-to-image | sd-1.5        | 512x512 |    16 |   1 | 3,717,667,750 |  3.72 | 807,992 |       366 |

Actual benchmark output (`b.N=1`, after one untimed warm-up):

```text
BenchmarkGenerateImageSD15-18                  1  4155365625 ns/op  262144 px  4.155 s/img  808120 B/op  360 allocs/op
BenchmarkGenerateImageSDXL-18                  1  5777014167 ns/op  262144 px  5.777 s/img  808600 B/op  361 allocs/op
BenchmarkGenerateImageImg2ImgSD15-18            1  3717667750 ns/op  262144 px  3.718 s/img  807992 B/op  366 allocs/op
```

All three targets completed without skips. These one-iteration runs do not
establish a statistically reliable performance regression or speedup.

## Version-over-version comparison

### Malina 1.2.0 → 1.2.2

Previous measurements come from `git show v1.2.0:BENCHMARKS.md`, recorded
November 5, 2026 with stable-diffusion.cpp `master-1052-f5df5f8` and Go
1.27.3. The Malina 1.2.2 measurements were recorded November 11 with
`master-1088-32d516c` and Go 1.27.4. Both used the same Apple M5 Max,
128 GiB RAM, macOS 27.0.1, Metal backend, model bundles, 512x512 shapes,
step counts, disabled batched CFG, and `BENCHTIME=1x` methodology.
The Go toolchain also changed, so differences cannot be attributed solely
to the native-library upgrade.

Time change is (current ns/op ÷ previous ns/op − 1) × 100, calculated from
the unrounded measurements. **Negative means less time per image (faster);
positive means more time per image (slower).**

| Workload / sample                    | Previous s/img | Current s/img | Change, seconds | Time change |
| ------------------------------------ | -------------: | ------------: | --------------: | ----------: |
| SD 1.5 text-to-image                 |          6.583 |         6.577 |          −0.006 |      −0.09% |
| SDXL text-to-image                   |          7.127 |         7.241 |          +0.113 |      +1.59% |
| SD 1.5 img2img, previous initial run |         14.915 |         5.922 |          −8.993 |     −60.30% |
| SD 1.5 img2img, previous repeat      |          6.252 |         5.922 |          −0.330 |      −5.28% |

The two img2img rows compare the **same current sample** against both
previous samples, not two new runs. The previous 14.915-second initial
sample did not persist in its 6.252-second repeat; its cause remains
unknown. Showing only the initial sample would exaggerate the apparent
improvement. SD 1.5 text-to-image was nearly unchanged in these samples,
SDXL took slightly longer, and img2img took less time than either previous
sample. None of these single-iteration comparisons establishes a reliable
speedup or regression; repeated samples are needed to distinguish a trend
from run-to-run variation.

For that comparison, Go allocation counts remain 266/image for all workloads. Text-to-image
memory rises from 800,112 to 800,144 B/op (+32). Img2img rises from
800,224 B/op in the previous initial run or 800,240 B/op in its repeat to
800,288 B/op (+64 or +48 respectively). These exclude native allocations.

### Malina 1.2.2 → 1.2.3

The baseline is the latest published tag before this upgrade, `v1.2.2`:
`git show v1.2.2:BENCHMARKS.md`. Its measurements were recorded November 11,
2026 with `master-1088-32d516c`; the current measurements were recorded
November 16, 2026 with `master-1106-532d2c1`. Both use Go 1.27.4 on the same
Apple M5 Max, 128 GiB RAM, macOS 27.0.1, Metal backend, model bundles,
512x512 shapes, step counts, disabled batched CFG, automatic sampler/scheduler,
and one warm-up followed by `BENCHTIME=1x`. The benchmark source and model
fixtures are unchanged; Malina's marshalling now uses opaque native options
and copied tensors instead of public C parameter structs. These measurements
therefore include both the native-library and binding changes. The benchmark
leaves the native seed default (-1, random) unchanged in both versions.

| Workload             | Previous s/img | Current s/img | Change, seconds | Time change | B/op, previous → current (delta) | allocs/op, previous → current (delta) |
| -------------------- | -------------: | ------------: | --------------: | ----------: | -------------------------------: | ------------------------------------: |
| SD 1.5 text-to-image |       6.577103 |      6.632108 |       +0.055004 |      +0.84% |         800,144 → 800,400 (+256) |                       266 → 308 (+42) |
| SDXL text-to-image   |       7.240571 |      7.211255 |       −0.029316 |      −0.40% |         800,144 → 800,400 (+256) |                       266 → 308 (+42) |
| SD 1.5 img2img       |       5.921618 |      5.968780 |       +0.047162 |      +0.80% |         800,288 → 800,912 (+624) |                       266 → 328 (+62) |

Percentages use the unrounded baseline ns/op values 6,577,103,166,
7,240,571,042, and 5,921,617,708, and the then-current ns/op values
6,632,107,542, 7,211,255,292, and 5,968,779,500. Negative time change means faster; positive means slower.
All three workloads are comparable under the methodology above. These are
single samples, not statistically established speedups or regressions.
No repeats or outliers have been excluded; the older comparison's two
img2img baseline samples remain recorded above.

### Malina 1.2.3 → 1.2.4

The baseline is the latest published release before this work, `v1.2.3`:
`git show v1.2.3:BENCHMARKS.md`, recorded November 16, 2026 with native
`master-1106-532d2c1`. The new measurements were recorded November 23, 2026
with native `master-1122-3b12781`. Both use the same Apple M5 Max, 128 GiB RAM,
macOS 27.0.1, Go 1.27.4, Metal, model bundles, 512x512 shapes, 20 configured
steps (16 effective img2img steps), disabled batched CFG, automatic
sampler/scheduler, random seed, and one warm-up followed by `BENCHTIME=1x`.
The benchmark source is unchanged. The target executes DGL internally and
returns DGL source instead of the previous JSON metadata, so the comparison
includes those native and binding changes, not just sampling performance.

| Workload             | Previous s/img | Current s/img | Change, seconds | Time change | B/op, previous → current (delta) | allocs/op, previous → current (delta) |
| -------------------- | -------------: | ------------: | --------------: | ----------: | -------------------------------: | ------------------------------------: |
| SD 1.5 text-to-image |       6.632108 |      7.569665 |       +0.937557 |     +14.14% |       800,400 → 806,368 (+5,968) |                       308 → 326 (+18) |
| SDXL text-to-image   |       7.211255 |      7.205716 |       −0.005539 |      −0.08% |       800,400 → 806,512 (+6,112) |                       308 → 326 (+18) |
| SD 1.5 img2img       |       5.968780 |      5.957050 |       −0.011729 |      −0.20% |       800,912 → 806,744 (+5,832) |                       328 → 342 (+14) |

Percentages use unrounded previous ns/op 6,632,107,542, 7,211,255,292,
5,968,779,500 and current ns/op 7,569,664,916, 7,205,716,250,
5,957,050,041. Negative is faster; positive is slower. All three workloads
are comparable; there are no unmatched or skipped workloads. SD 1.5 took
longer in this sample; SDXL and img2img were nearly unchanged. These are
single-sample observations, not statistically established regressions or
speedups. No repeats or outliers were discarded; earlier comparison history
and its initial/repeated img2img samples are preserved above.

### Malina v1.2.5 baseline → 1.2.6

The baseline is the latest published tag before this work, `v1.2.5`:
`git show v1.2.5:BENCHMARKS.md`. That tag retains the measurements recorded
for Malina 1.2.4 on November 23, 2026 with native `master-1122-3b12781`;
it does not record a separate 1.2.5 rerun. The new 1.2.6 measurements were
recorded December 1, 2026 with native `master-1171-f93d45b`.

Both use the same Apple M5 Max, 128 GiB RAM, macOS 27.0.1, Go 1.27.4,
Metal backend, local model bundles, 512x512 output, 20 configured steps
(16 effective img2img steps), disabled batched CFG, automatic sampler/scheduler,
native random seed, and one untimed warm-up followed by `BENCHTIME=1x`.
The benchmark source is unchanged. No deliberate toolchain or configuration
change was made; native execution and binding changes are included in these
end-to-end measurements. All three workloads are comparable; none skipped.

| Workload             | Previous s/img | Current s/img | Change, seconds | Time change | B/op, previous → current (delta) | allocs/op, previous → current (delta) |
| -------------------- | -------------: | ------------: | --------------: | ----------: | -------------------------------: | ------------------------------------: |
| SD 1.5 text-to-image |       7.569665 |      6.675336 |       −0.894329 |     −11.81% |         806,368 → 806,776 (+408) |                        326 → 325 (−1) |
| SDXL text-to-image   |       7.205716 |      7.289532 |       +0.083816 |      +1.16% |         806,512 → 807,240 (+728) |                         326 → 326 (0) |
| SD 1.5 img2img       |       5.957050 |      6.757498 |       +0.800448 |     +13.44% |         806,744 → 807,120 (+376) |                        342 → 341 (−1) |

Percentages are calculated from the unrounded ns/op below and the new raw
output above. Negative time change is faster; positive is slower. These
single samples are observations, not statistically established speedups or
regressions. No repeats or outliers were discarded; all earlier comparisons,
including both initial/repeated img2img samples, remain above.

Raw baseline output preserved from `v1.2.5`:

```text
BenchmarkGenerateImageSD15-18                  1  7569664916 ns/op  262144 px  7.570 s/img  806368 B/op  326 allocs/op
BenchmarkGenerateImageSDXL-18                  1  7205716250 ns/op  262144 px  7.206 s/img  806512 B/op  326 allocs/op
BenchmarkGenerateImageImg2ImgSD15-18            1  5957050041 ns/op  262144 px  5.957 s/img  806744 B/op  342 allocs/op
```

## Benchmark commands

Run commands:

```
make bench-sd-1.5    # BenchmarkGenerateImageSD15
make bench-sdxl      # BenchmarkGenerateImageSDXL
make bench-img2img-sd-1.5 # BenchmarkGenerateImageImg2ImgSD15
make bench           # all three in sequence
```

Each bench skips (rather than fails) when its model env points at a
missing file, so a partial local layout still produces useful output.
The per-bundle env vars are:

| Benchmark                           | Bundle path env (override) | Smoke-test fallback      |
| ----------------------------------- | -------------------------- | ------------------------ |
| `BenchmarkGenerateImageSD15`        | `MALINA_BENCH_MODEL`       | `MALINA_TEST_MODEL`      |
| `BenchmarkGenerateImageSDXL`        | `MALINA_BENCH_SDXL_MODEL`  | `MALINA_SDXL_TEST_MODEL` |
| `BenchmarkGenerateImageImg2ImgSD15` | `MALINA_BENCH_MODEL`       | `MALINA_TEST_MODEL`      |

The `MALINA_BENCH_*` variants take precedence over the `MALINA_*_TEST_*`
forms so contributors can benchmark a different checkpoint without
disturbing what `make test` exercises.

## Memory & allocations

The `B/op` and `allocs/op` columns above are Go-side only — the bulk of
each generation's heap is in the C library, which Go's `pprof` cannot
see. The per-call Go allocations come from:

- Compatibility-field inspection and typed native-option setter arguments,
  including C string copies for keys, prompts, and explicit mode values.
- Input-tensor preparation for img2img; the native tensor constructor copies
  the input pixels and the option object retains its storage.
- The decoded `SDImage` struct returned by `GenerateImage`, plus the
  `[]byte` pixel buffer copied out of the C heap.
- Each result's exact executed DGL source copied into `GenerationInfo`.

The numbers are essentially constant across `b.N` for a given bundle,
which confirms the Go marshalling path is not allocating per pixel or
per denoising step.

## Profiling

`make profile-sd-1.5`, `make profile-sdxl`, and
`make profile-img2img-sd-1.5` capture CPU + memory profiles for the matching
benchmark and write them to `./profiles/`:

```
make profile-sd-1.5      # BenchmarkGenerateImageSD15 + pprof artifacts
make profile-sdxl        # BenchmarkGenerateImageSDXL + pprof artifacts
make profile-img2img-sd-1.5 # BenchmarkGenerateImageImg2ImgSD15 + pprof artifacts
make profile             # all three in sequence
```

Override `PROFILE_BENCHTIME` (default `10x`) when you need more samples.
Pprof samples CPU at 10 ms granularity, so a profile from a single
multi-second iteration already contains hundreds of samples; bumping to
`PROFILE_BENCHTIME=3x` gives ~3x more samples at the cost of one extra
model load + warm-up pass (see the BENCHTIME note in the makefile).

Inspect with the standard `go tool pprof` web UI:

```
go tool pprof -http=:0 profiles/sd-1.5.cpu.prof
go tool pprof -http=:0 profiles/sd-1.5.mem.prof
go tool pprof -http=:0 profiles/sdxl.cpu.prof
go tool pprof -http=:0 profiles/sdxl.mem.prof
go tool pprof -http=:0 profiles/img2img-sd-1.5.cpu.prof
go tool pprof -http=:0 profiles/img2img-sd-1.5.mem.prof
```

What to expect:

- **`*.cpu.prof`** is dominated by `purego.SyscallN` /
  `ffi.Fun.Call` trampolines (almost all real work happens inside the
  loaded `libstable-diffusion.dylib`, which pprof cannot see). The
  Go-side time is the FFI marshalling cost — useful for confirming
  no surprise hot spots have crept into `GenerateImage`'s prep
  (compatibility-field inspection and native-option setters, etc.).
- **`*.mem.prof`** is small — `GenerateImage` itself does not allocate
  per denoising step; the only Go allocations per iteration are the
  option setter arguments, C string buffers, and the
  decoded `SDImage` pixel buffer copied out of the C heap.

The captured `*.test` binaries and `*.prof` files are gitignored.

## Malina 1.2.6 → 1.2.7 comparison

The baseline is the latest published tag before this upgrade, `v1.2.6`:
`git show v1.2.6:BENCHMARKS.md`, recorded December 1, 2026 with
stable-diffusion.cpp `master-1171-f93d45b`. Current measurements were recorded
December 10, 2026 with `master-1218-1f84309` for Malina 1.2.7.
Both runs use the same Apple M5 Max, 128 GiB RAM, macOS 27.0.1, Go 1.27.4,
Metal backend, checkpoints, 512x512 shapes, step counts, warm-up, and
`make bench BENCHTIME=1x MALINA_LIB="$PWD/lib"` methodology. No workloads
were skipped or unmatched. The previous tag records one sample per workload;
all three are included below, with no repeats or outliers omitted.

Automatic attention/operator selection remains enabled. The target upstream
release changes Metal auto mode to enable flash attention and adds Metal
kernels, so selected native operators can differ despite unchanged Go
configuration. Malina still disables batched CFG on Metal. The unified callback
bridge adds Go-side registration allocations; no Go module dependencies changed.

Time change is (current ns/op ÷ previous ns/op − 1) × 100, calculated from
unrounded values. Negative means faster; positive means slower. These are
single-sample observations, not statistically established speedups.

| Workload | Previous s/img | Current s/img | Change, seconds | Time change | Previous → current B/op | Δ B/op | Previous → current allocs/op | Δ allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| SD 1.5 text-to-image | 6.675336250 | 4.167164958 | −2.508171292 | −37.57% | 806,776 → 807,656 | +880 | 325 → 345 | +20 |
| SDXL text-to-image | 7.289532459 | 5.775774292 | −1.513758167 | −20.77% | 807,240 → 807,432 | +192 | 326 → 344 | +18 |
| SD 1.5 img2img | 6.757498083 | 3.711972541 | −3.045525542 | −45.07% | 807,120 → 808,000 | +880 | 341 → 361 | +20 |

## Malina 1.2.7 → 1.2.8 comparison

The baseline is Git tag `v1.2.7`, measured December 10, 2026 with
`master-1218-1f84309` and Go 1.27.4. Malina 1.2.8 was measured December 16,
2026 with `master-1254-25168e5` and Go 1.27.5. Both runs used the same M5 Max,
128 GiB RAM, macOS 27.0.1, Metal, automatic operator selection, disabled
batched CFG, checkpoints, 512x512 shapes, step counts and one untimed warm-up.

All three workloads matched. Each run recorded one sample per workload.
Time change uses unrounded ns/op: (current ÷ previous − 1) × 100. Negative
means faster and positive means slower. All differences were under 0.3%;
these single samples cannot establish a performance change.

| Workload | Previous s/img | Current s/img | Change, seconds | Time change | Previous → current B/op | Δ B/op | Previous → current allocs/op | Δ allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| SD 1.5 text-to-image | 4.167164958 | 4.155365625 | −0.011799333 | −0.28% | 807,656 → 808,120 | +464 | 345 → 360 | +15 |
| SDXL text-to-image | 5.775774292 | 5.777014167 | +0.001239875 | +0.02% | 807,432 → 808,600 | +1,168 | 344 → 361 | +17 |
| SD 1.5 img2img | 3.711972541 | 3.717667750 | +0.005695209 | +0.15% | 808,000 → 807,992 | −8 | 361 → 366 | +5 |

## Malina 1.2.8 → 1.2.9 comparison

Git tag `v1.2.8` recorded `master-1254-25168e5` on December 16, 2026.
Malina 1.2.9 used `master-1288-addada6` on December 22, 2026. Both used
Go 1.27.5, macOS 27.0.1, the same 128 GiB M5 Max, Metal, checkpoints,
512×512 outputs, 20 configured steps (16 effective for img2img), automatic
operator selection and one untimed warm-up. `bench-all` runs the same
three `make bench` targets before the extended set. Batched CFG changed
from forced off to native on, so the deltas compare release defaults and
do not isolate the effect of the native library.

Each historical workload has one observation for 1.2.8 and two for 1.2.9.
The rerun rows use the same 1.2.8 baseline. Negative time changes mean
faster and positive mean slower, calculated as (current ns/op ÷ previous
ns/op − 1) × 100 before rounding. These samples do not establish a speedup.
The extended workloads have no matching measurements at `v1.2.8`.

| Workload | Previous s/img | Current s/img | Δ seconds | Time change | Previous → current B/op | Δ B/op | Previous → current allocs/op | Δ allocs/op |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| SD 1.5 text-to-image | 4.155365625 | 3.653945667 | −0.501419958 | −12.07% | 808,120 → 804,784 | −3,336 | 360 → 284 | −76 |
| SDXL text-to-image | 5.777014167 | 4.541264375 | −1.235749792 | −21.39% | 808,600 → 805,280 | −3,320 | 361 → 285 | −76 |
| SD 1.5 img2img | 3.717667750 | 3.100208250 | −0.617459500 | −16.61% | 807,992 → 805,552 | −2,440 | 366 → 305 | −61 |
| SD 1.5 text-to-image, rerun | 4.155365625 | 3.404889542 | −0.750476083 | −18.06% | 808,120 → 804,784 | −3,336 | 360 → 284 | −76 |
| SDXL text-to-image, rerun | 5.777014167 | 4.327535209 | −1.449478958 | −25.09% | 808,600 → 805,264 | −3,336 | 361 → 285 | −76 |
| SD 1.5 img2img, rerun | 3.717667750 | 3.136594459 | −0.581073291 | −15.63% | 807,992 → 805,200 | −2,792 | 366 → 304 | −62 |

## Malina 1.3.0 → 1.3.1 comparison

The baseline is `git show v1.3.0:BENCHMARKS.md`. That tag contains Malina
**1.2.9** measurements from December 22, 2026 on `master-1288-addada6`,
not a separate 1.3.0 run. The first run covered 15 workloads and the full
rerun covered 18. Each row compares one of those observations with the
single Malina 1.3.1 measurement from December 31 on `master-1352-400a530`.

Both used the same 128 GiB M5 Max, Go 1.27.5, Metal defaults, checkpoints,
shapes, step counts and one untimed warm-up followed by `b.N=1`. macOS
changed from 27.0.1 to 27.3.1. Against the full run, 13 workloads took less
time and five took more. All 18 used more Go allocations. These observations
do not isolate the effect of the library or establish a performance trend.

Time change is (current ns/op ÷ previous ns/op − 1) × 100 before rounding.
Negative means faster and positive means slower. All deltas are current
minus previous. Times are seconds per image or per complete video.

| Workload | Baseline run | Previous s | Current s | Δ seconds | Time change | Δ B/op | Δ allocs/op |
| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |
| sd-1.5 | first | 3.653945667 | 3.183838750 | -0.470106917 | -12.87% | +536 | +12 |
| sd-1.5 | full | 3.404889542 | 3.183838750 | -0.221050792 | -6.49% | +536 | +12 |
| sdxl-base-1.0 | first | 4.541264375 | 3.653700208 | -0.887564167 | -19.54% | +504 | +12 |
| sdxl-base-1.0 | full | 4.327535209 | 3.653700208 | -0.673835001 | -15.57% | +520 | +12 |
| sd-1.5 img2img | first | 3.100208250 | 2.935631875 | -0.164576375 | -5.31% | +520 | +12 |
| sd-1.5 img2img | full | 3.136594459 | 2.935631875 | -0.200962584 | -6.41% | +872 | +13 |
| kandinsky-imagesr-2.0-int8 | full | 5.082968625 | 4.944358042 | -0.138610583 | -2.73% | +368 | +8 |
| kandinsky-imagesr-2.0-flash | first | 1.001769583 | 0.976356167 | -0.025413416 | -2.54% | +352 | +8 |
| kandinsky-imagesr-2.0-flash | full | 1.014066458 | 0.976356167 | -0.037710291 | -3.72% | +544 | +9 |
| mage-flow-turbo | first | 0.559937833 | 0.509134000 | -0.050803833 | -9.07% | +888 | +13 |
| mage-flow-turbo | full | 0.526016875 | 0.509134000 | -0.016882875 | -3.21% | +536 | +12 |
| mage-flow-edit-turbo | first | 1.342173625 | 1.314241917 | -0.027931708 | -2.08% | +888 | +13 |
| mage-flow-edit-turbo | full | 1.350280541 | 1.314241917 | -0.036038624 | -2.67% | +888 | +13 |
| minit2i-b-16 | first | 4.933611167 | 4.820890000 | -0.112721167 | -2.28% | +536 | +12 |
| minit2i-b-16 | full | 4.990190625 | 4.820890000 | -0.169300625 | -3.39% | +168 | +11 |
| nucleus-image | first | 68.077505542 | 58.380441375 | -9.697064167 | -14.24% | +520 | +11 |
| nucleus-image | full | 64.226396500 | 58.380441375 | -5.845955125 | -9.10% | +184 | +11 |
| wan2.1-t2v-1.3b | full | 10.128237042 | 9.678606250 | -0.449630792 | -4.44% | +536 | +12 |
| fastwan2.2-ti2v-5b | first | 16.810316917 | 16.740764791 | -0.069552126 | -0.41% | +200 | +11 |
| fastwan2.2-ti2v-5b | full | 16.356587875 | 16.740764791 | +0.384176916 | +2.35% | +200 | +11 |
| wan2.2-s2v-14b | first | 10.409243542 | 10.261092083 | -0.148151459 | -1.42% | +1,072 | +17 |
| wan2.2-s2v-14b | full | 10.047948334 | 10.261092083 | +0.213143749 | +2.12% | +1,088 | +17 |
| llada-image-turbo | first | 2.770661167 | 2.537085875 | -0.233575292 | -8.43% | +168 | +11 |
| llada-image-turbo | full | 2.535860084 | 2.537085875 | +0.001225791 | +0.05% | +536 | +12 |
| z-image-turbo | first | 4.161769083 | 3.799297000 | -0.362472083 | -8.71% | +520 | +12 |
| z-image-turbo | full | 3.828552916 | 3.799297000 | -0.029255916 | -0.76% | +520 | +12 |
| moss-image-sft | first | 16.215905500 | 15.749809375 | -0.466096125 | -2.87% | +888 | +13 |
| moss-image-sft | full | 15.519180000 | 15.749809375 | +0.230629375 | +1.49% | +536 | +12 |
| z-image-turbo-controlnet-union | first | 6.755957000 | 6.563548000 | -0.192409000 | -2.85% | +688 | +16 |
| z-image-turbo-controlnet-union | full | 6.491860084 | 6.563548000 | +0.071687916 | +1.10% | +352 | +15 |
| flux2-klein-4b | full | 1.688801834 | 1.686875166 | -0.001926668 | -0.11% | +520 | +12 |
| flux2-klein-base-4b | first | 13.539302250 | 12.657149167 | -0.882153083 | -6.52% | +536 | +12 |
| flux2-klein-base-4b | full | 12.660416667 | 12.657149167 | -0.003267500 | -0.03% | +184 | +11 |
