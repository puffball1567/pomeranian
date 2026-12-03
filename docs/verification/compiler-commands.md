# Compiler command verification

Date: 2026-11-22. Compiler distribution version: **0.1.0-dev**.
Profile: hosted Linux x86_64. This increment adds CLI operations; language and
KIR capability inventories are unchanged.

## Command behavior

The [public command matrix](../../scripts/verify-compiler-commands.py) passes
with the retained development driver. Its [machine-readable results](compiler-commands.json)
identify the examples, verification script and selected tools.

- `check` accepts three program entries (fixed-array sum, source modules,
  native owning string arrays) and an exported library root. Program checks use
  projects with a missing library directory and an unavailable link library,
  proving the check does not require a link step. Stdout and scratch are empty,
  and an existing configured executable remains unchanged.
- Six C++/KIR artifacts (three programs, two formats) match the legacy source
  interface byte for byte. Explicit file output and `-o -` stdout output match.
- Library implementation, C++ header and C ABI header emission succeeds. A
  separately compiled C++ client uses both headers and returns `42`, matching
  [independently handwritten Go](../../examples/native-build/reference.go).
- Entry source, project, catalog and known native header replacement attempts
  fail without changing their contents. Invalid source fails `check` and
  `emit`; the previous emitted artifact remains intact with no staging leak.
- Command-specific help for build/run/check/emit/version and both version
  aliases work with an empty PATH, without loading native tools.

Focused Go tests additionally cover hard-linked inputs, output symlinks,
executables/directories, source extensions, cancellation, phase ordering,
missing positive-control evidence, checker findings and generated-source
mutation. Rejected static controls are never compiled or executed. Shared
CLI/project tests cover explicit booleans, source profiles and settings
precedence. Go regressions for the CLI, source compiler, native build/run,
bootstrap, bundle, distribution and capability reports pass; `go vet` passes.
The capability-report test takes **20.755 seconds**. Python AST validation and
Go formatting checks pass.

## Static checks and native regressions

`check` and `build` share checked generation. Before Clang syntax analysis or
compilation, Kenbi positive controls must pass and generated units must report
file-wide ownership, bounds and initialization checks with no findings or
vouches. C++ standard, optimization selection and explicit include paths are
shared with the native compiler. `emit` remains source generation: analysis
opt-in comments are not a certificate; required annotated import obligations
still apply.

The separately gated library implementation/client report 22/1 function
entries respectively, with zero modeled/verified memory functions. The native
header reports 37 function entries and **23 modeled / 23 verified** functions.
All require affirmative scope for the three axes. Modeled counters and
file-wide scope are distinct.

The unchanged [project matrix](../../scripts/verify-project.py) also passes
with this driver; [results](commands-project-regression.json) record **27 native
executions** including source/output overrides and explicit project selection.
Each of the three primary programs matches handwritten Go at O0/O2 through
build/run, full Valgrind and ASan+UBSan.

| Program | Full Valgrind O0/O2 | ASan+UBSan O0/O2 | Modeled / verified |
| --- | --- | --- | ---: |
| Fixed-array sum | pass | pass | 0 / 0 |
| Source modules | pass | pass | 0 / 0 |
| Native owning string arrays | pass | pass | 6 / 6 |

All **6 full-Valgrind runs** report **0 errors / 0 bytes / 0 blocks at exit**.
The pure-source cases have 2 allocations / 2 frees / 76,800 allocated bytes;
the owning case has 3 / 3 / 76,864, at both optimization levels. All **6
ASan+UBSan executions** pass. With the library/client test there are **28 native
executions** in this increment. ASan leak detection is disabled; LSan is not
run and receives no additional leak-free credit. No deliberate native crash
test is used. These workloads do not establish whole-language safety or
performance.

Kenbi is freshly built in release mode from revision
**976432d3064360050e8a3bfca5d5b001327be9aa**. The **397 frontend C++ source/header
inputs** and frontend executable match the prior checked build and
[current-checker frontend gate](run-command.md). No frontend C++ implementation
changes or new frontend compilation are part of this CLI increment. Native
lifetime/effect contracts retain their reviewed assumptions.

## Retained artifacts and reproduction

The development pair is retained in `build/pomec-commands/`. The driver rebuilt
from current source has exactly the same SHA256 as the tested driver. The
frontend is the reused checked executable, not a new bootstrap build. Current
production compiler/support inventory: **1291 files**, SHA256
`830f7dbb6affd53ece392db536fd7ca7189818b064984ad528a8d52e9e2ed8d5`.
The fingerprint hashes sorted relative UTF-8 paths, a NUL, file contents and
another NUL for production `.go`, `.cpp`, `.hpp` files under `frontend/cpp`,
`internal`, `kir`, `tools`, plus existing module files; Go tests are excluded.
It does not describe the full external toolchain or native include graph.

| Tool/artifact | SHA256 |
| --- | --- |
| pomec | `2ca66bb5ece63a51d7ca40dd84c9f188ce9d69c5166c3a07c91b67d513774e97` |
| frontend | `48d2804c37d127318dbbe122718befb5185a5a50154bee47109b65b34a008d78` |
| kenbi | `fc16a6fd63d2b59ba67dacdef80b983b39092a05b7bcd36b0b34f4edd40dfbe6` |
| bindings | `2d380c83189177b0cdba8b0c035116ed50e5f43af195af966aff305873a2374a` |
| go | `21350e85bd5155dbfc55f3156a92c7e7101839ee8ac66df4416fa029dcce5abc` |
| cxx | `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589` |

Hashes identify inputs/artifacts, not signed authenticity. Follow the
[command guide](../compiler-commands.md#verification) and
[project guide](../project-files.md#verification) for reproduction. This record
does not constitute a public release, new bootstrap manifest or hosted CI
result. The [release checklist](../release-v0.1.md) retains the outstanding
licensing, source/notice review, public dependency and publication requirements.

## Temporary artifacts

After verification processes finished, the isolated task scratch tree was
removed: **3,571 regular files / 267 directories / 203,456,512 allocated
bytes**. This includes temporary checker sources/builds, Go/Nim caches, logs
and test artifacts. The recorded JSON and development driver/frontend pair
remain available; earlier checked bundles are preserved.
