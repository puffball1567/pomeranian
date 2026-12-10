# Conditional read-only reference verification

Date: 2026-11-04.

The existing typed `select` now admits matching scalar Ref results. The
[language contract](../cpp-reference-selection.md) keeps every possible origin
lexically observed, including unselected alternatives and aliases. Temporary
selections expose all candidate borrows to enclosing exclusive-use checks.

## Behavioral corpus

| Scope | Compared observations | Native modes |
| --- | --- | --- |
| Conditional observations | 1,550 inputs; complete strings with 22 numeric values, long/NUL labels and array contents; nine payload families with six values each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded composition | 1,550 inputs at each capacity 0/1/2; five values/flags, full text and zero occupied slots after return | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI observations, with no private owner/Ref in public headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Existing direct field references | 1,550 inputs; complete strings, 25 numeric values and nine payload families | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Runnable example | 42 after conditional/null observation ends and both candidate fields are replaced | Clang O2 with UBSan, ASan/UBSan, full Valgrind |

The finite corpus combines 13 boundary/interior values, the inclusive -512..512
sweep and 512 seeded signed bit patterns. Main arithmetic uses remainder 1000;
typed paths retain full-width values and fixed-width wrapping. Payload families
are boolean and signed/unsigned 8/16/32/64-bit integers. Results use full byte
and numeric equality rather than checksums or tolerances. This is not exhaustive
integer-domain coverage.

The handwritten Go oracle uses ordinary pointers to struct fields, explicit
branches and ordinary updates. A guard counter checks that conditions run once
and nested guards run only when reached. Equal-valued distinct fields test
storage identity independently of payload equality. The corpus covers aliases,
null presence/read/equality, nested choices, direct Ref parameters, forwarded
calls, transient checked reads, lazy scalar snapshots, callback-local views,
scope-ended replacement/metadata updates and later whole-record movement.
The oracle does not implement KIR's analyzer/emitter. Lexical restrictions are
checked independently from runtime output comparisons.

## Static and compiler-memory checks

Twelve new source flows reject without partial C++: three in the frontend and
nine in checked KIR. They cover mutation/transfer of either candidate, aliases
after last read, metadata/other-field writes, Box replacement, conflicting
transient call arguments, a moved alternative, a temporary field base,
container storage and outer capture. The existing scalar-reference rejection
and return-escape groups also run. Their previous conditional/null rejection
case now checks rejection of mutation during that selected observation.

Compiler-memory fixtures comprise **13 graphs**: one accepted three-module
graph, three frontend rejections and nine raw frontend successes that must fail
checked KIR. Inputs are recreated inside the compiler-memory subtest lifetime.
The compiler under memory tools must preserve baseline raw KIR bytes,
diagnostics and ordinary exit status for every graph. No rejected source flow
is compiled into a native workload.

KIR transport/emission tests cover **18 combinations**: nine payload families
with either two owner origins or an owner/null choice. Other checks cover
deduplicated nested origin unions, immutable aliases/flow copies, protection of
both candidates, freedom of unrelated/null-only origins, expression alias
conflicts, scope-ended updates and rejection when a guard consumes a candidate
before its reference can be created. Existing staging tests use the new
origin-set representation. Fifty selected KIR ownership/sequence tests pass,
including fixed/dynamic collections, Maps, bounded observations, record
merge/projections, lazy ownership and owner selections.

## Implementation and limits

[Reference flow](../../kir/reference_flow.go) stores immutable sorted candidate
sets and unions both selected branches. [Ownership effects](../../kir/ownership_effects.go)
exposes each candidate to ordinary expression alias checks.
[Select validation](../../kir/conditional_expression.go) accepts matching Ref
types without changing owner transfer rules. Existing source parsing, checking,
lowering and C++ conditional emission already preserve this expression shape;
no C++ frontend source change or new KIR opcode is needed.

Runtime selection copies the existing private `const T*` descriptor and adds no
allocation, reference count, dynamic borrow registry or manual release. Owner
origin sets exist only during compilation. All candidates remain frozen even
with a constant guard. References still cannot escape, rebind, enter
aggregates/containers/captures/generic specializations/native ABI, or participate
in general owner loop/switch joins. Null literals still require contextual
typing. Configured low-level C++ verification is not newly enabled.

Ten partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**, or **4.2% fully closed goals / 100% first-use reach**.
Selected low-level rows remain 6 closed / 20 partial / 11 pending; high-level
rows remain 0 closed / 18 partial / 0 pending. These are explicit-scope counts,
not overall completion, exhaustive C++ syntax coverage or effort estimates.

## Checker provenance

Kenbi revision: `97a291f6f72669b6ae9921a09a721814db23d9c7`. A fresh **21-file**
working source/package snapshot, including its Nim 2.2 minimum requirement,
is built with Nim 2.2.10. Sorted, indented JSON manifests use no final newline.

- Checker source/package manifest SHA-256:
  `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Rebuilt release checker binary SHA-256:
  `997828d217ce12b5b27cbece443260c724b066bb92cea72b03372aa8c8a5d181`.
- Frontend source/header manifest: **288 files**, relative keys, SHA-256
  `a4fab62a4e0da91ec712068060e3f0ec6246c09404412bb39df02b63d0d39858`.

The mandatory gate checks **161 translation units / 541 reported function-name
entries** with file-wide ownership, bounds and initialisation, zero unchecked
entries, zero findings and zero unsafe vouches before frontend compilation.
Static-only double-free, unvalidated-index and uninitialized-read controls run
first and are never compiled. Generated owner-bearing applications and library
clients pass their ownership gates before compilation. The frontend's modeled
counters remain `memoryFunctions=0, verified=0`: a clean development gate is not
a whole-compiler static safety proof. See [configured boundaries](../koichiro-configured-safety.md).

The normal `kenbi` CLI remains in use without a `knbp` dependency. No configured
C++ effects, manual-block, WCET or target hardware guarantee is added by this
feature or verification run.

## Executed results

The corrected focused frontend package passes in **567.408 seconds**, including
its mandatory pre-compilation gate. The feature root takes **474.32 seconds**:
inputs/ordinary frontend build **149.25**, effects **15.56**, three bounded
capacities **31.06**, library **14.48**, direct-field regression **16.94**,
scalar-reference rejections **0.07**, example **3.75**, and compiler memory
**243.21 seconds**. Compiler ASan/UBSan takes **221.28** and full Valgrind
**21.73 seconds**. All 13 compiler graphs preserve baseline KIR bytes,
diagnostics and ordinary exit status.

All executed generated-code and compiler-memory modes pass without reported
memory errors or leaks. Full Valgrind enables all leak kinds as errors with
exit 99. ASan uses `detect_leaks=0`; seven LSan groups skip after runtime
controls report the ptrace restriction: effects, three bounded capacities,
library, direct-field regression and compiler memory. These skips provide
**no leak-free evidence**; executed full Valgrind checks supply leak evidence
for the exercised paths. No workload intentionally crashes or reaches a native
loop/allocation failure limit.

Focused KIR tests pass in **0.365 seconds**; fifty selected ownership/staging
tests pass in **0.506 seconds**. A further reference-selection/consumed-guard
run passes in **0.081 seconds**. Related package checks pass: sourcecompiler
**0.062**, sourcecli **0.018**, cppbindings **0.127**, hakuryu **0.007**, kir-source
**0.005**, and the corrected coverage report **11.932 seconds**. Printf vet
passes for KIR, frontend tests and these packages. These are focused checks,
not a full regression suite or unrestricted-vet claim. Verification durations
are not application throughput, WCET or total stack/heap bounds.

The public CLI emits checked KIR containing Ref-valued `select`, then executable
C++. Kenbi checks that C++ before compilation: file-wide ownership, 28 reported
function entries, zero unchecked entries/findings/vouches. Bounds and
initialisation are off for this generated example gate, unlike the frontend
gate above. Clang O2, ASan/UBSan and full Valgrind then return exactly `42\n`.
The CLI's strict freestanding mode rejects the same hosted example without
emitting C++.

An earlier batch stopped its effects/library fixtures because they attempted
unsupported owner-bearing source type exports; it is not counted as a passing
batch. Fixtures now keep the owning Resource alias private and export operations
instead. The complete corrected batch includes compiler-memory verification.
Coverage bookkeeping was also regenerated after its expected source-scope
changes; no denominator or fully closed-goal credit was added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendReferenceSelection$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(ReferenceSelection.*|OwnerFieldReferences.*|ScalarReference(Validation|RejectsLifetimeViolations)|OwnedFieldReplacement.*|OwnerProjections.*|OwnedBorrow(InferenceAndValidation|Rejections))$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches and logs were removed
after recording the results: **one temporary root plus its marker / 3,362 files /
328,067,951 logical bytes** (about 312.9 MiB). No other temporary
prefixes were removed.
