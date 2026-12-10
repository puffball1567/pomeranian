# Read-only Box field reference verification

Date: 2026-11-03.

This batch admits `boxRef(record.owner)` for direct scalar Box fields of stable
whole-record variables, including const and read-borrowed roots. Stored views
and their aliases freeze the whole containing record until their lexical scope
ends. See the [language contract](../cpp-record-field-references.md).

## Behavioral corpus

| Scope | Compared observations | Passing executed modes |
| --- | --- | --- |
| Field observations and ownership effects | 1,550 inputs; complete strings with 25 numeric values, long/NUL text, nested text and array contents; nine payload families with five values each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded composition | 1,550 inputs at each capacity 0/1/2; five values/flags, complete text, zero occupied bounded slots after return | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; private owners/references absent from public headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Existing scalar references | 257 inputs; checked reads, identity, null and aliases | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Runnable example and public CLI | Result 42 after a view scope ends and its Box field is replaced | Clang O2, ASan/UBSan, full Valgrind |

The 1,550 cases comprise 13 boundary/interior values, the inclusive -512..512
sweep and 512 seeded signed bit patterns. This is finite behavioral coverage,
not exhaustive integer-domain coverage. Main arithmetic uses remainder 1000;
typed paths retain full-width values and fixed-width wrapping. Payloads include
boolean and signed/unsigned 8/16/32/64-bit integers. Comparisons use complete
output bytes and numeric values, not checksums or approximate equality.

The handwritten Go oracle uses ordinary struct-field pointers and explicit
updates. It independently models field storage identity, aliases, null reads,
lazy observations and mutation of an independent record. Observations precede
subsequent updates; KIR's stronger lexical freezing rule is tested separately.
The oracle does not implement the compiler's analyzer or emitter.

Generated workloads exercise forwarded views, readonly record calls, callback-
local references, transient RHS observations, post-scope metadata updates, Box
replacement and whole-record transfer. All exercised dynamic checks complete
without reported memory errors or leaks. ASan uses `detect_leaks=0`; Valgrind
enables full leak checking with every leak kind treated as an error (exit 99).
No workload intentionally crashes or drives a native loop limit into failure.

## Validation and compiler memory

Sixteen new source flows reject without partial C++ output: four in the
frontend and twelve in checked KIR. They cover temporary/selected bases,
container/capture escape, moved origins, payload/other-field/metadata writes,
Box replacement, whole moves/spreads/reassignment, mutation calls, aliases that
remain live after their last read and same-root readonly/exclusive call arguments.
Existing scalar-reference rejection and escape tests also pass.

Compiler-memory checks execute **17 module graphs**: one accepted three-module
graph, four frontend rejections and twelve raw frontend successes that must
subsequently fail checked KIR. ASan/UBSan and full Valgrind preserve baseline
KIR bytes, diagnostics and ordinary exit status across all graphs.

KIR unit tests cover **36 canonical transport/emission combinations**: nine
payloads with mutable, const, explicitly borrowed and forwarded-alias forms.
They check inferred readonly record borrowing and canonical encode/decode.
Eight additional lifetime/origin rejections cover six exclusive-use conflicts
and two unstable bases. Scope/staging checks verify alias lifetime termination,
transient observation, resumed replacement and whole-record origin tracking.
The source driver retains strict freestanding rejection.

## Executed results

The focused frontend package passes in **983.027 seconds**, including its
mandatory pre-compilation gate. Its feature root takes **859.12 seconds**:
inputs/build **299.65**, effects **28.85**, bounded capacities **51.16**, library
**21.34**, scalar-reference regression **8.10**, rejection regression **0.11**,
verified native-import/CLI integration **10.71**, example **5.55**, and compiler
memory **433.64 seconds**. Compiler ASan/UBSan takes **392.72** and Valgrind
**40.52 seconds**.

Seven LSan groups skip after runtime controls report the ptrace restriction:
effects, three bounded capacities, library, verified import and compiler memory.
They supply **no leak-free evidence**. Executed full Valgrind checks supply leak
evidence for the exercised paths.

Focused KIR tests pass in **0.703 seconds**. Related packages pass: sourcecompiler
**0.271**, sourcecli **0.104**, cppbindings **0.416**, hakuryu **0.024**, kir-source
**0.022** and coverage-report **32.876 seconds**. Printf vet passes for these
packages, KIR and frontend tests. These are focused checks, not a full regression
suite or unrestricted-vet claim. Build/test durations establish no application
throughput, WCET or total stack/heap bound.

## Kenbi integration and provenance

Kenbi release revision: `97a291f6f72669b6ae9921a09a721814db23d9c7`.
The main batch uses a fresh 21-file source/package snapshot matching committed
sources. Its manifest SHA-256 is
`4f8be5b8c6e7f21f970d4c60cb65a2b4bcec3aeab623d9b42caa0e981e1ae364`;
the rebuilt checker binary SHA-256 is
`b3d654cb814f2a2770692ebf7b7ec34b69f86b08d0086527ded57ea76cb23c3d`.

During verification, the working source/package files received comments and a
Nim minimum-version change from 2.0 to 2.2, without analysis/CLI logic changes.
A second fresh 21-file snapshot matches those working files. Its manifest is
`c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`;
its rebuilt checker binary is
`961b415d860c0e2c155fb13be1e46907aff9007729f2245ca4dd691322ad85ff`.
Both identify as `kenbi 0.1.0` with Ubuntu Clang 14.0.0. Sorted, indented JSON
manifests use no final newline. The frontend manifest contains **288 files**,
with relative source/header keys and SHA-256
`a4fab62a4e0da91ec712068060e3f0ec6246c09404412bb39df02b63d0d39858`.

Both checkers pass the mandatory gate for **161 translation units / 541 reported
function-name entries**, with file-wide ownership, bounds and initialisation,
zero unchecked entries, zero findings and zero unsafe vouches. The second gate
takes **141.948 seconds**. Static-only double-free, unvalidated-index and
uninitialized-read controls run first and are never compiled. The frontend's
modeled counters remain `memoryFunctions=0, verified=0`; clean configured checking
is a development gate, not a whole-compiler static safety proof.

The current CLI accepts `--format=json` and `--emit-contracts` with a source,
`--compile-commands` and Clang arguments. This integration has no `knbp`
dependency. Both rebuilt checkers produce identical parsed check and contract
JSON for the verified-borrow header/signature assertions, with no findings.
The full batch additionally exercises `@kenbi import cpp` through the public
CLI, including required-verifier failure. Finally, the working-source checker
checks public-CLI-generated example C++ before compilation; its ownership scope
is file-wide with 28 function entries, zero unchecked entries/findings/vouches.
Clang O2, ASan/UBSan and full Valgrind then execute it and return exactly 42.
Bounds/initialisation are off for that generated example gate, unlike the
frontend gate above. No configured C++ source-effects guarantee is claimed;
see [adoption boundaries](../koichiro-configured-safety.md).

## Progress and implementation

Stable [origin admission](../../kir/owner_field_references.go) and
[reference flow](../../kir/reference_flow.go) reuse the containing record's
ownership identity. Existing exclusive-use guards reject conflicts. The emitter
uses the existing allocation-free `const T*` descriptor and Box `.borrow()`.
There is no added reference count, runtime borrow registry or new KIR opcode.

Ten partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**: **4.2% fully closed goals / 100% first-use reach**.
Selected low-level rows remain 6 closed / 20 partial / 11 pending; high-level
rows remain 0 closed / 18 partial / 0 pending. These are stated-scope counts,
not overall completion, exhaustive C++ coverage or effort-weighted percentages.
Mutable/escaping/general projected references and loop reference joins remain
outside this feature's scope.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendFieldReferences$' -count=1 -timeout=45m -v
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendKenbi$' -count=1 -timeout=8m -v
go test -buildvcs=false ./kir -run '^Test(OwnerFieldReferences.*|ScalarReference(Validation|RejectsLifetimeViolations)|OwnedFieldReplacement.*|OwnedMetadata.*|OwnerMutableProjections.*|OwnedBorrow(InferenceAndValidation|Rejections)|OwnedRecord(Validation|ConstructionTransfersFields)|OwnerProjections.*|OwnedRecordMerge.*)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshots, compiler outputs, caches and logs were removed
after recording the results: **one temporary root plus its marker / 3,423 files /
245,083,729 logical bytes** (about 233.7 MiB). No other temporary
prefixes were removed.
