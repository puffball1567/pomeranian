# Checked bounded snapshots in mixed owner calls

Date: 2026-11-05.

Direct nongeneric mixed calls can pass copied observations of bounded
temporaries alongside stable owners or borrowed Box fields. The temporary
releases its slot at the staged full-expression boundary; existing variable
borrows and conditional transfers retain their ordinary rules. See the
[language contract](../cpp-bounded-snapshots.md).

## Behavioral evidence

| Scope | Observations | Modes |
| --- | --- | --- |
| Snapshot/owner combinations | 1,550 inputs at each capacity 0/1/2; complete strings with 18 numeric values, full event traces and a NUL suffix; nine payload families with six additional values each; zero surviving slots/native resources | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 inputs at each capacity 0/1/2; complete C++ string and scalar C ABI values; exactly one native resource constructed/released per evaluation and zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Allocation probe | 128 cycles per mode, each with 64 snapshots and a callee allocating the sole available slot; no heap allocation/release during the loop, zero occupied slots afterward and balanced owner cleanup | Clang O0/O2, GCC, with UBSan |
| Public CLI example | Checked KIR/C++ output; exact `40\n` at capacity zero and `42\n` at capacity one; hosted pool options rejected with strict freestanding before output | Kenbi before Clang O2, ASan/UBSan and full Valgrind |

The finite corpus consists of 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Main native arithmetic uses
remainder 1000 before calculation. Typed payloads cover boolean and signed/
unsigned 8/16/32/64-bit values, with narrowing and signed conversion/wrapping
expectations. Tests compare complete values and byte strings without checksums
or tolerances. This is not full integer-domain or arbitrary C++ compatibility
coverage.

The handwritten Go model uses ordinary payloads, an explicit event list and
capacity/occupancy rules independent of GC timing. It models temporary
constructors, copy-value factories, selected factory branches and selected
existing owners; readonly/mutable/consuming Box, record, native and bounded
arguments; readonly/mutable fields; local callbacks and lazy logical/conditional
calls. It does not execute KIR validation or C++ emission.

Two sequential snapshot arguments can both succeed with capacity one. A separate
callee attempts another allocation after receiving a snapshot; its success at
capacity one proves the argument temporary has already released the slot.
Existing variables still occupy slots while borrowed. Selecting an existing
token releases only the runtime-selected token; an unselected live token can
make the next allocation fail. Static analysis retains conservative moved-state
joins and rejects subsequent uses of possibly transferred tokens.

## Allocation and lifetime cost

The isolated allocation probe executes 8,192 snapshots per native mode. It
samples counters after constructing its ordinary owner, verifies no additional
heap allocation/release during the generated loop, checks that the sole bounded
slot is available in the callee, then verifies zero occupied slots and balanced
observed cleanup. The sample does not assume an initial allocation count that
an optimizer might elide.

Instrumentation covers both ordinary and `nothrow` allocation/deallocation
forms in the probe translation unit. Generated hosted Boxes use the latter;
instrumenting it explicitly keeps their initial allocation visible to the
baseline under optimization. Allocator interposition is separate from the
sanitizer/Memcheck workloads and is never a production runtime replacement.
This is allocation evidence, not a throughput benchmark or WCET guarantee.

The feature changes eligibility analysis only. Existing bounded storage,
observation emission, value staging and ownership flow supply execution. No
allocator, reference count, owner copy or runtime lifetime wrapper is added.

## Rejections and compiler memory

The integration checks cover **56 rejected source flows**: 12 snapshot cases,
16 field-argument cases, 12 stable-owner argument cases and 16 native-control
cases. They preserve rejection of raw temporary owner arguments, owner-taking
factories, ordinary heap-owner temporaries, partial field moves, const mutation,
live-reference conflicts, same-root exclusive aliases, moved reads and outer
bounded-owner captures. Rejections emit no partial C++ output.

Compiler-memory validation covers **13 graphs**: one accepted two-module graph,
one frontend rejection and eleven raw frontend successes rejected by checked
KIR. The binding prelude lives inside the compiler-memory subtest and is passed
identically to baseline, ASan/UBSan and full Valgrind. Each graph must retain
exact output bytes, ordinary diagnostics and normal exit status.

Focused KIR tests cover all nine payload families and constructor/factory/
selection snapshots, preserved reference staging, raw token exclusion,
owner-taking/generic factory exclusions, task exclusion and selected-root alias
protection. Existing bounded observations, field/reference, native/shared,
loop/switch, foreign-effect and source-error boundaries also run. Canonical KIR
encode/decode preserves descriptors and inferred consume modes.

## Checker and dynamic memory scope

Kenbi precedes C++ compilation. Static positive controls must detect
`DOUBLE_FREE`, `UNVALIDATED_INDEX` and `USE_OF_UNINITIALIZED`; they are never
executed. The frontend gate checks **161 translation units / 541 reported
function-name entries**, ownership/bounds/initialisation all `mode=file`, no
unchecked entries/findings and no unsafe vouches. Its separate
`memoryFunctions=0`, `verified=0` counters are not claims of verified allocation
models or disabled file-wide axes.

Generated programs, probes and separate clients have their own mandatory
checker gates with the same include paths used for compilation. Native bindings
remain explicitly trusted. Each public CLI example reports **33 checked
ownership function-name entries**, ownership `mode=file`; bounds,
initialisation and other axes are off for that generated example and receive
no static-checking credit. This does not verify arbitrary foreign contracts.

ASan/UBSan halt on error; ASan leak detection is disabled in this environment.
Full Valgrind checks all leak kinds, treating every leak kind as an error with
a nonzero error exit code. Applicable generated programs, clients, public
examples and compiler-memory graphs pass without memory diagnostics.

**Seven LSan groups skip** across the selected runs for the runtime positive
control's ptrace restriction: three matrix capacities, three library capacities
and compiler memory. Those skips provide no leak-free evidence. Full Valgrind
supplies the executed leak check. No intentional crash, unbounded workload or
allocation-failure abort is used for validation.

The final allocation/compiler-memory follow-up passes in **578.823 seconds**,
including its mandatory pre-compilation Kenbi gate. The matrix, library,
example and rejection subtests pass in the integration run. After completing
the allocation hooks, only allocation and compiler-memory checks are selected
for the follow-up. Unchanged subtests are not repeated. Focused KIR tests pass
in **1.187 seconds**. Related packages pass: sourcecompiler **0.037**, sourcecli
**0.015**, cppbindings **0.069**, hakuryu **0.005**, kir-source **0.004** and
coverage-report **14.966 seconds**. These check durations are not performance
benchmarks. Printf vet passes for these packages, KIR and frontend tests.

## Provenance and progress

Kenbi is rebuilt from a 21-file source snapshot matching revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Every snapshot file matches that
revision. Manifest hashes use SHA-256 of sorted, indented JSON without a final
newline; frontend keys are project-relative paths.

- Checker manifest: `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Checker binary: `444e5de2b97c5457378acbf4fe44fdc14f34bf75cad017dddd6be8dd1f55e327`.
- Frontend manifest, 288 C++ sources/headers: `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed`.

Ten partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**: 4.2% fully closed goals and 100% first-use reach. The
separate surface catalog remains low-level **6 supported / 20 partial /
11 unspecified**, high-level **0 supported / 18 partial**. No denominator or
fully closed-goal credit changes. These checklist counts are not total language
completion or exhaustive C++ syntax coverage.

Raw temporary owner arguments, owner-taking/generic factories, reference/
channel factory parameters, other nested ownership temporaries and broader
public ownership ABI need separate support. Ordinary hosted owners remain
hosted; scalar slot configuration is not a bound on the total heap or a
freestanding allocation profile.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendBoundedSnapshots$' -count=1 -timeout=45m -v
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendBoundedSnapshots$/(Allocation|CompilerMemory)$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(Stable.*|BoundedObservations.*|OwnerProjections.*|OwnerMutableProjections.*|OwnerFieldReferences.*|ForeignEffects(Analysis|OwnershipBoundary|GenericBoundary)|NativeControl.*|NativeObject.*|SharedControls.*|SharedBoxes(ValidationAndEmission|Rejections)|LoopJoins.*|SwitchJoins.*|BorrowLoops.*|BorrowSwitch.*|TerminalSwitch.*|GenericLoop.*|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState|GenericIntegerTextContextsAndTransport|SourceErrorsValidationAndEmission)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches, CLI/probe artifacts
and logs were removed after recording the results: **one temporary root plus
its marker / 3,363 files / 332,655,892 logical bytes** (about 317.2 MiB).
No other temporary prefixes were removed.
