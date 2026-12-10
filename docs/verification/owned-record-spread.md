# Whole owning record spread verification

Date: 2026-11-03.

This batch connects structural record spread to supported flat owning records.
It transfers whole sources, moves last-supplied fields into the final aggregate
and automatically releases overwritten owners. It adds no source syntax,
manual release operation or KIR opcode. See the
[language contract](../cpp-record-spread.md#whole-owning-record-operands) and
[emitter](../../kir/owned_record_merge.go).

## Behavioral scope

The main handwritten Go comparison uses **1,550 inputs**: 13 boundary/interior
values, the inclusive -512..512 sweep and 512 seeded signed bit patterns.
Main record arithmetic uses remainder 1000; typed paths retain full-width
values and fixed-width wrapping. This is a finite corpus, not exhaustive
integer-domain coverage.

Each row compares the complete encoded result string, including **20 numeric
values**, long/NUL labels, metadata text and dynamic-array contents. Separate
nine-payload paths compare **four full values each**, covering boolean and
signed/unsigned 8/16/32/64-bit Box payloads. The cases exercise:

- Metadata read before a consuming spread and whole-source movement.
- Multiple overlapping owner segments, last-field-wins selection and replacement
  with a fresh Box.
- Changing Box payload type, or replacing all Box fields with copyable values.
- Consuming function parameters/returns and branch-local spreads of the same
  source, including lazy factory side effects.
- Independent Map and fixed-array snapshots after owning fields are removed.

The Go oracle uses ordinary structs, arrays, maps, slices and explicit branches.
It copies the Map before updating it. It does not reproduce the ownership
analyzer, KIR opcodes or C++ emission algorithm. Comparisons use complete output
bytes rather than hashes or numerical tolerances.

Three additional workloads run the same **1,550 inputs at capacities zero,
one and two**. Each compares five checked-observation values and verifies
**zero occupied bounded slots after every call**. Zero capacity returns ordinary
absence/zero results; no native limit or intentional crash is exercised.

Eight unsafe source flows are rejected by checked KIR with no partial C++:
reads after transfer, repeated consumption, a dependent read after its source
spread, reuse after all owners are overwritten, possible-branch movement,
self-dependent assignment and partial owner extraction. Compiler-memory cases
include the accepted two-file graph and these eight raw-frontend successes;
the latter must fail the later KIR check before native workload compilation.

KIR-only tests cover **27 transport/emission cases**: nine scalar payloads with
metadata override, replacement Box type and fully copyable results. Six flow
cases check whole variables, ordered metadata snapshots, repeated/late uses and
both read/mutable borrowed inputs. Consuming-parameter inference, direct final
aggregate initialization and unsupported partial record operands are checked.
The source-driver test retains the strict freestanding rejection.

## Verification ordering

Legacy shared KIR helpers for generated foreign programs, executable output and
native matrices now require a clean explicitly selected `KIR_KENBI` before
compilation. Companion implementation files and compiler options are forwarded
to the checker. Six compiler-sentinel probes prove that missing or failing
checkers prevent compiler invocation across all three paths; a separate argument
probe checks source/flag forwarding. The POSIX sentinel fixtures skip Windows.
These checks do not claim that every historical standalone compiler test has
been migrated to these helpers.

An initial overbroad test selection ran a legacy native regression before these
shared gates were installed. That run is **excluded from acceptance evidence**.
The regression was subsequently rerun with the mandatory checker gates.

The old LSan control's intentional allocation was rejected as undeclared by the
new gate. A configured ownership annotation confirmed the expected `LEAK`
diagnostic; the static-only defective sample was never compiled. The shared
legacy runtime probe now allocates and frees correctly and must pass Kenbi
before compilation. It checks runtime availability, not positive leak detection.
This was a verification-fixture correction, not a reported Kenbi defect.

## Results

The new main and three bounded workloads pass Clang O0/O2 with UBSan, GCC
with UBSan, ASan/UBSan and full Valgrind. Full Valgrind enables all leak kinds
as errors (`--leak-check=full --show-leak-kinds=all --errors-for-leak-kinds=all`
with error exit 99). The runnable example returns 42 under Clang O2/UBSan,
ASan/UBSan and full Valgrind. Existing copyable spread comparisons (203 inputs,
Clang O0/O2 with UBSan), owning-record comparisons (257 inputs, the same five
native modes as the new main workload) and 15 owning-record rejections pass.

The separately gated KIR fresh-discard regression passes in **17.381 seconds**:
1,024 repeated whole-record call/constructor/spread discards, expected result 16,
C++ O0/O2, Clang O2, ASan, UBSan and full Valgrind. Its nonleaking LSan runtime
probe is skipped for the ptrace restriction. This final run supersedes the
excluded initial run.

Focused KIR/ownership/gate tests pass in **0.501 seconds**. Source-driver and
progress tests pass; complete related package runs pass: sourcecompiler **0.069**,
sourcecli **0.018**, cppbindings **0.097**, hakuryu **0.004**, kir-source **0.004**
and coverage-report **11.172 seconds**. Printf vet passes for these packages,
KIR and frontend tests. The CLI emits checked KIR and executable C++ for the
new example using the already gated frontend; it does not compile a separate
frontend binary.

The focused frontend package passes in **638.481 seconds**, including its
mandatory pre-compilation gate. The root takes **502.17 seconds**; the effects
stage includes the ordinary frontend build and takes **206.69 seconds**.
Compiler-self memory checks pass in **247.91 seconds**, including ASan/UBSan
**232.37** and full Valgrind **15.31 seconds**. All nine module graphs preserve
baseline raw KIR bytes, diagnostics and ordinary exit status. No memory errors
or leaks are reported by the executed dynamic checks.

Five frontend LSan groups are skipped after runtime controls report the ptrace
restriction: effects, three bounded capacities and compiler memory. The separate
legacy native regression also skips its LSan group. These **six skips are not
leak-free evidence**. ASan uses `detect_leaks=0`; full Valgrind supplies the
executed leak checks. These are focused checks, not a complete test-suite run
or proof of safety for arbitrary programs. Timings describe verification/builds,
not program throughput, target execution, WCET or total memory/stack bounds.

## Checker provenance

Kenbi revision: `91bf1f2a756687793e324c26008f9f309a1a964b`. A fresh **21-file**
release source/package snapshot matches both the current working sources and
committed revision. No checker configuration is disabled to admit the workloads.

- Sorted, indented JSON checker source/package manifest SHA-256:
  `4f8be5b8c6e7f21f970d4c60cb65a2b4bcec3aeab623d9b42caa0e981e1ae364`.
- Rebuilt release checker binary SHA-256:
  `b7719a5427e8e9a1a364a86b712b9836d3abb5a96a90ff8bafc0ad91b1474b53`.
- Frontend source/header manifest: **288 files**, keys relative to `frontend/cpp`,
  sorted indented JSON without a trailing newline, SHA-256
  `470296213db18930db2125f987c6d02a1997cc11082725e5b4ddb12362da24fd`.

Before any frontend build, the package checks **161 translation units / 541
reported function-name entries**, with file-wide ownership, bounds and
initialisation, zero unchecked entries, zero findings and zero unsafe vouches.
Static double-free, unvalidated-index and uninitialized-read controls run first
and are never compiled. Generated workload C++ passes its ownership gate before
native compilation. The frontend's modeled ownership counters remain
`memoryFunctions=0, verified=0`; a clean configured check is the acceptance gate,
not a whole-compiler static memory-safety proof. See the
[configured safety boundaries](../koichiro-configured-safety.md).

## Progress accounting

The versioned catalog remains **two supported / 46 partial / zero pending** out
of 48 goals: **4.2% fully closed goals / 100% first-use reach**. Eight partial
scopes expand. These figures are not overall language completion or a C++
grammar/API coverage percentage. Selected low-level rows remain 6 closed / 20
partial / 11 pending; high-level rows remain 0 closed / 18 partial / 0 pending.
No method spelling, acceptance-goal denominator or complete-goal credit is added.

## Reproduction

```sh
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./internal/cppfrontendtest -run '^TestCPPFrontendOwnedRecordSpread$' -count=1 -timeout=45m -v
KIR_KENBI=<path-to-kenbi> go test -buildvcs=false ./kir -run '^TestOwnedRecordFreshDiscardNativeSafety$' -count=1 -timeout=8m -v
go test -buildvcs=false ./kir -run '^Test(KIRNativeCompilerGate|KIRNativeGateCompanionFlags|OwnedRecordMerge.*|RecordMergeContract|OwnedRecordValidation|OwnedRecordConstructionTransfersFields|OwnerProjections.*|OwnerSelection.*|LazyOwner.*)$' -count=1
go test -buildvcs=false ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report -count=1
go vet -printf ./kir ./internal/cppfrontendtest ./internal/sourcecompiler ./internal/sourcecli ./internal/cppbindings ./tools/hakuryu ./tools/kir-source ./tools/coverage-report
```

## Temporary cleanup

The task-owned checker snapshot, compiler outputs, caches and logs were removed
after recording the results: **one temporary root plus its marker / 3,345 files /
249,007,751 logical bytes** (about 237.5 MiB). No other temporary
prefixes were removed.
