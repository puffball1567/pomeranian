# Restoring loop ownership verification

Date: 2026-11-04.

Loop bodies can consume and restore scalar Box, flat owning-record and bounded
owners. Every normal/continue backedge preserves initially available owners;
breaks join their actual state with the incoming condition-false exit. Returns
do not reach the continuation. See the [language contract](../cpp-loop-joins.md).

## Behavioral corpus

| Scope | Compared observations | Native modes |
| --- | --- | --- |
| Restoring loop transfers | 1,550 inputs; complete strings with 17 numeric observations, saved/rebuilt long and NUL-containing labels; nine payload families with four observations each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded loop reassignment | 1,550 inputs at capacity 0/1/2; eight values/flags and zero occupied slots after return | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; private ownership types absent from public headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Public CLI | Checked KIR and executable C++ output; exact `42\n` result | Clang O2, ASan/UBSan, full Valgrind |

The shared finite corpus combines 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Main arithmetic uses
remainder 1000; typed paths retain full-width inputs, complements and fixed-width
wrapping. Payloads are boolean and signed/unsigned 8/16/32/64-bit integers.
Comparisons use complete bytes and numeric values, without checksums or
tolerances. This is finite evidence, not exhaustive integer-domain coverage.

The handwritten Go oracle uses ordinary structs, loops, switches and slices/maps.
It independently covers while/for/do-first execution, restoration before
continue, for-update ordering across a switch continue, conditional break,
consuming early returns, whole-owner returns from a possibly skipped loop,
consuming break with a scalar snapshot, nested loop continue targets,
body-local references, callbacks, repeated payload-family transfers and saved
metadata. It does not implement the KIR analyzer or emitter.

Bounded tests model logical occupancy independently of C++ destructors. A body
retains the old owner while allocating its replacement. Capacity zero always
returns absence; capacity one alternates absent/live/absent replacements across
three iterations, because each body exit releases its old slot. Capacity two
retains every replacement. Continue paths must release body-local owners before
the next iteration. Later allocations verify reuse, and every call ends with
zero occupied slots. Go GC timing is not used as an oracle for release timing.

## Static and compiler-memory checks

The source batch rejects **91 flows** without partial C++ output: 13 new loop
cases, 17 terminal-switch regressions, 14 borrowed-loop regressions, 30 reference
rejections and 17 borrowed-switch regressions. Cases cover missing restoration
at normal/conditional/continue backedges, switch-to-loop continue, inner-loop
jump isolation, consuming breaks followed by invalid reads, prior moves hidden
by a possibly skipped loop, consuming while guards, live references, partial
field moves, exceptional ownership boundaries, caller consumption, aliases,
invalid reference payloads, escaping/captured views and lexical scope.
Previously rejected safe return/break/restore cases were replaced by genuine
unsafe later uses or unrestored backedges in rejection fixtures. Merely moving
inside a loop is no longer itself a rejection criterion.

Compiler-memory fixtures comprise **14 graphs**: one accepted two-module graph
and 13 raw frontend successes that subsequently fail checked KIR. They are
recreated within the compiler-memory subtest lifetime. ASan/UBSan and full
Valgrind preserve baseline raw KIR bytes and ordinary exit status for every
graph. Rejected KIR programs are never compiled into native workloads.

KIR transport tests cover **18 combinations**: nine payload families with Box
or owning-record transfers. They verify caller consumption, canonical
encode/decode and C++ emission. Exit-state tests distinguish restored/missing
normal and conditional continue backedges, break/return paths, nested
switch/loop targets, prior moves and zero-iteration exits. Existing loop-marker,
generic, reference, switch, while and void-consumption boundaries also run.

## Checker gates and recorded results

Kenbi runs before C++ compilation. Static positive controls must detect
`DOUBLE_FREE`, `UNVALIDATED_INDEX` and `USE_OF_UNINITIALIZED`; they are not
executed. The frontend gate checks **161 translation units / 541 reported
function-name entries** with ownership, bounds and initialisation all
`mode=file`, no unchecked entries/findings and no unsafe vouches. Its
`memoryFunctions=0`, `verified=0` are separate model counters, not claims of
verified allocation models or disabled file-wide axes.

Generated workloads and separate library/client translation units have their
own mandatory checker gates. The public CLI example reports file-wide ownership
for **28 function-name entries**, with no unchecked entries/findings/vouches.
Bounds/initialisation are off for that generated-example gate and enabled for
the frontend gate. Strict freestanding rejects the hosted example without
emitting C++. No checker failure is bypassed or counted as a successful check.

The targeted source/native batch **passes in 609.070 seconds**. All behavioral
and rejection groups pass. ASan/UBSan and full Valgrind pass for generated
workloads and all **14 frontend-memory graphs**. **Six LSan groups skip** because
their runtime prerequisite reports the ptrace restriction; they supply no
leak-free evidence. ASan uses `detect_leaks=0`, while standalone LSan availability
is checked independently. Full Valgrind treats every leak kind as an error.
The CLI example separately passes its checker and native memory modes.

The final focused KIR run passes in **0.450 seconds**. Related packages pass:
sourcecompiler **0.155**, sourcecli **0.038**, cppbindings **0.224**, hakuryu
**0.014**, kir-source **0.017**, and the final coverage-report run **14.156
seconds**. Printf vet passes for these packages, KIR and frontend tests. These
are targeted checks, not a full regression suite, throughput benchmark or WCET
proof. No intentional native crash or allocator-failure crash is exercised.

## Provenance and scope

The checker is rebuilt from a 21-file working-source snapshot matching revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`; the working sources still match at
verification. Manifest hashes use SHA-256 of sorted, indented JSON without a
final newline:

- Checker manifest: `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Checker binary: `266f3b88f61b1ec8c1f51d692792d001e6420d5afa6032bf115ca323ebf05d50`.
- Frontend manifest, 288 C++ sources/headers: `a4fab62a4e0da91ec712068060e3f0ec6246c09404412bb39df02b63d0d39858`.

Fourteen partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**: 4.2% fully closed goals and 100% first-use reach. The
separate surface catalog remains low-level **6 supported / 20 partial /
11 unspecified**, high-level **0 supported / 18 partial**. No denominator change
or fully closed-goal credit was added. These are checklist counts rather than
whole-language completion or arbitrary C++ compatibility rates.

The head invariant preserves initial availability instead of implementing a
general availability-weakening fixpoint. KIR while conditions remain
unconsuming; lowered for guard/update instructions use ordinary structured flow.
The analyzer does not prove iteration counts, initially true conditions or
first-iteration availability refinements. Native/shared/task loop values,
escaping/rebound references and exceptional outer-owner joins remain outside
this extension. Source for/do runtime ordering is preserved despite those
static limits. No runtime join table, borrow flag, reference count or manual
release was added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendLoopJoins$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(LoopJoins.*|LoopBodyStart.*|SwitchJoins.*|TerminalSwitch.*|BorrowSwitch.*|BorrowLoops.*|GenericLoop.*|SwitchValidationBoundaries|SwitchOwnershipAndTraversal|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState|VoidOwnershipFlow)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches, probe and logs were
removed after recording these results: **one temporary root plus its marker /
3,342 files / 277,004,614 logical bytes** (about 264.2 MiB).
No other temporary prefixes were removed.
