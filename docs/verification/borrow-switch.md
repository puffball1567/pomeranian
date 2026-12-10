# Borrowed ownership switch verification

Date: 2026-11-04.

This batch connects integer/string/bool switch dispatch to scalar Box, flat
owning-record, bounded-owner and immutable Ref values. Subjects, labels and
bodies cannot consume owners visible before dispatch. Each case ends its local
ownership and observations before fallthrough. See the
[language contract](../cpp-borrow-switch.md).

## Behavioral corpus

| Scope | Compared observations | Passing executed modes |
| --- | --- | --- |
| Borrowed dispatch | 1,550 inputs; complete strings with 22 numeric values, long/NUL labels, nested text and array contents; nine payload families with five values each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded cases | 1,550 inputs at each capacity 0/1/2; five values/flags and zero occupied slots after return | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; private owner/Ref types absent from public headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Borrowed-loop regression | 1,550 inputs; complete strings, 21 numeric values and nine payload families | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Existing scalar switches | 203 handwritten-Go comparisons with nested switch/loop jumps | Clang O0/O2 with UBSan |
| Runnable example and public CLI | 42 after a field view ends and the fallthrough destination replaces that field | Clang O2, ASan/UBSan, full Valgrind |

The 1,550-input corpus combines 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Main arithmetic uses
remainder 1000; typed paths retain full-width values and fixed-width wrapping.
Payloads are boolean and signed/unsigned 8/16/32/64-bit integers. Comparisons use
complete output bytes and numeric values, not checksums or tolerances. These
finite cases are not exhaustive integer-domain coverage.

The handwritten Go oracle uses ordinary structs, field pointers, dynamic case
expressions and explicit fallthrough. Guard traces check one subject evaluation,
left-to-right labels, early matching, default selection after all non-default
labels and no label reevaluation during fallthrough. It independently covers
NUL-containing string dispatch, boolean dispatch, no-match continuation,
case-local consuming helpers and returned owners, selected/local/outer/null
views, nested switches, loop continue, switch break and callback-local dispatch.
The oracle does not implement the compiler's analyzer or emitter.

Bounded cases hold two descriptors, move one local owner, then release their
scope before fallthrough or loop continue. Subsequent cases, iterations and
post-switch allocations must reuse the released slots. The handwritten reference
models logical capacity rather than Go GC timing. Zero occupied slots after
every call is checked independently of the returned values. Exhaustion produces
ordinary absent/zero results; no workload intentionally crashes or reaches a
native loop/allocation failure limit.

## Static and compiler-memory checks

Seventeen new source flows reject without partial C++ output: three in the
frontend and fourteen in checked KIR. They cover subject/label/body consumption,
spreads, returning paths, consume-then-reinitialize, nested controls, containing-
scope locals, existing/selected live-view mutation, conflicting temporary
aliases, prior/local moves, temporary reference bases, cross-case scope escape
and Ref capture. The old scalar-reference switch rejection now checks mutation
of a live observed owner. Existing scalar switch and Ref rejection groups pass.

Compiler-memory fixtures comprise **18 graphs**: one accepted three-module
graph, three frontend rejections and fourteen raw frontend successes that must
fail subsequent checked KIR. Inputs are recreated within their compiler-memory
subtest lifetime. The instrumented C++ frontend must preserve baseline raw KIR
bytes, diagnostics and ordinary exit status. Rejected flows are never compiled
into native workloads.

KIR transport/emission tests cover **54 combinations**: nine payload families
by three subject domains by case-local/outer reference placement. They verify
canonical encode/decode, emitted fallthrough and case scope endings before
later metadata updates. Other checks reject outer transfers in subjects, labels,
branches, loops, selected values and returns; admit case-local replacement and
returned owners; retain outer live-view protection and prior moved states.
Twenty-two selected pure KIR tests pass, including the new switch tests and
existing borrowed loops, generic loop constraints, scalar/selected references,
switch boundaries and while ownership state.

## Implementation, progress and limits

[Switch admission](../../kir/borrow_switch.go) checks inferred callee consumption
and structural transfers for every outer move-only name. The
[shared control walker](../../kir/control_values.go) was extracted from loop
validation and preserves generic type-argument copy proofs. Borrowed loops and
switches share value admission while keeping their own outer-owner invariants.
The old blanket owner-bearing switch rejection is removed. Existing source
parsing, checking, lowering and braced C++ case emission remain in use.

There is no new source grammar, KIR opcode, runtime borrow flag, reference count
or manual release. General outer-owner consumption joins, escaped/rebound views,
native-object/shared/task control values and non-scalar/type switches remain
outside this expansion. Strict freestanding still rejects hosted owners; bounded
slots establish no total heap, stack or execution-time bound.

Fourteen partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**: **4.2% fully closed goals / 100% first-use reach**.
Selected low-level rows remain 6 closed / 20 partial / 11 pending; high-level
rows remain 0 closed / 18 partial / 0 pending. These are explicit-scope counts,
not overall completion, exhaustive C++ coverage or effort estimates.

## Executed results

The focused frontend package passes in **570.462 seconds**, including its
mandatory pre-compilation gate. The feature root takes **487.63 seconds**:
inputs/ordinary frontend build **172.06**, effects **18.64**, three bounded
capacities **20.79**, library **14.37**, borrowed-loop regression **18.20**,
scalar-switch regression **1.80**, switch/Ref rejection groups **0.02/0.07**,
example **3.53**, and compiler memory **238.14 seconds**. Compiler ASan/UBSan
takes **208.88** and full Valgrind **29.03 seconds**. All 18 graphs preserve
baseline raw KIR bytes, diagnostics and ordinary exit status.

All executed generated-code and frontend memory checks pass without reported
memory errors or leaks. Full Valgrind enables all leak kinds as errors with
exit 99. ASan uses `detect_leaks=0`. Seven LSan groups skip after runtime controls
report the ptrace restriction: effects, three bounded capacities, library,
borrowed-loop regression and compiler memory. They provide **no leak-free
evidence**; executed full Valgrind supplies leak evidence for the exercised paths.

The 22 selected pure KIR tests pass in **0.255 seconds**. Related packages pass:
sourcecompiler **0.151**, sourcecli **0.067**, cppbindings **0.291**, hakuryu
**0.021**, kir-source **0.016** and coverage-report **15.894 seconds**. Printf
vet passes for KIR, frontend tests and these packages. These are focused checks,
not a full regression suite or unrestricted-vet claim. Build/test durations
establish no application throughput, WCET or total stack/heap bounds.

The public CLI emits checked KIR with switch statements and executable C++ for
the runnable example. Kenbi checks that C++ before compilation: file-wide
ownership, 28 reported function entries, zero unchecked entries/findings/vouches.
Bounds/initialisation are off for this generated example gate, unlike the
frontend gate below. Clang O2, ASan/UBSan and full Valgrind return exactly
`42\n`. Strict freestanding rejects the hosted example without emitting C++.

## Checker provenance

Kenbi revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. A fresh **21-file**
working source/package snapshot is rebuilt with Nim 2.2.10. Sorted, indented
JSON manifests use no final newline.

- Checker source/package manifest SHA-256:
  `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Rebuilt release checker binary SHA-256:
  `746667d5406a81132b971c0093afcaa8ce2d4a87fa333a266a11a29e38f64e31`.
- Frontend source/header manifest: **288 files**, relative keys, SHA-256
  `a4fab62a4e0da91ec712068060e3f0ec6246c09404412bb39df02b63d0d39858`.

Before frontend compilation, the mandatory gate checks **161 translation units /
541 reported function-name entries**, with file-wide ownership, bounds and
initialisation, zero unchecked entries, zero findings and zero unsafe vouches.
Static-only double-free, unvalidated-index and uninitialized-read controls run
first and are never compiled. Generated owner-bearing application/library/client
code passes ownership gates before compilation. The frontend's modeled counters
remain `memoryFunctions=0, verified=0`; a clean development gate is not a
whole-compiler static safety proof. See [configured boundaries](../koichiro-configured-safety.md).

The direct `kenbi` CLI is used without `knbp`. This feature adds no configured
C++ effects verification, manual-block, WCET or hardware guarantee.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendBorrowSwitch$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(BorrowSwitch.*|BorrowLoops.*|GenericLoop.*|SwitchValidationBoundaries|SwitchOwnershipAndTraversal|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches and logs were removed
after recording the results: **one temporary root plus its marker / 3,303 files /
243,956,013 logical bytes** (about 232.7 MiB). No other temporary
prefixes were removed.
