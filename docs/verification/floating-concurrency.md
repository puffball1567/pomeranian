# Floating tasks and synchronized channels

Date: 2026-11-07.

The hosted source profile transports `float32`/`float64` through Task arguments,
results and Channel messages using the existing asynchronous/shared-future and
protected FIFO implementations. The frontend, checked KIR and generated C++
are exercised together. See the [language contract](../cpp-floating-concurrency.md).

## Independent behavioral corpus

The handwritten Go corpus contains **96 inputs per width**: 16 boundary IEEE
representations, 64 deterministic raw-bit/complement pairs and 16 additional
signaling/quiet NaN payload pairs. Each input supplies two payloads, a signed
small integer and a selection flag. The signed integer drives numeric workers
and buffered capacities one/two/three. Both zeros, signs, subnormals, finite
limits, infinities and signed NaNs appear in the transport cases.

Thirty observations per width cover argument snapshots, handle aliases,
repeated joins, by-value rebinding isolation, conditional copies, integer-to-
float and float-to-integer representation transport, transitive numeric
helpers, floating classification and sign/neighbor operations. Channel cases
observe FIFO order, copied capability lifetime, close/duplicate close,
send-after-close failure, retained queued values, drained/empty positive-zero
defaults, receiving a drained channel from another task and invalid capacities.

Go workers are actual goroutines with independent copied arguments and result
publication through a closed channel. Real typed Go buffered channels provide
FIFO/send/receive/close behavior. A small explicit adapter models the source's
checked nil/closed operations without executing a Go send-on-closed panic or
blocking nil-channel operation. No result depends on scheduling order or Go GC
timing. Complete unsigned IEEE bit representations are compared for transport;
there is no tolerance, hashing or NaN canonicalization. Numeric arithmetic uses
exact dyadic inputs; neighbor results compare at their original width.

| Workload | Scope | Native modes |
| --- | --- | --- |
| Three-module source matrix | All 96 paired inputs, 30 observations per width; KIR encode/decode/re-encode and task parameter-mode checks | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind; controlled TSan |
| Separate library/client | Same 60 observations plus two scalar C ABI bit roundtrips through private tasks; public headers hide future/queue state | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Final-task cleanup | 32 cycles × two widths, copied handles, original-handle reset and final-reference drop without `get`; atomic completion and exact payload publication | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind; controlled TSan |
| Close interactions | 16 cycles per width of full-queue send and empty-queue receive tasks, close before joins, retained payload and drained result | Same modes as final-task cleanup |
| Message allocation | 128 cycles × 64 messages × two widths, copied capabilities/send/receive after queue creation; balanced enclosing cleanup | Clang O0/O2 and GCC with UBSan |
| Signature-only profile | Unused/null floating Task/Channel declarations with no floating literal/arithmetic retain IEEE guards | Reject fast/finite-only math before execution |
| Public CLI example | Typed KIR and executable generation; floating message sent to a worker, closed and joined; result 42 | Kenbi before ordinary execution, ASan/UBSan and full Valgrind |

The final-reference probe opens an atomic gate before leaving the handle scope.
It checks completion after automatic cleanup, without a timing-based expected
result. Close tests are valid whether a worker reaches its wait before or after
close. Allocation interposition is isolated from sanitizer/Memcheck programs;
it samples existing queues and requires no additional heap allocation/release
during message loops. These are finite lifetime/allocation observations, not
throughput, fairness, total-memory, WCET or real-time guarantees.

## Acceptance and rejection

Two formerly rejected null floating Task/Channel declarations become explicit
acceptance regressions. Fifteen new negative inputs preserve matching widths,
unsupported complex/aggregate/captured handles, transitive owner exclusion,
untaken-branch checks, no nested Task starts, no generic/indirect workers and
the closed floating operation set. An array bit cast cannot bypass the scalar
worker restriction. Floating math builtins such as `floor` remain rejected in
workers; ordinary non-worker math support is unchanged.

Retained tests check ordinary Task/Channel rejection profiles, trusted native
worker boundaries and the floating-owner rejection matrix. Checks cover public
signatures and hosted/freestanding policies as well as parser/type errors.
There are 85 rejection checks: 15 new floating cases, 27 existing Task checks,
25 Channel checks, two trusted-native worker checks and 16 floating-owner checks.
No negative application workload intentionally executes a fault or crashes.

Compiler-memory checks process **18 graphs**: one accepted three-module program,
two accepted single-module promotions, seven frontend rejections and eight
graphs accepted by the frontend but subsequently rejected by KIR. Instrumented
frontend JSON/diagnostics must match the ordinary frontend byte-for-byte.
Frontend acceptance alone does not establish complete language acceptance.

## Static and dynamic scope

A freshly built Kenbi CLI gates C++ compilation. Static positive controls must
detect double free, unchecked indexing and uninitialized use. All 161 frontend
translation units / 541 reported function-name entries require zero findings
and unchecked overrides, with file-scoped ownership, bounds and initialization.
Zero modeled memory-function/verified counters in this frontend report do not
disable those file-scoped analyses or count all proved operations.

Generated programs, native lifetime/allocation probes and separate clients retain
their own pre-compilation gates. Race-detector controls are independent of
Kenbi's ownership checks; one analysis does not inherit another's coverage.
The public CLI unit has zero findings/unchecked overrides, ownership enabled
for 50 reported function-name entries and ten verified modeled memory flows.
Bounds, initialization, locks and tagged-union axes are off in that generated
probe; it does not inherit the frontend's other analysis axes.
ASan/UBSan use `detect_leaks=0`; full Valgrind checks every leak kind with a
nonzero error exit. Standalone LSan requires a working leaking positive control
before assigning leak-free credit. TSan requires its data-race positive control
and stable-layout launcher; a forbidden launcher does not launch that runtime
and receives no race-free credit. Unavailable controls are explicit skips.

## Reproduction and progress

Select a freshly built checker with `KIR_KENBI`. The focused entry is
`TestCPPFrontendFloatingConcurrency` in `internal/cppfrontendtest`. Fixtures,
independent Go model, validation, separate clients, lifetime, allocation and
profile tests are separated by purpose. `TestFloatingConcurrencyTransportAndProfiles`
in `kir` covers both floating widths, KIR transport, signature-only guards,
hosted policy and rejected handle storage. The runnable source is
[floating-concurrency.kirsrc](../../examples/floating-concurrency.kirsrc).

Task/Channel payload sets expand from nine integer/boolean types to eleven
scalar types. Eight existing partial source scopes expand. The source checklist
remains **2 supported / 46 partial / 0 pending / 48 total**: 4.2% fully closed
and 100% first-use reach. These figures are neither overall completion nor
one-to-one C++ coverage. The selected surface inventory remains 6 supported /
20 partial / 11 unspecified low-level rows and 0 supported / 18 partial
high-level rows. General worker/native graphs, arbitrary payloads, public
handle ABI, unbuffered/select operations and scheduling/resource guarantees
remain separate work.

## Recorded result

All named non-LSan groups above passed across focused runs. The input/matrix/
separate-client/compiler-memory follow-up passed in **870.756s**, including
the Kenbi gate and fresh ordinary/instrumented frontend builds. Its source
matrix took 65.21s, separate clients 36.53s and compiler-memory checks 292.07s.
The final-task/close lifetime group passed in 61.27s, allocation probe in 11.01s
and signature-only profile checks in 6.71s. These are verification wall times,
not program speed measurements or a full repository regression.

ASan/UBSan and full Valgrind passed for the generated matrix, separate clients,
both lifetime programs, public CLI example and all 18 compiler graphs. TSan's
independent race control worked; the matrix, final-reference cleanup and close
interaction programs passed their TSan runs. This is finite race-detection
evidence for those executed workloads, not arbitrary worker/native contracts.

Five unique LSan groups were skipped because the runtime control reported
ptrace incompatibility. No LSan leak-free credit is assigned. The public CLI
returned 42 in ordinary, ASan/UBSan and full Valgrind runs; Memcheck reported
zero errors, zero bytes/blocks in use at exit and eight observed allocations
matched by eight frees. Final example regeneration produced byte-identical C++.

The focused KIR task/channel, floating transport/profile, ownership, reference,
generic and foreign-effect validation units passed in 0.134s. Six related
source compiler/CLI, bindings, public CLI, compatibility CLI and coverage-report
packages passed. Printf vet, Go formatting, documentation links and complete
checker/frontend source-inventory checks passed. Capability reports were
regenerated from their catalogs.

## Source provenance

The Kenbi CLI was rebuilt from a snapshot of its complete 21-file Nim/nimble
source inventory at base revision `9843f11d3d44523dd57cf89c27bcc838d81cbf63`.
The compiled snapshot includes a text-only console-report suffix edit; that
change does not affect analysis or JSON. This identifies the compiled source
inventory rather than claiming a pristine-commit build. Manifest digests cover
sorted relative path-to-SHA-256 maps, encoded as two-space JSON without a
trailing newline.

| Artifact | SHA-256 |
| --- | --- |
| Checker source manifest | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `7d17578b4b44e92efc576e680933323f2acec235e2fe24b21c373570e3e03461` |
| 288-file frontend source/header manifest | `83917d6ba776c3ed8bc6440b573aead4ff2a69b46853031b3bd902087d29b5a9` |
| kir/tasks.go | `d88281cbc77dc5f2b0377f5bba423a9f68eb6fc03237afbfe658e0687d786c30` |
| kir/task_workers.go | `0f28d084f93b23ed8b8ded9779334cfc06ea511ab243c7a49ab8a04eaf9509df` |
| kir/type_usage.go | `cb179747bd88390c5aedfd964209fbb47f87b091e4e4fcef74b38cf92880ae23` |

## Temporary artifacts

The task-owned temporary root and marker were removed after result audit:
3,327 regular files, 277,501,057 logical bytes (264.6 MiB), including
checker/frontend binaries, Go/Nim caches, generated programs and comparison
logs. Unrelated temporary files were not selected.
