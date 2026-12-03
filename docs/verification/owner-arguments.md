# Stable owner argument sequencing verification

Date: 2026-11-05.

Direct nongeneric calls can combine existing concrete owner variables with
ordered stateful value arguments. Eligibility and reference staging preserve
the ordinary ownership validator and callee borrow/consume modes. See the
[language contract](../cpp-owner-arguments.md).

## Behavioral evidence

| Scope | Observations | Native modes |
| --- | --- | --- |
| Mixed owner/value calls | 1,550 inputs; complete strings containing 18 numeric observations, all 15 event tags and a NUL suffix; nine Box payload families with five additional values each; zero surviving native resources | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded owners | 1,550 inputs at each capacity 0/1/2; readonly and consuming calls, checked sibling snapshots, released-slot reuse and zero occupied slots on return | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; four native resources constructed/released per evaluation and zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Public CLI example | Checked KIR/C++ output using the existing native counter catalog/header; exact `42\n` result | Kenbi before Clang O2, ASan/UBSan and full Valgrind |

The finite input corpus contains 13 boundary/interior values, an inclusive
-512..512 sweep and 512 seeded signed bit patterns. Native scalar calculations
use remainder 1000 before arithmetic. Fixed-width Box payloads cover boolean
and signed/unsigned 8/16/32/64-bit values, including narrowing and wrapping
expectations. Tests compare complete values without checksums or tolerances.
This is finite behavioral evidence, not full integer-domain or arbitrary C++
compatibility coverage.

The handwritten Go oracle uses ordinary scalar/record values and an explicit
event list; it does not execute KIR validation or C++ emission. It checks
readonly/mutable/consuming calls, whole-record replacement and consumption,
returned owners, nested call order and callback-local owners. The bounded
model separately predicts allocation success and slot reuse at each capacity.

The native fixture independently counts actual C++ moves. A mutable borrowed
call reports **zero moves**. An ordinary consuming-and-returning call and its
stateful staged counterpart each report **two moves**. Staging introduces no
additional owner move. Resource counters distinguish active resources from
moved-from wrapper objects; the separate client checks construction/release
counts after each evaluation. These fixture observations are not general
performance measurements or claims about arbitrary foreign classes.

## Static and compiler-memory checks

The batch checks **41 rejected source flows**: 12 new argument cases, 16 native
control cases and 13 loop-join cases. They preserve same-owner exclusive alias
rejection, constness, live-reference restrictions, caller moved-state tracking,
generic/indirect boundaries, capture restrictions and temporary/field-owner
sequencing limits. Rejections emit no partial C++ output.

Compiler-memory fixtures comprise **13 graphs**: one accepted two-module graph,
two frontend rejections and ten raw frontend successes rejected by checked KIR.
The binding prelude has the compiler-memory subtest's lifetime and is forwarded
identically to baseline and instrumented executions. ASan/UBSan and full
Valgrind compare output bytes, ordinary diagnostics and normal exit status
against the baseline for every graph.

Focused KIR tests cover all four eligible owner shapes and readonly/mutable/
consume parameter modes, emitted references, final consume moves, scalar
snapshot proofs, temporary/shared/task exclusions, generic/indirect exclusions
and preserved whole-expression alias checks. Existing native, shared, loop,
switch, reference and foreign-effect boundaries also run. Canonical KIR
encode/decode retains the source program's inferred consuming signatures.

## Checker gates and memory tools

Kenbi runs before C++ compilation. Static positive controls must detect
`DOUBLE_FREE`, `UNVALIDATED_INDEX` and `USE_OF_UNINITIALIZED`; invalid controls
are never executed. The frontend gate checks **161 translation units / 541
reported function-name entries** with ownership, bounds and initialisation
all `mode=file`, no unchecked entries/findings and no unsafe vouches.
`memoryFunctions=0` and `verified=0` are separate allocation-model counters;
they do not disable file-wide checking or establish verified allocation models.

Generated workloads and separate library/client programs have mandatory checker
gates before compilation, with the same include paths used by the compiler.
Native bindings retain explicitly trusted nonthrowing/nonescaping contracts.
This report does not claim generally verified native API contracts. The public
CLI example's generated file reports **33 checked ownership function-name
entries** with ownership `mode=file`; bounds, initialisation and other axes are
off for that example and receive no static-checking credit.

ASan/UBSan use halt-on-error; ASan leak detection is disabled in this environment.
Full Valgrind uses `--leak-check=full --show-leak-kinds=all` and treats all leak
kinds as errors with a nonzero error exit code. All generated workloads, separate
clients, the public example and compiler-memory graphs pass these applicable
checks without memory diagnostics.

**Six LSan groups skip** because the runtime positive control reports a ptrace
restriction: mixed calls, three bounded capacities, the library/client and
compiler memory. These skips supply no leak-free evidence. Full Valgrind is
the executed leak check. No intentional crash, unbounded workload or allocation-
failure abort is exercised.

The final source/native batch passes in **488.841 seconds**, including the
mandatory pre-compilation checker gate. Focused KIR tests pass in **0.414
seconds**; the separately selected generic integer-text transport check passes
in **0.005 seconds**. Source-error validation/emission also passes in **0.003
seconds**. Related packages pass: sourcecompiler **0.167**, sourcecli
**0.033**, cppbindings **0.308**, hakuryu **0.015**, kir-source **0.013** and
coverage-report **13.507 seconds**. Printf vet passes for these packages, KIR and
frontend tests. These focused checks are not a full regression suite, benchmark
or WCET proof.

## Provenance and progress

The checker is rebuilt from a 21-file working-source snapshot matching revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Manifest hashes use SHA-256 of sorted,
indented JSON without a final newline; frontend manifest keys are project-relative
source/header paths.

- Checker manifest: `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Checker binary: `8aa439d47fdb34d5aaccd5519609b66de9f9564e78ade4c5b9011f4ff2acb00e`.
- Frontend manifest, 288 C++ sources/headers: `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed`.

Ten partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**: 4.2% fully closed goals and 100% first-use reach. The
separate surface catalog remains low-level **6 supported / 20 partial /
11 unspecified**, high-level **0 supported / 18 partial**. Neither denominator
nor fully closed-goal counts change. These are checklist counts, not total
language completion or exhaustive C++ syntax coverage.

Owner temporaries/fields, generic/indirect owner signatures and nested
ownership/shared-handle temporaries need separate sequencing support. Native
aggregate/capture/generic/public storage, arbitrary native references/results,
broader class profiles and freestanding native allocation remain outside scope.
No manual release, runtime ownership table or reference count is added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendOwnerArguments$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(StableOwnerArgument.*|ForeignEffects(Analysis|OwnershipBoundary|GenericBoundary)|NativeControl.*|NativeObject.*|SharedControls.*|SharedBoxes(ValidationAndEmission|Rejections)|LoopJoins.*|SwitchJoins.*|BorrowLoops.*|BorrowSwitch.*|TerminalSwitch.*|GenericLoop.*|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState|GenericIntegerTextContextsAndTransport|SourceErrorsValidationAndEmission)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches, CLI artifacts and
logs were removed after recording the results: **one temporary root plus its
marker / 3,319 files / 289,644,483 logical bytes** (about 276.2 MiB).
No other temporary prefixes were removed.
