# Direct bounded-owner observation verification

Date: 2026-11-03.

This batch connects direct `boxHas` and `boxReadChecked` observations of
constructors, factories and selected whole BoundedBox owners from source through
checked KIR to C++. Results are independent values; mutable updates still require
a stable writable binding. See [the language contract](../cpp-bounded-observations.md).

## Native comparisons

| Scope | Inputs and observations | Executed native modes |
| --- | --- | --- |
| Direct observation matrix | 1,550 inputs each at capacities zero, one and two; all 36 main values/traces, nine payload families with ten checked fields each, complete text/NUL-label/nested-array results, and zero occupied slots after each returned function | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate C++/C ABI library | 1,550 inputs at capacity one; all 36 public array fields plus scalar C linkage result; owner/pool types remain private | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Runnable example | Result 42 using one slot, direct temporary presence/read and statement cleanup | Clang O2 with UBSan, ASan/UBSan, full Valgrind |
| Existing bounded-owner regression | 257 boundary/seeded cases at capacities zero, one, two, three and eight; complete existing score and zero occupied slots | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |

Handwritten Go references use ordinary scalar/record values, explicit branching
and explicit logical capacity/lifetime rules. They do not generate or simulate
KIR/C++ emission, and do not rely on Go GC timing. Every output field and text
byte is compared, without checksums or numeric tolerances. Slot counts are
independent native-harness observations of the private pool after return.

The main corpus has 13 signed boundary/interior cases, the inclusive -512..512
sweep and 512 seeded signed bit patterns: 1,550 input cases, not exhaustive
integer-domain coverage. Main score arithmetic uses remainder 1000. The nine
typed paths use full-width seeds and signed/unsigned 8/16/32/64-bit conversions;
their `seed+1` is normal fixed-width wrapping arithmetic. Boolean results use
explicit flags rather than numeric coercion. Payloads may repeat.

Main checks cover selected allocation, constructor/factory reads, whole-owner
selection, callee consumption, scoped unselected owners, direct lazy guards,
ordered value calls/arithmetic, immutable callback-local allocations and slot
reuse. Typed paths compare all presence flags and payloads, even when the payload
is zero. Text paths compare moved string snapshots and embedded-NUL record labels,
and nested arrays flatten/map into a complete returned string.

Capacity zero produces normal absent/zero checked results. No workload
intentionally crashes a native process or exhausts a fatal allocation/loop limit.

## Compiler-independent array lifetime

The first native comparison exposed a result difference in direct nested array
initialization at capacity one: Clang 14 left the first observation's temporary
owner alive while the next element initialized, whereas GCC 11 made its slot
available. Only the second element's checked result differed. No sanitizer or
Valgrind memory violation was diagnosed by that comparison, and this report
does not classify either compiler implementation as defective.

Array literals containing a temporary bounded owner now materialize each
independent element value in its own full expression, then move the values into
final array storage. Both compilers consequently see the same explicit cleanup
boundary before the next allocation. With a one-slot pool, both independent
element observations succeed. The rule is structural over typed expressions;
it contains no fixture/function-name, seed or capacity-specific branch.

The original failing first batch did not run compiler-self memory checks because
its matrix failed. The final batch reruns the changed matrix and regressions,
then performs compiler-self memory checks. String/record/nested-array cases were
added to exercise the general value-staging path. Ordinary arrays without a
temporary bounded owner retain their previous construction path. Alias/move
validation remains conservative; ordered emission does not waive conflicts.

Boolean short circuit retains native full-expression lifetime, so its second
reached constructor still needs a second live slot. Structured `?:` guard cleanup
finishes before the selected branch begins. Ordinary value-call arguments and
stateful arithmetic use ordered independent result snapshots. Callback and
consuming-callee cleanup follows the existing function-scope contracts. These
different syntax forms have explicit tested lifetime rules.

## Validation and compiler checks

The source suite has **30 graphs: 16 accepted / seven frontend rejections /
seven checked-KIR/configuration rejections**. Negative cases retain moved-owner
reads, possible-move joins, whole-variable self-dependent replacement, conflicting
aliases, captured outer owners, malformed observations, wrong types/arity,
temporary/selected mutable receivers and missing pool capacity. Rejections must
produce no partial C++, and their expected stage is checked.

Compiler-self ASan/UBSan and full Valgrind compare ordinary raw frontend output,
diagnostics and exit status on all 30 graphs. Twenty-three produce raw KIR;
seven reject in the frontend. Seven raw successes must fail later checked
KIR/configuration and never reach generated-code compilation.

Existing bounded-owner rejection tests pass, including the updated temporary
**write** rejection: temporary read-only observation is now a positive feature.
The prior temporary-owner input suite also passes: **22 graphs / 12 accepted /
one frontend rejection / nine KIR rejections**. These are validation graphs,
not additional independent native corpora.

KIR tests exercise 18 constructor/selection transport combinations across all
nine payload families, ownership joins for value/read/mutable parameter modes,
bad metadata/receiver/result shapes, mutable-receiver restrictions, ordered call
snapshots and typed array snapshots. Ordinary stable-array reads retain the
nonstaged path. Focused KIR/ownership/record/numeric regressions pass in
**0.055 seconds**, and source-profile checks in **0.012 seconds**. The driver
retains mandatory capacity and strict freestanding restrictions.

Related package tests pass: coverage report **14.103 seconds**, sourcecompiler
**0.042**, sourcecli **0.016**, cppbindings **0.095**, hakuryu **0.006** and
kir-source **0.005**. Printf vet also passes for these packages, KIR and frontend
tests. The `hakuryu` CLI emits checked KIR and C++ for the example with one
requested slot using the same already-gated frontend binary. This is focused
verification, not a full-suite or unrestricted-vet claim.

## Final run and exclusions

The final focused frontend package passes in **717.543 seconds**, including
its pre-compilation gate. The root takes **608.77 seconds**. Its input stage
includes the ordinary frontend build and takes **198.76 seconds**; the new
native matrix takes **50.49 seconds**. Compiler-self memory checks take
**306.26 seconds**, including ASan/UBSan **252.21 seconds** and full Valgrind
**53.77 seconds**. All executed modes pass with exact value/diagnostic matches.

Five LSan groups are **skipped** after independent controls report the runtime's
ptrace restriction: three matrix capacities, separate library and compiler
memory. These are not leak-free results. ASan uses `detect_leaks=0`, and full
Valgrind supplies the executed leak checks. The example and existing bounded
native regression select no LSan mode.

## Kenbi configuration and provenance

The pre-compilation gate checks **161 translation units / 541 reported
function-name entries**, requiring file-wide ownership, bounds and initialisation,
no unchecked entries, zero findings and zero unsafe vouches. Static-only
double-free, unvalidated-index and uninitialized-read controls run first.
Generated application/library/client units pass their ownership gates before
native compilation. No control with invalid memory operations is executed.

Optional locks/tagged-union/configured low-level properties retain their
[documented adoption boundaries](../koichiro-configured-safety.md). Null checking
is part of the ordinary checker analysis. The frontend's reported modeled
ownership counters remain `memoryFunctions=0, verified=0`; file-wide opt-in and
clean findings are the configured acceptance gate, not a whole-compiler static
memory-safety proof. Runtime checks supply separate evidence on executed paths.

Kenbi is rebuilt in release mode from a fresh **21-file** source/package snapshot
of sibling revision `e20255f436483138d7c331dd54148c3c5341811c`.
After the final run, every snapshot source/package file matches both current
working sources and the committed revision; all frontend source/header files
also match the verified manifest.

- Sorted, indented JSON checker source/package manifest SHA-256:
  `4f8be5b8c6e7f21f970d4c60cb65a2b4bcec3aeab623d9b42caa0e981e1ae364`.
- Checker binary SHA-256:
  `52ca95e0a852ebd2e8a646bb64cc8c4d47143739f4992770d2280469c56a5f37`.
- Frontend source/header manifest, 288 files:
  `e64029869d3b4866efbcdd6967e36f98ea5cda95feb4832704854a02860323f0`.

Host tools: Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Nim 2.2.10 and
Valgrind 3.18.1 on Linux amd64. Host verification is not target execution,
MMIO, total memory, transitive stack, arbitrary foreign-library or WCET evidence.

## Progress accounting

The unchanged 48-goal source catalog remains **two supported / 46 partial /
zero pending**: **4.2% fully closed stated goals / 100% first-use reach**.
Ten partial scopes expand. Two existing builtin spellings gain new receiver and
composition forms; no new method spelling or broad complete-goal credit is
counted. Selected low/high-level correspondence denominators and acceptance
goals remain unchanged. These counts are not overall language completion,
C++ syntax coverage or API-size-weighted progress.

## Reproduction

With a current explicitly selected Kenbi:

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendBoundedObservations$' -count=1 -timeout=40m -v
go test -buildvcs=false ./kir ./internal/sourcecompiler -run '^Test(Bounded.*|LazyOwner.*|OwnerSelection.*|SelectValidation|SelectGenericCollectionCondition|SelectScalarRoundtrip|SelectDynamicArrayRejections|OwnedRecordValidation|OwnedRecordConstructionTransfersFields|OwnedBorrowInferenceAndValidation|OwnedBorrowRejections|FloatingNeighborOwnershipSequencing|FloatingMinMaxOwnershipSequencing|NativeObjectPrivateSignaturesAndSequencing|DynamicExtractOwnershipSequencing|OrderedConstraintValidationAndTransport)$' -count=1
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source
```

## Temporary cleanup

Task-owned checker snapshots, compiler outputs, caches, probes and logs were
removed after recording the results: **2 temporary roots / 3467 files /
308189280 logical bytes** (about 293.9 MiB). No other temporary prefixes
were removed.
