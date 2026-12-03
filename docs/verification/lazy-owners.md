# Conditional automatic-owner value flow verification

Date: 2026-11-03

This report covers existing Box variables used by value conditionals (`?:`)
and boolean short circuit (`&&`, `||`). Read/mutable borrows end before the
selected next path; alternative consuming calls join possible moved states.
An owner that might be consumed cannot be read again until reinitialization.
Results remain ordinary values. See [the contracts](../cpp-lazy-owners.md) and
[runnable example](../../examples/lazy-owners.kirsrc).

## Executed comparisons

The final `TestCPPFrontendLazyOwners` run passes:

| Scope | Inputs and observations | Executed native modes |
| --- | --- | --- |
| Automatic-owner effects | 1,550 signed inputs; complete returned values and mutation traces, nested lazy guards, conditional transfers/reinitialization, callback-local owners, generic imports, strings/records/fixed and dynamic arrays, floating neighbors | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded owners | 1,550 inputs each at capacities zero and one; seven checked value/flag fields, alternative mutations/consumes, empty-pool results and automatic slot reuse | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Library | 1,550 inputs; separately compiled public C++ client/library and scalar C ABI wrapper, with the full value reference and additional transfer/reinitialization result | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Example | Expected result 42; read/mutable guard borrows, alternative consumption and restored owner binding | Clang O2 with UBSan, ASan/UBSan, full Valgrind |
| Previous floating neighbors | 16,638 rows × two widths × four operations × direct/generic variants; exact non-NaN bits and NaN classification | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |

The automatic-owner corpus comprises 13 signed boundary/interior inputs,
the inclusive -512..512 sweep and 512 seeded signed bit patterns. The source
and reference reduce the payload by remainder 1000 so value calculations stay
bounded while full-width caller inputs are exercised. Rows can repeat; this is
not exhaustive integer-domain coverage. All result fields and trace values
are compared, without checksums or floating tolerances.

References are handwritten Go using ordinary values, explicit conditional
evaluation and `math.Nextafter`. They do not reproduce KIR ownership inference
or C++ emission. Both outcomes of lazy guards are exercised. Trace tags identify
the selected call path and ordering, and the trace remains representable.
The bounded reference independently calculates zero/one-slot results and the
observable slot release at consuming-call return; it does not depend on Go GC
timing. The previous neighbor matrix retains its separately documented
[C++-equivalent Go sign/neighbor contract](floating-neighbors.md).

## Compiler and ownership validation

The checked source pipeline accepts **14 module graphs** and rejects **21**:
**four frontend rejections / 17 checked-KIR rejections**. Fixtures explicitly
record which stage must reject and require no partial C++ output. Invalid
ownership graphs never reach generated-code compilation or execution.

Compiler-self ASan/UBSan and full Valgrind pass on all **35 raw frontend graphs**
(31 successful raw-KIR outputs / four frontend rejections). Raw outputs,
diagnostics and exit statuses match ordinary baselines exactly. The 17 graphs
whose raw KIR must fail subsequent safety validation are also covered in
the separate source-driver checks. Success of raw IR generation is not treated
as source acceptance.

Positive graphs include guard observations/mutations, alternative mutable and
consuming calls, nested alternatives, post-join reinitialization, strings,
checked bounded records, generic imports and callbacks with local owners.
Rejections cover a read after possible consumption in either branch or a
short-circuit RHS, consumption in a guard followed by a read, double consumption
within a path, conflicting call arguments, enclosing unordered aliases,
const mutation, mutation with a live Ref, moved inputs, owner-valued results,
temporary-owner operands, conditional references and invalid guard/branch types.

Focused KIR checks include 13 conditional ownership cases and ten boolean
short-circuit cases, post-join reads, direct Box/bounded/native/temporary/type-argument
boundaries and canonical transport. Existing scalar/generic conditionals,
native-owner restrictions, staged numeric ownership, bounded/extraction borrowing
and const/reference checks also pass. The generic collection-condition fixture
now explicitly uses its existing `comparable` element contract and checks that
`any` remains rejected; no production comparison constraint is weakened.

Focused KIR tests pass in **0.020 seconds**, and source-profile checks in
**0.003 seconds**. Hosted conditional Box emission is accepted; the strict
nonallocating source profile remains rejected. These checks do not establish
general freestanding ownership, total stack/heap bounds or WCET.

Coverage-report tests pass in **9.468 seconds**. Related sourcecompiler, sourcecli,
cppbindings, hakuryu and kir-source package tests and printf vet pass. The `hakuryu` CLI emits checked
lazy KIR and structured executable C++ for the example. This is focused
verification, not a full-suite or unrestricted frontend-test vet claim.

## C++ lowering and checker behavior

The frontend already represented these expressions. KIR now validates direct
Box operands and forks/joins ownership flow for lazy paths. C++ value selection
with Box operand trees uses an immediately invoked `if/else` lambda; boolean
short circuit and selection without Box operands retain their native operators.
No runtime moved-state flags, user lifetime annotations or separate heap guard
allocation are introduced. Existing calls, owners and containers retain their
storage/copy costs.

A [static-only Kenbi reproducer](kenbi-lazy-owner-expression.md) demonstrates
that the checker reports `DOUBLE_MOVE` for mutually exclusive ternary moves of
a wrapped owner, while its structured equivalent verifies all four adopted
flows with the same file-wide configuration. The rejected form is not compiled
or executed. Production generated-code gates pass with the structured form,
zero findings and no verification overrides.

## Tools, timing and exclusions

The final frontend package passes in **529.920 seconds**, including setup;
the root test takes **452.37 seconds**. Compiler memory checks take
**256.93 seconds**, including ASan/UBSan **205.70 seconds** and full Valgrind
**51.00 seconds**. Six LSan groups are **skipped** after independent runtime
controls report the environment's ptrace diagnostic. These are not leak-free
results. ASan uses `detect_leaks=0`; full Valgrind supplies the executed leak
checks. No test intentionally crashes a native process or exhausts an
allocation/loop limit. Zero-capacity pool checks return normal failure values.

Kenbi was rebuilt from a fresh **21-file** source/package snapshot. After
verification, every file matches both the working source and committed content
of sibling revision `e20255f436483138d7c331dd54148c3c5341811c`.

- Sorted source/package manifest SHA-256:
  `ba01c9aa3c911b6de513436125112223d0bb6fc2617b5d483c0ce157d80bfddd`
- Checker binary SHA-256:
  `39a6e5e6d738b574b348c1a8775f5a089016f15d831942875bec9bc396d45b2e`

The pre-compilation gate checks **161 translation units / 541 reported
function-name entries**, with file-wide ownership, zero unchecked names, zero
findings and zero unsafe vouches. Generated programs and separate client/library
units pass gates before compilation. Other static axes remain off in this
frontend configuration; function-name counts are not syntax or source-line
coverage. The double-free checker control and false-positive reproducer are
static-only and separate from the clean production gates.

## Progress accounting

Source progress remains **2 supported / 46 partial / 0 pending** of 48:
**100% first-use reach / 4.2% closed stated goals**, not overall language
completion. Ten existing scopes expand: `automatic-ownership`,
`borrowing-aliases`, `blocks-conditionals`, `direct-functions`,
`portable-generics`, `aggregates`, `closures-function-values`,
`cpp-bounded-memory`, `c-abi-exports` and `local-bindings`.
Existing operators gain new safe compositions; no new builtin/method spelling
or fully closed broad row is counted. Collection method counts remain
**37 Array / eight Map / 31 string spellings (76 total)**, with three properties
separate. Selected correspondence remains **6 supported / 20 partial / 11 pending**
at the low level and **0 supported / 18 partial / 0 pending** at the high level.
Denominators and acceptance goals remain unchanged.

## Reproduction

```sh
export KIR_KENBI=<path-to-fresh-kenbi>
go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendLazyOwners$' -count=1 -timeout=40m -v
go test -buildvcs=false ./kir ./internal/sourcecompiler -run '^Test(LazyOwner.*|SelectValidation|SelectGenericCollectionCondition|SelectScalarRoundtrip|FloatingNeighborOwnershipSequencing|FloatingMinMaxOwnershipSequencing|NativeObjectPrivateSignaturesAndSequencing|DynamicExtractOwnershipSequencing|OwnedBorrowInferenceAndValidation|OwnedBorrowRejections|OrderedConstraintValidationAndTransport)$' -count=1
go test -buildvcs=false ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./tools/coverage-report ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source
```

Task-owned checker snapshots, compiler outputs, caches, static probes and logs
were removed after recording the results: **25 temporary roots / 3470 files /
294298449 logical bytes** (about 280.7 MiB). No other temporary prefixes were removed.
