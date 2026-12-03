# Borrowed owner-array payload comparisons

Run date: 2026-11-13. [API contracts](../cpp-owned-arrays.md#borrowed-payload-comparisons).

`sameValues`, `startsWith` and `endsWith` compare matching `Array<Box<T>>`
payloads through global functions, collection methods and explicit
`arrayBoxEqual` / `arrayBoxStartsWith` / `arrayBoxEndsWith` forms. Both inputs are
read-only borrowed; no owner, vector or string payload is copied by the loop.
Comparisons preserve lengths, capacities, payloads and Box identities.

Full equality requires equal lengths. Empty prefix/suffix candidates match any
input; longer candidates cannot match. Payloads retain ordinary equality,
including equal signed zeroes and unequal NaNs. Self-comparison therefore still
inspects values and can be false for an array containing a NaN.

Two internal runtime observations return booleans after checking storage presence.
They compare payloads in place and never return a reference. Owner-array
`indexOf`, `lastIndexOf` and `includes` also use this path, removing per-candidate
string snapshots while preserving needle preparation and result semantics.
Value-returning `at` and `read` keep their independent-copy contract. Source
use-after-consume and alias checks remain active.

## Workloads

| Group | Scope |
| --- | --- |
| `TestCPPFrontendOwnedArrayComparison` | 512 rows × twelve payload families = 6,144 cases; twelve ordered/reverse/self/empty comparisons and ten original-payload observations per case |
| `TestCPPFrontendOwnedArrayComparisonCanonicalIR` | Byte-identical canonical KIR for explicit and method/global forms across the complete twelve-family fixture |
| `TestCPPFrontendOwnedArrayComparisonShapes` | Ten executable graphs: nine compositions and one three-file export/re-export/import graph |
| `TestCPPFrontendOwnedArrayComparisonRejections` | Ten invalid programs: two downstream ownership rejections and eight frontend type/arity/call rejections |
| `TestCPPFrontendOwnedArrayComparisonAllocations` | 128 heap-owning-string lifecycles, lengths 0..5, zero comparison allocations/releases and bounded needle preparation for value searches, with original payloads/capacities and balanced cleanup |
| `TestCPPFrontendOwnedArrayComparisonCompilerMemory` | Twenty-three compiler input graphs: thirteen valid programs, two downstream ownership rejections and eight frontend rejections |
| `TestOwnedArrayComparisonContracts` | Three KIR operations, serialization, borrowing of both inputs and rejection of malformed types/operands/metadata |
| `TestOwnedArrayComparisonStaging` | Separate temporary factory borrows, duplicate shared input and held-input mutation rejection |
| `TestOwnedArrayComparisonNativeSafety` | Length pairs 0..16 × 0..17, changed middle elements, independent first/last matching models and direct Box identity/order/capacity checks |

The handwritten Go model operates on ordinary independent values. It compares
every observed payload and supplies no identity shortcut for self-comparison.
Twelve families include eight fixed integer widths, booleans, binary32/64 payload
bits and heap-owning strings with NUL/UTF-8. NaN and signed-zero comparisons use
ordinary Go equality; output tokens preserve separately copied payload bits.
The native KIR workload has a separate integer reference and observes actual
Box identities in both inputs.

Compositions cover independent arrays with equal values, prefix/suffix right
literals, empty/longer candidates, NaN self-comparison and signed zero, method and
global spellings, owning-record fields and temporaries, overload forwarding,
function shadowing and exported source modules. Input factories record evaluation
as `1,2`, including a length mismatch. Invalid cases include moved arrays, mutation
of held input while preparing the second array, different payload widths, scalar
candidates, excess/missing operands, explicit builtin type arguments, detached
methods, wrong result types and non-owning explicit inputs.

## Memory and cost evidence

Both arguments are prepared once from left to right. The first stable input
remains borrowed while the second is prepared. Independent factories may finish
their temporary borrows between stages; transfers and outer aliases remain
checked. New runtime observations return only booleans, with no escaping payload
reference and no user-visible manual memory management.

The allocation workload uses strings longer than the small-string buffer.
Comparisons must allocate/release nothing for equal, self, prefix, suffix and
unequal inputs, preserving both capacities and all observed payloads. Searches
must perform at most one needle materialization per call, independent of the
number of candidates, with matching releases; zero permits ordinary compiler
allocation elision. The explicit long needle is prepared eagerly even for empty
input. Scope totals must balance. Input/factory construction and value-returning
reads retain their ordinary allocation costs.

Comparisons use O(1) algorithm workspace and at most the candidate length in
payload comparisons, stopping at a mismatch. The suffix subtraction is guarded
by length comparison before deriving its offset; every loop index remains within
both arrays. String equality retains its normal character-comparison cost.

## Validation results

The differential/canonical/regression batch passed all **four groups** in
**607.536 seconds**, including a fresh complete-frontend Kenbi gate and ordinary
frontend build. The new comparison workload passed Clang O0/O2 UBSan, GCC O2
UBSan, Clang ASan/UBSan and full Valgrind: **6,144 family/case combinations and
73,728 comparison results per working configuration**. Explicit and method/global
forms produced byte-identical canonical KIR. The previous 6,144-case owner-array
value-search/access matrix and existing string search-position differential
also passed after the observation change.

All ten executable source graphs passed Clang O0/O2 UBSan, ASan/UBSan and full
Valgrind (82.12 seconds). All ten invalid programs were rejected. The 128-lifecycle
long-string allocation workload passed Clang O0/O2 UBSan, GCC O2 UBSan,
ASan/UBSan and full Valgrind (13.01 seconds), with zero comparison allocations/
releases and bounded needle preparation independent of candidate count.

The source composition/allocation/rejection/compiler-memory/regression batch
passed all **five groups** in **587.664 seconds**. Its compiler-memory group
passed all **twenty-three input graphs** under ASan/UBSan and full Valgrind,
retaining baseline output and intended diagnostics/rejections (329.16s, including
the instrumented frontend build). The existing string search-position constant
regression also passed 203 loop inputs at O0/O2 with UBSan.

Comparison KIR contracts, staging and native checks passed, including both-array
identity/capacity preservation. The final comparison/string-owner focused run
passed in 37.729 seconds under GCC O0/O2, Clang O2, ASan, UBSan and full Valgrind.
The additional selected owner-array and owner-borrow/record groups also have
passing results. Source compiler, source CLI, CLI command and coverage-report
tests passed; the canonical report batch took 28.665 seconds. Production `go vet`
passed for KIR, source compiler/CLI, CLI command and coverage-report packages.

Every C++ compilation is preceded by a Kenbi gate with file-wide ownership,
bounds and initialization, static positive controls, zero findings and zero
unsafe vouches. Full frontend gates report **190 translation units / 610
function-name entries**. Legacy frontend `memoryFunctions`/`verified` counters
are zero; affirmative per-unit scope metadata and positive controls establish
which analyses ran. Generated programs have separate gates. No finding
suppression, analysis-axis reduction or deliberately crashing application test
is introduced.

The CLI example passed a separate Kenbi gate with 43 function-name entries and
all three mandatory axes explicitly file-wide. It reported zero findings and
zero unsafe vouches. Both new observer flows (`payload_equal`, `value_equal`)
are marked verified; the legacy summary marks six of seven memory flows verified
and lists `push_back` as a trusted frontier. The example returned `42` under
Clang O2 ASan/UBSan, UBSan alone and an ordinary non-PIE build. Full Valgrind
reported **zero errors, 12 allocations/12 frees and zero bytes/blocks at exit**.

LSan controls report an unsupported ptrace environment. Those cases are skipped
and provide **no leak-free evidence**. Working full Valgrind runs supply leak
checks; ASan uses `detect_leaks=0` independently of its other checks. These are
targeted results, not a claim that every repository test passed.

The initial complete-frontend gate reached its five-minute checker deadline
before C++ compilation. Full inventories over 100 translation units now have a
ten-minute checker budget; smaller checks retain five minutes. This retains all
files, mandatory axes and controls, and changes no native execution deadline.

## Reproduction

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendOwnedArrayComparison|^TestCPPFrontendOwnedArrayValueAccess$|^TestCPPFrontendStringSearchPosition(Differential|Constants)$' \
  -count=1 -timeout=35m
```

See the [CLI example](../../examples/owned-array-comparison.kirsrc).

Original source-plan counts remain 48 goals (2 complete, 46 partial); selected
low-level correspondence remains 37 (6 complete, 22 partial, 9 pending), and
managed correspondence remains 18 (all partial). Standard owner-array operation
names increase from seventeen to twenty. These are bounded API-name counts,
not whole-language completion or full C++ syntax coverage.


## Build identity

Host: Linux amd64; Clang 14.0.0, GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1.
The release checker was freshly built from Kenbi revision
`7102b3891caad5124bdcf47b239c021073dceea3` with Checksums 0.2.2. Its 22 runtime
source/package files identify the tested snapshot.

| Tested inventory/artifact | SHA-256 |
| --- | --- |
| Checker source/package inventory (22 files) | `912696d05e07764f259488eea6b4b47059a5307698a4bc3801cec92c0171f38d` |
| Checker binary | `d95a98487b3629990850e8ff5f6f8c3e95583c5f7f27ad303b5416c9ba4f5d1c` |
| Checksums 0.2.2 source/package inventory | `4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53` |
| Ordinary frontend binary | `bce0281ed88b5300d484759713486869646e9fa6c3120b563d0d0168e3ef6b56` |
| Frontend build manifest | `02cada3fbc2657f7fd4938648f3c0cb11929c432af2998500ea848607fd6c8e3` |
| CLI binary | `0119ec05becef746e6b122fdec8cf33236a2396b4b1ca1240043294fecaa993c` |
| Frontend source/header inventory (343 files) | `94ea34ab4fc9c50d6354dd5844511728f2adc1996dee1a6f248a42a20e77b6f6` |
| KIR production Go inventory, excluding tests (261 files) | `3d79c2e4ae27db9c4bf7788fd63634329bd4f1bbc504eb9c005d5b7ec0cbf48a` |

Inventories use UTF-8 JSON with sorted relative filename keys (basenames for flat
C++/KIR inventories), two-space indentation and no trailing newline. The ordinary
frontend manifest matched all 343 current source/header files. Fingerprints
identify tested artifacts; they do not establish checker soundness or
whole-language completeness.


## Temporary artifacts

Task-owned generated programs, ordinary/instrumented frontend snapshots,
checker/dependency sources and binaries, Go/Nim caches, interrupted-run scratch
files and raw working logs were removed after recording results: 4,061 regular
files, 410,352,473 logical bytes (391.3 MiB). Cleanup was limited to this
task's build tree. Reproduction uses repository tests and the example; temporary
binaries need not remain on disk.
