# Owner-taking and closed generic bounded snapshot factories

Date: 2026-11-05.

This extends temporary checked observations to direct bounded factories that
borrow, mutate or consume stable existing resources, including closed generic
instantiations. See the [language contract](../cpp-owner-factories.md).

## Behavioral evidence

Validation covers the named groups under `TestCPPFrontendOwnerFactories` and
related KIR/package checks, not the entire frontend regression suite. The finite
Go corpus contains 1,550 inputs: 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Main arithmetic normalizes
with remainder 1000. Full values and bytes are compared, without hashes or
numeric tolerances.

| Workload | Compared observations | Native modes |
| --- | --- | --- |
| Main and typed factories, capacity 0/1/2 | 28 main numeric values, complete embedded-NUL strings and ordered event trace; nine scalar families with eight values each; zero occupied slots after each evaluator and zero surviving native resources | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client, capacity 0/1/2 | Complete C++ strings and scalar C ABI output; one native resource constructed/released per evaluation, zero survivors | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Allocation probe | 128 cycles × 64 forwarding factory observations per mode; no additional heap allocation/release during calls, zero occupied slots and balanced observed owner cleanup | Clang O0/O2 and GCC with UBSan |
| Public CLI example | Checked KIR/C++ output, 40 at capacity zero and 42 at capacity one, strict-profile rejection before output | Kenbi before Clang O2, ASan/UBSan, full Valgrind |

The Go model independently tracks events, capacity-sensitive success and explicit
resource transfers. It does not execute KIR or depend on Go GC timing. Cloning a
borrowed token and replacing an owning local require a second slot while the
original remains alive. Forwarding consumes the existing token; its checked
observation releases that slot before the outer callee allocates. Conditional
selection retains an unselected binding's runtime lifetime. Mutable factories
update their Box even when bounded allocation fails. The model compares these
effects separately from the checked returned value.

Typed factory payloads are boolean and signed/unsigned 8/16/32/64-bit integers,
including narrowing and signed conversion expectations. Concrete generic
arguments in the runtime workload include int64, string, a copyable record and
a checked result record; eligibility unit tests additionally cover closed
floating, complex, array, Map and function shapes. Unit proof acceptance is not
runtime evidence for every such instantiation or arbitrary C++ templates.

## Ownership and compiler boundaries

The source rejection group contains 13 new cases and 40 related regressions:
12 bounded-snapshot, 12 concrete-generic-owner and 16 Box-field cases. They cover
temporary factory resource arguments, temporary field bases, partial
field consumption, const/live-reference violations, same-root sibling conflicts,
use after Box/bounded consumption, symbolic/resource type arguments and indirect
owner signatures. KIR unit tests additionally reject selected resources and native, reference,
shared, task and channel factory arguments.

Compiler-memory checks process 14 source module graphs: one accepted two-module
workload, one frontend rejection and 12 frontend-accepted graphs subsequently
rejected by KIR. ASan/UBSan and full Valgrind compare exact compiler JSON or
diagnostics against ordinary execution. A frontend-accepted graph is not
language-level acceptance. No rejection workload intentionally crashes.

The complete frontend Kenbi gate checks 161 translation units and 541 reported
function-name entries with ownership, bounds and initialisation at file scope.
Static positive controls must detect double-free, unchecked indexing and
uninitialised use before C++ compilation. The gate requires zero findings and
zero unchecked overrides. `memoryFunctions=0` and `verified=0` are model counters,
not absence of enabled file scope and not a count of proved memory operations.
Generated programs, native fixture contracts and separate library/client units
also pass their existing Kenbi gates before compilation. The CLI smoke enables
ownership at file scope for 34 reported function-name entries in each generated
unit, with six modeled memory flows verified. Bounds and initialisation are off
in that generated-unit probe; it does not inherit the frontend's three-axis
credit or establish complete generated-code memory coverage.

ASan uses `detect_leaks=0`; it supplies address/undefined-behavior evidence.
Independent full Valgrind uses all leak kinds and a nonzero error exit. LSan
runs only after its intentional-leak control successfully detects the leak;
a ptrace-incompatible control is recorded as a skip with no leak-free credit.
These are finite verification observations, not proofs of all inputs, all
ownership operations, total heap bounds or WCET.

## Recorded result

All listed non-LSan targeted groups passed, collected across targeted runs.
The final rejection/compiler-memory follow-up passed in **479.735 seconds**,
including compilation of ordinary and ASan/UBSan frontends. Main matrix groups
passed in 70.95 seconds, separate library groups in 45.43 seconds, the isolated
allocation probe in 2.92 seconds and the source example in 3.63 seconds.
Seven LSan workload groups skipped after their ptrace-incompatible runtime
control; none receives leak-free credit. Generated programs and the compiler
reported no ASan/UBSan or full-Valgrind errors in these workloads.

Related KIR checks passed in 0.775 seconds. Sourcecompiler, sourcecli,
cppbindings, hakuryu, kir-source and coverage-report packages passed; the
coverage-report run took 15.055 seconds. Printf vet passed for KIR, frontend
integration tests and those six packages. These are validation durations,
not runtime performance measurements or a full frontend regression pass.

## Cost and progress

Only the eligibility proof changes. Existing operand staging, inferred resource
modes and ownership validation provide execution. There is no new allocator,
reference count, runtime owner representation or manual-release requirement.
The scalar probe covers 8,192 factory observations per mode; independent heap
owner construction occurs outside its sampled loop. It is not a throughput
benchmark or a zero-cost claim for copied strings/collections or arbitrary
factory bodies. Hosted owners remain hosted.

Eleven existing partial scopes expand. The fixed 48-goal catalog remains
**2 supported / 46 partial / 0 pending**: **4.2% fully closed goals**, **100%
first-use reach**. The separate surface catalog remains low-level **6 supported /
20 partial / 11 unspecified**, high-level **0 supported / 18 partial**. No whole
goal or denominator changes. These counts are not total language completion or
exhaustive C++ syntax coverage.

## Provenance

The checker was rebuilt from a 21-file snapshot matching revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`; snapshot files were compared with both
the current checkout and that revision. SHA-256 manifests use sorted, indented
JSON with no final newline. Frontend manifest keys are project-relative paths.

- Checker source manifest: `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Checker executable: `8b805ae82db70242702fa0b0da7a20102afc1d1aecd6221c497e88e0760489f1`.
- Frontend manifest, 288 C++ sources/headers: `6c23678a6d838f969fe83d7fb997fcbfc2e44c48c5c19c9efd1830758c7151ed`.
- Eligibility implementation, `kir/stable_bounded_snapshots.go`: `04bda80d02308cd5153afdf3d2993ed68ad49ba38b27a2e4c213a174b3062526`.

## Reproduction

```sh
KIR_KENBI=<path-to-fresh-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendOwnerFactories$' -count=1 -timeout=45m -v
KIR_KENBI=<path-to-fresh-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendOwnerFactories/(Inputs|CompilerMemory)$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(OwnerSnapshot.*|Stable.*|GenericOwner.*|BoundedObservations.*|ForeignEffects(Analysis|OwnershipBoundary|GenericBoundary))$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
hakuryu -frontend <checked-frontend> -box-slots 1 -executable examples/owner-factories.kirsrc
```

## Temporary cleanup

The task-owned checker snapshot, compiler binaries, generated programs, caches,
probes and logs were removed after recording the results: **one temporary root
plus its marker / 3,345 files / 341,184,012 logical bytes** (about 325.4 MiB).
No other temporary prefixes were removed.
