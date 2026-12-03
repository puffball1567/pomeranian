# Borrowed owner-array range mutations

Run date: 2026-11-13. [API contracts](../cpp-owned-arrays.md#borrowed-range-mutations).

`fill`, `copyWithin` and `reverse` are connected from Hakuryu source through
validated KIR to native C++. Explicit builtins are `arrayBoxFill`,
`arrayBoxCopyWithin` and `arrayBoxReverse`. Each returns an `int64` count and
mutably borrows `Array<Box<T>>`; the original binding remains usable afterwards.
These methods do not return arrays for JavaScript-style chaining.

Fill/copy preserve positional Box identities and copy independent payload
values. Reverse permutes existing owners. Length and capacity remain unchanged.
Negative offsets are relative to the length and clipped before arithmetic;
both signed extremes are ordinary inputs. Empty/reversed ranges do nothing.
Copy selects direction for overlapping ranges and skips copying for identical
source/destination offsets while retaining the selected count result.

The receiver is retained first; value and positions are prepared exactly once
in source order before mutation. A completed scalar snapshot of the receiver
is permitted. Mutation/consumption of the retained receiver while preparing
another operand, readonly receivers, use after transfer and escaping aliases
remain rejected. No explicit user deallocation or reference counter is added.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayRanges` | 512 input rows × twelve payload families = 6,144 cases; eight operation counts and 35 intermediate payload observations per case |
| `TestCPPFrontendOwnedArrayRangesCanonicalIR` | Byte-identical canonical KIR for method and explicit forms across all twelve payload families |
| `TestCPPFrontendOwnedArrayRangesShapes` | Eight executable graphs: seven compositions and a three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArrayRangesRejections` | Eleven invalid programs: three downstream ownership rejections and eight frontend type/shape rejections |
| `TestCPPFrontendOwnedArrayRangesAllocations` | 128 lifecycles; zero integer-mutation allocations/releases, zero string self-copy/reversal allocations/releases, preserved string Box identities, independent values and balanced complete-scope cleanup |
| `TestCPPFrontendOwnedArrayRangesCompilerMemory` | Twenty-two compiler graphs: eleven accepted programs, three downstream ownership rejections and eight frontend rejections |
| `TestOwnedArrayRangeContracts` | Three operations, default/full forms, canonical serialization, mutable-borrow inference and malformed KIR rejection |
| `TestOwnedArrayRangeOwnershipStaging` | Ordered temporary factories, completed snapshots, readonly/live-reference/outer-alias rejection and actual-order use-after-consume rejection |
| `TestOwnedArrayRangeNativeSafety` | Lengths 0..8, nine endpoint values including signed extremes, all fill endpoint pairs and copy endpoint triples, separate value model and direct Box identity/capacity checks |

The handwritten Go reference uses ordinary values. Fill assigns values; Go's
built-in overlapping slice `copy` supplies an independent copy model; reverse
uses a two-ended swap loop. It shares no generated C++ range implementation.
The twelve payload families cover eight integer widths, booleans, binary32/64
payload bits and heap-owning strings with NUL/UTF-8. Intermediate observations
include both overlap directions, omitted endpoints, empty/default/self ranges
and unchanged capacity/length. Floating output preserves payload bits, including
NaNs and signed zero.

Compositions cover scalar self-snapshots, narrow literal context, NaN bit
preservation, independent long-string payloads, owning-record fields and
temporary receivers, helper/module forwarding and argument factories recording
`1,2,3,4` evaluation order. Invalid inputs cover readonly/moved storage, nested
mutation of a retained input, wrong payload/position types, missing/excess
operands, explicit builtin type arguments, detached methods and non-owning input.

## Storage and complexity

All three operations use O(1) algorithm workspace. Fill performs one payload
write per selected position; copy performs one per copied position, except for
self-copy; reverse moves handles once across the array. Bounds are derived
before indexed access without adding unchecked signed endpoints.

Integer/boolean fill/copy and all reversals allocate no Box or vector storage.
String fill/copy retain normal independent-value character-buffer costs. The
allocation probe uses long strings beyond small-string storage and verifies
positional identities after both writes and copies, then changes one payload
to ensure another is independent. Complete-scope allocation and release counts
must balance. This hosted path does not claim bounded heap, recoverable
allocation failure or hard-real-time string copying.

## Validation results

The twelve-family handwritten-Go differential passed all **6,144 cases** under
Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and full Valgrind (79.22s).
Each working configuration checked **49,152 operation counts** and **215,040
intermediate payload observations**, plus length/capacity flags. The explicit
and method forms produced byte-identical canonical KIR (0.75s).

All **eight executable graphs** passed Clang O0/O2 UBSan, ASan/UBSan and full
Valgrind (68.58s). All **eleven invalid programs** were rejected at the intended
frontend/KIR stage: eight type/shape errors and three ownership violations.

The **128-lifecycle allocation workload** passed all five working configurations
in 14.23 seconds, verifying the stated zero-allocation paths, positional string
Box identities, independent payload copies and balanced automatic cleanup.

The previous 6,144-case owner-array value-comparison workload and the existing
203-input string search-position constant regression also passed. Their batch
included a fresh complete-frontend Kenbi gate and ordinary frontend build.
The final batch reused that frontend only after matching its complete source,
compiler/flags and binary fingerprints; generated programs retained their own
mandatory Kenbi gates.

The final frontend batch passed all **seven groups** in **626.420 seconds**,
including the complete pre-compilation gate. Its compiler-memory workload passed
all **twenty-two source graphs** under ASan/UBSan and full Valgrind (320.90s,
including the instrumented frontend build), preserving the ordinary frontend's
accepted KIR and rejection diagnostics. The three downstream ownership-invalid
programs produce frontend KIR and are rejected by the subsequent KIR validator;
they are distinguished from the eight frontend-invalid programs in the fixture.

KIR range contracts, ownership staging and native safety passed in 20.146
seconds under GCC O0/O2, Clang O2, ASan, UBSan and full Valgrind. The independent
native model checks every fill endpoint pair and copy endpoint triple for nine
positions over lengths 0..8, retaining positional identities after writes/copies
and checking the reversed identity order.

The final selected owner-array/borrow/owning-record/string-owner regression
batch passed all **58 groups** in 255.025 seconds, including the new range groups. Source compiler,
source CLI, Hakuryu CLI and coverage-report package tests passed. Production
`go vet` passed for KIR, source compiler/CLI, Hakuryu CLI and coverage-report
packages.

Before any C++ compilation, Kenbi static positive controls detect double-free,
unvalidated indexing and uninitialized reads without executing those programs.
Complete frontend gates report **191 translation units / 612 function-name
entries**, with ownership, bounds and initialization explicitly file-wide for
every unit, zero findings and zero unsafe vouches. Legacy frontend
`memoryFunctions`/`verified` counters are zero; scope metadata and positive
controls establish which analyses ran. Generated workloads have their own
three-axis gate. No finding suppression, analysis-axis reduction or deliberately
crashing application workload is introduced.

The CLI example passed a separate Kenbi gate with all three mandatory analyses
explicitly file-wide across 35 function-name entries, zero findings and zero
unsafe vouches. It returned `42` under Clang O2 ASan/UBSan, UBSan alone and an
ordinary non-PIE build. Full Valgrind reported **zero errors, 7 allocations/7
frees and zero bytes/blocks at exit**.

LSan controls report an unsupported ptrace environment. Those cases are skipped
and provide **no leak-free evidence**. Working full Valgrind runs supply leak
checks; ASan uses `detect_leaks=0` independently of its other checks. These are targeted
results, not a claim that every repository test passed.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayRanges' -count=1 -timeout=35m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^TestOwnedArrayRange' -count=1 -timeout=10m
```

See the [CLI example](../../examples/owned-array-ranges.kirsrc).

Original source-plan totals remain 48 goals (2 complete, 46 partial). Selected
low-level correspondence remains 37 (6 complete, 22 partial, 9 pending); managed
correspondence remains 18 (all partial). These three method/explicit API pairs
expand usable scopes within existing partial goals. They do not increase the
twenty standard owner-array free-function names or establish whole-language
completion or exhaustive C++ syntax coverage.

## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
Kenbi was freshly built from committed revision
`7102b3891caad5124bdcf47b239c021073dceea3` with Checksums 0.2.2.
Its 22 runtime source/package files were verified against that committed
snapshot; no in-progress working-tree source is claimed as tested.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Frontend source/header inventory (345 files) | `6018fd2e5ca8fa897e25635eebaa88ca2bf8a4ef4ffd9ebaebb11b4fdaad7709` |
| KIR production Go inventory (264 files) | `74fe0d553743f13f84f01ec1ae5f00550d18fcbb9d26d7af3fcc11b50767b568` |
| Checker source/package inventory | `912696d05e07764f259488eea6b4b47059a5307698a4bc3801cec92c0171f38d` |
| Checker binary | `03b677caa3a51ad4479c6a7a708ddd51e4587cb4e5066e023d266a705b1e903d` |
| Checksums source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Ordinary frontend binary | `e807a5125e379271e7c4fe537203182e5f8dc2d9a51cf49af0d74d25b0d87dae` |
| Frontend build manifest | `7783aad279af1e779fd32f74689d7d49079b44fde13cb88d64ebdabfb1837efc` |
| CLI binary | `bca39338b2f2bf51fa05d9b553d8b734a2478f94845cfefef0580dfc47ac8c57` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for
flat C++/KIR inventories), two-space indentation and no trailing newline. The
ordinary frontend manifest matched all 345 current source/header files. These
fingerprints identify tested artifacts; they do not establish checker soundness
or whole-language completeness.

## Temporary artifacts

After every writer completed, task-owned generated programs, ordinary and
instrumented frontend snapshots, checker/dependency copies and binaries,
Go/Nim caches, preliminary-run scratch files and logs were removed from the
exact task directory, releasing approximately **365.0 MiB** of allocated
storage. Unrelated temporary directories were left intact.
