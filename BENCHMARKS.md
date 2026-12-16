# Benchmarks

Performance numbers for `pkg/sd` against the locally available model bundles.
Recorded on an Apple M5 Max with
128 GiB RAM (macOS 27.0.1, darwin/arm64) using the Metal backend from upstream
stable-diffusion.cpp `master-1254-25168e5` artifact
`sd-master-25168e5-bin-Darwin-macOS-26.7.3-arm64.zip` (SHA-256
`1ee2d16f5b5a230d06c31622d976216e113401a6d583627e5b385d43be68760b`,
GitHub asset ID 891729119, 48,621,709 bytes).
The Go benchmarks all run against the extracted
`./lib/libstable-diffusion.dylib` (SHA-256
`c9102257e136aa92ee2112123b94a1da2cca492b6458f53652552987c9c0e0cc`).
Recorded December 16, 2026, for Malina 1.2.8 using Go 1.27.5, automatic operator selection,
and Malina's Metal workaround: batched CFG is disabled at context creation.

The Metal batched-CFG workaround is retained from Malina 1.1.8. The earlier
`master-975-95b3090` four-step 128x128 img2img probe returned 49,152/49,152
white bytes with batched CFG enabled and a range of 0–255 with it disabled.
That diagnostic was not rerun here; these new measurements use disabled
batched CFG and retain native generation metadata and result copying.
The model-backed suite passes with that configuration. Timings alone are not
an image-quality guarantee or evidence about untested models/backends, and
single-iteration measurements do not establish a statistically reliable
speedup over previous releases.

Reproduce with:

```
make download-stable-diffusion.cpp MALINA_LIB="$PWD/lib"
make download-models                 # populates ~/.kronk/malina-models
export MALINA_LIB="$PWD/lib"
make bench BENCHTIME=1x
```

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

## End-to-end generation

Recorded on Apple M5 Max, Metal backend, using the exact upstream artifact
and digest listed above. All measurements used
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
