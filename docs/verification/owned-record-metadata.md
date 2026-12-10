# Owning-record metadata mutation verification

Date: 2026-11-03.

This batch enables ordinary copyable field/path assignment and compound updates
on supported flat owning records. It preserves their Box owners and infers
whole-record mutable borrowing through direct, forwarded and recursive calls.
See the [language contract](../cpp-owned-record-metadata.md).

## Generated-code comparisons

| Scope | Corpus and complete observations | Passing executed modes |
| --- | --- | --- |
| Metadata and ownership composition | 1,550 inputs; 24 numeric values, full long/NUL labels and nested text, dynamic-array contents; nine Box payload families × four typed values | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded composition | 1,550 inputs at each capacity 0/1/2; six values/flags, full labels/nested text and zero occupied slots after each call | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; private owners absent from public headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Existing mutable Box-field regression | 1,550 inputs; full text and nine typed payload paths | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Existing owning-record regression | 257 inputs | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Runnable example | Result 42 after a helper updates metadata on the caller's record | Clang O2 with UBSan, ASan/UBSan, full Valgrind |

The 1,550-case corpus comprises 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Main record arithmetic uses
remainder 1000; typed paths retain full-width values and fixed-width wrapping.
This is finite-corpus evidence, not exhaustive integer-domain coverage.

The handwritten Go oracle uses ordinary struct pointers, arrays, slices, Maps
and explicit control flow. It explicitly copies pre-update slice/Map snapshots.
It does not reproduce KIR opcodes, ownership inference or C++ emission. Every
result byte and typed numeric value is compared exactly, including strings
with embedded NUL bytes; no checksum or numerical tolerance replaces results.

The main workload covers scalar/string updates, nested metadata fields, fixed
array set/compound paths, dynamic-array append/replacement and Map replacement.
Snapshots taken before updates retain their contents. Index and RHS helpers
record all six evaluation events, proving source order and one evaluation per
operand. Mutations compose with lazy selecting calls, short-circuit guards,
Box payload writes/reads, callback-local records and later whole-record spread
or consuming returns. Mutable borrowing reaches recursive functions;
consumption takes precedence when a function returns its updated record.

The bounded reference models capacity explicitly. Zero capacity produces
normal absent/zero observations. Checked observations may supply copyable
metadata/RHS values without leaving occupied slots after a call. No workload
intentionally crashes a process or exhausts a native loop/allocation limit.

Valgrind enables full leak checking, all leak kinds and error exit 99. All
executed generated-code checks pass without reported memory errors or leaks.
These are exercised-path results, not a proof for arbitrary programs.

## Validation and compiler memory

Thirteen source flows must reject with no partial C++: const direct or helper
updates, moved roots, called mutation/consumption in selectors or RHS, overlapping
whole-record borrows, sibling mutable/read uses and owner-field replacement.
Two const direct-write cases reject in the frontend; eleven reject in checked
KIR. The existing 17 mutable Box-field rejection cases also pass.

Compiler-memory fixtures contain **14 graphs**: one accepted three-module graph,
two frontend rejections and eleven raw frontend successes that must fail later
KIR validation before workload compilation. Their files are created within the
compiler-memory subtest's lifetime. Baseline raw KIR, diagnostics and ordinary
exit status are compared with compiler-self memory-tool execution.

KIR tests cover **27 canonical transport/emission cases**: nine Box payload
families by `record-set`, `value-set` and `value-update`. They check inferred
mutable record signatures and stable encode/decode/re-encode. Eight further
cases reject readonly/moved roots, owner fields, invalid paths and same-root
mutation/consumption in RHS or selectors. Three RHS-read cases keep direct and
compound metadata reads valid. Existing value-path validation and safety
traversal also pass. Source-driver checks retain strict freestanding rejection.

## Results and acceptance

Native workload subtests pass: effects **18.62**, bounded composition **34.06**,
separate library **20.04**, existing Box-field regression **18.25**, existing
owning-record regression **7.62** and example **3.40 seconds**.

The initial batch incorrectly expected const direct-write diagnostics from
checked KIR. The frontend correctly rejected these earlier with its immutable
target guard. The rejection-stage expectations and the corresponding existing
owning-record negative case were corrected; no product code or native workload
changed. The initial whole-package result is not reported as a pass. A focused
input/owning-record-rejection/compiler-memory rerun supplies the final static
and compiler-memory evidence together with the passed native groups above.

The corrected focused input/owning-record-rejection/compiler-memory rerun
passes in **443.511 seconds**, including its mandatory checker gate. Its root
takes **365.54 seconds**; input checks include the ordinary frontend build and
take **149.65 seconds**. Compiler memory passes in **215.85 seconds**, including
ASan/UBSan **194.33** and full Valgrind **21.34 seconds**. All 14 graphs preserve
baseline raw KIR bytes, diagnostics and ordinary exit status. The corrected
13 source rejections and 15 existing owning-record rejections all pass.

Seven LSan groups are skipped after runtime controls report the ptrace
restriction: effects, three bounded capacities, separate library, the existing
Box-field regression and compiler memory. These are **not leak-free results**.
ASan uses `detect_leaks=0`; full Valgrind supplies the executed leak checks.

The CLI emits checked KIR and executable C++ for the new example using the
already gated frontend. The helper's record parameter serializes as
`borrow-mut` and its metadata update remains a typed `value-update`. No separate
frontend build is required for this smoke check.

Focused KIR/ownership/path tests pass in **0.268 seconds**. Related package
runs pass: sourcecompiler **0.089**, sourcecli **0.034**, cppbindings **0.176**,
hakuryu **0.007**, kir-source **0.016** and coverage-report **14.338 seconds**.
Printf vet passes for these packages, KIR and frontend tests. These are focused
checks, not a full-suite or unrestricted-vet claim. Verification/build timings
are not program throughput measurements or WCET/memory-budget evidence.

## Implementation and checker provenance

The existing frontend already represents these writes. The
[metadata checks](../../kir/owned_record_writes.go) validate the live mutable root and
reject called root invalidation before selector/RHS checking. The ordinary
field/path validators reject owner fields while checking copyable target types,
operators and bounds. Mutation inference reaches statement targets as well as
Box/record calls. Existing C++ path lowering evaluates selectors before RHS,
then obtains and updates the checked destination without copying the root.
No source syntax, KIR opcode, runtime borrow flag, new Box allocation or manual
release operation is added by metadata borrowing itself. Explicit string,
array and Map value operations retain their normal storage costs.

Kenbi release revision: `91bf1f2a756687793e324c26008f9f309a1a964b`. A fresh
**21-file** source/package snapshot matches current working and committed
sources. Sorted indented JSON manifests use no final newline.

- Checker source/package manifest SHA-256:
  `4f8be5b8c6e7f21f970d4c60cb65a2b4bcec3aeab623d9b42caa0e981e1ae364`.
- Rebuilt release checker binary SHA-256:
  `01748781f9821e40857a2740df8a0799cc8cb73241f56a86c1efc0ea07f2abed`.
- Frontend source/header manifest, **288 files**, keys relative to `frontend/cpp`,
  SHA-256 `8ef4973b60d6a16ae2ad863a48e34f10105c7c6e398f27bb73329ef2e6a485bb`.

The mandatory pre-compilation gate checks **161 translation units / 541 reported
function-name entries**, with file-wide ownership, bounds and initialisation,
zero unchecked entries, zero findings and zero unsafe vouches. Static-only
double-free, unvalidated-index and uninitialized-read controls run first and
are never compiled. Generated application/library/client units pass their
ownership gates before native compilation.

The frontend's modeled ownership counters remain `memoryFunctions=0,
verified=0`. Clean configured checking is the development acceptance gate,
not a whole-compiler static memory-safety proof. See the
[configured boundaries](../koichiro-configured-safety.md). No checker configuration
is disabled to admit this feature. Native public owner ABI, escaped references,
owner-bearing loop backedges and nested owning storage remain outside scope.

## Progress accounting

The unchanged catalog remains **two supported / 46 partial / zero pending** out
of 48 goals: **4.2% fully closed stated goals / 100% first-use reach**. Ten
partial scopes expand. These are not overall completion, exhaustive C++ syntax
coverage or effort-weighted percentages. Selected low-level rows remain
6 closed / 20 partial / 11 pending; high-level rows remain 0 closed / 18 partial /
0 pending. No method spelling, acceptance denominator or fully closed-goal
credit is added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendOwnedMetadata$' -count=1 -timeout=45m -v
# Focused final rerun after correcting rejection-stage expectations:
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendOwnedMetadata/(Inputs|OwnedRecordRejections|CompilerMemory)$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(OwnedMetadata.*|OwnerMutableProjections.*|OwnedBorrow(InferenceAndValidation|Rejections)|OwnedRecord(Validation|ConstructionTransfersFields)|OwnerProjections.*|OwnedRecordMerge.*|RecordMergeContract|ValuePath(Validation|SafetyTraversal))$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches and logs were removed
after recording the results: **one temporary root plus its marker / 3,302 files /
229,373,969 logical bytes** (about 218.7 MiB). No other temporary
prefixes were removed.
