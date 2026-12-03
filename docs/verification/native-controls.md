# Native C++ control-flow verification

Date: 2026-11-04.

Move-only native owners now compose with while/for/do and integer/string/bool
switches through the common control-value validator. Existing ownership flow,
trusted foreign contracts and native class traits remain enforced. See the
[language contract](../cpp-native-controls.md).

## Behavioral evidence

| Scope | Observations | Native modes |
| --- | --- | --- |
| Native control lifetimes | 1,550 inputs; complete strings containing 17 numeric observations and a NUL suffix; exact per-call construction/release counts and zero surviving resources | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; exact combined resource counts and zero survivors; no native ownership representation in public headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Native traits/signatures | One valid class plus eight incompatible header mutations | Kenbi before Clang syntax-only acceptance/rejection; invalid classes are not executed |
| Public CLI example | Inline scalar C++ class, checked KIR/C++ output and exact `42\n` result | Kenbi before Clang O2, ASan/UBSan and full Valgrind |

The shared finite corpus combines 13 boundary/interior values, the inclusive
-512..512 sweep and 512 seeded signed bit patterns. Arithmetic applied to the
native counter is reduced with remainder 1000; no signed native overflow is
used as a test mechanism. Comparisons use complete strings and numeric values,
without checksums or tolerances. These are finite cases, not unrestricted
C++ program compatibility or integer-domain coverage.

The handwritten Go oracle uses ordinary mutable counter values and explicit
logical resource creation/destruction, independently of Go GC timing. Moving a
resource transfers it rather than counting another construction. Counts are
observed at the same lexical boundaries as the source, and every evaluation
ends with construction count equal to release count and zero live resources.
No reference implementation of KIR validation or C++ emission is used.

The C++ fixture owns vector storage, deletes copying, transfers its active
resource on move and reports construction/release/live counts. Tests cover
readonly/mutable method borrows, repeated owner transfer/restoration, update
ordering across continue, case cleanup before fallthrough, dynamic labels
observing the incoming owner, selected-owner returns and unselected-parameter
cleanup, consuming early returns/breaks, do-first execution, callback-local
native owners and lifetime traces from borrowed guards. The public example uses
a second class with inline scalar storage and no payload allocation.

Native lifetime counters distinguish resources from moved-from C++ wrapper
objects. They are deterministic fixture observations, not a claim that arbitrary
foreign classes expose counts or have the same allocation behavior.

## Static and compiler-memory checks

The source batch checks **54 rejected flows**: 16 new native-control cases,
11 existing native-owner rejections, three public native-owner ABI rejections,
13 loop-join rejections and 11 switch-join rejections. All produce no partial
C++ output. They preserve restoration at backedges, actual moved-state joins,
nonconsuming subjects/labels/guards, constness, stable mutable receivers,
caller consumption, lexical scope, aggregate/capture restrictions and exceptional
outer-owner boundaries.

The **nine header signature cases** separately cover one valid class and eight
rejections: copy construction, throwing move/assignment/destruction/construction,
wrong method constness, throwing method and wrong argument width. Each mutated
header passes its checker gate before Clang syntax checking; rejected native
classes are not executed.

Compiler-memory fixtures comprise **17 graphs**: one accepted two-module graph,
three frontend rejections and 13 raw frontend successes rejected by checked KIR.
The binding prelude is regenerated within the compiler-memory subtest lifetime.
The memory harness forwards the same explicit `--cpp-prelude` arguments to its
baseline, ASan/UBSan and Valgrind executions. Existing callers without extra
arguments retain their original invocation. Output bytes, normal diagnostics
and ordinary exit status must match the baseline for each graph.

KIR transport/emission tests check native descriptors inside loops/switches,
canonical encode/decode and emitted inline ownership. They preserve independent
generic copyability proofs and reject missing hosted metadata, malformed
native descriptors, task/aggregate control values, moved reads, unrestored
backedges, consuming dispatch and const mutation. Existing native binding,
shared/loop/switch/reference and scalar boundaries also run.

## Checker gates and scope

Kenbi runs before C++ compilation. Static positive controls must detect
`DOUBLE_FREE`, `UNVALIDATED_INDEX` and `USE_OF_UNINITIALIZED`; they are not
executed. The frontend gate checks **161 translation units / 541 reported
function-name entries** with ownership, bounds and initialisation all
`mode=file`, no unchecked entries/findings and no unsafe vouches. Its
`memoryFunctions=0`, `verified=0` are separate model counters, not claims of
verified allocation models or disabled file-wide axes.

The generated workloads and separate library/client have their own mandatory
checker gates with the same native include flags used for compilation. Native
bindings remain **explicitly trusted**, nonthrowing/nonescaping contracts;
trait/signature checks and runtime evidence do not establish generally verified
foreign contracts. No checker finding is suppressed or counted as success.

The CLI example encloses generated code with file-wide ownership markers.
Kenbi reports **32 function-name entries**, ownership `mode=file`, no unchecked
entries/findings/vouches. Bounds/initialisation are off for that generated-
example gate and enabled for the frontend gate. The native import/freestanding
CLI option combination is rejected before output. The example's inline class
still uses the existing hosted native-owner profile; it does not establish a
freestanding import profile.

## Recorded results

The final targeted source/native batch **passes in 459.608 seconds**, including
the mandatory pre-compilation Kenbi gate. All behavioral, library, rejection and
signature groups pass. ASan/UBSan and full Valgrind pass for generated workloads
and all **17 frontend-memory graphs**. **Three LSan groups skip** because their
runtime prerequisite reports the ptrace restriction; they supply no leak-free
evidence. ASan uses `detect_leaks=0`, with standalone LSan checked independently.
Full Valgrind treats every leak kind as an error. The public CLI example
separately passes its checker and native memory modes.

The focused KIR run passes in **0.492 seconds**. Related packages pass:
sourcecompiler **0.049**, sourcecli **0.016**, cppbindings **0.084**, hakuryu
**0.004**, kir-source **0.006**, final coverage-report **9.540 seconds**.
Printf vet passes for these packages, KIR and frontend tests. These are focused
checks, not a full regression suite, throughput benchmark or WCET proof.
No intentional native crash or unhandled allocation-failure crash is exercised.

## Provenance and limits

The checker is rebuilt from a 21-file working-source snapshot matching revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. Manifest hashes use SHA-256 of
sorted, indented JSON without a final newline:

- Checker manifest: `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Checker binary: `9ecbd68a01f190691ae635d62af9bbeb964413ed6ad03f0fdad2a1159dc0e242`.
- Frontend manifest, 288 C++ sources/headers: `a4fab62a4e0da91ec712068060e3f0ec6246c09404412bb39df02b63d0d39858`.

Fourteen partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**, or 4.2% fully closed goals and 100% first-use reach.
The separate surface catalog remains low-level **6 supported / 20 partial /
11 unspecified**, high-level **0 supported / 18 partial**. No denominator or
fully closed-goal credit was added. These are checklist counts, not total
language completion or all-C++ syntax coverage.

Stateful sibling argument trees containing owners remain unsupported. Positive
fixtures store constructed owners and scalar observations in named locals,
preserving evaluation order without weakening that guard. Native values stay
private; aggregate/container/capture/generic/public native storage, arbitrary
native reference/results, inheritance/upcasts, copyable/nonmovable classes,
task controls and freestanding native allocation remain outside this extension.
Existing generic copyability and exceptional ownership limits are unchanged.
No manual release, reference count, runtime join table or memory flag is added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendNativeControls$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(NativeControl.*|NativeObject.*|SharedControls.*|SharedBoxes(ValidationAndEmission|Rejections)|LoopJoins.*|SwitchJoins.*|BorrowLoops.*|BorrowSwitch.*|TerminalSwitch.*|GenericLoop.*|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches, preflight artifacts
and logs were removed after recording these results: **one temporary root plus
its marker / 3,382 files / 366,187,136 logical bytes** (about 349.2 MiB).
No other temporary prefixes were removed.
