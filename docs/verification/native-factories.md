# Native-backed owner factories

Date: 2026-11-06.

Stable C++ object variables now feed direct factories returning Box, supported
flat owning records or BoundedBox. Lazy owner selections and checked bounded
observations preserve inferred readonly/mutable/consume modes. See the
[language contract](../cpp-native-factories.md).

## Behavioral scope

`TestCPPFrontendNativeFactories` uses 1,550 inputs: 13 boundary/interior values,
the inclusive -512..512 sweep and 512 seeded signed bit patterns. Main native
arithmetic uses remainder 1000 before mutation, avoiding native signed overflow.
Typed payloads cover boolean and signed/unsigned 8/16/32/64-bit values, including
narrowing and signed conversion cases. Complete values and embedded-NUL strings
are compared without hashes or tolerances.

| Workload | Observations | Modes |
| --- | --- | --- |
| Main and typed factories at capacity 0/1/2 | 26 main values, complete event trace and NUL strings; nine payload families with eight values each plus ten native scalar lazy-flow observations; zero occupied slots and zero surviving native resources after each evaluator | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client at capacity 0/1/2 | Complete C++ strings and scalar C ABI results; seven native resources constructed/released per combined client iteration, zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Allocation/move probe | 128 cycles × 64 generic factory observations per mode; no extra allocation/release/native move in the sampled loop, zero occupied slots and balanced observed heap cleanup | Clang O0/O2 and GCC with UBSan |
| Public CLI example | KIR/C++ generation, output 21 at capacity zero and 42 at capacity one, strict profile rejection before output | Kenbi before Clang O2, ASan/UBSan, full Valgrind |

The handwritten Go model uses ordinary mutable counter objects, explicit
resource consumption and independent bounded-allocation success. It tracks
complete event order and native live/created/released counts without relying on
GC timing or calling KIR validation/emission. A mutation still occurs when the
subsequent bounded allocation fails. A read borrow may share an outer read
borrow; consuming factories release their native input on normal return.
Lazy branches call only the selected factory and keep unselected native
objects alive until ordinary scope exit. Possibly consumed bindings cannot be
used after a static ownership join.

The source workload selects Box and owning-record factory results, observes
native-backed bounded results, instantiates copied record/string generic hints,
and uses callback-local native objects. A separate scalar evaluator compares
readonly/mutable/consuming native calls in ternaries and both short-circuit
operators, selected and skipped side effects, moved-state joins and resource
lifetimes. KIR negatives additionally check conflicting lazy siblings and a
consuming guard followed by a forbidden read. The callee allocates a bounded
slot after a temporary result is observed and released. The generic allocation
probe uses concrete native parameters with copied int64 hints. These are finite
composition tests, not arbitrary C++ template or native API compatibility.

## Rejections and compiler memory

The targeted groups include **81 source rejections**: 12 native-factory cases,
13 owner-factory cases, 12 bounded-snapshot cases, 12 concrete generic-owner
cases, 16 Box-field cases and 16 native control-flow cases. New cases cover
temporary or selected native inputs, const mutation, conflicting mutable/consume siblings, use after direct
or possible branch consumption, symbolic/resource type arguments and indirect
owner signatures. KIR unit tests additionally reject native field inputs,
native-valued selections and symbolic generic factory eligibility.

Compiler-memory checks process **13 module graphs**: one accepted two-module
workload, one frontend rejection and 11 frontend-accepted graphs subsequently
rejected by KIR. ASan/UBSan and full Valgrind compare exact compiler JSON or
ordinary diagnostics with unsanitized execution. Frontend acceptance alone is
not language-level acceptance. No rejection workload intentionally crashes.

The complete frontend Kenbi gate requires static positive controls for double
free, unchecked indexing and uninitialised use, followed by zero findings and
zero unchecked overrides. Ownership, bounds and initialisation are file-scoped
for 161 translation units / 541 reported function-name entries. Its
`memoryFunctions=0` and `verified=0` model counters do not indicate disabled file
scope or count all proved operations. Native fixture contracts, generated
programs and separate library/client units retain their pre-compilation gates.
The CLI smoke enables ownership at file scope for 38 reported function-name
entries and verifies four modeled memory flows in each generated unit. Bounds
and initialisation are off in that probe. It does not inherit the frontend's
three-axis credit or establish complete generated-code memory coverage.

ASan uses `detect_leaks=0`; it supplies address/undefined-behavior evidence.
Independent full Valgrind checks all leak kinds with a nonzero error exit. LSan
workloads run only after an intentional-leak control reliably detects its leak;
an unavailable runtime is recorded as a skip with no leak-free credit.
These observations do not prove all inputs, native contracts, total heap bounds
or WCET.

## Recorded result

All named non-LSan targeted groups passed across the recorded targeted runs.
The final comparison/rejection/compiler-memory follow-up passed in **567.926
seconds**, including ordinary and ASan/UBSan frontend compilation. Its matrix
groups passed in 59.48 seconds, library groups in 38.98 seconds and compiler
memory group in 199.49 seconds (ASan/UBSan 179.12 including compilation; full
Valgrind 19.50). The isolated allocation/move probe and source example passed
in 5.71 and 5.58 seconds respectively. All 81 source rejections passed.

Seven LSan workload groups skipped because the runtime control reported the
ptrace limitation; none receives leak-free credit. No ASan/UBSan or full-Valgrind
errors were reported for the generated programs or compiler workloads. Public
CLI smoke checks passed at capacities zero and one, including exact output,
Kenbi gates and all-zero-error full-Valgrind summaries.

Related KIR checks passed in 0.805 seconds. Sourcecompiler, sourcecli,
cppbindings, hakuryu, kir-source and coverage-report packages passed; the last
coverage-report run took 10.324 seconds. Printf vet passed for KIR, frontend
integration tests and those six packages. These are check durations, not runtime
performance measurements or a full frontend regression-suite pass.

## Cost and progress

Only eligibility changes. Existing native calls, inferred ownership flow,
operand staging and lazy branch joins provide execution. No new allocator,
reference count, runtime ownership type or manual release operation is added.
The scalar probe samples 8,192 factory observations per mode after constructing
its native resource. Copied strings/collections and factory bodies retain their
ordinary costs. This is not a throughput benchmark or a universal zero-cost
claim. Hosted native objects remain hosted.

Twelve existing partial scopes expand. The fixed 48-goal catalog remains
**2 supported / 46 partial / 0 pending**: **4.2% fully closed goals / 100%
first-use reach**. The separate surface catalog remains low-level **6 supported /
20 partial / 11 unspecified**, high-level **0 supported / 18 partial**.
No denominator or fully closed-goal credit changes. These counts are not total
language completion or exhaustive C++ syntax coverage.

Native temporaries/selected inputs, native-valued owner selections, native field
inputs, resource/symbolic generic arguments, indirect owner signatures and broad
public ownership ABI retain their restrictions. Explicit foreign contracts and
hosted/freestanding profiles are unchanged.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendNativeFactories$' -count=1 -timeout=45m -v
KIR_KENBI=<path-to-fresh-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendNativeFactories/(Inputs|Matrix|Library|CompilerMemory)$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(NativeOwnerFactory.*|LazyOwner.*|NativeObject.*|OwnerSnapshot.*|Stable.*|OwnerSelection.*|GenericOwner.*|ForeignEffects(Analysis|OwnershipBoundary|GenericBoundary))$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
hakuryu -frontend <checked-frontend> -cpp-bindings <counter-bindings.json> -box-slots 1 -executable examples/native-factories.kirsrc
```

The example uses the test counter catalog and native header include path;
`counter` is not a built-in standard module. Verification covers the listed
targeted groups and related KIR/package checks, not the full frontend regression
suite or every external C++ library.

## Provenance

Kenbi was rebuilt from a 21-file snapshot of the current checkout, based on
revision `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. One file,
`src/kenbi.nim`, differs from that revision: a text-reporting message changes;
JSON analysis and verification policy are unchanged by that diff. The snapshot
matches the actual checkout used for verification. SHA-256 manifests use
sorted, indented JSON without a final newline; frontend keys are project-relative.

- Checker source manifest: `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd`.
- Checker executable: `f3088bd29b0d4e1644509c5400a7de52938e548e622eb772022c682b9ec4a76d`.
- Frontend manifest, 288 C++ sources/headers: `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed`.
- `kir/owner_selection.go`: `df0f9734ef707582b6f423d4155b20cff1ee7928138f8266b178a4cceaab6480`.
- `kir/stable_bounded_snapshots.go`: `ca243b15a2b0300be3b7835f19425cd1b94bd57ba591bc3a0e214ce9b00aa05f`.
- `kir/lazy_owner_arguments.go`: `7e661d74cb44495110d4b7cd6263b0bfb712d7fc32ac0d8bb30fbc843fccf01f`.

## Temporary cleanup

The task-owned checker snapshot, compiler binaries, generated programs, caches,
probes and logs were removed after recording results: **one temporary root plus
its marker / 3,459 files / 441,548,089 logical bytes** (about 421.1 MiB).
No other temporary prefixes were removed.
