# Lazy temporary-owner verification

Date: 2026-11-03.

This batch connects temporary Box values and supported whole owning records to
copy-value conditional operands. Checked calls retain borrow/consume contracts;
Box reads may observe constructors, factories and selected whole owners. Existing
boolean short circuit is exercised alongside these conditional compositions.
See [the language contract](../cpp-lazy-owner-temporaries.md).

## Static checker configuration

All **161 frontend translation units / 541 reported function-name entries** now
opt in file-wide to three mandatory axes: **ownership, bounds and initialisation**.
The pre-compilation gate requires affirmative scope records for every file and
axis, equal reported checked/name counts and no unchecked names. Missing scope
metadata fails rather than treating an empty findings list as evidence that the
required checks ran. The final gate reports zero findings and zero unsafe vouches.

Three static-only controls require the checker to detect `DOUBLE_FREE`,
`UNVALIDATED_INDEX` and `USE_OF_UNINITIALIZED` before it can accept implementation
files. These invalid sources are never compiled or executed. Ten subprocess
failure cases verify rejection before any test starts and cleanup on failure;
additional scope tests reject individually missing, disabled or partial axes.

The initial isolated bounds/initialisation opt-in reported one
`UNVALIDATED_INDEX` in command-line argument parsing. The code already checks
`i < argc`; the pointer's element-count contract was missing. Adding
`@counted_by(argv: argc)` records the real argument-buffer relation, and checking
`main.cpp` then reports no findings. No unsafe exemption or checker suppression
is used, and no checker defect or confirmed out-of-bounds access is inferred
from the missing contract.

The checker budget increases from three to five minutes for the growing full
inventory. The first three-minute run stopped in the gate before any C++ tests
or compilation. A timeout remains a hard failure, now with an explicit deadline
diagnostic. Application execution budgets remain unchanged.

The optional locks and tagged-union axes remain off in this frontend setup.
Null checking is part of ordinary Kenbi analysis and uses nullable/nonnull
contracts where declared. Configured effects, MMIO, transitive stack and other
low-level checks retain their [separate adoption boundaries](../koichiro-configured-safety.md).
Generated application/client units retain their existing ownership gate before
native compilation; this change does not enable the new frontend axes on every
generated or imported source. KIR checks and runtime instrumentation remain
independent checks of those paths.

The frontend gate reports `memoryFunctions=0, verified=0`: these are the tool's
modeled ownership-flow counters, not function-name adoption or memory-access
coverage. File-wide opt-in and clean findings do not establish a whole-compiler
static memory-safety proof. Under the development acceptance policy, correctly
configured clean checking satisfies the static gate without adding artificial
contracts to increase these counters.

## Native comparisons

| Scope | Inputs and observations | Executed modes |
| --- | --- | --- |
| Conditional operands | 1,550 inputs; complete numeric result strings and ordered factory traces; nine Box payload families; temporary reads, nested owner selections, borrowed/consumed whole records and record factories | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded temporary arguments | 1,550 inputs each at capacities zero, one and two; all twelve values/flags, selected allocation, full-expression lifetime, callee consumption, guard cleanup and subsequent slot reuse | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 inputs; complete public C++ result string plus private temporary-owner computation exposed through a scalar C ABI wrapper | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Runnable example | Expected result 42; temporary guard and selected borrowed constructor arguments | Clang O2 with UBSan, ASan/UBSan, full Valgrind |

References are handwritten Go with ordinary values and explicit branching,
not generated KIR or an emitter simulation. The corpus has 13 signed
boundary/interior cases, the inclusive -512..512 sweep and 512 seeded signed
bit patterns. Payload arithmetic uses remainder 1000 to stay bounded; rows may
repeat and do not cover the entire integer domain. Boolean and signed/unsigned
8/16/32/64-bit conversions are compared explicitly. Record labels include an
embedded NUL and contribute their full byte length to the numeric score; this
batch does not independently return/compare every record label byte.

The bounded reference models observable capacity and lifetime explicitly rather
than relying on Go GC timing. A const-reference argument temporary on the left
of `&&` occupies its slot until that full expression ends, so a second reached
allocation needs another slot. A structured `?:` guard ends before its selected
branch begins, and its temporary is released before a branch allocation. Zero
capacity returns normal absent/zero results. No native process is intentionally
crashed or driven into an allocation/loop limit.

## Validation, compiler and driver checks

Source fixtures contain **22 graphs: 12 accepted / one frontend rejection /
nine checked-KIR rejections**. Negative cases cover moved/observed owners,
possible-move joins after nested selected arguments, temporary mutable arguments,
partial field transfers and unordered conflicting aliases. Rejection requires
no partial C++ output and checks the expected diagnostic stage. The previous
lazy-owner source graphs also pass: **35 graphs / 14 accepted / four frontend
rejections / 17 KIR rejections**. Owner-selection regression graphs pass:
**34 graphs / 17 accepted / five frontend rejections / 12 KIR rejections**.
These are validation graphs, not additional native differential corpora.

Compiler-self ASan/UBSan and full Valgrind compare raw output, diagnostics and
ordinary exit status against plain baselines for all 22 graphs. Twenty-one
graphs produce raw KIR and one is rejected by the frontend. Nine raw successes
must subsequently fail checked KIR and are never compiled as generated C++.

KIR checks cover nine constructor/observation transport families and twelve
nested-transfer flows across Box, BoundedBox and owning-record argument families
with read or consuming callees. Bare owners do not become copyable operands;
partial/native/reference forms and owner-specialized generics remain rejected.
Existing scalar/dynamic/generic select tests now positively cover newly admitted
temporary guards/arguments while retaining invalid metadata, owner-containing
collections and unsupported generic specializations as negative cases.

Focused KIR/ownership/numeric/record regressions pass in **0.136 seconds**;
source-profile checks pass in **0.031 seconds**. Ordinary hosted temporary
selection emits C++, while strict freestanding storage remains rejected.
Related package tests pass: coverage report **21.283 seconds**, sourcecompiler
**0.077**, sourcecli **0.026**, cppbindings **0.178**, hakuryu **0.008** and
kir-source **0.012**. Printf vet passes for these packages, KIR and frontend
tests. This is focused verification, not a full-suite or unrestricted-vet claim.

The `hakuryu` CLI emits checked KIR and structured C++ for the example using
the same already-gated frontend binary; no additional frontend compilation is
needed for that smoke check.

## Final run and exclusions

The final focused frontend package passes in **968.031 seconds**, including
the pre-compilation gate. The temporary-owner root takes **740.06 seconds**;
its input stage includes the ordinary frontend build and takes **252.56 seconds**.
Compiler memory checks take **404.14 seconds**, including ASan/UBSan
**361.63 seconds** and full Valgrind **42.13 seconds**. All executed native and
compiler memory modes pass with exact ordinary-result/diagnostic comparisons.

Six LSan groups are **skipped** after independent controls report the runtime's
ptrace restriction: main effects, three bounded capacities, separate library
and compiler memory. These skips are not leak-free evidence. ASan runs with
`detect_leaks=0`; full Valgrind provides the executed leak checks. The example's
three selected modes do not include an LSan attempt.

## Checker provenance

Kenbi is rebuilt in release mode from a fresh **21-file** source/package snapshot
of sibling revision `e20255f436483138d7c331dd54148c3c5341811c`. The snapshot is
checked against the working sources after verification.

- Sorted, indented JSON source/package SHA-256 manifest:
  `4f8be5b8c6e7f21f970d4c60cb65a2b4bcec3aeab623d9b42caa0e981e1ae364`.
- Checker binary SHA-256:
  `c8cd3dc10085bc3da9df9eefc454c432d0a92717b13c14737853bdcde209617e`.
- Frontend source/header manifest, 288 files:
  `9ab6504f6d748cff59af86cd1e7057f262098ff3a10871c3d2b78114edf3ea6e`.

Host tools: Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Nim 2.2.10 and
Valgrind 3.18.1 on Linux amd64. Host checks are not cross-target execution,
WCET, total stack/heap or arbitrary imported-library guarantees.

## Progress accounting

The unchanged 48-goal checklist remains **two supported / 46 partial / zero
pending**: **4.2% fully closed goals / 100% first-use reach**, not overall
language completion. Ten partial scopes expand through new owner argument
compositions; no broad goal is reclassified as complete and no method spelling
is added. Existing method/property and low/high-level correspondence denominators
remain unchanged. The C++ frontend already represents these typed source forms;
the new KIR admission connects them to existing ownership flow and emission.

## Reproduction

With an explicitly selected, current built Kenbi:

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontend(Kenbi|KenbiOwnershipScope|GateFailures|LazyOwnerTemporaries)$' -count=1 -timeout=40m -v
go test -buildvcs=false ./kir ./internal/sourcecompiler -run '^Test(LazyOwner.*|LazyOwners.*|OwnerSelection.*|SelectValidation|SelectGenericCollectionCondition|SelectScalarRoundtrip|SelectDynamicArrayRejections|OwnedRecordValidation|OwnedRecordConstructionTransfersFields|OwnedBorrowInferenceAndValidation|OwnedBorrowRejections|FloatingNeighborOwnershipSequencing|FloatingMinMaxOwnershipSequencing|NativeObjectPrivateSignaturesAndSequencing|DynamicExtractOwnershipSequencing|OrderedConstraintValidationAndTransport)$' -count=1
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source
```

## Temporary cleanup

Task-owned checker snapshots, compiler outputs, caches and logs were removed
after recording the results: **2 temporary roots / 3682 files /
324735597 logical bytes** (about 309.7 MiB). No other temporary prefixes
were removed.
