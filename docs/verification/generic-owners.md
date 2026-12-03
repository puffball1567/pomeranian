# Concrete owners in closed generic calls

Date: 2026-11-05.

Closed generic instantiations can combine concrete resource parameters with
copied generic values and ordered stateful siblings. Owner identity and inferred
borrow/consume modes remain fixed; type parameters are not specialized into
resources or lifetimes. See the [language contract](../cpp-generic-owners.md).

## Behavioral evidence

| Scope | Observations | Native modes |
| --- | --- | --- |
| Closed generic value/owner calls | 1,550 inputs; 38 numeric observations, complete strings with embedded NULs and complete event traces; nine scalar Box families with five additional values each; zero surviving native resources | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded owners/snapshots | 1,550 inputs at each capacity 0/1/2; generic borrowed/consumed tokens, checked temporary value siblings, slot reuse and zero occupied slots | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; three native resources constructed/released per evaluation and zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Allocation probe | 128 cycles per mode, each with 64 closed generic borrowing calls; no additional allocation/release during calls and balanced observed cleanup | Clang O0/O2 and GCC, with UBSan |
| Public CLI example | Checked KIR/C++ output, exact `42\n`, strict profile rejection before output | Kenbi before Clang O2, ASan/UBSan, full Valgrind |

The finite corpus contains 13 boundary/interior values, the inclusive -512..512
sweep and 512 seeded signed bit patterns. Main native calculations use
remainder 1000 before arithmetic. Typed owner payloads cover boolean and
signed/unsigned 8/16/32/64-bit values, including narrowing and signed conversion
expectations. Complete bytes/values are compared without checksums or tolerances.
This is not full integer-domain or arbitrary C++ compatibility coverage.

The source workload instantiates copied values as boolean/fixed-width integers,
float32/float64, complex64/complex128, strings, fixed/dynamic arrays, a copyable
record, Map and a supported function signature. Floating/complex observations
are finite exactly representable integers in the normalized range and use
checked integer conversion for comparison. This does not establish exhaustive
floating bit-pattern/NaN coverage.

The handwritten Go oracle uses actual generic value functions with ordinary
owner pointers. Records/fixed arrays use normal value copies; dynamic arrays
and Maps are explicitly cloned where necessary to model the language's existing
independent value semantics. It does not execute KIR validation/emission or
depend on Go GC timing. It checks caller isolation after record/array/Map
updates, explicit/inferred/default type arguments, two type parameters, pure
symbolic forwarding, local callbacks, lazy calls and concrete owner returns.

Native move counters independently compare a generic consuming/returning call
with a literal value argument against the same call with a stateful value
argument. Both report **two moves**, with no additional owner move from
staging. Separate client counters require three active resources constructed
and released per evaluation. Counters distinguish resources from moved-from
wrapper objects; these observations are not arbitrary native API guarantees.

## Cost and scope

The isolated allocation probe exercises 8,192 closed generic borrowing calls per
mode. It samples counters after constructing its owner, requires no additional
heap allocation/release during the emitted loop, and balances the actual
observed allocations after cleanup. It does not assume a construction count
that an optimizer could elide. Ordinary/nothrow allocation and matching delete
forms are instrumented directly in this test-only translation unit. Allocator
interposition stays separate from sanitizer/Memcheck workloads.

The implementation adds an instantiation eligibility proof. Existing type
substitution, native template calls, reference staging and ownership flow supply
execution. It adds no runtime generic owner representation, allocator or
reference count. Generic collection/value snapshots retain their ordinary copy
costs; the scalar probe is not a zero-cost claim for all type arguments, a
throughput benchmark or a WCET proof.

## Rejections and compiler memory

The integration checks cover **52 rejected source flows**: 12 generic-owner,
16 field-argument, 12 stable-owner and 12 bounded-snapshot cases. Existing
generic boundaries are updated to distinguish newly admitted concrete calls
from still-unsupported symbolic stateful calls or temporary fields. Rejections
emit no partial C++ output and retain constness, live-reference exclusions,
whole-record alias rules, moved-state checks, partial-move restrictions and
resource generic-specialization/indirect-signature exclusions.

Compiler-memory fixtures comprise **13 graphs**: one accepted two-module graph,
one frontend rejection and eleven raw frontend successes rejected by checked
KIR. The binding prelude lives inside that subtest and is passed identically to
baseline, ASan/UBSan and full Valgrind. Every instrumented graph must retain
exact output bytes, ordinary diagnostics and normal exit status.

Focused KIR tests exercise **4 owner forms × 19 copied value shapes × 3 ownership
modes** for eligibility/reference emission and final consume moves. Separate
boundaries reject symbolic/unbound arguments, resource/lifetime specializations,
symbolic resource slots and temporary owners. Existing copy proofs,
bounded/field/reference/native/shared/loop/switch/foreign-effect/source-error
boundaries also run. Canonical KIR encode/decode retains the descriptors and
inferred owner modes.

## Checker and dynamic memory scope

Kenbi runs before C++ compilation. Static positive controls must detect
`DOUBLE_FREE`, `UNVALIDATED_INDEX` and `USE_OF_UNINITIALIZED`; they are not
executed. The frontend gate checks **161 translation units / 541 reported
function-name entries**, ownership/bounds/initialisation all `mode=file`, no
unchecked entries/findings and no unsafe vouches. Separate `memoryFunctions=0`,
`verified=0` counters neither disable file-wide axes nor establish verified
allocation models.

Generated workloads, probes and separate clients have their own mandatory
checker gates with the same include paths used for compilation. Native imports
remain explicitly trusted. The public example reports **30 checked ownership
function-name entries**, ownership `mode=file`; bounds, initialisation and
other axes are off for that example and receive no static-checking credit.
This does not verify arbitrary foreign contracts.

ASan/UBSan halt on error; ASan leak detection is disabled in this environment.
Full Valgrind checks all leak kinds and treats every leak kind as an error with
a nonzero error exit code. Applicable generated workloads, clients, examples
and compiler graphs pass without memory diagnostics.

**Six LSan groups skip** across the selected runs for the runtime positive
control's ptrace restriction: value calls, three bounded capacities, library/
client and compiler memory. They provide no leak-free evidence; full Valgrind
is the executed leak check. No intentional crash, unbounded workload or
allocation-failure abort is used for validation.

The final values/library/allocation/compiler-memory follow-up passes in
**625.482 seconds**, including its mandatory pre-compilation Kenbi gate. The integration run passes
the bounded, example and rejection subtests. After correcting checked numeric
conversion in the value fixture and completing direct delete hooks in the
allocation probe, the follow-up selects values, library, allocation and compiler
memory; unchanged subtests are not repeated. Focused KIR checks pass in
**1.176 seconds**. Related packages pass: sourcecompiler **0.116**, sourcecli
**0.037**, cppbindings **0.187**, hakuryu **0.016**, kir-source **0.015** and
coverage-report **22.541 seconds**. These are check durations, not runtime
performance measurements. Printf vet passes for these packages, KIR and
frontend tests.

## Provenance and progress

The checker is rebuilt from a 21-file source snapshot matching revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`; every snapshot file matches that
revision. Manifest hashes use SHA-256 of sorted, indented JSON without a final
newline; frontend keys are project-relative paths.

- Checker manifest: `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Checker binary: `c8faf4c71d30eeb28673580f6bc1c0bfb5fbbef55c4ef69e5119cc4e8362cb7b`.
- Frontend manifest, 288 C++ sources/headers: `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed`.

Eleven partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**: 4.2% fully closed goals and 100% first-use reach. The
separate surface catalog remains low-level **6 supported / 20 partial /
11 unspecified**, high-level **0 supported / 18 partial**. No denominator or
fully closed-goal credit changes. These checklist counts are not total language
completion or exhaustive C++ syntax coverage.

Symbolic stateful owner calls, resource type arguments, generic ownership
layouts, raw temporary owners, partial field moves, indirect owner signatures
and broader public ownership ABI retain their restrictions. Generic bounded
snapshot factories keep their separate exclusion. Hosted resource profiles
and bounded scalar pools are unchanged; no total-heap/freestanding claim is added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendGenericOwners$' -count=1 -timeout=45m -v
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendGenericOwners$/(Values|Library|Allocation|CompilerMemory)$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(GenericOwner.*|GenericCopy.*|GenericReferenceContext.*|Stable.*|OwnerProjections.*|OwnerMutableProjections.*|OwnerFieldReferences.*|ForeignEffects(Analysis|OwnershipBoundary|GenericBoundary)|NativeControl.*|NativeObject.*|SharedControls.*|SharedBoxes(ValidationAndEmission|Rejections)|LoopJoins.*|SwitchJoins.*|BorrowLoops.*|BorrowSwitch.*|TerminalSwitch.*|GenericLoop.*|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState|GenericIntegerTextContextsAndTransport|SourceErrorsValidationAndEmission)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches, CLI/smoke/probe
artifacts and logs were removed after recording the results: **one temporary
root plus its marker / 3,326 files / 312,037,755 logical bytes** (about 297.6 MiB).
No other temporary prefixes were removed.
