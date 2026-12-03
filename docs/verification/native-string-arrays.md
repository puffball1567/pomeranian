# Native owning string-array verification

Date: 2026-11-21.

## Scope and value semantics

[Native owning string arrays](../cpp-native-string-arrays.md) connect
`std::array<std::string, N>` to fixed Pomeranian string arrays. Native
constructors, methods, owner-argument functions, ordinary free functions and
static methods admit independent value/const-reference/mutable-rvalue/
const-rvalue inputs. Value results and all four reference-result categories
retain exact native pointer signatures or constructor traits.

Reference-result adapters bind through const storage before copying. In
particular, a native `T&&` result does not silently drain still-live native
strings. The native call is evaluated once, and copies finish before receiver,
input snapshot or independently live backing storage can be released. Input
rvalue operations affect only adapter-owned snapshots. By-value calls move the
wrapper's existing snapshot into the callee, avoiding a second deep copy;
constructor traits check that same argument category. A by-value string-array
constructor cannot pass a nonthrowing trait based on a potentially throwing
lvalue copy.

The eight-dimension/4096-leaf shape budget remains. Empty dimensions cannot
hide oversized inner arrays. String bytes may allocate and are not bounded by
that shape budget. No source pointer/reference variable, user allocator,
refcount layer or manual release API is introduced. Existing pointer, span,
inout and C-linkage profiles retain their separate validation. Foreign calls
remain hosted; no freestanding, WCET or performance benchmark is claimed.

## Differential workloads

The [header](../../examples/native-string-arrays/api.hpp),
[35-declaration selection plan](../../examples/native-string-arrays/selections.json)
and [source workload](../../internal/cppfrontendtest/native_string_arrays_source_test.go)
exercise four constructor categories, value/reference method results, mutable
and consuming native receivers, owner arguments, ordinary free/static/global
results, source-input isolation, nested arrays and empty arrays.

The primary matrix compares **512 pairs × 57 complete values = 29,184 values
per execution mode** with handwritten Go and direct C++: **50 full byte strings
and seven native counters**. Owners finish **0 live / 4 created / 4 released**,
with **one constructor invocation in each of four categories**. Mutable/rvalue
reference results are followed by native reads to expose accidental moves;
copies remain valid after writes, consumption, owner destruction and clearing
global storage. The independently written Go model uses ordinary value arrays
and strings, without catalog metadata or generated instructions.

Inputs include empty strings, embedded NUL, invalid UTF-8, UTF-8 text,
15/16/31/32-byte boundaries, deterministic randomized bytes and a 1026-byte
payload. Hex encoding compares every byte, without length-only checks or
checksums. C++ reference code explicitly copies rvalue references instead of
letting native initialization accidentally move their backing strings.

The standard-library matrix selects actual `std::move` and `std::forward`
function specializations for owning string arrays. Each **512-row execution
compares six full strings**, including unchanged source inputs, against Go and
native C++.

Separate public library/client compilation compares **512 two-string round
trips and 512 scalar C ABI results** with Go. Public headers exclude native
owner identities, wrapper types and the private native API header. The public
CLI also builds the committed source example, whose program prints **42**.

Five source cases reject readonly mutation, use after owner consumption,
incompatible element types/extents and escaping native callables. Ten native
declaration selections reject reference-kind/constness mismatch, omitted
projections, string/view modes on arrays, mutable/volatile lvalue inputs,
string-view leaves and throwing declarations. Invalid native applications and
intentional native crashes are not executed.

## Static verification and transport

A fresh release build of committed Kenbi
**fa2aa400422643593f09070c6cf9f200788c5216** gates native compilation.
Static controls detect double release, unchecked indexing and uninitialized use
without executing those invalid programs. All **218 frontend translation units /
692 reported function-name entries** have ownership, bounds and initialization
in file mode, with no findings or unsafe vouches. Modeled frontend memory
counters remain **0**, not a count of everything file-wide analysis examines.
All **397 frontend C++ sources/headers are unchanged**.

The native header reports **37 function-name entries**, **23 modeled / 23 green /
23 verified / 23 adopted / 0 red**, with all three mandatory axes file-wide and
no findings/vouches. Generated programs and native comparison drivers pass their
pre-compilation gates. No checker patch or mandatory-axis disable is introduced.

The new checker `@unique(param)` capability was reviewed. It concerns exclusive
pointer parameters and call-site alias/escape checks; this owning-value boundary
does not add raw-pointer parameters or assert pointer exclusivity for C++
references. Reviewed external `noEscape` and `until-copy` promises remain
explicit assumptions. Neither the adapter nor these checks repair a reference
already dangling inside arbitrary external code.

KIR tests cover **three array shapes × four argument categories × five result
forms × two call forms = 120 combinations**, including serialization round
trips and non-moving reference copies. Existing constructor/method rvalue and
ordinary-function reference matrices now include owning string arrays. Synthetic
discovery covers **two call forms × four argument categories × four result
categories = 32 combinations**, preserving nested string identity and selected
categories. Type-budget tests retain oversized/deep/resource/pointer rejection;
legacy scalar-string modes remain explicit.

## Executed native and memory checks

The final new-feature invocation passes **seven top-level groups in 227.208
seconds**, including the fresh full-frontend checker gate and six owning-array
groups. It reuses a task-local ordinary frontend executable with verified
source/compiler/binary fingerprints; every invocation still performs the Kenbi
gate. No new instrumented frontend build is claimed because its C++
implementation is unchanged.

The primary comparison passes in **32.25 seconds** under Clang O0/UBSan,
Clang O2/UBSan, GCC/UBSan, ASan/UBSan O0/O2 and full Valgrind O0/O2. All
**29,184 complete values per working mode** match Go/native C++ without memory
findings. The actual standard-library matrix passes those same working modes in
**15.42 seconds**. Separate library/client compilation passes Clang O0/O2,
ASan/UBSan and full Valgrind in **14.52 seconds**. Public CLI modes pass in
**14.55 seconds**. LSan positive controls report ptrace incompatibility and
skip, with no leak-free credit.

The generated public CLI program passes its own Kenbi gate: **46 reported
function-name entries**, **6 modeled / 6 green / 6 verified / 6 adopted / 0 red**,
all three mandatory axes file-wide and no findings/vouches. Clang O0/O2 and
ASan/UBSan O0/O2 each print **42**. Full Valgrind at both O0 and O2 reports:

- **0 errors**.
- **0 bytes / 0 blocks at exit**.
- **3 allocations / 3 frees / 76,864 allocated bytes**.

This small-string example retains a real 64-byte native owner payload
allocation; heap-sized string bytes are exercised by the primary and separate
client matrices. Totals include runtime/I/O activity and are not per-object
costs or a speed measurement. Native binaries use non-PIE/DWARF4; ASan leak
detection is disabled and Valgrind checks all leak kinds with error exit 99.

The final existing-function regression separately passes **12 top-level groups
in 270.598 seconds**: six numeric/enum fixed-array groups and six ordinary
free-value/reference groups. These execute against the final backend and the
same fingerprint-checked ordinary frontend, with the mandatory checker gate.
They retain their Go/native C++ agreement and working memory modes; they are
regression evidence, not new string-array coverage.

## Go checks and progress

The final KIR native/foreign regression passes **147 top-level groups in 64.571
seconds**. Full native import/discovery tests pass in **104.093 seconds**. Source
compiler, source CLI, binding CLI and canonical public CLI packages pass.
Capability-report tests pass in **21.357 seconds** after report regeneration.

Full Go vet retains three existing warnings: two oversized-shift reference
expressions and one loop-update self-assignment. Remaining analyzers pass
with `shift`/`assign` disabled for the affected test package. Tools, bindings,
source compiler and CLI packages pass unmodified full vet. This is not an
unqualified repository-wide vet pass; all mandatory Kenbi axes stay enabled.
No full repository regression is claimed.

Correspondence catalog **4** retains row IDs, goals and fingerprint
`9615a75627c80e91a26197e4e072108c64ea14150e5af5c2135976088682e0e5`.
Low-level correspondence remains **6 supported / 24 partial / 7 pending**,
**30/37 usable (81.1%)**. High-level correspondence remains **0 supported /
18 partial**. The original source plan remains **2 supported / 46 partial /
0 pending**, **48/48 usable**. This extends previously partial array/string/native
boundaries; it does not complete general C++ references, resource arrays or the
whole language.

## Reproduction

```sh
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeStringArrays.*|Kenbi)$' -count=1 -v -timeout=15m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(NativeValueArray.*|NativeFreeValueCalls.*)$' -count=1 -v -timeout=15m
KIR_KENBI=<path-to-release-checker> go test -buildvcs=false ./kir \
  -run '^Test(Native.*|Foreign.*)$' -count=1 -v -timeout=15m
go test -buildvcs=false ./internal/cppbindings ./tools/coverage-report -count=1
```

## Source provenance

Inventories hash sorted relative UTF-8 paths, a NUL, file bytes and another NUL.
Implementation paths are relative to the named source directory; selected
workload/example paths are project-relative. The checker inventory includes its
package manifest. These are scoped source inventories, not whole-project
attestations.

| Inventory/artifact | Files | SHA256 |
| --- | ---: | --- |
| Unchanged frontend C++ sources/headers | 397 | `c89b20adb32c49499876534139ca1227a99bb602b33d9480b8034fbcb2c5275b` |
| KIR Go implementation | 339 | `78963fceef13db7ebbd63888aeb74d7c1f11edcdd79a12af62e394793e9be26f` |
| Native import/discovery Go implementation | 26 | `751f7b9b21757b9ca9b5f9c276d7db6b59f015dcf4c8600777382c8766c8d553` |
| New workloads and shared input/codec files | 15 | `c738b37c0a732041cc49856e7de45d63f23f950afd57d51aeb0ffc58a1988143` |
| Committed checker implementation/package | 22 | `a48dc76f9fb49b4e739855b75936984338bbf8caa1598b6c60d6a0eb61254093` |
| Ordinary checked frontend executable | — | `069689fb99f065991b96601e4ded9ef6f3fe8c314ee97436ed9887aa39882134` |
| Checker release executable | — | `df4fe9f67f8c9de1e16e322670b3ebabe45303c13175bb0a8ef463a4a40a5a5b` |

The checker snapshot matches the recorded committed sources. The frontend
snapshot checks every current C++ source/header and compiler identity before
reuse. KIR wire version and representation are unchanged.

Tools: Linux x86_64, Nim **2.2.10**, Go **1.26.10**, Clang **14.0.0**,
GCC **11.4.0**, Valgrind **3.18.1**.

## Temporary artifacts

After all verification processes finished, the task-specific temporary directory
was removed, including the checker/dependency copies, caches, ordinary frontend
snapshot, generated catalogs/C++, native binaries and raw logs. It contained
**3,781 files / 271 directories**, occupying **559,243,264 allocated
bytes (533.34 MiB)** across unique filesystem inodes, including
directories. Unrelated temporary files were retained; public examples, tests
and this record remain in the project.
