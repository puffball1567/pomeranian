# Checked numeric task workers

Date: 2026-11-07.

The hosted source profile permits checked scalar numerics and exact scalar
result records across nongeneric task-worker helpers. The source frontend,
checked KIR and generated C++ are exercised together. See the
[language contract](../cpp-numeric-workers.md).

## Independent behavioral corpus

The main corpus has **996 input rows**. Its 960 floating rows contain the 528
classification/seeded raw-bit inputs and 432 threshold/fraction/neighbor cases
around the signed and unsigned 8/16/32/64-bit conversion limits. Thirty-six
additional integer boundary rows cover signed minima, maximal values, zero,
minus one, powers of two and invalid alignments. Integer operands also include
existing boundary/interior inputs and deterministic random pairs. Rows are not
claimed to be unique or equally representative of an unbounded input domain.

Each row yields **430 complete numeric observations**:

| Family | Observations per row |
| --- | ---: |
| Five floating math operations × two widths | 10 |
| Checked floating conversion to eight integer targets × two widths | 32 |
| Checked integer add/sub/mul × eight widths | 48 |
| Checked div/rem/neg/abs and saturating neg/abs × eight widths | 80 |
| All 64 integer conversion pairs, checked flag/value and saturated value | 192 |
| Midpoint, checked GCD/LCM × eight widths | 40 |
| Bit ceiling, checked up/down alignment and alignment predicate × four unsigned widths | 28 |
| Total | 430 |

Four additional protocol observations check the successful task join, exact
response count, drained queue and successful request publication. Complete
values and flags are compared without hashing or numeric tolerance. Floating
math outputs normalize NaNs for comparison because their payload/sign are not
specified by the math contract; signed zeros and all non-NaN math results use
exact bits. This normalization does not apply to the separate exact storage
transport contract.

The handwritten Go oracle uses actual goroutines and buffered result
publication, ordinary Go floating math, and independent unbounded integer/
rational reference helpers. Rational truncation/range checks avoid executing an
out-of-range machine float-to-integer cast. Big integer results independently
determine checked overflow, wrapped values, saturation, conversions, midpoint,
GCD/LCM and alignment. Signed outputs are represented as their complete
uint64 conversion, rather than truncated decimal prefixes or hashes.

## Protocol and snapshot scope

One source Task consumes four request words, performs all typed operations and
publishes the complete response through a Channel<uint64>. The caller sends all
request words, joins, closes and reads the response. Capacity 512 exceeds the
430 response words, so the worker can finish before the caller drains it. The
caller does not race the worker for request words. This is a finite test
protocol, not an added language transport or scheduler feature.

Transitive helpers return and accept scalar success/value and integer
overflow/value records. Reconstructing a success/value record and forwarding
it through calls preserve both its flag and value. Overflow arithmetic retains
its wrapped value even when the overflow flag is true. Checked division,
conversion, magnitude, alignment and number-theory failure results retain their
zero payload policy. Invalid arithmetic domains are exercised through checked
operations; no application workload intentionally faults or crashes.

| Workload | Modes |
| --- | --- |
| Two-module source matrix, KIR encode/decode/re-encode, all 996 rows | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind; controlled TSan |
| Separate library/client, complete value array and scalar C ABI response count | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| 128 complete worker bodies after queue setup, synchronous cost isolation | Clang O0/O2 and GCC with UBSan |
| Public source/CLI example, checked helper calls and result 42 | Kenbi before ordinary, ASan/UBSan and full Valgrind execution |

Generated programs also use `-fsanitize=float-cast-overflow`. The allocation
probe runs the same validated worker body synchronously, isolating numeric
computation, snapshot construction/copies and existing queue operations from
native async launch costs. It requires no additional observed C++ new/delete activity
inside the sampled interval and balanced enclosing queue cleanup. Allocator
interposition is separate from sanitizer/Memcheck programs. This is finite
allocation evidence, not a throughput, refcount-work, total-memory, WCET or
real-time guarantee.

## Acceptance and rejection

Three explicit promotions cover the previously rejected floating floor worker,
checked conversion through record-returning/record-accepting helpers, and
integer overflow records across helper calls. Fifteen new negative programs
cover invalid types, unsigned constraints, non-scalar/extra/unsupported record
fields, owner/reference-bearing results, generic helpers, arbitrary record
parameters/results, untaken nested Task declarations and aggregate Task root
arguments/results. Retained Task, native-worker, Channel and floating-worker
boundary checks continue to run. The numeric allowlist does not admit external
calls, owners, references, indirect/generic workers, source exceptions or
explicit traps.

Compiler-memory checks process **19 graphs**: one accepted two-module corpus,
three accepted single-module promotions, six frontend rejections and nine
programs accepted by the frontend but rejected by checked KIR. Ordinary and
instrumented frontend JSON/diagnostics must match byte-for-byte. Frontend
acceptance alone is not complete language acceptance.

## Static and dynamic scope

A freshly rebuilt Kenbi CLI gates C++ compilation. Static positive controls
must detect double free, unchecked indexing and uninitialized use. All 161
frontend translation units / 541 reported function-name entries require zero
findings and unchecked overrides, with file-scoped ownership, bounds and
initialization. Zero modeled memory-function/verified counters in that frontend
report do not disable these axes or count all proved operations.

Generated programs, allocation probes and separate clients retain their own
pre-compilation gates. The public CLI unit has zero findings/unchecked
overrides, ownership enabled for 47 reported function-name entries and five
verified modeled memory flows. Its bounds, initialization, lock and tagged-union
axes are off; it does not inherit the frontend's other analysis scope.

ASan/UBSan use `detect_leaks=0`; full Valgrind checks every leak kind with a
nonzero error exit. LSan requires its leaking runtime control before assigning
leak-free credit. TSan requires a functioning race control and stable-layout
launcher. Unavailable controls are skips, not clean leak/race results. Static
ownership checks do not inherit independent dynamic race-detector coverage.

## Reproduction and progress

Select a freshly built checker with `KIR_KENBI`. The focused source entry is
`TestCPPFrontendNumericWorkers` in `internal/cppfrontendtest`. Source fixtures,
independent Go model, acceptance/rejections, separate clients and allocation
probes are split by purpose. `TestTaskWorkerNumericTransport` exercises 58
constructed-KIR numeric/snapshot modules; `TestTaskWorkerSnapshotBoundaries`
preserves shape and operation exclusions. The runnable source is
[numeric-workers.kirsrc](../../examples/numeric-workers.kirsrc).

Twenty numeric KIR operation kinds expand their worker context. Ten existing
partial source scopes expand; no whole-goal status or denominator changes.
The source checklist remains **2 supported / 46 partial / 0 pending / 48 total**:
4.2% fully closed and 100% first-use reach. These are neither overall completion
nor one-to-one C++ coverage. The selected surface inventory remains 6 supported /
20 partial / 11 unspecified low-level rows and 0 supported / 18 partial
high-level rows.

## Recorded result

All named non-LSan groups above passed across focused runs. The input/compiler-
memory follow-up passed in **766.243s**, including its Kenbi gate and fresh
ordinary/instrumented frontend builds. Compiler-memory checks took 320.91s.
The source matrix passed in 92.98s, separate clients in 76.19s, allocation probe
in 43.58s and executable example in 18.62s. These are verification wall times,
not program speed measurements or a full repository regression.

Clang O0/O2, GCC, ASan/UBSan and full Valgrind matched the 996-row corpus.
The matrix also passed TSan after its working independent race control. Address,
undefined-behavior and float-cast-overflow instrumentation produced no findings
for the stated generated programs. Both ASan/UBSan and full Valgrind passed all
19 compiler graphs with ordinary JSON/diagnostics preserved byte-for-byte.
The synchronous allocation probe observed no additional C++ new/delete activity
in any of its 128 sampled worker bodies, with balanced enclosing cleanup.

Three unique LSan groups were skipped because the runtime control reported
ptrace incompatibility. No LSan leak-free credit is assigned. The public CLI
returned 42 in ordinary, ASan/UBSan and full Valgrind runs. Memcheck reported
zero errors, zero bytes/blocks in use at exit and ten observed allocations
matched by ten frees. Final example regeneration produced byte-identical C++.

Focused KIR numeric/snapshot, ownership, task/channel, conversion, floating and
foreign-effect units passed in 0.640s. This includes the 58 typed constructed-KIR
worker modules. Six related source compiler/CLI, bindings, public CLI,
compatibility CLI and coverage-report packages passed. Printf vet, Go formatting,
documentation links and complete checker/frontend inventory comparisons passed.
Capability reports were regenerated from their catalogs.

## Source provenance

The Kenbi CLI was rebuilt from its complete 21-file Nim/nimble source inventory
at base revision `9843f11d3d44523dd57cf89c27bcc838d81cbf63`. The compiled
snapshot includes a text-only console-report suffix edit, which does not alter
analysis or JSON. This identifies the source inventory rather than claiming a
pristine-commit build. Manifests are sorted relative path-to-SHA-256 maps,
encoded as two-space JSON without a trailing newline.

| Artifact | SHA-256 |
| --- | --- |
| Checker source manifest | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `5d4e3cf368512263fad9acc2972dd9f780735f0a49a85cb805c6dea9d5bf8abb` |
| 288-file frontend source/header manifest | `83917d6ba776c3ed8bc6440b573aead4ff2a69b46853031b3bd902087d29b5a9` |
| kir/task_workers.go | `04f4a432db8aa5465a55057c6f81bb8469a99644062f6a83e369bba0574240cb` |
| kir/task_worker_numeric.go | `b76509c394821a2a4a01be98d8f1a1e731b65fdb1d06314e5aa36279ffe28fb5` |
| kir/task_worker_values.go | `8599a1528b28f5acc8c1bc520bc2c151374d9e7e1c2186bf3c9813ef5f97a9ef` |

## Temporary artifacts

The task-owned temporary root and marker were removed after result audit:
3,354 regular files, 304,015,650 logical bytes (289.9 MiB), including
checker/frontend binaries, Go/Nim caches, generated programs and comparison
logs. Unrelated temporary files were not selected.
