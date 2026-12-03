# Owning string/byte-array verification

Date: 2026-11-09.

This records the [runtime-sized byte conversion profile](../cpp-dynamic-bytes.md).
Production changes connect the extent-free intrinsic in `frontend/cpp/check.cpp`,
check fixed/owning byte storage in `frontend/cpp/strings.cpp`, and extend KIR
validation/emission in `kir/string_bytes.go`. Existing byte conversion opcodes
and schema are retained. Explicit fixed-length conversion and allocator policy
are unchanged.

## Corpus and independent model

Five source modules form a star-reexport diamond around encoding, decoding and
a generic array identity. A **320-input** matrix includes every singleton byte,
NUL, invalid UTF-8, multibyte strings, heap-backed values, deterministic random
bytes and lengths 4095/4096/4097, 8192 and 65536. It compares **five complete byte
arrays, five complete strings and three scalar metrics per input**. That is
**1,600 arrays**, **1,600 strings** and **960 metrics** per executed mode. These
are observations, not unique API goals or language coverage percentages.

The handwritten Go model uses actual string/byte-slice conversions and explicit
clones. It independently changes the first byte, appends to the source, joins a
zero/255 suffix and preserves earlier snapshots. Expected results neither parse
generated C++ nor derive from KIR. Every byte is serialized, not just a length
or checksum. KIR encode/decode must be canonical; retained Go output must reject
the owning values.

A separate handwritten Go trace model checks successive traces **1**, **12**
and **1212**, followed by complete source lengths and high-bit observations.
Both used and discarded conversions evaluate their producer once. Callback
mapping, local record copies, scalar Box read/write observations, class helpers, typed
empty arrays and valid fixed/dynamic round trips are checked separately. The
CLI example checks independent mutation. Separate C++ and scalar C ABI entry
calls compare 64 input pairs × two full uint64 results with handwritten Go,
including wrapping arithmetic. Their private byte conversions do not enter
public headers.

Fifteen invalid source graphs cover arity, non-string inputs, wrong-width,
signed and nested byte arrays, untyped empty inputs, unexpected type arguments,
conflicting fixed/dynamic annotations, Box misuse, unproved generic element
types and allocating module constants. The compiler memory corpus contains the
valid five-module graph plus these 15 normal failures. Invalid native programs
are not compiled or executed. Existing fixed-byte rejection cases and empty
hosted conversions under the freestanding profile are also checked.

KIR contract tests reject malformed metadata, element/result storage and C ABI
escape, require hosted memory, preserve transport and keep Go emission rejected.
These unit tests emit text but do not compile invalid native programs.

## Verification policy

A fresh current-source Kenbi build precedes C++ compilation. Its positive
controls must detect double-free, unchecked indexing and uninitialized reads
without executing those examples. Every frontend implementation unit and
integration unit requires ownership, bounds and initialization file-wide, no
findings and no unsafe vouches. Reported modeled memory-function counts are not
allocation counts or proof of all possible paths.

Native application checks use Clang O0/O2 + UBSan, GCC + UBSan where selected,
ASan/UBSan and full Valgrind. Compiler checks compare exact baseline KIR output
or diagnostics under ASan/UBSan and full Valgrind. Normal invalid-source exits
must return status 1. Full Valgrind uses `--leak-check=full
--show-leak-kinds=all --errors-for-leak-kinds=all --error-exitcode=99`.
ASan integrated leak detection is disabled; independent LSan controls determine
whether that runtime is usable. Skipped controls receive no leak-free credit.
No concurrent workload or TSan result is introduced.

## Executed results

The accepted results combine five groups from the grouped run with a focused
two-group effect/composition replay. The grouped invocation reported a refused
existing snapshot destination and an unsupported aggregate Box in a test fixture;
those two groups were corrected and rerun. It is not recorded as an all-pass
package invocation. The replay retains scalar-only Box payloads and reuses the
source-current ordinary executable after another fresh Kenbi gate. No production
change was needed between that grouped run and the focused replay.

| Workload | Passed checks | Group elapsed |
| --- | --- | ---: |
| 320 full-byte cases, five arrays/five strings/three metrics each | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 11.05s |
| Used/discarded producer traces 1, 12 and 1212 | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 7.21s |
| Callbacks, records, scalar Box observations, classes and fixed/dynamic composition | Clang O0/O2 + UBSan, GCC + UBSan, ASan/UBSan, full Valgrind | 10.38s |
| CLI example, result 42 | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 5.60s |
| Separate C++ client and scalar C ABI calls, 64 × two results | Clang O0/O2 + UBSan, ASan/UBSan, full Valgrind | 8.15s |
| 15 invalid graphs, prior fixed-byte and freestanding declarations | Ordinary rejection without native output | 0.05s |
| Compiler, 16 source graphs | ASan/UBSan and full Valgrind | 229.10s |

All **16 ASan/UBSan** and **16 full Valgrind** compiler cases match ordinary
baseline KIR or diagnostic output. Invalid programs exit normally with status
1. The ASan group takes **209.47s**, including a fresh instrumented build, and
full Valgrind takes **19.46s**. All executed native memory checks pass with no
reported errors. Three LSan groups skip after independent controls report
ptrace incompatibility; no LSan leak-free credit is assigned.

The fresh frontend Kenbi gate checks **165 translation units / 549 reported
function-name entries**, with ownership, bounds and initialization all
`mode=file`, no findings and no unsafe vouches. The focused replay completes
in **106.326s**, including another gate. Group timings include checking and
compilation; they are not runtime benchmarks.

The fixed/dynamic KIR contract and profile tests pass in **0.004s**.
Progress/evidence/generated-document tests pass in **12.946s**, with the source
compiler and CLI packages cached in the final check. Scoped Go vet passes for
KIR, reporting and the source drivers. The entire repository suite was not rerun.

## Source provenance

Toolchain: Clang 14.0.0, GCC 11.4.0, Valgrind 3.18.1 and Go 1.26.10 on
Linux amd64. Checker base revision:
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. All **21** Nim/nimble CLI files,
including working-tree contents, match the copied build sources and current
checker project. The current ordinary frontend snapshot matches all **295**
C++ source/header files. A fresh Kenbi gate precedes snapshot reuse; source,
compiler, flags and binary hashes must match. Instrumented builds never reuse
that ordinary executable.

The snapshot retains the ordinary executable produced by the gated build.
Inventory hashes use sorted project-relative paths and SHA256 values as sorted,
two-space JSON without a trailing newline. No persistent cache or independent
build-attestation claim is introduced.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `0f487f824c3479630ac1bc641ff1479ca123ecac155b6ae513b9c67963c6fb0c` |
| Checker executable | `79c51fbb8c649b15f6842cd7bc2f9c36982fcfd4d3a035f584f919b6bfde3343` |
| Frontend source inventory | `13b4bd1301d5b2d6a95c68ff3ea6c7c588080ded671dd465ed34e4907217bd7f` |
| Ordinary frontend executable | `e574dfb8fe546b502e825831d8457d2be884cbffb9e067a5f9811e257e4be914` |
| KIR byte conversion implementation | `1165c2a3a5f43af61e6c9f4d48eec97233614065040102070720905c7188d74e` |

## Progress accounting

The mixed source plan remains **2 supported / 46 partial / 0 pending**:
**48/48** have usable scope and **2/48** are fully supported. Selected low-level
correspondence remains **6 supported / 22 partial / 9 pending**, with **28/37**
having usable scope. All **18** managed families remain partial. String/dynamic
array scopes expand without changing goal statuses or denominators. The
version-2 goal fingerprint remains
`c8d521cfb30e3c299d0319847ad72aaf54cdbada8dc0d2d2335d4078c797239b`.
These checklists are not C++/TS language or npm coverage, or estimates of
remaining engineering effort.

Reproduce from the project root with a source-current checker:

```sh
KIR_KENBI=<path-to-kenbi-executable> \
  go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendDynamicBytes.*$' -count=1 -v -timeout=25m

go test -buildvcs=false ./kir \
  -run '^Test(StringBytesContract|DynamicStringBytes.*)$' -count=1
```

The existing [full-suite limitations](native-scalars.md#full-suite-limitation)
are not claimed fixed by this focused verification.

## Temporary artifact cleanup

After all test processes completed, task-owned checker sources/executable,
Nim cache, ordinary frontend snapshots, Go build cache, manifests and temporary
logs were removed: **3,280 files / 360,532,865 logical bytes**. The locator
was also removed. Per-test generated programs and compiler directories are
cleaned by the harness. No persistent application/compiler cache is introduced.
