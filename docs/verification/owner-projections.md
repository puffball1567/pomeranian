# Read-only owner projection verification

Date: 2026-11-03.

This batch connects read-only owning-record fields to lazy value expressions,
checked borrowing calls and ordered copy-value staging. Existing whole variables
remain borrowed; selected/consuming record bases retain their normal transfers.
See [the language contract](../cpp-owner-projections.md).

## Native comparisons

| Scope | Inputs and observations | Executed modes |
| --- | --- | --- |
| Projection values and effects | 1,550 inputs; complete result strings with 18 numeric fields/factory traces, long/NUL labels and metadata text, independent Map/fixed/dynamic-array changes; nine Box payload families with four full values each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded composition | 1,550 inputs each at capacities zero, one and two; seven numeric fields/flags, full NUL labels and zero occupied slots after each call; projection/checked-observation arithmetic, guard lifetime and temporary factories | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate public library/client | 1,550 inputs; complete public C++ string plus scalar C linkage result; no private owner type in the public header | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Runnable example | Expected result 42; borrowed record parameter, owner field observation and metadata selection | Clang O2 with UBSan, ASan/UBSan, full Valgrind |
| Existing owning-record regression | 257 boundary/seeded inputs; complete existing construction, repeated borrowing, whole transfers/replacement, scoped cleanup and long/NUL metadata score | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |

The handwritten Go references use plain structs/scalars and explicit branching.
They clone slice and map snapshots to model independent value storage, rather
than Go's ordinary shared slice/map assignment. They do not reproduce KIR
ownership inference or C++ emission. All output bytes and numeric fields are
compared exactly; there are no checksums or tolerances.

The main corpus comprises 13 signed boundary/interior cases, the inclusive
-512..512 sweep and 512 seeded signed bit patterns: 1,550 cases, not exhaustive
integer-domain coverage. Main factory arithmetic uses remainder 1000 to keep
scores bounded. Typed paths use full-width inputs and normal fixed-width
`seed+1` wrapping, comparing boolean and signed/unsigned 8/16/32/64-bit values.
Payloads can repeat.

Main cases observe variable and temporary owner fields, pass one/two repeated
read-only field arguments, call a borrowing factory to make a fresh Box, read
selected whole-record metadata and create callback-local records. Strings exceed
short-string storage and include NUL bytes. Snapshot arrays/Maps/ordinary nested
records are changed independently; the original containers retain their values.
Snapshots remain readable after later whole-record selection and temporary
destruction. Only the reached factory path contributes to the ordered trace.

The bounded reference models capacity explicitly, without relying on Go GC
timing. Copyable field results finish before the next staged arithmetic operand;
pool guard temporaries retain the existing structured conditional/short-circuit
contracts. Zero capacity yields normal absent/zero results. No test intentionally
crashes a process or drives a native allocation/loop limit into failure.

## Ownership, validation and compiler memory

Source fixtures contain **30 module graphs: 15 accepted / five frontend
rejections / ten checked-KIR rejections**. Rejections must produce no partial
C++ and reach the expected diagnostic stage. Consuming/mutable field calls,
partial owner extraction/storage, fields read after possible whole-record
movement, self/alias conflicts, field references, owner arrays and nested owning
record storage remain rejected. Existing owning-record rejection cases also
pass: **15 cases**; these counts can overlap and are not syntax coverage.

Compiler-self ASan/UBSan and full Valgrind compare raw output, diagnostics and
ordinary exit status with baseline results for all 30 graphs. Twenty-five
graphs produce raw KIR and five reject in the frontend. Ten raw successes must
fail later checked KIR and never reach generated-code compilation or execution.

KIR tests cover **36 transport cases** across nine payload types and four record
bases: variable, literal, factory call and whole-record selection. Borrow/move
tests reject mutable/consuming field calls and retain possible-move joins for
selected bases. Field names/types and malformed/unsupported bases are checked.
Metadata and explicit fresh-owner factories preserve read-borrow inference.
Canonical encode/decode/re-encode is stable; C++ emission accepts these valid
forms without permitting an independent field owner.

Focused KIR/ownership/record/numeric/bounded regressions pass in **0.158 seconds**;
source-profile checks pass in **0.007 seconds**. Strict freestanding restrictions
remain enforced. Related package tests pass: coverage report **20.264 seconds**,
sourcecompiler **0.055**, sourcecli **0.023**, cppbindings **0.115**, hakuryu
**0.006** and kir-source **0.006**. Printf vet passes for these packages, KIR
and frontend tests. These are focused checks, not a full-suite or unrestricted
vet claim.

The `hakuryu` CLI emits checked KIR and C++ with a read-borrowing record signature
for the example, using the same already-gated frontend binary. No additional
frontend compilation is needed for that smoke check.

## Final run and exclusions

The focused frontend package passes in **776.067 seconds**, including its
pre-compilation gate. The root takes **662.60 seconds**; its input stage includes
the ordinary frontend build and takes **247.08 seconds**. Compiler-self memory
checks take **316.38 seconds**, including ASan/UBSan **262.12 seconds** and full
Valgrind **53.95 seconds**. All executed modes pass with exact ordinary result
and diagnostic comparisons. These are verification/build times, not program
throughput measurements.

Six LSan groups are **skipped** after independent controls report the runtime's
ptrace restriction: main effects, three bounded capacities, separate library
and compiler memory. These are not leak-free results. ASan uses
`detect_leaks=0`; full Valgrind supplies the executed leak checks. The example
and existing owning-record native regression select no LSan mode.

## Implementation and checker provenance

The frontend already represents the typed field expressions. The new
[projection admission](../../kir/owner_projections.go) checks a real field and
supported whole-record base. Lazy values, fresh-owner calls and copy-value
staging reuse that rule. Normal ownership validation still checks the callee's
parameter mode, alias conflicts and moved states. Projection admission grants
no consume/mutable exemption and emits no whole-record copy, runtime join flag
or extra reference-count operation. Metadata copies and explicitly requested
fresh Box constructors retain their normal storage costs.

The current Kenbi release revision is
`91bf1f2a756687793e324c26008f9f309a1a964b`. The checker is rebuilt from a fresh
**21-file** source/package snapshot; its source manifest matches the current
working and committed release sources after verification. The source content
manifest is unchanged from the preceding verification batch despite the new
release revision.

- Sorted, indented JSON checker source/package manifest SHA-256:
  `4f8be5b8c6e7f21f970d4c60cb65a2b4bcec3aeab623d9b42caa0e981e1ae364`.
- Checker binary SHA-256:
  `a7b9838846f255627009c73b61ca6da211203521c2e3d57ce21b15c0cf6c4bd2`.
- Frontend source/header manifest, 288 files:
  `e64029869d3b4866efbcdd6967e36f98ea5cda95feb4832704854a02860323f0`.

The pre-compilation gate checks **161 translation units / 541 reported
function-name entries**, with file-wide ownership, bounds and initialisation,
zero unchecked entries, zero findings and zero unsafe vouches. Static-only
double-free, unvalidated-index and uninitialized-read controls run first and
are never compiled or executed. Generated application/library/client units
pass their ownership gates before native compilation.

The frontend reports `memoryFunctions=0, verified=0` for modeled ownership-flow
counters. Clean configured checking is the development acceptance gate, not
a whole-compiler static memory-safety proof. Null checking is part of ordinary
analysis; optional locks/tagged unions/configured low-level properties retain
their [adoption boundaries](../koichiro-configured-safety.md). Dynamic tools provide
separate evidence for exercised paths.

Host tools: Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Nim 2.2.10 and Valgrind 3.18.1
on Linux amd64. These results do not establish target execution, WCET, total
memory/stack bounds or arbitrary native-library compatibility.

## Progress accounting

The unchanged 48-goal catalog remains **two supported / 46 partial / zero
pending**: **4.2% fully closed stated goals / 100% first-use reach**, not overall
language completion. Ten partial scopes expand through new field contexts.
No source syntax, KIR opcode, method spelling or broad complete-goal credit is
added. Existing collection/property and selected low/high-level correspondence
denominators/acceptance goals are unchanged. Partial field moves remain outside
the scope despite read-only field observation becoming usable in more contexts.

## Reproduction

With a current explicitly selected Kenbi:

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendOwnerProjections$' -count=1 -timeout=40m -v
go test -buildvcs=false ./kir ./internal/sourcecompiler -run '^Test(OwnerProjections.*|OwnerSelection.*|LazyOwner.*|SelectValidation|SelectGenericCollectionCondition|SelectScalarRoundtrip|SelectDynamicArrayRejections|OwnedRecordValidation|OwnedRecordConstructionTransfersFields|OwnedBorrowInferenceAndValidation|OwnedBorrowRejections|FloatingNeighborOwnershipSequencing|FloatingMinMaxOwnershipSequencing|NativeObjectPrivateSignaturesAndSequencing|DynamicExtractOwnershipSequencing|OrderedConstraintValidationAndTransport|BoundedObservations.*|BoundedObservationArraySnapshots)$' -count=1
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source
```

## Temporary cleanup

Task-owned checker snapshots, compiler outputs, caches and logs were removed
after recording the results: **2 temporary roots / 3286 files /
188117419 logical bytes** (about 179.4 MiB). No other temporary prefixes
were removed.
