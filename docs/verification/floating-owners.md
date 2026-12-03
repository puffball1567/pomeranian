# Floating payloads in automatic owners

Date: 2026-11-07.

The hosted C++ source profile connects `float32` and `float64` to Box,
BoundedBox, Ref, SharedBox and WeakBox through the frontend, checked KIR and
C++ output. See the [language contract](../cpp-floating-owners.md).

## Behavioral corpus

The independent handwritten Go corpus has **832 input pairs** for each floating
width: the Cartesian product of 16 boundary representations (256 pairs), 512
deterministic raw-bit/complement pairs, and 64 additional signaling/quiet NaN
payload pairs. It includes both zeros, signs, subnormals, normal limits,
infinities and NaNs. Results compare complete unsigned bit representations,
without numeric tolerance, hashes or NaN canonicalization.

| Workload | Observations | Modes |
| --- | --- | --- |
| Three-module source matrix, capacity 0/1/2 | 36 observations per floating width, four mixed-width pool observations and zero occupied slots after each input | Clang O0/O2 with UBSan, GCC with UBSan, ASan/UBSan, full Valgrind |
| Separately compiled library/client, capacity 0/1/2 | Same 76 value observations plus two exact scalar C ABI roundtrips; public headers contain no private owner representation | Clang O0/O2 with UBSan, ASan/UBSan, full Valgrind |
| Existing-owner allocation probe | 128 cycles × 64 iterations × two widths; source reads/writes, lexical Ref reads, shared/weak copies and bounded reuse | Clang O0/O2 and GCC with UBSan |
| Signature-only floating profile | No floating literal or arithmetic is needed to retain the IEEE platform/flag guards | Rejection of `-ffast-math` and `-ffinite-math-only` before execution |
| Public CLI example | KIR and executable generation, temporary record-field extraction, Ref scope and later mutation; result 42 | Kenbi before Clang O2, ASan/UBSan, full Valgrind |

The source matrix covers creation, reads, updates, moves, inferred consumption,
owning-record construction/read/reference/replacement/extraction, selected
owners, private factories, local callbacks and fixed-trip loops. Bounded cases
exercise absence, exhaustion, mutation, transfer and reuse. Mixed-width owners
compete for the same finite quota. Shared/weak cases cover aliases, last-strong
expiration, retained expired identity, empty handles, distinct allocations with
equal payloads and checked positive-zero defaults. KIR encode/decode/re-encode
must preserve the transport before native execution.

Go uses actual typed floating values and raw-bit conversions. Explicit pool
slots and logical strong counts model resource lifetime independently of Go GC
timing or generated KIR. The allocation probe samples actual new/delete deltas
after enclosing owners have been created. It requires no additional allocation
or release inside the sampled loop, zero occupied slots and balanced cleanup of
the enclosing owners. Interposition runs separately from sanitizer/Memcheck
programs. This is finite allocation evidence, not a throughput, WCET, total
memory bound or universal optimizer guarantee.

## Acceptance and rejection

Four formerly rejected floating Box/Ref/shared declarations are explicit
acceptance regressions, including a switch-local null shared handle.
Sixteen new negative programs preserve matching widths, live-reference
exclusion, use-after-consumption rejection, const rules, temporary-reference
rejection and unsupported aggregate/complex/string/channel payload boundaries.

The focused source checks also retain 22 Box rejections, 31 Ref checks,
23 shared checks, 16 bounded checks, 15 shared-control checks, 16 field-reference
checks and 11 field-extraction checks: **150 rejection checks** including the
new cases. These include public-library and hosted/freestanding policy
rejections, rather than only parser errors. No negative workload intentionally
executes a fault or crashes a process.

Compiler-memory checks process **21 graphs**: one accepted three-module program,
four accepted single-module promotions, eleven frontend rejections and five
graphs accepted by the frontend but subsequently rejected by KIR. Instrumented
frontend JSON or diagnostics must match the ordinary frontend byte-for-byte.
Frontend acceptance alone does not establish complete language acceptance.

## Static and dynamic scope

A freshly built Kenbi checker gates C++ compilation. Static positive controls
must detect double free, unchecked indexing and uninitialized use. All 161
frontend translation units / 541 reported function-name entries require zero
findings and unchecked overrides, with file-scoped ownership, bounds and
initialization. The frontend's zero modeled memory-function/verified counters
do not disable those file-scoped checks or count all proved operations.

Generated programs, allocation probes and separate clients retain their own
pre-compilation gates. The public CLI unit reports zero findings/unchecked
overrides, ownership enabled for 43 reported function-name entries and six
verified modeled memory flows. Bounds, initialization, locks and tagged-union
axes are off in that generated-unit probe; it does not inherit the frontend's
other analysis axes.

ASan/UBSan address/undefined-behavior checks use `detect_leaks=0`. Full Valgrind
checks every leak kind with a nonzero error exit. Standalone LSan receives
leak-free credit only after a working intentional-leak control; unavailable
controls are skips. This report concerns the finite corpus and executed host
toolchain under its default nontrapping floating environment, not arbitrary
arithmetic, native contracts, targets or floating environments.

## Reproduction and progress

Select a freshly built checker with `KIR_KENBI`. The focused entry is
`TestCPPFrontendFloatingOwners` in `internal/cppfrontendtest`. Fixture, oracle,
rejection/promotion, allocation, separate-client and profile tests are split by
purpose. `TestFloatingOwnersPayloadsAndTransport` and
`TestFloatingOwnersSignatureOnlyProfile` in `kir` cover typed transport and all
five signature-only handle profiles. The runnable source is
[floating-owners.kirsrc](../../examples/floating-owners.kirsrc).

The payload set expands from nine integer/boolean types to eleven scalar types
for each of the five managed handle families. Eleven existing partial source
scopes expand. The 48-goal source checklist remains **2 supported / 46 partial /
0 pending**, or 4.2% fully closed and 100% first-use reach. These are neither
overall project completion nor one-to-one C++ coverage. The separate surface
inventory remains 6 supported / 20 partial / 11 unspecified for low-level APIs
and 0 supported / 18 partial for high-level APIs.

## Recorded result

All named non-LSan groups above passed across focused runs. The source matrix,
allocation and compiler-memory follow-up passed in **623.202s**, including
gated ordinary and instrumented frontend builds. Its matrix group took 246.40s
(including the ordinary frontend build), allocation probe 5.13s and
compiler-memory group 254.41s. Separately compiled clients passed in 49.99s.
These are verification wall times, not program performance measurements or a
full repository regression.

The focused KIR ownership, field transfer/replacement, generic, reference,
floating and control-flow units passed in 1.569s; additional scalar-owner,
bounded, shared and Ref validation regressions passed in 0.030s. Six related
source compiler/CLI, bindings, public CLI, compatibility CLI and coverage-report
packages passed. Printf vet, formatting and source-integrity checks had no
diagnostics. Coverage reports were regenerated from their catalogs.

Seven unique LSan groups were skipped because the runtime control reported
ptrace incompatibility. No LSan leak-free credit is assigned. ASan/UBSan and
full Valgrind passed for the stated generated programs, separate clients and
21 compiler graphs.

The public CLI generated typed KIR and executable C++. Ordinary, ASan/UBSan
and full Valgrind runs returned 42. Memcheck reported zero errors, zero bytes/
blocks in use at exit and four observed allocations matched by four frees.
Regenerating the example from the final compiler produced byte-identical C++.

## Source provenance

The checker was rebuilt from a snapshot of 21 Nim/nimble files at base revision
`9843f11d3d44523dd57cf89c27bcc838d81cbf63`. The checkout also removes a
text-only console-report suffix; that uncommitted edit does not alter analysis
or JSON. The snapshot matched the complete current checker inventory rather
than claiming a pristine-commit build. Manifest hashes cover sorted relative
path-to-SHA-256 maps encoded as two-space JSON without a trailing newline.

| Artifact | SHA-256 |
| --- | --- |
| Checker source manifest | `e45facda33f5d028e2e7d42c082281d9c42cc80c749b2812cb7c4ccffd57f1bd` |
| Checker executable | `8358d4c424ab5c64da7c2423a210ae4c526b22a52c7c39ff7f53cc45fde5a08a` |
| 288-file frontend source/header manifest | `b3539228a4bcef70b88caea5b48c70eb5f7be18a2f39b0b22c1e773edb90b327` |
| kir/managed_scalar_payload.go | `4b67916cdae0bcadaee7845e51d5371e8e075550ecb8707f8d0c9b6dd638c8b6` |
| kir/type_usage.go | `ad799ad1ffa8ee8d70f3afce7e6b4eadcf69d327428350e699bf8867d689954a` |
| kir/owned.go | `e18234c306fed7cf0d76b2741606f9979fca103bd6ebd528d1deb5367e00492c` |
| kir/bounded_boxes.go | `2771ea301615bd941ea414ee25e7ffefcb7ca60ae27d8d6d7fdae7b3d991b620` |
| kir/shared_boxes.go | `78512f12aef10b9516b0b17d485d13cc45133c13fc1718e7faf09ce405cfdb9f` |

## Temporary artifacts

The task-owned temporary root and marker were removed after result audit:
3,380 regular files, 301,806,138 logical bytes (287.8 MiB), including
checker/frontend binaries, Go/Nim caches, generated programs and comparison
logs. Unrelated temporary files were not selected.
