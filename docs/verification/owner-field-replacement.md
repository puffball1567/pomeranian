# Automatic Box field replacement verification

Date: 2026-11-03.

This batch connects direct scalar Box field assignment to whole-owner transfer,
RHS preparation and automatic release through C++ move assignment. The
containing record remains initialized and mutably borrowed. See the
[language contract](../cpp-owner-field-replacement.md).

## Behavioral corpus

| Scope | Complete observations | Passing executed modes |
| --- | --- | --- |
| Replacement and ownership effects | 1,550 inputs; full result strings with 24 numeric values, long/NUL labels, nested text and array contents; nine payload families × four typed values | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded composition | 1,550 inputs at each capacity 0/1/2; five values/flags and zero occupied bounded slots after every call | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; private owners absent from headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Existing copyable metadata updates | 1,550 inputs; complete strings, arrays, Maps, ordered selector/RHS traces and nine typed paths | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Runnable example | Result 42 after a helper consumes an incoming Box and replaces the caller's field | Clang O2 with UBSan, ASan/UBSan, full Valgrind |

The main corpus comprises 13 boundary/interior values, the inclusive -512..512
sweep and 512 seeded signed bit patterns: **1,550 finite cases**, not exhaustive
integer-domain coverage. Main arithmetic uses remainder 1000; typed paths
retain full-width values and fixed-width wrapping. Boolean and signed/unsigned
8/16/32/64-bit Box payloads are checked. No checksum or tolerance replaces full
output-byte and numeric comparisons.

Cases replace fields with fresh constructors, independent incoming variables,
read-borrowing factories and conditional selections. They cover forwarded and
recursive helpers, consumption of incoming parameters, unselected owner cleanup,
read-before-replace on the same field, reached-only factory traces, callback-local
records and later whole-record consuming returns. Labels, fixed/dynamic arrays,
Map values and nested metadata remain intact across Box replacement. Typed paths
replace each payload family repeatedly and compare the installed values.

The handwritten Go reference uses ordinary structs/scalars, explicit branches
and in-place field updates through a struct pointer. It does not implement KIR
or its ownership analyzer/emitter. Source-level owner availability is checked
separately, while dynamic tools check actual native allocation lifetimes. The
bounded reference models capacity explicitly: zero capacity yields ordinary
absent/zero observations and no occupied slots after return. No workload
intentionally crashes or drives a native loop/allocation limit into failure.

## Validation and compiler memory

Thirteen new source flows reject with no partial C++: const direct/helper
updates, moved destinations, reused or possibly transferred incoming owners,
partial field moves/self-move, called destination mutation/consumption during
RHS preparation, conflicting incoming field aliases and compound Box updates.
Two reject in the frontend and eleven in checked KIR. Existing metadata,
mutable-field and owning-record rejection groups also run; their corresponding
formerly unsupported field-assignment cases now check const-root rejection.
These are rejection counts, not syntax coverage percentages.

Compiler-memory fixtures comprise **14 graphs**: one accepted three-module
graph, two frontend rejections and eleven raw frontend successes that must fail
later checked KIR before native workload compilation. Inputs live within their
compiler-memory subtest. Baseline raw KIR bytes, diagnostics and ordinary exit
status are compared with the compiler under memory tools.

KIR tests cover **72 transport/emission cases**: nine payload types × two write
forms (`record-set`/`value-set`) × four incoming forms (fresh, variable, factory,
selection). They verify canonical round trips and record-borrow/incoming-consume
inference, including both selecting parameters. Nine additional cases reject
readonly/borrowed/moved destinations, borrowed incoming owners, partial input,
wrong payload type, compound updates and reuse after transfer. Emission checks
require RHS preparation before move installation and a single variable move.
The source driver retains strict freestanding rejection. Existing metadata,
mutable borrow, record spread/projection and value-path safety regressions pass.

## Results

The focused frontend package passes in **1026.160 seconds**, including its
mandatory pre-compilation gate. Its root takes **854.01 seconds**; the input
stage includes the ordinary frontend build and takes **304.40 seconds**.
Native groups pass: effects **43.64**, three bounded capacities **89.82**,
separate library **25.45**, metadata regression **28.78** and example **5.09
seconds**. New source rejections and existing metadata/mutable-field/owning-record
rejection groups all pass.

Compiler-self memory checks pass in **356.55 seconds**, including ASan/UBSan
**330.95** and full Valgrind **25.24 seconds**. All 14 graphs preserve baseline
KIR bytes, diagnostics and ordinary exit status. All executed generated-code
and compiler-memory modes pass without reported memory errors or leaks. Full Valgrind enables all leak kinds as errors with exit
99; ASan/UBSan checks native accesses and undefined behavior.

Seven LSan groups skip after runtime controls report the ptrace restriction:
effects, three bounded capacities, separate library, metadata regression and
compiler memory. They provide **no leak-free evidence**. ASan uses
`detect_leaks=0`; full Valgrind supplies the executed leak checks.

Focused KIR/ownership/path tests pass in **0.668 seconds**. Related package runs
pass: sourcecompiler **0.270**, sourcecli **0.062**, cppbindings **0.349**, hakuryu
**0.025**, kir-source **0.017** and coverage-report **22.447 seconds**. Printf vet
passes for these packages, KIR and frontend tests. These are focused checks,
not a full-suite or unrestricted-vet claim. Verification/build times do not
establish program throughput, target execution, WCET or total stack/heap bounds.

## Implementation and checker provenance

The [replacement validator/emitter](../../kir/owned_field_replacement.go) admits
matching direct scalar Box fields and independently available whole owners.
It prepares the incoming value, then installs it using move assignment. Existing
scalar Box move assignment releases the old allocation automatically. Shared
[record-write checks](../../kir/owned_record_writes.go) validate live mutable
roots and reject called RHS root invalidation; normal value ownership validation
consumes incoming variables and joins conditional moved states. Partial owner
fields never become independent incoming values. There is no source-visible
empty field, manual release, reference count or runtime borrow flag. Explicit
constructors retain their ordinary hosted allocation costs.

The common root checks were moved from `owned_metadata.go` to
`owned_record_writes.go` to reflect their use for both copyable metadata writes
and Box replacement. The existing frontend already represents typed assignments;
no source syntax or KIR opcode is added.

Kenbi release revision: `91bf1f2a756687793e324c26008f9f309a1a964b`. A fresh
**21-file** source/package snapshot matches current working and committed
sources. Sorted indented JSON manifests use no final newline.

- Checker source/package manifest SHA-256:
  `4f8be5b8c6e7f21f970d4c60cb65a2b4bcec3aeab623d9b42caa0e981e1ae364`.
- Rebuilt release checker binary SHA-256:
  `5a8db211ab6ba441d7269fa2bdc19abd6d988081848f6e0a52cde3630e5440b0`.
- Frontend source/header manifest: **288 files**, keys relative to `frontend/cpp`,
  SHA-256 `8ef4973b60d6a16ae2ad863a48e34f10105c7c6e398f27bb73329ef2e6a485bb`.

Before frontend compilation, the mandatory gate checks **161 translation units /
541 reported function-name entries**, with file-wide ownership, bounds and
initialisation, zero unchecked entries, zero findings and zero unsafe vouches.
Static-only double-free, unvalidated-index and uninitialized-read controls run
first and are never compiled. Generated application/library/client code passes
its ownership gates before compilation. The frontend's modeled counters remain
`memoryFunctions=0, verified=0`; clean configured checking is the development
gate, not a whole-compiler static memory-safety proof. See the
[configured boundaries](../koichiro-configured-safety.md).

## Progress accounting

The unchanged 48-goal catalog remains **two supported / 46 partial / zero
pending**: **4.2% fully closed stated goals / 100% first-use reach**. Ten partial
scopes expand; these are not overall completion, exhaustive C++ syntax coverage
or effort-weighted percentages. Selected low-level rows remain 6 closed /
20 partial / 11 pending; high-level rows remain 0 closed / 18 partial / 0 pending.
No method spelling, denominator or fully closed-goal credit is added. Earlier
source-scope summaries were updated to remove stale claims that all field
mutation or Box replacement remains rejected.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendFieldReplacement$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(OwnedFieldReplacement.*|OwnedMetadata.*|OwnerMutableProjections.*|OwnedBorrow(InferenceAndValidation|Rejections)|OwnedRecord(Validation|ConstructionTransfersFields)|OwnerProjections.*|OwnedRecordMerge.*|ValuePath(Validation|SafetyTraversal))$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches and logs were removed
after recording the results: **one temporary root plus its marker / 3,285 files /
189,228,752 logical bytes** (about 180.5 MiB). No other temporary
prefixes were removed.
