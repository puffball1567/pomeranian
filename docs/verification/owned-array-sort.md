# Stable owner-array sorting verification

Run date: 2026-11-12. [API contracts](../cpp-owned-arrays.md#stable-owner-sorting).

This workload covers `arrayBoxSort` and `arrayBoxSortBy` from source through
KIR validation/ownership analysis to native C++. Index sorting and in-place
inverse-permutation cycles preserve every existing owner and vector capacity.
No user comparator is passed to a native algorithm requiring strict ordering.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArraySort` | 512 rows × twelve payload types = 6,144 cases; each executes a comparator sort and ten key sorts, with 55 payload observations and eleven length results |
| `TestCPPFrontendOwnedArraySortShapes` | Nine executable graphs: eight source compositions plus a three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArraySortRejections` | Thirteen programs: three ownership violations and ten frontend callback/type/capture violations |
| `TestCPPFrontendOwnedArraySortAllocations` | 128 counted lifecycles with nontrivial, empty and singleton arrays; exact key invocation counts/order and temporary-buffer accounting |
| `TestCPPFrontendOwnedArraySortCompilerMemory` | 24 graphs: eleven valid, three downstream ownership rejections and ten frontend rejections |
| `TestOwnedArraySortNativeSafety` | Sizes 0..65, duplicates and repeated sorts; independent native reference plus direct Box identity/capacity checks |

The handwritten Go reference uses `sort.SliceStable` on ordinary payloads and
cached key/value records, independently of the generated merge passes and
permutation cycles. Numeric widths, booleans and owning byte strings participate.
Floating comparators explicitly place NaNs last and retain ties/signed zeros
stably; NaN payload bits are observed unchanged. Keys cover signed/unsigned
8/16/32/64-bit integers, booleans and long strings with NUL/UTF-8. Numeric key
casts include wrapping extremes. Native enum keys have separate KIR contract
checks requiring the existing scoped-identity/ADL comparison guards.

Each source case checks comparator ordering, then repeated stable sorting by
each key type, including original-index-derived keys and duplicate keys.
Lengths 0..5 cover empty and singleton semantics. Across each native
configuration, the matrix supplies **67,584 sort operations/count results and
337,920 payload observations**. These are workload counts, not language
completion percentages. Native configurations are Clang O0/O2, GCC,
ASan/UBSan and full Valgrind.

Source compositions additionally cover inferred generic callbacks, overloads,
copyable method receivers, owning-record fields and forwarded mutable calls,
temporary fields, nullable comparators with non-null fallbacks, stable boolean
keys, and constant contradictory/tie comparators. The latter are normal
successful executions requiring finite progress and retained owners, not
intentional crash or timeout tests. Const/moved receivers, null callbacks,
wrong comparator result/arity, float keys, wrong index types, owner/receiver
captures and type arguments remain rejected.

## Allocation and identity evidence

The algorithm sorts only indices while callbacks observe copied payloads.
Each merge comparison advances one run; doubling and endpoints use remaining
size before addition. Original indices form a permutation independently of
callback return values. After sorting, an inverse mapping guides swaps of
existing owner handles; each swap fixes part of a cycle. Cached keys are
computed once per original element before any permutation.

The separate counted allocator probe runs with Clang O0/O2 and GCC:

- Nontrivial comparator sorting adds two index-buffer allocations/releases.
- Integer and boolean key sorting adds those two plus one key-buffer
  allocation/release, with no Box allocation or release.
- Original vector capacity stays unchanged and all original owners survive.
- Empty and singleton integer cases allocate no sorting workspace. Empty key
  sorting invokes no callback; singleton key sorting invokes it once.
- A native key callback counter/index trace requires exactly five calls in
  order `0,1,2,3,4` for a five-element input.
- Enclosing scope allocation/release counts balance over 128 lifecycles.

The independent KIR-native workload verifies identities directly using the
Box's read-only native observation identity after both comparator and indexed
key sorting. Its reference uses ordinary C++ stable sorting on copied value/
original-index records, with valid numeric comparators. It covers every size
from zero through 65, multiple merge widths and cycles, ties and no-ops.

Payload/capture copies and callback bodies retain their normal allocation
costs, including strings. Workspace is hosted O(n) storage, not a bounded pool
or an allocation-failure recovery profile. Comparator consistency determines
meaningful ordering; inconsistent callbacks still cannot inject invalid indices
or defeat bounded merge progress. Comparison count/order is not an API promise;
key-call count/order is.

## Results

The primary 6,144-case Go differential matrix passed on Clang O0/O2, GCC,
ASan/UBSan and full Valgrind (618.241 seconds including its fresh frontend gate
and build; the test group took 409.88 seconds). The separate integration batch
passed all six selected top-level groups in 581.682 seconds: the four new
allocation/shape/rejection/compiler-memory groups, the existing owner payload
callback matrix, and five selected dynamic-sort subgroups (`Transport`,
`Effects`, `RunBoundaries`, `Modules`, `Rejections`). This does not claim the
unselected dynamic-sort matrix or its compiler-memory group was rerun.

The 24 compiler input graphs passed under ASan/UBSan and full Valgrind.
The focused KIR regression passed in 110.181 seconds, covering owning arrays,
string owners, owning borrow/record checks and native enum ordering guards.
Its new native sorting workload passed GCC O0/O2, Clang O2, ASan/UBSan,
UBSan alone and full Valgrind. The allocation probe passed its three ordinary
compiler configurations. Source compiler, source CLI, CLI command and
coverage-report tests passed, together with production `go vet` for KIR,
coverage-report, source compiler and source CLI packages.

The full frontend gate required positive controls and reported **186
translation units / 600 function-name entries**, with ownership, bounds and
initialization explicitly file-wide, zero findings and zero unsafe vouches.
Legacy `memoryFunctions`/`verified` counters were zero; affirmative scope
metadata and controls establish which analyses ran. Generated programs passed
separate gates before compilation.

The [CLI example](../../examples/owned-array-sort.kirsrc) passed its separate
Kenbi gate with 35 function-name entries and all three required file-wide axes.
Its legacy flow summary marked four of five memory flows verified and listed
`push_back` as a trusted frontier; the report is not a claim of a complete
formal proof. It returned `42` without diagnostics under Clang O2 ASan/UBSan,
UBSan alone and an ordinary non-PIE build. Full Valgrind reported **zero errors,
11 allocations/11 frees and zero bytes/blocks remaining at exit**.

LSan positive controls reported the unsupported ptrace environment. Those
cases were skipped and provide **no leak-free evidence**. Working full
Valgrind runs supply the leak checks; ASan uses `detect_leaks=0` independently
of its other checks. No deliberate application-crash test was added.

These are targeted results, not a claim that every repository test passed.
The separate [known returning-branch checker report](kenbi-returning-branch.md)
remains outside this workload.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArraySort|^TestCPPFrontendOwnedArrayCallbacks$|^TestCPPFrontendDynamicSort/(Transport|Effects|RunBoundaries|Modules|Rejections)$' \
  -count=1 -timeout=35m
```

Kenbi gates the entire frontend before compilation, with file-wide ownership,
bounds and initialization checks and static positive controls. Generated
programs have separate gates. No safety vouch, finding suppression, weakened
warning flag or intentional application-crash test is added.

The fixed catalogs retain their counts: source plan 48 (2 complete, 46 partial),
selected low-level correspondence 37 (6 complete, 22 partial, 9 pending),
managed correspondence 18 (all partial). Sorting extends partial rows rather
than changing the denominator or claiming new whole-language completion.


## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
A fresh release checker was built from Kenbi revision
`5fc5118e9807cbdc07c827263f252123b2e03fbc` with `checksums` 0.2.2.
The checker source/package inventory was compared with the checkout again
at the end of validation and remained unchanged.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (21 files) | `d553d4704fedf66e805afd62e21bef6d73fecc3d8ae0de3dfacf64e2352a0f8f` |
| Checker binary | `d6a4804582b3bf7f717f95de88998a7ba38ead466339ad2f447cb753cf879f39` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Frontend source/header inventory (335 files) | `77590a224a9491b44f5533b1dd858d3cf4b8e2bf882398d90e3198fafb377cd9` |
| Ordinary frontend binary | `7a58dce5e7cba1967ff5bdbf4347ba5aa7ca752ff54471e2db7fd827a7d9d08e` |
| Frontend build manifest | `8e30a55c571bfe3a4953df2d56d88be74a4c8fe21fc179f36fc30f0663456956` |
| KIR production Go inventory (248 files, excluding tests) | `a7f0831bd7344756d94f645a2481b1067579d132a216c9c0e8a8b9e84ff98820` |
| CLI binary | `7500bf67087edd1afcb8939dfd8f876f812d8608e4384e67ec50349899e3c676` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline.
The ordinary frontend snapshot manifest was checked against all 335 current
source/header files. Fingerprints identify tested artifacts; they do not
establish checker soundness or whole-language completeness.


## Temporary artifacts

Task-owned generated programs, ordinary/instrumented compilers, checker and
source snapshots, dependency sources, Go/Nim caches and raw working logs were
removed after recording results: 3,297 regular files, 345,383,117 logical bytes
(329.4 MiB). Cleanup was limited to this task's build tree.
Reproduction uses repository tests and the example, without retained temporary
binaries.
