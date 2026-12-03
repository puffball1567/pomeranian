# Fixed-array rest inference verification

Date: 2026-11-09.

This records the [fixed-array rest profile](../cpp-fixed-rest.md). Production
changes are limited to `frontend/cpp/rest_inference.cpp` and
`frontend/cpp/rest_overloads.cpp`. Fixed spreads contribute exact element types
and can select non-generic rest overloads by that same type. Checked operands
are retained for ordinary packing. KIR schema, backend emitters and allocator
policy are unchanged.

## Corpus and independent model

Five source modules form a star-reexport diamond around shared generic
functions, a module arrow and twelve rest overloads. Twelve concrete wrappers
also exercise static/local calls, explicit saved specializations and generic
forwarding. The matrix compares **64 input pairs × twelve families**: eight
fixed integer widths, bool, float32/float64 and owning byte strings. Every
family returns **thirteen complete owning arrays and two scalar metrics**.
This is **9,984 array results** (`64×12×13`) and **1,536 scalar metrics**
(`64×12×2`) per executed mode. These are serialized observations, not unique
API goals or a language coverage percentage. Float copies retain exact bits;
strings serialize every byte, including NUL and multibyte/heap-backed values.

The handwritten Go model constructs actual fixed arrays and clones their
slice views into independent results. It explicitly models mixed fixed/dynamic
spreads and changed copies. Expected values do not parse generated C++ or use
KIR. Cases include inferred fixed spreads, typed empty producers, empty literal
neighbors, overrides of default type arguments, fixed-producing generic calls,
concrete saved references and independent mutations. Canonical KIR round trips
must match, with no frontend rest/spread/checked-value markers remaining.

A separate handwritten Go trace model compares successive traces **4123**,
**412346** and **412346238**, followed by complete pack lengths/values. Empty
fixed producers still execute once before later ordinary operands. Free and
static overloads select the exact integer element type. Nested fixed owning
strings, records with dynamic arrays and callback arrays retain copy behavior.
Typed empty callback arrays are also packed. A separate C++ client calls both
an exported scalar wrapper and its C ABI counterpart across all 64 pairs,
comparing uint64 `x+y` with Go, including wraparound. Its private implementation
uses generic packs, typed-zero free overload selection and an instance rest
overload. Private vectors/templates do not enter either public header.

Seventeen invalid source graphs cover missing type evidence, conflicting
fixed element types, wrong explicit arguments, signed constraints, mixed
scalar/spread operands, non-array spreads, ambiguous overloads, missing fixed
slots, unproved symbolic zero-length storage and fixed/rest ambiguity. Compiler
memory tests include the valid five-module program plus these 17 normal
failures. Invalid native programs are never compiled or executed. Existing
rest, arrow, generic and overload rejection suites retain the remaining limits;
three former fixed-spread rejections are updated to genuinely mismatched types.
Empty and nonempty packs remain rejected by the strict freestanding profile.

## Static and runtime verification

Fresh current-source Kenbi checks **165 translation units / 549 reported
function-name entries** before native compilation. Ownership, bounds and
initialization must all report `mode=file`, with zero findings and no unsafe
vouches. Static-only controls must detect double-free, unchecked indexing and
uninitialized reads. Integration units receive the same three mandatory axes
before compilation. Zero modeled memory functions is not an allocation count
or a proof of every possible path.

Generated programs run with Clang O0/O2 + UBSan, GCC + UBSan where selected,
ASan/UBSan and full Valgrind. Full Valgrind uses `--leak-check=full
--show-leak-kinds=all --errors-for-leak-kinds=all --error-exitcode=99`.
ASan halts on errors with integrated leak detection disabled. Independent LSan
controls determine whether its runtime is usable; skipped controls receive no
leak-free credit. No concurrent application workload or TSan result is added.
Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10,
Linux amd64. Group times include checking and compilation and are not runtime
benchmarks.

## Executed results

Eight feature groups pass in the grouped run; the legacy declaration group
passes in a focused follow-up after replacing a former unsupported fixed-spread
case with a conflicting-type rejection. The initial grouped invocation reported
that obsolete negative assertion as a failure; it is not counted as an all-pass
package run. No production change was needed after that invocation. The accepted
results below combine the unchanged feature groups and the corrected legacy
checks; the entire repository suite was not rerun.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| 64 pairs × twelve families, thirteen arrays/two metrics per family | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 49.07s |
| Empty/fixed producers and exact free/static overload traces | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 8.04s |
| Nested fixed strings, records and callbacks | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 12.72s |
| CLI example, result 42 | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 6.10s |
| Separate C++/C ABI clients, 64 × two scalar results | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 8.69s |
| Prior rest/arrow/generic/overload declarations | Positive/negative checking and source transport, focused follow-up | 0.45s |
| 17 invalid source graphs | Ordinary rejection with no native output | 0.05s |
| Empty/nonempty freestanding packs | Rejection before native output | 0.01s |
| Compiler, 18 source graphs | ASan/UBSan and full Valgrind | 254.85s |

All **18 ASan/UBSan** and **18 full Valgrind** compiler cases match ordinary
baseline KIR output or diagnostics. Invalid sources exit normally with status
1. The ASan group takes **228.94s**, including a fresh instrumented compiler
build, and full Valgrind takes **25.69s**. All executed native memory checks
pass with no reported errors. Three LSan groups skip after independent controls
report ptrace incompatibility and receive no leak-free credit.

Progress/evidence/generated-document and source-driver tests pass; reporting
takes **12.765s**, with the two source-driver packages cached in the final
check. Scoped Go vet passes for KIR, reporting and the source drivers. The
legacy follow-up includes another fresh whole-frontend Kenbi gate and completes
in **95.762s**, including that gate. These times include verification overhead,
not just application execution.

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
All **21** Nim/nimble CLI files, including working-tree contents, match both
the copied build sources and the current checker project. The ordinary
frontend snapshot matches all **295** current C++ source/header files. Source,
compiler, flags and binary hashes must match before that temporary snapshot
can be reused, after a fresh whole-frontend gate. Instrumented builds do not
reuse the ordinary executable. Inventory hashes use sorted project-relative
paths and SHA256 values as sorted, two-space JSON without a trailing newline.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `d069e27ec14b2053aa28b57bdf5f46ae9e513d23f28e9d74a88267e70aaa0a76` |
| Frontend source inventory | `8ca91ea11f1f4ea7d5ed0c3a280bd7b35860ca2c98fefa2544f5ed2ddd3673c1` |
| Ordinary frontend executable | `a954ad265fef8b04f4450dac255297ff3fb160662a59b5c3b1a3faa008db6e3e` |

## Progress accounting

The mixed source plan remains **2 supported / 46 partial / 0 pending**, with
**48/48** having usable scope and **2/48** fully supported goals. Selected
low-level correspondence remains **6 supported / 22 partial / 9 pending**,
with **28/37** having usable scope; all **18** managed families remain partial.
This extends usable function/generic/array/module/rest scope without changing
goal statuses or denominators. The version-2 goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These checklists do not measure the complete C++ language, TS/npm APIs or
remaining engineering effort.

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendFixedRest.*$' -count=1 -v -timeout=25m
```

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused verification.

## Temporary artifact cleanup

After all test processes completed, the task-owned checker sources/executable,
Nim cache, ordinary frontend snapshot, Go build cache, manifests and temporary
logs were removed: **3,276 files / 355,094,673 logical bytes**. The locator was
also removed. Per-test generated programs and compiler directories are cleaned
by the harness. No persistent application/compiler cache is introduced.
