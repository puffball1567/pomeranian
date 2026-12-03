# Seeded owner-array fold verification

Run date: 2026-11-12. [API contracts](../cpp-owned-arrays.md#seeded-owner-folds).

This workload covers `arrayBoxReduce` and `arrayBoxReduceRight`, from TS-like
source through KIR validation and ownership inference to native C++. The array
is read-only borrowed; callback frames receive independent payload/accumulator
values. No owner is transferred, replaced or released by the fold algorithm.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayFold` | 512 rows × twelve payload families = 6,144 cases; six folds per case, using scalar, payload-typed and owning-record accumulators |
| `TestCPPFrontendOwnedArrayFoldShapes` | Eleven executable graphs: ten source compositions and a three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArrayFoldRejections` | Thirteen invalid programs: one downstream ownership violation and twelve frontend callback/type/capture violations |
| `TestCPPFrontendOwnedArrayFoldAllocations` | 128 counted lifecycles; exact forward/reverse callback counts and original-index traces, scalar captures and empty/singleton inputs |
| `TestCPPFrontendOwnedArrayFoldCompilerMemory` | 26 graphs: thirteen valid programs, one downstream ownership rejection and twelve frontend rejections |
| `TestOwnedArrayFoldNativeSafety` | Sizes 0..5, direct Box identity/order/capacity checks; observable receiver/callback/capture/seed evaluation order, including empty inputs |

The handwritten Go oracle folds independent ordinary payload values in each
direction. It uses ordinary unsigned wrapping for hashes and payload copies for
value results. It does not share KIR lowering or generated C++ helpers. Payloads
include eight fixed integer widths, booleans, binary32/64 bit patterns and owning
strings with NUL/UTF-8. Floats are compared or copied, retaining NaNs/signed-zero
payload bits without depending on floating arithmetic reproducibility.

Each source case executes left/right folds with uint64 hashes, payload-typed
accumulators, and records containing a count, hash and last payload. It checks
four hashes, two record counts, four folded payload values and five unchanged
input snapshots, together with independent seed/capacity/length conditions.
Per native configuration this supplies **36,864 folds and 92,160 value
observations**. Lengths zero through five include empty and singleton seeds.
These are workload counts, not language completion percentages.

Source compositions cover generic inference, overload selection by accumulator
and payload, copyable method receivers, read-only forwarding through owning
records, temporary fields, nullable callbacks with proven fallbacks, long string
captures, boolean/float accumulators, contextual narrow integer seeds, and
records containing dynamic arrays. Modules exercise exports and re-exports. A saved-pointer/const-alias graph
exercises all eleven owner callback APIs, including queries, sorting, mutation
and folds, through the existing non-null fallback proof. A mutable callback
without a proven fallback remains rejected.
Rejections include moved receivers, null callbacks, absent seeds, wrong payload,
index/result/seed types, owner-bearing scalar/record accumulators, owner/receiver
captures and extra type arguments.

## Ownership, evaluation and allocation evidence

A native KIR workload records Box observation identities and verifies their
positions after both directions. Its C++ reference computes decimal folds on
ordinary integer values. A separate emitted-expression probe records receiver,
callback factory, capture and seed evaluation as `1,2,3,4`. Each callback checks
that seed preparation has finished, and its visit count equals input length.
This verifies runtime staging, including the empty case; the seed is evaluated
once even when no callback runs.

The allocator probe covers 128 complete lifecycles with five-element, empty and
singleton arrays. A native callback independently checks payload/index agreement
and records visit counts and order-sensitive hashes. Forward and reverse folds
must match independent ordinary uint64 computations, including wrapping seeds.
An additional captured-scalar fold must retain the same allocation counts.

Scalar folds add **zero allocations and zero releases**, preserve every stored
payload and vector capacity, and balance enclosing-scope allocation/release
counts. Algorithms use O(1) workspace and exactly n callback invocations, with a
nonzero-cursor check before reverse decrement. Private accumulator and payload
values are moved into callback frames. String snapshots, copyable container
seeds/captures and callback bodies retain their normal costs; no bounded-memory
claim is made for those types. Variable seeds remain independent.

## Results

The 6,144-case Go differential matrix passed Clang O0/O2, GCC, ASan/UBSan
and full Valgrind. The initial successful invocation took 722.746 seconds,
including the fresh frontend gate and normal frontend rebuild; its group took
503.56 seconds. Across each native configuration, all 36,864 folds and 92,160
value observations matched the independent reference.

The updated-checker integration batch passed all **six groups** in 611.132
seconds: the new fold matrix, allocation accounting, eleven executable source
graphs and thirteen rejections, plus the existing generic callback inference
and overload matrices. Each of those two existing matrices compared 1,024 inputs
× twelve value families against handwritten Go models. The updated-checker fold
matrix passed again in 49.71 seconds, using the validated normal frontend
snapshot instead of rebuilding it.

The separate updated-checker compiler-memory group passed all **26 source
graphs** under ASan/UBSan and full Valgrind in 558.600 seconds including its
fresh frontend gate (417.46 seconds for the test group). Full frontend gates
required static positive controls and reported **186 translation units / 600
function-name entries**, ownership/bounds/initialization explicitly file-wide,
zero findings and zero unsafe vouches. Legacy `memoryFunctions`/`verified`
counters were zero; affirmative per-unit scope metadata and controls establish
which analyses ran. Generated programs passed separate gates before compilation.

The focused KIR regression passed in 140.913 seconds, covering owning arrays,
string owners, owning borrow/record checks and native enum ordering guards.
The updated-checker fold-only rerun passed in 25.039 seconds. That native
workload, including the runtime evaluation-order probe, passed GCC O0/O2,
Clang O2, ASan, UBSan and full Valgrind. Source compiler, source CLI, CLI command
and coverage-report tests passed, together with production `go vet` for KIR,
coverage-report, source compiler and source CLI packages. The final canonical
coverage-report rerun passed in 47.487 seconds.

The [CLI example](../../examples/owned-array-fold.kirsrc) passed its separate
updated Kenbi gate with 35 function-name entries, ownership/bounds/initialization
explicitly file-wide, zero findings and zero unsafe vouches. Its legacy flow
summary marked four of five memory flows verified and listed `push_back` as a
trusted frontier; these results do not claim a complete formal proof. It
returned `42` without diagnostics under Clang O2 ASan/UBSan, UBSan alone and an
ordinary non-PIE build. Full Valgrind reported **zero errors, 5 allocations/5
frees and zero bytes/blocks remaining at exit**.

The first source run exposed a production rejection of immutable saved
noncapturing callbacks. The owner callback checker used structural non-nullness
but omitted the existing immutable-binding fallback proof. It now applies the
same `guard_known_callback` operation as ordinary arrays, preserving the actual
saved pointer and initializer effects. Unknown nullable/mutable callbacks still
require a proven fallback. The differential source and independent expected
results were retained; an additional executable graph checks immutable pointers
and const aliases across all eleven owner callback APIs.

LSan controls report an unsupported ptrace environment. Those cases are skipped
and provide **no leak-free evidence**; working full Valgrind runs supply leak
checks. ASan uses `detect_leaks=0` independently of its other checks. These are
targeted results, not a claim that every repository test passed. The separate
[known returning-branch checker report](kenbi-returning-branch.md) remains outside
this workload.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayFold|^TestCPPFrontendArrayCallback(Inference|Overloads)$' \
  -count=1 -timeout=35m
```

The complete frontend Kenbi gate precedes C++ compilation, with file-wide
ownership, bounds and initialization checks plus static positive controls.
Generated native programs have separate gates. No finding suppression, safety
vouch, weakened diagnostic or deliberate application-crash test is introduced.

Catalog denominators and closed goals remain unchanged: source plan 48
(2 complete, 46 partial), selected low-level correspondence 37 (6 complete,
22 partial, 9 pending), and managed correspondence 18 (all partial). These
APIs expand existing partial collection, ownership and callback goals.


## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
The first release checker uses committed Kenbi revision
`5fc5118e9807cbdc07c827263f252123b2e03fbc` with `checksums` 0.2.2.
A second release checker captures the subsequent working-tree updates on that
base, including non-local-jump/destructor analysis. Its source fingerprint
identifies the tested snapshot; checker development continued during validation.
Results distinguish the two binaries rather than assuming the base revision
alone describes the updated checker.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Committed checker source/package inventory (21 files) | `d553d4704fedf66e805afd62e21bef6d73fecc3d8ae0de3dfacf64e2352a0f8f` |
| Committed checker binary | `0c6bb534164d30a2ee0c88887f2b79cefb08261b460e9176c5b67cdb651f840f` |
| Updated checker source/package inventory (21 files) | `7944313117b4584be86c02fb262229671972a1cdd8b7b25f7085f8e6c1e3af3a` |
| Updated checker binary | `55719f8db0ab13bdb7b0bf28db60acbd7c2a301920ca64808767196d8fbc117a` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Frontend source/header inventory (335 files) | `9f5a04b80cb21582fd2a2fb820b619ca30209f341014f9fd519cce52ef32c742` |
| Ordinary frontend binary | `291a28e74e41bbbb4903cd6a9eb5de46f0710fe3c52ce35fe4b87474faf6ff87` |
| Frontend build manifest | `2c9146f09adae6f554c957663a9e6e7aeee6781943563344472b36c6209f5af5` |
| KIR production Go inventory (252 files, excluding tests) | `7e734628071e5de89d7695e41a3b73d163130792c22edd6715cf458e71e1b058` |
| CLI binary | `2d76676843d59062177b27856ba73e65e3ea47ca6dd028050fbaaf4749d408e6` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline.
The ordinary frontend snapshot manifest was checked against all 335 current
source/header files. Fingerprints identify tested artifacts; they do not
establish checker soundness or whole-language completeness.


## Temporary artifacts

Task-owned generated programs, ordinary/instrumented compiler snapshots,
checker/dependency sources and binaries, Go/Nim caches and raw working logs were
removed after recording results: 3,481 regular files, 450,905,839 logical bytes
(430.0 MiB). Cleanup was limited to this task's build tree.
Reproduction uses repository tests and the example, without retained temporary
binaries.
