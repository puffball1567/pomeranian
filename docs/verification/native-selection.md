# Native C++ owner selection

Date: 2026-11-06.

Conditional native results now transfer whole variables or construct/return an
object only from the selected branch. Same-source/nested selections, consuming
function parameters, closed generic returning calls, replacement and local
callbacks compose through the existing ownership inference and joins. See the
[language contract](../cpp-native-selection.md).

## Behavioral evidence

The corpus has 1,550 inputs: 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Main arithmetic normalizes
with remainder 1000. Full numeric values and complete embedded-NUL/event strings
are compared with a handwritten Go model, without hashes or tolerances.

| Workload | Observations | Modes |
| --- | --- | --- |
| Selection matrix, each capacity 0/1/2 | 25 numeric observations and complete strings/event traces; 14 native resources created/released on even paths, 16 on odd paths; zero surviving native resources and occupied bounded slots after each call | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client, each capacity 0/1/2 | Complete C++ string and scalar C ABI output; 16/18 exact native constructions/releases per combined iteration and zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Allocation/move baseline | 128 cycles per mode for generated selection and a handwritten native C++ selecting function; zero allocations during selection, three parameter/result moves, timely unselected release and balanced observed full cleanup | Clang O0/O2 and GCC with UBSan |
| Public CLI example | Typed KIR/C++ generation and exact output 42; strict-profile option rejection before output | Kenbi before Clang O2, ASan/UBSan, full Valgrind |

The Go reference uses ordinary mutable objects and explicit resource lifetime
accounting, independently of KIR and Go GC timing. Direct variable selection
retains the unselected caller object until ordinary scope exit. A selecting
function consumes both inputs and destroys its unreturned parameter by the end
of its calling full-expression, before following caller statements. Reinitializing
possibly transferred inputs and replacing an independent destination release
only the previously active resource. The model checks these boundaries through
live/released counters at intermediate points, not just final values.

Source cases include constructor/variable/factory alternatives, same-input and
nested branches, a native-object guard, readonly and consuming factories,
closed generic record hints, callback-local owners, mutation after selection,
replacement and restoration of moved bindings. Checked bounded observations
compose with selected objects at capacities zero/one/two and release temporary
slots before a later callee allocates. Static checks remain conservative even
for constant conditions.

The isolated allocation probe compares a generated selecting function with a
literal native C++ function over the same move-only vector-backed counter. Both
observe three moves (two consuming parameters and one returned selection),
release one unselected resource before the following statement and release the
other at result scope exit. Construction is outside the sampled call. The probe
instruments ordinary/nothrow allocation and matching delete forms, separately
from sanitizer/Memcheck programs. Counts are observed rather than assuming an
allocation count that optimization might elide. This is not a throughput, WCET
or universal native-class move-cost guarantee.

## Rejections and compiler memory

The targeted groups cover **71 source rejections**: 14 native-selection cases,
12 native-factory cases, 16 native control-flow cases, 13 owner-factory cases and
16 Box-field cases. New cases reject use after possible/same/nested transfers,
a consuming guard followed by a forbidden read, const mutation, self-dependent
replacement, selected/temporary native arguments in stateful mixed calls,
incompatible branch types, native aggregates/captures, resource generic
arguments and consumed outer owners on loop backedges.

KIR units additionally reject explicit borrowed native transfers, observed and
already-moved branches, native temporary/selected factory inputs, partial fields
and unsupported result types. They check native parameter consumption inference,
branch joins, exact transport round trips and rejection by the Go target.

Compiler-memory checks process **15 module graphs**: one accepted two-module
program, three frontend rejections and 11 frontend-accepted graphs subsequently
rejected by KIR. ASan/UBSan and full Valgrind compare exact JSON/diagnostics with
ordinary compiler execution. Frontend acceptance alone is not language-level
acceptance. No workload intentionally crashes.

The frontend Kenbi gate checks ownership, bounds and initialisation at file
scope for 161 translation units / 541 reported function-name entries. Static
positive controls must detect double free, unchecked indexing and uninitialised
use before C++ compilation. Zero findings and zero unchecked overrides are
required. Its memoryFunctions/verified model counters are zero; that is not a
count of proved operations or evidence of disabled file scope. Native fixture
contracts, generated programs and separate library/client units also retain
their pre-compilation gates. Generated ownership-only gates do not inherit the
frontend's three-axis credit. The CLI smoke enables ownership at file scope
for 33 reported function-name entries and verifies four modeled memory flows.
Bounds and initialisation are off in that generated-unit probe.

ASan uses detect_leaks=0 and supplies address/undefined-behavior evidence.
Independent full Valgrind checks all leak kinds with a nonzero error exit. LSan
workloads require a working intentional-leak control; unavailable runtimes are
recorded as skips without leak-free credit. These are finite observations,
not proofs of all programs, arbitrary native contracts or all target platforms.

## Recorded result

All named non-LSan targeted groups passed across recorded targeted runs. The
final rejection/compiler-memory follow-up passed in **438.326 seconds**,
including ordinary and ASan/UBSan frontend compilation. Matrix groups passed in
39.00 seconds, separate library groups in 40.76 seconds, the allocation/move
baseline in 3.95 seconds and the source example in 4.68 seconds. The compiler
memory group passed in 205.29 seconds: ASan/UBSan 182.39 including compilation,
full Valgrind 22.07. All 71 source rejections passed.

Seven LSan workload groups skipped after their runtime control reported the
ptrace limitation; none receives leak-free credit. No ASan/UBSan or full-Valgrind
errors were reported for generated programs or compiler workloads. CLI smoke
checks passed with exact output, Kenbi gates and an all-zero-error full-Valgrind
summary.

Related KIR checks passed in 1.273 seconds. Sourcecompiler, sourcecli,
cppbindings, hakuryu, kir-source and coverage-report packages passed; the
coverage-report run took 14.510 seconds. Printf vet passed for KIR, frontend
integration tests and those six packages. These are validation durations,
not runtime performance measurements or a full frontend regression-suite pass.

## Cost, boundaries and progress

Only eligibility changes. Existing typed C++ branches, inferred parameter modes,
move emission and ownership joins provide execution. No new allocator,
reference count, owner representation, runtime join flag or manual release
operation is added. Native constructors and copied generic values retain their
ordinary costs. Hosted native objects do not become a bounded total-heap or
strict freestanding profile by using a fixed scalar pool.

Selected/temporary native arguments in the mixed/lazy-call profile, partial
native fields, borrowed transfers, self-dependent replacement, resource generic
arguments, outer captures/containers and public native ownership ABI retain
their restrictions. Native imports retain explicit contracts and catalog setup.

Twelve existing partial scopes expand. The fixed 48-goal catalog remains
**2 supported / 46 partial / 0 pending**: **4.2% fully closed goals / 100%
first-use reach**. The separate surface catalog remains low-level **6 supported /
20 partial / 11 unspecified**, high-level **0 supported / 18 partial**. No whole
goal or denominator credit changes. These are checklist rates, not total
language completion or exhaustive C++ syntax coverage.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendNativeSelection$' -count=1 -timeout=45m -v
KIR_KENBI=<path-to-fresh-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendNativeSelection/(Inputs|CompilerMemory)$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(NativeSelection.*|NativeOwnerFactory.*|NativeObject.*|OwnerSelection.*|OwnerSnapshot.*|Stable.*|LazyOwner.*|ForeignEffects(Analysis|OwnershipBoundary|GenericBoundary))$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
hakuryu -frontend <checked-frontend> -cpp-bindings <counter-bindings.json> -executable examples/native-selection.kirsrc
```

The example uses the counter test catalog and native include path; it is not a
built-in standard module. The strict CLI check rejects the incompatible
freestanding/executable/native-catalog option combination before emitting output;
it is not an execution test of a freestanding native-object program. Verification covers the listed targeted groups and
related KIR/package checks, not the entire frontend regression suite.

## Provenance

Kenbi was rebuilt from a 21-file snapshot of the current checkout, based on
revision `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. The snapshot differs from
that revision in `src/kenbi.nim`: a text-report message changes; JSON analysis
and verification policy are unchanged by that diff. Snapshot files match the
checkout used for verification. SHA-256 manifests use sorted, indented JSON
without a final newline; frontend keys are project-relative.

- Checker source manifest: `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd`.
- Checker executable: `61e416ea4659ef3c9e00e3f1cf4af2fe181d50528e57219b94ffad765ec802e3`.
- Frontend manifest, 288 sources/headers: `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed`.
- `kir/owner_selection.go`: `da77f6ce94ad8d572e252d944b7b27c99942cdb5cc2696df93a4dc9ad548e335`.
- `kir/lazy_owner_arguments.go`: `cbce20a875d5c0846259a30273da75657266d652b2390ade7098be9db97bca85`.

## Temporary cleanup

The task-owned checker snapshot, compiler binaries, generated programs, caches,
probes and logs were removed after recording results: **one temporary root plus
its marker / 3,346 files / 359,571,960 logical bytes** (about 342.9 MiB).
No other temporary prefixes were removed.
