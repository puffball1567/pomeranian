# Owner-valued conditional verification

Date: 2026-11-03

This report covers conditional results transferring a whole Box, BoundedBox or
supported owning record, plus selected constructors/literals and direct factories.
Only the reached branch runs. A transferred source becomes unavailable after
the join until reinitialization; unselected local owners retain their normal
scope-based cleanup. See [the contracts](../cpp-owner-selection.md) and
[runnable example](../../examples/owner-selection.kirsrc).

## Executed native comparisons

The final `TestCPPFrontendOwnerSelection` run passes:

| Scope | Inputs and observations | Executed native modes |
| --- | --- | --- |
| Selection, factories and records | 1,550 inputs; full result fields, embedded-NUL strings and factory traces; same-source/nested selections, selected constructors, consuming factories, record-field swaps, callback-local selection and nine Box payload families | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded owners | 1,550 inputs each at capacities zero, one and two; eight full values/flags, moved/empty alternatives, lazy construction, scoped release, consuming selector and slot reuse | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Library | 1,550 inputs; separately compiled public C++ client/library and scalar C ABI wrapper; full string/value reference and additional selected scalar result | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Example | Expected result 42; inferred consuming parameters and selected variable/constructor transfer | Clang O2 with UBSan, ASan/UBSan, full Valgrind |
| Previous lazy-owner values | 1,550 inputs; complete values/traces, guard borrows, conditional consumption, generic imports and container composition | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Previous owning records | 257 boundary/seeded inputs; existing construction, calls/transfers, replacement, value snapshots and long embedded-NUL storage | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |

The main corpus comprises 13 signed boundary/interior inputs, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Payloads use remainder 1000
to keep value calculations bounded while full-width callers are exercised.
Rows can repeat and are not exhaustive integer-domain coverage. All output
fields and bytes are compared without checksums or tolerances.

References are handwritten Go using ordinary values, explicit branch evaluation,
record data and width-specific conversions. They do not reproduce KIR inference
or C++ emission. The nine payload families are boolean plus signed/unsigned
8/16/32/64-bit integers. The bounded reference independently models observable
capacity/lifetime results rather than relying on Go GC timing. It distinguishes
an unselected local retaining its slot from an unreturned consuming parameter
being destroyed at callee return. Zero capacity yields checked false/zero values.
Canonical KIR encode/decode/re-encode remains stable.

## Compiler, inference and rejection checks

The checked source pipeline accepts **17 module graphs** and rejects **17**:
**five frontend rejections / 12 checked-KIR rejections**. Fixtures explicitly
record the rejection stage and require no partial C++ output. Compiler-self
ASan/UBSan and full Valgrind pass on all **34 raw frontend graphs** (29 successful
raw-KIR outputs / five frontend rejections). Raw outputs, diagnostics and exit
statuses match ordinary baselines exactly. The 12 graphs with raw success but
required KIR rejection never reach generated-code compilation or execution.

Positive graphs cover variable/same-source/nested alternatives, fresh and
factory results, guard mutation, reinitialization, immediate reads, inferred
consuming calls, owning-record literals/variables and contextual uint8 construction.
Negative graphs retain reads after possible movement, moved/observed candidates,
repeated transfers, self-dependent replacement, partial fields, overlapping
exclusive uses, mutable arguments requiring variables, captured owners,
owner-bearing arrays, conditional references and mismatched guard/branch types.
Existing rejection suites also pass: **23 scalar-owner cases / 15 owning-record
cases**. Counts overlap and are not syntax or API coverage percentages.

KIR tests include **21 owner-state cases across three owner families**, nine
constructor/transport families, consumption inference for both selecting
parameters, typed structured moves, forbidden branch kinds, malformed empty
selectors and ordered record-field staging. Explicit read/mutable borrows cannot
be consumed. Const bindings retain transfer capability. Native-owner and reference
result restrictions remain in force. Existing lazy/borrow/numeric/record/generic
checks also pass. Old unsupported-selection negatives now test actual reads of
transferred sources, while supported selection forms have positive coverage.

The nested-dynamic-value rejection fixture was also aligned with its existing
copyable nested-array contract: nested values pass, arrays containing owners
still reject. No production collection/type constraint is weakened.
Focused KIR tests pass in **0.128 seconds**, and source-profile checks in
**0.011 seconds**. Hosted ordinary/bounded selection is accepted; strict
freestanding selection storage remains rejected. No total heap/stack/WCET or
cross-target guarantee is inferred from these host checks.

Coverage-report tests pass in **16.650 seconds**. Sourcecompiler, sourcecli,
cppbindings, hakuryu and kir-source package tests and printf vet also pass.
The `hakuryu` CLI emits owner-valued checked KIR and structured executable C++
for the example. This is focused verification, not a full-suite or unrestricted
frontend-test vet claim.

## C++ construction and checker evidence

Variable alternatives move into a typed immediate `if/else` result; fresh
constructors and direct calls retain value returns. Ownership inference and
branch-local analysis validate the guard and each alternative before joining
possible moved states. There are no user move/release annotations or runtime
join flags. Public signatures retain their existing value-only restrictions.

Existing owner fields now bind compiler-local references before moving directly
into the final aggregate. Other field expressions retain source evaluation order
and typed snapshots, while alias validation prohibits observations/mutations of
those owner sources. This removes an intermediate move per existing owner field
without storing a reference in the result. Fresh field constructors retain their
existing value staging and automatic cleanup.

The [checker observation record](kenbi-lazy-owner-expression.md#intermediate-owning-record-field-moves)
captures an isolated generated-KIR comparison. The original valid two-step
transfers produce two `DOUBLE_MOVE` errors and two `UNKNOWN_VAR` advisories;
four of six adopted flows verify. Direct destination transfer produces zero
findings and verifies six of six. Both check 35 function-name entries in file-wide
ownership mode, with zero unchecked names and zero unsafe vouches. Rejected
probe code is static-only and never compiled or executed. Production generated
code passes the ordinary gates without suppression or configuration overrides.

## Tools, timing and exclusions

The final frontend package passes in **993.738 seconds**, including setup;
the root test takes **879.97 seconds**. Compiler memory checks take
**391.29 seconds**, including ASan/UBSan **322.66 seconds** and full Valgrind
**68.29 seconds**. Seven LSan groups are **skipped** after independent runtime
controls report the environment's ptrace diagnostic. These are not leak-free
results. ASan uses `detect_leaks=0`; full Valgrind supplies the executed leak
checks. No test intentionally crashes a native process or exhausts an
allocation/loop limit. Checked pool unavailability returns normally.

Kenbi was rebuilt from a fresh **21-file** source/package snapshot. After
verification, every file matches both the working source and committed content
of sibling revision `e20255f436483138d7c331dd54148c3c5341811c`.

- Sorted source/package manifest SHA-256:
  `ba01c9aa3c911b6de513436125112223d0bb6fc2617b5d483c0ce157d80bfddd`
- Checker binary SHA-256:
  `c3a4c77ffc1dff2254b91d16af8846f400afa279e3cf15d42845d6134caa06b4`

The pre-compilation gate checks **161 translation units / 541 reported
function-name entries**, with file-wide ownership, zero unchecked names, zero
findings and zero unsafe vouches. Generated programs and separate client/library
units pass gates before compilation. Other static axes remain off in this
frontend configuration; function-name counts are not syntax or source-line
coverage. The double-free checker control and rejected staging probe are
static-only and separate from the clean production gates.

## Progress accounting

Source progress remains **2 supported / 46 partial / 0 pending** of 48:
**100% first-use reach / 4.2% closed stated goals**, not overall language
completion. Ten scopes expand: `automatic-ownership`, `borrowing-aliases`,
`blocks-conditionals`, `direct-functions`, `returns`, `aggregates`,
`closures-function-values`, `cpp-bounded-memory`, `c-abi-exports` and
`local-bindings`. Existing syntax gains new owner-valued compositions; no new
builtin/method spelling or fully closed broad row is counted. Collection counts
remain **37 Array / eight Map / 31 string spellings (76 methods)**, with three
properties separate. Selected correspondence remains **6 supported / 20 partial /
11 pending** at the low level and **0 supported / 18 partial / 0 pending** at
the high level. Denominators and acceptance goals remain unchanged.

## Reproduction

```sh
export KIR_KENBI=<path-to-fresh-kenbi>
go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendOwnerSelection$' -count=1 -timeout=40m -v
go test -buildvcs=false ./kir ./internal/sourcecompiler -run '^Test(OwnerSelection.*|LazyOwner.*|SelectValidation|SelectGenericCollectionCondition|SelectScalarRoundtrip|SelectDynamicArrayRejections|OwnedRecordValidation|OwnedRecordConstructionTransfersFields|OwnedBorrowInferenceAndValidation|OwnedBorrowRejections|FloatingNeighborOwnershipSequencing|FloatingMinMaxOwnershipSequencing|NativeObjectPrivateSignaturesAndSequencing|DynamicExtractOwnershipSequencing|OrderedConstraintValidationAndTransport)$' -count=1
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source
```

Task-owned checker snapshots, compiler outputs, caches, static probes and logs
were removed after recording the results: **31 temporary roots / 3428 files /
301888807 logical bytes** (about 287.9 MiB). No other temporary prefixes were removed.
