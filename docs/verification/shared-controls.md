# Shared and weak control-flow verification

Date: 2026-11-04.

SharedBox/WeakBox copies, replacement and checked observations now compose with
while/for/do loops and integer/string/boolean switches. The payloads remain
immutable scalars. See the [language contract](../cpp-shared-controls.md).

## Behavioral and allocation evidence

| Scope | Observations | Native modes |
| --- | --- | --- |
| Shared control lifetimes | 1,550 inputs; complete strings with 26 numeric observations and a NUL-containing suffix; nine payload families with six values/flags each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; public headers contain no shared/weak representation | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Source copy allocation counts | 128 cycles per mode, each containing 64 source-loop alias/weak-copy/read iterations, returned aliases and final-weak cleanup | Clang O0/O2 with UBSan, GCC with UBSan |
| Public CLI | Checked KIR and executable C++ output; exact `42\n` result | Clang O2, ASan/UBSan, full Valgrind |

The finite input corpus combines 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Main arithmetic uses
remainder 1000; typed paths retain full-width inputs, complements and fixed-width
wrapping. Payloads are boolean and signed/unsigned 8/16/32/64-bit integers.
Comparisons use complete bytes and values, without checksums or tolerances.
These are finite cases rather than exhaustive integer-domain coverage.

The handwritten Go oracle uses ordinary objects with explicit logical strong
counts, independently of Go GC timing. Copying a strong handle increments that
count, automatic scope exits are modeled as decrements, and weak handles retain
object identity without incrementing it. Every allocation has zero logical
strong owners when evaluation finishes. This is test reference code, not a
manual-management API in the language or a second implementation of KIR.

The corpus covers aliases retained across iterations, last-strong expiration,
weak identity after expiration, checked snapshots surviving later replacement,
case-local cleanup before fallthrough, dynamic pre-dispatch labels, for-update
ordering across switch continue, do-first execution, guards observing expiration,
early break/continue/return, returned expired observers, returned strong aliases,
rebound value parameters preserving caller isolation, string/bool dispatch and
local handles inside callbacks without shared captures. All nine payload
families preserve presence separately from payload truthiness and value zero.

The allocation test creates one immutable shared scalar per cycle. Sixty-four
source-loop alias/observer/read iterations and returned strong copies add no
allocation on the executed toolchain. Clearing the last strong handle expires
the observer but retains its control block. Clearing the last weak handle
releases exactly the original allocation. This is an executed allocation-count
observation, not a layout/allocation ABI promise for every standard library.
Allocator interposition is kept separate from ASan/Memcheck workloads; ordinary
allocation/expiration/cleanup receives those checks in the behavioral programs.

## Static and compiler-memory checks

New rejection fixtures comprise **16 flows**: 14 frontend failures and two raw
frontend successes rejected by checked KIR. They preserve scalar-only payloads,
variable bases for weakBox, matching handle operations, constness, aggregate/
container/capture/generic/function-value restrictions, cross-case lexical scope,
immutable payload APIs, Box/Ref type boundaries, move-only loop restoration and
exceptional outer-handle rebinding restrictions.

The batch also runs **20 existing shared source rejections**, **three public
handle ABI rejections**, **one freestanding-profile rejection**, **13 loop-join
rejections** and **11 switch-join rejections**: **64 rejected cases** in total,
without partial C++ output. Invalid source graphs are never compiled into native
programs. Shared parameters still reject consume and mutable-borrow modes in
KIR, and retained Go emission remains rejected.

Compiler-memory fixtures comprise **17 graphs**: one accepted two-module graph,
14 frontend rejections and two raw frontend successes that subsequently fail
checked KIR. Inputs are recreated within the compiler-memory subtest lifetime.
Instrumented frontend executions must preserve baseline raw KIR bytes or normal
rejection diagnostics/exit status for every graph.

KIR transport/emission tests exercise **nine payload families**, returned strong
and weak copies, nullable reassignment, weak reads, switch continue to a loop,
canonical encode/decode and readonly parameter borrowing. They preserve the
independent generic copyability proof and reject malformed/nested/aggregate
shared types, missing hosted metadata, public handle ABI, mutable-borrow/consume
parameters, native-object and task control values. Existing loop/switch owner
joins, generic/reference/void and scalar safety boundaries also run.

## Checker gates and recorded results

Kenbi runs before C++ compilation. Static positive controls must detect
`DOUBLE_FREE`, `UNVALIDATED_INDEX` and `USE_OF_UNINITIALIZED`; they are not
executed. The frontend gate checks **161 translation units / 541 reported
function-name entries**, with ownership, bounds and initialisation all
`mode=file`, no unchecked entries/findings and no unsafe vouches. Its
`memoryFunctions=0`, `verified=0` are separate model counters, not claims of
verified allocation models or disabled file-wide axes.

Generated workloads, allocation counters and separate library/client
translation units have their own mandatory gates. The public CLI example has
file-wide ownership for **33 function-name entries**, no unchecked entries,
findings or vouches. Bounds/initialisation are off for that generated-example
gate and enabled for the frontend gate. The CLI example returns 42 under O2,
ASan/UBSan and full Valgrind; strict freestanding rejects its shared heap before
emitting C++.

The final targeted source/native batch **passes in 624.348 seconds**, including
the mandatory pre-compilation checker gate. All behavioral, allocation and
rejection groups pass. ASan/UBSan and full Valgrind pass for generated workloads
and all **17 frontend-memory graphs**. **Three LSan groups skip** because the
runtime prerequisite reports the ptrace restriction; they supply no leak-free
evidence. ASan uses `detect_leaks=0`, with standalone LSan checked independently.
Full Valgrind treats every leak kind as an error. The public CLI example
separately passes its checker and native memory modes.

The focused KIR run passes in **0.430 seconds**. Related packages pass:
sourcecompiler **0.171**, sourcecli **0.037**, cppbindings **0.308**, hakuryu
**0.027**, kir-source **0.013**, final coverage-report **27.684 seconds**.
Printf vet passes for these packages, KIR and frontend tests. These are focused
checks, not a full regression suite, throughput benchmark or timing bound.
No intentional native crash or unhandled allocation-failure crash is exercised.

## Provenance and scope

The checker is rebuilt from a 21-file working-source snapshot matching revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Manifest hashes use SHA-256 of
sorted, indented JSON without a final newline:

- Checker manifest: `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Checker binary: `00943cd58a894827fdfa327ea89723c9942c017f593405b5f83566bae5020008`.
- Frontend manifest, 288 C++ sources/headers: `a4fab62a4e0da91ec712068060e3f0ec6246c09404412bb39df02b63d0d39858`.

Fourteen partial scopes expand. Bounded shared allocation receives no new credit.
The fixed 48-goal catalog remains **2 supported / 46 partial / 0 pending**:
4.2% fully closed goals and 100% first-use reach. The separate surface catalog
remains low-level **6 supported / 20 partial / 11 unspecified**, high-level
**0 supported / 18 partial**. No denominator or fully closed-goal credit was
added. These are checklist counts, not whole-language completion or arbitrary
C++ compatibility rates.

This expansion composes existing shared operations and control scopes through
the common structural value validator. It does not add source grammar, opcodes,
runtime join tables or manual release. Shared reference-count costs remain
explicit to SharedBox/WeakBox; ordinary Box code gains none of those operations.
General graph/mutable payloads, aggregate/container/capture/generic/public handle
storage, native shared ABI and bounded/freestanding shared allocation remain
unsupported. Scalar payloads still prevent strong cycles structurally.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendSharedControls$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(SharedControls.*|SharedBoxes(ValidationAndEmission|Rejections)|LoopJoins.*|LoopBodyStart.*|SwitchJoins.*|TerminalSwitch.*|BorrowSwitch.*|BorrowLoops.*|GenericLoop.*|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState|VoidOwnershipFlow)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches and logs were removed
after recording these results: **one temporary root plus its marker / 3,337
files / 280,520,985 logical bytes** (about 267.5 MiB).
No other temporary prefixes were removed.
