# Native temporary and selected call arguments

Date: 2026-11-06.

Direct native constructors, owned factories, nested native calls and selected
native owners can feed checked concrete calls. Owned locals retain resources
through later operands and the callee; readonly/mutable borrows use references
and consuming parameters move only at final invocation. See the
[language contract](../cpp-native-arguments.md).

## Behavioral scope

The corpus contains 1,550 inputs: 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Native arithmetic normalizes
with remainder 1000. Full values, embedded-NUL strings and complete event traces
are compared without hashes or tolerances.

| Workload | Observations | Modes |
| --- | --- | --- |
| Native argument matrix, capacity 0/1/2 | 21 numeric observations and complete NUL/event strings; 25 native constructions/releases per call, zero surviving native resources and occupied bounded slots | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client, capacity 0/1/2 | Complete C++ strings and scalar C ABI results; 26 native resources constructed/released per combined iteration and zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Ordered native C++ baseline | 128 cycles × four argument modes per compiler; no additional heap work after construction, exact parameter/factory/consume moves and complete cleanup | Clang O0/O2 and GCC with UBSan |
| CLI example | Typed KIR/C++ generation and output 42; incompatible strict-profile options rejected before output | Kenbi before Clang O2, ASan/UBSan, full Valgrind |

The handwritten Go model explicitly tracks resource creation/release, mutable
values, source selections, live phases and bounded-allocation success. It does
not execute KIR or depend on GC timing. Later scalar operands encode the number
of live native resources; callees independently observe live resources too.
Two temporary owner operands remain alive through the later operand and call.
Reinitialization releases any still-active unselected caller object. A selected
independent result can be borrowed mutably without permitting mutation of an
existing readonly binding.

Source cases cover readonly/mutable/consuming calls, direct native methods,
nested ownership-returning calls, selected existing inputs, generic copy-value
recipients, lazy guards and calls, callback-local evaluation, fixed-trip loop
calls, Box factories and checked bounded factories. Temporary native objects
inside a scalar snapshot end with that inner call; native owner operands remain
alive through the outer call. Bounded result snapshots release their slot before
the following callee allocates, including capacity one.

The allocation/move probe constructs native resources before sampling the
calls. A handwritten C++ baseline uses the same ordered locals and ownership
transfers. Generated and native paths compare moves of 3/3/5/3 for read, mutable,
consuming and selected-argument cases respectively. These counts include the
enclosing consuming parameters, nested pass/return transfers and explicit local
consumption in the test program. They are not a claim of five moves for every
native consume operation. Read/mutable staging adds no move into its borrowing
callee; consumption moves the materialized local. Ordered materialization may
need a move that a direct native prvalue call could elide.

The probe uses complete ordinary/nothrow allocation and matching delete hooks,
kept non-inlined to make GCC/Clang instrumentation consistent. It samples
resource counters after the call's full-expression, rather than assuming C++
parameters have already been destroyed inside the call expression. Allocator
interposition is separate from sanitizer/Memcheck workloads. This is not a
throughput benchmark, universal zero-cost claim, total-heap bound or WCET proof.

## Rejections and compiler memory

The targeted groups contain **85 source rejections**: 14 new argument cases,
12 native-factory, 16 native control-flow, 13 owner-factory, 16 Box-field and
14 native-selection cases. Boundaries that now have positive native rvalue
coverage retain negative cases for unproved non-native temporary siblings.
Rejections include readonly mutation, conflicting transfers/borrows, caller use
after a selected transfer, symbolic or resource generic calls, nonmaterialized
signatures, captures/indirect owner signatures, raw Box factory inputs and
self-dependent replacement. KIR units additionally reject reference, shared,
channel, task and unclosed/resource generic factory inputs.

Compiler-memory checks process **15 module graphs**: one accepted two-module
program, two frontend rejections and 12 frontend-accepted graphs subsequently
rejected by KIR. ASan/UBSan and full Valgrind compare exact JSON/diagnostics with
ordinary execution. Frontend acceptance alone is not language-level acceptance.
No workload intentionally crashes.

The frontend Kenbi gate requires static positive controls for double free,
unchecked indexing and uninitialised use, then zero findings and zero unchecked
overrides. Ownership, bounds and initialisation are file-scoped for 161
translation units / 541 reported function-name entries. Its memoryFunctions and
verified model counters are zero; those counters do not indicate disabled file
scope or count all proved operations. Native fixtures, generated programs and
separate library/client units also retain their pre-compilation gates.
Generated ownership-only gates do not inherit the frontend's three-axis credit.
The CLI smoke enables ownership at file scope for 34 reported function-name
entries and verifies 4 modeled memory flows. Bounds and initialisation are off
in that generated-unit probe.

ASan uses detect_leaks=0 for address/undefined-behavior checks. Independent full
Valgrind checks all leak kinds with a nonzero error exit. LSan workloads require
a working intentional-leak control; an unavailable runtime is recorded as a skip
without leak-free credit. This is finite evidence, not proof for arbitrary
native contracts, all inputs or all target platforms.

## Recorded result

All named non-LSan targeted groups passed across recorded targeted runs. The
final library/probe/rejection/compiler-memory follow-up passed in **456.534
seconds**, including ordinary and ASan/UBSan frontend compilation. The matrix
passed in 37.04 seconds, library groups in 37.66 seconds, allocation/move probe
in 3.61 seconds and source example in 3.96 seconds. Compiler memory passed in
203.95 seconds: ASan/UBSan 181.42 including compilation and full Valgrind 21.69.
All 85 source rejections passed.

Seven distinct LSan workload groups skipped after a ptrace-incompatible runtime
control; repeated attempts are not counted as additional workload coverage.
None receives leak-free credit. No ASan/UBSan or full-Valgrind errors were
reported for generated programs or compiler workloads. CLI smoke checks passed
with exact output, Kenbi gates and an all-zero-error full-Valgrind summary.

Related KIR checks passed in 0.802 seconds. Sourcecompiler, sourcecli,
cppbindings, hakuryu, kir-source and coverage-report packages passed; the
coverage-report run took 12.559 seconds. Printf vet passed for KIR, frontend
integration tests and those six packages. These are check durations, not runtime
performance measurements or a full frontend regression-suite pass.

## Cost, boundaries and progress

[Eligibility](../../kir/native_owner_arguments.go), concrete signature checks,
mutable fresh-result validation and [operand staging](../../kir/call_arguments_cpp.go)
provide execution without an allocator, reference count or new owner type.
The final operation uses the materialized argument metadata so a consuming
native operand is moved rather than copied from a staged lvalue. Ordinary
ownership inference, alias checks and branch joins remain active.

Reference/shared/task/channel factory inputs, other unproved temporary ownership,
partial native fields, resource/lifetime generic arguments, indirect ownership
signatures, outer captures/containers and public native ownership ABI retain
their restrictions. Native imports retain explicit contracts and catalog setup.
Hosted native allocations do not become a strict freestanding profile by using
a fixed scalar pool. Constructor/value-copy costs remain ordinary costs.

Twelve existing partial scopes expand. The fixed 48-goal catalog remains
**2 supported / 46 partial / 0 pending**: **4.2% fully closed goals / 100%
first-use reach**. The separate surface catalog remains low-level **6 supported /
20 partial / 11 unspecified**, high-level **0 supported / 18 partial**. No goal
or denominator credit changes. These are checklist rates, not total language
completion or exhaustive C++ syntax coverage.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendNativeArguments$' -count=1 -timeout=45m -v
KIR_KENBI=<path-to-fresh-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendNativeArguments/(Inputs|Library|Allocation|CompilerMemory)$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(NativeOwnerArguments.*|NativeSelection.*|NativeOwnerFactory.*|NativeObject.*|OwnerSelection.*|OwnerSnapshot.*|Stable.*|LazyOwner.*|ForeignEffects(Analysis|OwnershipBoundary|GenericBoundary))$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
hakuryu -frontend <checked-frontend> -cpp-bindings <counter-bindings.json> -executable examples/native-arguments.kirsrc
```

The example uses the counter fixture catalog and native include path; counter
is not a built-in standard module. The strict CLI check rejects an incompatible
option combination, not a running freestanding native program. Verification
covers the named targeted groups and related KIR/package checks, not the entire
frontend regression suite.

## Provenance

Kenbi was rebuilt from a 21-file snapshot of the current checkout, based on
revision `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. The snapshot differs from
that revision in src/kenbi.nim: a text-report message changes; JSON analysis
and verification policy are unchanged by that diff. Snapshot files match the
checkout used for verification. SHA-256 manifests use sorted, indented JSON
without a final newline; frontend keys are project-relative.

- Checker source manifest: `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd`.
- Checker executable: `f0eed74c77675c21bd043781540c2a5fd6198be19c727be02044d86fe57afe14`.
- Frontend manifest, 288 sources/headers: `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed`.
- `kir/native_owner_arguments.go`: `cf43ee5388fa29d462956f501fe8b185342f1f0d0a155fde9faa1a05d2f89ae8`.
- `kir/call_arguments_cpp.go`: `24c02691481443f357b90060e027c5e154432fafd9d5eb23f312bca45af57710`.
- `kir/ownership_validate.go`: `9eea1ca277af9917baf5a4b071c091a24c9e7c5fbd8b08d19d94e12b287203e5`.

## Temporary cleanup

The task-owned checker snapshot, compiler binaries, generated programs, caches,
probes and logs were removed after recording results: **one temporary root plus
its marker / 3,343 files / 390,433,446 logical bytes** (about 372.3 MiB).
No other temporary prefixes were removed.
