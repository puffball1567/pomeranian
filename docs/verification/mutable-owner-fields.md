# Mutable owning-record field verification

Date: 2026-11-03.

This batch adds stable scalar Box field mutation, call-scoped mutable field
borrows and whole-record mutation inference. It preserves caller-owned storage
and adds no source syntax, KIR opcode, owner allocation or manual release
operation. See the [language contract](../cpp-mutable-owner-fields.md).

## Native behavioral corpus

The main comparison uses **1,550 inputs**: 13 boundary/interior values, the
inclusive -512..512 sweep and 512 seeded signed bit patterns. Record arithmetic
uses remainder 1000; typed paths preserve full-width input and fixed-width
wrapping. Each input compares the full hex-encoded result string, including
**20 numeric values**, long/NUL labels, metadata text and array contents. Nine
Box payload paths compare **four complete values each**, covering boolean and
signed/unsigned 8/16/32/64-bit payloads. No hashes or numerical tolerances replace
behavioral comparisons.

The cases exercise direct field writes, read-modify-write, forwarded/recursive
record calls, mutation through scalar Box-taking helpers, conditional and
short-circuit updates, independent mutable record roots, fresh Box factories
borrowing fields, callback-local mutable records and later whole-record
spread/transfer. Parameter checks require mutable borrowing through the call
graph and require consumption to take precedence for a function that updates
then returns its record. Metadata snapshots remain independent values.

The handwritten Go oracle uses ordinary structs/scalars, explicit branches and
in-place field updates through Go pointers. It does not implement the KIR
borrow analyzer, source lowering or native emitter. Its full-value comparisons
are finite-corpus evidence, not exhaustive input-domain coverage.

Three bounded workloads use the same **1,550 inputs at capacities zero, one
and two**. Each compares four values/flags and **zero occupied bounded slots
after every call**, composing lazy metadata/payload reads with checked RHS
observations and mutation. Zero capacity returns ordinary absence/zero values.
No workload intentionally crashes or drives a native loop/allocation limit
into failure.

A separate public library/client comparison uses **1,550 inputs**, comparing
the complete string through a C++ wrapper and a scalar C ABI update result.
Private Box types must not occur in the public header. The runnable example
returns 42 after a record-parameter update.

## Static and compiler-memory cases

The source suite requires **17 unsafe flows** to reject with no partial C++:
const direct/forwarded updates, temporary and selected mutable bases, moved
records, overlapping mutable/read arguments (including distinct fields of one
record), overlapping sibling operations, nested RHS mutation/consumption,
partial field transfers and owner-field replacement. Two reject in the
frontend and 15 reject in checked KIR.

Compiler-memory cases comprise **18 graphs**: one valid three-module graph,
two frontend rejections and 15 raw frontend successes that must fail later
KIR validation before native workload compilation. Compiler-self memory checks
compare baseline KIR bytes, diagnostics and ordinary exit status for all graphs.

KIR tests cover **27 canonical transport/emission cases** (nine payload families
by direct write, Box-field call and whole-record call). They check native
reference signatures and fixed-point mutation inference. Seven further
rejections cover const, explicitly read-borrowed, temporary and moved roots,
borrowed-record escape and partial field transfer. Four overlapping expressions
must reject, while an ordered RHS read of another field must remain valid and
leave the record unconsumed. The source driver retains strict freestanding
rejection. Existing scalar-owner and owning-record regressions are included.

## Results

| Scope | Corpus | Executed passing modes |
| --- | --- | --- |
| Mutable fields, ownership effects and nine payload families | 1,550 inputs; complete strings and 36 typed values per input | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded RHS composition | 1,550 inputs at each capacity 0/1/2, complete observations and occupied-slot count | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 full C++ string and scalar C ABI results | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Runnable example | Result 42 | Clang O2 with UBSan, ASan/UBSan, full Valgrind |
| Existing scalar mutable-borrow regression | 257 inputs | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Existing owning-record regression | 257 inputs | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |

All executed generated-code modes pass exact comparisons. Valgrind enables
full leak checks and treats all leak kinds as errors with exit 99. No memory
errors or leaks are reported by these executed checks. Existing scalar-borrow
rejections (25 cases) and owning-record rejections (15) also pass. Cases can
overlap; these counts are not syntax coverage.

The native batch's workload subtests pass: effects **17.45**, bounded composition
**32.08**, separate library **14.28** and example **3.48 seconds**. Its
compiler-memory stage initially failed before memory-tool execution because
input files belonged to an already completed sibling subtest. The fixture now
recreates its 18 inputs inside the compiler-memory subtest's own lifetime.
The corrected input/compiler-memory batch is run separately; no product code
or native workload behavior changed during that fixture correction. The initial
package exit is not described as a passing whole-package result.

The corrected input/compiler-memory rerun passes in **490.887 seconds**,
including the mandatory checker gate. Its root takes **407.62 seconds**; the
input stage includes the ordinary frontend build and takes **163.77 seconds**.
Compiler memory checks pass in **243.85 seconds**, including ASan/UBSan
**215.28** and full Valgrind **28.33 seconds**. All 18 graphs preserve baseline
raw KIR bytes, diagnostics and ordinary exit status. The original input-lifetime
failure is superseded by this corrected verification; it was not a compiler
memory defect. Generated-code workload subtests and this corrected compiler
run together supply the accepted evidence for this batch.

Six LSan groups are skipped after independent runtime controls report the
ptrace restriction: main effects, three bounded capacities, separate library
and compiler memory. These are **not leak-free results**. ASan uses
`detect_leaks=0`; full Valgrind supplies the executed leak checks. The focused
runs do not establish arbitrary-program safety, target execution, WCET,
complete stack/heap bounds or program throughput. Timings describe verification
and compiler builds.

Host tools: Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Nim 2.2.10 and Valgrind
3.18.1 on Linux amd64. The CLI emits checked KIR and executable C++ for the
example using the already gated frontend; its record parameter serializes as
`borrow-mut`. No separate frontend build is needed for that smoke check.

Focused KIR/ownership tests pass in **0.271 seconds**. Complete related package
runs pass: sourcecompiler **0.089**, sourcecli **0.027**, cppbindings **0.184**,
hakuryu **0.008**, kir-source **0.012** and coverage-report **19.526 seconds**.
Printf vet passes for these packages, KIR and frontend tests. These are focused
checks, not a complete test-suite or unrestricted-vet claim.

## Checker and implementation provenance

Kenbi release revision: `91bf1f2a756687793e324c26008f9f309a1a964b`. A fresh
**21-file** source/package snapshot matches current working and committed
sources. Its source content manifest is unchanged from the preceding batch.

- Sorted indented JSON checker source/package manifest, no final newline,
  SHA-256 `4f8be5b8c6e7f21f970d4c60cb65a2b4bcec3aeab623d9b42caa0e981e1ae364`.
- Fresh release checker binary SHA-256:
  `b6f5095960aaa7642108ff14a56df8d34d0abe6e19bf8ed1d02a7b4b4b3a719e`.
- Frontend source/header manifest: **288 files**, keys relative to `frontend/cpp`,
  sorted indented JSON without a final newline, SHA-256
  `8ef4973b60d6a16ae2ad863a48e34f10105c7c6e398f27bb73329ef2e6a485bb`.

The mandatory gate checks **161 translation units / 541 reported function-name
entries**, with file-wide ownership, bounds and initialisation, zero unchecked
entries, zero findings and zero unsafe vouches. Static-only double-free,
unvalidated-index and uninitialized-read controls precede the implementation
check and are never compiled. Generated workload/library/client code passes
its ownership checks before compilation. The source frontend's modeled
ownership counters remain `memoryFunctions=0, verified=0`: clean configured
analysis is the development gate, not a whole-compiler static memory-safety
proof. See the [configured boundaries](../koichiro-configured-safety.md).

[Stable-root admission](../../kir/owner_mutable_projections.go) verifies a real
Box field on a whole variable. Ownership effects attach the exclusive borrow
to that root; ordinary flow validation checks const, borrowed and moved states.
The whole containing record remains the alias unit, even for distinct fields.
Partial extraction and escaped references are not admitted. Native C++ uses
existing record/Box references rather than copying owners or adding runtime
borrow flags. Inference reaches direct, forwarded and recursive calls.

## Progress accounting

The unchanged 48-goal catalog remains **two supported / 46 partial / zero
pending**: **4.2% fully closed stated goals / 100% first-use reach**. Ten partial
scopes expand; this is not overall language completion or exhaustive C++ syntax
coverage. Selected low-level rows remain 6 closed / 20 partial / 11 pending;
high-level rows remain 0 closed / 18 partial / 0 pending. No method spelling,
acceptance-goal denominator or fully closed-goal credit is added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendMutableOwnerFields$' -count=1 -timeout=45m -v
# Focused input/compiler-memory rerun used after the fixture correction:
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendMutableOwnerFields/(Inputs|CompilerMemory)$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(OwnerMutableProjections.*|OwnedBorrow(InferenceAndValidation|Rejections)|OwnedRecord(Validation|ConstructionTransfersFields)|OwnerProjections.*|OwnedRecordMerge.*|OwnerSelection.*|LazyOwner.*)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, interrupted-build objects,
caches and logs were removed after recording the results: **one temporary root
plus its marker / 3,398 files / 352,153,904 logical bytes** (about
335.8 MiB). No other temporary prefixes were removed.
