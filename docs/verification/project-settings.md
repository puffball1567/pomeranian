# Explicit project-settings verification

Date: 2026-11-22. Compiler distribution version: **0.1.0-dev**.
This record verifies version-1 project JSON in the hosted Linux x86_64 native
CLI. Language/KIR capability inventories are unchanged.

## Implemented configuration boundary

The new `internal/projectconfig` loader validates version, target, exact field
names, duplicate keys, nulls, bounded input size/nesting, scalar-owner capacity
and deadlines. Project resolution into native options is separate from parsing,
source compilation and execution. Both `build` and `run` use that shared path.
No project is selected by directory placement or an implicit filename search.

File/directory values resolve against the configuration file. CLI overrides
remain caller-relative; explicit zero values and explicit empty catalog
selection are preserved. Scalar precedence is CLI > project > default/env,
while project search/link lists precede CLI additions. Run ignores the persistent
output and retains its private checked build. The selected configuration is
protected from output replacement, including aliases.

Go tests cover malformed/ambiguous JSON, unknown and case-variant fields,
duplicates at root/tools levels, explicit nulls, unsupported versions/targets,
invalid capacity/duration/type, oversized/deep inputs, file symlinks and path
resolution. CLI tests cover scalar overrides, list ordering, explicit zero,
entry defaults, source overrides, help without file reads, rejected empty
explicit selections, and program arguments after `--`. A native-build fixture
also protects a hard-linked supplementary input. No deliberately invalid
native control is compiled or executed.

Focused Go support/CLI regressions and vet pass. Capability-report tests pass
in **32.939 seconds**. The fast CI package selection now includes the project
loader; first hosted execution is still pending.

## Configured native results

The [project matrix](../../scripts/verify-project.py) runs three committed
programs through the public CLI from a working directory separate from the
configuration. Their exact results match
[independently handwritten Go](../../examples/native-build/reference.go).
The selected project directory and run scratch contain spaces. Projects select
Kenbi through a relative tool path, superseding an intentionally unavailable
environment default. Native binding catalogs, include/library paths and `-l m`
are resolved from the project directory.

Each program uses a configured **8-slot scalar-owner capacity** and O0/O2
compilation, with explicit CLI O2 overriding configured O0. This is not a
total-heap bound or an exhaustion/real-time test.

| Program | Direct O0/O2 | Project run O0/O2 | Full Valgrind O0/O2 | ASan+UBSan O0/O2 | Modeled / verified |
| --- | --- | --- | --- | --- | ---: |
| Fixed-array sum | pass, `42` | pass, `42` | pass | pass | 0 / 0 |
| Source modules | pass, `42` | pass, `42` | pass | pass | 0 / 0 |
| Native owning string arrays | pass, `42` | pass, `42` | pass | pass | 6 / 6 |

The project matrix has **24 primary native executions**. Three additional
executions verify a distinct CLI source override (`73`, matching Go), a direct
source invocation that ignores an invalid local `pomec.json` (`42`), and the
[committed 64-slot quickstart project](../../examples/projects/quickstart/pomec.json)
(`42`). Thus the configured-project matrix has **27 native executions**.

All **6 configured full-Valgrind runs** report **0 errors / 0 bytes / 0 blocks
at exit**. Each pure-source case has 2 allocations / 2 frees / 76,800 allocated
bytes at each optimization level; the owning case has 3 / 3 / 76,864. Separately
gated configured public C++ output passes all six ASan/UBSan runs. Project
builds/runs still perform fresh static positive controls and affirmative
file-wide ownership/bounds/initialization checks before native compilation.
Zero modeled counts are distinct from scope coverage; the native header
independently has 23 modeled/verified functions.

CLI output overrides create their executable in the caller directory. Project
run leaves the configured persistent binary unchanged and removes all run
scratch. Unknown, duplicate, null-bound and unsupported-target projects fail
both build and run with project-validation diagnostics. A configuration with an
executable mode and non-JSON filename cannot overwrite itself as output. These
failures preserve the previous successful binary; no build staging remains.
Machine-readable [project results](project-settings.json) retain the matrix,
identities, override checks and rejection categories without private paths.

## Complementary regressions and safety scope

The same driver passes the existing [native build/run matrix](project-native-regression.json):
**26 native executions**, including eight public runs, standard-input forwarding,
normal status 7 and failed-run cleanup. Its six full-Valgrind checks are also
clean and its six ASan/UBSan checks pass. Across both matrices there are
**53 native executions / 12 clean full-Valgrind checks / 12 passing ASan+UBSan
executions**. ASan leak detection is disabled; LSan is not run and receives no
new leak-free credit. These small workloads are not an overall-language safety
or performance benchmark.

Kenbi is freshly built from committed revision
**976432d3064360050e8a3bfca5d5b001327be9aa**. The **397 C++ frontend source/header
inputs** and frontend executable digest match the prior checked build and the
[complete current-checker frontend gate](run-command.md). No frontend C++
implementation changes or another C++ frontend compilation are required by this
CLI/configuration change. Reviewed native lifetime/effect contracts retain their
existing assumptions.

## Retained development artifacts

The development driver/frontend pair is retained in `build/pomec-project/`.
This is not a new bootstrap manifest, approved source snapshot or public release.
Current compiler/support inventory: **1282 files**, SHA256
`a8f6554d2b5808b5957033dd0535ccb65126fbe4ae706abaab62e3bdcd169e00`. The fingerprint hashes sorted relative UTF-8 paths,
a NUL, file bytes and another NUL for production `.go`, `.cpp`, `.hpp` files
under `frontend/cpp`, `internal`, `kir`, `tools`, plus module files. It excludes
Go tests and does not describe the full external toolchain or native headers.

| Tool/artifact | SHA256 |
| --- | --- |
| pomec | `b1da904bab12e441214cd7aa25a239e87f2c975bd63f915bdc7f7137810e4ffa` |
| frontend | `48d2804c37d127318dbbe122718befb5185a5a50154bee47109b65b34a008d78` |
| kenbi | `c692e6f188d49320c1926b84d07b50f7ad6256194ec61f309903e2b68b024632` |
| bindings | `2d380c83189177b0cdba8b0c035116ed50e5f43af195af966aff305873a2374a` |
| go | `21350e85bd5155dbfc55f3156a92c7e7101839ee8ac66df4416fa029dcce5abc` |
| cxx | `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589` |

Hashes identify the selected artifacts and inputs, not signed authenticity.
Follow [project files](../project-files.md) to reproduce settings and validation
commands. The [release checklist](../release-v0.1.md) retains licensing, public
Kenbi availability, hosted CI, final source/notice review and publication work.

## Temporary artifacts

After all verification processes completed, task-owned checker/dependency copies,
Go/Nim caches, native outputs, generated test projects and raw logs were removed:
**3,288 files / 267 directories / 194,584,576 allocated bytes
(185.57 MiB)** across unique inodes, including directories.
The retained development pair under `build/pomec-project/` and previous checked
artifacts remain. Unrelated temporary files were preserved.
