# Owner-array equality searches and relative payload access

Run date: 2026-11-13. [API contracts](../cpp-owned-arrays.md#payload-equality-searches-and-relative-access).

Owner arrays now support `indexOf`, `lastIndexOf` and `includes`, through global
functions, collection methods and explicit `arrayBox...` APIs. They compare
payload values under read-only borrowing. `items.at(index)` / `arrayBoxAt`
returns an independent checked payload copy and interprets negative signed
positions relative to the end. `items.read(index)` uses the existing absolute
`arrayBoxRead` policy, so negative positions remain absent.

Explicit search starts must be `int64`; relative access accepts concrete
fixed-width signed/unsigned integer indices. Signed minima, unsigned maxima,
empty arrays and out-of-range positions produce ordinary misses. Searches use
existing value equality: NaNs remain unequal and signed zeroes compare equal.
JavaScript `SameValueZero` compatibility is not assumed.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayValueAccess` | 512 rows × twelve payload families = 6,144 cases; nine search results, four checked relative reads and nine payload snapshots per case |
| `TestCPPFrontendOwnedArrayValueAccessCanonicalIR` | Byte-identical KIR for explicit and collection-method forms across all twelve payload families |
| `TestCPPFrontendOwnedArrayValueAccessShapes` | Twelve executable graphs: eleven source compositions and one three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArrayValueAccessRejections` | Twelve invalid programs: two downstream ownership violations and ten frontend type/arity/call violations |
| `TestCPPFrontendOwnedArrayValueAccessAllocations` | 128 lifecycles; duplicate hits/misses, extreme signed starts, relative/absolute reads, uint64-max indices, empty/singleton inputs and balanced cleanup |
| `TestCPPFrontendOwnedArrayValueAccessCompilerMemory` | Twenty-seven compiler input graphs: fifteen valid programs, two downstream ownership rejections and ten frontend rejections |
| `TestOwnedArrayValueAccessContracts` | Four new KIR operations; optional starts, serialization, borrow inference and malformed types/arity/metadata |
| `TestOwnedArrayValueAccessStaging` | Temporary factory borrows, stable held-input mutation rejection and consumption checks, including the existing absolute read |
| `TestOwnedArrayValueAccessNativeSafety` | Sizes 0..65; default/explicit starts, first/last indices, signed minima and uint64-max access, Box identities/order/capacity and checked empty results |

The handwritten Go oracle uses independent ordinary values, separate forward and
reverse loops, and explicit bounded position normalization. It shares neither
KIR lowering nor emitted C++ helpers. Families include eight fixed integer
widths, booleans, binary32/64 payload bits and heap-owning strings with NUL/UTF-8.
NaN predicates and signed-zero equality use ordinary Go comparison; bit tokens
retain independently copied payloads. The native KIR workload supplies a separate
integer reference and directly checks Box observation identities.

Source compositions cover global/method/explicit spellings, contextual narrow
integer needles, all eight index widths, NaNs and signed zero, duplicate values,
empty inputs, overload forwarding, user function shadowing, owning-record fields,
temporary inputs, independent mutation of returned strings and module exports.
Input/needle/start factories record `1,2,3`; input/index factories record `1,2`
for both relative and absolute reads. Rejections include moved receivers,
mutation of held input while preparing a needle, wrong needle/index/start types,
excess/missing operands, explicit builtin type arguments, detached methods,
owner-valued results, narrowing overflow and non-owner explicit inputs.

## Ownership and cost

Input, needle and position are materialized once in source order. Stable owner
storage remains read-only borrowed while later arguments are evaluated. Borrow
uses that construct independent temporary inputs/scalars finish between those
stages; consumption and enclosing unstaged aliases remain checked. Search loops
only decrement nonzero reverse cursors. Relative-index arithmetic avoids negating
a signed minimum or incrementing a signed maximum.

No Box or element reference escapes. Returned payloads are independent copies;
length, payloads, order and capacity remain unchanged. Workspace is O(1).
Integer queries/accesses add no algorithm allocations/releases. String needle,
payload and result copies, as well as user factory work, retain their normal
costs. This does not claim whole-program bounded allocation or C++ API completion.

## Validation results

The final corrected differential/canonical batch passed both groups in
**329.282 seconds**, including its fresh full-frontend gate and reuse of the
source-checked ordinary frontend snapshot. The 6,144 family/case combinations
matched handwritten Go under Clang O0/O2 UBSan, GCC O2 UBSan, Clang ASan/UBSan and
full Valgrind. Each configuration compares **55,296 search results and 24,576
checked relative reads**, plus original payload/capacity observations. Explicit
and method forms produced byte-identical canonical KIR.

The focused KIR regression passed in **247.062 seconds**, covering owning arrays,
ordinary dynamic collections, checked sequence access and callback staging.
The new native workload passed GCC O0/O2, Clang O2, ASan, UBSan and full Valgrind,
including Box identity checks and signed/unsigned index extremes.

All twelve executable source graphs passed Clang O0/O2 UBSan, ASan/UBSan and full
Valgrind (70.40 seconds for that group). All twelve invalid programs were
rejected. The 128-lifecycle allocation probe passed Clang O0/O2 UBSan and GCC O2
UBSan, adding zero integer algorithm allocations/releases with balanced enclosing
cleanup (4.60 seconds). Existing ordinary-array start-position differential and
owning-value regressions also passed.

The source composition/allocation/rejection/compiler-memory/regression batch
passed all **six groups** in **790.948 seconds**. Its compiler-memory group
passed all **twenty-seven input graphs** under ASan/UBSan and full Valgrind,
retaining baseline outputs and intended diagnostics/rejections (584.52 seconds
including the instrumented frontend build).

The existing checked-sequence regression group passed in **805.07 seconds**,
including 44 compiler input graphs under ASan/UBSan and full Valgrind. Its native
references cover 512 array pairs × twelve families × 70 observations, 905
byte-string/index rows × 33 observations, and 96 map rows × 21 selected profiles
× seven size/length observations. It also checks accepted/rejected inputs,
evaluation effects, library headers, a CLI example and a freestanding fixed-array
subset. Existing array and string start-position constant regressions each
passed 203 loop inputs at O0/O2 with UBSan.

Source compiler, source CLI, CLI command and coverage-report tests passed;
the canonical report test batch took 26.800 seconds. Production `go vet` passed
for KIR, source compiler/CLI, CLI command and coverage-report packages.

C++ compilation is preceded by Kenbi gates with file-wide ownership, bounds and
initialization, static positive controls, zero findings and zero unsafe vouches.
Frontend gates report **189 translation units / 607 function-name entries**.
Legacy frontend `memoryFunctions`/`verified` counters are zero; affirmative
per-unit scope metadata and controls establish which analyses ran. Generated
programs have separate gates. No finding suppression, weakened diagnostic or
intentionally crashing application test is introduced.

The CLI example passed a separate Kenbi gate with 41 function-name entries,
all three mandatory axes explicitly file-wide, zero findings and zero unsafe
vouches. Its legacy flow summary marks four of five memory flows verified, with
`push_back` as a trusted frontier; it is not a complete formal proof. It returned
`42` under Clang O2 ASan/UBSan, UBSan alone and an ordinary non-PIE build.
Full Valgrind reported **zero errors, 6 allocations/6 frees and zero bytes/blocks
remaining at exit**.

LSan controls report an unsupported ptrace environment. Those cases are skipped
and provide **no leak-free evidence**; working full Valgrind runs supply leak
checks. ASan uses `detect_leaks=0` independently of its other checks. These are
targeted results, not a claim that every repository test passed.

Search-result probes render signed indices as signed integers; payload copies
retain bit-preserving tokens. An initial probe incorrectly printed index `-1`
as unsigned, causing the new differential group to fail in the first mixed
invocation. Its rendering was corrected without changing the Go oracle values
or production algorithms. Final differential results refer to the successful
corrected two-group rerun; the existing sequence and constant regression groups
also passed in the initial invocation.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayValueAccess|^TestCPPFrontendSequenceAccess$|^TestCPPFrontendArraySearchStartConstants$|^TestCPPFrontendStringSearchPositionConstants$|^TestCPPFrontendArraySearchStart(Differential|Values)$' \
  -count=1 -timeout=35m
```

See the [CLI example](../../examples/owned-array-value-access.kirsrc).

The original source plan remains 48 goals (2 complete, 46 partial); selected
low-level correspondence remains 37 (6 complete, 22 partial, 9 pending), and
managed correspondence remains 18 (all partial). Three standard free-function
search names extend the prior fourteen owner-array algorithm names to seventeen;
`at` adds a checked collection method. These are bounded API-name counts, not
full C++ syntax coverage or overall language completion.


## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
The release checker was freshly built from Kenbi revision
`7102b3891caad5124bdcf47b239c021073dceea3` with Checksums 0.2.2. All 22 checked
runtime source/package files matched the committed revision and working tree.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (22 files) | `912696d05e07764f259488eea6b4b47059a5307698a4bc3801cec92c0171f38d` |
| Checker binary | `df590b601ccfc553cf0f0bd93f101a6c70306cb53abd28df56e78139259eabfc` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Ordinary frontend binary | `703ad09d4ac66babdfbd72dfb2a63a38f2b9483e2a14393c0139dc1229b9d5a1` |
| Frontend build manifest | `53face53169758a8b122c84ded42567f3718c8a17f0d920e0693def5cc01cf21` |
| CLI binary | `abbedae5821f0c26d648445793689821955b3cd1f26beff449ee7e4fb69703a9` |
| Frontend source/header inventory (341 files) | `10f65c0593f3332fad7521748a2e34806b66491aba86cf75d5218fa8a62cabce` |
| KIR production Go inventory, excluding tests (260 files) | `52df5eb92bac3d76d72fec8ddb749bcf359146463a3da29814b5f1af3bbdd7df` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for flat
C++/KIR inventories), two-space indentation and no trailing newline. The ordinary
frontend manifest matched all 341 current source/header files. Fingerprints
identify tested artifacts; they do not establish checker soundness or whole-
language completeness.


## Temporary artifacts

Task-owned generated programs, ordinary/instrumented frontend snapshots,
checker/dependency sources and binaries, Go/Nim caches and raw working logs were
removed after recording results: 3,310 regular files, 359,613,756 logical bytes
(343.0 MiB). Cleanup was limited to this task's build tree.
Reproduction uses repository tests and the example; no temporary binaries need
remain on disk.
