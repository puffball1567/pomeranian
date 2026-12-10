# Returning switch ownership verification

Date: 2026-11-04.

A non-fallthrough case whose every path returns from the function may now
consume or return pre-existing scalar Box, flat owning-record and bounded
owners. Subjects, labels and continuing cases retain their stable-owner
requirements. See the [language contract](../cpp-terminal-switch.md).

## Behavioral corpus

| Scope | Compared observations | Native modes |
| --- | --- | --- |
| Terminal ownership transfers | 1,550 inputs; complete strings with 27 numeric values, saved/returned long/NUL labels, nested text and array contents; nine payload families with six values each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded returned owners | 1,550 inputs at capacity 0/1/2; six values/flags and zero occupied slots after return | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; private ownership types absent from public headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Borrowed-switch regression | 1,550 inputs; complete strings, label traces, local/outer/selected/null views and nine payload families | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Runnable example and public CLI | 42 after selecting one existing Box and automatically releasing the other parameter | Clang O2, ASan/UBSan, full Valgrind |

The finite corpus combines 13 boundary/interior values, the inclusive -512..512
sweep and 512 seeded signed bit patterns. Main arithmetic uses remainder 1000;
typed paths retain full-width values and fixed-width wrapping. Payloads are
boolean and signed/unsigned 8/16/32/64-bit integers. Typed candidates differ by
bitwise complement or boolean inversion and carry distinct record tags.
Comparisons use complete bytes and numeric values, not checksums or tolerances.
These are finite cases, not exhaustive integer-domain coverage.

The handwritten Go reference uses ordinary structs, switches and conditional
selection. It independently covers integer/string/bool cases, metadata updates
before transfer, nested returning switches, mixed returning/continuing cases,
no-default continuation, forwarding, bounded-depth recursion, returning an
iteration-local record, bare returns from a consuming void function, and
callback-local transfers. Saved metadata/value snapshots remain readable after
the originals transfer. The reference does not implement the analyzer/emitter.

Bounded tests transfer the selected descriptor into the result while the other
owned parameter releases at call completion. A later statement attempts another
allocation while the selected result is still live. At capacity one, selecting
the absent second candidate releases the present first candidate and permits
reuse; selecting the present first candidate retains capacity. At capacity two,
one selected slot and one reused slot coexist. Scope exit and a final checked
allocation verify reuse again; zero occupied slots is checked after every call.
The handwritten reference models logical availability rather than Go GC timing.

## Static and compiler-memory checks

Seventeen new source flows reject without partial C++ output: three in the
frontend and fourteen in checked KIR. They cover continuing/fallthrough/mixed
case consumption, consuming subjects/labels, live observed owners, partial moves,
same-root consuming aliases, callee/caller use after move, loop-entry owners,
try/catch exceptional joins, temporary reference bases, cross-case scope escape
and Ref capture. Existing borrowed-switch and scalar-reference rejection groups
also run. Rejected source flows are never compiled into native workloads.

Compiler-memory fixtures comprise **18 graphs**: one accepted three-module
graph, three frontend rejections and fourteen raw frontend successes that must
fail subsequent checked KIR. Inputs are recreated within the compiler-memory
subtest lifetime. The instrumented C++ frontend must preserve baseline raw KIR
bytes, diagnostics and ordinary exit status for every graph.

KIR transport/emission tests cover **18 combinations**: nine payload families
with scalar Box or whole-record selection. They verify canonical encode/decode,
both consume modes and emitted value moves. Structured exit tests distinguish
complete nested returns from break/continue/throw/trap/fallthrough and potentially
zero-iteration loops. Other checks preserve continuing-path availability,
explicit borrowed-parameter restrictions, live-view freezing and caller moved
states. The broader 26-test selection includes existing borrowed switches/loops,
generic constraints, scalar/selected references, switch and while boundaries.

## Implementation, progress and limits

[Switch admission](../../kir/borrow_switch.go) checks subject and label consumption
separately, then grants each body a return-only exemption using the existing
structured exit mask. Fallthrough and explicit traps exclude that exemption.
Ownership flow continues validating every body and ignores returning-case moved
states at the continuation. Continuing bodies remain unconsuming, so their outer
availability stays equal to the baseline. Inferred consume modes still apply to
callers, including recursive and forwarded calls.

Existing C++ calls/returns move whole values and RAII releases remaining owners.
There is no new source grammar, KIR opcode, runtime borrow flag, reference count
or manual release. General consuming continuation/fallthrough joins, native-
object/shared/task control values, partial moves and escaping/rebound views
remain outside scope. Loop and try/catch invariants and strict freestanding
policies remain intact. No native loop/allocation failure is intentionally
triggered by these workloads.

Fourteen partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**: **4.2% fully closed goals / 100% first-use reach**.
Selected low-level rows remain 6 closed / 20 partial / 11 pending; high-level
rows remain 0 closed / 18 partial / 0 pending. These explicit-scope counts are
not overall completion, exhaustive C++ coverage or effort estimates.

## Checker provenance

Kenbi revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. A fresh **21-file**
working source/package snapshot is rebuilt with Nim 2.2.10. Sorted, indented
JSON manifests use no final newline.

- Checker source/package manifest SHA-256:
  `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Rebuilt release checker binary SHA-256:
  `5919144d3c26190dec4ef84425f11ca6ef82f777ae406baf7a06a17017fde146`.
- Frontend source/header manifest: **288 files**, relative keys, SHA-256
  `a4fab62a4e0da91ec712068060e3f0ec6246c09404412bb39df02b63d0d39858`.

Before frontend compilation, the mandatory gate checks **161 translation units /
541 reported function-name entries**, with file-wide ownership, bounds and
initialisation, zero unchecked entries, zero findings and zero unsafe vouches.
Static-only double-free, unvalidated-index and uninitialized-read controls run
first and are never compiled. Generated owner-bearing application/library/client
code passes ownership gates before compilation. The frontend's modeled counters
remain `memoryFunctions=0, verified=0`; this is a development gate, not a
whole-compiler static safety proof. See [configured boundaries](../koichiro-configured-safety.md).

The direct `kenbi` CLI is used without `knbp`. This feature adds no configured
C++ effects verification, manual-block, WCET or hardware guarantee.

## Executed results

The corrected focused frontend package passes in **527.127 seconds**, including
its mandatory pre-compilation gate. The feature root takes **450.41 seconds**:
inputs/ordinary frontend build **149.64**, effects **20.20**, three bounded
capacities **18.50**, library **15.17**, borrowed-switch regression **16.74**,
borrowed-switch/Ref rejection groups **0.07/0.07**, example **3.25**, and compiler
memory **226.78 seconds**. Compiler ASan/UBSan takes **198.07** and full Valgrind
**28.50 seconds**. All 18 graphs preserve baseline raw KIR bytes, diagnostics
and ordinary exit status.

All executed generated-code and C++ frontend memory checks pass without reported
memory errors or leaks. Full Valgrind treats every leak kind as an error with
exit 99. ASan uses `detect_leaks=0`. Seven LSan groups skip after runtime controls
report the ptrace restriction: effects, three bounded capacities, library,
borrowed-switch regression and compiler memory. They provide **no leak-free
evidence**; executed full Valgrind supplies leak evidence for exercised paths.

The 26-test pure KIR selection passes in **0.309 seconds**. A subsequent
terminal-specific run, including explicit borrowed-parameter rejection, passes
in **0.047 seconds**. Related packages pass: sourcecompiler **0.124**, sourcecli
**0.038**, cppbindings **0.231**, hakuryu **0.015**, kir-source **0.015**, and
coverage-report **15.379 seconds**. Printf vet passes for KIR, frontend tests and
these packages. These are focused checks, not a full regression suite or
unrestricted-vet claim. Build/test durations establish no application throughput,
WCET or total stack/heap bounds.

The public CLI emits checked KIR and executable C++ for the returning-Box example.
Kenbi checks that C++ before compilation: file-wide ownership with **29 function
entries**, zero unchecked entries/findings/vouches. Bounds/initialisation are
off for this generated example gate, unlike the frontend gate above. Clang O2,
ASan/UBSan and full Valgrind return exactly `42\n`. Strict freestanding rejects
the hosted example without emitting C++.

An initial batch rejected unsupported direct indexing of a dynamic Array in
the behavioral fixture. The source was corrected to the checked `arrayRead`
API; that initial batch is not counted as a passing batch. The complete corrected
run includes all native and compiler-memory groups. No goal denominator or fully
closed-goal credit was added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendTerminalSwitch$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(TerminalSwitch.*|BorrowSwitch.*|BorrowLoops.*|GenericLoop.*|SwitchValidationBoundaries|SwitchOwnershipAndTraversal|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches and logs were removed
after recording the results: **one temporary root plus its marker / 3,320 files /
285,406,896 logical bytes** (about 272.2 MiB). No other temporary
prefixes were removed.
