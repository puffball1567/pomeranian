# Native enum representation bit algorithms

Run date: 2026-11-15. [API contracts](../cpp-native-enums.md#representation-bit-algorithms).

Eleven existing bit APIs now accept concrete scoped native enums: `popcount`,
`countLeadingZeros`, `countTrailingZeros`, `bitWidth`, `bitFloor`, `hasSingleBit`,
`rotateLeft`, `rotateRight`, `reverseBits`, `reverseBytes` and `tryBitCeil`.
They operate on the complete unsigned representation, including for signed
enums. Transforms preserve the original nominal enum; counts return int64 and
predicates return bool. Checked ceiling returns `{ok, value: E}`, with typed
zero on overflow. Zero/one have the successful ceiling value one.

The frontend admits these concrete payloads without making enums ordinary
integers or widening unsigned generic bounds. KIR validates matching result
identity, count types, arity and metadata. A dedicated native-enum adapter
converts to an exact-width unsigned representation, reuses the existing integer
kernels and reconstructs results with `bit_cast` through the exact signed or
unsigned underlying type. Checked ceiling uses a private local kernel-result
struct, avoiding an otherwise-unused structural unsigned result declaration.
There is no new allocation runtime, manual memory operation or public ABI mode.

## Workloads

| Test group | Scope |
| --- | --- |
| `TestCPPFrontendEnumBits` | 4,864 input pairs × eight enum profiles = 38,912 cases; 24 observations per case |
| `TestCPPFrontendEnumBitsShapes` | Eighteen executable graphs: seventeen compositions and one three-file module/re-export graph |
| `TestCPPFrontendEnumBitsRejections` | Sixteen invalid programs: fourteen frontend type/arity/unsupported-operation errors and two downstream ownership violations |
| `TestCPPFrontendEnumBitsCompilerMemory` | 35 compiler graphs: nineteen valid, fourteen frontend-invalid and two downstream-invalid |
| `TestCPPFrontendEnumBitsAllocations` | 128 evaluations × eight profiles × 24 values = 24,576 observed values, independent Go checksum and zero-allocation assertions |
| `TestNativeEnumBitAlgorithms` | Eleven operations × eight underlying types, canonical KIR transport, metadata/result-identity rejection and retained-Go rejection |
| `TestNativeEnumBitAlgorithmsKeepUnsafeProfilesClosed` | Unchecked enum ceiling, enum alignment and noninteger rotation counts remain rejected |

Input pairs comprise the existing 768 deterministic seed/boundary pairs plus
every 8-bit value from 0 through 255 combined with sixteen signed rotation
counts. Counts include int64 minimum/maximum, negative multiples and values
around width boundaries. The matrix checks **933,888 observed values per working
configuration**. These are executed cases rather than a claim of unique inputs
or exhaustive enumeration of all widths and count values.

The handwritten Go oracle uses width-specific `math/bits` rotations and bit/byte
reversal, explicit fixed integer reconstruction, and independent checked-ceiling
arithmetic. It compares signed and unsigned representations, zero/full/high-bit
patterns, count extrema, all eight fixed rotation-count types, inverses and
popcount invariance. It does not reuse emitted C++ casts or runtime helpers.

Compositions cover signed top bits and failed checked ceilings, owner-array
callbacks, unique/shared/bounded value snapshots, saved functions, comparable
generic copies, enum Map keys and checked-result records. Source-module aliases,
renamed exports and imports retain exact enum and result types. A native factory
observes the binary operand trace `1,2`; eleven mutable-Box factory probes check
one evaluation for unary calls and `1,2` order for both rotations. Ordinary
function shadowing keeps its established precedence over builtin names.

Rejected programs include unchecked enum `bitCeil`, enum alignment, noninteger
counts, type arguments, bad arity, implicit enum-to-integer results, a different
enum result identity, incorrect checked-result shape, Box inputs and raw signed
integer bit operands. Ownership cases reject consuming a context before the next
operand reads it and accessing a mutable context from an unstaged enclosing
sibling expression. Invalid programs are analyzed rather than executed.

## Allocation and checker policy

The allocation probe stages volatile inputs and reduces all 24,576 observed
values into a Go-computed unsigned checksum. It requires no allocation or release
during each evaluation under Clang O0/O2 UBSan, GCC O2 UBSan and Clang ASan/UBSan.
Valgrind's separate variant retains the exact workload/checksum and full leak
checks while omitting custom allocator counters, because Valgrind interposes
new/delete. User-supplied operand factories retain their ordinary allocation
costs; the zero-allocation claim belongs to the executed scalar algorithm body.

The measured workload's Go checksum is **14142724733490628259**. The permanent
allocation test passed separately across all five working configurations in
**11.50s**. The **38,912-case differential matrix** passed Clang O0/O2 UBSan,
GCC O2 UBSan, Clang ASan/UBSan and full Valgrind in **13.72s**.

Fresh Kenbi gates run before C++ compilation. The full frontend has **196
translation units / 621 reported function-name entries**, with ownership, bounds
and initialization file-wide, zero findings and zero unsafe vouches. Static
positive controls detect double-free, unvalidated indexing and uninitialized
reads without executing those invalid programs. Generated workloads have
separate three-axis gates. Legacy frontend `memoryFunctions` / `verified` counts
are zero; affirmative scope metadata and controls establish active checking.
No finding suppression or reduced mandatory axis is used.

ASan/UBSan builds use the permanent non-PIE harness configuration. LSan positive
controls identify the unsupported ptrace environment; these skips contribute
**no leak-free evidence**. ASan uses `detect_leaks=0`, and full Valgrind provides
working leak checks. Compiler-memory checks compare normal KIR/error diagnostics
byte for byte against an ordinary frontend, including normal error exits for
rejected input. No test deliberately invokes an overflowing enum ceiling or a
crashing runtime path.

## Executed results and integration correction

All **35 compiler graphs** passed ASan/UBSan (**314.81s**, including an independent
instrumented compiler build) and full Valgrind (**59.31s**). The group passed in
**374.51s**, preserving exact output/diagnostics for nineteen accepted and sixteen
normally rejected graphs. The existing native-enum flag regression also passed
its **6,144-case × thirteen-observation** Go comparison in all five working
configurations (**13.00s**). Primitive count/shape/transform rejection groups
passed.

The first combined source run failed two mutable-Box rotation scenarios. The
C++ transform kernel already evaluated the value and count into separate local
snapshots, while KIR's alias proof treated their borrows as simultaneous. The
common `bit-transform` ownership/sequencing classification now follows that
existing evaluation order for both unsigned integers and native enums. This
does not suppress a finding or bypass an ownership proof: moved-state tracking
still rejects reuse after consumption, and the strongest use remains visible
to an enclosing expression's alias check. A value snapshot may survive a final
count factory consuming its former context, but that context cannot be used
afterward.

The final six-group source follow-up passed in **247.118s**, including a fresh
complete frontend gate and snapshot reuse. All **eighteen executable graphs**
passed Clang O0/O2 UBSan, ASan/UBSan and full Valgrind; all sixteen stage-specific
rejections remained rejected. Four existing primitive bit regression groups
also passed their handwritten-Go comparisons at Clang O0/O2 UBSan, including
203 inputs and signed/unsigned count extrema. The initial combined source
batch's overall exit status was a failure and is not counted as an all-pass run.

All **28 selected KIR groups** passed (**1.445s**), including explicit unsigned/
enum rotation staging, enclosing-alias rejection, consume-before-read rejection
and final-consumption moved-state checks. The pure matrix/allocation evaluator
and CLI example generate **byte-identical C++** before and after this ownership
classification correction, so their already-executed scalar artifacts are
unchanged.

The CLI example prints `42` and exits zero under Clang O2 ASan/UBSan, UBSan alone
and plain non-PIE compilation. Its separate three-axis Kenbi gate covers **31
function-name entries**, with zero findings and unsafe vouches. Full Valgrind
reports **zero errors, 2 allocations / 2 frees, zero bytes / blocks at exit**.

Source compiler/CLI, Hakuryu CLI and coverage-report package tests passed;
production `go vet` passed for these packages and KIR. Progress reports were
regenerated. These are targeted results, not a claim that every repository test
ran. Times include compilation where applicable and are not runtime benchmarks.

## Reproduction and limits

```sh
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./internal/cppfrontendtest \
  -run '^TestCPPFrontendEnumBits' -count=1 -timeout=40m
KIR_KENBI=/path/to/kenbi go test -buildvcs=false ./kir \
  -run '^Test(NativeEnum|BitCount|BitTransform|BitShape|GenericBits|IntegerAlignment)' \
  -count=1
```

The [example](../../examples/enum-bits.kirsrc) uses the adjacent native header;
add the examples directory to the C++ include path. Native enum headers still
require the hosted profile. This does not add source enum declarations, generic
enum constraints, implicit integer conversion, enum alignment or public native
enum ABI. The diagnostic for `bitCeil(enum)` directs callers to `tryBitCeil`;
unchecked integer ceiling semantics are unchanged by this slice.

The original 48-goal source plan remains **2 complete / 46 partial / 0 pending**
(**4.2% complete**, **100% first-use reach**). The selected native C++ inventory
remains **6 complete / 22 partial / 9 pending** of 37; all eighteen managed API
goals remain partial. Eleven added enum API connections extend these existing
partial goals; the figures are not whole-language completion or exhaustive C++
syntax coverage.

## Source provenance

Kenbi was rebuilt from the captured working-tree source based on HEAD
`f3ef337918f8761d57ed504365e18d8fe113a0d3`, including the current 0.1.2 package
metadata. Its 22-file canonical manifest SHA-256 is
`da54fcfc707bcd6865cba5db07bd9dd1fe4273c88b59d9fce0ee758607ad14c4`.
The checksums dependency manifest SHA-256 is
`4364833c446700a32618947897ac22e847f216fcc4922cd4bf52fb068cc28f53`.

Canonical manifests map relative filenames to file SHA-256 values in UTF-8 JSON
with sorted keys, two-space indentation and no trailing newline:

| Inventory | Files | Manifest SHA-256 |
| --- | ---: | --- |
| Frontend `.cpp` / `.hpp` | 355 | `b9ced9ff199c80c71993dd20f1ef7ad75f97add65b8e1b8cfadff333481b580a` |
| Flat production KIR `.go`, excluding tests | 277 | `44ab4a78031f6c4e02fc94f062ba42d81edc6e9948f55abd8cfe2ed0f8cd6573` |

Snapshot reuse verifies complete source, compiler/flags and binary fingerprints.
The normal frontend binary SHA-256 is
`d658f13a2ef162526c0ee03fd7a3a57fa42cf44c2b09fde0465bcb30c082b66d`.
The instrumented frontend is built independently. Toolchain: Clang 14.0.0,
GCC 11.4.0, Go 1.26.10, Valgrind 3.18.1, Linux amd64.

## Temporary-file cleanup

After all checker, compiler and test sessions finished, the exact task-owned
temporary root was removed, including checker/dependency source copies, Nim/Go
caches, the frontend snapshot, instrumented objects/binaries, raw logs and manual
artifact-equivalence probes. Removed allocated storage: **430.7 MiB** (unique
inodes). Permanent tests, the source example and verification reports remain
in the project. Unrelated temporary files were left untouched.
