# Copied channel arrays and records

Date: 2026-11-07.

This report covers recursive copied-data Channel payloads through the source
frontend, checked KIR and hosted C++ runtime. See the
[language contract](../cpp-channel-data.md). Results below describe finite
workloads, not arbitrary-program safety, all C++ compatibility or overall
language completion.

## Behavioral corpus

The independent handwritten Go model uses buffered typed channels and actual
goroutines. Its 64 input rows reuse the task-data corpus: 16 boundary IEEE
representations, 32 deterministic raw-bit/complement pairs and 16 additional
signaling/quiet NaN pairs. Eight signed/unsigned integer widths, boolean and both
floating widths make eleven concrete leaf families. Each family compares 32
observations per row; full unsigned words preserve scalar observations without
hashes or tolerances. Float32/float64 payloads retain exact bits, including signed
zero and NaNs. Sequence metadata uses uint64 wrapping in both implementations.

Each family sends three nested records through a capacity-one or capacity-two
channel to a Task worker. Records contain three-element arrays and nested
boolean/uint64 metadata. Mutating the sender's reused record after each send
must not change the FIFO snapshots. The worker returns an array of received
records and a count/closure record. Task aliases and repeated joins retain their
existing value-copy contract, including mutation of a prior join result. A
separate two-slot fixed-array channel checks buffered copies after caller
mutation. Null array/record channels return recursively initialized defaults.

Checked nil/closed operations deliberately differ from Go's blocking/panic
behavior. Their expected status flags are specified by the language contract;
the Go model does not execute nil blocking, double close or send-after-close.
This is not a Go-module compatibility claim. Independent Go operations compare
the successful value/FIFO/close-drain protocol and copied payloads.

The matrix crosses a source-module import boundary, round-trips canonical KIR,
then emits native C++. A separate library test compiles its implementation and
public C++ value client as separate translation units and compares the same
matrix. No future/channel handle may appear in the public header. This test does
not add a public Channel ABI or a new C ABI aggregate projection.

## Lifetime, allocation and profiles

The close-interaction workload runs 64 iterations. A full record channel rejects
a competing sender after close, an empty record channel releases its reader,
and a buffered message remains readable before drain. Scheduling does not
determine expected results. The workload does not prove that every launched
worker reached a condition-variable wait before close.

The finite allocation probe derives native payload types from checked source
functions. Twenty-two array/record shapes each perform 128 send/receive cycles
through a three-slot ring with an alias. After state construction, it expects no
additional C++ `new`/`delete` activity; final alias release must balance enclosing
allocation counts. Each shape also exercises eight repetitions of failures at
both state and queue construction allocation stages. These are controlled
`bad_alloc` failures, not native crash tests. Operator interposition measures
C++ allocation activity in this workload, not all possible system allocations.
The counter/failure-injection probe runs at Clang O0/O2 and GCC outside allocator
interposers. An independent native control confirmed that Valgrind replaces its
test `new` operator: ordinary execution rejected allocation with one observed
operator call, while Valgrind accepted it with zero observed operator calls.
Consequently Valgrind memory-safety checks run on the separate FIFO, library,
close-interaction, empty-shape and example workloads; no allocation-counter or
failure-injection credit is assigned to that interposed mode.

Empty records and zero-length record arrays are transferred separately. An
unused Channel signature with nested floating arrays/records must compile
normally and reject fast-math/finite-only compilation through existing IEEE
guards, without materialized messages. KIR units independently validate hidden
type dependencies, canonical transport, exact shapes and non-data exclusions,
including invalid leaves under zero-length arrays.

Eleven invalid source programs check data admission, shape mismatches, forbidden
aggregate handles and closed worker boundaries. Nine reject in the frontend and
two in KIR. Compiler-memory tests use the accepted two-module graph plus those
eleven inputs: twelve frontend graphs total, with frontend-accepted/KIR-rejected
programs treated as accepted frontend outputs. Instrumented compiler output or
ordinary diagnostics must exactly equal the ordinary frontend baseline.

The runnable example is compiled and executed separately. Existing channel
admission/worker boundaries and task-data input tests remain focused regression
groups. Related driver/binding/CLI and capability-report packages check their
own contracts. New implementation and test files are split by concern.

## Public CLI result

A newly built public CLI emitted both KIR and executable C++ for
`examples/channel-data.kirsrc` using the checked frontend. Ordinary UBSan,
ASan/UBSan and full Valgrind executions each returned **42**. Repeated emission
produced byte-identical C++. Memcheck reported **zero errors**, **zero bytes and
blocks in use at exit**, and **8 allocations / 8 frees** (77,472 observed total
allocated bytes) in this finite program.

The generated CLI unit passed its own Kenbi gate before compilation: ownership
mode=file on 38 reported function-name entries, 10 modeled memory functions / 10
verified, no findings and no unsafe vouches. Bounds, initialization, locks and
tagged-union axes were off for that generated unit; this does not inherit the
frontend implementation's three file-wide static axes. Dynamic native checks
above provide separate evidence. These checker counts do not measure all memory
operations or prove all possible executions safe.

## Verification procedure

Run the feature group from the project root after building the current checker:

```sh
KIR_KENBI=<path-to-fresh-checker> go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendChannelData$' -count=1 -v -timeout=45m
```

Kenbi is rebuilt from a copied current CLI source inventory. Before any C++
compilation, static positive controls must report double-free, unvalidated-index
and uninitialized-use findings. The complete frontend inventory must report
file-wide ownership, bounds and initialization checks, with no findings or
unsafe vouches. Generated units, clients and allocation probes also pass their
own Kenbi gate before compilation. A zero modeled-memory-function count is not
interpreted as a count of all operations or proof of complete coverage.

Native matrix modes are Clang O0/O2 with UBSan, GCC/UBSan, ASan/UBSan, full
Valgrind and TSan after an independent working race control. Library clients use
Clang O0/O2, ASan/UBSan and Valgrind. LSan runs only if its independent leaking
control works; a runtime skip earns no leak-free credit. ASan runs with leak
detection disabled so leak evidence remains separately identified. Compiler
memory modes use ASan/UBSan and full Valgrind on successful and ordinary-error
inputs. No deliberately terminating application is executed.

Focused reruns can explicitly select a task-local ordinary frontend snapshot
with `KIR_CPP_FRONTEND_SNAPSHOT`. Its `manifest.json` must match version 1, the
ordinary compiler flags, the compiler executable digest, all current C++ source/
header names and digests, and the executable `frontend` digest. Missing, changed
or extra source entries reject reuse. The ordinary flags share one definition
with fresh builds. Current-source Kenbi gates still run every time; ASan/LSan
compiler builds are always fresh. This is an explicit integrity/recency check,
not artifact authenticity or a build attestation. The default test path still
builds normally. No persistent cache is enabled by this feature, and the
task-local snapshot is removed with the other temporary artifacts.

## Capability accounting

The fixed 48-goal checklist remains **2 supported / 46 partial / 0 pending**:
**4.2%** fully closed goals and **100%** first-use reach. Nine existing partial
source goals gain this usable composition. Those numbers are plan-checklist
metrics, not overall completion, one-to-one C++ coverage or estimated effort.
Unbuffered channels, select, cancellation, arbitrary owner/reference messages,
public capability ABI, unrestricted workers and real-time resource guarantees
remain outside this addition.

## Recorded result

All final-prescribed named groups passed across focused runs. The final input,
allocation, floating/numeric boundary and compiler-memory follow-up passed in
**421.160s**, including its fresh Kenbi gate, verified ordinary-frontend reuse
and fresh instrumented compiler build. This is verification wall time, not
program performance or a full repository regression. Earlier harness revisions
with a contextual-literal diagnostic mismatch, a GCC formatting warning and
allocator-interposer interference are not reported as passing whole runs.

The 64 × 11 × 32 value matrix passed Clang O0/O2, GCC, ASan/UBSan, full Valgrind
and TSan. Separate value clients passed Clang O0/O2, ASan/UBSan and Valgrind.
The 64 close-interaction iterations passed all six non-LSan native modes,
including TSan. Empty-shape transfers and the example passed ordinary,
ASan/UBSan and Valgrind. The 22-shape probe passed Clang O0/O2 and GCC: 128
queue round trips per shape added no observed C++ new/delete after setup, and
final aliases and 8 × 2 construction-failure stages per shape balanced cleanup.

All twelve compiler graphs passed ASan/UBSan and full Valgrind with byte-identical
ordinary frontend JSON/diagnostics. Four unique LSan groups skipped after their
runtime control reported ptrace incompatibility; no LSan leak-free credit is
assigned. Matrix and close-interaction TSan groups passed their independent
race controls and native workloads.

Focused KIR task/channel, floating and record contracts passed in 1.610s. Five
related driver/binding/CLI packages and the capability-report package passed;
the CMake inventory check also covers the new shared copied-data translation
unit. Snapshot validation passed both with the package gate and as an isolated
pure-Go check of the final helper (0.007s). Compiler flag/profile changes, changed
source/header/binary/compiler bytes and missing/extra source inventory entries
reject reuse. Printf vet, Go formatting, documentation links and full current
checker/frontend source inventory comparisons passed. Capability reports were
regenerated from their catalogs.

## Source provenance

Checker base revision: `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. The source
inventory fingerprint identifies the actual compiled CLI snapshot independently
of that base revision. The complete 21-file Nim/nimble CLI inventory was copied
and rebuilt in release mode; unrelated service entry points were not compiled.
The frontend inventory contains 290 C++ source/header files, including 162
translation units. Inventories map sorted project-relative paths to SHA256
digests and use sorted, two-space-indented JSON with no final newline.

| Artifact | SHA256 |
| --- | --- |
| Checker CLI source inventory | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `c5473da7b87a969815b404e983cfa663abe44b6e672f1719af8295b3a2178ba4` |
| Frontend source inventory | `df54470163f4cc0fcfb5a529d53a46cdc66599c6bf72c79ce3603f7cce0115ed` |
| frontend/cpp/copied_data.cpp | `7d3f8fb8fc30643d02ee6d18571ae99e13ae8682a052c87718b0998771f649fc` |
| frontend/cpp/channels.cpp | `52bcae45f33dead4bd1bb1131b52081f7905b0fdebaf4740ccf649619ced898d` |
| frontend/cpp/CMakeLists.txt | `f001a0ded231de80772af4f291ae10d34f7e8f98e559f6696621ca0190dead7f` |
| kir/channels.go | `e2a1528ffc1492ea294250c717a0858aebed57a820849617c246e66a5a1870fd` |
| kir/channel_runtime.go | `d7bff563152e7bc705bb1694d8d065c737ff4fbe9148e65616b81a0722c5a4b4` |
| kir/record_emit.go | `ea80877b3bac0c7842d217092390d1966f8dca0e7cb05fa148c47aed6ca44628` |
| kir/array.go | `2f156b2d510d216f007242dd98bd7b105452c5f57986458d2dc5ad74bbaae7dc` |

## Temporary artifacts

The task-owned temporary directory and locator were removed after the final
audit: 3,364 files, 405,644,706 logical bytes (386.9 MiB).
This includes compiler caches, copied checker sources, ordinary/instrumented
artifacts, the verified frontend snapshot and raw run logs. Results, source
fingerprints and reproduction instructions remain in this report.
