STABLE_DIFF_VERSION = master-1288-addada6
MALINA_VERSION = v1.2.9

Upgrade this Malina repository to stable-diffusion.cpp
<STABLE_DIFF_VERSION> and prepare Malina release <MALINA_VERSION>.

Use the latest published Malina tag before this work as the release-note
baseline. If <MALINA_VERSION> already exists locally or on the remote, do not
move or replace the tag. Stop and select/recommend the next unused patch
version instead.

Carry the upgrade through upstream API/ABI analysis, implementation, artifact
validation, real model generation, benchmarks, documentation, Malina
versioning, and release notes. Do not only change version strings.

## Preflight

1. Inspect git status and preserve unrelated worktree changes.
2. Inspect local and remote Malina tags.
3. Identify the currently pinned stable-diffusion.cpp release in
   `pkg/download.DefaultSDVersion` and the corresponding trusted release in
   `pkg/download/library_manifest.json`.
4. Resolve <STABLE_DIFF_VERSION> to its exact upstream commit and compare it
   with the currently pinned release.
5. Inspect the complete GitHub release asset list for
   leejet/stable-diffusion.cpp <STABLE_DIFF_VERSION>.
6. Confirm that every platform Malina advertises has the required artifacts:
   - macOS Metal arm64
   - Windows CPU amd64
   - Windows CUDA 12 amd64, including any separate CUDA runtime/cuBLAS archive
   - Windows Vulkan amd64
   - Windows ROCm amd64
   - Linux CPU amd64
   - Linux Vulkan amd64
   - Linux ROCm amd64
7. Check whether upstream changed artifact names, archive formats, internal
   directory layouts, dependency packaging, SONAME links, or supported
   platforms. Do not assume the previous regexes still match.
8. If required release assets are unavailable, report the missing artifacts
   and do not update the default yet.

## FFI and ABI audit

Compare leejet/stable-diffusion.cpp's public
`include/stable-diffusion.h` between the currently pinned release and
<STABLE_DIFF_VERSION>. Use the exact commits behind both release tags.

Audit every ABI-sensitive type used by `pkg/sd`, including:

- `sd_ctx_params_t`
- `sd_image_t`
- `sd_slg_params_t`
- `sd_guidance_params_t`
- `sd_sample_params_t`
- `sd_pm_params_t`
- `sd_pulid_params_t`
- `sd_tiling_params_t`
- `sd_cache_params_t`
- `sd_hires_params_t`
- `sd_img_gen_params_t`
- every enum represented as a Go integer
- callback typedefs
- every function prepared through `lib.Prep`

Build an explicit API-surface delta between the two headers. For every new
symbol, struct field, enum value, callback, return value, or out-parameter,
state whether Malina already exposes the capability or data. This includes
changes to functions Malina already binds: do not treat a newly added output as
implemented merely because the call signature was made ABI-safe.

Also inspect changed upstream types and functions that Malina does not
currently bind, such as video, upscaler, cancellation, ControlNet hot-swap,
ADetailer, conversion, device-listing, and result-freeing APIs. Add bindings or
public Go access when required for correctness, when they replace unsafe
compatibility code, or when the new capability or result is materially useful
to callers of a workflow Malina already supports. Prefer an additive API or
compatibility wrapper when exposing a new result would otherwise break an
existing Go signature. Do not expand the public API merely because upstream
added an optional feature with no supported Malina workflow.

Identify and account for:

- struct fields added, removed, reordered, or retyped
- changed nested structs
- changed enum names, values, and count sentinels
- changed function parameters, return types, and out-parameters
- changed callback signatures
- removed or renamed symbols
- changed allocation and deallocation ownership
- LP64 and LLP64 field offsets, alignment, and total struct sizes
- libffi argument indirection, especially for pointer and out-parameter calls

Use an authoritative C `sizeof`/`offsetof` probe against the target header for
every changed struct. Do not rely only on hand-calculated offsets. Make the
smallest required binding changes and update the struct-size/default-value
tests whenever layouts change.

Add behavior-focused regression coverage for every newly exposed capability or
result. When behavior depends on the native library or a model family, exercise
the target release with a real available fixture. Choose an asymmetric case
where the native result differs from the requested input or default so the test
fails if Malina ignores the new output and merely echoes existing Go state. If
the required fixture is unavailable, add the strongest unit coverage possible
and report the missing end-to-end case explicitly.

If upstream removes or retypes a public `ContextParams` or `ImgGenParams`
field, update Malina's public type honestly. Do not retain a dangerous no-op
field. Document any resulting Malina API compatibility impact in the release
notes.

## Pinned version and download matrix

Treat `pkg/download.DefaultSDVersion` and
`pkg/download/library_manifest.json` as one atomic version pin. Before testing
or installing the new default, regenerate the trusted manifest from the target
GitHub release:

    make generate-library-manifest VERSION=<STABLE_DIFF_VERSION>

After generation, calculate the SHA-256 of the exact raw manifest bytes and set
`DefaultSDVersion` to the complete authenticated pin:

    <STABLE_DIFF_VERSION>@sha256:<library_manifest.json SHA-256>

Do not copy the previous manifest forward or update only its tag. The generator
must download every supported upstream library archive, verify each archive
against the SHA-256 digest reported by GitHub, and record the target release's
asset ID, size, archive SHA-256, extracted shared-library hashes, and symlink
targets. Review the generated diff and confirm:

- the manifest repository and tag exactly match leejet/stable-diffusion.cpp
  <STABLE_DIFF_VERSION>
- every platform/backend combination Malina advertises is covered
- every selected asset's ID, size, and SHA-256 match the target release's live
  GitHub API metadata
- split dependency archives, such as the Windows CUDA runtime/cuBLAS bundle,
  are included when required
- extracted files and SONAME symlinks match the archive layouts inspected in
  preflight

If generation, archive verification, or coverage validation fails, do not bump
`DefaultSDVersion`. Never weaken or bypass manifest verification to complete an
upgrade.

Update all active places that establish, test, or describe the default
stable-diffusion.cpp version, including:

- `pkg/download.DefaultSDVersion`
- `pkg/download/library_manifest.json`
- downloader asset-selection patterns and platform matrix tests
- installer CLI help
- Makefile examples
- README compatibility and architecture references
- CI comments and behavior that rely on the default
- benchmark provenance when benchmarks are rerun
- relevant comments and examples

Review the stable-diffusion.cpp-to-Malina compatibility table in `README.md`
as an explicit release task. Determine whether the upstream upgrade required
breaking FFI or public Go API changes. When it did:

- add a row mapping <STABLE_DIFF_VERSION> to the new Malina release line
  derived from <MALINA_VERSION> (for example, `v1.0.1` maps to `1.0.x`)
- preserve the two previous compatibility rows so users of recent Malina
  releases can still identify their supported stable-diffusion.cpp build
- keep only the three newest compatibility mappings in the table, removing
  older rows whenever a new mapping would make the table exceed three rows
- do not leave the new stable-diffusion.cpp tag mapped to the old Malina
  release line
- mention the compatibility break and affected release lines in the release
  notes and migration guidance

For a non-breaking upstream upgrade, keep the existing Malina release-line
mapping accurate and apply the same three-newest-mappings retention policy.

Do not add a test that merely asserts `DefaultSDVersion` equals
<STABLE_DIFF_VERSION>. Instead, verify behavior: the embedded manifest tag
must match `DefaultSDVersion`, contain complete metadata and installed-file
coverage for all selected assets, and reject changed GitHub asset metadata.

Use the target release's real asset names in regression tests. For releases
that split dependencies into companion archives, ensure the installer
downloads and extracts every required archive from the same release. Preserve
support for explicitly requested older valid tags when their packaging is
self-contained.

Search the entire repository for stale references to the previous active
stable-diffusion.cpp version and removed upstream fields. Distinguish active
defaults from historical statements: do not rewrite historical benchmark
claims unless those measurements are actually rerun.

Review the models newly supported by stable-diffusion.cpp since the previous
pin and determine whether any should be added to Malina's curated model-bundle
catalog. Add a bundle only when its complete, license-compatible file set can
be pinned to stable upstream URLs and represented by Malina's existing bundle
roles. Document candidates that are unsuitable because they are gated,
unstable, impractically large, or require unsupported files or workflows.

## Local runtime validation

The repository's `lib/` directory is ignored and may be upgraded as part of
this task. After updating `DefaultSDVersion`, install that default through the
Make target. Do not pass a separate version setting for tests or examples:

    make download-stable-diffusion.cpp MALINA_LIB="$PWD/lib"

Verify:

- the selected asset belongs to <STABLE_DIFF_VERSION>
- the install record references the regenerated trusted manifest and records
  the selected asset ID, size, and archive SHA-256
- `download.VerifyInstall` succeeds immediately after installation
- the local library and all sibling dependencies were replaced
- all required symbols resolve through `sd.Load`
- `malina system` succeeds against the installed library
- FFI struct-size and default-parameter tests pass against that library
- an empty-context error path returns safely rather than crashing
- at least one real SD 1.5 generation completes through `GenerateImage`
- returned pixels survive the C-to-Go copy and PNG round trip
- result memory is released using the target API's matched allocator

Run full catalog validation on the local Mac before release. Use the same `MODELS_DIR` for downloads, tests, and benchmarks. If bundles are missing, use `make download-models-all` or `make download-model-<name>` to complete them.

    make test-all MALINA_LIB="$PWD/lib"

Every supported bundle must run its real workflow against the pinned library. A missing fixture, skip, crash, or failed workflow blocks release validation. Name the affected bundles and rerun after resolving the problem. Keep catalog entries, Make download groups, generation recipes, and README coverage in sync. Exclude license-gated models from tests, benchmarks, and examples.

Keep `make test` and `make test-race` on the nine core fixtures. GitHub runners have limited memory and disk. Keep primary checks model-free, Linux CPU jobs independently cached for Canny, Real-ESRGAN, ADetailer, and AnimateDiff, and Windows CPU checks limited to Real-ESRGAN and Canny. Never run the full catalog on hosted runners.

## Retest Metal workarounds on each upgrade

Check both upstream issues and the target release's backend assignments. Use the matching upstream `sd-cli` on the local Mac in a separate process for each run. Malina's defaults mask the failures, and a native crash terminates the process. Compare identical inputs and seeds with and without each workaround:

- [Batched CFG and group normalization #2149](https://github.com/leejet/stable-diffusion.cpp/issues/2149): run SD 1.5 with CFG greater than one and `--batched-cfg on`, then `off`. Check decoded pixels for white or uniform output, not just a successful exit.
- [Wan S2V Wav2Vec2 #2629](https://github.com/leejet/stable-diffusion.cpp/issues/2629): use a portrait and driving audio with `--batched-cfg off`. Compare default Metal against `--backend te=cpu`. Check the actual audio and text devices in verbose logs. Verify nine 192×128 frames at 16 fps and check that the first and last frames differ. Confirm whether `audio_encoder_path` still uniquely identifies Wan S2V and whether its audio loader still follows `te`.

Record the commands, device placement, exit status and output checks. Keep each workaround unless the unprotected case passes on the target release. If removing one, update `pkg/sd/context.go`, its regression tests, README and release notes together, then rerun the affected real workflow through Malina. Never force the workaround in the catalog test or benchmark.

## Benchmarks

Run the extended local benchmarks against the same <STABLE_DIFF_VERSION> install before release:

    make bench-all MALINA_LIB="$PWD/lib" BENCHTIME=1x

Record extended image and video workloads separately from the historical `make bench` baseline:

- `BenchmarkGenerateImageSD15`
- `BenchmarkGenerateImageSDXL`
- `BenchmarkGenerateImageImg2ImgSD15`

Use a larger `BENCHTIME` only when practical; model loading and image
generation are expensive. Record the exact commands and any skipped benchmark
caused by a missing model.

Update `BENCHMARKS.md` with the actual output from the target library:

- stable-diffusion.cpp release and artifact provenance
- host and backend
- model/bundle and image shape
- denoising step count and `b.N`
- `ns/op` and `s/img`
- `B/op` and `allocs/op`
- img2img results when that benchmark is part of `make bench`

Add a version-over-version comparison against the measurements in `BENCHMARKS.md` at the latest published Malina tag before this work. Identify both Malina versions, native-library releases, measurement dates, and the baseline Git tag. For each matching workload, show previous/current seconds per image, the absolute time difference, percentage time change calculated from unrounded `ns/op`, and changes in `B/op` and `allocs/op`. Define negative time change as faster and positive as slower.

Compare like-for-like model, shape, steps, host, backend, and benchmark methodology; disclose toolchain or configuration differences. Mark unmatched workloads as not comparable rather than calculating misleading deltas. Preserve all recorded repeats and outliers instead of selecting the baseline that makes the upgrade look best. Describe single-sample differences as observations, not statistically established speedups or regressions. Append each upgrade's comparison to the document's comparison history without removing earlier comparisons. If the baseline has no measurements, state that a comparison is unavailable and establish the current measurements as the future baseline.

Keep or improve exact reproduction instructions. Never change only the
stable-diffusion.cpp version label while retaining measurements produced by
the previous library.

## Malina release version

Set Malina's reported version to <MALINA_VERSION> without the leading `v` in
`version.go`.

Do not create or update `version_test.go`; testing a release constant directly
does not provide useful behavior coverage.

Do not create, move, force-update, or push a Git tag without explicit
approval.

## Verification

After all changes, run:

    gofmt -s -w <changed Go files>
    go vet ./...
    staticcheck ./...
    go build ./...
    go test ./...
    gopls check <changed Go files>
    git diff --check

Confirm `pkg/download/library_manifest.json` is tracked in the final diff, its
tag equals `pkg/download.DefaultSDVersion`, and it contains no metadata or file
hashes carried over from the previous release.

Confirm the uncached `make test-all` run covered every catalog bundle and `make bench-all` completed. A passing hosted matrix alone does not validate a release.

Do not suppress diagnostics. Report failed checks, skipped tests, missing
models, unavailable platform hardware, and any validation that could not be
performed locally.

## Release notes

Produce Markdown release notes for <MALINA_VERSION> using the latest published
Malina tag before this work as the baseline. Summarize the complete changes
since that tag, not merely the immediately preceding commit.

Before drafting, read `.prompts/release.md` and use its release-note template
as the required structure. Preserve its headings and order, replace every
placeholder, and write `None` for a section with no applicable changes rather
than omitting the section. Derive authors, contributors, and commit statistics
from Git. Include relevant uncommitted worktree changes made by this upgrade in
the content and category counts, but do not count uncommitted work as a commit
or invent contributor attribution.

Include, when applicable:

- the stable-diffusion.cpp upgrade
- platform artifact and installer changes
- FFI/API/ABI changes or explicit compatibility confirmation
- memory-ownership changes
- dependency upgrades
- model-backed functional test results
- benchmark results
- regression coverage
- Malina version reporting
- public API compatibility or breaking changes
- upgrade commands
- a full changelog URL

Use this upgrade command:

    go install github.com/ardanlabs/malina@<MALINA_VERSION>
    malina install -u -lib ./lib

Copy the final Markdown release notes into the macOS clipboard with `pbcopy`
when available and verify the clipboard heading. If `pbcopy` is unavailable,
write the notes to a clearly identified temporary Markdown file and report its
path.

## Final report

Summarize:

- files changed
- upstream commit comparison and whether FFI changes were required
- changed public API, if any
- newly added upstream API surface, what Malina exposed, and what remained
  intentionally unbound with reasons
- target artifacts validated and any platform limitations
- installed local library path and release
- real model-generation tests and skipped fixtures
- benchmark highlights
- verification results
- release/tag state
- where the release notes were placed
