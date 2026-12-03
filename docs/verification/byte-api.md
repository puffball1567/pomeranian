# Byte-conversion API verification

Date: 2026-11-10.

This records the [method and standard-function profile](../cpp-byte-api.md).
Production changes add `toBytes`/`toByteString` method normalization and the
two ordinary `std/text` source wrappers. The wrappers have a separate C++ file
with header/registry/CMake registration. The existing hexadecimal output builder also uses reserved range/append
traversal instead of indexing a templated result field. KIR opcodes, schema,
allocator policy and native public buffer signatures are unchanged.

## Corpus and independent model

A four-file source reexport diamond imports `std/text`. A **320-input** matrix
compares methods, standard exports and typed function values. Each input
produces **six complete byte arrays, seven complete strings and two metrics**:
**1,920 arrays**, **2,240 strings** and **640 scalar metrics** per executed mode.
These are serialized observations, not unique API goals or language coverage.

The handwritten Go model uses real byte-slice/string conversions and explicit
independent copies. It changes the first byte of a clone while retaining the
original and compares every byte, including fixed-array zero/255 values and
empty results. Cases include every singleton byte, NUL, invalid UTF-8, multibyte
strings, heap-backed values, deterministic random payloads and 4095/4096/4097,
8192 and 65536-byte inputs. Method chains and literal selectors retain complete
values. KIR encode/decode must be canonical, and the retained Go emitter must
reject the owning values.

A separate handwritten Go trace model compares **1**, **12** and **121212**,
then five complete length/byte observations. Method receivers and ordinary
standard-function arguments run once; discarded method conversions still run
their producer. Separate composition checks cover imported callbacks, record
function fields, saved/aliased/captured standard functions, typed empty fixed
arrays and ordinary local-name shadowing. Extension and record-field precedence
are checked with concrete result 42. A CLI example and separate C++/scalar C ABI
clients exercise normal use, with 64 input pairs × two complete uint64 client
results compared against handwritten Go, including wrapping arithmetic.

Twenty-two invalid source graphs cover arity, explicit type arguments, wrong
byte element types, unsupported saved/optional builtin methods, dynamic property
names, conflicting output types, wrong standard-function signatures, mismatched
extensions and allocating globals. The compiler memory corpus contains the
valid source diamond plus these 22 normal failures. Additional checks retain
prior standard-text rejection cases and reject allocating byte methods/imports
under the freestanding profile. Invalid native programs are never compiled or
executed.

The reporting tests derive all **22** `std/text` exports from its five source
fragments, including codec families. They check corresponding evidence links,
unchanged goal statuses and exact CMake/source inventory agreement.

The hexadecimal builder is additionally compared against Go `encoding/hex`
with every possible two-byte decoder input, case mixtures, long values and
malformed prefixes/tails. Five complete string results and five flags compare
methods, standard functions and round trips. Invalid decoding must return an
empty value even if Go's decoder reports a partially decoded prefix.

## Verification policy

A fresh current-source Kenbi build precedes native compilation. Static-only
positive controls must detect double-free, unchecked indexing and uninitialized
reads. All frontend implementation units and generated integration units require
ownership, bounds and initialization file-wide, zero findings and no unsafe
vouches. Modeled memory-function counters are not allocation counts or proofs
of every possible path.

Generated programs run selected Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan
and full Valgrind checks. Compiler checks compare exact baseline KIR output or
diagnostics under ASan/UBSan and full Valgrind; invalid sources must exit
normally with status 1. Full Valgrind uses `--leak-check=full
--show-leak-kinds=all --errors-for-leak-kinds=all --error-exitcode=99`.
ASan integrated leak detection is disabled. LSan requires an independent usable
runtime control; skipped controls receive no leak-free credit. No concurrent
workload or TSan result is introduced.

## Executed results

The final application/rejection batch passes **eight top-level groups** in
**162.826s**, including a fresh whole-frontend Kenbi gate. The unchanged
C++ frontend's compiler-memory group is retained from the earlier grouped run;
all 23 graphs pass both active tools. That earlier invocation is not recorded
as an all-pass package run: it exposed raw-stdin import fixtures and the
hexadecimal helper's unverifiable result indexing. The fixtures now use source
files and the final application batch uses the range-based hexadecimal builder.
No C++ frontend source changed between those runs. The entire repository suite
was not rerun.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| 320 byte-conversion inputs, six arrays/seven strings/two metrics each | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 12.42s |
| 65,967 hex inputs, five strings/five flags each | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 13.87s |
| Method and standard-function producer traces | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 7.78s |
| Callback/record/captured function values and local-name shadowing | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 9.45s |
| Declared extension and record-field priority | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 5.47s |
| CLI example, result 42 | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 7.54s |
| Separate C++ client and scalar C ABI calls, 64 × two results | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 8.59s |
| Invalid byte APIs, prior text and freestanding declarations | Ordinary rejection without native output | 0.22s |
| Compiler, 23 graphs | ASan/UBSan and full Valgrind | 285.57s |

The hex corpus compares **329,835 complete strings** and **329,835 flags** per
executed mode. All **23 ASan/UBSan** and **23 full Valgrind** compiler cases
match ordinary baseline KIR output or diagnostics; invalid sources exit normally
with status 1. The ASan group takes **248.54s**, including a fresh instrumented
compiler build, and its Valgrind group takes **36.77s**. All executed native
memory checks pass with no reported errors. Four accepted LSan groups, counting
the compiler group, skip after independent ptrace controls and receive no
leak-free credit. Group times include checking and compilation, not just
application execution.

Fresh current-source Kenbi checks **166 translation units / 550 reported
function-name entries**, with ownership, bounds and initialization all
`mode=file`, no findings and no unsafe vouches. The standard-module additions
also pass the CMake inventory check. KIR hex contract/staging tests pass in
**0.006s**. Scoped Go vet passes for KIR, reporting and the source drivers.

Progress/evidence/generated-document tests pass in **11.979s**, with source
compiler and CLI packages cached in the final check. Source-derived method
inventories contain **38 array**, **eight Map** and **32 string** spellings,
including algorithm delegates. These are bounded source API counts, not a C++
syntax percentage.

## Source provenance

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10,
Linux amd64. Checker base revision:
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. All **21** Nim/nimble CLI files,
including working-tree contents, match the copied build sources and current
checker project. The ordinary frontend snapshot matches all **296** current
C++ source/header files. Source, compiler, flags and binary hashes must match
before reuse, after a fresh whole-frontend gate. Instrumented builds never
reuse the ordinary executable. Inventory hashes use sorted project-relative
paths and SHA256 values as sorted, two-space JSON without a trailing newline.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `4a446c4e09b4ec21519e0c5c64eb5f44dacce982129bb2420b525b2a37ad337a` |
| Frontend source inventory | `5bebbad5eda24781e62c4e2e7c35a0a880187976aae21f6c34388d34eed7aa20` |
| Ordinary frontend executable | `f99a85358a093bdc558e78da22b5f37988debff8ddd349ebe653b6e78e98b48f` |
| KIR hexadecimal builder | `d9ea73db90b42496eb5b5281ff84c3b37f0a4f2bfb97fd615499214d7983c5b0` |

## Progress accounting

The mixed source plan remains **2 supported / 46 partial / 0 pending**, with
**48/48** having usable scope and **2/48** fully supported. Selected low-level
correspondence remains **6 supported / 22 partial / 9 pending**, with **28/37**
having usable scope; all **18** managed families remain partial. Existing string,
array, function-value, method, module and standard-library scopes expand without
changing statuses or denominators. The version-2 goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These checklists are not complete C++/TS/npm coverage or remaining-effort
estimates. The new spellings reuse backend capabilities rather than adding a
new native-language construct.

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendByteAPI.*$' -count=1 -v -timeout=25m
```

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused verification.

## Temporary artifact cleanup

After all test processes completed, task-owned checker sources/executable,
Nim cache, ordinary frontend snapshot, Go build cache, manifests, generated
inspection units and temporary logs were removed: **3,377 files /
358,727,292 logical bytes**. The locator was also removed. Per-test generated
programs and compiler directories are cleaned by the harness. No persistent
application/compiler cache is introduced.
