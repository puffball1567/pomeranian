# Independent owner-array value mapping verification

Run date: 2026-11-12. [API contracts](../cpp-owned-arrays.md#independent-value-mapping).

This workload covers `arrayBoxMap` and `arrayBoxFlatMap`, from TS-like source
through KIR validation/ownership inference to native C++. Owner arrays are
read-only borrowed; callbacks receive independent payload values and produce
copyable value arrays. Box handles are never cloned, transferred or exposed.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayMap` | 512 rows × twelve payload families = 6,144 cases; six transformations per case, including scalar/record/boolean outputs and fixed/dynamic chunks |
| `TestCPPFrontendOwnedArrayMapShapes` | Twelve executable graphs: eleven source compositions and a three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArrayMapRejections` | Fifteen invalid programs: one downstream ownership violation and fourteen frontend callback/type/capture violations |
| `TestCPPFrontendOwnedArrayMapAllocations` | 128 counted lifecycles; exact callback counts/order and output allocation accounting, including long-string move checks |
| `TestCPPFrontendOwnedArrayMapCompilerMemory` | 29 graphs: fourteen valid programs, one downstream ownership rejection and fourteen frontend rejections |
| `TestOwnedArrayMapNativeSafety` | Sizes 0..65; identity map, fixed/dynamic chunks, direct Box identity/order/capacity checks and output mutation independence |

The handwritten Go reference uses ordinary independent payload slices and
indexed records, with explicit map/append loops. It shares no KIR lowering or
C++ owner-movement code. Payloads include eight fixed integer widths, booleans,
binary32/64 bit patterns and owning byte strings with NUL/UTF-8. Floating values
are copied unchanged or compared using ordinary equality, including NaN
inequality; no cross-language floating arithmetic reproducibility is assumed.

Each case executes an identity map, indexed-record map, fixed two-value flatMap,
dynamic flatMap alternating nonempty/empty chunks, boolean map and fixed-record
flatMap. It checks six lengths, fifteen original/derived indices, five booleans
and 41 payload snapshots, together with source length/capacity and output-write
conditions. The output is mutated before reobserving the original owners.
Per native configuration this gives **36,864 transformations and 411,648 value
observations**, excluding the additional per-case flag. Input lengths zero
through five include empty/singleton results and packed boolean chunk handling.
These are workload counts, not language completion percentages.

Source compositions cover inferred generic/overloaded callbacks, saved immutable
function pointers, independent captures, copyable method receivers, proven
non-null fallbacks, read-only forwarding through owning records, temporary
fields, nested arrays/records, constrained generic output types, long string
captures and modules. A nested-container output remains valid after its source
owners leave scope. A fixed-array result checks that flatMap removes exactly
one layer. Rejections include moved receivers, null/mutable callbacks without
fallbacks, payload/index/arity mismatches, owner-bearing output shapes,
non-array flatMap results, void results, owner/receiver captures, copyable input
arrays and extra type arguments.

## Ownership, allocation and move evidence

The KIR native workload captures Box observation identities before mapping and
checks each original position after all operations. It mutates the independent
mapped output and verifies original payloads, identities and capacity across
all sizes zero through 65.

The allocator probe covers 128 complete lifecycles with five-element and empty
arrays. Native callbacks check payload/index agreement and record exact visit
counts and the index trace `0,1,2,3,4`. Empty input invokes no callback and
allocates/releases no result storage. Fixed-empty chunks on nonempty input
still invoke the callback exactly once per element, with no output allocation.

Under each ordinary compiler configuration:

- Scalar map allocates exactly one result buffer and releases nothing until
  that output leaves scope.
- Fixed two-value flatMap allocates exactly one final buffer for ten values.
- A five-element map producing 128-byte strings allocates one result buffer
  plus five string buffers, with no intermediate buffer releases.
- Fixed string-pair flatMap allocates one result buffer plus ten final string
  buffers, with no intermediate string duplication or release.
- Dynamic chunks retain ordinary per-chunk/output growth; the probe checks
  values/order and complete cleanup without fixing a standard-library growth
  factor.
- Original owners/payloads/capacity survive; enclosing-scope allocation/release
  counts balance over every lifecycle.

Map reserves once. Fixed nonempty flatMap checks `size <= max_size / N` before
multiplying to reserve. Every private chunk is released before the next callback;
elements enter the result as rvalues, including packed boolean proxy values.
Dynamic chunks are evaluated once in source order, without a counting pass.
Independent payload/capture copies and callback bodies retain their own costs.
Output storage is hosted, not a bounded-allocation profile.

## Results

The corrected frontend run passed all **four new groups** in 565.736 seconds:
the 6,144-case Go matrix, allocation accounting, twelve executable source graphs
and fifteen rejections. The Go matrix passed Clang O0/O2, GCC, ASan/UBSan and
full Valgrind; its group took 151.57 seconds. Allocation probes passed Clang
O0/O2 and GCC (11.14 seconds). All 36,864 transformations and 411,648 value
observations per native configuration matched the independent Go reference.

The accompanying regression run passed the existing owner-fold and query
matrices on those same five effective native configurations (209.51 and 38.07
seconds respectively; the fold group includes the normal frontend rebuild).
Those groups each compared 512 inputs × twelve payload families. The original
combined invocation's overall status was failure due to the mapping fixtures
described below; only the affected groups needed the corrected rerun. No
production change was made between the initial and corrected source runs.

The corrected compiler-memory run passed all **29 source graphs** under
ASan/UBSan and full Valgrind in 722.681 seconds including its fresh frontend
gate (453.47 seconds for the group). Full frontend gates required static
positive controls and reported **186 translation units / 600 function-name
entries**, ownership/bounds/initialization explicitly file-wide, zero findings
and zero unsafe vouches. Legacy `memoryFunctions`/`verified` counters were zero;
affirmative per-unit scope metadata and controls establish which analyses ran.
Generated programs passed separate gates before native compilation.

The focused KIR regression passed in 126.330 seconds, covering owning arrays,
string owners, owning borrow/record checks and native enum ordering guards.
The new native mapping workload passed GCC O0/O2, Clang O2, ASan, UBSan and
full Valgrind. Source compiler, source CLI, CLI command and coverage-report tests
passed, together with production `go vet` for KIR, coverage-report, source
compiler and source CLI packages.

The [CLI example](../../examples/owned-array-map.kirsrc) passed its separate
Kenbi gate with 38 function-name entries, ownership/bounds/initialization
explicitly file-wide, zero findings and zero unsafe vouches. Its legacy flow
summary marked four of five memory flows verified and listed `push_back` as a
trusted frontier; these results do not claim a complete formal proof. It
returned `42` without diagnostics under Clang O2 ASan/UBSan, UBSan alone and an
ordinary non-PIE build. Full Valgrind reported **zero errors, 9 allocations/9
frees and zero bytes/blocks remaining at exit**.

Initial source fixtures incorrectly used the reserved type name `Map` for a
function and treated checked `arrayWrite` as a boolean. They were corrected to
use an ordinary function identifier and the existing `{ok, value}` update
result, assigning its independent value explicitly. Go reference results and
production semantics were unchanged. Corrected source examples and module
imports were checked before rerunning the affected groups.

LSan controls report an unsupported ptrace environment. Those cases are skipped
and provide **no leak-free evidence**; working full Valgrind runs supply leak
checks. ASan uses `detect_leaks=0` independently of its other checks. These are
targeted results, not a claim that every repository test passed. The separate
[known returning-branch checker report](kenbi-returning-branch.md) remains outside
this workload.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayMap|^TestCPPFrontendOwnedArrayFold$|^TestCPPFrontendOwnedArrayQueries$' \
  -count=1 -timeout=35m
```

The complete frontend Kenbi gate precedes C++ compilation, with file-wide
ownership, bounds and initialization checks plus static positive controls.
Generated native programs pass separate gates. No finding suppression, safety
vouch, weakened diagnostic or deliberate application-crash test is introduced.

Catalog denominators and closed goals stay unchanged: source plan 48
(2 complete, 46 partial), selected low-level correspondence 37 (6 complete,
22 partial, 9 pending), and managed correspondence 18 (all partial). These
APIs expand existing partial collection, ownership and callback goals.


## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
A fresh release checker captured the runtime source updates on Kenbi base
revision `5fc5118e9807cbdc07c827263f252123b2e03fbc`, with `checksums` 0.2.2.
Its fingerprint includes working-tree updates, including non-local-jump
analysis; the base revision alone does not describe it. Checker development
continued during validation, so results refer to the pinned snapshot below.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (21 files) | `e32d58c3f2d6bd8f38357e68dc5dd2feed5c6dd458519877d7a31a4390ba831b` |
| Checker binary | `217091adf4bb54f219f08b48ddc6dad612f7426535c8ce525972f4a671bb6cc6` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Frontend source/header inventory (335 files) | `1593680551e44a4e47b420cbcb0f0d7fe19b82e5d3044daa3db01f290c870e39` |
| Ordinary frontend binary | `7b321b7337e4c003292f791c0b364409015e7b2b41e8d68fcaf0f6123a6dd1e4` |
| Frontend build manifest | `030680a31ea25098e3e3c784b40b9a02f4598cc84283854fce6bf953da3768f2` |
| KIR production Go inventory (254 files, excluding tests) | `d1dbc539726b17c5c2034791ec49b42efe1d36d1c5c2ebd779cefd82a6029577` |
| CLI binary | `79d2f26309aea67ba88c00b8c0b2c5fd8c725f2be32a717915415e4924bfa420` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline.
The ordinary frontend snapshot manifest was checked against all 335 current
source/header files. Fingerprints identify tested artifacts; they do not
establish checker soundness or whole-language completeness.


## Temporary artifacts

Task-owned generated programs, ordinary/instrumented compiler snapshots,
checker/dependency sources and binaries, Go/Nim caches and raw working logs were
removed after recording results: 3,294 regular files, 303,819,875 logical bytes
(289.7 MiB). Cleanup was limited to this task's build tree.
Reproduction uses repository tests and the example, without retained temporary
binaries.
