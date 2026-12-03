# Hosted native-build verification

Date: 2026-11-22. Compiler distribution version: **0.1.0-dev**.
This record verifies the new `pomec build` path for the initial Linux x86_64
hosted profile. It does not change language-capability completion counts or
announce a public release.

## Implemented path and failure policy

The canonical command now performs source generation, KIR validation, mandatory
Kenbi checking and native compilation/linking. Option parsing, native build
orchestration and output validation are separate feature files/packages.
The default source-generation interface and legacy entrypoints remain available.

Static controls must detect double release, unchecked indexing and uninitialized
use before the generated unit is accepted. Ownership, bounds and initialization
must all be in file mode, with no findings or unsafe vouches. Native compilation
is never invoked after a failed gate. Generated C++ hashes are checked around
verification and compilation. Only an accepted ELF64 x86_64 executable/PIE can
be published, after successful compilation. The command never runs that binary.

Go tests exercise **16 failure variants**, including missing controls/scope,
disabled checking, findings, vouches, malformed reports, source changes during
checking/compilation, compiler failure, invalid/missing output and deadline.
All preserve the previous executable and remove staging. Seven additional
precondition cases protect source/tool aliases, symlinks, directories and
nonexecutable output, and reject missing checkers or canceled requests before
children start. Header-only output-validation fixtures are data and are never
executed as native programs. No deliberately invalid native control is compiled
or executed.

Focused Go support/CLI regressions, the new package tests and Go vet pass.
Capability-report tests pass in **37.863 seconds**. The fast Go CI definition
includes the new packages; a first hosted CI run remains pending.

## Independent result and memory matrix

The reproducible [script](../../scripts/verify-native-build.py) uses
[independently handwritten Go](../../examples/native-build/reference.go) for
fixed-array accumulation, a point value/method plus function composition, and
string-array snapshot/replacement logic. Each Go result is `42`.

The public build command creates each of three examples at **O0 and O2**:
**6 checked native builds**. Every build performs a fresh static-control and
single-translation-unit Kenbi gate before invoking Clang. The build matrix
exercises filename-first options, paths containing spaces, repeated search
options at unit level, native include/library paths and `-l m`, and replacement
of a previous successful executable.

All **18 native executions** match their Go reference output:

| Example | Native O0/O2 | Full Valgrind O0/O2 | ASan+UBSan O0/O2 | Generated modeled / verified |
| --- | --- | --- | --- | ---: |
| Fixed-array sum | pass | pass | pass | 0 / 0 |
| Source modules | pass | pass | pass | 0 / 0 |
| Native string arrays | pass | pass | pass | 6 / 6 |

The ASan/UBSan variants compile separately gated public C++ output; they are not
instrumented production outputs of `pomec build`. Generated C++ for all three
examples has the same hash as [the preceding command record](pomec-command.json).
The native API header is independently checked: **37 reported functions /
23 modeled / 23 verified**, all three axes enabled. Zero modeled counts for
pure examples are distinct from their affirmative file-wide scope.

All **6 full-Valgrind runs** report **zero errors / zero bytes / zero blocks
at exit**. At each optimization level, each pure example has **2 allocations /
2 frees / 76,800 allocated bytes**; the native-owner example has **3 / 3 /
76,864**, including its 64-byte owner payload. No ASan/UBSan diagnostic occurs.
ASan leak detection is disabled, and this matrix does not run LSan. No new
LSan leak-free evidence or runtime performance measurement is claimed.

Real public-command rejection checks also confirm that invalid source and a
missing Kenbi leave an existing executable unchanged. The script finds no
leaked native-build staging and removes its own scratch directory. Machine
results retain [outputs, scope, hashes and memory summaries](native-build.json).
Reviewed native lifetime/effect contracts remain external assumptions; linking
a prebuilt library does not verify its implementation.

## Development artifacts and identity

The retained development driver is `build/pomec-native/pomec`, paired with
`build/pomec-native/pomeranian-frontend`. The **397 C++ frontend source/header
inputs** and frontend binary digest were compared with the previous checked
bundle before reuse. No frontend C++ implementation changed or was recompiled
in this run. Fresh Kenbi is built from committed revision
**fa2aa400422643593f09070c6cf9f200788c5216** and used for all new generated-code
checks. This is a development driver build, not a new bootstrap manifest or
approved source-distribution candidate.

The current compiler/support input fingerprint covers **1274 files** with
SHA256 `255d4ec5fe1f12bab8e6ae2f239aec5c0cbfaccb918f1659bd3cf5345ef95f1e`. It hashes sorted relative UTF-8 paths, a NUL, file
bytes and another NUL across production `.go`, `.cpp`, `.hpp` inputs in
`frontend/cpp`, `internal`, `kir`, `tools`, plus module files. It excludes Go
tests and does not attest to external headers or the full toolchain.

| Tool/artifact | SHA256 |
| --- | --- |
| pomec | `cb0194cbd75c6624e1a119cf52695bbb74a7921435c9c5f43dd8a5a0c0abc5dc` |
| frontend | `48d2804c37d127318dbbe122718befb5185a5a50154bee47109b65b34a008d78` |
| kenbi | `6b8bb5a50415551469ea608b05a0c251feddcd9c2944ec31dfd5deeca4048ea4` |
| cxx | `31925065812631303cf9af9a30b2f56427d2102667a87a9fb4ba03a306104589` |
| go | `21350e85bd5155dbfc55f3156a92c7e7101839ee8ac66df4416fa029dcce5abc` |
| bindings | `2d380c83189177b0cdba8b0c035116ed50e5f43af195af966aff305873a2374a` |

Tools: Linux x86_64, Go **1.26.10**, Clang **14.0.0** with libstdc++,
Nim **2.2.10** for Kenbi and Valgrind **3.18.1**. Hashes identify the selected
inputs/artifacts; these local records are not signed attestations.

## Reproduction

Follow [native build](../native-build.md) to build the compiler bundle and run
the public matrix. For the retained development driver:

```sh
build/pomec-native/pomec build -kenbi "<path-to-kenbi>" \
  -o build/main examples/quickstart/main.kirsrc
./build/main
```

The [release checklist](../release-v0.1.md) retains licensing, hosted CI, public
Kenbi availability, final source/notice review and publication requirements.

## Temporary artifacts

After all verification processes completed, the task-owned checker/dependency
copies, Go/Nim caches, compiler outputs and raw logs were removed:
**3,323 files / 267 directories / 187,441,152 allocated bytes
(178.76 MiB)** across unique inodes, including directories.
The retained development driver/frontend and previous checked artifacts remain;
unrelated temporary files were preserved.
