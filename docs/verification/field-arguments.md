# Ordered Box field argument verification

Date: 2026-11-05.

Direct nongeneric mixed calls can borrow direct scalar Box fields of existing
flat owning-record variables. Eligible fields retain their original storage,
constness and whole-record alias unit; partial consumption is excluded. See
the [language contract](../cpp-field-arguments.md).

## Behavioral and allocation evidence

| Scope | Observations | Native modes |
| --- | --- | --- |
| Field arguments | 1,550 inputs; complete strings with 18 numeric observations, complete event traces and a NUL suffix; nine payload families with six additional observations each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded sibling observations | 1,550 inputs at each capacity 0/1/2; checked success/failure, field reads/updates, whole-record consumption, slot reuse and zero occupied slots on return | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; owners stay private in the implementation | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Allocation counters | 128 cycles per mode, each with 64 forwarded field-update calls; zero allocations/releases during borrowing and balanced observed allocations after packet cleanup | Clang O0/O2, GCC |
| Public CLI example | Checked KIR/C++ output and exact `42\n` result; strict freestanding rejects ordinary heap Boxes before output | Kenbi before Clang O2, ASan/UBSan, full Valgrind |

The shared finite corpus contains 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Main packet values use
remainder 1000 before arithmetic. Typed payloads cover boolean and signed/
unsigned 8/16/32/64-bit values. Go expectations include narrowing, unsigned
conversion and fixed-width wrapping. Comparisons use complete values and byte
strings without checksums or tolerances. These finite cases do not establish
full integer-domain, arbitrary C++ or whole-language coverage.

The handwritten Go oracle uses ordinary scalar packet payloads and an explicit
event list. It independently models readonly/mutable field calls, readonly
repeated roots, distinct mutable roots, forwarding, finite recursion, callback-
local records, loops, switches, lazy conditional/logical calls, fresh independent
Box results and whole-record consumption with independent field observations.
It does not execute KIR validation or C++ emission, or use Go GC timing as an
ownership oracle. The separate bounded model predicts checked observations,
capacity pressure and reuse at capacities zero, one and two. Mixed-call operands
read bounded owners held in named bindings, preserving the exclusion of nested
ownership temporaries; a final independent checked read exercises slot reuse.

Allocator interposition is a separate executable rather than part of the
sanitizer/Memcheck workloads. Each iteration constructs its packets before
sampling counters, calls the emitted borrowing loop, and requires no new
allocation or release during that loop. Cleanup must balance the actual
observed allocations; it does not assume an allocation count that an optimizer
could elide. The three modes each exercise 8,192 field-update calls. This is
allocation evidence, not a throughput benchmark or a general zero-cost claim
for factories and ordinary value copies.

## Rejections and regressions

The integration checks cover **74 rejected source flows**: 16 new field-argument cases,
17 existing mutable-field cases and the existing variable-argument batch's
41 cases. They retain constness, moved-state checks, live-reference exclusion,
whole-record exclusive borrow roots, generic/indirect limits, temporary/selected
field restrictions and rejection of partial field extraction/consumption.
Rejections produce no partial C++ output. Readonly aliases to the same record
remain permitted, while mutable access to one field conflicts with a sibling
observation of another field of that record.

The previous variable-argument workloads also run, including their nine payload
families, three bounded capacities, native move/resource counters and separate
clients. This is a focused integration batch, not the entire regression suite.

Compiler-memory checks cover **30 graphs**: 17 field-argument graphs and 13
variable-argument graphs. Together they include two accepted two-module graphs,
three frontend rejections and 25 raw frontend successes rejected by checked KIR.
The binding preludes live inside their compiler-memory subtests and are passed
identically to baseline, ASan/UBSan and Valgrind. Each instrumented execution
must retain exact output bytes, ordinary diagnostics and normal exit status.

Focused KIR checks cover field eligibility and reference emission for all nine
payload families and readonly/mutable/consume modes, preserved whole-record
exclusivity, nested field snapshots against consuming roots, canonical transport,
borrow inference and existing native/shared/loop/switch/reference/foreign-effect
boundaries. Consuming field arguments remain excluded; temporary and selected
bases never acquire a stable reference lifetime.

## Checker and dynamic memory scope

Kenbi runs before C++ compilation. Static positive controls must detect
`DOUBLE_FREE`, `UNVALIDATED_INDEX` and `USE_OF_UNINITIALIZED`; they are never
executed. The frontend gate checks **161 translation units / 541 reported
function-name entries**, with ownership, bounds and initialisation all
`mode=file`, no unchecked entries/findings and no unsafe vouches. Its separate
`memoryFunctions=0`, `verified=0` counters neither disable file-wide axes nor
establish verified allocation models.

Generated workloads, allocator probes and separate clients have mandatory
checker gates with the same include paths used for compilation. Foreign trace
bindings retain explicit trusted contracts. The public CLI example reports
**31 checked ownership function-name entries**, ownership `mode=file`; bounds,
initialisation and other axes are off for that generated example and receive
no static-checking credit. This does not claim verified arbitrary external APIs.

ASan/UBSan use halt-on-error; ASan leak detection is disabled in this environment.
Full Valgrind checks all leak kinds and treats every leak kind as an error using
a nonzero error exit code. Applicable generated workloads, clients, the public
example and all compiler-memory graphs pass without memory diagnostics.

**Twelve LSan groups skip** across the selected runs for the runtime positive
control's ptrace restriction:
six field-argument groups and six existing variable-argument groups. Those skips
provide no leak-free evidence. Full Valgrind supplies the executed leak check.
No intentionally crashing program, unbounded workload or allocation-failure
abort is used for validation.

The final bounded/compiler-memory follow-up passes in **467.600 seconds**,
including its mandatory pre-compilation Kenbi gate. The integration run
passes the field-value/client/allocation/example/rejection and existing-variable
subtests. A bounded fixture was aligned with the documented named-owner policy;
the final follow-up selects only bounded and compiler-memory checks. Unchanged
subtests are not rerun in that follow-up. Focused KIR tests pass in
**0.628 seconds**. Related packages pass: sourcecompiler **0.091**, sourcecli
**0.023**, cppbindings **0.158**, hakuryu **0.008**, kir-source **0.006** and
coverage-report **20.942 seconds**. These are check durations, not performance
benchmarks or WCET proofs. Printf vet passes for these packages, KIR and frontend
tests.

## Provenance and progress

Kenbi is rebuilt from a 21-file working-source snapshot matching revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Manifest hashes use SHA-256 of sorted,
indented JSON without a final newline; frontend keys are project-relative paths.

- Checker manifest: `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Checker binary: `8a82dedd824057dc6865223e0018afa1f038394b987bac6cc2f490d00ab52bf7`.
- Frontend manifest, 288 C++ sources/headers: `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed`.

Nine partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**: 4.2% fully closed goals and 100% first-use reach. The
separate surface catalog remains low-level **6 supported / 20 partial /
11 unspecified**, high-level **0 supported / 18 partial**. No denominator or
fully closed-goal credit changes. These checklist counts are not total language
completion or exhaustive C++ syntax coverage.

Temporary/selected field bases, generic/indirect owner signatures, nested
ownership temporaries, partial field moves, escaping references and public
owner ABI need separate support. Bounded observations alongside hosted record
Boxes do not establish bounded record storage or a freestanding heap profile.
Staging introduces no manual release, ownership table or reference count.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendFieldArguments$' -count=1 -timeout=45m -v
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendFieldArguments$/(Bounded|CompilerMemory)$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(Stable.*Argument.*|StableFieldSnapshotAliases|OwnerProjections.*|OwnerMutableProjections.*|OwnerFieldReferences.*|ForeignEffects(Analysis|OwnershipBoundary|GenericBoundary)|NativeControl.*|NativeObject.*|SharedControls.*|SharedBoxes(ValidationAndEmission|Rejections)|LoopJoins.*|SwitchJoins.*|BorrowLoops.*|BorrowSwitch.*|TerminalSwitch.*|GenericLoop.*|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState|GenericIntegerTextContextsAndTransport|SourceErrorsValidationAndEmission)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches, CLI/smoke artifacts
and logs were removed after recording the results: **one temporary root plus
its marker / 3,377 files / 358,963,947 logical bytes** (about 342.3 MiB).
No other temporary prefixes were removed.
