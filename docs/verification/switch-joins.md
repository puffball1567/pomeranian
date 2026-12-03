# Switch ownership join verification

Date: 2026-11-04.

Switch bodies can consume and reinitialize scalar Box, flat owning-record and
bounded owners. Normal/break exit states join at the continuation; fallthrough
joins incoming direct dispatch with the preceding body's state. Subjects and
labels preserve ownership. See the [language contract](../cpp-switch-joins.md).

## Behavioral corpus

| Scope | Compared observations | Native modes |
| --- | --- | --- |
| Continuing ownership joins | 1,550 inputs; complete strings containing 17 numeric observations, saved/rebuilt long and NUL-containing labels; nine payload families with four numeric observations each | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Bounded reassignment | 1,550 inputs at capacity 0/1/2; six values/flags and zero occupied slots after return | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separate library/client | 1,550 complete C++ string and scalar C ABI results; private ownership types absent from public headers | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Public CLI | KIR and executable C++ output; exact `42\n` result | Clang O2, ASan/UBSan, full Valgrind |

The shared finite input corpus combines 13 boundary/interior values, the
inclusive -512..512 sweep and 512 seeded signed bit patterns. Main arithmetic
uses remainder 1000; typed paths retain full-width inputs, complements and
fixed-width wrapping. Payloads are boolean and signed/unsigned 8/16/32/64-bit
integers. Comparisons use complete output bytes and values, without checksums
or tolerances. This is finite evidence, not exhaustive integer-domain coverage.

The handwritten Go oracle uses ordinary structs, switches, conditional branches
and slices/maps. It independently covers consume/reinitialize paths, a
conditional break after reinitialization, a conditional return, fallthrough with
a dynamic label reading the pre-dispatch owner, prior moves followed by complete
reinitialization, nested switch/loop breaks, absent default paths,
iteration-local transfers, scoped references, callbacks and saved metadata.
It does not implement the KIR analyzer or emitter.

Bounded reassignment allocates its RHS before releasing the old destination.
Moving the original slot into a case-local owner also keeps it occupied until
case exit. At capacity one the replacement is absent, but the original slot
then releases and the subsequent allocation succeeds. Capacity two supports
the replacement and subsequent allocation together. Each function call ends
with zero occupied slots; a final checked allocation verifies reuse. The Go
oracle models logical slot occupancy rather than Go GC timing.

## Rejections and compiler memory

The batch checks **45 rejected flows**: 11 new switch-join cases, 17 terminal
switch regressions and 17 borrowed-switch regressions. Six reject in the
frontend and 39 in checked KIR, with no partial C++ output. They cover possible
use after consume at normal/explicit/conditional exits, unsafe fallthrough,
missing/incomplete reinitialization, nested-switch state, subject/label
consumption, live references, partial field moves, aliases, caller consumption,
loop-entry owners, try/catch boundaries, temporary references, cross-case scope
escape and reference capture. Rejected flows are never compiled into native
workloads. Previously rejected continuing transfers now use a genuine later
use or invalid exit in rejection fixtures; valid programs are no longer rejected
merely for transferring inside a case.

Compiler-memory fixtures comprise **12 graphs**: one accepted two-module graph
and 11 raw frontend successes that must subsequently fail checked KIR. They are
recreated inside the compiler-memory subtest lifetime. The instrumented frontend
must preserve baseline raw KIR bytes and ordinary exit status for each graph.

KIR tests exercise canonical encode/decode and C++ emission for **18 combinations**
(nine payload families with Box or owning record), explicit/conditional/nested
break capture, terminal-path exclusion, loop/switch break isolation,
fallthrough entry, pre-dispatch label availability, exhaustive reinitialization
of a previously moved owner and a no-match path that retains the moved state.
Reference/loop/generic/switch boundary tests also run.

## Checker gates and limits

Kenbi runs before any C++ compilation. Its static positive controls must detect
`DOUBLE_FREE`, `UNVALIDATED_INDEX` and `USE_OF_UNINITIALIZED`; they are not executed.
The frontend gate checks **161 translation units / 541 reported function-name
entries**, with ownership, bounds and initialisation all `mode=file` and no
unchecked entries, findings or unsafe vouches. Its model counters report
`memoryFunctions=0`, `verified=0`; these are separate from the file-wide axis
scope and are not described as verified allocation-model counts.

Generated workloads and separate library/client translation units have their
own mandatory Kenbi gates. The public CLI example reports file-wide ownership
for **28 function-name entries**, with no unchecked entries/findings/vouches.
Bounds/initialisation are off for that generated-example gate; they are enabled
in the frontend gate. Strict freestanding rejects the hosted example before
emitting C++.

One valid alternative-consuming-return Box pattern receives a reproducible
Kenbi `DOUBLE_MOVE` false positive with ownership checking enabled. Its
[minimal report](kenbi-switch-box-move.md) records source, flags and checked scope.
The blocked workload was not compiled or executed. The native corpus uses a
nonconsuming read on that default returning branch; the exact alternative-move
combination remains covered by KIR validation only. Native evidence for that
combination is pending a checker correction. No checker finding is suppressed
or counted as a successful memory check.

## Recorded results and provenance

The final targeted source/native batch **passes in 488.884 seconds**, including
the pre-compilation Kenbi gate. ASan/UBSan and full Valgrind pass for the
generated workloads and all **12 frontend-memory graphs**. All 45 rejection
flows pass. **Six LSan groups skip** because their runtime prerequisite reports
the ptrace restriction; they supply no leak-free evidence. The public CLI
example separately passes Kenbi before O2, ASan/UBSan and full Valgrind checks.

Clang 14.0.0, GCC 11.4.0 and Valgrind 3.18.1 run on the Linux host. ASan uses
`detect_leaks=0`; standalone LSan availability is checked independently.
Full Valgrind treats every leak kind as an error. An LSan ptrace failure is a
skip and supplies no leak-free evidence.

The checker is rebuilt from a 21-file working-source snapshot matching revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63` and the current source tree. Manifest
hashes use SHA-256 of sorted, indented JSON without a final newline:

- Checker manifest: `c54c1b1a149c105d60d8828bfb67559e526dd22209922dba021ca5f88af9598f`.
- Checker binary: `8f30447f07f9f42b16c5ac5bfd8ec279f0afdcd2dd2ddd1acbaaa4d203522b21`.
- Frontend manifest, 288 C++ sources/headers: `a4fab62a4e0da91ec712068060e3f0ec6246c09404412bb39df02b63d0d39858`.

The focused KIR run passes in **0.325 seconds**. Related packages pass:
sourcecompiler **0.108**, sourcecli **0.045**, cppbindings **0.206**, hakuryu
**0.019**, kir-source **0.008**, and the final coverage-report run **10.044
seconds**. Printf vet passes for these packages, KIR and frontend tests. These
are targeted checks, not a full regression suite or application throughput/WCET
measurement.

The native corpus retains the checker gate and explicitly records the excluded
alternative-move pattern above. No failed gate is counted as a passing workload.

Fourteen partial scopes expand. The fixed 48-goal catalog remains **2 supported /
46 partial / 0 pending**: 4.2% fully closed goals, 100% first-use reach, with no
new denominator or fully closed-goal credit. The separate surface catalog
remains low-level **6 supported / 20 partial / 11 unspecified** and high-level
**0 supported / 18 partial**. These are checklist counts, not whole-language
completion or arbitrary C++ compatibility rates. General loop/exception owner
joins, native/shared/task control values and escaping/rebound references remain
outside this expansion. No runtime join table, reference count, borrow flag or
manual release was added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendSwitchJoins$' -count=1 -timeout=45m -v
go test -buildvcs=false ./kir -run '^Test(SwitchJoins.*|TerminalSwitch.*|BorrowSwitch.*|BorrowLoops.*|GenericLoop.*|SwitchValidationBoundaries|SwitchOwnershipAndTraversal|ScalarReference(Validation|RejectsLifetimeViolations)|ReferenceSelection.*|WhileValidationBoundaries|WhilePreservesOuterOwnershipState)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches, reproduction files
and logs were removed after recording these results: **one temporary root plus
its marker / 3,368 files / 364,297,363 logical bytes**
(about 347.4 MiB). No other temporary prefixes were removed.
