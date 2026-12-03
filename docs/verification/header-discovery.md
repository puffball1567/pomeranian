# Clang free-function discovery verification

Date: 2026-11-07.

The new `hakuryu-bindings` path discovers selected native signatures and emits
the existing version-1 import catalog. The ordinary source compiler then
processes `import cpp` through checked KIR and C++. This is a bounded first
usable header-discovery slice; it is not arbitrary C++ library compatibility.
See the [contract and limits](../cpp-header-discovery.md).

## Behavioral corpus

The native fixture has eleven scalar identity families, a namespaced unsigned
mix function with a typedef-defined const-reference input, an integer/bool
overload set, a repeated declaration and a void call. A separate C-compatible
header supplies an explicitly C-linked unsigned function. Clang discovers
sixteen selected functions. Native signatures are not handwritten in the
generated catalog; selections identify symbols and reviewed promises.

Sixty-four input rows reuse the deterministic boundary/raw-bit/NaN task-data
corpus. Sixteen observations per row compare all eight signed/unsigned widths,
boolean, binary32/binary64 transport, unsigned wrapping arithmetic, overload
selection and the C-linked call with independently handwritten Go operations.
Floating expectations use actual Go float-bit round trips; no numeric tolerance
or NaN canonicalization is applied. The void call is compiled/executed but has
no independent numeric observation. This is a finite corpus, not exhaustive
ABI or input coverage.

The matrix runs at Clang O0/O2 with UBSan, GCC/UBSan, ASan/UBSan and full Valgrind.
LSan requires a working independent leak control; skips earn no leak-free
credit. No new concurrent runtime is introduced, so TSan is not a native mode
for these synchronous imports. Go discovery/catalog/CLI code also runs under
the Go race detector.

A separate library client includes the generated public C++ value header and
selected scalar C ABI header. It links separately compiled implementation and
client translation units and repeats the same matrix at Clang O0/O2,
ASan/UBSan and Valgrind. This is a C++ client calling a C-linked export, not
evidence of a separately compiled C11 client or dynamic ABI compatibility.

The binding CLI feeds its output to the ordinary source CLI, emits both KIR and
executable C++, and executes a result of 42 under ordinary, ASan/UBSan and
Valgrind modes. The runnable repository example is available separately.

## Admission and memory checks

Catalog/discovery units cover alias resolution, repeated declarations, exact
overload and passing-mode selection, explicit noescape requirements, missing
symbols, unsupported throwing/pointer/reference/template/variadic/internal/
class-member signatures, canceled queries, missing headers and deterministic
output. The same Clang also syntax-checks actual generated exact-signature
adapters before returning a catalog; deleted and immediate-only (`consteval`)
functions are rejected by the compiler rather than accepted by AST shape alone. Plans reject duplicate/unknown JSON fields, multiple documents, invalid
version/header paths and absent trust reasons. Synthetic ASTs test a target
where int64 uses `long long`, refusing an unrelated `long` rather than equating
nominal native types by width. Malformed ASTs, missing probes, namespace depth
and bounded stdout capture reject without application crash workloads.

Native fixture contents are checked by Kenbi as C++ translation units before
native compilation: only `#pragma once` is removed from the checking copies.
Actual declaration discovery and native compilation use the original headers.
The complete existing C++ frontend passes its separate current-source Kenbi
ownership/bounds/initialization gate and static positive controls first. Native
generated units and clients also pass their own Kenbi gate. Ordinary imports
retain explicitly trusted contracts; these gates do not imply arbitrary
Kenbi-verified library APIs or infer purity/non-retention from a signature.

Four compiler inputs exercise the discovered prelude: one complete accepted
source and normal rejections for an unknown import, wrong argument type and
wrong arity. ASan/UBSan and full Valgrind compiler runs must reproduce ordinary
JSON or diagnostics exactly. LSan again depends on its separate runtime control.
The Go declaration-discovery adapter does not add C++ frontend implementation
units; existing source parsing/emission is reused.

## Public binary example

Freshly built `hakuryu-bindings` and `hakuryu` executables processed the
repository example, emitted KIR and executable C++, and returned **42** under
ordinary UBSan, ASan/UBSan and full Valgrind runs. Repeated C++ generation was
byte-identical. Memcheck reported **zero errors**, **zero bytes/blocks in use at
exit**, and **2 allocations / 2 frees** (76,800 observed total allocated bytes).
This is finite example evidence, not an allocation-free or whole-language claim.

The example's generated unit passed Kenbi before native compilation: ownership,
bounds and initialization mode=file on 29 reported function-name entries,
4 modeled memory functions / 4 verified, no findings and no unsafe vouches.
Locks and tagged-union checks were off; these counts are not all memory
operations or all program paths. The two native fixture translation units
reported 14 and 1 function-name entries with all three mandatory axes in file
mode and no unchecked entries.

## Progress accounting

The fixed 55-row C++/Hakuryu correspondence keeps its version-1 goal fingerprint.
The low-level layer changes from **6 supported / 20 partial / 11 pending** to
**6 supported / 21 partial / 10 pending**: `header-discovery` gains an executed
source-connected slice. The high-level layer remains **18 partial**. These are
selected unequal-scope rows, not a C++ grammar/API percentage.

The separate 48-goal checklist remains **2 supported / 46 partial / 0 pending**,
because its already-partial native-function goal expands. No overall completion
or performance percentage is inferred from either table. General headers,
class/type/template discovery, pointer/resource ownership and automatic verified
contract metadata remain outstanding work.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendHeaderDiscovery' -count=1 -v -timeout=35m
go test -buildvcs=false -race ./internal/cppbindings ./internal/bindingcli
```

Declaration-only unit queries use Clang AST parsing without object-code
generation or API execution. Native compilation/execution follows the Kenbi
gates above. Temporary files and build caches are task-local and removed after
the final audit; no persistent AST cache is created.

## Recorded result

The complete final `TestCPPFrontendHeaderDiscovery*` integration group passed in
**325.884s**, including the fresh current-source Kenbi gate, verified task-local
ordinary frontend reuse and a fresh ASan/UBSan frontend build. Matrix, separate
library, CLI and repository example groups passed all their prescribed non-LSan
modes. The four-input compiler-memory group passed ASan/UBSan and full Valgrind
with output/diagnostic equality to the ordinary baseline. This is verification
wall time, not application performance or a full repository regression.

Three LSan groups skipped because their independent runtime control reported
ptrace incompatibility; no LSan leak-free evidence is credited. The synchronous
native matrix adds no TSan result. Go race tests passed for discovery/catalog
(5.871s) and the binding CLI (1.895s), including actual Clang AST and generated
adapter queries. Related source compiler/CLI, binding, public CLI, compatibility
CLI and capability-report packages passed; the new command built successfully.
Printf vet, Go formatting, new documentation links and full current checker/
frontend inventory comparisons passed.

The explicit ordinary-frontend snapshot exporter and reader also passed their
isolated pure-Go validation (0.008s): integrity/profile/inventory mismatches,
replacement of an existing snapshot and partial publication on missing input
reject. Snapshot reuse never skips the current Kenbi gate; instrumented builds
remain fresh. No persistent cache is enabled by default. Earlier incomplete
harness runs are not counted as successful whole integration runs.

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. The actual
compiled CLI snapshot is identified by its complete 21-file Nim/nimble inventory
fingerprint, independently of that base revision. The current source inventory
was compared again after native validation. Frontend source/header inventory:
290 files, including 162 translation units. Its Kenbi gate reported ownership,
bounds and initialization mode=file on all 542 function-name entries, no
findings or unsafe vouches. Zero modeled memory functions in that frontend
report is not a count of all operations or a whole-program proof.

Inventories map sorted project-relative paths to SHA256, using sorted,
two-space-indented JSON without a final newline.

- clang++: Ubuntu clang version 14.0.0-1ubuntu1.1.
- g++: g++ (Ubuntu 11.4.0-1ubuntu1~22.04.3) 11.4.0.
- valgrind: valgrind-3.18.1.

| Artifact | SHA256 |
| --- | --- |
| Checker CLI source inventory | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `3725317a34745e778479b659eb7e248117c4ac4a6c23498db0b22b2a684404ab` |
| Frontend source inventory | `df54470163f4cc0fcfb5a529d53a46cdc66599c6bf72c79ce3603f7cce0115ed` |
| internal/cppbindings/discovery_ast.go | `aaf4c104b37990683f6493d5794688433756fe52cb8ea3a5cfc8d2ee3377afd1` |
| internal/cppbindings/discovery_clang.go | `d0f0270149f99759eba659ab95a10edccbb6d9786a5dd0312ddd9763676e3778` |
| internal/cppbindings/discovery_types.go | `e5abc728ccb5c7048f4abedf49eb245e0740e45fc83555a7208dc25e4740d462` |
| internal/cppbindings/discovery_generate.go | `918d22aea5d937d2265d251a7fe1fc7648b8803e30d5c4712556bf99ce9a04f9` |
| internal/cppbindings/discovery_verify.go | `c10984e03ac2a71e997967e3f49dc161cd8e1940effe2665590c9795cc03e5e6` |
| internal/cppbindings/prelude.go | `f85bd3e15140f9ff879ebb0cb65aa1353be37a0da3b76b568f726e7a2776f8f7` |
| internal/cppfrontendtest/testdata/discovery_api.hpp | `5ed6032bac9be3c4649844aa4d58bed3600cbd74319b628ebb0296cf60f3005c` |
| internal/cppfrontendtest/testdata/discovery_c.h | `b9dfcaa0d1b0a0d7d8dde045cbd3f74e33f7fd443bd73de864f5f89dedc6f4ac` |

## Temporary artifacts

The task-owned temporary directory and its locator were removed after the final
audit: 4,423 files, 506,056,436 logical bytes (482.6 MiB).
Copied checker sources, compiler caches, frontend snapshots, generated catalogs/
programs, binaries and raw logs were removed. Results, source fingerprints and
reproduction instructions remain in this report.
