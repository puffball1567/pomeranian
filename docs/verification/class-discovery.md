# Native class discovery verification

Date: 2026-11-07.

Clang discovery now generates the existing constructor/const-method/method
contracts for selected public native class operations. Static scalar methods
use the existing free-function profile. See [class discovery](../cpp-class-discovery.md).
This is a bounded class-operation slice, not general C++ class/layout coverage.

## Behavioral corpus

The native fixture owns a two-element heap array through `std::unique_ptr`.
Checked `std::nothrow` construction returns an observable empty object on
allocation failure; methods guard that state. Copy operations are deleted,
moves/destruction are nonthrowing, and native counters track live, constructed
and released resources independently of wrapper-object moves.

Twelve selected bindings comprise two constructor overloads, two const methods,
three mutable methods and five static/free scalar functions. The source program
uses constructor argument selection, const/nonconst getters, scalar/bool method
overloads, a consuming owner-return helper, reassignment of a moved-from local,
replacement of an existing owner, scoped and discarded temporaries, and implicit
final cleanup. There is no application delete/free/release operation.

Sixty-four deterministic input pairs reuse the existing task-data boundary and
raw-word corpus. Sixteen observations per pair compare complete unsigned values,
wrapping arithmetic, selected getter behavior, presence and resource counts.
The independent handwritten Go model tracks logical resources explicitly,
without relying on Go GC timing. It computes five resource constructions and
five releases with zero survivors after each case. Native resource safety is
checked separately by ASan/UBSan and Valgrind; the model is not a leak detector.
Allocation failure is handled by the fixture but not fault-injected in this
corpus, so no failure-injection coverage is claimed.

Native matrix modes are Clang O0/O2 with UBSan, GCC/UBSan, ASan/UBSan and full
Valgrind. The same corpus crosses a source-module import boundary under O2,
ASan/UBSan and Valgrind, and separately compiled C++ library/client translation
units under O0/O2, ASan/UBSan and Valgrind. The client additionally calls a scalar
C ABI export; it is not a separate C11-client or public owner ABI test.

## Contracts and rejection checks

Clang unit queries cover ordinary classes and structs, class-local aliases,
copy/move special-member exclusion, exact overload/receiver selection, static
functions and deterministic catalogs. Copyable/immovable owners are rejected by
actual C++ traits through generated-adapter semantic checks. Private/protected
members, wrong/missing noescape promises, ambiguous methods, unsupported floating
instance results, borrowed scalar instance arguments, throwing/ref-qualified
methods and member templates reject without a partial catalog.

Eight source rejection cases preserve const receiver, moved-owner, uninitialized
owner, aggregate-storage and callback/capture boundaries. Three compiler inputs
exercise the discovered prelude: accepted complete source, a wrong receiver type
and a wrong constructor arity. Instrumented frontend output/diagnostics must
match ordinary execution. These are normal compiler errors, not crash workloads.

The native fixture passed Kenbi with ownership, bounds and initialization
mode=file on twelve reported function-name entries, no findings and no unsafe
vouches. These are reported name entries, not an exhaustive AST/operation count.
Current-source Kenbi gates and static positive controls also cover the complete
C++ frontend before native compilation. Generated native units/clients pass
their own gates. Trusted noescape/effect promises are not automatically promoted
to arbitrary Kenbi-verified library contracts.

## Filtered declaration queries

An unfiltered Clang JSON dump for the heap-backed fixture and its standard-library
includes produced **232.72 MiB**. Discovery keeps its existing 64 MiB capture
budget by filtering selected declaration scopes before dumping. Target probes
and bounded alias queries preserve exact native scalar mappings; all captures
share a deadline and byte budget. Clang's consecutive filtered JSON documents
are normalized internally without weakening the public single-translation-unit
decoder. Ambiguous global records reject conservatively.

Regression units include large standard-library headers, global return aliases,
C linkage and nonthrowing/throwing C++ globals. An actual Clang redeclaration
check recovers C linkage after filtering removes its parent declaration;
mangling conventions are not decoded. Existing free-function native discovery
is rerun alongside the new class path.

## Scope and accounting

The existing selected correspondence totals remain **6 supported / 21 partial /
10 pending** at the low-level layer, and **18 partial** at the high-level layer.
Class and header discovery expand already-partial rows; no new fraction is
assigned to them. The separate 48-goal checklist remains **2 supported / 46
partial / 0 pending**. None is an overall completion or C++ API coverage rate.

General class layouts, inherited/nested/template member discovery, implicit
default constructors, resource-valued methods, class aliases and public owner
ABI remain outside this addition. Normal source imports use functional wrappers,
not native dot-call/new syntax. The profile is hosted; no total heap, real-time
or freestanding claim is made. No concurrent native workload is added, so this
increment adds no native TSan result. Go discovery/CLI race checks are separate.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontend(ClassDiscovery|HeaderDiscovery)' -count=1 -v -timeout=40m
go test -buildvcs=false -race ./internal/cppbindings ./internal/bindingcli
```

LSan runs only after an independent working leak control; unavailable modes
receive no leak-free credit. ASan uses separate leak detection settings so it
does not silently substitute for LSan. Temporary checker copies, compiler caches,
snapshots and generated files are task-local and removed after the final audit.

## Recorded result

The complete class and existing free-function integration group passed in
**398.223s**, including the current-source Kenbi gate, fingerprint-checked
ordinary frontend reuse and a fresh ASan/UBSan frontend build. This is
verification wall time, not application speed or a full repository regression.

The class matrix passed Clang O0/O2, GCC, ASan/UBSan and full Valgrind with all
64 × 16 observations matching Go, including five creations/five releases and
zero surviving resources per case. Module, separate library/client, binding CLI,
repository example and eight source rejections passed. Class-prelude compiler
inputs passed ASan/UBSan and Valgrind with exact ordinary baseline output/error
matching. The four existing free-function compiler inputs and its native modes
also passed after the filtered-query change: seven compiler inputs total.

Six unique LSan groups skipped after the independent control reported ptrace
incompatibility; no LSan leak-free evidence is assigned. Go race checks passed
for the catalog/discovery package (29.269s) and binding CLI (1.648s), including
large-header, global-alias and C-linkage queries. Related source compiler/CLI,
binding and capability-report packages passed, and the public commands built.
Printf vet and Go formatting passed.

Fresh public `hakuryu-bindings` and `hakuryu` executables processed the class
example, emitted KIR and executable C++, and returned **42** under ordinary
UBSan, ASan/UBSan and full Valgrind execution. C++ regeneration was byte-identical.
Memcheck reported zero errors, zero bytes/blocks at exit, and **3 allocations /
3 frees** (76,808 observed total allocated bytes). The generated example's Kenbi
report had ownership/bounds/initialization mode=file on 34 reported function-name
entries, 4 modeled memory functions / 4 verified, no findings or unsafe vouches.
Locks/tagged-union axes were off; these counts are not all operations or a proof
of all possible program paths.

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. The fingerprint
below identifies the actual compiled 21-file Nim/nimble CLI snapshot independently
of the base revision. It was rebuilt at the start and compared with the complete
current CLI source inventory again after validation. The frontend inventory has
290 C++ source/header files (162 translation units). Its gate reported ownership,
bounds and initialization mode=file on all 542 function-name entries with no
findings or unsafe vouches. Its zero modeled memory-function count does not
measure all memory operations.

Inventory files map sorted project-relative paths to SHA256, encoded as sorted,
two-space-indented JSON without a final newline.

| Artifact | SHA256 |
| --- | --- |
| Checker source inventory | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `623c673e7e4fa2a656527b1320c723b406a42ddabce0f52b31c1750add8641f5` |
| Frontend source inventory | `df54470163f4cc0fcfb5a529d53a46cdc66599c6bf72c79ce3603f7cce0115ed` |
| internal/cppbindings/discovery_ast.go | `f5142a49b63b1ac1bb36c1023e106f77be5d5c3fda4944cc9bcccfcd552aebb4` |
| internal/cppbindings/discovery_classes.go | `312cd69eff6fd124adb09e330ec025fc4c50d792f0441394860c303ca960c997` |
| internal/cppbindings/discovery_generate.go | `a5c5190b6ef2251d3676ede328655d0babe0d3be47ec6b7a85949a58c58fef04` |
| internal/cppbindings/discovery_queries.go | `b4ff8694c728b6c2fb8ffce2b97a39313befd00673e746821bbc40b4fcf648db` |
| internal/cppbindings/discovery_query_aliases.go | `04af9bb9121c19f02f51d256905a1af0ac821ead2b883f4da068d835e9100c08` |
| internal/cppbindings/discovery_query_linkage.go | `9d34d406a67987640bc80381dcec96f9cdc6860d9eb48c0be3946013f478c704` |
| internal/cppfrontendtest/testdata/discovered_counter.hpp | `12ffe8ca508ccaeb53a2d9595f1b0587feacdd4b9d5cb3a4096c0e81c92ef1e2` |

## Temporary artifacts

After the final audit, the task-owned temporary directory and locator were
removed: 4,290 files, 395,194,516 logical bytes (376.9 MiB).
This includes copied checker sources, caches, snapshots, generated catalogs,
source/binary artifacts and raw logs. Results, fingerprints and reproduction
instructions remain in this report.
